package modules

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type ViewInfo struct {
	URL   string `json:"url"`
	Ready bool   `json:"ready"`
}

// Probe the module UI locally before loading the frame during service startup.
func (m *Manager) GetModuleView(ctx context.Context, id string) (ViewInfo, error) {
	m.operations.Lock()
	record, err := m.lookup(id)
	if err != nil {
		m.operations.Unlock()
		return ViewInfo{}, err
	}
	if m.closed {
		m.operations.Unlock()
		return ViewInfo{}, fmt.Errorf("module manager is shutting down")
	}
	ui := record.manifest.UI
	if ui == nil {
		m.operations.Unlock()
		return ViewInfo{}, fmt.Errorf("module has no UI")
	}
	if err := ui.validate(); err != nil {
		m.operations.Unlock()
		return ViewInfo{}, err
	}
	if ui.Type == "static" {
		defer m.operations.Unlock()
		return m.staticModuleView(record)
	}
	m.mu.Lock()
	source, err := ui.configuredURL(record.state.Settings)
	m.mu.Unlock()
	m.operations.Unlock()
	if err != nil {
		return ViewInfo{}, err
	}
	parsed, err := url.Parse(source)
	if err != nil {
		return ViewInfo{}, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return ViewInfo{}, err
	}
	client := &http.Client{Timeout: 1500 * time.Millisecond, Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	info := ViewInfo{URL: parsed.String()}
	response, err := client.Do(request)
	if err != nil {
		return info, nil
	}
	defer response.Body.Close()
	info.Ready = response.StatusCode >= 200 && response.StatusCode < 400
	return info, nil
}
