package render

import "github.com/HUA503/minecraft-go/pkg/inventory"

// DrawGrindstoneGUI draws the grindstone container and player inventory.
func (fb *Framebuffer) DrawGrindstoneGUI(inv *inventory.PlayerInventory, inputs [2]inventory.ItemStack, output, cursor inventory.ItemStack, mouseX, mouseY int) {
	if !framebufferHasPixels(fb) || inv == nil {
		return
	}
	scale := fb.CalculateGUIScale()
	fb.DrawCraftingGUI(inv, make([]inventory.ItemStack, 9), inventory.ItemStack{}, true, cursor, mouseX, mouseY)
	gx, gy := fb.Width/2-88*scale, fb.Height/2-83*scale
	// The official 256x256 texture shares the standard inventory region below
	// y=82, so replace only the station panel and keep the already-drawn items.
	if background, ok := GetOfficialImage("gui/container/grindstone.png"); ok && background.Width >= 176 && background.Height >= 80 {
		drawGUIImageSourceRegion(fb, background, 0, 0, gx, gy, scale, 176, 80)
	} else {
		fb.DrawRect(gx, gy, 176*scale, 80*scale, 0xFFC6C6C6)
	}
	fb.DrawText5x7(gx+8*scale, gy+6*scale, "砂轮", 0xFF404040, scale)
	for index, pos := range [][2]int{{49, 17}, {49, 53}} {
		fb.drawGrindstoneSlot(inputs[index], gx+pos[0]*scale, gy+pos[1]*scale, scale, mouseX, mouseY)
	}
	if output.IsEmpty() {
		if errorSprite, ok := GetOfficialImage("gui/sprites/container/grindstone/error.png"); ok && errorSprite.Width == 28 && errorSprite.Height == 21 {
			fb.DrawRawImageScaled(gx+94*scale, gy+34*scale, scale, errorSprite)
		}
	}
	fb.drawGrindstoneSlot(output, gx+124*scale, gy+35*scale, scale, mouseX, mouseY)
	fb.DrawText5x7(gx+8*scale, gy+74*scale, "物品栏", 0xFF404040, scale)
	if !cursor.IsEmpty() && mouseX >= 0 && mouseY >= 0 {
		cx, cy := mouseX-8*scale, mouseY-8*scale
		fb.DrawItemStackIconScaled(cx, cy, cursor, scale)
		if cursor.Count > 1 {
			fb.DrawNumberScaled(cx+16*scale, cy+10*scale, cursor.Count, 0xFFFFFFFF, scale)
		}
	}
	if mouseX >= 0 && mouseY >= 0 {
		hit := HitTestGrindstoneGUI(fb.Width, fb.Height, mouseX, mouseY)
		var hovered inventory.ItemStack
		switch hit.Type {
		case SlotGrindstoneInput:
			if hit.Index >= 0 && hit.Index < len(inputs) {
				hovered = inputs[hit.Index]
			}
		case SlotGrindstoneOutput:
			hovered = output
		case SlotInventory:
			if hit.Index >= 0 && hit.Index < len(inv.Slots) {
				hovered = inv.Slots[hit.Index]
			}
		}
		if !hovered.IsEmpty() {
			drawCreativeTooltipForStack(fb, inventory.CreativeItemDisplayName(hovered.ItemID), hovered, mouseX, mouseY, scale)
		}
	}
}

func (fb *Framebuffer) drawGrindstoneSlot(stack inventory.ItemStack, x, y, scale, mouseX, mouseY int) {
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
