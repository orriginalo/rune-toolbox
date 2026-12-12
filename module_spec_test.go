package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestModuleSpecIsBundledAsStableFile(t *testing.T) {
	root := t.TempDir()
	first, err := prepareModuleSpec(root)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(first)
	if err != nil || len(data) == 0 || !bytes.Equal(data, bundledModuleSpec) {
		t.Fatal("export differs from bundled contract", err)
	}
	if filepath.Base(first) != "MODULE_SPEC.md" || !filepath.IsAbs(first) {
		t.Fatal("not a portable file attachment", first)
	}
	second, err := prepareModuleSpec(root)
	if err != nil || first != second {
		t.Fatal("same release did not reuse its file", err)
	}
	// The attachment is already materialized, not a delayed source-directory read.
	if err = os.WriteFile(first, []byte("corrupt cache"), 0600); err != nil {
		t.Fatal(err)
	}
	repaired, err := prepareModuleSpec(root)
	if err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(repaired)
	if err != nil || !bytes.Equal(data, bundledModuleSpec) {
		t.Fatal("stale cached contract was copied", err)
	}
}
