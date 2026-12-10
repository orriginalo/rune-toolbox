package modules

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSettingsCategoriesPreserveFlatConfig(t *testing.T) {
	for _, category := range []string{"", "Telegram"} {
		t.Run("category="+category, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, "categorized")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			manifest := Manifest{
				ID: "categorized", Name: "Categorized", Type: "utility", Command: "unused",
				SettingsSchema: []Field{
					{Key: "token", Label: "Token", Type: "password", Default: "", Category: category},
					{Key: "enabled", Label: "Enabled", Type: "toggle", Default: false},
				},
			}
			data, err := json.Marshal(manifest)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "manifest.json"), data, 0600); err != nil {
				t.Fatal(err)
			}
			manager, err := New(root, func(Event) {})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = manager.Shutdown() })
			result, err := manager.ScanModules()
			if err != nil || len(result.Issues) != 0 || len(result.Modules) != 1 {
				t.Fatalf("scan: %+v %v", result, err)
			}
			if result.Modules[0].Manifest.SettingsSchema[0].Category != category {
				t.Fatal("category lost during discovery")
			}
			if err := manager.SaveConfig("categorized", map[string]any{"token": "test-value", "enabled": true}); err != nil {
				t.Fatal(err)
			}
			data, err = os.ReadFile(filepath.Join(dir, "config.json"))
			if err != nil {
				t.Fatal(err)
			}
			var config map[string]any
			if err := json.Unmarshal(data, &config); err != nil {
				t.Fatal(err)
			}
			if len(config) != 2 || config["token"] != "test-value" || config["enabled"] != true {
				t.Fatalf("config must remain flat: %+v", config)
			}
		})
	}
}
