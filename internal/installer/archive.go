package installer

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
)

const maxArchiveFiles = 50000
const maxArchiveBytes uint64 = 4 << 30
const maxArchiveFileBytes uint64 = 2 << 30

type ArchiveModule struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Type    string `json:"type"`
}
type zipEntry struct {
	file *zip.File
	name string
}

func archivePath(raw string) (string, error) {
	name := strings.ReplaceAll(raw, "\\", "/")
	if strings.HasPrefix(name, "/") {
		return "", errors.New("абсолютный путь в ZIP")
	}
	name = strings.TrimSuffix(name, "/")
	parts := strings.Split(name, "/")
	if len(parts) > 32 || len(name) > 4096 {
		return "", errors.New("слишком длинный путь в ZIP")
	}
	for _, part := range parts {
		if part == "" || part == "." || part == ".." || strings.ContainsAny(part, ":<>\"|?*\x00") || strings.TrimRight(part, " .") != part {
			return "", fmt.Errorf("недопустимый путь ZIP: %s", raw)
		}
		for _, r := range part {
			if r < 32 {
				return "", errors.New("управляющий символ в пути ZIP")
			}
		}
		base := strings.ToUpper(strings.SplitN(part, ".", 2)[0])
		if base == "CON" || base == "PRN" || base == "AUX" || base == "NUL" || len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) && base[3] >= '1' && base[3] <= '9' {
			return "", errors.New("зарезервированное имя Windows в ZIP")
		}
	}
	return name, nil
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(b []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(b)
}

// ExtractArchive locates exactly one module, flattens only its outer wrappers,
// and writes to an empty staging directory. Activation belongs to ModuleManager.
func ExtractArchive(ctx context.Context, filename, destination string, log func(string), progress ...func(uint64, uint64)) (ArchiveModule, error) {
	var module ArchiveModule
	info, err := os.Stat(filename)
	if err != nil {
		return module, err
	}
	if !info.Mode().IsRegular() || info.Size() > int64(maxArchiveFileBytes) {
		return module, errors.New("ZIP должен быть обычным файлом размером не более 2 ГиБ")
	}
	archive, err := zip.OpenReader(filename)
	if err != nil {
		return module, fmt.Errorf("не удалось прочитать ZIP: %w", err)
	}
	defer archive.Close()
	if len(archive.File) > maxArchiveFiles {
		return module, errors.New("в ZIP более 50000 записей")
	}
	entries := make([]zipEntry, 0, len(archive.File))
	seen := map[string]*zip.File{}
	var total uint64
	manifests := []zipEntry{}
	for _, file := range archive.File {
		if err = ctx.Err(); err != nil {
			return module, err
		}
		name, err := archivePath(file.Name)
		if err != nil {
			return module, err
		}
		mode := file.Mode()
		if mode&os.ModeSymlink != 0 || !file.FileInfo().IsDir() && !mode.IsRegular() {
			return module, errors.New("ссылки и специальные файлы в ZIP не поддерживаются")
		}
		key := strings.ToLower(name)
		if previous := seen[key]; previous != nil {
			if previous.Name == file.Name && previous.FileInfo().IsDir() && file.FileInfo().IsDir() {
				continue
			}
			return module, fmt.Errorf("повторяющийся путь в ZIP: %s", name)
		}
		seen[key] = file
		if file.UncompressedSize64 > maxArchiveFileBytes || file.UncompressedSize64 > maxArchiveBytes-total {
			return module, errors.New("распакованный ZIP превышает лимит: 4 ГиБ суммарно, 2 ГиБ на файл")
		}
		total += file.UncompressedSize64
		entry := zipEntry{file, name}
		entries = append(entries, entry)
		if !file.FileInfo().IsDir() && path.Base(name) == "manifest.json" && file.UncompressedSize64 <= 1<<20 {
			reader, err := file.Open()
			if err != nil {
				return module, err
			}
			data, err := io.ReadAll(io.LimitReader(reader, (1<<20)+1))
			reader.Close()
			if err != nil {
				return module, err
			}
			var candidate ArchiveModule
			if json.Unmarshal(data, &candidate) == nil && identifier.MatchString(candidate.ID) && candidate.Name != "" && (candidate.Type == "widget" || candidate.Type == "utility" || candidate.Type == "service" || candidate.Type == "hybrid") {
				if _, err := archivePath(candidate.ID); err != nil {
					return module, fmt.Errorf("недопустимый id модуля: %w", err)
				}
				manifests = append(manifests, entry)
				if len(manifests) > 1 {
					return ArchiveModule{}, errors.New("в ZIP несколько модулей; упакуйте каждый модуль в отдельный архив")
				}
				module = candidate
			}
		}
	}
	if len(manifests) == 0 {
		return module, errors.New("в ZIP не найден manifest.json модуля Rune Toolbox")
	}
	if len(manifests) != 1 {
		return ArchiveModule{}, errors.New("в ZIP несколько модулей; упакуйте каждый модуль в отдельный архив")
	}
	prefix := strings.TrimSuffix(manifests[0].name, "manifest.json")
	if err = os.MkdirAll(destination, 0700); err != nil {
		return module, err
	}
	existing, err := os.ReadDir(destination)
	if err != nil {
		return module, err
	}
	if len(existing) != 0 {
		return module, errors.New("каталог распаковки должен быть пустым")
	}
	root, err := os.OpenRoot(destination)
	if err != nil {
		return module, err
	}
	defer root.Close()
	log(fmt.Sprintf("Найден %s v%s · %s", module.Name, module.Version, module.ID))
	var done, selectedBytes uint64
	for _, entry := range entries {
		if strings.HasPrefix(entry.name, prefix) && !archiveSkip(strings.TrimPrefix(entry.name, prefix)) {
			selectedBytes += entry.file.UncompressedSize64
		}
	}
	report := func(n uint64) {
		done += n
		if len(progress) > 0 && progress[0] != nil {
			progress[0](done, selectedBytes)
		}
	}
	report(0)
	count := 0
	for _, entry := range entries {
		if !strings.HasPrefix(entry.name, prefix) {
			continue
		}
		relative := strings.TrimPrefix(entry.name, prefix)
		if relative == "" {
			continue
		}
		if archiveSkip(relative) {
			continue
		}
		if err = ctx.Err(); err != nil {
			return module, err
		}
		if entry.file.FileInfo().IsDir() {
			if err = root.MkdirAll(relative, 0700); err != nil {
				return module, err
			}
			continue
		}
		if err = root.MkdirAll(path.Dir(relative), 0700); err != nil {
			return module, err
		}
		in, err := entry.file.Open()
		if err != nil {
			return module, err
		}
		mode := os.FileMode(0600)
		if entry.file.Mode()&0111 != 0 {
			mode = 0700
		}
		out, err := root.OpenFile(relative, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			in.Close()
			return module, err
		}
		n, copyErr := io.Copy(out, io.LimitReader(contextReader{ctx, &archiveProgressReader{reader: in, report: report}}, int64(entry.file.UncompressedSize64)+1))
		if copyErr == nil {
			copyErr = out.Sync()
		}
		closeErr := out.Close()
		in.Close()
		if copyErr != nil || closeErr != nil {
			return module, errors.Join(copyErr, closeErr)
		}
		if uint64(n) != entry.file.UncompressedSize64 {
			return module, errors.New("размер файла ZIP не совпадает с заявленным")
		}
		count++
	}
	log(fmt.Sprintf("Распаковано файлов: %d", count))
	return module, nil
}

func archiveSkip(relative string) bool {
	first := strings.Split(relative, "/")[0]
	return relative == "" || strings.EqualFold(first, ".data") || strings.EqualFold(first, ".git") || first == "__MACOSX" || relative == ".DS_Store" || strings.EqualFold(relative, "config.json") || strings.EqualFold(relative, ".toolbox.json")
}

type archiveProgressReader struct {
	reader io.Reader
	report func(uint64)
}

func (r *archiveProgressReader) Read(b []byte) (int, error) {
	n, err := r.reader.Read(b)
	if n > 0 {
		r.report(uint64(n))
	}
	return n, err
}
