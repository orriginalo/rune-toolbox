//go:build windows

package main

import (
	"fmt"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
)

// Explorer uses OLE, not WM_DROPFILES, for composition-hosted windows.
// Keep the COM object reachable for the lifetime of the registered HWND.
type explorerDropTarget struct {
	vtable  *[7]uintptr
	refs    int32
	manager *ModuleManager
	hwnd    uintptr
	files   bool
}

var explorerTarget *explorerDropTarget
var dropOle = windows.NewLazySystemDLL("ole32.dll")
var explorerVTable = [7]uintptr{
	windows.NewCallback(oleDropQuery), windows.NewCallback(oleDropAddRef), windows.NewCallback(oleDropRelease),
	windows.NewCallback(oleDropEnter), windows.NewCallback(oleDropOver), windows.NewCallback(oleDropLeave), windows.NewCallback(oleDropFinish),
}

type dropFormat struct {
	Format uint16
	Target uintptr
	Aspect uint32
	Index  int32
	Medium uint32
}
type dropMedium struct {
	Medium  uint32
	Handle  uintptr
	Release uintptr
}

func nativeDropFormat() dropFormat { return dropFormat{Format: 15, Aspect: 1, Index: -1, Medium: 1} }
func oleDropQuery(this uintptr, iid *windows.GUID, out *uintptr) uintptr {
	if out == nil {
		return 0x80004003
	}
	*out = 0
	if iid != nil && (*iid == (windows.GUID{Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}) || *iid == (windows.GUID{Data1: 0x122, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}})) {
		*out = this
		oleDropAddRef(this)
		return 0
	}
	return 0x80004002
}
func oleDropAddRef(this uintptr) uintptr {
	return uintptr(atomic.AddInt32(&(*explorerDropTarget)(unsafe.Pointer(this)).refs, 1))
}
func oleDropRelease(this uintptr) uintptr {
	return uintptr(atomic.AddInt32(&(*explorerDropTarget)(unsafe.Pointer(this)).refs, -1))
}

//go:uintptrescapes
func dropDataCall(data uintptr, method int, args ...uintptr) uintptr {
	if data == 0 {
		return 0x80004003
	}
	vtable := *(*uintptr)(unsafe.Pointer(data))
	fn := *(*uintptr)(unsafe.Pointer(vtable + uintptr(method)*unsafe.Sizeof(uintptr(0))))
	result, _, _ := syscall.SyscallN(fn, append([]uintptr{data}, args...)...)
	return result
}
func (d *explorerDropTarget) clientPoint(packed uintptr) (int, int) {
	point := struct{ X, Y int32 }{int32(uint32(packed)), int32(uint32(uint64(packed) >> 32))}
	windows.NewLazySystemDLL("user32.dll").NewProc("ScreenToClient").Call(d.hwnd, uintptr(unsafe.Pointer(&point)))
	dpi, _, _ := dropDPI.Call(d.hwnd)
	return dropCSSPoint(point.X, point.Y, uint32(dpi))
}
func oleDropEnter(this, data, keys, point uintptr, effect *uint32) uintptr {
	d := (*explorerDropTarget)(unsafe.Pointer(this))
	format := nativeDropFormat()
	d.files = dropDataCall(data, 5, uintptr(unsafe.Pointer(&format))) == 0
	if d.files {
		d.manager.app.Event.Emit("module:file-drag", true)
		d.manager.window.HandleDragEnter()
	}
	return oleDropOver(this, keys, point, effect)
}
func oleDropOver(this, keys, point uintptr, effect *uint32) uintptr {
	d := (*explorerDropTarget)(unsafe.Pointer(this))
	*effect = 0
	if d.files {
		*effect = 1
		x, y := d.clientPoint(point)
		d.manager.window.HandleDragOver(x, y)
	}
	return 0
}
func oleDropLeave(this uintptr) uintptr {
	d := (*explorerDropTarget)(unsafe.Pointer(this))
	d.files = false
	d.manager.app.Event.Emit("module:file-drag", false)
	d.manager.window.HandleDragLeave()
	return 0
}
func oleDropFinish(this, data, keys, point uintptr, effect *uint32) uintptr {
	d := (*explorerDropTarget)(unsafe.Pointer(this))
	*effect = 0
	defer oleDropLeave(this)
	format := nativeDropFormat()
	var medium dropMedium
	if dropDataCall(data, 3, uintptr(unsafe.Pointer(&format)), uintptr(unsafe.Pointer(&medium))) != 0 {
		return 0
	}
	defer func() { dropOle.NewProc("ReleaseStgMedium").Call(uintptr(unsafe.Pointer(&medium))) }()
	if medium.Medium != 1 || medium.Handle == 0 {
		return 0
	}
	files := shellDropFiles(medium.Handle)
	if len(files) == 0 {
		return 0
	}
	x, y := d.clientPoint(point)
	d.manager.window.InitiateFrontendDropProcessing(files, x, y)
	*effect = 1
	return 0
}
func (m *ModuleManager) registerExplorerDrop() {
	application.InvokeSync(func() {
		hwnd := uintptr(m.window.NativeWindow())
		if hwnd == 0 || explorerTarget != nil {
			return
		}
		hr, _, _ := dropOle.NewProc("OleInitialize").Call(0)
		if int32(hr) < 0 {
			m.app.Logger.Error("File drop OLE initialization", "error", fmt.Sprintf("0x%x", hr))
			return
		}
		d := &explorerDropTarget{vtable: &explorerVTable, refs: 1, manager: m, hwnd: hwnd}
		hr, _, _ = dropOle.NewProc("RegisterDragDrop").Call(hwnd, uintptr(unsafe.Pointer(d)))
		if hr != 0 {
			dropOle.NewProc("OleUninitialize").Call()
			m.app.Logger.Error("File drop registration", "error", fmt.Sprintf("0x%x", hr))
			return
		}
		explorerTarget = d
	})
}
