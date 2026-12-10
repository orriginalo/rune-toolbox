package overlay

type Definition struct {
	ID            string
	Width, Height int
}

// Positions are content bounds in CSS/DIP pixels relative to the active monitor.
// Keep room above each widget for editing controls and for the HUD toolbar.
func ClampWidget(w Widget, width, height int) Widget {
	width = max(240, width)
	height = max(240, height)
	w.Width = max(180, min(w.Width, 1600, width-24))
	w.Height = max(100, min(w.Height, 1200, height-96))
	w.X = max(12, min(w.X, width-w.Width-12))
	w.Y = max(80, min(w.Y, height-w.Height-12))
	return w
}

func DefaultLayout(definitions []Definition, width, height int) map[string]Widget {
	result := map[string]Widget{}
	x, y, rowHeight := 32, 112, 0
	for _, d := range definitions {
		w := ClampWidget(Widget{ModuleID: d.ID, Width: d.Width, Height: d.Height, Visible: true, Opacity: 1}, width, height)
		if x+w.Width > width-24 && x > 32 {
			x = 32
			y += rowHeight + 64
			rowHeight = 0
		}
		w.X = x
		w.Y = y
		result[d.ID] = ClampWidget(w, width, height)
		x += w.Width + 32
		rowHeight = max(rowHeight, w.Height)
	}
	return result
}

func WindowVisible(interactive bool, widgets map[string]Widget) bool {
	if interactive {
		return true
	}
	for _, w := range widgets {
		if w.Visible && w.Pinned {
			return true
		}
	}
	return false
}
