package updates

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

type quietHost struct{}

func (quietHost) Emit(string, ...any) bool                              { return false }
func (quietHost) OnEvent(string, func(any)) func()                      { return func() {} }
func (quietHost) OpenWindow(updater.WindowOptions) updater.WindowHandle { return nil }
func (quietHost) Quit()                                                 {}

func TestSignedReleaseDownloadAndTampering(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	payload, err := os.ReadFile(executable)
	if err != nil {
		t.Fatal(err)
	}
	pub, key, _ := ed25519.GenerateKey(rand.Reader)
	sum := sha256.Sum256(payload)
	signature := base64.StdEncoding.EncodeToString(ed25519.Sign(key, sum[:]))
	corrupt := false
	missingSignature := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("public download unexpectedly requires authentication")
		}
		switch r.URL.Path {
		case "/releases/latest":
			assets := []asset{{ID: 1, Name: "rune-toolbox-windows-amd64.exe", Size: int64(len(payload))}, {ID: 2, Name: "SHA256SUMS", Size: 110}, {ID: 99, Name: "RuneToolbox-9.0.0-windows-amd64-installer.exe", Size: 2}}
			if !missingSignature {
				assets = append(assets, asset{ID: 3, Name: "rune-toolbox-windows-amd64.exe.sig", Size: int64(len(signature))})
			}
			json.NewEncoder(w).Encode(release{Tag: "v9.0.0", Name: "New version", Assets: assets})
		case "/releases/assets/1":
			if corrupt {
				altered := append([]byte(nil), payload...)
				altered[len(altered)-1] ^= 1
				w.Write(altered)
			} else {
				w.Write(payload)
			}
		case "/releases/assets/2":
			fmt.Fprintf(w, "%s  rune-toolbox-windows-amd64.exe\n", hex.EncodeToString(sum[:]))
		case "/releases/assets/3":
			io.WriteString(w, signature)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	provider := NewGitHub(nil)
	provider.Base = server.URL
	provider.Client = server.Client()
	engine := updater.New(quietHost{})
	if err = engine.Init(updater.Config{CurrentVersion: "1.0.0", Providers: []updater.Provider{provider}, PublicKey: pub, Platform: "windows", Arch: "amd64", Window: updater.WindowNone}); err != nil {
		t.Fatal(err)
	}
	found, err := engine.Check(context.Background())
	if err != nil || found == nil {
		t.Fatal(err)
	}
	if found.Artifact.Filename != "rune-toolbox-windows-amd64.exe" {
		t.Fatal("installer selected as update")
	}
	if err = engine.DownloadAndInstall(context.Background()); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(engine.DownloadedPath())
	if err != nil || !bytes.Equal(data, payload) {
		t.Fatal("staged binary differs", err)
	}
	// Reusing the engine exercises staging disposal as well as fail-closed verification.
	corrupt = true
	if err = engine.DownloadAndInstall(context.Background()); err == nil {
		t.Fatal("tampered download accepted")
	}
	missingSignature = true
	if _, err = engine.Check(context.Background()); err == nil {
		t.Fatal("unsigned release accepted")
	}
}
func TestVersionAndMissingFeed(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{{"v0.22.0", "0.21.9", true}, {"0.21.0", "0.21.0", false}, {"0.9.9", "0.21.0", false}, {"1.0.0", "0.99.99", true}} {
		v, e := Newer(tc.a, tc.b)
		if e != nil || v != tc.want {
			t.Fatal(tc, e)
		}
	}
	if _, e := Newer("1.2.3-beta", "1.0.0"); e == nil {
		t.Fatal("prerelease accepted")
	}
	inaccessible := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "" || r.URL.Path == "/" {
			if !inaccessible {
				w.Write([]byte("{}"))
				return
			}
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	p := NewGitHub(nil)
	p.Base = server.URL
	p.Client = server.Client()
	if r, e := p.Check(context.Background(), updater.CheckRequest{CurrentVersion: "1.0.0", Platform: "windows", Arch: "amd64"}); e != nil || r != nil {
		t.Fatal("empty accessible feed not handled", e)
	}
	inaccessible = true
	if _, e := p.Check(context.Background(), updater.CheckRequest{}); e == nil || !strings.Contains(e.Error(), "недоступен") {
		t.Fatal("denied repository confused with no updates")
	}
}
func TestGitHubRedirectDoesNotLeakToken(t *testing.T) {
	received := ""
	cdn := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received = r.Header.Get("Authorization")
		w.Write([]byte("ok"))
	}))
	defer cdn.Close()
	api := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-secret" {
			t.Error("missing API authentication")
		}
		http.Redirect(w, r, cdn.URL, http.StatusFound)
	}))
	defer api.Close()
	p := NewGitHub(func(context.Context) (string, error) { return "test-secret", nil })
	redirect := p.Client.CheckRedirect
	p.Client = api.Client()
	p.Client.CheckRedirect = redirect
	p.Base = api.URL
	resp, e := p.get(context.Background(), "", true)
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if received != "" {
		t.Fatal("token leaked to CDN")
	}
}
