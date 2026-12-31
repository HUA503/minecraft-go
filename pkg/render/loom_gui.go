package render

import (
	"strings"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

// DrawLoomGUI renders the loom controls and the regular player inventory.
// The base container uses the same Java crafting-panel sizing as the loom.
func (fb *Framebuffer) DrawLoomGUI(inv *inventory.PlayerInventory, inputs [3]inventory.ItemStack, output inventory.ItemStack, pattern string, cursor inventory.ItemStack, mouseX, mouseY int) {
	if !framebufferHasPixels(fb) || inv == nil {
		return
	}
	scale := fb.CalculateGUIScale()
	fb.DrawCraftingGUI(inv, make([]inventory.ItemStack, 9), inventory.ItemStack{}, true, cursor, mouseX, mouseY)

	gx, gy := fb.Width/2-88*scale, fb.Height/2-83*scale
	fb.DrawText5x7(gx+8*scale, gy+6*scale, "织布机", 0xFF404040, scale)

	positions := [][2]int{{30, 17}, {30, 35}, {30, 53}}
	for index, pos := range positions {
		sx, sy := gx+pos[0]*scale, gy+pos[1]*scale
		fb.drawLoomSlot(inputs[index], sx, sy, scale, mouseX, mouseY)
	}
	outX, outY := gx+124*scale, gy+35*scale
	fb.drawLoomSlot(output, outX, outY, scale, mouseX, mouseY)

	fb.DrawText5x7(gx+50*scale, gy+18*scale, "图案", 0xFF404040, scale)
	label := strings.ReplaceAll(strings.TrimPrefix(pattern, "minecraft:"), "_", " ")
	if len(label) > 12 {
		label = label[:12]
	}
	fb.DrawText5x7(gx+50*scale, gy+29*scale, label, 0xFF404040, scale)
	for _, control := range []struct {
		text string
		x, y int
	}{{"<", 69, 43}, {">", 101, 43}} {
		x, y := gx+control.x*scale, gy+control.y*scale
		fb.DrawRect(x, y, 12*scale, 12*scale, 0xFF8B8B8B)
		fb.DrawRect(x+scale, y+scale, 10*scale, 10*scale, 0xFFC6C6C6)
		fb.DrawText5x7(x+3*scale, y+2*scale, control.text, 0xFF404040, scale)
		if mouseX >= x && mouseX < x+12*scale && mouseY >= y && mouseY < y+12*scale {
			fb.DrawRect(x+scale, y+scale, 10*scale, 10*scale, 0x40FFFFFF)
		}
	}
	fb.DrawText5x7(gx+8*scale, gy+74*scale, "物品栏", 0xFF404040, scale)
}

func (fb *Framebuffer) drawLoomSlot(stack inventory.ItemStack, x, y, scale, mouseX, mouseY int) {
	slotImage, hasSlotImage := GetOfficialImage("gui/sprites/container/slot.png")
	drawFallbackContainerSlot(fb, slotImage, hasSlotImage, x, y, scale)
	if !stack.IsEmpty() {
		fb.DrawItemStackIconScaled(x+scale, y+scale, stack, scale)
		if stack.Count > 1 {
			fb.DrawNumberScaled(x+17*scale, y+10*scale, stack.Count, 0xFFFFFFFF, scale)
		}
	}
	if mouseX >= x && mouseX < x+18*scale && mouseY >= y && mouseY < y+18*scale {
		fb.DrawRect(x+scale, y+scale, 16*scale, 16*scale, 0x40FFFFFF)
	}
}
