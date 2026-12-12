package render

// DrawSignEditor draws a compact sign editing screen over the world.
func (fb *Framebuffer) DrawSignEditor(lines [4]string, activeLine int, back bool) {
	if fb == nil || fb.Width <= 0 || fb.Height <= 0 {
		return
	}
	activeLine = max(0, min(3, activeLine))
	scale := max(1, CalculateGUIScaleFromDimensions(fb.Width, fb.Height))
	panelW := min(300*scale, fb.Width-16)
	panelH := min(166*scale, fb.Height-16)
	if panelW < 120 || panelH < 90 {
		return
	}
	x := (fb.Width - panelW) / 2
	y := (fb.Height - panelH) / 2
	fb.DrawRect(0, 0, fb.Width, fb.Height, 0x88000000)
	fb.DrawRect(x, y, panelW, panelH, 0xFF5C3B22)
	fb.DrawRect(x+2*scale, y+2*scale, panelW-4*scale, panelH-4*scale, 0xFFB58A59)
	fb.DrawRect(x+5*scale, y+5*scale, panelW-10*scale, panelH-10*scale, 0xFFE0C18A)
	title := "Edit Sign"
	side := "Front"
	if back {
		side = "Back"
	}
	fb.DrawText5x7(x+12*scale, y+10*scale, title+" - "+side, 0xFF302316, scale)
	lineX := x + 12*scale
	lineW := panelW - 24*scale
	lineY := y + 34*scale
	for index, text := range lines {
		rowY := lineY + index*25*scale
		fill := uint32(0xFFD4B77E)
		if index == activeLine {
			fill = 0xFFF0DCA7
		}
		fb.DrawRect(lineX, rowY, lineW, 20*scale, fill)
		fb.DrawRect(lineX, rowY+19*scale, lineW, scale, 0xFF8D6B40)
		visible := fitSignEditorLine(text, max(1, lineW/(6*scale)))
		fb.DrawText5x7(lineX+4*scale, rowY+6*scale, visible, 0xFF302316, scale)
		if index == activeLine {
			cursorX := lineX + 4*scale + MeasureText5x7(visible, scale)
			fb.DrawRect(min(cursorX, lineX+lineW-2*scale), rowY+5*scale, scale, 10*scale, 0xFF302316)
		}
	}
	help := "Enter: next line   Tab: other side   Esc: done"
	fb.DrawText5x7(x+12*scale, y+panelH-17*scale, help, 0xFF493722, max(1, scale/2))
}

func fitSignEditorLine(text string, maxRunes int) string {
	runes := []rune(text)
	if len(runes) <= maxRunes {
		return string(runes)
	}
	if maxRunes <= 1 {
		return "…"
	}
	return string(runes[:maxRunes-1]) + "…"
}
