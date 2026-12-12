//go:build windows

package main

import (
	"encoding/binary"
	"fmt"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

var fileClipboardUser = windows.NewLazySystemDLL("user32.dll")
var fileClipboardKernel = windows.NewLazySystemDLL("kernel32.dll")

func fileDropBytes(path string) ([]byte, error) {
	wide, err := windows.UTF16FromString(path)
	if err != nil {
		return nil, err
	}
	wide = append(wide, 0) // double-null terminated list, including Unicode paths
	data := make([]byte, 20+len(wide)*2)
	binary.LittleEndian.PutUint32(data, 20)     // DROPFILES.pFiles
	binary.LittleEndian.PutUint32(data[16:], 1) // DROPFILES.fWide
	for i, c := range wide {
		binary.LittleEndian.PutUint16(data[20+i*2:], c)
	}
	return data, nil
}

func clipboardMemory(data []byte) (uintptr, error) {
	handle, _, err := fileClipboardKernel.NewProc("GlobalAlloc").Call(2, uintptr(len(data))) // GMEM_MOVEABLE
	if handle == 0 {
		return 0, fmt.Errorf("GlobalAlloc: %w", err)
	}
	pointer, _, err := fileClipboardKernel.NewProc("GlobalLock").Call(handle)
	if pointer == 0 {
		fileClipboardKernel.NewProc("GlobalFree").Call(handle)
		return 0, fmt.Errorf("GlobalLock: %w", err)
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(pointer)), len(data)), data)
	fileClipboardKernel.NewProc("GlobalUnlock").Call(handle)
	return handle, nil
}

func copyFileToClipboard(owner uintptr, path string) error {
	if owner == 0 {
		return fmt.Errorf("окно Toolbox ещё не готово")
	}
	data, err := fileDropBytes(path)
	if err != nil {
		return err
	}
	files, err := clipboardMemory(data)
	if err != nil {
		return err
	}
	defer func() {
		if files != 0 {
			fileClipboardKernel.NewProc("GlobalFree").Call(files)
		}
	}()
	effect, err := clipboardMemory([]byte{1, 0, 0, 0}) // DROPEFFECT_COPY, never cut/move
	if err != nil {
		return err
	}
	defer func() {
		if effect != 0 {
			fileClipboardKernel.NewProc("GlobalFree").Call(effect)
		}
	}()
	name, _ := windows.UTF16PtrFromString("Preferred DropEffect")
	format, _, err := fileClipboardUser.NewProc("RegisterClipboardFormatW").Call(uintptr(unsafe.Pointer(name)))
	if format == 0 {
		return fmt.Errorf("формат буфера обмена: %w", err)
	}
	opened := false
	for i := 0; i < 8; i++ {
		if w32.OpenClipboard(w32.HWND(owner)) {
			opened = true
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if !opened {
		return fmt.Errorf("буфер обмена занят, попробуйте ещё раз")
	}
	defer w32.CloseClipboard()
	if !w32.EmptyClipboard() {
		return fmt.Errorf("не удалось открыть буфер для копирования")
	}
	if w32.SetClipboardData(15, w32.HANDLE(files)) == 0 {
		return fmt.Errorf("не удалось скопировать файл")
	}
	files = 0 // Windows owns the memory after SetClipboardData succeeds.
	if w32.SetClipboardData(uint(format), w32.HANDLE(effect)) == 0 {
		w32.EmptyClipboard()
		return fmt.Errorf("не удалось установить режим копирования файла")
	}
	effect = 0
	return nil
}
