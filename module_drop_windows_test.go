//go:build windows

package main

import "testing"

func TestShellDropCoordinatesUseClientDPI(t *testing.T) {
	for _, c := range []struct {
		x, y         int32
		dpi          uint32
		wantX, wantY int
	}{{600, 300, 96, 600, 300}, {750, 375, 120, 600, 300}, {900, 450, 144, 600, 300}, {1200, 600, 192, 600, 300}, {600, 300, 0, 600, 300}} {
		x, y := dropCSSPoint(c.x, c.y, c.dpi)
		if x != c.wantX || y != c.wantY {
			t.Fatal(c, x, y)
		}
	}
}
