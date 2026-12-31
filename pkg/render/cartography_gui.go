package render

import "github.com/HUA503/minecraft-go/pkg/inventory"

// DrawCartographyGUI draws the cartography station, two inputs, result, and player inventory.
func (fb *Framebuffer) DrawCartographyGUI(inv *inventory.PlayerInventory, inputs [2]inventory.ItemStack, output, cursor inventory.ItemStack, mouseX, mouseY int) {
	if !framebufferHasPixels(fb) || inv == nil {
		return
	}
	scale := fb.CalculateGUIScale()
	fb.DrawCraftingGUI(inv, make([]inventory.ItemStack, 9), inventory.ItemStack{}, true, cursor, mouseX, mouseY)
	gx, gy := fb.Width/2-88*scale, fb.Height/2-83*scale
	if background, ok := GetOfficialImage("gui/container/cartography_table.png"); ok && background.Width >= 176 && background.Height >= 80 {
		drawGUIImageSourceRegion(fb, background, 0, 0, gx, gy, scale, 176, 80)
	} else {
		fb.DrawRect(gx, gy, 176*scale, 80*scale, 0xFFC6C6C6)
	}
	fb.DrawText5x7(gx+8*scale, gy+6*scale, "制图台", 0xFF404040, scale)
	for index, pos := range [][2]int{{15, 17}, {15, 53}} {
		drawCartographySlot(fb, inputs[index], gx+pos[0]*scale, gy+pos[1]*scale, scale, mouseX, mouseY)
	}
	drawCartographySlot(fb, output, gx+114*scale, gy+35*scale, scale, mouseX, mouseY)
	fb.DrawText5x7(gx+8*scale, gy+74*scale, "物品栏", 0xFF404040, scale)
	if !cursor.IsEmpty() && mouseX >= 0 && mouseY >= 0 {
		fb.DrawItemStackIconScaled(mouseX-8*scale, mouseY-8*scale, cursor, scale)
		if cursor.Count > 1 {
			fb.DrawNumberScaled(mouseX+8*scale, mouseY+2*scale, cursor.Count, 0xFFFFFFFF, scale)
		}
	}
}

func drawCartographySlot(fb *Framebuffer, stack inventory.ItemStack, x, y, scale, mouseX, mouseY int) {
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
