package main

import (
	"changeme/internal/modules"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSnapshotEndpointRequiresHostTokenAndOmitsActiveLock(t *testing.T) {
	t.Setenv("TOOLBOX_SNAPSHOT_URL", "")
	t.Setenv("TOOLBOX_SNAPSHOT_TOKEN", "")
	data := t.TempDir()
	os.MkdirAll(filepath.Join(data, "rune-notes", "notes"), 0700)
	os.WriteFile(filepath.Join(data, "rune-notes", "notes", "note.md"), []byte("saved note"), 0600)
	os.MkdirAll(filepath.Join(data, "rune-backup", ".data"), 0700)
	os.WriteFile(filepath.Join(data, "rune-backup", ".data", "operation.lock"), nil, 0600)
	core, err := modules.NewWithData(t.TempDir(), data, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer core.Shutdown()
	m := &ModuleManager{core: core}
	if err = m.startSnapshotServer(); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "snapshot")
	body, _ := json.Marshal(map[string]string{"destination": target})
	send := func(token, origin string) int {
		req, _ := http.NewRequest("POST", os.Getenv("TOOLBOX_SNAPSHOT_URL"), strings.NewReader(string(body)))
		req.Header.Set("Authorization", "Bearer "+token)
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		response, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		return response.StatusCode
	}
	if status := send("wrong", ""); status != 403 {
		t.Fatal(status)
	}
	if status := send(os.Getenv("TOOLBOX_SNAPSHOT_TOKEN"), "https://example.com"); status != 403 {
		t.Fatal(status)
	}
	if status := send(os.Getenv("TOOLBOX_SNAPSHOT_TOKEN"), ""); status != 200 {
		t.Fatal(status)
	}
	bytes, err := os.ReadFile(filepath.Join(target, "rune-notes", "notes", "note.md"))
	if err != nil || string(bytes) != "saved note" {
		t.Fatal("snapshot content", err)
	}
	if _, err = os.Stat(filepath.Join(target, "rune-backup", ".data", "operation.lock")); !os.IsNotExist(err) {
		t.Fatal("included active lock")
	}
}
