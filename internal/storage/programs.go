package storage

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// CopyProgram copies a deployable tree, keeping SDK caches and personal data out.
func CopyProgram(src, dst string) error {
	return filepath.WalkDir(src, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, name)
		if err != nil {
			return err
		}
		if rel != "." && ((d.IsDir() && strings.HasPrefix(d.Name(), ".")) || d.Name() == ".git" || d.Name() == "node_modules" || d.Name() == ".venv" || d.Name() == "__pycache__" || d.Name() == ".data" || strings.Contains(d.Name(), "-previous-") || strings.Contains(d.Name(), "-next")) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if rel == "config.json" || rel == ".toolbox.json" {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fs.ErrInvalid
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0700)
		}
		if !d.Type().IsRegular() {
			return fs.ErrInvalid
		}
		return copyFile(name, target)
	})
}

func CopyDataSnapshot(src, dst string) error {
	return filepath.WalkDir(src, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, name)
		if err != nil {
			return err
		}
		normalized := filepath.ToSlash(rel)
		if normalized == "rune-backup/.data/operation.lock" || normalized == "rune-backup/.data/job.json" {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fs.ErrInvalid
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0700)
		}
		if !d.Type().IsRegular() {
			return fs.ErrInvalid
		}
		return copyFile(name, target)
	})
}
