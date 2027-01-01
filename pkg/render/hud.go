package render

import (
	"fmt"
	"strconv"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
)

// DrawRect fills a 2D rectangle in the framebuffer.
func (fb *Framebuffer) DrawRect(x, y, w, h int, col uint32) {
	if fb == nil || w <= 0 || h <= 0 || fb.Width <= 0 || fb.Height <= 0 || fb.Height > len(fb.Color)/fb.Width {
		return
	}
	left, top := int64(x), int64(y)
	width, height := int64(w), int64(h)
	if left >= int64(fb.Width) || top >= int64(fb.Height) {
		return
	}
	if left < 0 {
		width += left
		left = 0
	}
	if top < 0 {
		height += top
		top = 0
	}
	if width <= 0 || height <= 0 {
		return
	}
	right := int64(fb.Width)
	if width < right-left {
		right = left + width
	}
	bottom := int64(fb.Height)
	if height < bottom-top {
		bottom = top + height
	}
	for py := int(top); py < int(bottom); py++ {
		row := py * fb.Width
		for px := int(left); px < int(right); px++ {
			fb.Color[row+px] = col
		}
	}
}

// DrawRawImage draws a RawImage at screen coordinate (x, y) with alpha transparency.
func (fb *Framebuffer) DrawRawImage(x, y int, img *RawImage) {
	if !framebufferHasPixels(fb) || img == nil || img.Width <= 0 || img.Height <= 0 || img.Height > len(img.Pixels)/img.Width {
		return
	}
	for iy := 0; iy < img.Height; iy++ {
		py := y + iy
		if py < 0 || py >= fb.Height {
			continue
		}
		imgRow := iy * img.Width
		fbRow := py * fb.Width
		for ix := 0; ix < img.Width; ix++ {
			px := x + ix
			if px < 0 || px >= fb.Width {
				continue
			}
			col := img.Pixels[imgRow+ix]
			a := (col >> 24) & 0xFF
			if a == 0 {
				continue
			}
			if a == 255 {
				fb.Color[fbRow+px] = col
			} else {
				// Alpha blend over existing framebuffer pixel
				bg := fb.Color[fbRow+px]
				bgR := (bg >> 16) & 0xFF
				bgG := (bg >> 8) & 0xFF
				bgB := bg & 0xFF
				fgR := (col >> 16) & 0xFF
				fgG := (col >> 8) & 0xFF
				fgB := col & 0xFF
				invA := 255 - a
				outR := (fgR*a + bgR*invA) / 255
				outG := (fgG*a + bgG*invA) / 255
				outB := (fgB*a + bgB*invA) / 255
				fb.Color[fbRow+px] = 0xFF000000 | (outR << 16) | (outG << 8) | outB
			}
		}
	}
}

// DrawRawImageScaled draws a RawImage scaled by an integer factor.
func (fb *Framebuffer) DrawRawImageScaled(x, y, scale int, img *RawImage) {
	if img == nil || img.Width <= 0 || img.Height <= 0 || img.Height > len(img.Pixels)/img.Width || scale <= 0 {
		return
	}
	if scale == 1 {
		fb.DrawRawImage(x, y, img)
		return
	}
	for iy := 0; iy < img.Height; iy++ {
		imgRow := iy * img.Width
		for ix := 0; ix < img.Width; ix++ {
			col := img.Pixels[imgRow+ix]
			if (col >> 24) == 0 {
				continue
			}
			fb.DrawRect(x+ix*scale, y+iy*scale, scale, scale, col)
		}
	}
}

// DrawSpyglassScope scales Mojang's scope mask to the viewport while retaining
// its alpha channel. The gameplay HUD is drawn afterward, as in vanilla.
func (fb *Framebuffer) DrawSpyglassScope() {
	if fb == nil || fb.Width <= 0 || fb.Height <= 0 || fb.Height > len(fb.Color)/fb.Width {
		return
	}
	img, ok := GetOfficialImage("misc/spyglass_scope.png")
	if !ok || img == nil || img.Width <= 0 || img.Height <= 0 || img.Height > len(img.Pixels)/img.Width {
		return
	}
	for y := 0; y < fb.Height; y++ {
		imgY := y * img.Height / fb.Height
		for x := 0; x < fb.Width; x++ {
			color := img.Pixels[imgY*img.Width+x*img.Width/fb.Width]
			alpha := (color >> 24) & 0xFF
			if alpha == 0 {
				continue
			}
			index := y*fb.Width + x
			background := fb.Color[index]
			inverse := 255 - alpha
			r := (((color>>16)&0xFF)*alpha + ((background>>16)&0xFF)*inverse) / 255
			g := (((color>>8)&0xFF)*alpha + ((background>>8)&0xFF)*inverse) / 255
			b := ((color&0xFF)*alpha + (background&0xFF)*inverse) / 255
			fb.Color[index] = 0xFF000000 | (r << 16) | (g << 8) | b
		}
	}
}

// DrawCrosshair renders the official Mojang crosshair centered on the screen.
func (fb *Framebuffer) DrawCrosshair() {
	fb.DrawCrosshairScaled(1)
}

// DrawCrosshairScaled renders the official Mojang crosshair centered on the screen scaled by scale factor.
func (fb *Framebuffer) DrawCrosshairScaled(scale int) {
	if scale <= 0 {
		scale = 1
	}
	cx := fb.Width / 2
	cy := fb.Height / 2
	if crosshairImg, ok := GetOfficialImage("gui/sprites/hud/crosshair.png"); ok {
		fb.DrawRawImageScaled(cx-(crosshairImg.Width*scale)/2, cy-(crosshairImg.Height*scale)/2, scale, crosshairImg)
		return
	}
	// Fallback vector crosshair
	crosshairColor := uint32(0xFFFFFFFF)
	fb.DrawRect(cx-4*scale, cy, 9*scale, scale, crosshairColor)
	fb.DrawRect(cx, cy-4*scale, scale, 9*scale, crosshairColor)
}

// 3x5 bitmap font for digits 0-9
var font3x5 = [10][5]uint8{
	{0b111, 0b101, 0b101, 0b101, 0b111}, // 0
	{0b010, 0b110, 0b010, 0b010, 0b111}, // 1
	{0b111, 0b001, 0b111, 0b100, 0b111}, // 2
	{0b111, 0b001, 0b111, 0b001, 0b111}, // 3
	{0b101, 0b101, 0b111, 0b001, 0b001}, // 4
	{0b111, 0b100, 0b111, 0b001, 0b111}, // 5
	{0b111, 0b100, 0b111, 0b101, 0b111}, // 6
	{0b111, 0b001, 0b010, 0b010, 0b010}, // 7
	{0b111, 0b101, 0b111, 0b101, 0b111}, // 8
	{0b111, 0b101, 0b111, 0b001, 0b111}, // 9
}

// DrawDigit renders a single 3x5 font character.
func (fb *Framebuffer) DrawDigit(x, y int, digit int, col uint32) {
	if digit < 0 || digit > 9 {
		return
	}
	glyph := font3x5[digit]
	for row := 0; row < 5; row++ {
		bits := glyph[row]
		for colIdx := 0; colIdx < 3; colIdx++ {
			if (bits & (1 << (2 - colIdx))) != 0 {
				px := x + colIdx
				py := y + row
				if px >= 0 && px < fb.Width && py >= 0 && py < fb.Height {
					fb.Color[py*fb.Width+px] = col
				}
			}
		}
	}
}

// DrawDigitScaled renders a single 3x5 font character scaled by scale factor.
func (fb *Framebuffer) DrawDigitScaled(x, y int, digit int, col uint32, scale int) {
	if digit < 0 || digit > 9 || scale <= 0 {
		return
	}
	if scale == 1 {
		fb.DrawDigit(x, y, digit, col)
		return
	}
	glyph := font3x5[digit]
	for row := 0; row < 5; row++ {
		bits := glyph[row]
		for colIdx := 0; colIdx < 3; colIdx++ {
			if (bits & (1 << (2 - colIdx))) != 0 {
				fb.DrawRect(x+colIdx*scale, y+row*scale, scale, scale, col)
			}
		}
	}
}

// DrawNumber renders a right-aligned integer number with shadow.
func (fb *Framebuffer) DrawNumber(x, y int, num int, col uint32) {
	fb.DrawNumberScaled(x, y, num, col, 1)
}

// DrawNumberScaled renders a right-aligned integer number with shadow scaled by scale.
func (fb *Framebuffer) DrawNumberScaled(x, y int, num int, col uint32, scale int) {
	if num < 0 || scale <= 0 {
		return
	}
	s := strconv.Itoa(num)
	startX := x - len(s)*4*scale + scale
	for i, ch := range s {
		d := int(ch - '0')
		// Drop shadow
		fb.DrawDigitScaled(startX+i*4*scale+scale, y+scale, d, 0xFF000000, scale)
		// Character
		fb.DrawDigitScaled(startX+i*4*scale, y, d, col, scale)
	}
}

// DrawItemIcon renders an authentic 16x16 pixel-art item sprite or 3D isometric voxel block icon.
func (fb *Framebuffer) DrawItemIcon(x, y int, itemID int32) {
	fb.DrawItemSprite16x16(x, y, itemID)
}

// DrawOfficialTextureIcon draws a vanilla 16x16 texture directly. Advancement
// icons can name map variants that share one runtime item ID, so they need a
// texture path instead of an item ID.
func (fb *Framebuffer) DrawOfficialTextureIcon(x, y int, category, name string) bool {
	if !framebufferHasPixels(fb) || name == "" {
		return false
	}
	sprite, ok := GetOfficialTexture(category, name)
	if !ok {
		return false
	}
	for row := range sprite {
		for column, pixel := range sprite[row] {
			fb.BlendPixel(x+column, y+row, pixel)
		}
	}
	return true
}

// DrawItemIconScaled renders an item icon scaled by scale factor.
func (fb *Framebuffer) DrawItemIconScaled(x, y int, itemID int32, scale int) {
	if scale <= 1 {
		fb.DrawItemSprite16x16(x, y, itemID)
		if itemHasIntrinsicEnchantmentGlint(itemID) {
			fb.drawItemEnchantmentGlint(x, y, 1, GetItemSprite16x16(itemID))
		}
		return
	}
	sprite := GetItemSprite16x16(itemID)
	for sy := 0; sy < 16; sy++ {
		for sx := 0; sx < 16; sx++ {
			col := sprite[sy][sx]
			if (col >> 24) == 0 {
				continue
			}
			fb.DrawRect(x+sx*scale, y+sy*scale, scale, scale, col)
		}
	}
	if itemHasIntrinsicEnchantmentGlint(itemID) {
		fb.drawItemEnchantmentGlint(x, y, scale, sprite)
	}
}

// DrawAdvancementToast renders the short-lived in-game advancement notification.
func (fb *Framebuffer) DrawAdvancementToast(title string, iconItemID int32) {
	if fb == nil || fb.Width < 40 || fb.Height < 32 || len(fb.Color) < fb.Width*fb.Height {
		return
	}
	scale := max(1, min(2, fb.Width/640))
	margin := 8 * scale
	height := 42 * scale
	width := min(250*scale, fb.Width-2*margin)
	if width < 90*scale || fb.Height < height+margin {
		return
	}
	x, y := fb.Width-width-margin, margin
	fb.DrawRect(x, y, width, height, 0xFF171717)
	fb.DrawRect(x+scale, y+scale, width-2*scale, height-2*scale, 0xFF3A3322)
	fb.DrawRect(x+2*scale, y+2*scale, width-4*scale, height-4*scale, 0xFF242424)
	iconX, iconY := x+7*scale, y+12*scale
	if iconItemID > 0 {
		fb.DrawItemIconScaled(iconX, iconY, iconItemID, scale)
	}
	textX := x + 30*scale
	textMaxWidth := width - 36*scale
	fb.DrawText5x7(textX, y+8*scale, "进度已达成", 0xFFFFD875, scale)
	drawCreativeSearchText(fb, textX, y+25*scale, title, 0xFFFFFFFF, scale, textMaxWidth)
}

// DrawItemStackIconScaled renders component-driven variants such as banner
// patterns while retaining the ordinary item icon for all other stacks.
func (fb *Framebuffer) DrawItemStackIconScaled(x, y int, stack inventory.ItemStack, scale int) {
	if scale <= 0 || stack.IsEmpty() {
		return
	}
	if !inventory.IsColoredBannerItem(stack.ItemID) || stack.Components == nil {
		fb.DrawItemIconScaled(x, y, stack.ItemID, scale)
		if itemHasEnchantmentGlint(stack) && !itemHasIntrinsicEnchantmentGlint(stack.ItemID) {
			fb.drawItemEnchantmentGlint(x, y, scale, GetItemSprite16x16(stack.ItemID))
		}
		return
	}
	sprite := GetItemStackSprite16x16(stack)
	for sy := range sprite {
		for sx, col := range sprite[sy] {
			if col>>24 != 0 {
				fb.DrawRect(x+sx*scale, y+sy*scale, scale, scale, col)
			}
		}
	}
	if itemHasEnchantmentGlint(stack) {
		fb.drawItemEnchantmentGlint(x, y, scale, sprite)
	}
}

func itemHasIntrinsicEnchantmentGlint(itemID int32) bool {
	return itemID == inventory.ItemEnchantedGoldenApple || itemID == inventory.ItemEnchantedBook
}

func itemHasEnchantmentGlint(stack inventory.ItemStack) bool {
	if stack.IsEmpty() {
		return false
	}
	if itemHasIntrinsicEnchantmentGlint(stack.ItemID) {
		return true
	}
	if stack.Components == nil {
		return false
	}
	for _, key := range []string{"minecraft:enchantments", "minecraft:stored_enchantments"} {
		component, ok := stack.Components.Get(key).(*nbt.CompoundTag)
		if !ok {
			continue
		}
		levels, ok := component.Get("levels").(*nbt.CompoundTag)
		if ok && len(levels.Value) > 0 {
			return true
		}
	}
	return false
}

func (fb *Framebuffer) drawItemEnchantmentGlint(x, y, scale int, sprite [16][16]uint32) {
	fb.drawItemEnchantmentGlintAt(x, y, scale, sprite, time.Now())
}

func (fb *Framebuffer) drawItemEnchantmentGlintAt(x, y, scale int, sprite [16][16]uint32, now time.Time) {
	if fb == nil || scale <= 0 {
		return
	}
	phaseA := int((now.UnixMilli() / 65) % 16)
	phaseB := int((now.UnixMilli() / 91) % 16)
	for sy := range sprite {
		for sx, pixel := range sprite[sy] {
			if pixel>>24 == 0 {
				continue
			}
			firstBand := positiveMod(sx-sy+phaseA, 16) < 2
			secondBand := positiveMod(sx+sy+phaseB, 16) < 2
			if !firstBand && !secondBand {
				continue
			}
			glint := uint32(0x809C55FF)
			if secondBand {
				glint = 0x808A79FF
			}
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					px, py := x+sx*scale+dx, y+sy*scale+dy
					if px < 0 || py < 0 || px >= fb.Width || py >= fb.Height {
						continue
					}
					index := py*fb.Width + px
					if index >= len(fb.Color) {
						continue
					}
					fb.Color[index] = blendTranslucentPixel(fb.Color[index], glint)
				}
			}
		}
	}
}

func positiveMod(value, modulus int) int {
	result := value % modulus
	if result < 0 {
		result += modulus
	}
	return result
}

// Authentic 9x9 Minecraft Java Edition Bitmaps for Hearts & Food Icons (Used as primary/fallback sprites)
var (
	HeartContainerBitmap = [9][9]uint32{
		{0, 0xFF000000, 0xFF000000, 0, 0, 0, 0xFF000000, 0xFF000000, 0},
		{0xFF000000, 0xFF4A4A4A, 0xFF4A4A4A, 0xFF000000, 0, 0xFF000000, 0xFF4A4A4A, 0xFF4A4A4A, 0xFF000000},
		{0xFF000000, 0xFF4A4A4A, 0xFFFFFFFF, 0xFF4A4A4A, 0xFF000000, 0xFF4A4A4A, 0xFF4A4A4A, 0xFF4A4A4A, 0xFF000000},
		{0xFF000000, 0xFF353535, 0xFF353535, 0xFF353535, 0xFF353535, 0xFF353535, 0xFF353535, 0xFF353535, 0xFF000000},
		{0, 0xFF000000, 0xFF353535, 0xFF353535, 0xFF353535, 0xFF353535, 0xFF353535, 0xFF000000, 0},
		{0, 0, 0xFF000000, 0xFF353535, 0xFF353535, 0xFF353535, 0xFF000000, 0, 0},
		{0, 0, 0, 0xFF000000, 0xFF353535, 0xFF000000, 0, 0, 0},
		{0, 0, 0, 0, 0xFF000000, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0},
	}
	HeartFullBitmap = [9][9]uint32{
		{0, 0xFF000000, 0xFF000000, 0, 0, 0, 0xFF000000, 0xFF000000, 0},
		{0xFF000000, 0xFFFF2222, 0xFFFF2222, 0xFF000000, 0, 0xFF000000, 0xFFFF2222, 0xFFFF2222, 0xFF000000},
		{0xFF000000, 0xFFFF2222, 0xFFFFFFFF, 0xFFFF2222, 0xFF000000, 0xFFFF2222, 0xFFFF2222, 0xFFFF2222, 0xFF000000},
		{0xFF000000, 0xFFBD1010, 0xFFBD1010, 0xFFBD1010, 0xFFBD1010, 0xFFBD1010, 0xFFBD1010, 0xFFBD1010, 0xFF000000},
		{0, 0xFF000000, 0xFFBD1010, 0xFFBD1010, 0xFFBD1010, 0xFFBD1010, 0xFFBD1010, 0xFF000000, 0},
		{0, 0, 0xFF000000, 0xFFBD1010, 0xFFBD1010, 0xFFBD1010, 0xFF000000, 0, 0},
		{0, 0, 0, 0xFF000000, 0xFFBD1010, 0xFF000000, 0, 0, 0},
		{0, 0, 0, 0, 0xFF000000, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0},
	}
	HeartHalfBitmap = [9][9]uint32{
		{0, 0xFF000000, 0xFF000000, 0, 0, 0, 0xFF000000, 0xFF000000, 0},
		{0xFF000000, 0xFFFF2222, 0xFFFF2222, 0xFF000000, 0, 0xFF000000, 0xFF4A4A4A, 0xFF4A4A4A, 0xFF000000},
		{0xFF000000, 0xFFFF2222, 0xFFFFFFFF, 0xFFFF2222, 0xFF000000, 0xFF4A4A4A, 0xFF4A4A4A, 0xFF4A4A4A, 0xFF000000},
		{0xFF000000, 0xFFBD1010, 0xFFBD1010, 0xFFBD1010, 0xFF353535, 0xFF353535, 0xFF353535, 0xFF353535, 0xFF000000},
		{0, 0xFF000000, 0xFFBD1010, 0xFFBD1010, 0xFF353535, 0xFF353535, 0xFF353535, 0xFF000000, 0},
		{0, 0, 0xFF000000, 0xFFBD1010, 0xFF353535, 0xFF353535, 0xFF000000, 0, 0},
		{0, 0, 0, 0xFF000000, 0xFF353535, 0xFF000000, 0, 0, 0},
		{0, 0, 0, 0, 0xFF000000, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0},
	}
	FoodEmptyBitmap = [9][9]uint32{
		{0, 0, 0, 0, 0, 0xFF4A3828, 0xFF4A3828, 0, 0xFFFFFFFF},
		{0, 0, 0, 0xFF4A3828, 0xFF352518, 0xFF352518, 0xFF352518, 0xFFFFFFFF, 0xFFC0C0C0},
		{0, 0, 0xFF4A3828, 0xFF352518, 0xFF352518, 0xFF352518, 0xFF352518, 0xFF4A3828, 0xFF4A3828},
		{0, 0xFF4A3828, 0xFF352518, 0xFF352518, 0xFF352518, 0xFF352518, 0xFF352518, 0xFF4A3828, 0},
		{0xFF4A3828, 0xFF352518, 0xFF352518, 0xFF352518, 0xFF352518, 0xFF352518, 0xFF4A3828, 0, 0},
		{0xFF4A3828, 0xFF352518, 0xFF352518, 0xFF352518, 0xFF4A3828, 0xFF4A3828, 0, 0, 0},
		{0xFF4A3828, 0xFF352518, 0xFF352518, 0xFF4A3828, 0, 0, 0, 0, 0},
		{0, 0xFF4A3828, 0xFF4A3828, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0},
	}
	FoodFullBitmap = [9][9]uint32{
		{0, 0, 0, 0, 0, 0xFF502810, 0xFF502810, 0, 0xFFFFFFFF},
		{0, 0, 0, 0xFF502810, 0xFFB86020, 0xFFD88030, 0xFFD88030, 0xFFFFFFFF, 0xFFC0C0C0},
		{0, 0, 0xFF502810, 0xFFB86020, 0xFFD88030, 0xFFF0A040, 0xFFD88030, 0xFF502810, 0xFF502810},
		{0, 0xFF502810, 0xFFB86020, 0xFFD88030, 0xFFF0A040, 0xFFD88030, 0xFFB86020, 0xFF502810, 0},
		{0xFF502810, 0xFFB86020, 0xFFD88030, 0xFFD88030, 0xFFB86020, 0xFF804018, 0xFF502810, 0, 0},
		{0xFF502810, 0xFFD88030, 0xFFB86020, 0xFF804018, 0xFF502810, 0xFF502810, 0, 0, 0},
		{0xFF502810, 0xFFB86020, 0xFF804018, 0xFF502810, 0, 0, 0, 0, 0},
		{0, 0xFF502810, 0xFF502810, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0},
	}
	FoodHalfBitmap = [9][9]uint32{
		{0, 0, 0, 0, 0, 0xFF502810, 0xFF502810, 0, 0xFFFFFFFF},
		{0, 0, 0, 0xFF502810, 0xFF352518, 0xFFD88030, 0xFFD88030, 0xFFFFFFFF, 0xFFC0C0C0},
		{0, 0, 0xFF502810, 0xFF352518, 0xFF352518, 0xFFF0A040, 0xFFD88030, 0xFF502810, 0xFF502810},
		{0, 0xFF502810, 0xFF352518, 0xFF352518, 0xFF352518, 0xFFD88030, 0xFFB86020, 0xFF502810, 0},
		{0xFF502810, 0xFF352518, 0xFF352518, 0xFF352518, 0xFF352518, 0xFF804018, 0xFF502810, 0, 0},
		{0xFF502810, 0xFF352518, 0xFF352518, 0xFF804018, 0xFF502810, 0xFF502810, 0, 0, 0},
		{0xFF502810, 0xFFB86020, 0xFF804018, 0xFF502810, 0, 0, 0, 0, 0},
		{0, 0xFF502810, 0xFF502810, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0},
	}
)

func (fb *Framebuffer) draw9x9Bitmap(x, y int, bmp [9][9]uint32) {
	fb.draw9x9BitmapScaled(x, y, 1, bmp)
}

func (fb *Framebuffer) draw9x9BitmapScaled(x, y int, scale int, bmp [9][9]uint32) {
	if scale <= 1 {
		for r := 0; r < 9; r++ {
			for c := 0; c < 9; c++ {
				col := bmp[r][c]
				if col != 0 {
					px := x + c
					py := y + r
					if px >= 0 && px < fb.Width && py >= 0 && py < fb.Height {
						fb.Color[py*fb.Width+px] = col
					}
				}
			}
		}
		return
	}
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			col := bmp[r][c]
			if col != 0 {
				fb.DrawRect(x+c*scale, y+r*scale, scale, scale, col)
			}
		}
	}
}

// CalculateGUIScale computes Minecraft's authentic GUI Scale factor based on framebuffer dimensions.
func (fb *Framebuffer) CalculateGUIScale() int {
	scale := 1
	for scale < 1000 && fb.Width/(scale+1) >= 320 && fb.Height/(scale+1) >= 240 {
		scale++
	}
	if scale < 1 {
		scale = 1
	}
	return scale
}

// DrawHUD renders crosshair, health bar, hunger bar, and 9 empty hotbar slots.
func (fb *Framebuffer) DrawHUD(health float32, hunger int, selectedSlot int) {
	var emptySlots [9]inventory.ItemStack
	fb.DrawFullHUD(0, health, hunger, 0.0, 0, selectedSlot, emptySlots)
}

// DrawHUDWithInventory renders crosshair, health, hunger, 9 hotbar slots with item icons and counts.
func (fb *Framebuffer) DrawHUDWithInventory(health float32, hunger int, selectedSlot int, slots [9]inventory.ItemStack) {
	fb.DrawFullHUD(0, health, hunger, 0.0, 0, selectedSlot, slots)
}

// DrawFullHUD renders crosshair, hotbar, and conditional survival HUD (hearts, food, experience bar, level).
func (fb *Framebuffer) DrawFullHUD(
	gameMode int,
	health float32,
	hunger int,
	expProgress float32,
	level int,
	selectedSlot int,
	slots [9]inventory.ItemStack,
) {
	fb.DrawFullHUDWithAir(gameMode, health, hunger, 300, false, expProgress, level, selectedSlot, slots)
}

// DrawFullHUDWithAir renders the normal HUD and, while the player's head is
// underwater, the Java-style ten-bubble breath meter.
func (fb *Framebuffer) DrawFullHUDWithAir(
	gameMode int,
	health float32,
	hunger int,
	air int,
	underwater bool,
	expProgress float32,
	level int,
	selectedSlot int,
	slots [9]inventory.ItemStack,
) {
	scale := fb.CalculateGUIScale()

	// 1. Center Crosshair
	fb.DrawCrosshairScaled(scale)

	// 2. Hotbar dimensions & placement
	hotbarW := 182 * scale
	hotbarH := 22 * scale
	hotbarX := fb.Width/2 - hotbarW/2
	hotbarY := fb.Height - hotbarH - 4*scale

	// Render official hotbar texture (182x22)
	if hotbarImg, ok := GetOfficialImage("gui/sprites/hud/hotbar.png"); ok {
		fb.DrawRawImageScaled(hotbarX, hotbarY, scale, hotbarImg)
	} else {
		fb.DrawRect(hotbarX, hotbarY, hotbarW, hotbarH, 0x88404040)
		for i := 0; i < 9; i++ {
			fb.DrawRect(hotbarX+i*20*scale+2*scale, hotbarY+2*scale, 18*scale, 18*scale, 0xFF222222)
		}
	}

	// Render official selected slot highlight (24x23)
	if selImg, ok := GetOfficialImage("gui/sprites/hud/hotbar_selection.png"); ok {
		fb.DrawRawImageScaled(hotbarX+selectedSlot*20*scale-1*scale, hotbarY-1*scale, scale, selImg)
	} else {
		slotX := hotbarX + selectedSlot*20*scale + 2*scale
		slotY := hotbarY + 2*scale
		fb.DrawRect(slotX-scale, slotY-scale, 20*scale, 2*scale, 0xFFFFFFFF)
		fb.DrawRect(slotX-scale, slotY+17*scale, 20*scale, 2*scale, 0xFFFFFFFF)
		fb.DrawRect(slotX-scale, slotY-scale, 2*scale, 20*scale, 0xFFFFFFFF)
		fb.DrawRect(slotX+17*scale, slotY-scale, 2*scale, 20*scale, 0xFFFFFFFF)
	}

	// 3. Hotbar Item Icons, Count, and Durability
	for i := 0; i < 9; i++ {
		slotX := hotbarX + i*20*scale + 3*scale
		slotY := hotbarY + 3*scale
		item := slots[i]
		if !item.IsEmpty() {
			fb.DrawItemStackIconScaled(slotX, slotY, item, scale)
			drawBundleOccupancyBar(fb, item, slotX-scale, slotY-scale, scale)
			// Render count text in lower right corner
			if item.Count > 1 {
				fb.DrawNumberScaled(slotX+15*scale, slotY+11*scale, item.Count, 0xFFFFFFFF, scale)
			}
			// Durability bar for damaged tools
			props, isTool := inventory.GetToolProperties(item.ItemID)
			if isTool && item.Damage > 0 && props.MaxDurability > 0 {
				durRatio := float32(props.MaxDurability-item.Damage) / float32(props.MaxDurability)
				if durRatio < 0 {
					durRatio = 0
				}
				barW := int(durRatio * 13.0 * float32(scale))
				fb.DrawRect(slotX+1*scale, slotY+13*scale, 14*scale, 2*scale, 0xFF000000)
				barCol := uint32(0xFF00FF00)
				if durRatio < 0.25 {
					barCol = 0xFFFF0000
				} else if durRatio < 0.50 {
					barCol = 0xFFFFFF00
				}
				fb.DrawRect(slotX+1*scale, slotY+13*scale, barW, 1*scale, barCol)
			}
		}
	}

	// In Creative Mode (gameMode == 1), health, hunger, exp bar and air bubbles are NOT drawn per vanilla rules
	if gameMode == 1 {
		return
	}

	// 4. Experience Bar (182x5) between hotbar and health/hunger
	expBarW := 182 * scale
	expBarH := 5 * scale
	expBarX := hotbarX
	expBarY := hotbarY - expBarH - 2*scale

	if expBg, ok := GetOfficialImage("gui/sprites/hud/experience_bar_background.png"); ok {
		fb.DrawRawImageScaled(expBarX, expBarY, scale, expBg)
	} else {
		// Pixel-accurate Minecraft Experience Bar Background (182x5)
		fb.DrawRect(expBarX, expBarY, expBarW, expBarH, 0xFF000000)
		fb.DrawRect(expBarX+scale, expBarY+scale, expBarW-2*scale, expBarH-2*scale, 0xFF3B4036)
		for s := 1; s < 10; s++ {
			nx := expBarX + s*18*scale
			fb.DrawRect(nx, expBarY+scale, scale, 3*scale, 0xFF222620)
		}
	}

	// Filled Experience Progress Bar
	if expProgress > 0.0 {
		fillW := int(float32(expBarW) * expProgress)
		if fillW > expBarW {
			fillW = expBarW
		}
		if fillW > 2*scale {
			fb.DrawRect(expBarX+scale, expBarY+scale, fillW-2*scale, scale, 0xFFB4FF42)     // Top bright lime highlight
			fb.DrawRect(expBarX+scale, expBarY+2*scale, fillW-2*scale, 2*scale, 0xFF80FF20) // Vibrant Minecraft lime green
			for s := 1; s < 10; s++ {
				nx := expBarX + s*18*scale
				if nx < expBarX+fillW-scale {
					fb.DrawRect(nx, expBarY+scale, scale, 3*scale, 0xFF356610)
				}
			}
		}
	}

	// Experience Level Number (Centered right above experience bar)
	if level > 0 {
		lvlStr := strconv.Itoa(level)
		numW := MeasureText5x7(lvlStr, scale)
		lx := hotbarX + (expBarW-numW)/2
		ly := expBarY - 7*scale
		fb.DrawText5x7(lx, ly, lvlStr, 0xFF80FF20, scale) // Vibrant lime green text with drop shadow
	}

	// 5. Health Bar (aligned with left of hotbar, 10 hearts spaced by 8px)
	heartStartX := hotbarX
	hudBaseY := expBarY - 10*scale
	heartContainer, hasHeartContainer := GetOfficialImage("gui/sprites/hud/heart/container.png")
	heartFull, hasHeartFull := GetOfficialImage("gui/sprites/hud/heart/full.png")
	heartHalf, hasHeartHalf := GetOfficialImage("gui/sprites/hud/heart/half.png")

	fullHearts := int(health) / 2
	hasHalfHeart := (int(health) % 2) == 1

	for i := 0; i < 10; i++ {
		hx := heartStartX + i*8*scale
		hy := hudBaseY
		if health <= 4.0 {
			// Minecraft Java edition authentic heart shaking at low health
			shake := ((i*7 + int(time.Now().UnixMilli()/70)) % 3) * scale
			hy += shake - scale
		}
		if hasHeartContainer {
			fb.DrawRawImageScaled(hx, hy, scale, heartContainer)
		} else {
			fb.draw9x9BitmapScaled(hx, hy, scale, HeartContainerBitmap)
		}
		if i < fullHearts {
			if hasHeartFull {
				fb.DrawRawImageScaled(hx, hy, scale, heartFull)
			} else {
				fb.draw9x9BitmapScaled(hx, hy, scale, HeartFullBitmap)
			}
		} else if i == fullHearts && hasHalfHeart {
			if hasHeartHalf {
				fb.DrawRawImageScaled(hx, hy, scale, heartHalf)
			} else {
				fb.draw9x9BitmapScaled(hx, hy, scale, HeartHalfBitmap)
			}
		}
	}

	// 6. Hunger Bar (aligned with right of hotbar, drawn right-to-left)
	hungerStartX := hotbarX + hotbarW - 9*scale
	foodEmpty, hasFoodEmpty := GetOfficialImage("gui/sprites/hud/food_empty.png")
	foodFull, hasFoodFull := GetOfficialImage("gui/sprites/hud/food_full.png")
	foodHalf, hasFoodHalf := GetOfficialImage("gui/sprites/hud/food_half.png")

	fullFood := hunger / 2
	hasHalfFood := (hunger % 2) == 1

	for i := 0; i < 10; i++ {
		hx := hungerStartX - i*8*scale
		hy := hudBaseY
		if hasFoodEmpty {
			fb.DrawRawImageScaled(hx, hy, scale, foodEmpty)
		} else {
			fb.draw9x9BitmapScaled(hx, hy, scale, FoodEmptyBitmap)
		}
		if i < fullFood {
			if hasFoodFull {
				fb.DrawRawImageScaled(hx, hy, scale, foodFull)
			} else {
				fb.draw9x9BitmapScaled(hx, hy, scale, FoodFullBitmap)
			}
		} else if i == fullFood && hasHalfFood {
			if hasFoodHalf {
				fb.DrawRawImageScaled(hx, hy, scale, foodHalf)
			} else {
				fb.draw9x9BitmapScaled(hx, hy, scale, FoodHalfBitmap)
			}
		}
	}

	if underwater {
		filled := (max(0, min(300, air)) + 29) / 30
		for i := 0; i < 10; i++ {
			x := hungerStartX - i*8*scale
			drawAirBubble(fb, x, hudBaseY-10*scale, scale, i < filled)
		}
	}
}

func drawAirBubble(fb *Framebuffer, x, y, scale int, filled bool) {
	const outline = 0xFF17617D
	const water = 0xFF63D8F4
	const highlight = 0xFFC9F7FF
	shape := [9]string{
		"...###...",
		"..#...#..",
		".#.....#.",
		"#.......#",
		"#.......#",
		"#.......#",
		".#.....#.",
		"..#...#..",
		"...###...",
	}
	for row, bits := range shape {
		for col := range bits {
			if bits[col] != '#' {
				continue
			}
			var color uint32 = outline
			if filled {
				color = water
				if row == 2 && (col == 3 || col == 4) {
					color = highlight
				}
			}
			fb.DrawRect(x+col*scale, y+row*scale, scale, scale, color)
		}
	}
}

// DrawInventoryGUI renders an authentic full-screen Minecraft Inventory and Crafting dialog.
func (fb *Framebuffer) DrawInventoryGUI(inv *inventory.PlayerInventory) {
	if !framebufferHasPixels(fb) || inv == nil {
		return
	}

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

	// 2. Centered dialog box (280x210)
	gw := 280
	gh := 210
	gx := fb.Width/2 - gw/2
	gy := fb.Height/2 - gh/2

	// Dialog outer border and background
	fb.DrawRect(gx, gy, gw, gh, 0xFF373737)
	fb.DrawRect(gx+2, gy+2, gw-4, gh-4, 0xFFC6C6C6)
	fb.DrawRect(gx+2, gy+2, gw-4, 2, 0xFFFFFFFF)
	fb.DrawRect(gx+2, gy+2, 2, gh-4, 0xFFFFFFFF)
	fb.DrawRect(gx+gw-4, gy+2, 2, gh-4, 0xFF555555)
	fb.DrawRect(gx+2, gy+gh-4, gw-4, 2, 0xFF555555)

	// Crafting section (Top-Left)
	craftX := gx + 20
	craftY := gy + 15
	fb.DrawRect(craftX, craftY, 40, 40, 0xFF888888)
	// 2x2 Crafting slots
	for cy := 0; cy < 2; cy++ {
		for cx := 0; cx < 2; cx++ {
			sx := craftX + 2 + cx*19
			sy := craftY + 2 + cy*19
			fb.DrawRect(sx, sy, 17, 17, 0xFF373737)
			fb.DrawRect(sx+1, sy+1, 15, 15, 0xFF8B8B8B)
		}
	}
	// Crafting arrow ->
	arrowX := craftX + 46
	arrowY := craftY + 16
	fb.DrawRect(arrowX, arrowY+3, 12, 3, 0xFF555555)
	fb.DrawRect(arrowX+8, arrowY, 3, 9, 0xFF555555)
	fb.DrawRect(arrowX+10, arrowY+1, 2, 7, 0xFF555555)

	// Result slot
	resX := arrowX + 18
	resY := craftY + 9
	fb.DrawRect(resX, resY, 24, 24, 0xFF373737)
	fb.DrawRect(resX+1, resY+1, 22, 22, 0xFF8B8B8B)

	// Quick Craft Help text area (Top-Right)
	helpX := gx + 120
	helpY := gy + 12
	fb.DrawRect(helpX, helpY, 145, 55, 0xFF8F8F8F)
	fb.DrawRect(helpX+1, helpY+1, 143, 53, 0xFFB0B0B0)

	// Draw miniature recipe guide icons
	recipes := []struct {
		key    int
		inID   int32
		outID  int32
		outCnt int
	}{
		{1, inventory.ItemOakLog, inventory.ItemOakPlanks, 4},
		{2, inventory.ItemOakPlanks, 280, 4}, // Sticks
		{3, inventory.ItemOakPlanks, inventory.ItemCraftingTable, 1},
		{4, inventory.ItemOakPlanks, inventory.ItemWoodenPickaxe, 1},
		{5, inventory.ItemOakPlanks, 268, 1}, // Wooden Sword
		{6, inventory.ItemCobblestone, inventory.ItemStonePickaxe, 1},
		{7, inventory.ItemCobblestone, inventory.ItemFurnace, 1},
	}

	for i, r := range recipes {
		rx := helpX + 4 + (i%4)*35
		ry := helpY + 4 + (i/4)*26
		fb.DrawDigit(rx, ry+5, r.key, 0xFF000000)
		fb.DrawRect(rx+5, ry+6, 2, 2, 0xFF444444)
		fb.DrawItemIcon(rx+9, ry+1, r.outID)
		if r.outCnt > 1 {
			fb.DrawDigit(rx+23, ry+8, r.outCnt, 0xFFFFFFFF)
		}
	}

	// 3. Main Storage Inventory (3 rows of 9 slots: Slots 9..35)
	invStartX := gx + 18
	invStartY := gy + 75

	for row := 0; row < 3; row++ {
		for col := 0; col < 9; col++ {
			slotIdx := 9 + row*9 + col
			sx := invStartX + col*27
			sy := invStartY + row*24

			fb.DrawRect(sx, sy, 22, 22, 0xFF373737)
			fb.DrawRect(sx+1, sy+1, 20, 20, 0xFF8B8B8B)

			item := inv.Slots[slotIdx]
			if !item.IsEmpty() {
				fb.DrawItemIcon(sx+3, sy+3, item.ItemID)
				if item.Count > 1 {
					fb.DrawNumber(sx+19, sy+14, item.Count, 0xFFFFFFFF)
				}
				props, isTool := inventory.GetToolProperties(item.ItemID)
				if isTool && item.Damage > 0 && props.MaxDurability > 0 {
					durRatio := float32(props.MaxDurability-item.Damage) / float32(props.MaxDurability)
					if durRatio < 0 {
						durRatio = 0
					}
					barW := int(durRatio * 16.0)
					fb.DrawRect(sx+3, sy+18, 16, 2, 0xFF000000)
					barCol := uint32(0xFF00FF00)
					if durRatio < 0.25 {
						barCol = 0xFFFF0000
					} else if durRatio < 0.50 {
						barCol = 0xFFFFFF00
					}
					fb.DrawRect(sx+3, sy+18, barW, 1, barCol)
				}
			}
		}
	}

	// 4. Hotbar (1 row of 9 slots: Slots 0..8)
	hotbarY := gy + 160
	for col := 0; col < 9; col++ {
		sx := invStartX + col*27
		sy := hotbarY

		fb.DrawRect(sx, sy, 22, 22, 0xFF373737)
		fb.DrawRect(sx+1, sy+1, 20, 20, 0xFF8B8B8B)

		item := inv.Slots[col]
		if !item.IsEmpty() {
			fb.DrawItemIcon(sx+3, sy+3, item.ItemID)
			if item.Count > 1 {
				fb.DrawNumber(sx+19, sy+14, item.Count, 0xFFFFFFFF)
			}
			props, isTool := inventory.GetToolProperties(item.ItemID)
			if isTool && item.Damage > 0 && props.MaxDurability > 0 {
				durRatio := float32(props.MaxDurability-item.Damage) / float32(props.MaxDurability)
				if durRatio < 0 {
					durRatio = 0
				}
				barW := int(durRatio * 16.0)
				fb.DrawRect(sx+3, sy+18, 16, 2, 0xFF000000)
				barCol := uint32(0xFF00FF00)
				if durRatio < 0.25 {
					barCol = 0xFFFF0000
				} else if durRatio < 0.50 {
					barCol = 0xFFFFFF00
				}
				fb.DrawRect(sx+3, sy+18, barW, 1, barCol)
			}
		}

		if col == inv.SelectedHotbar {
			fb.DrawRect(sx, sy, 22, 2, 0xFFFFFFFF)
			fb.DrawRect(sx, sy+20, 22, 2, 0xFFFFFFFF)
			fb.DrawRect(sx, sy, 2, 22, 0xFFFFFFFF)
			fb.DrawRect(sx+20, sy, 2, 22, 0xFFFFFFFF)
		}
	}
}

// 5x7 ASCII bitmap font for authentic Minecraft GUI text & menus
var font5x7 = map[rune][7]uint8{
	'A':  {0b01110, 0b10001, 0b10001, 0b11111, 0b10001, 0b10001, 0b10001},
	'B':  {0b11110, 0b10001, 0b10001, 0b11110, 0b10001, 0b10001, 0b11110},
	'C':  {0b01111, 0b10000, 0b10000, 0b10000, 0b10000, 0b10000, 0b01111},
	'D':  {0b11110, 0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b11110},
	'E':  {0b11111, 0b10000, 0b10000, 0b11110, 0b10000, 0b10000, 0b11111},
	'F':  {0b11111, 0b10000, 0b10000, 0b11110, 0b10000, 0b10000, 0b10000},
	'G':  {0b01111, 0b10000, 0b10000, 0b10111, 0b10001, 0b10001, 0b01111},
	'H':  {0b10001, 0b10001, 0b10001, 0b11111, 0b10001, 0b10001, 0b10001},
	'I':  {0b01110, 0b00100, 0b00100, 0b00100, 0b00100, 0b00100, 0b01110},
	'J':  {0b00001, 0b00001, 0b00001, 0b00001, 0b10001, 0b10001, 0b01110},
	'K':  {0b10001, 0b10010, 0b10100, 0b11000, 0b10100, 0b10010, 0b10001},
	'L':  {0b10000, 0b10000, 0b10000, 0b10000, 0b10000, 0b10000, 0b11111},
	'M':  {0b10001, 0b11011, 0b10101, 0b10101, 0b10001, 0b10001, 0b10001},
	'N':  {0b10001, 0b11001, 0b10101, 0b10011, 0b10001, 0b10001, 0b10001},
	'O':  {0b01110, 0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b01110},
	'P':  {0b11110, 0b10001, 0b10001, 0b11110, 0b10000, 0b10000, 0b10000},
	'Q':  {0b01110, 0b10001, 0b10001, 0b10001, 0b10101, 0b10010, 0b01101},
	'R':  {0b11110, 0b10001, 0b10001, 0b11110, 0b10100, 0b10010, 0b10001},
	'S':  {0b01111, 0b10000, 0b10000, 0b01110, 0b00001, 0b00001, 0b11110},
	'T':  {0b11111, 0b00100, 0b00100, 0b00100, 0b00100, 0b00100, 0b00100},
	'U':  {0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b01110},
	'V':  {0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b01010, 0b00100},
	'W':  {0b10001, 0b10001, 0b10001, 0b10101, 0b10101, 0b11011, 0b10001},
	'X':  {0b10001, 0b10001, 0b01010, 0b00100, 0b01010, 0b10001, 0b10001},
	'Y':  {0b10001, 0b10001, 0b01010, 0b00100, 0b00100, 0b00100, 0b00100},
	'Z':  {0b11111, 0b00010, 0b00100, 0b01000, 0b10000, 0b10000, 0b11111},
	'0':  {0b01110, 0b10011, 0b10101, 0b10101, 0b11001, 0b10001, 0b01110},
	'1':  {0b00100, 0b01100, 0b00100, 0b00100, 0b00100, 0b00100, 0b01110},
	'2':  {0b01110, 0b10001, 0b00001, 0b00110, 0b01000, 0b10000, 0b11111},
	'3':  {0b11110, 0b00001, 0b00001, 0b01110, 0b00001, 0b00001, 0b11110},
	'4':  {0b00010, 0b00110, 0b01010, 0b10010, 0b11111, 0b00010, 0b00010},
	'5':  {0b11111, 0b10000, 0b11110, 0b00001, 0b00001, 0b10001, 0b01110},
	'6':  {0b01110, 0b10000, 0b11110, 0b10001, 0b10001, 0b10001, 0b01110},
	'7':  {0b11111, 0b00001, 0b00010, 0b00100, 0b01000, 0b01000, 0b01000},
	'8':  {0b01110, 0b10001, 0b10001, 0b01110, 0b10001, 0b10001, 0b01110},
	'9':  {0b01110, 0b10001, 0b10001, 0b01111, 0b00001, 0b00001, 0b01110},
	' ':  {0b00000, 0b00000, 0b00000, 0b00000, 0b00000, 0b00000, 0b00000},
	'-':  {0b00000, 0b00000, 0b00000, 0b11111, 0b00000, 0b00000, 0b00000},
	':':  {0b00000, 0b01100, 0b01100, 0b00000, 0b01100, 0b01100, 0b00000},
	'(':  {0b00010, 0b00100, 0b01000, 0b01000, 0b01000, 0b00100, 0b00010},
	')':  {0b01000, 0b00100, 0b00010, 0b00010, 0b00010, 0b00100, 0b01000},
	'!':  {0b00100, 0b00100, 0b00100, 0b00100, 0b00100, 0b00000, 0b00100},
	'.':  {0b00000, 0b00000, 0b00000, 0b00000, 0b00000, 0b01100, 0b01100},
	'/':  {0b00001, 0b00010, 0b00100, 0b00100, 0b01000, 0b10000, 0b00000},
	'?':  {0b01110, 0b10001, 0b00010, 0b00100, 0b00100, 0b00000, 0b00100},
	'_':  {0b00000, 0b00000, 0b00000, 0b00000, 0b00000, 0b00000, 0b11111},
	'+':  {0b00000, 0b00100, 0b00100, 0b11111, 0b00100, 0b00100, 0b00000},
	'=':  {0b00000, 0b11111, 0b00000, 0b11111, 0b00000, 0b00000, 0b00000},
	'<':  {0b00010, 0b00100, 0b01000, 0b10000, 0b01000, 0b00100, 0b00010},
	'>':  {0b01000, 0b00100, 0b00010, 0b00001, 0b00010, 0b00100, 0b01000},
	'[':  {0b01110, 0b01000, 0b01000, 0b01000, 0b01000, 0b01000, 0b01110},
	']':  {0b01110, 0b00010, 0b00010, 0b00010, 0b00010, 0b00010, 0b01110},
	',':  {0b00000, 0b00000, 0b00000, 0b00000, 0b00100, 0b00100, 0b01000},
	'\'': {0b00100, 0b00100, 0b01000, 0b00000, 0b00000, 0b00000, 0b00000},
	'"':  {0b01010, 0b01010, 0b10100, 0b00000, 0b00000, 0b00000, 0b00000},
	'#':  {0b01010, 0b11111, 0b01010, 0b01010, 0b11111, 0b01010, 0b00000},
	'%':  {0b11001, 0b11010, 0b00100, 0b01000, 0b01011, 0b10011, 0b00000},
	'*':  {0b00000, 0b01010, 0b00100, 0b11111, 0b00100, 0b01010, 0b00000},
	';':  {0b00000, 0b00100, 0b00100, 0b00000, 0b00100, 0b00100, 0b01000},
}

// DrawChar5x7 renders a single 5x7 character scaled with optional drop shadow, or 12x12 CJK glyph.
func (fb *Framebuffer) DrawChar5x7(x, y int, ch rune, col uint32, scale int) int {
	if ch >= 0x20 && ch <= 0x7E {
		if width, ok := fb.drawVanillaASCIIChar(x, y, byte(ch), col, scale); ok {
			return width
		}
	}

	if ch > 0x7F {
		glyph := GetCJKGlyph(ch)
		for row := 0; row < 12; row++ {
			bits := glyph[row]
			for cIdx := 0; cIdx < 12; cIdx++ {
				if (bits & (1 << (11 - cIdx))) != 0 {
					py := y + (row-2)*scale
					if scale == 1 {
						px := x + cIdx
						if px >= 0 && px < fb.Width && py >= 0 && py < fb.Height {
							fb.Color[py*fb.Width+px] = col
						}
					} else {
						fb.DrawRect(x+cIdx*scale, py, scale, scale, col)
					}
				}
			}
		}
		return 12 * scale
	}

	if ch >= 'a' && ch <= 'z' {
		ch = ch - 'a' + 'A'
	}
	glyph, ok := font5x7[ch]
	if !ok {
		glyph = font5x7['?']
	}

	for row := 0; row < 7; row++ {
		bits := glyph[row]
		for cIdx := 0; cIdx < 5; cIdx++ {
			if (bits & (1 << (4 - cIdx))) != 0 {
				if scale == 1 {
					px := x + cIdx
					py := y + row
					if px >= 0 && px < fb.Width && py >= 0 && py < fb.Height {
						fb.Color[py*fb.Width+px] = col
					}
				} else {
					fb.DrawRect(x+cIdx*scale, y+row*scale, scale, scale, col)
				}
			}
		}
	}
	return (5 + 1) * scale
}

// DrawText5x7 renders an entire string with Minecraft-style drop shadow.
func (fb *Framebuffer) DrawText5x7(x, y int, text string, col uint32, scale int) int {
	shadowCol := vanillaTextShadowColor(col)
	// Render drop shadow first (offset by scale)
	curX := x + scale
	curY := y + scale
	for _, ch := range text {
		curX += fb.DrawChar5x7(curX, curY, ch, shadowCol, scale)
	}

	// Render crisp foreground text
	curX = x
	curY = y
	for _, ch := range text {
		curX += fb.DrawChar5x7(curX, curY, ch, col, scale)
	}
	return curX - x
}

// MeasureText5x7 returns the pixel width of the text when rendered at the specified scale.
func MeasureText5x7(text string, scale int) int {
	width := 0
	for _, ch := range text {
		if ch > 0x7F {
			width += 12 * scale
		} else if ch >= 0x20 && ch <= 0x7E {
			atlas, ok := vanillaASCIIAtlas()
			if ok {
				glyphWidth := vanillaASCIICharWidth(atlas, byte(ch))
				if glyphWidth > 0 {
					width += glyphWidth * scale
					continue
				}
			}
			width += 6 * scale
		} else {
			width += 6 * scale
		}
	}
	return width
}

// DrawButton renders an authentic Minecraft beveled button with hover styling.
func (fb *Framebuffer) DrawButton(x, y, w, h int, text string, hovered bool) {
	// Outer border
	fb.DrawRect(x, y, w, h, 0xFF000000)

	// Inner bevel highlight / shadow
	topHighlight := uint32(0xFF8B8B8B)
	bottomShadow := uint32(0xFF373737)
	bodyColor := uint32(0xFF5A5A5A)
	textColor := uint32(0xFFE0E0E0)

	if hovered {
		topHighlight = 0xFFFFFFFF
		bottomShadow = 0xFF4A4A4A
		bodyColor = 0xFF7A8EAE // Minecraft hover blue-gray tint
		textColor = 0xFFFFFFA0 // Classic yellow hover text
	}

	// Fill body
	fb.DrawRect(x+2, y+2, w-4, h-4, bodyColor)

	// Highlights: top and left inner edge
	fb.DrawRect(x+1, y+1, w-2, 1, topHighlight)
	fb.DrawRect(x+1, y+1, 1, h-2, topHighlight)

	// Shadows: bottom and right inner edge
	fb.DrawRect(x+1, y+h-2, w-2, 1, bottomShadow)
	fb.DrawRect(x+w-2, y+1, 1, h-2, bottomShadow)

	// Center text
	textWidth := MeasureText5x7(text, 1)
	textX := x + (w-textWidth)/2
	textY := y + (h-7)/2
	fb.DrawText5x7(textX, textY, text, textColor, 1)
}

// DrawPauseMenu dims the screen and renders the Minecraft Java Edition Game Menu (Pause).
// Returns the clickable bounding rectangles [4]int{x, y, w, h} for "Back to Game" and "Quit Game".
func (fb *Framebuffer) DrawPauseMenu(mouseX, mouseY int) (backBtnRect [4]int, quitBtnRect [4]int) {
	backBtnRect, _, _, quitBtnRect = fb.DrawPauseMenuWithActions(mouseX, mouseY)
	return backBtnRect, quitBtnRect
}

// DrawPauseMenuWithAdvancements renders the game menu and returns hit boxes
// for resume, advancements, and save-and-quit in that order.
func (fb *Framebuffer) DrawPauseMenuWithAdvancements(mouseX, mouseY int) (backBtnRect, advancementsBtnRect, quitBtnRect [4]int) {
	backBtnRect, advancementsBtnRect, _, quitBtnRect = fb.DrawPauseMenuWithActions(mouseX, mouseY)
	return backBtnRect, advancementsBtnRect, quitBtnRect
}

// DrawPauseMenuWithActions returns hit boxes for resume, advancements,
// options, and save-and-quit in that order.
func (fb *Framebuffer) DrawPauseMenuWithActions(mouseX, mouseY int) (backBtnRect, advancementsBtnRect, optionsBtnRect, quitBtnRect [4]int) {
	return fb.drawPauseMenu(mouseX, mouseY, false, true)
}

// DrawSimulationFailurePauseMenu blocks resuming a world after a simulation
// panic and offers an exit path that preserves the last successfully saved data.
func (fb *Framebuffer) DrawSimulationFailurePauseMenu(mouseX, mouseY int) (backBtnRect [4]int, quitBtnRect [4]int) {
	backBtnRect, _, _, quitBtnRect = fb.drawPauseMenu(mouseX, mouseY, true, false)
	return backBtnRect, quitBtnRect
}

func (fb *Framebuffer) drawPauseMenu(mouseX, mouseY int, simulationFailed, showActions bool) (backBtnRect, advancementsBtnRect, optionsBtnRect, quitBtnRect [4]int) {
	// 1. Dim background by 60% with authentic translucent overlay
	for i := 0; i < len(fb.Color); i++ {
		c := fb.Color[i]
		r := ((c >> 16) & 0xFF) * 4 / 10
		g := ((c >> 8) & 0xFF) * 4 / 10
		b := (c & 0xFF) * 4 / 10
		fb.Color[i] = 0xFF000000 | (r << 16) | (g << 8) | b
	}

	// 2. Title: "游戏暂停" (large scale 2)
	title := "游戏暂停"
	if simulationFailed {
		title = "世界更新异常"
	}
	titleWidth := MeasureText5x7(title, 2)
	titleX := (fb.Width - titleWidth) / 2
	titleY := fb.Height/4 - 20
	fb.DrawText5x7(titleX, titleY, title, 0xFFFFFFFF, 2)

	// 3. Button 1: "返回游戏"
	btnW := 220
	btnH := 28
	btnX := (fb.Width - btnW) / 2
	btn1Y := fb.Height/2 - 30
	if showActions && !simulationFailed {
		btn1Y -= 30
	}
	hover1 := mouseX >= btnX && mouseX <= btnX+btnW && mouseY >= btn1Y && mouseY <= btn1Y+btnH
	if simulationFailed {
		fb.DrawButton(btnX, btn1Y, btnW, btnH, "模拟已停止", false)
	} else {
		fb.DrawButton(btnX, btn1Y, btnW, btnH, "返回游戏", hover1)
		backBtnRect = [4]int{btnX, btn1Y, btnW, btnH}
	}

	// 4. Button 2: "进度" (Java advancement screen).
	if showActions && !simulationFailed {
		advancementsY := fb.Height/2 - 20
		hoverAdvancements := mouseX >= btnX && mouseX <= btnX+btnW && mouseY >= advancementsY && mouseY <= advancementsY+btnH
		fb.DrawButton(btnX, advancementsY, btnW, btnH, "进度", hoverAdvancements)
		advancementsBtnRect = [4]int{btnX, advancementsY, btnW, btnH}
		optionsY := fb.Height/2 + 20
		hoverOptions := mouseX >= btnX && mouseX <= btnX+btnW && mouseY >= optionsY && mouseY <= optionsY+btnH
		fb.DrawButton(btnX, optionsY, btnW, btnH, "选项", hoverOptions)
		optionsBtnRect = [4]int{btnX, optionsY, btnW, btnH}
	}

	// 5. Button 4: "保存并退出"
	btn2Y := fb.Height/2 + 60
	if !showActions || simulationFailed {
		btn2Y = fb.Height/2 + 10
	}
	hover2 := mouseX >= btnX && mouseX <= btnX+btnW && mouseY >= btn2Y && mouseY <= btn2Y+btnH
	quitLabel := "保存并退出"
	if simulationFailed {
		quitLabel = "丢弃本次修改并退出"
	}
	fb.DrawButton(btnX, btn2Y, btnW, btnH, quitLabel, hover2)
	quitBtnRect = [4]int{btnX, btn2Y, btnW, btnH}

	// 6. Bottom Instructions hint
	hint := "按 ESC 返回游戏 - 按 Q 立即退出"
	if showActions && !simulationFailed {
		hint = "按 L 查看进度 - 按 ESC 返回游戏"
	}
	if simulationFailed {
		hint = "退出将保留最近一次成功保存的数据"
	}
	hintWidth := MeasureText5x7(hint, 1)
	hintX := (fb.Width - hintWidth) / 2
	hintY := fb.Height - 32
	fb.DrawText5x7(hintX, hintY, hint, 0xFFAAAAAA, 1)

	return backBtnRect, advancementsBtnRect, optionsBtnRect, quitBtnRect
}

// DrawDeathScreen renders the authentic Minecraft "You died!" / "你死了！" screen.
// Returns the clickable bounding boxes [4]int{x, y, w, h} for [respawnBtn, titleBtn].
func (fb *Framebuffer) DrawDeathScreen(score int, mouseX, mouseY int) (respawnBtn [4]int, titleBtn [4]int) {
	scale := fb.CalculateGUIScale()

	// 1. Deep crimson / red translucent overlay
	for i := 0; i < len(fb.Color); i++ {
		c := fb.Color[i]
		r := ((c >> 16) & 0xFF) / 3
		g := ((c >> 8) & 0xFF) / 8
		b := (c & 0xFF) / 8
		outR := r + 0x78
		if outR > 255 {
			outR = 255
		}
		fb.Color[i] = 0xFF000000 | (uint32(outR) << 16) | (uint32(g) << 8) | uint32(b)
	}

	// 2. Title: "你死了！" in dramatic large red-shadowed text
	title := "你死了！"
	titleScale := scale * 2
	if titleScale < 2 {
		titleScale = 2
	}
	titleW := MeasureText5x7(title, titleScale)
	tx := (fb.Width - titleW) / 2
	ty := fb.Height/4 - 15*scale
	fb.DrawText5x7(tx, ty, title, 0xFFFFFFFF, titleScale)

	// 3. Score
	scoreStr := fmt.Sprintf("分数: %d", score)
	sw := MeasureText5x7(scoreStr, scale)
	fb.DrawText5x7((fb.Width-sw)/2, ty+34*scale, scoreStr, 0xFFE0E0E0, scale)

	// 4. Buttons: "重生" and "返回标题画面"
	btnW := 200 * scale
	if btnW > fb.Width-40 {
		btnW = fb.Width - 40
	}
	btnH := 20 * scale
	btnX := (fb.Width - btnW) / 2
	btn1Y := fb.Height/2 - 10*scale
	btn2Y := btn1Y + 26*scale

	hover1 := mouseX >= btnX && mouseX <= btnX+btnW && mouseY >= btn1Y && mouseY <= btn1Y+btnH
	fb.DrawButton(btnX, btn1Y, btnW, btnH, "重生", hover1)
	respawnBtn = [4]int{btnX, btn1Y, btnW, btnH}

	hover2 := mouseX >= btnX && mouseX <= btnX+btnW && mouseY >= btn2Y && mouseY <= btn2Y+btnH
	fb.DrawButton(btnX, btn2Y, btnW, btnH, "返回标题画面", hover2)
	titleBtn = [4]int{btnX, btn2Y, btnW, btnH}

	return respawnBtn, titleBtn
}

// DebugInfo holds data shown on the Minecraft F3 debug screen.
type DebugInfo struct {
	FPS                    int
	FrameTimeMs            float64
	X, Y, Z                float64
	BlockX, BlockY, BlockZ int32
	ChunkX, ChunkZ         int32
	Facing                 string
	Yaw, Pitch             float64
	TimeOfDay              int64
	TargetedBlock          string
	HasTarget              bool
	TargetPos              [3]int32
}

// DrawDebugScreen renders the authentic Minecraft Java Edition F3 debug overlay.
func (fb *Framebuffer) DrawDebugScreen(info DebugInfo) {
	leftLines := []string{
		"Minecraft Go 1.0.0 (Windows pure Go)",
		"FPS: " + strconv.Itoa(info.FPS) + " (" + strconv.FormatFloat(info.FrameTimeMs, 'f', 2, 64) + " ms)",
		"XYZ: " + strconv.FormatFloat(info.X, 'f', 3, 64) + " / " + strconv.FormatFloat(info.Y, 'f', 3, 64) + " / " + strconv.FormatFloat(info.Z, 'f', 3, 64),
		"Block: " + strconv.Itoa(int(info.BlockX)) + " " + strconv.Itoa(int(info.BlockY)) + " " + strconv.Itoa(int(info.BlockZ)),
		"Chunk: " + strconv.Itoa(int(info.ChunkX)) + " " + strconv.Itoa(int(info.ChunkZ)),
		"Facing: " + info.Facing + " (Yaw: " + strconv.FormatFloat(info.Yaw, 'f', 1, 64) + ", Pitch: " + strconv.FormatFloat(info.Pitch, 'f', 1, 64) + ")",
		"Time: " + strconv.FormatInt(info.TimeOfDay, 10),
	}

	curY := 4
	for _, line := range leftLines {
		lineWidth := MeasureText5x7(line, 1)
		fb.DrawRect(4, curY, lineWidth+4, 9, 0xA0151515)
		fb.DrawText5x7(6, curY+1, line, 0xFFFFFFFF, 1)
		curY += 10
	}

	if info.HasTarget {
		rightLines := []string{
			"Targeted Block: " + info.TargetedBlock,
			"Target Pos: " + strconv.Itoa(int(info.TargetPos[0])) + " " + strconv.Itoa(int(info.TargetPos[1])) + " " + strconv.Itoa(int(info.TargetPos[2])),
		}
		curY = 4
		for _, line := range rightLines {
			lineWidth := MeasureText5x7(line, 1)
			startX := fb.Width - lineWidth - 8
			fb.DrawRect(startX-2, curY, lineWidth+4, 9, 0xA0151515)
			fb.DrawText5x7(startX, curY+1, line, 0xFFFFFFFF, 1)
			curY += 10
		}
	}
}

// ChatMessage represents an in-game chat log message with creation timestamp.
type ChatMessage struct {
	Text      string
	Timestamp time.Time
}

// DrawChatOverlay renders the authentic Minecraft Java Edition chat history and command input bar.
func (fb *Framebuffer) DrawChatOverlay(messages []ChatMessage, isTyping bool, inputBuffer string) {
	now := time.Now()
	// Render recent chat log entries from bottom up
	startY := fb.Height - 56
	if isTyping {
		startY = fb.Height - 44
	}

	linesDrawn := 0
	for i := len(messages) - 1; i >= 0 && linesDrawn < 10; i-- {
		msg := messages[i]
		age := now.Sub(msg.Timestamp).Seconds()
		if !isTyping && age > 8.0 {
			continue // Faded out in normal play
		}

		lineY := startY - linesDrawn*12
		if lineY < 20 {
			break
		}

		textWidth := MeasureText5x7(msg.Text, 1)
		fb.DrawRect(4, lineY-1, textWidth+6, 11, 0x90000000)
		fb.DrawText5x7(6, lineY+1, msg.Text, 0xFFFFFFFF, 1)
		linesDrawn++
	}

	// Render interactive command/chat text entry box when user is typing (toggled with T or /)
	if isTyping {
		boxY := fb.Height - 26
		fb.DrawRect(4, boxY, fb.Width-8, 16, 0xCC000000)
		fb.DrawRect(4, boxY, fb.Width-8, 1, 0xFF555555)

		displayText := "> " + inputBuffer
		if (now.UnixMilli()/500)%2 == 0 {
			displayText += "_"
		}
		fb.DrawText5x7(8, boxY+4, displayText, 0xFFFFFFFF, 1)
	}
}

// BlendPixel alpha-blends an ARGB color over the existing pixel in the framebuffer.
func (fb *Framebuffer) BlendPixel(x, y int, argb uint32) {
	if x < 0 || x >= fb.Width || y < 0 || y >= fb.Height {
		return
	}
	idx := y*fb.Width + x
	a := (argb >> 24) & 0xFF
	if a == 0 {
		return
	}
	if a == 255 {
		fb.Color[idx] = argb | 0xFF000000
		return
	}
	invA := 255 - a
	sr := (argb >> 16) & 0xFF
	sg := (argb >> 8) & 0xFF
	sb := argb & 0xFF

	dc := fb.Color[idx]
	dr := (dc >> 16) & 0xFF
	dg := (dc >> 8) & 0xFF
	db := dc & 0xFF

	rr := (sr*a + dr*invA) / 255
	rg := (sg*a + dg*invA) / 255
	rb := (sb*a + db*invA) / 255

	fb.Color[idx] = 0xFF000000 | (rr << 16) | (rg << 8) | rb
}

// DrawHurtVignette renders the authentic Minecraft red flash vignette along screen borders when damaged.
func (fb *Framebuffer) DrawHurtVignette(intensity float32) {
	if intensity <= 0 {
		return
	}
	if intensity > 1.0 {
		intensity = 1.0
	}
	vignetteThickness := 28
	alphaMax := uint32(float32(180) * intensity)

	// Top & Bottom gradient strips
	for y := 0; y < vignetteThickness; y++ {
		curAlpha := uint32(float32(alphaMax) * float32(vignetteThickness-y) / float32(vignetteThickness))
		redCol := (curAlpha << 24) | 0x00FF0000
		for x := 0; x < fb.Width; x++ {
			fb.BlendPixel(x, y, redCol)
			fb.BlendPixel(x, fb.Height-1-y, redCol)
		}
	}
	// Left & Right gradient strips
	for x := 0; x < vignetteThickness; x++ {
		curAlpha := uint32(float32(alphaMax) * float32(vignetteThickness-x) / float32(vignetteThickness))
		redCol := (curAlpha << 24) | 0x00FF0000
		for y := 0; y < fb.Height; y++ {
			fb.BlendPixel(x, y, redCol)
			fb.BlendPixel(fb.Width-1-x, y, redCol)
		}
	}
}

// DrawUnderwaterOverlay tints the screen with authentic deep aquatic blue when camera is submerged in water.
func (fb *Framebuffer) DrawUnderwaterOverlay() {
	for i := 0; i < len(fb.Color); i++ {
		c := fb.Color[i]
		r := (c >> 16) & 0xFF
		g := (c >> 8) & 0xFF
		b := c & 0xFF
		// Blend with deep aquatic blue (35% tint)
		nr := (r*65 + 10*35) / 100
		ng := (g*65 + 56*35) / 100
		nb := (b*65 + 112*35) / 100
		fb.Color[i] = 0xFF000000 | (nr << 16) | (ng << 8) | nb
	}
}

// DrawBossBar renders an authentic Minecraft purple boss health bar at the top of the screen.
func (fb *Framebuffer) DrawBossBar(title string, health, maxHealth float32) {
	if health < 0 {
		health = 0
	}
	if maxHealth <= 0 {
		maxHealth = 200.0
	}
	barWidth := 200
	barHeight := 6
	barX := (fb.Width - barWidth) / 2
	barY := 22

	// Render title text centered above boss bar
	titleW := len(title) * 6
	textX := (fb.Width - titleW) / 2
	textY := 10
	fb.DrawText5x7(textX, textY, title, 0xFFFFAAFF, 1)

	// Boss bar outer frame and dark background
	fb.DrawRect(barX-1, barY-1, barWidth+2, barHeight+2, 0xFF1A001A)
	fb.DrawRect(barX, barY, barWidth, barHeight, 0xFF3A0D3A)

	// Filled boss bar (magenta / purple)
	pct := float64(health) / float64(maxHealth)
	if pct > 1.0 {
		pct = 1.0
	}
	fillW := int(float64(barWidth) * pct)
	if fillW > 0 {
		fb.DrawRect(barX, barY, fillW, barHeight, 0xFFC800C8)
		// Highlight strip on top row
		fb.DrawRect(barX, barY, fillW, 2, 0xFFEA4FEA)
	}

	// 10 Notch dividers
	for i := 1; i < 10; i++ {
		notchX := barX + (i * barWidth / 10)
		fb.DrawRect(notchX, barY, 1, barHeight, 0xFF1A001A)
	}
}

// DrawNetherPortalOverlay renders the authentic purple swirling portal vignette when standing in a portal.
func (fb *Framebuffer) DrawNetherPortalOverlay(intensity float32) {
	if intensity <= 0 {
		return
	}
	if intensity > 1.0 {
		intensity = 1.0
	}
	alpha := uint32(float32(140) * intensity)
	portalCol := (alpha << 24) | 0x008A2BE2
	for y := 0; y < fb.Height; y++ {
		for x := 0; x < fb.Width; x++ {
			fb.BlendPixel(x, y, portalCol)
		}
	}
}
