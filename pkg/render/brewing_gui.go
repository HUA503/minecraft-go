package render

import "github.com/HUA503/minecraft-go/pkg/inventory"

// HitTestBrewingStandGUI maps the brewing slots and player inventory to their
// vanilla-style coordinates in the 176x166 brewing screen.
func HitTestBrewingStandGUI(w, h, mouseX, mouseY int) GUISlotHit {
	scale := CalculateGUIScaleFromDimensions(w, h)
	gx, gy := w/2-88*scale, h/2-83*scale
	slot := 18 * scale
	for i := 0; i < 3; i++ {
		x, y := gx+(56+i*20)*scale, gy+51*scale
		if mouseX >= x && mouseX < x+slot && mouseY >= y && mouseY < y+slot {
			return GUISlotHit{Type: SlotBrewingBottle, Index: i}
		}
	}
	for _, target := range []struct {
		x, y int
		kind GUISlotType
	}{{79, 17, SlotBrewingIngredient}, {17, 17, SlotBrewingFuel}} {
		x, y := gx+target.x*scale, gy+target.y*scale
		if mouseX >= x && mouseX < x+slot && mouseY >= y && mouseY < y+slot {
			return GUISlotHit{Type: target.kind}
		}
	}
	invX, invY := gx+8*scale, gy+84*scale
	for row := 0; row < 3; row++ {
		for col := 0; col < 9; col++ {
			x, y := invX+col*slot, invY+row*slot
			if mouseX >= x && mouseX < x+slot && mouseY >= y && mouseY < y+slot {
				return GUISlotHit{Type: SlotInventory, Index: 9 + row*9 + col}
			}
		}
	}
	for col := 0; col < 9; col++ {
		x, y := invX+col*slot, gy+142*scale
		if mouseX >= x && mouseX < x+slot && mouseY >= y && mouseY < y+slot {
			return GUISlotHit{Type: SlotInventory, Index: col}
		}
	}
	return GUISlotHit{Type: SlotNone}
}

// DrawBrewingStandGUI draws a brewing stand and the player's inventory.
func (fb *Framebuffer) DrawBrewingStandGUI(stand *inventory.BrewingStandBlockEntity, inv *inventory.PlayerInventory, cursor inventory.ItemStack, mouseX, mouseY int) {
	if !framebufferHasPixels(fb) || inv == nil {
		return
	}
	s := fb.CalculateGUIScale()
	for i := range fb.Color {
		c := fb.Color[i]
		fb.Color[i] = 0xFF000000 | (((c>>16)&255)/3)<<16 | (((c>>8)&255)/3)<<8 | (c&255)/3
	}
	gx, gy := fb.Width/2-88*s, fb.Height/2-83*s
	fb.DrawRect(gx, gy, 176*s, 166*s, 0xFF8B8B8B)
	fb.DrawRect(gx+s, gy+s, 174*s, 164*s, 0xFFC6C6C6)
	fb.DrawText5x7(gx+8*s, gy+6*s, "酿造台", 0xFF404040, s)
	drawSlot := func(item inventory.ItemStack, x, y int, hover bool) {
		fb.DrawRect(x, y, 18*s, 18*s, 0xFF373737)
		fb.DrawRect(x+s, y+s, 16*s, 16*s, 0xFF8B8B8B)
		if !item.IsEmpty() {
			fb.DrawItemStackIconScaled(x+s, y+s, item, s)
			if item.Count > 1 {
				fb.DrawNumberScaled(x+17*s, y+10*s, item.Count, 0xFFFFFFFF, s)
			}
		}
		if hover {
			fb.DrawRect(x+s, y+s, 16*s, 16*s, 0x40FFFFFF)
		}
	}
	if stand != nil {
		for i, bottle := range stand.BottleSlots {
			x, y := gx+(56+i*20)*s, gy+51*s
			drawSlot(bottle, x, y, mouseX >= x && mouseX < x+18*s && mouseY >= y && mouseY < y+18*s)
		}
		x, y := gx+79*s, gy+17*s
		drawSlot(stand.Ingredient, x, y, mouseX >= x && mouseX < x+18*s && mouseY >= y && mouseY < y+18*s)
		x, y = gx+17*s, gy+17*s
		drawSlot(inventory.ItemStack{ItemID: inventory.ItemBlazePowder, Count: stand.Fuel}, x, y, mouseX >= x && mouseX < x+18*s && mouseY >= y && mouseY < y+18*s)
		if stand.BrewTime > 0 {
			progress := ((inventory.BrewingDurationTicks - stand.BrewTime) * 22 / inventory.BrewingDurationTicks) * s
			fb.DrawRect(gx+97*s, gy+18*s, progress, 3*s, 0xFF6B6B6B)
		}
	}
	fb.DrawText5x7(gx+8*s, gy+72*s, "物品栏", 0xFF404040, s)
	for i := 9; i < 36; i++ {
		item := inv.Slots[i]
		x, y := gx+(8+(i-9)%9*18)*s, gy+(84+(i-9)/9*18)*s
		drawSlot(item, x, y, mouseX >= x && mouseX < x+18*s && mouseY >= y && mouseY < y+18*s)
	}
	for i := 0; i < 9; i++ {
		item := inv.Slots[i]
		x, y := gx+(8+i*18)*s, gy+142*s
		drawSlot(item, x, y, mouseX >= x && mouseX < x+18*s && mouseY >= y && mouseY < y+18*s)
	}
	if !cursor.IsEmpty() && mouseX >= 0 && mouseY >= 0 {
		fb.DrawItemStackIconScaled(mouseX-8*s, mouseY-8*s, cursor, s)
		if cursor.Count > 1 {
			fb.DrawNumberScaled(mouseX+8*s, mouseY+2*s, cursor.Count, 0xFFFFFFFF, s)
		}
	}
}
