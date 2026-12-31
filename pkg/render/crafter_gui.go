package render

import "github.com/HUA503/minecraft-go/pkg/inventory"

// DrawCrafterGUI renders a 176x133 crafter container with the Java slot
// arrangement. The project does not bundle the crafter screen texture, so the
// panel uses the vanilla slot sprite and the same neutral container palette as
// the neighboring machine screens.
func (fb *Framebuffer) DrawCrafterGUI(crafter *inventory.CrafterBlockEntity, inv *inventory.PlayerInventory, cursor inventory.ItemStack, mouseX, mouseY int) {
	var slots [9]inventory.ItemStack
	var disabled uint16
	if crafter != nil {
		slots = crafter.Slots
		disabled = crafter.DisabledSlots
	}
	fb.drawNineSlotMachineGUI("合成器", slots, disabled, inv, cursor, mouseX, mouseY)
}

// DrawDispenserGUI draws the standard nine-slot inventory used by dispensers.
func (fb *Framebuffer) DrawDispenserGUI(dispenser *inventory.DispenserBlockEntity, inv *inventory.PlayerInventory, cursor inventory.ItemStack, mouseX, mouseY int) {
	var slots [9]inventory.ItemStack
	if dispenser != nil {
		slots = dispenser.Slots
	}
	fb.drawNineSlotMachineGUI("发射器", slots, 0, inv, cursor, mouseX, mouseY)
}

func (fb *Framebuffer) drawNineSlotMachineGUI(title string, machineSlots [9]inventory.ItemStack, disabledSlots uint16, inv *inventory.PlayerInventory, cursor inventory.ItemStack, mouseX, mouseY int) {
	if !framebufferHasPixels(fb) || inv == nil {
		return
	}
	scale := fb.CalculateGUIScale()
	for i, color := range fb.Color {
		fb.Color[i] = 0xFF000000 | (((color >> 16) & 0xFF) / 3 << 16) | (((color >> 8) & 0xFF) / 3 << 8) | ((color & 0xFF) / 3)
	}
	gw, gh := 176*scale, 133*scale
	gx, gy := fb.Width/2-gw/2, fb.Height/2-gh/2
	fb.DrawRect(gx, gy, gw, gh, 0xFFC6C6C6)
	fb.DrawRect(gx, gy, gw, scale, 0xFF404040)
	fb.DrawRect(gx, gy, scale, gh, 0xFF404040)
	fb.DrawRect(gx+gw-scale, gy, scale, gh, 0xFFFFFFFF)
	fb.DrawRect(gx, gy+gh-scale, gw, scale, 0xFFFFFFFF)
	fb.DrawText5x7(gx+8*scale, gy+6*scale, title, 0xFF404040, scale)
	fb.DrawText5x7(gx+8*scale, gy+40*scale, "物品栏", 0xFF404040, scale)

	slotImage, hasSlotImage := GetOfficialImage("gui/sprites/container/slot.png")
	drawSlot := func(item inventory.ItemStack, x, y int, disabled bool) {
		if hasSlotImage {
			fb.DrawRawImageScaled(x, y, scale, slotImage)
		} else {
			fb.DrawRect(x, y, 18*scale, 18*scale, 0xFF8B8B8B)
			fb.DrawRect(x+scale, y+scale, 16*scale, 16*scale, 0xFF373737)
		}
		if !item.IsEmpty() {
			fb.DrawItemStackIconScaled(x+scale, y+scale, item, scale)
			drawBundleOccupancyBar(fb, item, x, y, scale)
			if item.Count > 1 {
				fb.DrawNumberScaled(x+17*scale, y+10*scale, item.Count, 0xFFFFFFFF, scale)
			}
		}
		if disabled {
			// The vanilla menu marks disabled crafting inputs with a red cross.
			// Draw above the item so the disabled state stays legible.
			fb.DrawLine(x+5*scale, y+5*scale, x+12*scale, y+12*scale, 0xFFE34B4B)
			fb.DrawLine(x+12*scale, y+5*scale, x+5*scale, y+12*scale, 0xFFE34B4B)
		}
		if mouseX >= x && mouseX < x+18*scale && mouseY >= y && mouseY < y+18*scale {
			fb.DrawRect(x+scale, y+scale, 16*scale, 16*scale, 0x40FFFFFF)
		}
	}
	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			slot := row*3 + col
			drawSlot(machineSlots[slot], gx+(30+col*18)*scale, gy+(17+row*18)*scale, disabledSlots&(uint16(1)<<uint(slot)) != 0)
		}
	}
	for row := 0; row < 3; row++ {
		for col := 0; col < 9; col++ {
			index := 9 + row*9 + col
			drawSlot(inv.Slots[index], gx+(8+col*18)*scale, gy+(51+row*18)*scale, false)
		}
	}
	for col := 0; col < 9; col++ {
		drawSlot(inv.Slots[col], gx+(8+col*18)*scale, gy+109*scale, false)
	}
	if !cursor.IsEmpty() && mouseX >= 0 && mouseY >= 0 {
		x, y := mouseX-8*scale, mouseY-8*scale
		fb.DrawItemStackIconScaled(x, y, cursor, scale)
		drawBundleOccupancyBar(fb, cursor, x-scale, y-scale, scale)
		if cursor.Count > 1 {
			fb.DrawNumberScaled(x+16*scale, y+10*scale, cursor.Count, 0xFFFFFFFF, scale)
		}
	}
}
