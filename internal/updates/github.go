package updates

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

const Repository = "orriginalo/rune-toolbox"

type GitHub struct {
	Base   string
	Client *http.Client
	Token  func(context.Context) (string, error)
}
type asset struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Size int64  `json:"size"`
}
type release struct {
	Tag        string  `json:"tag_name"`
	Name       string  `json:"name"`
	Body       string  `json:"body"`
	Draft      bool    `json:"draft"`
	Prerelease bool    `json:"prerelease"`
	Assets     []asset `json:"assets"`
}

func NewGitHub(token func(context.Context) (string, error)) *GitHub {
	return &GitHub{Base: "https://api.github.com/repos/" + Repository, Token: token, Client: &http.Client{Timeout: 3 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("too many GitHub redirects")
		}
		if len(via) > 0 && req.URL.Host != via[0].URL.Host {
			req.Header.Del("Authorization")
		}
		if req.URL.Scheme != "https" {
			return errors.New("update redirect must use HTTPS")
		}
		return nil
	}}}
}
func (*GitHub) Name() string { return "rune-github" }
func (g *GitHub) get(ctx context.Context, path string, binary bool) (*http.Response, error) {
	var token string
	var err error
	if g.Token != nil {
		token, err = g.Token(ctx)
		if err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.Base+path, nil)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "Rune-Toolbox-Updater")
	if binary {
		req.Header.Set("Accept", "application/octet-stream")
	} else {
		req.Header.Set("Accept", "application/vnd.github+json")
	}
	return g.Client.Do(req)
}
func (g *GitHub) bytes(ctx context.Context, a asset, max int64) ([]byte, error) {
	if a.ID <= 0 || a.Size > max {
		return nil, errors.New("invalid update sidecar")
	}
	resp, err := g.get(ctx, fmt.Sprintf("/releases/assets/%d", a.ID), true)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub asset: HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > max {
		return nil, errors.New("update sidecar too large")
	}
	return data, nil
}
func (g *GitHub) Check(ctx context.Context, req updater.CheckRequest) (*updater.Release, error) {
	resp, err := g.get(ctx, "/releases/latest", false)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		// Distinguish an empty feed from denied access to the private repository.
		check, e := g.get(ctx, "", false)
		if e != nil {
			return nil, e
		}
		check.Body.Close()
		if check.StatusCode == 200 {
			return nil, nil
		}
		return nil, errors.New("репозиторий обновлений Rune Toolbox недоступен")
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub: HTTP %d; проверьте доступ к репозиторию", resp.StatusCode)
	}
	var r release
	if err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&r); err != nil {
		return nil, err
	}
	if r.Draft || r.Prerelease {
		return nil, nil
	}
	newer, err := Newer(r.Tag, req.CurrentVersion)
	if err != nil {
		return nil, err
	}
	if !newer {
		return nil, nil
	}
	wanted := "rune-toolbox-" + req.Platform + "-" + req.Arch + ".exe"
	found := map[string]asset{}
	for _, a := range r.Assets {
		found[a.Name] = a
	}
	binary, ok := found[wanted]
	if !ok || binary.Size <= 0 || binary.Size > 256<<20 {
		return nil, fmt.Errorf("релиз %s не содержит подходящий EXE", r.Tag)
	}
	checks, err := g.bytes(ctx, found["SHA256SUMS"], 128<<10)
	if err != nil {
		return nil, fmt.Errorf("checksums: %w", err)
	}
	var digest []byte
	for _, line := range strings.Split(string(checks), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == wanted {
			digest, err = hex.DecodeString(fields[0])
			if err != nil {
				return nil, err
			}
		}
	}
	if len(digest) != 32 {
		return nil, errors.New("missing SHA-256 for update EXE")
	}
	signature, err := g.bytes(ctx, found[wanted+".sig"], 1024)
	if err != nil {
		return nil, fmt.Errorf("signature: %w", err)
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(signature)))
	if err != nil || len(sig) != 64 {
		return nil, errors.New("invalid update signature")
	}
	return &updater.Release{Version: strings.TrimPrefix(r.Tag, "v"), Name: r.Name, Notes: r.Body, Channel: "stable", Artifact: updater.Artifact{Filename: wanted, Filetype: "exe", Size: binary.Size, Platform: req.Platform, Arch: req.Arch}, Verification: &updater.Verification{DigestAlgo: "sha256", Digest: digest, SignatureAlgo: "ed25519", Signature: sig}, Metadata: map[string]any{"assetID": binary.ID, "releaseURL": "https://github.com/" + Repository + "/releases/tag/" + url.PathEscape(r.Tag)}}, nil
}
func (g *GitHub) Download(ctx context.Context, r *updater.Release, dst io.Writer, progress func(int64, int64)) error {
	id, ok := r.Metadata["assetID"].(int64)
	if !ok || id <= 0 {
		return errors.New("missing GitHub asset ID")
	}
	resp, err := g.get(ctx, fmt.Sprintf("/releases/assets/%d", id), true)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("GitHub download: HTTP %d", resp.StatusCode)
	}
	buffer := make([]byte, 64<<10)
	var total int64
	for {
		n, e := resp.Body.Read(buffer)
		if n > 0 {
			total += int64(n)
			if total > r.Artifact.Size {
				return errors.New("update exceeds declared size")
			}
			if _, err = dst.Write(buffer[:n]); err != nil {
				return err
			}
			if progress != nil {
				progress(total, r.Artifact.Size)
			}
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
	}
	if total != r.Artifact.Size {
		return errors.New("incomplete update download")
	}
	return nil
}
func Newer(next, current string) (bool, error) {
	parse := func(s string) ([3]int, error) {
		var out [3]int
		parts := strings.Split(strings.TrimPrefix(s, "v"), ".")
		if len(parts) != 3 {
			return out, errors.New("invalid release version")
		}
		for i, p := range parts {
			if p == "" || strings.ContainsAny(p, "+-") {
				return out, errors.New("invalid stable version")
			}
			n, e := strconv.Atoi(p)
			if e != nil || n < 0 || strconv.Itoa(n) != p {
				return out, errors.New("invalid stable version")
			}
			out[i] = n
		}
		return out, nil
	}
	a, err := parse(next)
	if err != nil {
		return false, err
	}
	b, err := parse(current)
	if err != nil {
		return false, err
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i], nil
		}
	}
	return false, nil
}
