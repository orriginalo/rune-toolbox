package installer

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestGitHubURLs(t *testing.T) {
	for _, raw := range []string{"file:///tmp/x", "https://github.com.evil/a/b", "https://user:pass@github.com/a/b", "https://github.com/a/b/tree/main", "https://github.com/a/../b", "https://github.com/a/b?token=secret"} {
		if _, err := GitHubRepository(raw); err == nil {
			t.Fatal("accepted", raw)
		}
	}
	if got, err := GitHubRepository("https://github.com/orriginalo/rune-backup.git"); err != nil || got != "https://github.com/orriginalo/rune-backup" {
		t.Fatal(got, err)
	}
}
func TestBuildCopiesOnlyDeclaredRuntime(t *testing.T) {
	src, dst := t.TempDir(), filepath.Join(t.TempDir(), "runtime")
	for name, value := range map[string]string{"manifest.json": "{}", "module.build.json": "{}", "app.exe": "runtime", "config.json": "secret"} {
		os.WriteFile(filepath.Join(src, name), []byte(value), 0600)
	}
	plan := &Plan{Directory: src, Repository: "https://github.com/a/b", Commit: "abc", Recipe: Recipe{Artifacts: []Artifact{{"app.exe", "app.exe"}}}}
	if err := Build(context.Background(), plan, dst, func(string) {}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dst, "config.json")); !os.IsNotExist(err) {
		t.Fatal("copied private config")
	}
	if _, err := os.Stat(filepath.Join(dst, "app.exe")); err != nil {
		t.Fatal(err)
	}
}
func TestFailedBuildDoesNotPublishArtifacts(t *testing.T) {
	src, dst := t.TempDir(), filepath.Join(t.TempDir(), "runtime")
	plan := &Plan{Directory: src, Recipe: Recipe{Steps: []Command{{Command: "tool-that-does-not-exist"}}, Artifacts: []Artifact{{"app.exe", "app.exe"}}}}
	if err := Build(context.Background(), plan, dst, func(string) {}); err == nil {
		t.Fatal("expected build failure")
	}
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Fatal("published failed build")
	}
}
