package modules

import (
	"crypto/rand"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"time"
)

// Each module gets its own loopback origin, separate from the privileged host
// and other module UIs. Only the entry's public directory is served.
type staticView struct {
	server *http.Server
	root   *os.Root
	dir    string
	entry  string
	url    string
}

// Called with operations held, including during removal and shutdown.
func (m *Manager) closeStaticView(id string) {
	if view := m.views[id]; view != nil {
		_ = view.server.Close()
		_ = view.root.Close()
		delete(m.views, id)
	}
}

func (m *Manager) staticModuleView(record *record) (ViewInfo, error) {
	return m.staticViewFor(record.manifest.ID, record.dir, record.manifest.UI.Entry, false)
}
func (m *Manager) staticViewFor(id, dir, entry string, overlay bool) (ViewInfo, error) {
	if view := m.views[id]; view != nil {
		if view.dir == dir && view.entry == entry {
			if err := checkStaticEntry(view.root, path.Base(entry)); err != nil {
				return ViewInfo{}, err
			}
			return ViewInfo{URL: view.url, Ready: true}, nil
		}
		m.closeStaticView(id)
	}
	moduleRoot, err := os.OpenRoot(dir)
	if err != nil {
		return ViewInfo{}, fmt.Errorf("open module directory: %w", err)
	}
	root, err := moduleRoot.OpenRoot(path.Dir(entry))
	_ = moduleRoot.Close()
	if err != nil {
		return ViewInfo{}, fmt.Errorf("open static UI directory: %w", err)
	}
	if err := checkStaticEntry(root, path.Base(entry)); err != nil {
		_ = root.Close()
		return ViewInfo{}, err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		_ = root.Close()
		return ViewInfo{}, fmt.Errorf("start static UI server: %w", err)
	}
	host := listener.Addr().String()
	prefix := "/" + rand.Text() + "/"
	server := &http.Server{
		Handler:           overlayHandler(staticUIHandler(root, host, prefix), overlay, prefix, host),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	view := &staticView{server: server, root: root, dir: dir, entry: entry,
		url: "http://" + host + prefix + url.PathEscape(path.Base(entry))}
	m.views[id] = view
	go func() { _ = server.Serve(listener) }()
	return ViewInfo{URL: view.url, Ready: true}, nil
}

func checkStaticEntry(root *os.Root, name string) error {
	file, err := root.Open(name)
	if err != nil {
		return fmt.Errorf("open static UI entry: %w", err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("static UI entry must be a regular file")
	}
	return nil
}

func staticUIHandler(root *os.Root, host, prefix string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host || !strings.HasPrefix(r.URL.Path, prefix) {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(r.URL.Path, prefix)
		if !validAssetPath(name) {
			http.NotFound(w, r)
			return
		}
		file, err := root.Open(name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Origin-Agent-Cluster", "?1")
		http.ServeContent(w, r, info.Name(), info.ModTime(), file)
	})
}
