package modules

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func textFixture(t *testing.T) (*Manager, string) {
	m, _, _, _ := fixture(t, "utility")
	dir := filepath.Join(t.TempDir(), "notes")
	r := m.records["fixture"]
	r.manifest.Overlay = &Overlay{Entry: "overlay/index.html"}
	r.manifest.SettingsSchema = append(r.manifest.SettingsSchema, Field{Key: "notes_dir", Label: "Notes", Type: "path", Mode: "dir", Default: dir})
	r.state.Settings["notes_dir"] = dir
	return m, dir
}
func TestTextFileLifecycleAndConflicts(t *testing.T) {
	m, dir := textFixture(t)
	files, err := m.ListOverlayTextFiles("fixture")
	if err != nil || len(files) != 0 {
		t.Fatal(files, err)
	}
	path, err := m.SaveOverlayText("fixture", dir, "Заметка.md", "first")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "other.txt"), []byte("other"), 0600); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "ignored.json"), []byte("secret"), 0600)
	os.Mkdir(filepath.Join(dir, "folder.md"), 0700)
	files, err = m.ListOverlayTextFiles("fixture")
	if err != nil || len(files) != 2 {
		t.Fatal(files, err)
	}
	doc, err := m.ReadOverlayTextFile("fixture", "Заметка.md")
	if err != nil || doc.Content != "first" || doc.UpdatedAt == "" {
		t.Fatal(doc, err)
	}
	saved, err := m.SaveOverlayText("fixture", dir, "Заметка.md", "second", TextSaveOptions{Overwrite: true, ExpectedUpdatedAt: &doc.UpdatedAt})
	if err != nil || saved != path {
		t.Fatal(saved, err)
	}
	current, err := m.ReadOverlayTextFile("fixture", "Заметка.md")
	if err != nil || current.Content != "second" {
		t.Fatal(current, err)
	}
	bad := "old"
	if _, err = m.SaveOverlayText("fixture", dir, "Заметка.md", "lost", TextSaveOptions{Overwrite: true, ExpectedUpdatedAt: &bad}); err == nil {
		t.Fatal("stale write accepted")
	}
	if err = m.DeleteOverlayTextFile("fixture", "Заметка.md", &bad); err == nil {
		t.Fatal("stale delete accepted")
	}
	data, _ := os.ReadFile(path)
	if string(data) != "second" {
		t.Fatal("failed save changed file")
	}
	if err = m.DeleteOverlayTextFile("fixture", "Заметка.md", &current.UpdatedAt); err != nil {
		t.Fatal(err)
	}
	if _, err = m.ReadOverlayTextFile("fixture", "Заметка.md"); err == nil {
		t.Fatal("deleted file read")
	}
	if _, err = m.SaveOverlayText("fixture", dir, "Заметка.md", "resurrect", TextSaveOptions{Overwrite: true, ExpectedUpdatedAt: &current.UpdatedAt}); err == nil {
		t.Fatal("deleted file resurrected by stale writer")
	}
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".rune-note-") {
			t.Fatal("temporary file leaked")
		}
	}
}
func TestTextFilesRejectEscapesAndLinks(t *testing.T) {
	m, dir := textFixture(t)
	os.MkdirAll(dir, 0700)
	for _, name := range []string{"../outside.md", "C:note.md", "sub/note.md", "sub\\note.txt", ".hidden.md", "bad.exe", "CON.md", "a\x00.md", "a?.txt"} {
		if _, err := m.ReadOverlayTextFile("fixture", name); err == nil {
			t.Fatal("read accepted", name)
		}
		if err := m.DeleteOverlayTextFile("fixture", name, nil); err == nil {
			t.Fatal("delete accepted", name)
		}
		if _, err := m.SaveOverlayText("fixture", dir, name, "text", TextSaveOptions{Overwrite: true}); err == nil {
			t.Fatal("write accepted", name)
		}
	}
	outside := filepath.Join(t.TempDir(), "outside.md")
	os.WriteFile(outside, []byte("outside"), 0600)
	link := filepath.Join(dir, "link.md")
	if err := os.Symlink(outside, link); err == nil {
		if _, err = m.ReadOverlayTextFile("fixture", "link.md"); err == nil {
			t.Fatal("link read")
		}
		if err = m.DeleteOverlayTextFile("fixture", "link.md", nil); err == nil {
			t.Fatal("link delete")
		}
		if _, err = m.SaveOverlayText("fixture", dir, "link.md", "changed", TextSaveOptions{Overwrite: true}); err == nil {
			t.Fatal("link write")
		}
		data, _ := os.ReadFile(outside)
		if string(data) != "outside" {
			t.Fatal("external file changed")
		}
	}
	if _, err := m.SaveOverlayText("fixture", filepath.Dir(outside), "x.md", "bad"); err == nil {
		t.Fatal("unapproved dir write")
	}
	if _, err := m.SaveOverlayText("fixture", dir, "large.md", strings.Repeat("x", maximumTextFile+1), TextSaveOptions{Overwrite: true}); err == nil {
		t.Fatal("large write accepted")
	}
}
