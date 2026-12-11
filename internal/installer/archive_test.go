package installer

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func archiveFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), "module.zip")
	file, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(file)
	for name, body := range files {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = entry.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	file.Close()
	return name
}

const archiveManifest = `{"id":"rune-weather","name":"Weather","version":"0.1.0","type":"widget","overlay":{"entry":"overlay/index.html","width":300,"height":200}}`

func TestArchiveFindsNestedModuleWithoutImportingPrivateData(t *testing.T) {
	filename := archiveFixture(t, map[string]string{"release/download/rune-weather-main/manifest.json": archiveManifest, "release/download/rune-weather-main/overlay/index.html": "Weather UI", "release/download/rune-weather-main/config.json": "secret", "release/download/rune-weather-main/.data/private": "private", "release/README.txt": "outside"})
	dst := t.TempDir()
	module, err := ExtractArchive(context.Background(), filename, dst, func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	if module.ID != "rune-weather" {
		t.Fatal(module)
	}
	content, err := os.ReadFile(filepath.Join(dst, "overlay", "index.html"))
	if err != nil || string(content) != "Weather UI" {
		t.Fatal("wrong module root", err)
	}
	for _, name := range []string{"config.json", ".data", "release"} {
		if _, err = os.Stat(filepath.Join(dst, name)); !os.IsNotExist(err) {
			t.Fatal("unexpected private/outside file", name)
		}
	}
}
func TestArchiveRejectsAmbiguousAndUnsafePackages(t *testing.T) {
	for _, bad := range []string{"../outside.txt", "wrapper/../../outside", "/absolute", "C:\\outside", "safe/file:stream", "safe/CON.txt", "safe/trailing. ", "safe/./dot"} {
		t.Run(bad, func(t *testing.T) {
			filename := archiveFixture(t, map[string]string{"manifest.json": archiveManifest, bad: "bad"})
			if _, err := ExtractArchive(context.Background(), filename, t.TempDir(), func(string) {}); err == nil {
				t.Fatal("accepted unsafe ZIP", bad)
			}
		})
	}
	ambiguous := archiveFixture(t, map[string]string{"one/manifest.json": archiveManifest, "two/manifest.json": archiveManifest})
	if _, err := ExtractArchive(context.Background(), ambiguous, t.TempDir(), func(string) {}); err == nil || !strings.Contains(err.Error(), "несколько") {
		t.Fatal("ambiguous package", err)
	}
	collision := archiveFixture(t, map[string]string{"manifest.json": archiveManifest, "UI/index.html": "a", "ui/index.html": "b"})
	if _, err := ExtractArchive(context.Background(), collision, t.TempDir(), func(string) {}); err == nil {
		t.Fatal("case collision accepted")
	}
}
func TestArchiveCancellationAndSymlink(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	filename := archiveFixture(t, map[string]string{"manifest.json": archiveManifest})
	if _, err := ExtractArchive(ctx, filename, t.TempDir(), func(string) {}); err == nil {
		t.Fatal("cancelled import accepted")
	}
	linkZip := filepath.Join(t.TempDir(), "link.zip")
	file, _ := os.Create(linkZip)
	writer := zip.NewWriter(file)
	header := &zip.FileHeader{Name: "link"}
	header.SetMode(os.ModeSymlink | 0777)
	entry, _ := writer.CreateHeader(header)
	entry.Write([]byte("outside"))
	writer.Close()
	file.Close()
	if _, err := ExtractArchive(context.Background(), linkZip, t.TempDir(), func(string) {}); err == nil {
		t.Fatal("symlink accepted")
	}
}
