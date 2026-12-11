package overlay

type Definition struct {
	ID            string
	Width, Height int
}

// Positions are content bounds in CSS/DIP pixels relative to the active monitor.
// Editing controls do not reserve canvas space; widgets can fill the monitor.
func ClampWidget(w Widget, width, height int) Widget {
	width = max(1, width)
	height = max(1, height)
	w.Width = min(width, max(180, w.Width))
	w.Height = min(height, max(100, w.Height))
	w.X = max(0, min(w.X, width-w.Width))
	w.Y = max(0, min(w.Y, height-w.Height))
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
