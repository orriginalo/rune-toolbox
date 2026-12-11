// Developer deployment helper; recovery kits use the standalone backup binary.
package main

import (
	"changeme/internal/storage"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

func main() {
	executable := flag.String("exe", "bin/release/rune-toolbox.exe", "Production executable")
	modules := flag.String("modules", "../modules", "Legacy/source module root")
	flag.Parse()
	if err := install(*executable, *modules); err != nil {
		log.Fatal(err)
	}
}
func install(executable, moduleRoot string) error {
	layout, err := storage.Open()
	if err != nil {
		return err
	}
	lease, err := layout.Lease(true)
	if err != nil {
		return fmt.Errorf("закройте Toolbox перед установкой: %w", err)
	}
	defer lease.Close()
	stamp := time.Now().Format("20060102-150405.000000000")
	previous := filepath.Join(layout.Root, "cache", "previous", stamp)
	entries, err := os.ReadDir(moduleRoot)
	if err != nil {
		return err
	}
	root := filepath.Join(layout.Programs(), "modules")
	if err = os.MkdirAll(root, 0700); err != nil {
		return err
	}
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "pulse-radar" {
			continue
		}
		src := filepath.Join(moduleRoot, entry.Name())
		bytes, err := os.ReadFile(filepath.Join(src, "manifest.json"))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		var manifest struct {
			ID string `json:"id"`
		}
		if err = json.Unmarshal(bytes, &manifest); err != nil {
			return err
		}
		if manifest.ID != entry.Name() {
			return fmt.Errorf("module directory/id mismatch: %s", entry.Name())
		}
		if _, statErr := os.Stat(filepath.Join(layout.Module(entry.Name()), ".migration-v1.json")); os.IsNotExist(statErr) {
			for _, part := range []string{"config.json", ".toolbox.json", ".data"} {
				if err = storage.CopyMissing(filepath.Join(src, part), filepath.Join(layout.Module(entry.Name()), part)); err != nil {
					return err
				}
			}
		} else if statErr != nil {
			return statErr
		}

		stage, err := os.MkdirTemp(root, ".deploy-*")
		if err != nil {
			return err
		}
		if err = storage.CopyProgram(src, stage); err != nil {
			os.RemoveAll(stage)
			return err
		}
		target := filepath.Join(root, entry.Name())
		old := filepath.Join(previous, "modules", entry.Name())
		hadOld := false
		if _, err = os.Stat(target); err == nil {
			if err = os.MkdirAll(filepath.Dir(old), 0700); err != nil {
				return err
			}
			if err = os.Rename(target, old); err != nil {
				return err
			}
			hadOld = true
		}
		if err = os.Rename(stage, target); err != nil {
			if hadOld {
				_ = os.Rename(old, target)
			}
			return err
		}
	}
	target := filepath.Join(layout.Programs(), "rune-toolbox", "rune-toolbox.exe")
	if err = os.MkdirAll(filepath.Dir(target), 0700); err != nil {
		return err
	}
	stage, err := os.CreateTemp(filepath.Dir(target), ".deploy-*.exe")
	if err != nil {
		return err
	}
	name := stage.Name()
	stage.Close()
	os.Remove(name)
	defer os.Remove(name)
	if err = storage.CopyMissing(executable, name); err != nil {
		return err
	}
	hash := func(path string) ([32]byte, error) {
		f, err := os.Open(path)
		if err != nil {
			return [32]byte{}, err
		}
		defer f.Close()
		h := sha256.New()
		_, err = io.Copy(h, f)
		var sum [32]byte
		copy(sum[:], h.Sum(nil))
		return sum, err
	}
	a, err := hash(executable)
	if err != nil {
		return err
	}
	b, err := hash(name)
	if err != nil {
		return err
	}
	if a != b {
		return fmt.Errorf("executable checksum mismatch")
	}
	old := filepath.Join(previous, "rune-toolbox.exe")
	if _, err = os.Stat(target); err == nil {
		if err = os.MkdirAll(previous, 0700); err != nil {
			return err
		}
		if err = os.Rename(target, old); err != nil {
			return err
		}
	}
	if err = os.Rename(name, target); err != nil {
		_ = os.Rename(old, target)
		return err
	}
	fmt.Println("Installed:", target)
	fmt.Println("Data:", layout.Data())
	fmt.Println("Previous runtime:", previous)
	return nil
}
