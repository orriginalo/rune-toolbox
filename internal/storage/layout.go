// Package storage defines the shared on-disk contract, independent of Wails.
package storage

import (
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

type Layout struct{ Root string }

func Open() (Layout, error) {
	root := os.Getenv("RUNE_HOME")
	if root == "" {
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			var err error
			base, err = os.UserCacheDir()
			if err != nil {
				return Layout{}, err
			}
		}
		root = filepath.Join(base, "runedeluxe")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return Layout{}, err
	}
	l := Layout{root}
	for _, p := range []string{l.Data(), l.Programs(), filepath.Join(root, "cache")} {
		if err = os.MkdirAll(p, 0700); err != nil {
			return l, err
		}
	}
	return l, nil
}
func (l Layout) Data() string            { return filepath.Join(l.Root, "data") }
func (l Layout) Programs() string        { return filepath.Join(l.Root, "programs") }
func (l Layout) Module(id string) string { return filepath.Join(l.Data(), id) }

// CopyMissing migrates regular files only, never replaces destination data and
// rejects links rather than following them outside a source tree. Originals stay.
func CopyMissing(src, dst string) error {
	info, err := os.Lstat(src)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("migration refuses symlink: %s", src)
	}
	if info.IsDir() {
		return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(src, path)
			if err != nil {
				return err
			}
			if d.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("migration refuses symlink: %s", path)
			}
			target := filepath.Join(dst, rel)
			if d.IsDir() {
				return os.MkdirAll(target, 0700)
			}
			if !d.Type().IsRegular() {
				return fmt.Errorf("not a regular file: %s", path)
			}
			return copyFile(path, target)
		})
	}
	return copyFile(src, dst)
}
func copyFile(src, dst string) error {
	for p := dst; ; p = filepath.Dir(p) {
		info, err := os.Lstat(p)
		if err == nil && info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("destination symlink: %s", p)
		}
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if filepath.Dir(p) == p {
			break
		}
	}

	if _, err := os.Lstat(dst); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.CreateTemp(filepath.Dir(dst), ".migrate-*")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	hash := sha256.New()
	_, err = io.Copy(io.MultiWriter(out, hash), in)
	if err == nil {
		err = out.Sync()
	}
	closeErr := out.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	check, err := os.Open(out.Name())
	if err != nil {
		return err
	}
	h := sha256.New()
	_, err = io.Copy(h, check)
	check.Close()
	if err != nil {
		return err
	}
	if string(h.Sum(nil)) != string(hash.Sum(nil)) {
		return fmt.Errorf("migration checksum mismatch")
	}
	// Link publishes without replacing a concurrently created destination.
	err = os.Link(out.Name(), dst)
	if os.IsExist(err) {
		return nil
	}
	return err
}
