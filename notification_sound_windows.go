//go:build windows

package main

import (
	"changeme/internal/notice"
	"golang.org/x/sys/windows"
	"runtime"
	"sync"
	"unsafe"
)

var noticeAudio struct {
	sync.Mutex
	wave []byte
}
var noticePlay = windows.NewLazySystemDLL("winmm.dll").NewProc("PlaySoundW")

func playNoticeSound(kind string, volume float64) {
	noticeAudio.Lock()
	defer noticeAudio.Unlock()
	data := notice.Wave(kind, volume)
	noticePlay.Call(uintptr(unsafe.Pointer(&data[0])), 0, 0x0001|0x0004|0x0002)
	noticeAudio.wave = data
	runtime.KeepAlive(data)
}
func stopNoticeSound() {
	noticeAudio.Lock()
	defer noticeAudio.Unlock()
	noticePlay.Call(0, 0, 0)
	noticeAudio.wave = nil
}
