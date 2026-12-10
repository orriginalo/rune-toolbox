package modules

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"sync/atomic"
	"testing"
)

func TestModuleViewReadiness(t *testing.T) {
	var status atomic.Int32
	status.Store(http.StatusOK)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Error("UI probe must use GET")
		}
		w.WriteHeader(int(status.Load()))
	}))
	defer server.Close()
	manager, err := New(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	source := server.URL
	manager.records["view"] = &record{manifest: Manifest{ID: "view", UI: &ModuleUI{URL: source}}}
	result, err := manager.GetModuleView(context.Background(), "view")
	if err != nil || !result.Ready || result.URL != source {
		t.Fatalf("view: %+v %v", result, err)
	}
	status.Store(http.StatusServiceUnavailable)
	result, err = manager.GetModuleView(context.Background(), "view")
	if err != nil || result.Ready {
		t.Fatalf("unavailable view: %+v %v", result, err)
	}
	manager.records["view"].manifest.UI.URL = "https://example.com/"
	if _, err := manager.GetModuleView(context.Background(), "view"); err == nil {
		t.Fatal("non-local UI accepted")
	}
}

func TestModuleViewConfiguredPort(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	parsed, _ := url.Parse(server.URL)
	_, portString, _ := net.SplitHostPort(parsed.Host)
	port, _ := strconv.Atoi(portString)
	manager, err := New(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	ui := &ModuleUI{Type: "url", URL: "http://127.0.0.1:8000", PortSetting: "port"}
	manager.records["view"] = &record{
		manifest: Manifest{ID: "view", UI: ui},
		state:    State{Settings: map[string]any{"port": float64(port)}},
	}
	result, err := manager.GetModuleView(context.Background(), "view")
	if err != nil || !result.Ready || result.URL != server.URL {
		t.Fatalf("configured view: %+v %v", result, err)
	}
	for _, value := range []any{nil, "8000", 0.0, 65536.0, 8000.5} {
		if _, err := ui.configuredURL(map[string]any{"port": value}); err == nil {
			t.Fatalf("invalid port accepted: %v", value)
		}
	}
}
