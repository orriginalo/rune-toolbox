package modules

import (
	"context"
	"net/http"
	"net/http/httptest"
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
