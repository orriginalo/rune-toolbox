package modules

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func staticFixture(t *testing.T) (*Manager, string) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "static")
	if err := os.MkdirAll(filepath.Join(dir, "ui", "assets"), 0700); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"manifest.json":       `{"id":"static","name":"Static","type":"utility","ui":{"type":"static","entry":"ui/index.html"}}`,
		"config.json":         `{"secret":"must-not-be-served"}`,
		"ui/index.html":       `<link rel="stylesheet" href="./assets/style.css"><div id="result">Loading</div><script type="module" src="./assets/app.js"></script>`,
		"ui/assets/style.css": `body { color: rgb(12, 34, 56); }`,
		"ui/assets/app.js":    `import {label} from './label.js'; document.querySelector('#result').textContent=label;`,
		"ui/assets/label.js":  `export const label='Static UI ready';`,
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	m, err := New(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.Shutdown() })
	result, err := m.ScanModules()
	if err != nil || len(result.Issues) != 0 || len(result.Modules) != 1 {
		t.Fatalf("scan: %+v %v", result, err)
	}
	return m, dir
}

func TestUIManifestFormats(t *testing.T) {
	for _, value := range []string{`null`, `"http://localhost:8000"`, `{"type":"static","entry":"ui/index.html"}`} {
		var m Manifest
		if err := json.Unmarshal([]byte(`{"ui":`+value+`}`), &m); err != nil {
			t.Fatal(err)
		}
		if m.UI != nil {
			if err := m.UI.validate(); err != nil {
				t.Fatal(err)
			}
		}
		data, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		var encoded map[string]json.RawMessage
		if err := json.Unmarshal(data, &encoded); err != nil {
			t.Fatal(err)
		}
		if string(encoded["ui"]) != value {
			t.Fatalf("UI representation changed: %s", encoded["ui"])
		}
	}
	for _, value := range []string{
		`"file:///C:/test.html"`, `"ui/index.html"`, `"https://example.com"`, `"http://user:pass@localhost"`,
		`{"type":"static","entry":"index.html"}`, `{"type":"static","entry":"../ui/index.html"}`,
		`{"type":"static","entry":"ui/../../config.html"}`, `{"type":"static","entry":"C:/ui/index.html"}`,
		`{"type":"static","entry":"ui\\index.html"}`, `{"type":"static","entry":"ui/.private/index.html"}`,
		`{"type":"static","entry":"ui/config.json"}`, `{"type":"unknown","entry":"ui/index.html"}`,
		`{"url":"http://localhost:8000"}`, `42`, `[]`,
	} {
		var m Manifest
		err := json.Unmarshal([]byte(`{"ui":`+value+`}`), &m)
		if err == nil && m.UI != nil {
			err = m.UI.validate()
		}
		if err == nil {
			t.Errorf("invalid UI accepted: %s", value)
		}
	}
}

func TestStaticViewAssetsAndConfinement(t *testing.T) {
	m, dir := staticFixture(t)
	info, err := m.GetModuleView(context.Background(), "static")
	if err != nil || !info.Ready {
		t.Fatalf("view: %+v %v", info, err)
	}
	again, err := m.GetModuleView(context.Background(), "static")
	if err != nil || again.URL != info.URL {
		t.Fatal("static origin must be stable while installed")
	}
	base := strings.TrimSuffix(info.URL, "index.html")
	for name, want := range map[string]string{"index.html": "Loading", "assets/app.js": "import", "assets/style.css": "rgb", "assets/label.js": "Static UI ready"} {
		response, err := http.Get(base + name)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(response.Body)
		response.Body.Close()
		if response.StatusCode != 200 || !strings.Contains(string(body), want) {
			t.Fatalf("asset %s: %d %s", name, response.StatusCode, body)
		}
		if name == "assets/app.js" && !strings.Contains(response.Header.Get("Content-Type"), "javascript") {
			t.Fatalf("incorrect JS MIME: %s", response.Header.Get("Content-Type"))
		}
	}
	parsed, _ := url.Parse(info.URL)
	// Raw paths reach the handler unchanged; no ServeMux cleaning may hide traversal.
	for _, suffix := range []string{"config.json", "../config.json", "%2e%2e/config.json", "..%5cconfig.json", "assets/../../config.json", "assets/", "", "assets/app.js:secret"} {
		response, err := http.Get(base + suffix)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusNotFound {
			t.Errorf("path %q returned %d", suffix, response.StatusCode)
		}
	}
	request, _ := http.NewRequest(http.MethodGet, info.URL, nil)
	request.Host = "attacker.example"
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 404 {
		t.Fatal("unexpected host accepted")
	}
	response, err = http.Get("http://" + parsed.Host + "/index.html")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 404 {
		t.Fatal("tokenless request accepted")
	}
	response, err = http.Post(info.URL, "text/plain", strings.NewReader("test"))
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusMethodNotAllowed {
		t.Fatal("static server accepted a mutation")
	}
	if err := os.Remove(filepath.Join(dir, "ui", "index.html")); err != nil {
		t.Fatal(err)
	}
	if _, err := m.GetModuleView(context.Background(), "static"); err == nil {
		t.Fatal("missing entry reported ready")
	}
}

func TestStaticViewSymlinkEscape(t *testing.T) {
	m, dir := staticFixture(t)
	outside := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(outside, []byte("secret"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "ui", "escape.txt")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	info, err := m.GetModuleView(context.Background(), "static")
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.Get(strings.TrimSuffix(info.URL, "index.html") + "escape.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != 404 {
		t.Fatal("symlink escaped public root")
	}
}

func TestStaticViewLifecycle(t *testing.T) {
	for _, mode := range []string{"shutdown", "remove", "change-to-url"} {
		t.Run(mode, func(t *testing.T) {
			m, dir := staticFixture(t)
			info, err := m.GetModuleView(context.Background(), "static")
			if err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "shutdown":
				if err := m.Shutdown(); err != nil {
					t.Fatal(err)
				}
				if _, err := m.GetModuleView(context.Background(), "static"); err == nil {
					t.Fatal("view opened after shutdown")
				}
			case "remove":
				if err := os.Remove(filepath.Join(dir, "manifest.json")); err != nil {
					t.Fatal(err)
				}
				if _, err := m.ScanModules(); err != nil {
					t.Fatal(err)
				}
			case "change-to-url":
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("URL UI")) }))
				defer server.Close()
				data := `{"id":"static","name":"Static","type":"utility","command":"unused","ui":"` + server.URL + `"}`
				if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
				result, err := m.ScanModules()
				if err != nil || len(result.Issues) != 0 {
					t.Fatalf("reload: %+v %v", result, err)
				}
				view, err := m.GetModuleView(context.Background(), "static")
				if err != nil || !view.Ready || view.URL != server.URL {
					t.Fatalf("URL regression: %+v %v", view, err)
				}
			}
			client := &http.Client{Timeout: time.Second}
			response, err := client.Get(info.URL)
			if err == nil {
				response.Body.Close()
				t.Fatal("static server still running")
			}
		})
	}
}
