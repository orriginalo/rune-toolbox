package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrationPreservesCentralAndOriginal(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(src, "config.json"), []byte("old"), 0600)
	os.WriteFile(filepath.Join(dst, "config.json"), []byte("new"), 0600)
	os.Mkdir(filepath.Join(src, ".data"), 0700)
	os.WriteFile(filepath.Join(src, ".data", "note"), []byte("personal"), 0600)
	if err := CopyMissing(src, dst); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{filepath.Join(src, ".data", "note"), filepath.Join(dst, ".data", "note")} {
		b, err := os.ReadFile(p)
		if err != nil || string(b) != "personal" {
			t.Fatal(p, err)
		}
	}
	b, _ := os.ReadFile(filepath.Join(dst, "config.json"))
	if string(b) != "new" {
		t.Fatal("overwrote central config")
	}
}
func TestLayoutIsolatedOverride(t *testing.T) {
	root := t.TempDir()
	t.Setenv("RUNE_HOME", root)
	layout, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	if layout.Module("rune-notes") != filepath.Join(root, "data", "rune-notes") {
		t.Fatal(layout)
	}
}
