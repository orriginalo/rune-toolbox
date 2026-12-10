package modules

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"path"
	"strings"
)

// ModuleUI accepts the original URL string or a static UI descriptor.
// URL stays internal; JSON preserves the manifest's string/object representation.
type ModuleUI struct {
	Type  string `json:"type"`
	Entry string `json:"entry"`
	URL   string `json:"-"`
}

func (u *ModuleUI) UnmarshalJSON(data []byte) error {
	*u = ModuleUI{}
	if len(data) > 0 && data[0] == '"' {
		return json.Unmarshal(data, &u.URL)
	}
	type descriptor ModuleUI
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode((*descriptor)(u))
}

func (u ModuleUI) MarshalJSON() ([]byte, error) {
	if u.Type == "" {
		return json.Marshal(u.URL)
	}
	type descriptor ModuleUI
	return json.Marshal(descriptor(u))
}

func (u ModuleUI) validate() error {
	if u.Type == "static" {
		if !validAssetPath(u.Entry) || path.Dir(u.Entry) == "." {
			return fmt.Errorf("static UI entry must be inside a dedicated subdirectory, e.g. ui/index.html")
		}
		ext := strings.ToLower(path.Ext(u.Entry))
		if ext != ".html" && ext != ".htm" {
			return fmt.Errorf("static UI entry must be an HTML file")
		}
		return nil
	}
	if u.Type != "" || u.Entry != "" {
		return fmt.Errorf("unknown module UI type %q", u.Type)
	}
	parsed, err := url.Parse(u.URL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.User != nil {
		return fmt.Errorf("module UI requires a local HTTP(S) URL or a static descriptor")
	}
	ip := net.ParseIP(parsed.Hostname())
	if parsed.Hostname() != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return fmt.Errorf("module UI must use localhost or a loopback address")
	}
	return nil
}

func validAssetPath(name string) bool {
	if !fs.ValidPath(name) || strings.ContainsAny(name, "\\:\x00") {
		return false
	}
	for _, component := range strings.Split(name, "/") {
		if strings.HasPrefix(component, ".") {
			return false
		}
	}
	return true
}
