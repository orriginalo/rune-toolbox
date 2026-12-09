package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
)

// A compact toolbox silhouette stays legible at notification-area sizes.
func trayIcon() []byte {
	icon := image.NewRGBA(image.Rect(0, 0, 32, 32))
	ink := image.NewUniform(color.RGBA{R: 237, G: 237, B: 239, A: 255})
	for _, rect := range []image.Rectangle{
		image.Rect(11, 5, 21, 8), image.Rect(9, 7, 12, 12), image.Rect(20, 7, 23, 12),
		image.Rect(3, 11, 29, 14), image.Rect(3, 14, 6, 27), image.Rect(26, 14, 29, 27),
		image.Rect(3, 25, 29, 28), image.Rect(5, 17, 27, 20), image.Rect(14, 17, 18, 22),
	} {
		draw.Draw(icon, rect, ink, image.Point{}, draw.Src)
	}
	var buffer bytes.Buffer
	_ = png.Encode(&buffer, icon)
	return buffer.Bytes()
}
