package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
)

func creativeHotbarItemCenter(w, h, index int) (int, int) {
	scale := render.CalculateGUIScaleFromDimensions(w, h)
	px := w/2 - 195*scale/2
	py := h/2 - 136*scale/2
	visibleIndex := index - 4*9
	row, col := visibleIndex/9, visibleIndex%9
	return px + (10+col*18)*scale, py + (19+row*18)*scale
}

func TestCreativeHotbarScrollUsesAllPresetSlots(t *testing.T) {
	var presets inventory.CreativeHotbarPresets
	maxScroll := creativeCatalogMaxScroll(inventory.CreativeHotbar, "")
	if want := render.CreativeCatalogMaxScroll(len(presets) * len(presets[0])); maxScroll != want || maxScroll != 4 {
		t.Fatalf("hotbar max scroll = %d, want %d (nine rows minus five visible rows)", maxScroll, want)
	}
	if row, remainder := scrollCreativeCatalog(0, -120, maxScroll, 0); row != 1 || remainder != 0 {
		t.Fatalf("one wheel notch = row %d, remainder %d; want row 1", row, remainder)
	}

	const w, h = 400, 300
	thumbY := render.CreativeScrollThumbY(w, h, maxScroll, maxScroll)
	if row := render.CreativeScrollRowAtPointer(w, h, thumbY, maxScroll, 0); row != maxScroll {
		t.Fatalf("dragging thumb to track end = row %d, want %d", row, maxScroll)
	}

	// The renderer and hit tester both expose the final preset at index 80 on
	// the last reachable row, including when that preset slot is empty.
	x, y := creativeHotbarItemCenter(w, h, 80)
	hit := render.HitTestCreativeInventory(w, h, inventory.CreativeHotbar, "", maxScroll, x, y, presets)
	if hit.Type != render.SlotCreativeItem || hit.Index != 80 {
		t.Fatalf("last empty preset hit = %+v, want creative item index 80", hit)
	}

	var cursor inventory.ItemStack = inventory.CreativeItemStack(inventory.ItemStone, 1)
	if !applyCreativeHotbarPresetClick(&presets, &cursor, hit.Index, 1) || presets[8][8].ItemID != inventory.ItemStone || !cursor.IsEmpty() {
		t.Fatalf("placing into last empty preset: slot=%+v cursor=%+v", presets[8][8], cursor)
	}
	if !applyCreativeHotbarPresetClick(&presets, &cursor, hit.Index, 1) || cursor.ItemID != inventory.ItemStone || presets[8][8].Count != 0 {
		t.Fatalf("taking item from last preset: slot=%+v cursor=%+v", presets[8][8], cursor)
	}
}

func TestCreativeHotbarDrawAndHitTestReachLastRow(t *testing.T) {
	const w, h = 400, 300
	var empty, withLastItem inventory.CreativeHotbarPresets
	withLastItem[8][8] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 1}

	baseline := render.NewFramebuffer(w, h)
	baseline.DrawCreativeInventoryGUI(inventory.NewPlayerInventory(), inventory.ItemStack{}, inventory.CreativeHotbar, "", 4, -1, -1, empty)
	drawn := render.NewFramebuffer(w, h)
	drawn.DrawCreativeInventoryGUI(inventory.NewPlayerInventory(), inventory.ItemStack{}, inventory.CreativeHotbar, "", 4, -1, -1, withLastItem)

	x, y := creativeHotbarItemCenter(w, h, 80)
	scale := render.CalculateGUIScaleFromDimensions(w, h)
	changed := false
	for py := y - 7*scale; py < y+8*scale && !changed; py++ {
		for px := x - 7*scale; px < x+8*scale; px++ {
			index := py*w + px
			if baseline.Color[index] != drawn.Color[index] {
				changed = true
				break
			}
		}
	}
	if !changed {
		t.Fatal("last preset item was not drawn in the last visible catalog slot")
	}

	hit := render.HitTestCreativeInventory(w, h, inventory.CreativeHotbar, "", 4, x, y, withLastItem)
	if hit.Type != render.SlotCreativeItem || hit.Index != 80 {
		t.Fatalf("last drawn preset hit = %+v, want index 80", hit)
	}
}
