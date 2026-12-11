package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"
)

func (m *ModuleManager) startSnapshotServer() error {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	key := make([]byte, 32)
	if _, err = rand.Read(key); err != nil {
		listener.Close()
		return err
	}
	token := hex.EncodeToString(key)
	os.Setenv("TOOLBOX_SNAPSHOT_URL", "http://"+listener.Addr().String()+"/snapshot")
	os.Setenv("TOOLBOX_SNAPSHOT_TOKEN", token)
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/snapshot" || r.Host != listener.Addr().String() || r.Header.Get("Authorization") != "Bearer "+token || r.Header.Get("Origin") != "" {
			http.Error(w, "forbidden", 403)
			return
		}
		var input struct {
			Destination string `json:"destination"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&input); err != nil || input.Destination == "" {
			http.Error(w, "invalid destination", 400)
			return
		}
		if err := m.core.SnapshotData(input.Destination); err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
		fmt.Fprint(w, "ok")
	})}
	go server.Serve(listener)
	return nil
}
