//go:build windows

package main

import (
	"changeme/internal/storage"
	"encoding/binary"
	"os"
	"runtime"
	"testing"
	"unicode/utf16"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

func TestFileDropIncludesUnicodePathAndDoubleTerminator(t *testing.T) {
	path := `C:\Users\Тест\Папка с пробелами\MODULE_SPEC.md`
	data, err := fileDropBytes(path)
	if err != nil {
		t.Fatal(err)
	}
	if binary.LittleEndian.Uint32(data) != 20 || binary.LittleEndian.Uint32(data[16:]) != 1 {
		t.Fatal("invalid DROPFILES header")
	}
	var wide []uint16
	for i := 20; i < len(data)-4; i += 2 {
		wide = append(wide, binary.LittleEndian.Uint16(data[i:]))
	}
	if string(utf16.Decode(wide)) != path || binary.LittleEndian.Uint32(data[len(data)-4:]) != 0 {
		t.Fatal("invalid Unicode file list")
	}
	if _, err = fileDropBytes("invalid\x00path"); err == nil {
		t.Fatal("embedded NUL accepted")
	}
}

// Opt-in: deliberately replaces the clipboard with the actual persistent spec.
// The attachment remains valid after this process/window exits.
func TestNativeSpecFileClipboard(t *testing.T) {
	if os.Getenv("RUNE_CLIPBOARD_INTEGRATION_TEST") != "1" {
		t.Skip("requires clipboard write")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	class, _ := windows.UTF16PtrFromString("STATIC")
	hwnd, _, err := fileClipboardUser.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(class)), 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatal(err)
	}
	defer fileClipboardUser.NewProc("DestroyWindow").Call(hwnd)
	layout, err := storage.Open()
	if err != nil {
		t.Fatal(err)
	}
	path, err := prepareModuleSpec(layout.Root)
	if err != nil {
		t.Fatal(err)
	}
	if err = copyFileToClipboard(hwnd, path); err != nil {
		t.Fatal(err)
	}
	if !w32.OpenClipboard(w32.HWND(hwnd)) {
		t.Fatal("clipboard could not reopen")
	}
	defer w32.CloseClipboard()
	drop := w32.GetClipboardData(15)
	query := windows.NewLazySystemDLL("shell32.dll").NewProc("DragQueryFileW")
	count, _, _ := query.Call(uintptr(drop), uintptr(^uint32(0)), 0, 0)
	if count != 1 {
		t.Fatal("CF_HDROP did not contain exactly one file")
	}
	length, _, _ := query.Call(uintptr(drop), 0, 0, 0)
	buffer := make([]uint16, length+1)
	query.Call(uintptr(drop), 0, uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)))
	if windows.UTF16ToString(buffer) != path {
		t.Fatal("clipboard contains a string instead of the expected file")
	}
	name, _ := windows.UTF16PtrFromString("Preferred DropEffect")
	format, _, _ := fileClipboardUser.NewProc("RegisterClipboardFormatW").Call(uintptr(unsafe.Pointer(name)))
	effect := w32.GetClipboardData(uint(format))
	pointer, _, _ := fileClipboardKernel.NewProc("GlobalLock").Call(uintptr(effect))
	if pointer == 0 {
		t.Fatal("no copy effect")
	}
	value := *(*uint32)(unsafe.Pointer(pointer))
	fileClipboardKernel.NewProc("GlobalUnlock").Call(uintptr(effect))
	if value != 1 {
		t.Fatal("clipboard requests move instead of copy")
	}
}
