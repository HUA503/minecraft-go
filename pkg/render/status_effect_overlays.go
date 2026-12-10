package render

import "math"

// DrawNightVisionOverlay lifts dark world pixels while preserving their hue.
// It is applied after the 3D scene and before the HUD.
func (fb *Framebuffer) DrawNightVisionOverlay() {
	if fb == nil || fb.Width <= 0 || fb.Height <= 0 || len(fb.Color) < fb.Width*fb.Height {
		return
	}
	for index, pixel := range fb.Color {
		r, g, b := (pixel>>16)&0xFF, (pixel>>8)&0xFF, pixel&0xFF
		peak := max(r, g, b)
		target := uint32(210) + peak*45/255
		if peak == 0 {
			fb.Color[index] = 0xFFD2D2D2
			continue
		}
		r = min(255, r*target/peak)
		g = min(255, g*target/peak)
		b = min(255, b*target/peak)
		fb.Color[index] = 0xFF000000 | (r << 16) | (g << 8) | b
	}
}

// DrawBlindnessOverlay darkens the view toward its edges, leaving only a
// small central area visible as the effect does in Java Edition.
func (fb *Framebuffer) DrawBlindnessOverlay() {
	if fb == nil || fb.Width <= 0 || fb.Height <= 0 || len(fb.Color) < fb.Width*fb.Height {
		return
	}
	cx, cy := float64(fb.Width-1)/2, float64(fb.Height-1)/2
	inner := math.Min(float64(fb.Width), float64(fb.Height)) * 0.075
	innerSquared := inner * inner
	outerSquared := math.Hypot(cx, cy) * 0.9
	outerSquared *= outerSquared
	if outerSquared <= innerSquared {
		outerSquared = innerSquared + 1
	}
	yDistanceSquared := make([]float64, fb.Height)
	for y := range yDistanceSquared {
		delta := float64(y) - cy
		yDistanceSquared[y] = delta * delta
	}
	for y := 0; y < fb.Height; y++ {
		for x := 0; x < fb.Width; x++ {
			deltaX := float64(x) - cx
			distanceSquared := deltaX*deltaX + yDistanceSquared[y]
			t := min(1.0, max(0.0, (distanceSquared-innerSquared)/(outerSquared-innerSquared)))
			alpha := uint32(245 * t * t)
			if alpha != 0 {
				fb.BlendPixel(x, y, alpha<<24)
			}
		}
	}
}

// DrawNauseaOverlay applies a small time-varying screen-space wobble. phase is
// supplied by the caller so the renderer can remain deterministic in tests.
func (fb *Framebuffer) DrawNauseaOverlay(phase float64) {
	if fb == nil || fb.Width <= 1 || fb.Height <= 1 || len(fb.Color) < fb.Width*fb.Height {
		return
	}
	original := append([]uint32(nil), fb.Color[:fb.Width*fb.Height]...)
	amplitude := max(1.0, math.Min(float64(fb.Width), float64(fb.Height))*0.012)
	xOffsets := make([]int, fb.Height)
	for y := range xOffsets {
		xOffsets[y] = int(math.Round(math.Sin(float64(y)*0.012+phase) * amplitude))
	}
	yOffsets := make([]int, fb.Width)
	for x := range yOffsets {
		yOffsets[x] = int(math.Round(math.Sin(float64(x)*0.009-phase) * amplitude * 0.55))
	}
	for y := 0; y < fb.Height; y++ {
		for x := 0; x < fb.Width; x++ {
			rx := x + xOffsets[y]
			ry := y + yOffsets[x]
			rx = min(fb.Width-1, max(0, rx))
			ry = min(fb.Height-1, max(0, ry))
			fb.Color[y*fb.Width+x] = original[ry*fb.Width+rx]
		}
	}
}
