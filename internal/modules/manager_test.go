package modules

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// This test binary is also the module fixture, exercising the real exec path.
func TestModuleWorker(t *testing.T) {
	if os.Getenv("TOOLBOX_MODULE_DIR") == "" {
		return
	}
	args := os.Args
	mode := args[len(args)-1]
	if mode == "payload" {
		fmt.Println(os.Getenv("TOOLBOX_PAYLOAD"))
		os.Exit(0)
	}
	if mode == "failure" {
		fmt.Println(`@@HUB:{"type":"status","state":"err","text":"Port already in use"}`)
		os.Exit(1)
	}
	if mode == "child" {
		_ = os.WriteFile("child.pid", []byte(fmt.Sprint(os.Getpid())), 0600)
		for {
			time.Sleep(time.Second)
		}
	}
	if mode == "service" {
		child := exec.Command(os.Args[0], "-test.run=TestModuleWorker", "--", "child")
		child.Dir = os.Getenv("TOOLBOX_MODULE_DIR")
		child.Env = os.Environ()
		if err := child.Start(); err != nil {
			os.Exit(3)
		}
		_ = os.WriteFile("parent.pid", []byte(fmt.Sprint(os.Getpid())), 0600)
		fmt.Println("service online")
		for {
			time.Sleep(time.Second)
		}
	}
	cwd, _ := os.Getwd()
	if cwd != os.Getenv("TOOLBOX_MODULE_DIR") || !filepath.IsAbs(os.Getenv("TOOLBOX_CONFIG")) {
		os.Exit(4)
	}
	data, err := os.ReadFile(os.Getenv("TOOLBOX_CONFIG"))
	if err != nil || !strings.Contains(string(data), "test-secret") {
		os.Exit(5)
	}
	fmt.Println("ordinary output")
	fmt.Fprintln(os.Stderr, "stderr output")
	fmt.Println(`@@HUB:{"type":"progress","percent":45,"message":"Copying files"}`)
	fmt.Println(`@@HUB:{"type":"status","state":"ok","text":"Synced"}`)
	fmt.Println(`@@HUB:{"type":"notify","level":"info","title":"Done","body":"14 files"}`)
	time.Sleep(100 * time.Millisecond)
	fmt.Println(`@@HUB:{"type":"progress","percent":100,"message":"Complete"}`)
	os.Exit(0)
}

func fixture(t *testing.T, kind string) (*Manager, string, *[]Event, *sync.Mutex) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "fixture")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	name := "worker"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if err := os.WriteFile(filepath.Join(dir, name), data, 0700); err != nil {
		t.Fatal(err)
	}
	manifest := Manifest{
		ID: "fixture", Name: "Fixture", Type: kind, Command: "./" + name,
		DefaultArgs:    []string{"-test.run=TestModuleWorker", "--"},
		Actions:        []Action{{ID: "run", Label: "Run", Style: "primary", Args: []string{"action"}}},
		SettingsSchema: []Field{{Key: "token", Label: "Token", Type: "password", Default: "test-secret"}},
	}
	if kind != "utility" {
		manifest.DefaultArgs = append(manifest.DefaultArgs, "service")
	}
	data, _ = json.Marshal(manifest)
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	events := []Event{}
	lock := &sync.Mutex{}
	manager, err := New(root, func(event Event) { lock.Lock(); events = append(events, event); lock.Unlock() })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := manager.Shutdown(); err != nil {
			t.Error(err)
		}
	})
	result, err := manager.ScanModules()
	if err != nil || len(result.Modules) != 1 || len(result.Issues) > 0 {
		t.Fatalf("scan: %+v %v", result, err)
	}
	return manager, dir, &events, lock
}

func TestWebServiceStartsPendingUntilReadyStatus(t *testing.T) {
	manager, _, events, lock := fixture(t, "service")
	manager.records["fixture"].manifest.UI = &ModuleUI{URL: "http://localhost:8000"}
	if err := manager.StartService("fixture"); err != nil {
		t.Fatal(err)
	}
	lock.Lock()
	var initial *State
	for _, event := range *events {
		if event.State != nil && event.State.Running {
			initial = event.State
			break
		}
	}
	lock.Unlock()
	if initial == nil || initial.Status.State != "warn" || initial.Status.Text != "Запускается" {
		t.Fatalf("unexpected initial state: %+v", initial)
	}
	manager.mu.Lock()
	record := manager.records["fixture"]
	run := record.service
	manager.mu.Unlock()
	manager.consume(record, run, `@@HUB:{"type":"status","state":"warn","text":"Запуск"}`, false)
	manager.consume(record, run, `@@HUB:{"type":"status","state":"ok","text":"Доступен"}`, false)
	manager.mu.Lock()
	status := record.state.Status
	manager.mu.Unlock()
	if status.State != "ok" || status.Text != "Доступен" {
		t.Fatalf("readiness status was not applied: %+v", status)
	}
}
func waitFor(t *testing.T, predicate func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if predicate() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("condition timed out")
}
func TestActionIPCAndConfig(t *testing.T) {
	manager, dir, events, lock := fixture(t, "utility")
	if err := manager.RunAction("fixture", "missing"); err == nil {
		t.Fatal("unknown action accepted")
	}
	if err := manager.RunAction("fixture", "run"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		manager.mu.Lock()
		defer manager.mu.Unlock()
		return manager.records["fixture"].action == nil
	})
	manager.mu.Lock()
	state := clone(manager.records["fixture"].state)
	manager.mu.Unlock()
	if state.Status.Text != "Synced" || state.Progress.Percent != 100 || state.Progress.Running {
		t.Fatalf("state: %+v", state)
	}
	if len(state.Logs) != 2 {
		t.Fatalf("IPC leaked into logs: %+v", state.Logs)
	}
	lock.Lock()
	notified := false
	for _, event := range *events {
		if event.Notification != nil && event.Notification.Title == "Done" {
			notified = true
		}
	}
	lock.Unlock()
	if !notified {
		t.Fatal("notification missing")
	}
	if err := manager.SaveConfig("fixture", map[string]any{"token": "new-secret"}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "config.json"))
	if !strings.Contains(string(data), "new-secret") {
		t.Fatal("config did not persist")
	}
	if err := manager.SaveConfig("fixture", map[string]any{"token": 42}); err == nil {
		t.Fatal("invalid setting accepted")
	}
	if err := manager.ClearLogs("fixture"); err != nil {
		t.Fatal(err)
	}
	result, _ := manager.ScanModules()
	if len(result.Modules[0].State.Logs) != 0 {
		t.Fatal("cleared logs reappeared")
	}
}
func TestServiceRestartAndShutdown(t *testing.T) {
	manager, dir, _, _ := fixture(t, "service")
	if err := manager.StartService("fixture"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return fileExists(filepath.Join(dir, "child.pid")) })
	first, _ := os.ReadFile(filepath.Join(dir, "parent.pid"))
	if err := manager.SaveConfig("fixture", map[string]any{"token": "next"}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		next, _ := os.ReadFile(filepath.Join(dir, "parent.pid"))
		return len(next) > 0 && string(next) != string(first)
	})
	if err := manager.StopService("fixture"); err != nil {
		t.Fatal(err)
	}
	manager.mu.Lock()
	running := manager.records["fixture"].state.Running
	manager.mu.Unlock()
	if running {
		t.Fatal("service remained running")
	}
	if err := manager.StartService("fixture"); err != nil {
		t.Fatal(err)
	}
	if err := manager.Shutdown(); err != nil {
		t.Fatal(err)
	}
	if err := manager.StartService("fixture"); err == nil {
		t.Fatal("start accepted after shutdown")
	}
}
func TestScanIsolationAndConcurrentCalls(t *testing.T) {
	manager, dir, _, _ := fixture(t, "utility")
	bad := filepath.Join(filepath.Dir(dir), "broken")
	_ = os.Mkdir(bad, 0700)
	_ = os.WriteFile(filepath.Join(bad, "manifest.json"), []byte("{"), 0600)
	result, err := manager.ScanModules()
	if err != nil || len(result.Modules) != 1 || len(result.Issues) != 1 {
		t.Fatalf("scan isolation: %+v %v", result, err)
	}
	var group sync.WaitGroup
	for i := 0; i < 8; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			_, _ = manager.ScanModules()
			_ = manager.SaveConfig("fixture", map[string]any{"token": "test-secret"})
		}()
	}
	group.Wait()
	if _, err := confinedPath(dir, "../broken/manifest.json"); err == nil {
		t.Fatal("escaping asset path accepted")
	}
}

func TestSpecificFailureStatusSurvivesProcessExit(t *testing.T) {
	manager, _, _, _ := fixture(t, "utility")
	manager.records["fixture"].manifest.Actions[0].Args = []string{"failure"}
	if err := manager.RunAction("fixture", "run"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		manager.mu.Lock()
		defer manager.mu.Unlock()
		return manager.records["fixture"].action == nil
	})
	manager.mu.Lock()
	status := manager.records["fixture"].state.Status
	manager.mu.Unlock()
	if status.State != "err" || status.Text != "Port already in use" {
		t.Fatalf("status was replaced: %+v", status)
	}
}
