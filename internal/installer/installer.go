// Package installer builds trusted GitHub modules in isolation, using argv only.
package installer

import (
	"bytes"
	"changeme/internal/storage"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

type Command struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Cwd     string   `json:"cwd,omitempty"`
}
type Artifact struct {
	From string `json:"from"`
	To   string `json:"to"`
}
type Recipe struct {
	SchemaVersion int        `json:"schema_version"`
	Requires      []Command  `json:"requires"`
	Steps         []Command  `json:"steps"`
	Artifacts     []Artifact `json:"artifacts"`
}
type Plan struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	Repository   string   `json:"repository"`
	Commit       string   `json:"commit"`
	Recipe       Recipe   `json:"recipe"`
	MissingTools []string `json:"missing_tools"`
	Directory    string   `json:"-"`
}

var identifier = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$`)

func GitHubRepository(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Host != "github.com" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("нужна HTTPS-ссылка на репозиторий github.com")
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) != 2 {
		return "", errors.New("укажите ссылку owner/repo, без tree и blob")
	}
	repo := strings.TrimSuffix(parts[1], ".git")
	valid := regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*$`)
	if !valid.MatchString(parts[0]) || !valid.MatchString(repo) {
		return "", errors.New("некорректное имя репозитория")
	}
	return "https://github.com/" + parts[0] + "/" + repo, nil
}

type boundedLog struct{ bytes.Buffer }

func (b *boundedLog) Write(p []byte) (int, error) {
	n := len(p)
	if b.Len() < 256<<10 {
		remaining := (256 << 10) - b.Len()
		b.Buffer.Write(p[:min(remaining, n)])
	}
	return n, nil
}
func run(ctx context.Context, dir string, command Command, log func(string)) error {
	if command.Command == "" || strings.ContainsAny(command.Command, "/\\") {
		return errors.New("command должен быть именем установленного инструмента")
	}
	cwd := dir
	if command.Cwd != "" {
		if !filepath.IsLocal(command.Cwd) {
			return errors.New("cwd выходит за каталог сборки")
		}
		cwd = filepath.Join(dir, command.Cwd)
	}
	executable, args := command.Command, command.Args
	// npm.cmd is a shell shim on Windows. Run its JS entry through Node directly.
	if command.Command == "npm" && runtime.GOOS == "windows" {
		node, err := exec.LookPath("node")
		if err != nil {
			return err
		}
		cli := filepath.Join(filepath.Dir(node), "node_modules", "npm", "bin", "npm-cli.js")
		if _, err = os.Stat(cli); err != nil {
			return fmt.Errorf("npm CLI рядом с Node не найден: %w", err)
		}
		executable = node
		args = append([]string{cli}, args...)
	}
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Dir = cwd
	hide(cmd)
	cmd.WaitDelay = 5 * time.Second
	// Do not leak Toolbox tokens or per-module credentials into build subprocesses.
	for _, item := range os.Environ() {
		key, _, _ := strings.Cut(item, "=")
		if !strings.HasPrefix(strings.ToUpper(key), "TOOLBOX_") {
			cmd.Env = append(cmd.Env, item)
		}
	}
	var output boundedLog
	cmd.Stdout = &output
	cmd.Stderr = &output
	log("$ " + command.Command + " " + strings.Join(command.Args, " "))
	err := cmd.Run()
	if output.Len() > 0 {
		log(output.String())
	}
	if err != nil {
		return fmt.Errorf("%s: %w", command.Command, err)
	}
	return nil
}
func Prepare(ctx context.Context, cache, raw string, log func(string)) (*Plan, error) {
	repo, err := GitHubRepository(raw)
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(cache, 0700); err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp(cache, "module-*")
	if err != nil {
		return nil, err
	}
	success := false
	defer func() {
		if !success {
			os.RemoveAll(dir)
		}
	}()
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	if err = run(ctx, cache, Command{Command: "gh", Args: []string{"repo", "clone", repo, dir, "--", "--depth=1"}}, log); err != nil {
		return nil, err
	}
	plan := &Plan{Repository: repo, Directory: dir, MissingTools: []string{}}
	data, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(data, plan); err != nil {
		return nil, err
	}
	plan.Repository = repo
	if !identifier.MatchString(plan.ID) {
		return nil, errors.New("invalid module id")
	}
	data, err = os.ReadFile(filepath.Join(dir, "module.build.json"))
	if err != nil {
		return nil, fmt.Errorf("module.build.json: %w", err)
	}
	if len(data) > 1<<20 {
		return nil, errors.New("recipe too large")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&plan.Recipe); err != nil {
		return nil, err
	}
	if plan.Recipe.SchemaVersion != 1 || len(plan.Recipe.Artifacts) == 0 {
		return nil, errors.New("unsupported or empty module.build.json")
	}
	for _, a := range plan.Recipe.Artifacts {
		if !filepath.IsLocal(a.From) || !filepath.IsLocal(a.To) || a.To == "." || a.To == "config.json" || a.To == "manifest.json" || a.To == "module.build.json" || a.To == ".source.json" || strings.HasPrefix(a.To, ".data") {
			return nil, errors.New("некорректный artifact")
		}
	}
	for _, c := range append(append([]Command{}, plan.Recipe.Requires...), plan.Recipe.Steps...) {
		if c.Command == "" || strings.ContainsAny(c.Command, "/\\") || c.Cwd != "" && !filepath.IsLocal(c.Cwd) {
			return nil, errors.New("некорректный шаг сборки")
		}
	}
	for _, c := range plan.Recipe.Requires {
		if _, err := exec.LookPath(c.Command); err != nil {
			plan.MissingTools = append(plan.MissingTools, c.Command)
		} else {
			log("Найден инструмент: " + c.Command)
		}
	}

	cmd := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "HEAD")
	hide(cmd)
	commit, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	plan.Commit = strings.TrimSpace(string(commit))
	success = true
	return plan, nil
}
func Build(ctx context.Context, p *Plan, destination string, log func(string)) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	if len(p.MissingTools) > 0 {
		return fmt.Errorf("установите инструменты: %s", strings.Join(p.MissingTools, ", "))
	}
	for _, requirement := range p.Recipe.Requires {
		if err := run(ctx, p.Directory, requirement, log); err != nil {
			return err
		}
	}
	for _, step := range p.Recipe.Steps {
		if err := run(ctx, p.Directory, step, log); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(destination, 0700); err != nil {
		return err
	}
	// Refuse source symlinks before resolving any selected subtree.
	if err := filepath.WalkDir(p.Directory, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() == ".git" || d.Name() == "node_modules" || d.Name() == ".venv" {
			if d.IsDir() {
				return filepath.SkipDir
			}
		}
		if d.Type()&os.ModeSymlink != 0 {
			return errors.New("symlink artifact source")
		}
		return nil
	}); err != nil {
		return err
	}
	for _, artifact := range p.Recipe.Artifacts {
		if err := storage.CopyMissing(filepath.Join(p.Directory, artifact.From), filepath.Join(destination, artifact.To)); err != nil {
			return err
		}
		if _, err := os.Stat(filepath.Join(destination, artifact.To)); err != nil {
			return err
		}
	}
	for _, name := range []string{"manifest.json", "module.build.json"} {
		if err := storage.CopyMissing(filepath.Join(p.Directory, name), filepath.Join(destination, name)); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(destination, ".source.json"), []byte(fmt.Sprintf("{\"repository\":%q,\"commit\":%q}\n", p.Repository, p.Commit)), 0600)
}
