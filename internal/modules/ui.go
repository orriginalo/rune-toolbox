package modules

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"path"
	"strconv"
	"strings"
)

// ModuleUI accepts a URL string, a configured URL descriptor, or a static UI.
// JSON preserves the manifest's string/object representation.
type ModuleUI struct {
	Type        string `json:"type"`
	Entry       string `json:"entry"`
	URL         string `json:"url,omitempty"`
	PortSetting string `json:"port_setting,omitempty"`
}

func (u *ModuleUI) UnmarshalJSON(data []byte) error {
	*u = ModuleUI{}
	if len(data) > 0 && data[0] == '"' {
		return json.Unmarshal(data, &u.URL)
	}
	type descriptor ModuleUI
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode((*descriptor)(u)); err != nil {
		return err
	}
	if u.Type == "" {
		return fmt.Errorf("module UI descriptor requires a type")
	}
	return nil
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
		if u.URL != "" || u.PortSetting != "" || !validAssetPath(u.Entry) || path.Dir(u.Entry) == "." {
			return fmt.Errorf("static UI entry must be inside a dedicated subdirectory, e.g. ui/index.html")
		}
		ext := strings.ToLower(path.Ext(u.Entry))
		if ext != ".html" && ext != ".htm" {
			return fmt.Errorf("static UI entry must be an HTML file")
		}
		return nil
	}
	if (u.Type != "" && u.Type != "url") || u.Entry != "" || (u.Type == "" && u.PortSetting != "") {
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

func (u ModuleUI) configuredURL(settings map[string]any) (string, error) {
	if u.PortSetting == "" {
		return u.URL, nil
	}
	port, ok := settings[u.PortSetting].(float64)
	if !ok || port < 1 || port > 65535 || port != float64(int(port)) {
		return "", fmt.Errorf("UI port setting %q must be an integer from 1 to 65535", u.PortSetting)
	}
	parsed, err := url.Parse(u.URL)
	if err != nil {
		return "", err
	}
	parsed.Host = net.JoinHostPort(parsed.Hostname(), strconv.Itoa(int(port)))
	return parsed.String(), nil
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
