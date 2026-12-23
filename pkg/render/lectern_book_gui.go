package render

import (
	"fmt"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

// LecternBookButtonRects returns the previous/next page hit areas used by the
// book screen renderer and its client input handler.
func LecternBookButtonRects(width, height int) (previous, next [4]int) {
	scale := max(1, CalculateGUIScaleFromDimensions(width, height))
	pageWidth := 112 * scale
	pageHeight := 156 * scale
	left := max(4, (width-2*pageWidth)/2)
	top := max(4, (height-pageHeight)/2)
	buttonSize := 18 * scale
	return [4]int{left - 24*scale, top + pageHeight - buttonSize, buttonSize, buttonSize},
		[4]int{left + 2*pageWidth + 6*scale, top + pageHeight - buttonSize, buttonSize, buttonSize}
}

// DrawLecternBookGUI draws the open book panel and a single readable page.
// Pages are plain text extracted from the book's vanilla data components.
func (fb *Framebuffer) DrawLecternBookGUI(pages []string, page, mouseX, mouseY int) {
	if fb == nil || fb.Width <= 0 || fb.Height <= 0 {
		return
	}
	if len(pages) == 0 {
		pages = []string{""}
	}
	page = max(0, min(page, len(pages)-1))
	scale := max(1, CalculateGUIScaleFromDimensions(fb.Width, fb.Height))
	pageWidth := 112 * scale
	pageHeight := 156 * scale
	bookWidth := 2 * pageWidth
	left := max(4, (fb.Width-bookWidth)/2)
	top := max(4, (fb.Height-pageHeight)/2)

	fb.DrawRect(0, 0, fb.Width, fb.Height, 0x88000000)
	// Bound and spine use the vanilla book's warm leather and gold palette.
	fb.DrawRect(left-4*scale, top-3*scale, bookWidth+8*scale, pageHeight+6*scale, 0xFF5E351C)
	fb.DrawRect(left-2*scale, top-2*scale, bookWidth+4*scale, pageHeight+4*scale, 0xFF9A6639)
	fb.DrawRect(left, top, pageWidth, pageHeight, 0xFFF5E8C8)
	fb.DrawRect(left+pageWidth, top, pageWidth, pageHeight, 0xFFF1E1BC)
	fb.DrawRect(left+pageWidth-scale, top, 2*scale, pageHeight, 0xFFB89D72)
	fb.DrawRect(left+10*scale, top+9*scale, pageWidth-20*scale, scale, 0xFFD2C09D)
	fb.DrawRect(left+pageWidth+10*scale, top+9*scale, pageWidth-20*scale, scale, 0xFFCBB98F)

	drawPage := func(pageIndex, pageX int) {
		if pageIndex >= len(pages) {
			return
		}
		textX := pageX + 12*scale
		textY := top + 16*scale
		textWidth := pageWidth - 24*scale
		lineHeight := 13 * scale
		lines := inventory.WrapBookPage(pages[pageIndex], textWidth, scale)
		maxLines := max(1, (pageHeight-36*scale)/lineHeight)
		if len(lines) > maxLines {
			lines = lines[:maxLines]
			last := []rune(lines[len(lines)-1])
			if len(last) > 1 {
				lines[len(lines)-1] = string(last[:len(last)-1]) + "…"
			}
		}
		for i, line := range lines {
			fb.DrawText5x7(textX, textY+i*lineHeight, line, 0xFF30271B, scale)
		}
		pageLabel := fmtBookPage(pageIndex+1, len(pages))
		labelWidth := MeasureText5x7(pageLabel, scale)
		fb.DrawText5x7(pageX+pageWidth-labelWidth-12*scale, top+pageHeight-16*scale, pageLabel, 0xFF665A46, scale)
	}
	drawPage(page, left)
	drawPage(page+1, left+pageWidth)

	previous, next := LecternBookButtonRects(fb.Width, fb.Height)
	if page > 0 {
		fb.DrawButton(previous[0], previous[1], previous[2], previous[3], "<", pointInBookRect(mouseX, mouseY, previous))
	}
	if page+2 < len(pages) {
		fb.DrawButton(next[0], next[1], next[2], next[3], ">", pointInBookRect(mouseX, mouseY, next))
	}
}

func fmtBookPage(page, total int) string {
	return fmt.Sprintf("%d / %d", page, total)
}

func pointInBookRect(x, y int, rect [4]int) bool {
	return x >= rect[0] && x < rect[0]+rect[2] && y >= rect[1] && y < rect[1]+rect[3]
}
