package render

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

// GUISlotType identifies the region/container of a clicked slot.
type GUISlotType int

const (
	SlotNone          GUISlotType = iota
	SlotInventory                 // Player inventory: 0..8 Hotbar, 9..35 Main Storage
	SlotCraftGrid                 // Crafting grid: 0..3 (2x2) or 0..8 (3x3)
	SlotCraftResult               // Crafting output result slot
	SlotFurnaceInput              // Furnace smelting input slot (0)
	SlotFurnaceFuel               // Furnace fuel slot (1)
	SlotFurnaceOutput             // Furnace smelted output slot (2)
	SlotHopperItem                // Hopper inventory slot (0..4)
	SlotChestItem                 // Chest inventory slot (0..26)
	SlotCreativeItem
	SlotCreativeTab
	SlotCreativeScroll
	SlotCreativeSearch
	SlotCreativeTrash
	SlotCreativeArmor
	SlotOffhand
	SlotLoomInput
	SlotLoomOutput
	SlotLoomPatternPrev
	SlotLoomPatternNext
	SlotGrindstoneInput
	SlotGrindstoneOutput
	SlotCartographyInput
	SlotCartographyOutput
	SlotBrewingBottle
	SlotBrewingIngredient
	SlotBrewingFuel
	SlotCrafterItem
)

// GUISlotHit records the detected slot hit during mouse interactions.
type GUISlotHit struct {
	Type  GUISlotType
	Index int
}

// HitTestCartographyGUI maps the two cartography inputs, result and inventory.
func HitTestCartographyGUI(w, h, mouseX, mouseY int) GUISlotHit {
	scale := CalculateGUIScaleFromDimensions(w, h)
	gx, gy := w/2-88*scale, h/2-83*scale
	for index, pos := range [][2]int{{15, 17}, {15, 53}} {
		sx, sy := gx+pos[0]*scale, gy+pos[1]*scale
		if mouseX >= sx && mouseX < sx+18*scale && mouseY >= sy && mouseY < sy+18*scale {
			return GUISlotHit{Type: SlotCartographyInput, Index: index}
		}
	}
	sx, sy := gx+114*scale, gy+35*scale
	if mouseX >= sx && mouseX < sx+18*scale && mouseY >= sy && mouseY < sy+18*scale {
		return GUISlotHit{Type: SlotCartographyOutput}
	}
	invX, invY := gx+8*scale, gy+84*scale
	for row := 0; row < 3; row++ {
		for col := 0; col < 9; col++ {
			sx, sy := invX+col*18*scale, invY+row*18*scale
			if mouseX >= sx && mouseX < sx+18*scale && mouseY >= sy && mouseY < sy+18*scale {
				return GUISlotHit{Type: SlotInventory, Index: 9 + row*9 + col}
			}
		}
	}
	for col := 0; col < 9; col++ {
		sx, sy := invX+col*18*scale, gy+142*scale
		if mouseX >= sx && mouseX < sx+18*scale && mouseY >= sy && mouseY < sy+18*scale {
			return GUISlotHit{Type: SlotInventory, Index: col}
		}
	}
	return GUISlotHit{Type: SlotNone, Index: -1}
}

// WorldInfo holds metadata of a saved world for the world selection menu.
type WorldInfo struct {
	DirName   string
	LevelName string
	GameMode  int
	LastTime  time.Time
}

// CalculateGUIScaleFromDimensions calculates the authentic Minecraft GUI scale factor for arbitrary dimensions.
var guiScaleOverride atomic.Int32

// SetGUIScaleOverride selects Auto (0) or a manual GUI scale used by all UI hit
// testing and rendering paths.
func SetGUIScaleOverride(scale int) {
	if scale < 0 {
		scale = 0
	}
	guiScaleOverride.Store(int32(scale))
}

func CalculateGUIScaleFromDimensions(w, h int) int {
	maxScale := MaximumGUIScaleFromDimensions(w, h)
	if requested := int(guiScaleOverride.Load()); requested > 0 && requested < maxScale {
		return requested
	}
	return maxScale
}

// MaximumGUIScaleFromDimensions returns the largest scale that preserves the
// minimum logical GUI dimensions.
func MaximumGUIScaleFromDimensions(w, h int) int {
	sW := w / 320
	sH := h / 240
	maxScale := sW
	if sH < maxScale {
		maxScale = sH
	}
	if maxScale < 1 {
		maxScale = 1
	}
	return maxScale
}

// HitTestCraftingGUI calculates which slot the mouse coordinates land on in the crafting/inventory GUI.
func HitTestCraftingGUI(w, h, mouseX, mouseY int, is3x3 bool) GUISlotHit {
	scale := CalculateGUIScaleFromDimensions(w, h)
	gw := 176 * scale
	gh := 166 * scale
	gx := w/2 - gw/2
	gy := h/2 - gh/2

	slotSize := 18 * scale

	// 1. Check Crafting Grid
	if is3x3 {
		gridStartX := gx + 30*scale
		gridStartY := gy + 17*scale
		for row := 0; row < 3; row++ {
			for col := 0; col < 3; col++ {
				sx := gridStartX + col*slotSize
				sy := gridStartY + row*slotSize
				if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
					return GUISlotHit{Type: SlotCraftGrid, Index: row*3 + col}
				}
			}
		}
		// 3x3 Result slot
		resX := gx + 124*scale
		resY := gy + 35*scale
		resSize := slotSize
		if mouseX >= resX && mouseX < resX+resSize && mouseY >= resY && mouseY < resY+resSize {
			return GUISlotHit{Type: SlotCraftResult, Index: 0}
		}
	} else {
		for visualRow := 0; visualRow < 4; visualRow++ {
			sx, sy := gx+8*scale, gy+(8+visualRow*18)*scale
			if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
				return GUISlotHit{Type: SlotCreativeArmor, Index: 3 - visualRow}
			}
		}
		sx, sy := gx+77*scale, gy+62*scale
		if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
			return GUISlotHit{Type: SlotOffhand, Index: 0}
		}
		gridStartX := gx + 98*scale
		gridStartY := gy + 18*scale
		for row := 0; row < 2; row++ {
			for col := 0; col < 2; col++ {
				sx := gridStartX + col*slotSize
				sy := gridStartY + row*slotSize
				if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
					return GUISlotHit{Type: SlotCraftGrid, Index: row*2 + col}
				}
			}
		}
		// 2x2 Result slot
		resX := gx + 154*scale
		resY := gy + 36*scale
		resSize := slotSize
		if mouseX >= resX && mouseX < resX+resSize && mouseY >= resY && mouseY < resY+resSize {
			return GUISlotHit{Type: SlotCraftResult, Index: 0}
		}
	}

	// 2. Main Storage Inventory (Slots 9..35)
	invStartX := gx + 8*scale
	invStartY := gy + 84*scale
	for row := 0; row < 3; row++ {
		for col := 0; col < 9; col++ {
			sx := invStartX + col*slotSize
			sy := invStartY + row*slotSize
			if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
				return GUISlotHit{Type: SlotInventory, Index: 9 + row*9 + col}
			}
		}
	}

	// 3. Hotbar (Slots 0..8)
	hotbarY := gy + 142*scale
	for col := 0; col < 9; col++ {
		sx := invStartX + col*slotSize
		sy := hotbarY
		if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
			return GUISlotHit{Type: SlotInventory, Index: col}
		}
	}

	return GUISlotHit{Type: SlotNone, Index: -1}
}

// HitTestLoomGUI maps the banner, dye, template, output and pattern controls
// in the loom window, then falls back to the player inventory slots.
func HitTestLoomGUI(w, h, mouseX, mouseY int) GUISlotHit {
	scale := CalculateGUIScaleFromDimensions(w, h)
	gx, gy := w/2-88*scale, h/2-83*scale
	for index, pos := range [][2]int{{30, 17}, {30, 35}, {30, 53}} {
		sx, sy := gx+pos[0]*scale, gy+pos[1]*scale
		if mouseX >= sx && mouseX < sx+18*scale && mouseY >= sy && mouseY < sy+18*scale {
			return GUISlotHit{Type: SlotLoomInput, Index: index}
		}
	}
	sx, sy := gx+124*scale, gy+35*scale
	if mouseX >= sx && mouseX < sx+18*scale && mouseY >= sy && mouseY < sy+18*scale {
		return GUISlotHit{Type: SlotLoomOutput, Index: 0}
	}
	for _, control := range []struct {
		typ  GUISlotType
		x, y int
	}{{SlotLoomPatternPrev, 69, 43}, {SlotLoomPatternNext, 101, 43}} {
		sx, sy := gx+control.x*scale, gy+control.y*scale
		if mouseX >= sx && mouseX < sx+12*scale && mouseY >= sy && mouseY < sy+12*scale {
			return GUISlotHit{Type: control.typ, Index: 0}
		}
	}
	invX, invY := gx+8*scale, gy+84*scale
	for row := 0; row < 3; row++ {
		for col := 0; col < 9; col++ {
			sx, sy := invX+col*18*scale, invY+row*18*scale
			if mouseX >= sx && mouseX < sx+18*scale && mouseY >= sy && mouseY < sy+18*scale {
				return GUISlotHit{Type: SlotInventory, Index: 9 + row*9 + col}
			}
		}
	}
	for col := 0; col < 9; col++ {
		sx, sy := invX+col*18*scale, gy+142*scale
		if mouseX >= sx && mouseX < sx+18*scale && mouseY >= sy && mouseY < sy+18*scale {
			return GUISlotHit{Type: SlotInventory, Index: col}
		}
	}
	return GUISlotHit{Type: SlotNone, Index: -1}
}

// HitTestGrindstoneGUI maps the two input slots and output slot, then player inventory.
func HitTestGrindstoneGUI(w, h, mouseX, mouseY int) GUISlotHit {
	scale := CalculateGUIScaleFromDimensions(w, h)
	gx, gy := w/2-88*scale, h/2-83*scale
	for index, pos := range [][2]int{{49, 17}, {49, 53}} {
		sx, sy := gx+pos[0]*scale, gy+pos[1]*scale
		if mouseX >= sx && mouseX < sx+18*scale && mouseY >= sy && mouseY < sy+18*scale {
			return GUISlotHit{Type: SlotGrindstoneInput, Index: index}
		}
	}
	sx, sy := gx+124*scale, gy+35*scale
	if mouseX >= sx && mouseX < sx+18*scale && mouseY >= sy && mouseY < sy+18*scale {
		return GUISlotHit{Type: SlotGrindstoneOutput}
	}
	invX, invY := gx+8*scale, gy+84*scale
	for row := 0; row < 3; row++ {
		for col := 0; col < 9; col++ {
			sx, sy := invX+col*18*scale, invY+row*18*scale
			if mouseX >= sx && mouseX < sx+18*scale && mouseY >= sy && mouseY < sy+18*scale {
				return GUISlotHit{Type: SlotInventory, Index: 9 + row*9 + col}
			}
		}
	}
	for col := 0; col < 9; col++ {
		sx, sy := invX+col*18*scale, gy+142*scale
		if mouseX >= sx && mouseX < sx+18*scale && mouseY >= sy && mouseY < sy+18*scale {
			return GUISlotHit{Type: SlotInventory, Index: col}
		}
	}
	return GUISlotHit{Type: SlotNone, Index: -1}
}

func drawContainerBackground(fb *Framebuffer, texture string, x, y, scale int) bool {
	image, ok := GetOfficialImage(texture)
	if !ok || image.Width < 176 || image.Height < 166 {
		return false
	}
	drawGUIImageRegion(fb, image, x, y, scale, 176, 166)
	return true
}

func drawFallbackContainerSlot(fb *Framebuffer, slotImage *RawImage, hasSlotImage bool, x, y, scale int) {
	if hasSlotImage && slotImage.Width == 18 && slotImage.Height == 18 {
		fb.DrawRawImageScaled(x, y, scale, slotImage)
		return
	}
	fb.DrawRect(x, y, 18*scale, 18*scale, 0xFF8B8B8B)
	fb.DrawRect(x+scale, y+scale, 16*scale, 16*scale, 0xFF373737)
}

func drawPlayerEquipmentSlots(fb *Framebuffer, inv *inventory.PlayerInventory, x, y, scale, mouseX, mouseY int) {
	slot, ok := GetOfficialImage("gui/sprites/container/slot.png")
	if !ok || slot.Width != 18 || slot.Height != 18 {
		return
	}
	for row := 0; row < 4; row++ {
		sx, sy := x+8*scale, y+(8+row*18)*scale
		fb.DrawRawImageScaled(sx, sy, scale, slot)
		if inv != nil {
			item := inv.Armor[3-row]
			if !item.IsEmpty() {
				fb.DrawItemStackIconScaled(sx+scale, sy+scale, item, scale)
				drawBundleOccupancyBar(fb, item, sx, sy, scale)
				if item.Count > 1 {
					fb.DrawNumberScaled(sx+17*scale, sy+10*scale, item.Count, 0xFFFFFFFF, scale)
				}
				drawCreativeDurabilityBar(fb, item, sx, sy, scale)
			}
		}
		if mouseX >= sx && mouseX < sx+18*scale && mouseY >= sy && mouseY < sy+18*scale {
			fb.DrawRect(sx+scale, sy+scale, 16*scale, 16*scale, 0x40FFFFFF)
		}
	}
	sx, sy := x+77*scale, y+62*scale
	fb.DrawRawImageScaled(sx, sy, scale, slot)
	if inv != nil && !inv.Offhand.IsEmpty() {
		fb.DrawItemStackIconScaled(sx+scale, sy+scale, inv.Offhand, scale)
		drawBundleOccupancyBar(fb, inv.Offhand, sx, sy, scale)
		if inv.Offhand.Count > 1 {
			fb.DrawNumberScaled(sx+17*scale, sy+10*scale, inv.Offhand.Count, 0xFFFFFFFF, scale)
		}
		drawCreativeDurabilityBar(fb, inv.Offhand, sx, sy, scale)
	}
	if mouseX >= sx && mouseX < sx+18*scale && mouseY >= sy && mouseY < sy+18*scale {
		fb.DrawRect(sx+scale, sy+scale, 16*scale, 16*scale, 0x40FFFFFF)
	}
}

func drawGUIImageRegion(fb *Framebuffer, image *RawImage, x, y, scale, width, height int) {
	if fb == nil || image == nil || scale <= 0 || width <= 0 || height <= 0 || image.Width <= 0 || image.Height <= 0 {
		return
	}
	if width > image.Width {
		width = image.Width
	}
	if height > image.Height {
		height = image.Height
	}
	drawCreativeTextureRegion(fb, x, y, scale, image, width, height)
}

func drawGUIImageSourceRegion(fb *Framebuffer, image *RawImage, sourceX, sourceY, x, y, scale, width, height int) {
	if fb == nil || image == nil || scale <= 0 || sourceX < 0 || sourceY < 0 || width <= 0 || height <= 0 ||
		sourceX+width > image.Width || sourceY+height > image.Height || image.Width <= 0 || image.Height > len(image.Pixels)/image.Width {
		return
	}
	for iy := 0; iy < height; iy++ {
		for ix := 0; ix < width; ix++ {
			color := image.Pixels[(sourceY+iy)*image.Width+sourceX+ix]
			if color>>24 != 0 {
				fb.DrawRect(x+ix*scale, y+iy*scale, scale, scale, color)
			}
		}
	}
}

func drawGUIProgressSprite(fb *Framebuffer, texture string, x, y, scale, cropWidth int) {
	image, ok := GetOfficialImage(texture)
	if !ok || image.Width <= 0 || image.Height <= 0 || scale <= 0 {
		return
	}
	if cropWidth < 0 {
		cropWidth = 0
	}
	if cropWidth > image.Width {
		cropWidth = image.Width
	}
	for iy := 0; iy < image.Height; iy++ {
		for ix := 0; ix < cropWidth; ix++ {
			color := image.Pixels[iy*image.Width+ix]
			if color>>24 != 0 {
				fb.DrawRect(x+ix*scale, y+iy*scale, scale, scale, color)
			}
		}
	}
}

// HitTestFurnaceGUI calculates which slot the mouse coordinates land on in the furnace GUI.
func HitTestFurnaceGUI(w, h, mouseX, mouseY int) GUISlotHit {
	scale := CalculateGUIScaleFromDimensions(w, h)
	gw := 176 * scale
	gh := 166 * scale
	gx := w/2 - gw/2
	gy := h/2 - gh/2

	slotSize := 18 * scale

	// 1. Furnace Slots
	inX := gx + 56*scale
	inY := gy + 17*scale
	if mouseX >= inX && mouseX < inX+slotSize && mouseY >= inY && mouseY < inY+slotSize {
		return GUISlotHit{Type: SlotFurnaceInput, Index: 0}
	}

	fuelX := gx + 56*scale
	fuelY := gy + 53*scale
	if mouseX >= fuelX && mouseX < fuelX+slotSize && mouseY >= fuelY && mouseY < fuelY+slotSize {
		return GUISlotHit{Type: SlotFurnaceFuel, Index: 1}
	}

	outX := gx + 116*scale
	outY := gy + 35*scale
	outSize := 18 * scale
	if mouseX >= outX && mouseX < outX+outSize && mouseY >= outY && mouseY < outY+outSize {
		return GUISlotHit{Type: SlotFurnaceOutput, Index: 2}
	}

	// 2. Main Storage Inventory (Slots 9..35)
	invStartX := gx + 8*scale
	invStartY := gy + 84*scale
	for row := 0; row < 3; row++ {
		for col := 0; col < 9; col++ {
			sx := invStartX + col*slotSize
			sy := invStartY + row*slotSize
			if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
				return GUISlotHit{Type: SlotInventory, Index: 9 + row*9 + col}
			}
		}
	}

	// 3. Hotbar (Slots 0..8)
	hotbarY := gy + 142*scale
	for col := 0; col < 9; col++ {
		sx := invStartX + col*slotSize
		sy := hotbarY
		if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
			return GUISlotHit{Type: SlotInventory, Index: col}
		}
	}

	return GUISlotHit{Type: SlotNone, Index: -1}
}

// HitTestHopperGUI maps screen coordinates to the five hopper slots and player inventory.
func HitTestHopperGUI(w, h, mouseX, mouseY int) GUISlotHit {
	scale := CalculateGUIScaleFromDimensions(w, h)
	gw, gh := 176*scale, 133*scale
	gx, gy := w/2-gw/2, h/2-gh/2
	slotSize := 18 * scale
	for slot := 0; slot < 5; slot++ {
		sx, sy := gx+(44+slot*18)*scale, gy+20*scale
		if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
			return GUISlotHit{Type: SlotHopperItem, Index: slot}
		}
	}
	invStartX, invStartY := gx+8*scale, gy+51*scale
	for row := 0; row < 3; row++ {
		for col := 0; col < 9; col++ {
			sx, sy := invStartX+col*slotSize, invStartY+row*slotSize
			if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
				return GUISlotHit{Type: SlotInventory, Index: 9 + row*9 + col}
			}
		}
	}
	for col := 0; col < 9; col++ {
		sx, sy := invStartX+col*slotSize, gy+109*scale
		if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
			return GUISlotHit{Type: SlotInventory, Index: col}
		}
	}
	return GUISlotHit{Type: SlotNone, Index: -1}
}

// HitTestCrafterGUI maps coordinates to the crafter's 3x3 input grid and the
// player inventory. Disabled inputs still hit their crafter slot so the client
// can toggle them when the cursor is empty.
func HitTestCrafterGUI(w, h, mouseX, mouseY int) GUISlotHit {
	scale := CalculateGUIScaleFromDimensions(w, h)
	gx, gy := w/2-(176*scale)/2, h/2-(133*scale)/2
	slotSize := 18 * scale
	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			sx := gx + (30+col*18)*scale
			sy := gy + (17+row*18)*scale
			if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
				return GUISlotHit{Type: SlotCrafterItem, Index: row*3 + col}
			}
		}
	}
	inventoryX, inventoryY := gx+8*scale, gy+51*scale
	for row := 0; row < 3; row++ {
		for col := 0; col < 9; col++ {
			sx, sy := inventoryX+col*slotSize, inventoryY+row*slotSize
			if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
				return GUISlotHit{Type: SlotInventory, Index: 9 + row*9 + col}
			}
		}
	}
	for col := 0; col < 9; col++ {
		sx, sy := inventoryX+col*slotSize, gy+109*scale
		if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
			return GUISlotHit{Type: SlotInventory, Index: col}
		}
	}
	return GUISlotHit{Type: SlotNone, Index: -1}
}

// HitTestChestGUI maps coordinates to a 27-slot chest followed by player storage.
func HitTestChestGUI(w, h, mouseX, mouseY int) GUISlotHit {
	scale := CalculateGUIScaleFromDimensions(w, h)
	gx, gy := w/2-88*scale, h/2-83*scale
	slotSize := 18 * scale
	for slot := 0; slot < 27; slot++ {
		sx := gx + (8+slot%9*18)*scale
		sy := gy + (18+slot/9*18)*scale
		if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
			return GUISlotHit{Type: SlotChestItem, Index: slot}
		}
	}
	invStartX, invStartY := gx+8*scale, gy+84*scale
	for row := 0; row < 3; row++ {
		for col := 0; col < 9; col++ {
			sx, sy := invStartX+col*slotSize, invStartY+row*slotSize
			if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
				return GUISlotHit{Type: SlotInventory, Index: 9 + row*9 + col}
			}
		}
	}
	for col := 0; col < 9; col++ {
		sx, sy := invStartX+col*slotSize, gy+142*scale
		if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
			return GUISlotHit{Type: SlotInventory, Index: col}
		}
	}
	return GUISlotHit{Type: SlotNone, Index: -1}
}

// HitTestDoubleChestGUI maps coordinates for the six-row chest and player inventory.
func HitTestDoubleChestGUI(w, h, mouseX, mouseY int) GUISlotHit {
	scale := CalculateGUIScaleFromDimensions(w, h)
	gx, gy := w/2-88*scale, h/2-111*scale
	slotSize := 18 * scale
	for slot := 0; slot < 54; slot++ {
		sx := gx + (8+slot%9*18)*scale
		sy := gy + (18+slot/9*18)*scale
		if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
			return GUISlotHit{Type: SlotChestItem, Index: slot}
		}
	}
	invStartX, invStartY := gx+8*scale, gy+140*scale
	for row := 0; row < 3; row++ {
		for col := 0; col < 9; col++ {
			sx, sy := invStartX+col*slotSize, invStartY+row*slotSize
			if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
				return GUISlotHit{Type: SlotInventory, Index: 9 + row*9 + col}
			}
		}
	}
	for col := 0; col < 9; col++ {
		sx, sy := invStartX+col*slotSize, gy+198*scale
		if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
			return GUISlotHit{Type: SlotInventory, Index: col}
		}
	}
	return GUISlotHit{Type: SlotNone, Index: -1}
}

// DrawCraftingGUI renders authentic Minecraft 2x2 player inventory or 3x3 crafting table GUI.
func (fb *Framebuffer) DrawCraftingGUI(inv *inventory.PlayerInventory, craftGrid []inventory.ItemStack, craftResult inventory.ItemStack, is3x3 bool, cursorItem inventory.ItemStack, mouseX, mouseY int) {
	if !framebufferHasPixels(fb) || inv == nil {
		return
	}

	scale := fb.CalculateGUIScale()

	// 1. Dark semi-transparent background overlay
	for y := 0; y < fb.Height; y++ {
		rowOffset := y * fb.Width
		for x := 0; x < fb.Width; x++ {
			c := fb.Color[rowOffset+x]
			r := ((c >> 16) & 0xFF) / 3
			g := ((c >> 8) & 0xFF) / 3
			b := (c & 0xFF) / 3
			fb.Color[rowOffset+x] = 0xFF000000 | (r << 16) | (g << 8) | b
		}
	}

	// 2. Centered dialog box (176x166 * scale)
	gw := 176 * scale
	gh := 166 * scale
	gx := fb.Width/2 - gw/2
	gy := fb.Height/2 - gh/2

	slotSize := 18 * scale

	texture := "gui/container/crafting_table.png"
	if !is3x3 {
		texture = "gui/container/inventory.png"
	}
	if !drawContainerBackground(fb, texture, gx, gy, scale) {
		fb.DrawRect(gx, gy, gw, gh, 0xFFC6C6C6)
	}
	if !is3x3 {
		fb.DrawRect(gx+8*scale, gy+8*scale, 70*scale, 72*scale, 0xFFC6C6C6)
		drawCreativePlayerPreview(fb, inv, gx+52*scale, gy+12*scale, scale, mouseX, mouseY)
		drawPlayerEquipmentSlots(fb, inv, gx, gy, scale, mouseX, mouseY)
	}

	// Title
	if is3x3 {
		fb.DrawText5x7(gx+8*scale, gy+6*scale, "工作台", 0xFF404040, scale)
	} else {
		fb.DrawText5x7(gx+97*scale, gy+6*scale, "合成", 0xFF404040, scale)
	}

	// Crafting section
	if is3x3 {
		gridStartX := gx + 30*scale
		gridStartY := gy + 17*scale
		for row := 0; row < 3; row++ {
			for col := 0; col < 3; col++ {
				idx := row*3 + col
				sx := gridStartX + col*slotSize
				sy := gridStartY + row*slotSize
				if idx < len(craftGrid) && !craftGrid[idx].IsEmpty() {
					fb.DrawItemStackIconScaled(sx+scale, sy+scale, craftGrid[idx], scale)
					if craftGrid[idx].Count > 1 {
						fb.DrawNumberScaled(sx+17*scale, sy+10*scale, craftGrid[idx].Count, 0xFFFFFFFF, scale)
					}
				}
				if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
					fb.DrawRect(sx+scale, sy+scale, slotSize-2*scale, slotSize-2*scale, 0x40FFFFFF)
				}
			}
		}
		// 3x3 Result slot
		resX := gx + 124*scale
		resY := gy + 35*scale
		resSize := 18 * scale
		if !craftResult.IsEmpty() {
			fb.DrawItemStackIconScaled(resX+scale, resY+scale, craftResult, scale)
			if craftResult.Count > 1 {
				fb.DrawNumberScaled(resX+17*scale, resY+10*scale, craftResult.Count, 0xFFFFFFFF, scale)
			}
		}
		if mouseX >= resX && mouseX < resX+resSize && mouseY >= resY && mouseY < resY+resSize {
			fb.DrawRect(resX+scale, resY+scale, resSize-2*scale, resSize-2*scale, 0x40FFFFFF)
		}
	} else {
		gridStartX := gx + 98*scale
		gridStartY := gy + 18*scale
		for row := 0; row < 2; row++ {
			for col := 0; col < 2; col++ {
				idx := row*2 + col
				sx := gridStartX + col*slotSize
				sy := gridStartY + row*slotSize
				if idx < len(craftGrid) && !craftGrid[idx].IsEmpty() {
					fb.DrawItemStackIconScaled(sx+scale, sy+scale, craftGrid[idx], scale)
					if craftGrid[idx].Count > 1 {
						fb.DrawNumberScaled(sx+17*scale, sy+10*scale, craftGrid[idx].Count, 0xFFFFFFFF, scale)
					}
				}
				if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
					fb.DrawRect(sx+scale, sy+scale, slotSize-2*scale, slotSize-2*scale, 0x40FFFFFF)
				}
			}
		}
		// Result slot
		resX := gx + 154*scale
		resY := gy + 36*scale
		resSize := 18 * scale
		if !craftResult.IsEmpty() {
			fb.DrawItemStackIconScaled(resX+scale, resY+scale, craftResult, scale)
			if craftResult.Count > 1 {
				fb.DrawNumberScaled(resX+17*scale, resY+10*scale, craftResult.Count, 0xFFFFFFFF, scale)
			}
		}
		if mouseX >= resX && mouseX < resX+resSize && mouseY >= resY && mouseY < resY+resSize {
			fb.DrawRect(resX+scale, resY+scale, resSize-2*scale, resSize-2*scale, 0x40FFFFFF)
		}
	}

	// Inventory Label
	fb.DrawText5x7(gx+8*scale, gy+72*scale, "物品栏", 0xFF404040, scale)

	// Main Storage Inventory (Slots 9..35)
	invStartX := gx + 8*scale
	invStartY := gy + 84*scale
	for row := 0; row < 3; row++ {
		for col := 0; col < 9; col++ {
			slotIdx := 9 + row*9 + col
			sx := invStartX + col*slotSize
			sy := invStartY + row*slotSize

			item := inv.Slots[slotIdx]
			if !item.IsEmpty() {
				fb.DrawItemStackIconScaled(sx+scale, sy+scale, item, scale)
				drawBundleOccupancyBar(fb, item, sx, sy, scale)
				if item.Count > 1 {
					fb.DrawNumberScaled(sx+17*scale, sy+10*scale, item.Count, 0xFFFFFFFF, scale)
				}
				props, isTool := inventory.GetToolProperties(item.ItemID)
				if isTool && item.Damage > 0 && props.MaxDurability > 0 {
					durRatio := float32(props.MaxDurability-item.Damage) / float32(props.MaxDurability)
					if durRatio < 0 {
						durRatio = 0
					}
					barW := int(durRatio * float32(14*scale))
					fb.DrawRect(sx+2*scale, sy+15*scale, 14*scale, 2*scale, 0xFF000000)
					barCol := uint32(0xFF00FF00)
					if durRatio < 0.25 {
						barCol = 0xFFFF0000
					} else if durRatio < 0.50 {
						barCol = 0xFFFFFF00
					}
					fb.DrawRect(sx+2*scale, sy+15*scale, barW, scale, barCol)
				}
			}
			if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
				fb.DrawRect(sx+scale, sy+scale, slotSize-2*scale, slotSize-2*scale, 0x40FFFFFF)
			}
		}
	}

	// Hotbar (Slots 0..8)
	hotbarY := gy + 142*scale
	for col := 0; col < 9; col++ {
		sx := invStartX + col*slotSize
		sy := hotbarY

		item := inv.Slots[col]
		if !item.IsEmpty() {
			fb.DrawItemStackIconScaled(sx+scale, sy+scale, item, scale)
			drawBundleOccupancyBar(fb, item, sx, sy, scale)
			if item.Count > 1 {
				fb.DrawNumberScaled(sx+17*scale, sy+10*scale, item.Count, 0xFFFFFFFF, scale)
			}
			props, isTool := inventory.GetToolProperties(item.ItemID)
			if isTool && item.Damage > 0 && props.MaxDurability > 0 {
				durRatio := float32(props.MaxDurability-item.Damage) / float32(props.MaxDurability)
				if durRatio < 0 {
					durRatio = 0
				}
				barW := int(durRatio * float32(14*scale))
				fb.DrawRect(sx+2*scale, sy+15*scale, 14*scale, 2*scale, 0xFF000000)
				barCol := uint32(0xFF00FF00)
				if durRatio < 0.25 {
					barCol = 0xFFFF0000
				} else if durRatio < 0.50 {
					barCol = 0xFFFFFF00
				}
				fb.DrawRect(sx+2*scale, sy+15*scale, barW, scale, barCol)
			}
		}
		if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
			fb.DrawRect(sx+scale, sy+scale, slotSize-2*scale, slotSize-2*scale, 0x40FFFFFF)
		}
	}

	// Floating Cursor Item
	if !cursorItem.IsEmpty() && mouseX >= 0 && mouseY >= 0 {
		cx := mouseX - 8*scale
		cy := mouseY - 8*scale
		fb.DrawItemStackIconScaled(cx, cy, cursorItem, scale)
		drawBundleOccupancyBar(fb, cursorItem, cx-scale, cy-scale, scale)
		if cursorItem.Count > 1 {
			fb.DrawNumberScaled(cx+16*scale, cy+10*scale, cursorItem.Count, 0xFFFFFFFF, scale)
		}
	}
}

// DrawFurnaceGUI renders authentic Minecraft furnace smelting dialog with flame and progress animations.
func (fb *Framebuffer) DrawFurnaceGUI(furnace *inventory.FurnaceBlockEntity, inv *inventory.PlayerInventory, cursorItem inventory.ItemStack, mouseX, mouseY int) {
	if !framebufferHasPixels(fb) || inv == nil {
		return
	}

	scale := fb.CalculateGUIScale()

	// 1. Dark semi-transparent background overlay
	for y := 0; y < fb.Height; y++ {
		rowOffset := y * fb.Width
		for x := 0; x < fb.Width; x++ {
			c := fb.Color[rowOffset+x]
			r := ((c >> 16) & 0xFF) / 3
			g := ((c >> 8) & 0xFF) / 3
			b := (c & 0xFF) / 3
			fb.Color[rowOffset+x] = 0xFF000000 | (r << 16) | (g << 8) | b
		}
	}

	// 2. Centered dialog box (176x166 * scale)
	gw := 176 * scale
	gh := 166 * scale
	gx := fb.Width/2 - gw/2
	gy := fb.Height/2 - gh/2

	slotSize := 18 * scale

	if !drawContainerBackground(fb, "gui/container/furnace.png", gx, gy, scale) {
		fb.DrawRect(gx, gy, gw, gh, 0xFFC6C6C6)
	}

	// Title
	fb.DrawText5x7(gx+8*scale, gy+6*scale, "熔炉", 0xFF404040, scale)

	// Smelting Input Slot
	inX := gx + 56*scale
	inY := gy + 17*scale
	if furnace != nil && !furnace.InputSlot.IsEmpty() {
		fb.DrawItemStackIconScaled(inX+scale, inY+scale, furnace.InputSlot, scale)
		if furnace.InputSlot.Count > 1 {
			fb.DrawNumberScaled(inX+17*scale, inY+10*scale, furnace.InputSlot.Count, 0xFFFFFFFF, scale)
		}
	}
	if mouseX >= inX && mouseX < inX+slotSize && mouseY >= inY && mouseY < inY+slotSize {
		fb.DrawRect(inX+scale, inY+scale, slotSize-2*scale, slotSize-2*scale, 0x40FFFFFF)
	}

	// Burning Flame Indicator
	flameX := gx + 56*scale
	flameY := gy + 37*scale
	if furnace != nil && furnace.IsBurning() {
		drawGUIProgressSprite(fb, "gui/sprites/container/furnace/lit_progress.png", flameX, flameY, scale, 14)
	}

	// Fuel Slot
	fuelX := gx + 56*scale
	fuelY := gy + 53*scale
	if furnace != nil && !furnace.FuelSlot.IsEmpty() {
		fb.DrawItemStackIconScaled(fuelX+scale, fuelY+scale, furnace.FuelSlot, scale)
		if furnace.FuelSlot.Count > 1 {
			fb.DrawNumberScaled(fuelX+17*scale, fuelY+10*scale, furnace.FuelSlot.Count, 0xFFFFFFFF, scale)
		}
	}
	if mouseX >= fuelX && mouseX < fuelX+slotSize && mouseY >= fuelY && mouseY < fuelY+slotSize {
		fb.DrawRect(fuelX+scale, fuelY+scale, slotSize-2*scale, slotSize-2*scale, 0x40FFFFFF)
	}

	// Cook Progress Arrow
	arrowX := gx + 79*scale
	arrowY := gy + 35*scale
	if furnace != nil && furnace.CookTimeTotal > 0 && furnace.CookTimeProgress > 0 {
		cookRatio := float32(furnace.CookTimeProgress) / float32(furnace.CookTimeTotal)
		if cookRatio > 1.0 {
			cookRatio = 1.0
		}
		progW := int(cookRatio * 24)
		if progW > 0 {
			drawGUIProgressSprite(fb, "gui/sprites/container/furnace/burn_progress.png", arrowX, arrowY, scale, progW)
		}
	}

	// Output Slot
	outX := gx + 116*scale
	outY := gy + 35*scale
	outSize := 18 * scale
	if furnace != nil && !furnace.OutputSlot.IsEmpty() {
		fb.DrawItemStackIconScaled(outX+scale, outY+scale, furnace.OutputSlot, scale)
		if furnace.OutputSlot.Count > 1 {
			fb.DrawNumberScaled(outX+17*scale, outY+10*scale, furnace.OutputSlot.Count, 0xFFFFFFFF, scale)
		}
	}
	if mouseX >= outX && mouseX < outX+outSize && mouseY >= outY && mouseY < outY+outSize {
		fb.DrawRect(outX+scale, outY+scale, outSize-2*scale, outSize-2*scale, 0x40FFFFFF)
	}

	// Inventory Label
	fb.DrawText5x7(gx+8*scale, gy+72*scale, "物品栏", 0xFF404040, scale)

	// Main Storage Inventory (Slots 9..35)
	invStartX := gx + 8*scale
	invStartY := gy + 84*scale
	for row := 0; row < 3; row++ {
		for col := 0; col < 9; col++ {
			slotIdx := 9 + row*9 + col
			sx := invStartX + col*slotSize
			sy := invStartY + row*slotSize

			item := inv.Slots[slotIdx]
			if !item.IsEmpty() {
				fb.DrawItemStackIconScaled(sx+scale, sy+scale, item, scale)
				drawBundleOccupancyBar(fb, item, sx, sy, scale)
				if item.Count > 1 {
					fb.DrawNumberScaled(sx+17*scale, sy+10*scale, item.Count, 0xFFFFFFFF, scale)
				}
				props, isTool := inventory.GetToolProperties(item.ItemID)
				if isTool && item.Damage > 0 && props.MaxDurability > 0 {
					durRatio := float32(props.MaxDurability-item.Damage) / float32(props.MaxDurability)
					if durRatio < 0 {
						durRatio = 0
					}
					barW := int(durRatio * float32(14*scale))
					fb.DrawRect(sx+2*scale, sy+15*scale, 14*scale, 2*scale, 0xFF000000)
					barCol := uint32(0xFF00FF00)
					if durRatio < 0.25 {
						barCol = 0xFFFF0000
					} else if durRatio < 0.50 {
						barCol = 0xFFFFFF00
					}
					fb.DrawRect(sx+2*scale, sy+15*scale, barW, scale, barCol)
				}
			}
			if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
				fb.DrawRect(sx+scale, sy+scale, slotSize-2*scale, slotSize-2*scale, 0x40FFFFFF)
			}
		}
	}

	// Hotbar (Slots 0..8)
	hotbarY := gy + 142*scale
	for col := 0; col < 9; col++ {
		sx := invStartX + col*slotSize
		sy := hotbarY

		item := inv.Slots[col]
		if !item.IsEmpty() {
			fb.DrawItemStackIconScaled(sx+scale, sy+scale, item, scale)
			drawBundleOccupancyBar(fb, item, sx, sy, scale)
			if item.Count > 1 {
				fb.DrawNumberScaled(sx+17*scale, sy+10*scale, item.Count, 0xFFFFFFFF, scale)
			}
			props, isTool := inventory.GetToolProperties(item.ItemID)
			if isTool && item.Damage > 0 && props.MaxDurability > 0 {
				durRatio := float32(props.MaxDurability-item.Damage) / float32(props.MaxDurability)
				if durRatio < 0 {
					durRatio = 0
				}
				barW := int(durRatio * float32(14*scale))
				fb.DrawRect(sx+2*scale, sy+15*scale, 14*scale, 2*scale, 0xFF000000)
				barCol := uint32(0xFF00FF00)
				if durRatio < 0.25 {
					barCol = 0xFFFF0000
				} else if durRatio < 0.50 {
					barCol = 0xFFFFFF00
				}
				fb.DrawRect(sx+2*scale, sy+15*scale, barW, scale, barCol)
			}
		}
		if mouseX >= sx && mouseX < sx+slotSize && mouseY >= sy && mouseY < sy+slotSize {
			fb.DrawRect(sx+scale, sy+scale, slotSize-2*scale, slotSize-2*scale, 0x40FFFFFF)
		}
	}

	// Floating Cursor Item
	if !cursorItem.IsEmpty() && mouseX >= 0 && mouseY >= 0 {
		cx := mouseX - 8*scale
		cy := mouseY - 8*scale
		fb.DrawItemStackIconScaled(cx, cy, cursorItem, scale)
		drawBundleOccupancyBar(fb, cursorItem, cx-scale, cy-scale, scale)
		if cursorItem.Count > 1 {
			fb.DrawNumberScaled(cx+16*scale, cy+10*scale, cursorItem.Count, 0xFFFFFFFF, scale)
		}
	}
}

// DrawHopperGUI renders the vanilla 176x133 hopper container arrangement with
// the bundled slot sprite, a five-slot row, the player inventory and cursor.
func (fb *Framebuffer) DrawHopperGUI(hopper *inventory.HopperBlockEntity, inv *inventory.PlayerInventory, cursorItem inventory.ItemStack, mouseX, mouseY int) {
	if !framebufferHasPixels(fb) || inv == nil {
		return
	}
	scale := fb.CalculateGUIScale()
	for y := 0; y < fb.Height; y++ {
		rowOffset := y * fb.Width
		for x := 0; x < fb.Width; x++ {
			c := fb.Color[rowOffset+x]
			fb.Color[rowOffset+x] = 0xFF000000 | (((c >> 16) & 0xFF) / 3 << 16) | (((c >> 8) & 0xFF) / 3 << 8) | ((c & 0xFF) / 3)
		}
	}
	gw, gh := 176*scale, 133*scale
	gx, gy := fb.Width/2-gw/2, fb.Height/2-gh/2
	background, hasBackground := GetOfficialImage("gui/container/hopper.png")
	if hasBackground && background.Width >= 176 && background.Height >= 133 {
		drawGUIImageRegion(fb, background, gx, gy, scale, 176, 133)
	} else {
		fb.DrawRect(gx, gy, gw, gh, 0xFFC6C6C6)
		fb.DrawRect(gx, gy, gw, scale, 0xFF404040)
		fb.DrawRect(gx, gy, scale, gh, 0xFF404040)
		fb.DrawRect(gx+gw-scale, gy, scale, gh, 0xFFFFFFFF)
		fb.DrawRect(gx, gy+gh-scale, gw, scale, 0xFFFFFFFF)
	}
	fb.DrawText5x7(gx+8*scale, gy+6*scale, "漏斗", 0xFF404040, scale)
	fb.DrawText5x7(gx+8*scale, gy+40*scale, "物品栏", 0xFF404040, scale)
	slotImage, hasSlotImage := GetOfficialImage("gui/sprites/container/slot.png")
	drawSlot := func(slot int, item inventory.ItemStack, x, y int) {
		if !hasBackground && hasSlotImage {
			fb.DrawRawImageScaled(x, y, scale, slotImage)
		} else if !hasBackground {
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
		if mouseX >= x && mouseX < x+18*scale && mouseY >= y && mouseY < y+18*scale {
			fb.DrawRect(x+scale, y+scale, 16*scale, 16*scale, 0x40FFFFFF)
		}
	}
	for slot := 0; slot < 5; slot++ {
		var item inventory.ItemStack
		if hopper != nil {
			item = hopper.Slots[slot]
		}
		drawSlot(slot, item, gx+(44+slot*18)*scale, gy+20*scale)
	}
	for row := 0; row < 3; row++ {
		for col := 0; col < 9; col++ {
			index := 9 + row*9 + col
			drawSlot(index, inv.Slots[index], gx+(8+col*18)*scale, gy+(51+row*18)*scale)
		}
	}
	for col := 0; col < 9; col++ {
		drawSlot(col, inv.Slots[col], gx+(8+col*18)*scale, gy+109*scale)
	}
	if !cursorItem.IsEmpty() && mouseX >= 0 && mouseY >= 0 {
		x, y := mouseX-8*scale, mouseY-8*scale
		fb.DrawItemStackIconScaled(x, y, cursorItem, scale)
		drawBundleOccupancyBar(fb, cursorItem, x-scale, y-scale, scale)
		if cursorItem.Count > 1 {
			fb.DrawNumberScaled(x+16*scale, y+10*scale, cursorItem.Count, 0xFFFFFFFF, scale)
		}
	}
}

// DrawChestGUI draws the Java 26.3 single-chest 176x166 layout from the bundled
// generic_54 texture, selecting its first three container rows and shared player panel.
func (fb *Framebuffer) DrawChestGUI(chest *inventory.ChestBlockEntity, inv *inventory.PlayerInventory, cursorItem inventory.ItemStack, mouseX, mouseY int) {
	fb.DrawContainerGUI("箱子", chest, inv, cursorItem, mouseX, mouseY)
}

// DrawContainerGUI draws a single 27-slot Java container layout for storage
// blocks that share the chest inventory screen geometry.
func (fb *Framebuffer) DrawContainerGUI(title string, chest *inventory.ChestBlockEntity, inv *inventory.PlayerInventory, cursorItem inventory.ItemStack, mouseX, mouseY int) {
	if !framebufferHasPixels(fb) || inv == nil {
		return
	}
	if title == "" {
		title = "箱子"
	}
	scale := fb.CalculateGUIScale()
	for y := 0; y < fb.Height; y++ {
		rowOffset := y * fb.Width
		for x := 0; x < fb.Width; x++ {
			color := fb.Color[rowOffset+x]
			fb.Color[rowOffset+x] = 0xFF000000 | (((color >> 16) & 0xFF) / 3 << 16) | (((color >> 8) & 0xFF) / 3 << 8) | ((color & 0xFF) / 3)
		}
	}
	const guiWidth, guiHeight = 176, 166
	gx, gy := fb.Width/2-guiWidth*scale/2, fb.Height/2-guiHeight*scale/2
	background, hasBackground := GetOfficialImage("gui/container/generic_54.png")
	if hasBackground && background.Width >= guiWidth && background.Height >= 222 {
		drawGUIImageSourceRegion(fb, background, 0, 0, gx, gy, scale, guiWidth, 71)
		drawGUIImageSourceRegion(fb, background, 0, 126, gx, gy+70*scale, scale, guiWidth, 96)
	} else {
		fb.DrawRect(gx, gy, guiWidth*scale, guiHeight*scale, 0xFFC6C6C6)
		fb.DrawRect(gx, gy, guiWidth*scale, scale, 0xFF404040)
		fb.DrawRect(gx, gy, scale, guiHeight*scale, 0xFF404040)
		fb.DrawRect(gx+(guiWidth-1)*scale, gy, scale, guiHeight*scale, 0xFFFFFFFF)
		fb.DrawRect(gx, gy+(guiHeight-1)*scale, guiWidth*scale, scale, 0xFFFFFFFF)
	}
	slotImage, hasSlotImage := GetOfficialImage("gui/sprites/container/slot.png")
	fb.DrawText5x7(gx+8*scale, gy+6*scale, title, 0xFF404040, scale)
	fb.DrawText5x7(gx+8*scale, gy+76*scale, "物品栏", 0xFF404040, scale)
	drawSlot := func(item inventory.ItemStack, slotX, slotY int) {
		if !hasBackground {
			drawFallbackContainerSlot(fb, slotImage, hasSlotImage, slotX, slotY, scale)
		}
		if !item.IsEmpty() {
			fb.DrawItemStackIconScaled(slotX+scale, slotY+scale, item, scale)
			drawBundleOccupancyBar(fb, item, slotX, slotY, scale)
			if item.Count > 1 {
				fb.DrawNumberScaled(slotX+17*scale, slotY+10*scale, item.Count, 0xFFFFFFFF, scale)
			}
		}
		if mouseX >= slotX && mouseX < slotX+18*scale && mouseY >= slotY && mouseY < slotY+18*scale {
			fb.DrawRect(slotX+scale, slotY+scale, 16*scale, 16*scale, 0x40FFFFFF)
		}
	}
	for slot := 0; slot < 27; slot++ {
		var item inventory.ItemStack
		if chest != nil {
			item = chest.Slots[slot]
		}
		drawSlot(item, gx+(8+slot%9*18)*scale, gy+(18+slot/9*18)*scale)
	}
	for row := 0; row < 3; row++ {
		for col := 0; col < 9; col++ {
			index := 9 + row*9 + col
			drawSlot(inv.Slots[index], gx+(8+col*18)*scale, gy+(84+row*18)*scale)
		}
	}
	for col := 0; col < 9; col++ {
		drawSlot(inv.Slots[col], gx+(8+col*18)*scale, gy+142*scale)
	}
	if !cursorItem.IsEmpty() && mouseX >= 0 && mouseY >= 0 {
		x, y := mouseX-8*scale, mouseY-8*scale
		fb.DrawItemStackIconScaled(x, y, cursorItem, scale)
		drawBundleOccupancyBar(fb, cursorItem, x-scale, y-scale, scale)
		if cursorItem.Count > 1 {
			fb.DrawNumberScaled(x+16*scale, y+10*scale, cursorItem.Count, 0xFFFFFFFF, scale)
		}
	}
}

// DrawDoubleChestGUI renders the vanilla 54-slot chest background and combines
// two separately persisted single-chest inventories in the visible slot order.
func (fb *Framebuffer) DrawDoubleChestGUI(first, second *inventory.ChestBlockEntity, inv *inventory.PlayerInventory, cursorItem inventory.ItemStack, mouseX, mouseY int) {
	if fb == nil || inv == nil {
		return
	}
	scale := fb.CalculateGUIScale()
	for y := 0; y < fb.Height; y++ {
		rowOffset := y * fb.Width
		for x := 0; x < fb.Width; x++ {
			color := fb.Color[rowOffset+x]
			fb.Color[rowOffset+x] = 0xFF000000 | (((color >> 16) & 0xFF) / 3 << 16) | (((color >> 8) & 0xFF) / 3 << 8) | ((color & 0xFF) / 3)
		}
	}
	const guiWidth, guiHeight = 176, 222
	gx, gy := fb.Width/2-guiWidth*scale/2, fb.Height/2-guiHeight*scale/2
	background, hasBackground := GetOfficialImage("gui/container/generic_54.png")
	if hasBackground && background.Width >= guiWidth && background.Height >= guiHeight {
		drawGUIImageSourceRegion(fb, background, 0, 0, gx, gy, scale, guiWidth, guiHeight)
	} else {
		fb.DrawRect(gx, gy, guiWidth*scale, guiHeight*scale, 0xFFC6C6C6)
		fb.DrawRect(gx, gy, guiWidth*scale, scale, 0xFF404040)
		fb.DrawRect(gx, gy, scale, guiHeight*scale, 0xFF404040)
		fb.DrawRect(gx+(guiWidth-1)*scale, gy, scale, guiHeight*scale, 0xFFFFFFFF)
		fb.DrawRect(gx, gy+(guiHeight-1)*scale, guiWidth*scale, scale, 0xFFFFFFFF)
	}
	slotImage, hasSlotImage := GetOfficialImage("gui/sprites/container/slot.png")
	fb.DrawText5x7(gx+8*scale, gy+6*scale, "大型箱子", 0xFF404040, scale)
	fb.DrawText5x7(gx+8*scale, gy+128*scale, "物品栏", 0xFF404040, scale)
	drawSlot := func(item inventory.ItemStack, slotX, slotY int) {
		if !hasBackground {
			drawFallbackContainerSlot(fb, slotImage, hasSlotImage, slotX, slotY, scale)
		}
		if !item.IsEmpty() {
			fb.DrawItemStackIconScaled(slotX+scale, slotY+scale, item, scale)
			drawBundleOccupancyBar(fb, item, slotX, slotY, scale)
			if item.Count > 1 {
				fb.DrawNumberScaled(slotX+17*scale, slotY+10*scale, item.Count, 0xFFFFFFFF, scale)
			}
		}
		if mouseX >= slotX && mouseX < slotX+18*scale && mouseY >= slotY && mouseY < slotY+18*scale {
			fb.DrawRect(slotX+scale, slotY+scale, 16*scale, 16*scale, 0x40FFFFFF)
		}
	}
	for slot := 0; slot < 54; slot++ {
		var item inventory.ItemStack
		if slot < 27 && first != nil {
			item = first.Slots[slot]
		} else if slot >= 27 && second != nil {
			item = second.Slots[slot-27]
		}
		drawSlot(item, gx+(8+slot%9*18)*scale, gy+(18+slot/9*18)*scale)
	}
	for row := 0; row < 3; row++ {
		for col := 0; col < 9; col++ {
			index := 9 + row*9 + col
			drawSlot(inv.Slots[index], gx+(8+col*18)*scale, gy+(140+row*18)*scale)
		}
	}
	for col := 0; col < 9; col++ {
		drawSlot(inv.Slots[col], gx+(8+col*18)*scale, gy+198*scale)
	}
	if !cursorItem.IsEmpty() && mouseX >= 0 && mouseY >= 0 {
		x, y := mouseX-8*scale, mouseY-8*scale
		fb.DrawItemStackIconScaled(x, y, cursorItem, scale)
		drawBundleOccupancyBar(fb, cursorItem, x-scale, y-scale, scale)
		if cursorItem.Count > 1 {
			fb.DrawNumberScaled(x+16*scale, y+10*scale, cursorItem.Count, 0xFFFFFFFF, scale)
		}
	}
}

// TitleScreenButtons contains the action rectangles used by the Java title screen.
type TitleScreenButtons struct {
	Singleplayer  [4]int
	Multiplayer   [4]int
	Online        [4]int
	Options       [4]int
	Quit          [4]int
	Friends       [4]int
	Language      [4]int
	Accessibility [4]int
}

// DrawTitleScreen renders the supported title screen actions and retains the
// legacy three-rectangle return value for existing callers.
func (fb *Framebuffer) DrawTitleScreen(mouseX, mouseY int) (spBtn, mpBtn, quitBtn [4]int) {
	buttons := fb.DrawTitleScreenWithActions(mouseX, mouseY)
	return buttons.Singleplayer, buttons.Multiplayer, buttons.Quit
}

// DrawTitleScreenWithActions follows Java 26.3's menu row spacing, bottom
// options/quit split, icon row and official sprite assets.
func (fb *Framebuffer) DrawTitleScreenWithActions(mouseX, mouseY int) (buttons TitleScreenButtons) {
	if !framebufferHasPixels(fb) {
		return buttons
	}
	drawTitlePanorama(fb)

	scale := CalculateGUIScaleFromDimensions(fb.Width, fb.Height)
	if scale < 1 {
		scale = 1
	}
	logicalW, logicalH := fb.Width/scale, fb.Height/scale
	if logo, ok := GetOfficialImage("gui/title/minecraft.png"); ok {
		drawTitleImageRegion(fb, (logicalW-256)/2*scale, 30*scale, scale, logo, 256, 64)
	}
	if edition, ok := GetOfficialImage("gui/title/edition.png"); ok {
		drawTitleImageRegion(fb, (logicalW-128)/2*scale, (30+44-7)*scale, scale, edition, 128, 16)
	}

	menuY := (logicalH/4 + 48) * scale
	mainWidth, buttonHeight := 200*scale, 20*scale
	mainX := (logicalW - 200) / 2 * scale
	drawMenuButton := func(x, y, width int, label string, enabled bool) [4]int {
		rect := [4]int{x, y, width, buttonHeight}
		hovered := enabled && mouseX >= x && mouseX < x+width && mouseY >= y && mouseY < y+buttonHeight
		texture := "gui/sprites/widget/button_disabled.png"
		if enabled {
			texture = "gui/sprites/widget/button.png"
			if hovered {
				texture = "gui/sprites/widget/button_highlighted.png"
			}
		}
		if sprite, ok := GetOfficialImage(texture); ok {
			drawNineSliceRawImage(fb, sprite, x, y, scale, width, buttonHeight, 3, true)
		} else {
			fb.DrawButton(x, y, width, buttonHeight, "", hovered)
		}
		textWidth := MeasureText5x7(label, scale)
		textY := y + (buttonHeight-7*scale)/2
		textColor := uint32(0xFFFFFFFF)
		if !enabled {
			textColor = 0xFF9B9B9B
		}
		fb.DrawText5x7(x+(width-textWidth)/2, textY, label, textColor, scale)
		return rect
	}

	// Java lays out three 200x20 action rows, a 20px icon row, then two
	// 98x20 buttons separated by four logical pixels.
	buttons.Singleplayer = drawMenuButton(mainX, menuY, mainWidth, "单人游戏", true)
	buttons.Multiplayer = drawMenuButton(mainX, menuY+24*scale, mainWidth, "多人游戏", true)
	buttons.Online = drawMenuButton(mainX, menuY+48*scale, mainWidth, "在线游戏", false)
	iconY := menuY + 72*scale
	iconStartX := (logicalW/2 - 34) * scale
	buttons.Friends = drawTitleIconButton(fb, iconStartX, iconY, scale, "gui/sprites/friends/friends.png", mouseX, mouseY)
	buttons.Language = drawTitleIconButton(fb, iconStartX+24*scale, iconY, scale, "gui/sprites/icon/language.png", mouseX, mouseY)
	buttons.Accessibility = drawTitleIconButton(fb, iconStartX+48*scale, iconY, scale, "gui/sprites/icon/accessibility.png", mouseX, mouseY)
	bottomY := menuY + 96*scale
	leftX := (logicalW/2 - 100) * scale
	rightX := (logicalW/2 + 2) * scale
	buttons.Options = drawMenuButton(leftX, bottomY, 98*scale, "选项", true)
	buttons.Quit = drawMenuButton(rightX, bottomY, 98*scale, "退出游戏", true)

	copyRight := "Mojang AB"
	copyWidth := MeasureText5x7(copyRight, scale)
	fb.DrawText5x7(fb.Width-copyWidth-2*scale, fb.Height-10*scale, copyRight, 0xFFFFFFFF, scale)

	return buttons
}

func drawTitleIconButton(fb *Framebuffer, x, y, scale int, iconPath string, mouseX, mouseY int) [4]int {
	w, h := 20*scale, 20*scale
	if button, ok := GetOfficialImage("gui/sprites/widget/button_disabled.png"); ok {
		drawNineSliceRawImage(fb, button, x, y, scale, w, h, 3, true)
	}
	if icon, ok := GetOfficialImage(iconPath); ok {
		drawTitleImageRegion(fb, x+2*scale, y+2*scale, scale, icon, 15, 15)
	}
	return [4]int{x, y, w, h}
}

// DrawOptionsScreen presents the first functional client setting and its
// return action. The chosen GUI scale is shared by rendering and hit testing.
func (fb *Framebuffer) DrawOptionsScreen(guiScaleChoice, mouseX, mouseY int) (scaleButton, doneButton [4]int) {
	scaleButton, _, doneButton = fb.DrawOptionsScreenWithOperatorItems(guiScaleChoice, false, mouseX, mouseY)
	return scaleButton, doneButton
}

// DrawOptionsScreenWithOperatorItems draws the GUI scale and operator-tab
// preferences and returns their hit rectangles with the Done button.
func (fb *Framebuffer) DrawOptionsScreenWithOperatorItems(guiScaleChoice int, operatorItemsTab bool, mouseX, mouseY int) (scaleButton, operatorButton, doneButton [4]int) {
	if !framebufferHasPixels(fb) {
		return scaleButton, operatorButton, doneButton
	}
	drawTitlePanorama(fb)
	for i, color := range fb.Color {
		r := ((color >> 16) & 0xFF) / 4
		g := ((color >> 8) & 0xFF) / 4
		b := (color & 0xFF) / 4
		fb.Color[i] = 0xFF000000 | (r << 16) | (g << 8) | b
	}
	scale := CalculateGUIScaleFromDimensions(fb.Width, fb.Height)
	panelW := min(320*scale, fb.Width-16*scale)
	panelH := min(180*scale, fb.Height-16*scale)
	if panelW < 120 || panelH < 90 {
		return scaleButton, operatorButton, doneButton
	}
	x, y := (fb.Width-panelW)/2, (fb.Height-panelH)/2
	fb.DrawRect(x, y, panelW, panelH, 0xFF282828)
	fb.DrawRect(x+2*scale, y+2*scale, panelW-4*scale, panelH-4*scale, 0xFF3C3C3C)
	fb.DrawText5x7(x+(panelW-MeasureText5x7("选项", 2*scale))/2, y+12*scale, "选项", 0xFFFFFFFF, 2*scale)
	fb.DrawText5x7(x+18*scale, y+53*scale, "界面缩放", 0xFFFFFFFF, scale)
	buttonW, buttonH := 90*scale, 20*scale
	buttonX, buttonY := x+panelW-108*scale, y+46*scale
	scaleButton = [4]int{buttonX, buttonY, buttonW, buttonH}
	drawGUIOptionButton(fb, scaleButton, scale, mouseX, mouseY)
	label := "自动"
	if guiScaleChoice > 0 {
		label = fmt.Sprintf("%dx", min(guiScaleChoice, MaximumGUIScaleFromDimensions(fb.Width, fb.Height)))
	}
	textW := MeasureText5x7(label, scale)
	fb.DrawText5x7(buttonX+(buttonW-textW)/2, buttonY+(buttonH-7*scale)/2, label, 0xFFFFFFFF, scale)
	fb.DrawText5x7(x+18*scale, y+86*scale, "管理员物品页签", 0xFFFFFFFF, scale)
	operatorButton = [4]int{buttonX, y + 78*scale, buttonW, buttonH}
	drawGUIOptionButton(fb, operatorButton, scale, mouseX, mouseY)
	operatorLabel := "关"
	if operatorItemsTab {
		operatorLabel = "开"
	}
	operatorTextW := MeasureText5x7(operatorLabel, scale)
	fb.DrawText5x7(operatorButton[0]+(buttonW-operatorTextW)/2, operatorButton[1]+(buttonH-7*scale)/2, operatorLabel, 0xFFFFFFFF, scale)
	doneW, doneH := 100*scale, 20*scale
	doneX, doneY := x+(panelW-doneW)/2, y+panelH-34*scale
	doneButton = [4]int{doneX, doneY, doneW, doneH}
	drawGUIOptionButton(fb, doneButton, scale, mouseX, mouseY)
	doneLabel := "完成"
	doneTextW := MeasureText5x7(doneLabel, scale)
	fb.DrawText5x7(doneX+(doneW-doneTextW)/2, doneY+(doneH-7*scale)/2, doneLabel, 0xFFFFFFFF, scale)
	return scaleButton, operatorButton, doneButton
}

func drawGUIOptionButton(fb *Framebuffer, rect [4]int, scale, mouseX, mouseY int) {
	hovered := mouseX >= rect[0] && mouseX < rect[0]+rect[2] && mouseY >= rect[1] && mouseY < rect[1]+rect[3]
	texture := "gui/sprites/widget/button.png"
	if hovered {
		texture = "gui/sprites/widget/button_highlighted.png"
	}
	if sprite, ok := GetOfficialImage(texture); ok {
		drawNineSliceRawImage(fb, sprite, rect[0], rect[1], scale, rect[2], rect[3], 3, true)
	} else {
		fb.DrawButton(rect[0], rect[1], rect[2], rect[3], "", hovered)
	}
}

// drawTitleImageRegion converts Mojang's four-times title textures into their
// 256x64 and 128x16 logical GUI dimensions while preserving nearest-neighbour
// pixels and alpha.
func drawTitleImageRegion(fb *Framebuffer, x, y, scale int, image *RawImage, width, height int) {
	if fb == nil || image == nil || scale < 1 || width < 1 || height < 1 ||
		image.Width < width || image.Height < height || image.Height > len(image.Pixels)/image.Width {
		return
	}
	stepX, stepY := max(1, image.Width/width), max(1, image.Height/height)
	for iy := 0; iy < height; iy++ {
		for ix := 0; ix < width; ix++ {
			color := image.Pixels[(iy*stepY+stepY/2)*image.Width+ix*stepX+stepX/2]
			if color>>24 != 0 {
				fb.DrawRect(x+ix*scale, y+iy*scale, scale, scale, color)
			}
		}
	}
}

// AdvancementNode describes one unlocked or locked node in the local
// advancement graph. Column and Row are stable logical positions, not pixels.
type AdvancementNode struct {
	ID          string
	Title       string
	Description string
	IconItemID  int32
	IconTexture string
	ParentID    string
	TabID       string
	TabTitle    string
	Frame       string
	Hidden      bool
	Column      int
	Row         int
	Unlocked    bool
}

// DrawAdvancementScreen renders advancement nodes and their parent links.
func (fb *Framebuffer) DrawAdvancementScreen(nodes []AdvancementNode, selectedTab int, scrollRows ...int) {
	if !framebufferHasPixels(fb) {
		return
	}
	fb.DrawRect(0, 0, fb.Width, fb.Height, 0xB0000000)
	w := min(560, fb.Width-24)
	h := min(420, fb.Height-24)
	if w < 1 || h < 1 {
		return
	}
	x := (fb.Width - w) / 2
	y := (fb.Height - h) / 2
	fb.DrawRect(x, y, w, h, 0xFF282828)
	fb.DrawRect(x+3, y+3, w-6, h-6, 0xFF3C3C3C)
	fb.DrawText5x7(x+16, y+14, "进度", 0xFFFFFFFF, 2)
	type tab struct{ id, title string }
	tabs := make([]tab, 0, 5)
	seenTabs := make(map[string]struct{}, 5)
	for _, node := range nodes {
		if node.TabID == "" {
			continue
		}
		if _, exists := seenTabs[node.TabID]; !exists {
			seenTabs[node.TabID] = struct{}{}
			tabs = append(tabs, tab{id: node.TabID, title: node.TabTitle})
		}
	}
	if len(tabs) == 0 {
		tabs = append(tabs, tab{id: "minecraft", title: "Minecraft"})
	}
	selectedTab = max(0, min(len(tabs)-1, selectedTab))
	activeTab := tabs[selectedTab]
	activeNodes := make([]AdvancementNode, 0, len(nodes))
	completed := 0
	for _, node := range nodes {
		if node.TabID != activeTab.id || (node.Hidden && !node.Unlocked) {
			continue
		}
		activeNodes = append(activeNodes, node)
		if node.Unlocked {
			completed++
		}
	}
	progressText := fmt.Sprintf("%s  %d/%d", activeTab.title, completed, len(activeNodes))
	fb.DrawText5x7(x+16, y+43, progressText, 0xFFBFBFBF, 1)

	gridX, gridY := x+14, y+88
	gridW, gridH := w-28, h-138
	if gridW < 1 || gridH < 1 || len(activeNodes) == 0 {
		fb.DrawText5x7(x+16, y+h-20, "按 ←/→ 切换分类，Esc 关闭", 0xFFAAAAAA, 1)
		return
	}
	tabWidth := gridW / len(tabs)
	for index, item := range tabs {
		tabX := gridX + index*tabWidth
		if index == selectedTab {
			fb.DrawRect(tabX+1, y+62, max(1, tabWidth-2), 17, 0xFF544820)
		}
		textWidth := MeasureText5x7(item.title, 1)
		drawCreativeSearchText(fb, tabX+(tabWidth-textWidth)/2, y+67, item.title, 0xFFFFFFFF, 1, max(1, tabWidth-4))
	}
	columns, rows := 1, 1
	for _, node := range activeNodes {
		columns = max(columns, node.Column+1)
		rows = max(rows, node.Row+1)
	}
	cellW, cellH := gridW/columns, gridH/rows
	if len(scrollRows) != 0 {
		cellW = max(44, gridW/columns)
		cellH = 56
	}
	maxScroll := max(0, rows-max(1, gridH/cellH))
	scroll := 0
	if len(scrollRows) != 0 {
		scroll = max(0, min(maxScroll, scrollRows[0]))
	}
	mouseX, mouseY := -1, -1
	if len(scrollRows) >= 3 {
		mouseX, mouseY = scrollRows[1], scrollRows[2]
	}
	cardW, cardH := min(108, cellW-6), min(44, cellH-6)
	if cardW < 1 || cardH < 1 {
		return
	}
	positions := make(map[string][2]int, len(activeNodes))
	for _, node := range activeNodes {
		column, row := max(0, min(columns-1, node.Column)), max(0, min(rows-1, node.Row))-scroll
		positions[node.ID] = [2]int{gridX + column*cellW + (cellW-cardW)/2, gridY + row*cellH + (cellH-cardH)/2}
	}
	for _, node := range activeNodes {
		if node.ParentID == "" {
			continue
		}
		child, childOK := positions[node.ID]
		parent, parentOK := positions[node.ParentID]
		if !childOK || !parentOK {
			continue
		}
		if child[1]+cardH < gridY || child[1] > gridY+gridH || parent[1]+cardH < gridY || parent[1] > gridY+gridH {
			continue
		}
		lineColor := uint32(0xFF555555)
		if node.Unlocked {
			lineColor = 0xFFD6B94C
		}
		fb.DrawLine(parent[0]+cardW/2, parent[1]+cardH/2, child[0]+cardW/2, child[1]+cardH/2, lineColor)
	}
	var hovered AdvancementNode
	for _, node := range activeNodes {
		position := positions[node.ID]
		cardX, cardY := position[0], position[1]
		if cardY+cardH < gridY || cardY > gridY+gridH {
			continue
		}
		border, fill, text := uint32(0xFF676767), uint32(0xFF252525), uint32(0xFF888888)
		if node.Unlocked {
			border, fill, text = 0xFFD6B94C, 0xFF51451F, 0xFFFFE98A
		}
		switch node.Frame {
		case "goal":
			if node.Unlocked {
				border = 0xFFFFD34E
			} else {
				border = 0xFF76632B
			}
		case "challenge":
			if node.Unlocked {
				border, fill, text = 0xFFCA68E8, 0xFF392442, 0xFFF0B6FF
			} else {
				border = 0xFF684078
			}
		}
		fb.DrawRect(cardX, cardY, cardW, cardH, border)
		fb.DrawRect(cardX+2, cardY+2, cardW-4, cardH-4, fill)
		mark := "◇"
		if node.Unlocked {
			mark = "✓"
		}
		labelX := cardX + 23
		labelWidth := max(0, cardW-39)
		if node.IconTexture != "" && cardH >= 20 {
			if !fb.DrawOfficialTextureIcon(cardX+4, cardY+(cardH-16)/2, "item", node.IconTexture) {
				fb.DrawText5x7(cardX+5, cardY+(cardH-7)/2, mark, text, 1)
			}
		} else if node.IconItemID > 0 && cardH >= 20 {
			fb.DrawItemIcon(cardX+4, cardY+(cardH-16)/2, node.IconItemID)
		} else {
			fb.DrawText5x7(cardX+5, cardY+(cardH-7)/2, mark, text, 1)
		}
		fb.DrawText5x7(cardX+cardW-12, cardY+(cardH-7)/2, mark, text, 1)
		if labelWidth > 0 {
			drawCreativeSearchText(fb, labelX, cardY+(cardH-7)/2, node.Title, text, 1, labelWidth)
		}
		if mouseX >= cardX && mouseX < cardX+cardW && mouseY >= cardY && mouseY < cardY+cardH {
			hovered = node
		}
	}
	if hovered.ID != "" && hovered.Description != "" {
		lines := strings.Split(hovered.Description, "\n")
		tooltipW, tooltipH := min(260, fb.Width-8), 30+len(lines)*12
		tooltipX, tooltipY := mouseX+14, mouseY+14
		if tooltipX+tooltipW > fb.Width-4 {
			tooltipX = max(4, mouseX-tooltipW-12)
		}
		if tooltipY+tooltipH > fb.Height-4 {
			tooltipY = max(4, mouseY-tooltipH-12)
		}
		fb.DrawRect(tooltipX, tooltipY, tooltipW, tooltipH, 0xFF101010)
		fb.DrawRect(tooltipX+1, tooltipY+1, tooltipW-2, tooltipH-2, 0xFF3A321C)
		drawCreativeSearchText(fb, tooltipX+8, tooltipY+7, hovered.Title, 0xFFFFE98A, 1, tooltipW-16)
		for index, line := range lines {
			drawCreativeSearchText(fb, tooltipX+8, tooltipY+19+index*12, line, 0xFFE4E4E4, 1, tooltipW-16)
		}
	}
	fb.DrawRect(x+16, y+h-34, 8, 8, 0xFFD6B94C)
	fb.DrawText5x7(x+29, y+h-34, "已达成", 0xFFCCCCCC, 1)
	fb.DrawRect(x+92, y+h-34, 8, 8, 0xFF676767)
	fb.DrawText5x7(x+105, y+h-34, "未达成", 0xFFCCCCCC, 1)
	fb.DrawText5x7(x+16, y+h-20, "按 ←/→ 切换分类，滚轮浏览，Esc 关闭", 0xFFAAAAAA, 1)
}

// DrawWorldSelectScreen renders the world selection and management dialog.
func (fb *Framebuffer) DrawWorldSelectScreen(worlds []WorldInfo, selectedIdx int, mouseX, mouseY int) (playBtn, newBtn, backBtn [4]int, worldRects [][4]int) {
	return fb.DrawWorldSelectScreenWithLoading(worlds, selectedIdx, false, mouseX, mouseY)
}

// DrawWorldSelectScreenWithLoading keeps slow save-directory scans off the UI
// thread while showing a distinct state from an actually empty save folder.
func (fb *Framebuffer) DrawWorldSelectScreenWithLoading(worlds []WorldInfo, selectedIdx int, loading bool, mouseX, mouseY int) (playBtn, newBtn, backBtn [4]int, worldRects [][4]int) {
	if !framebufferHasPixels(fb) {
		return playBtn, newBtn, backBtn, nil
	}
	// Darkened background
	for y := 0; y < fb.Height; y++ {
		for x := 0; x < fb.Width; x++ {
			p := ((x ^ y) & 7) * 3
			fb.Color[y*fb.Width+x] = 0xFF000000 | (uint32(25+p) << 16) | (uint32(25+p) << 8) | uint32(25+p)
		}
	}

	// Title
	title := "选择世界"
	tw := MeasureText5x7(title, 2)
	fb.DrawText5x7((fb.Width-tw)/2, 16, title, 0xFFFFFFFF, 2)

	// World List Area
	listX := fb.Width/2 - 160
	listY := 45
	listW := 320
	listH := fb.Height - 105
	fb.DrawRect(listX, listY, listW, listH, 0xFF181818)

	worldRects = make([][4]int, len(worlds))
	if len(worlds) == 0 {
		emptyMsg := "没有找到存档，请新建世界！"
		if loading {
			emptyMsg = "正在读取存档..."
		}
		ew := MeasureText5x7(emptyMsg, 1)
		fb.DrawText5x7((fb.Width-ew)/2, listY+listH/2-4, emptyMsg, 0xFFAAAAAA, 1)
	} else {
		for i, wInfo := range worlds {
			wy := listY + 6 + i*38
			if wy+34 > listY+listH {
				break
			}
			rect := [4]int{listX + 4, wy, listW - 8, 34}
			worldRects[i] = rect

			isSelected := i == selectedIdx
			isHovered := mouseX >= rect[0] && mouseX <= rect[0]+rect[2] && mouseY >= rect[1] && mouseY <= rect[1]+rect[3]

			bgCol := uint32(0xFF242424)
			if isSelected {
				bgCol = 0xFF3E4F66
			} else if isHovered {
				bgCol = 0xFF303030
			}
			fb.DrawRect(rect[0], rect[1], rect[2], rect[3], bgCol)
			if isSelected {
				fb.DrawRect(rect[0], rect[1], rect[2], 1, 0xFFFFFFFF)
				fb.DrawRect(rect[0], rect[1]+rect[3]-1, rect[2], 1, 0xFFFFFFFF)
				fb.DrawRect(rect[0], rect[1], 1, rect[3], 0xFFFFFFFF)
				fb.DrawRect(rect[0]+rect[2]-1, rect[1], 1, rect[3], 0xFFFFFFFF)
			}

			// World name
			nameDisp := wInfo.LevelName
			if nameDisp == "" {
				nameDisp = wInfo.DirName
			}
			fb.DrawText5x7(rect[0]+8, rect[1]+6, nameDisp, 0xFFFFFFFF, 1)

			// Sub info (Game mode, folder)
			modeStr := "生存模式"
			if wInfo.GameMode == 1 {
				modeStr = "创造模式"
			}
			infoStr := fmt.Sprintf("%s (%s)", modeStr, wInfo.DirName)
			fb.DrawText5x7(rect[0]+8, rect[1]+20, infoStr, 0xFF888888, 1)
		}
	}

	// Bottom action buttons
	btnW := 96
	btnH := 24
	bottomY := fb.Height - 40
	gap := 12
	totalW := btnW*3 + gap*2
	startX := (fb.Width - totalW) / 2

	// 1. Play Selected World (进入世界)
	pX := startX
	hoverP := mouseX >= pX && mouseX <= pX+btnW && mouseY >= bottomY && mouseY <= bottomY+btnH
	fb.DrawButton(pX, bottomY, btnW, btnH, "进入世界", hoverP && selectedIdx >= 0 && selectedIdx < len(worlds))
	playBtn = [4]int{pX, bottomY, btnW, btnH}

	// 2. Create New World (新建世界)
	nX := pX + btnW + gap
	hoverN := mouseX >= nX && mouseX <= nX+btnW && mouseY >= bottomY && mouseY <= bottomY+btnH
	fb.DrawButton(nX, bottomY, btnW, btnH, "新建世界", hoverN)
	newBtn = [4]int{nX, bottomY, btnW, btnH}

	// 3. Back (返回)
	bX := nX + btnW + gap
	hoverB := mouseX >= bX && mouseX <= bX+btnW && mouseY >= bottomY && mouseY <= bottomY+btnH
	fb.DrawButton(bX, bottomY, btnW, btnH, "返回", hoverB)
	backBtn = [4]int{bX, bottomY, btnW, btnH}

	return playBtn, newBtn, backBtn, worldRects
}

// DrawNewWorldScreen renders the world creation screen.
func (fb *Framebuffer) DrawNewWorldScreen(worldName string, gameMode int, seedText string, activeInput int, mouseX, mouseY int) (createBtn, cancelBtn, modeBtn [4]int, nameBox, seedBox [4]int) {
	createBtn, cancelBtn, modeBtn, _, nameBox, seedBox = fb.DrawNewWorldScreenWithCommands(worldName, gameMode, false, seedText, activeInput, mouseX, mouseY)
	return createBtn, cancelBtn, modeBtn, nameBox, seedBox
}

// DrawNewWorldScreenWithCommands exposes the vanilla allow-commands setting
// separately from the game mode when creating a local world.
func (fb *Framebuffer) DrawNewWorldScreenWithCommands(worldName string, gameMode int, allowCommands bool, seedText string, activeInput int, mouseX, mouseY int) (createBtn, cancelBtn, modeBtn, commandsBtn [4]int, nameBox, seedBox [4]int) {
	if !framebufferHasPixels(fb) {
		return createBtn, cancelBtn, modeBtn, commandsBtn, nameBox, seedBox
	}
	// Darkened background
	for y := 0; y < fb.Height; y++ {
		for x := 0; x < fb.Width; x++ {
			p := ((x ^ y) & 7) * 3
			fb.Color[y*fb.Width+x] = 0xFF000000 | (uint32(25+p) << 16) | (uint32(25+p) << 8) | uint32(25+p)
		}
	}

	// Title
	title := "新建世界"
	tw := MeasureText5x7(title, 2)
	fb.DrawText5x7((fb.Width-tw)/2, 16, title, 0xFFFFFFFF, 2)

	centerX := fb.Width / 2
	boxW := 220
	boxH := 24
	boxX := centerX - boxW/2

	// 1. World Name input
	fb.DrawText5x7(boxX, 48, "世界名称:", 0xFFAAAAAA, 1)
	nameY := 62
	nameBox = [4]int{boxX, nameY, boxW, boxH}
	fb.DrawRect(boxX, nameY, boxW, boxH, 0xFF000000)
	nameBorder := uint32(0xFFA0A0A0)
	if activeInput == 0 {
		nameBorder = 0xFFFFFFFF
	}
	fb.DrawRect(boxX, nameY, boxW, 1, nameBorder)
	fb.DrawRect(boxX, nameY+boxH-1, boxW, 1, nameBorder)
	fb.DrawRect(boxX, nameY, 1, boxH, nameBorder)
	fb.DrawRect(boxX+boxW-1, nameY, 1, boxH, nameBorder)
	dispName := worldName
	if activeInput == 0 && (time.Now().UnixMilli()/500)%2 == 0 {
		dispName += "_"
	}
	fb.DrawText5x7(boxX+6, nameY+7, dispName, 0xFFFFFFFF, 1)

	// 2. Game Mode Toggle Button
	modeY := 100
	modeText := "游戏模式: 生存模式"
	if gameMode == 1 {
		modeText = "游戏模式: 创造模式"
	}
	hoverMode := mouseX >= boxX && mouseX <= boxX+boxW && mouseY >= modeY && mouseY <= modeY+boxH
	fb.DrawButton(boxX, modeY, boxW, boxH, modeText, hoverMode)
	modeBtn = [4]int{boxX, modeY, boxW, boxH}

	commandsY := 134
	commandsText := "允许命令: 关"
	if allowCommands {
		commandsText = "允许命令: 开"
	}
	hoverCommands := mouseX >= boxX && mouseX <= boxX+boxW && mouseY >= commandsY && mouseY <= commandsY+boxH
	fb.DrawButton(boxX, commandsY, boxW, boxH, commandsText, hoverCommands)
	commandsBtn = [4]int{boxX, commandsY, boxW, boxH}

	// 3. Seed input
	fb.DrawText5x7(boxX, 172, "世界种子 (留空则随机):", 0xFFAAAAAA, 1)
	seedY := 186
	seedBox = [4]int{boxX, seedY, boxW, boxH}
	fb.DrawRect(boxX, seedY, boxW, boxH, 0xFF000000)
	seedBorder := uint32(0xFFA0A0A0)
	if activeInput == 1 {
		seedBorder = 0xFFFFFFFF
	}
	fb.DrawRect(boxX, seedY, boxW, 1, seedBorder)
	fb.DrawRect(boxX, seedY+boxH-1, boxW, 1, seedBorder)
	fb.DrawRect(boxX, seedY, 1, boxH, seedBorder)
	fb.DrawRect(boxX+boxW-1, seedY, 1, boxH, seedBorder)
	dispSeed := seedText
	if activeInput == 1 && (time.Now().UnixMilli()/500)%2 == 0 {
		dispSeed += "_"
	}
	fb.DrawText5x7(boxX+6, seedY+7, dispSeed, 0xFFFFFFFF, 1)

	// Bottom action buttons
	btnW := 105
	btnH := 24
	bottomY := fb.Height - 38
	gap := 10
	totalW := btnW*2 + gap
	startX := centerX - totalW/2

	// Create Button
	cX := startX
	hoverC := mouseX >= cX && mouseX <= cX+btnW && mouseY >= bottomY && mouseY <= bottomY+btnH
	fb.DrawButton(cX, bottomY, btnW, btnH, "创建世界", hoverC)
	createBtn = [4]int{cX, bottomY, btnW, btnH}

	// Cancel Button
	canX := cX + btnW + gap
	hoverCan := mouseX >= canX && mouseX <= canX+btnW && mouseY >= bottomY && mouseY <= bottomY+btnH
	fb.DrawButton(canX, bottomY, btnW, btnH, "取消", hoverCan)
	cancelBtn = [4]int{canX, bottomY, btnW, btnH}

	return createBtn, cancelBtn, modeBtn, commandsBtn, nameBox, seedBox
}
