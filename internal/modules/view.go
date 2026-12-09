package modules

import (
	"context"
	"fmt"
	"net"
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
	var source string
	if err == nil && record.manifest.UI != nil {
		source = *record.manifest.UI
	}
	m.operations.Unlock()
	if err != nil {
		return ViewInfo{}, err
	}
	parsed, err := url.Parse(source)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.User != nil {
		return ViewInfo{}, fmt.Errorf("module UI requires a local HTTP URL")
	}
	host := parsed.Hostname()
	ip := net.ParseIP(host)
	if host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return ViewInfo{}, fmt.Errorf("module UI must use localhost or a loopback address")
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
