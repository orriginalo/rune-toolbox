package modules

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"unicode/utf8"
)

const maximumTextFile = 1 << 20

type TextFile struct {
	Filename  string `json:"filename"`
	UpdatedAt string `json:"updatedAt"`
	Preview   string `json:"preview"`
}
type TextDocument struct {
	Filename  string `json:"filename"`
	UpdatedAt string `json:"updatedAt"`
	Content   string `json:"content"`
}
type TextSaveOptions struct {
	Overwrite         bool    `json:"overwrite"`
	ExpectedUpdatedAt *string `json:"expectedUpdatedAt,omitempty"`
}

func validTextFilename(name string) bool {
	if name == "" || len(name) > 160 || strings.HasPrefix(name, ".") || strings.TrimSpace(name) != name || strings.ContainsAny(name, "/\\:\x00<>\"|?*") {
		return false
	}
	for _, c := range name {
		if c < 32 {
			return false
		}
	}
	ext := strings.ToLower(filepath.Ext(name))
	if ext != ".md" && ext != ".txt" {
		return false
	}
	stem := strings.ToUpper(strings.SplitN(name, ".", 2)[0])
	switch stem {
	case "CON", "PRN", "AUX", "NUL", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9", "LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
		return false
	}
	return true
}

// Called with operations held. New file APIs use notes_dir; the original save
// method also accepts an explicitly supplied approved path/dir setting.
func (m *Manager) textRoot(id, dir string, create bool) (*os.Root, string, error) {
	r, err := m.lookup(id)
	if err != nil {
		return nil, "", err
	}
	if r.manifest.Overlay == nil {
		return nil, "", errors.New("module has no overlay")
	}
	m.mu.Lock()
	settings := clone(r.state.Settings)
	m.mu.Unlock()
	approved := false
	target := ""
	notesOnly := dir == ""
	for _, field := range r.manifest.SettingsSchema {
		if field.Key == "notes_dir" {
			notesOnly = true
			break
		}
	}
	for _, field := range r.manifest.SettingsSchema {
		if field.Type != "path" || field.Mode != "dir" || (notesOnly && field.Key != "notes_dir") {
			continue
		}
		configured, ok := settings[field.Key].(string)
		if !ok {
			continue
		}
		path, e := expandOverlayDir(configured, r.dataDirectory())
		if e != nil {
			continue
		}
		if dir == "" {
			target = path
			approved = true
			break
		}
		requested, e := expandOverlayDir(dir, r.dataDirectory())
		if e == nil && sameTextPath(path, requested) {
			target = requested
			approved = true
			break
		}
	}
	if !approved {
		return nil, "", errors.New("directory is not approved in module settings (notes_dir)")
	}
	if create {
		if err = os.MkdirAll(target, 0700); err != nil {
			return nil, "", err
		}
	}
	root, err := os.OpenRoot(target)
	return root, target, err
}
func sameTextPath(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}
func regularTextFile(root *os.Root, name string) (fs.FileInfo, error) {
	if !validTextFilename(name) {
		return nil, errors.New("invalid text filename")
	}
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("only regular text files are allowed")
	}
	return info, nil
}
func textTimestamp(info fs.FileInfo) string {
	return info.ModTime().UTC().Format("2006-01-02T15:04:05.000000000Z")
}
func (m *Manager) textFilesChanged(id, name, operation string) {
	r, err := m.lookup(id)
	if err != nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	revision := m.nextLocked(r)
	if m.emit != nil {
		m.emit(Event{ModuleID: id, Revision: revision, Kind: "overlay", Data: map[string]any{"key": "text-files", "value": map[string]any{"filename": name, "operation": operation}}})
	}
}
func (m *Manager) ListOverlayTextFiles(id string) ([]TextFile, error) {
	m.operations.Lock()
	defer m.operations.Unlock()
	result := []TextFile{}
	root, _, err := m.textRoot(id, "", false)
	if errors.Is(err, fs.ErrNotExist) {
		return result, nil
	}
	if err != nil {
		return nil, err
	}
	defer root.Close()
	directory, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	defer directory.Close()
	entries, err := directory.ReadDir(-1)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		info, e := regularTextFile(root, entry.Name())
		if e != nil {
			continue
		}
		file, e := root.Open(entry.Name())
		if e != nil {
			continue
		}
		current, e := file.Stat()
		if e != nil || !current.Mode().IsRegular() {
			file.Close()
			continue
		}
		data, e := io.ReadAll(io.LimitReader(file, 4096))
		file.Close()
		if e != nil {
			continue
		}
		preview := []rune(strings.Join(strings.Fields(strings.ToValidUTF8(string(data), "")), " "))
		if len(preview) > 180 {
			preview = preview[:180]
		}
		result = append(result, TextFile{Filename: entry.Name(), UpdatedAt: textTimestamp(info), Preview: string(preview)})
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].UpdatedAt == result[j].UpdatedAt {
			return result[i].Filename < result[j].Filename
		}
		return result[i].UpdatedAt > result[j].UpdatedAt
	})
	return result, nil
}
func (m *Manager) ReadOverlayTextFile(id, name string) (TextDocument, error) {
	m.operations.Lock()
	defer m.operations.Unlock()
	if !validTextFilename(name) {
		return TextDocument{}, errors.New("invalid text filename")
	}
	root, _, err := m.textRoot(id, "", false)
	if err != nil {
		return TextDocument{}, err
	}
	defer root.Close()
	if _, err = regularTextFile(root, name); err != nil {
		return TextDocument{}, err
	}
	file, err := root.Open(name)
	if err != nil {
		return TextDocument{}, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return TextDocument{}, err
	}
	if !info.Mode().IsRegular() {
		return TextDocument{}, errors.New("not a regular file")
	}
	data, err := io.ReadAll(io.LimitReader(file, maximumTextFile+1))
	if err != nil {
		return TextDocument{}, err
	}
	if len(data) > maximumTextFile {
		return TextDocument{}, errors.New("note exceeds 1 MiB")
	}
	if !utf8.Valid(data) {
		return TextDocument{}, errors.New("note must be UTF-8")
	}
	return TextDocument{Filename: name, UpdatedAt: textTimestamp(info), Content: string(data)}, nil
}
func (m *Manager) DeleteOverlayTextFile(id, name string, expected *string) error {
	m.operations.Lock()
	defer m.operations.Unlock()
	if !validTextFilename(name) {
		return errors.New("invalid text filename")
	}
	root, _, err := m.textRoot(id, "", false)
	if err != nil {
		return err
	}
	defer root.Close()
	info, err := regularTextFile(root, name)
	if err != nil {
		return err
	}
	if expected != nil && *expected != textTimestamp(info) {
		return errors.New("CONFLICT: файл изменён в другом окне; обновите заметку")
	}
	if err = root.Remove(name); err != nil {
		return err
	}
	m.textFilesChanged(id, name, "delete")
	return nil
}
func (m *Manager) SaveOverlayText(id, dir, name, content string, options ...TextSaveOptions) (string, error) {
	if len(content) > maximumTextFile {
		return "", errors.New("note exceeds 1 MiB")
	}
	if !utf8.ValidString(content) {
		return "", errors.New("note must be UTF-8")
	}
	if !validTextFilename(name) {
		return "", errors.New("invalid note filename")
	}
	var option TextSaveOptions
	if len(options) > 0 {
		option = options[0]
	}
	m.operations.Lock()
	defer m.operations.Unlock()
	root, target, err := m.textRoot(id, dir, true)
	if err != nil {
		return "", err
	}
	defer root.Close()
	if option.Overwrite {
		info, e := regularTextFile(root, name)
		if e != nil && !errors.Is(e, fs.ErrNotExist) {
			return "", e
		}
		if option.ExpectedUpdatedAt != nil {
			stamp := ""
			if info != nil {
				stamp = textTimestamp(info)
			}
			if stamp != *option.ExpectedUpdatedAt {
				return "", errors.New("CONFLICT: файл изменён или удалён в другом окне; сохраните копию")
			}
		}
		tmp := ".rune-note-" + rand.Text() + ".tmp"
		file, e := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return "", e
		}
		defer root.Remove(tmp)
		if info != nil {
			_ = file.Chmod(info.Mode().Perm())
		}
		_, e = file.WriteString(content)
		if e == nil {
			e = file.Sync()
		}
		closeErr := file.Close()
		if e != nil {
			return "", e
		}
		if closeErr != nil {
			return "", closeErr
		}
		if e = root.Rename(tmp, name); e != nil {
			return "", e
		}
		m.textFilesChanged(id, name, "save")
		return filepath.Join(target, name), nil
	}
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for n := 0; n < 100; n++ {
		filename := name
		if n > 0 {
			filename = stem + fmt.Sprintf("-%d", n+1) + ext
		}
		file, e := root.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if errors.Is(e, os.ErrExist) {
			continue
		}
		if e != nil {
			return "", e
		}
		_, e = file.WriteString(content)
		if e == nil {
			e = file.Sync()
		}
		closeErr := file.Close()
		if e != nil {
			_ = root.Remove(filename)
			return "", e
		}
		if closeErr != nil {
			return "", closeErr
		}
		m.textFilesChanged(id, filename, "save")
		return filepath.Join(target, filename), nil
	}
	return "", errors.New("too many notes with this name")
}
