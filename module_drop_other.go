//go:build !windows

package main

func (m *ModuleManager) enableShellDrop() {}
func (m *ModuleManager) interceptShellDrop(uintptr, uint32, uintptr, uintptr) (uintptr, bool) {
	return 0, false
}
