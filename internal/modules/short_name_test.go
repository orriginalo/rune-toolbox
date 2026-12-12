package modules

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestManifestShortNameIsOptionalAndPreservesIdentity(t *testing.T) {
	for _, label := range []string{"", "Dota 2", "  Бэкапы  "} {
		var m Manifest
		data, _ := json.Marshal(map[string]any{"id": "backup", "name": "Rune Backup", "short_name": label, "type": "widget", "overlay": map[string]any{"entry": "overlay/index.html"}})
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatal(err)
		}
		if err := validateManifest(&m); err != nil {
			t.Fatal(err)
		}
		if m.ID != "backup" || m.Name != "Rune Backup" || m.ShortName != strings.TrimSpace(label) {
			t.Fatal(m)
		}
		encoded, _ := json.Marshal(m)
		if label == "" && strings.Contains(string(encoded), "short_name") {
			t.Fatal("optional label was serialized")
		}
		var snapshot Snapshot
		snapshot.Manifest = m
		if clone(snapshot).Manifest.ShortName != m.ShortName {
			t.Fatal("scan snapshot lost short_name")
		}
	}
	for _, label := range []string{"two\nlines", "two\tcolumns", strings.Repeat("я", 65)} {
		m := Manifest{ID: "backup", Name: "Rune Backup", ShortName: label, Type: "utility", Command: "unused"}
		if validateManifest(&m) == nil {
			t.Fatal("invalid short_name accepted")
		}
	}
}
