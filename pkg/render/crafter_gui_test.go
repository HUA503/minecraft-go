package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestCrafterGUIHitTestingCoversGridAndPlayerInventory(t *testing.T) {
	const width, height = 320, 240
	scale := CalculateGUIScaleFromDimensions(width, height)
	gx, gy := width/2-176*scale/2, height/2-133*scale/2
	tests := []struct {
		name string
		x, y int
		want GUISlotHit
	}{
		{"first crafter slot", gx + 30*scale + 2, gy + 17*scale + 2, GUISlotHit{Type: SlotCrafterItem, Index: 0}},
		{"last crafter slot", gx + 66*scale + 2, gy + 53*scale + 2, GUISlotHit{Type: SlotCrafterItem, Index: 8}},
		{"main inventory", gx + 8*scale + 2, gy + 51*scale + 2, GUISlotHit{Type: SlotInventory, Index: 9}},
		{"last hotbar slot", gx + (8+8*18)*scale + 2, gy + 109*scale + 2, GUISlotHit{Type: SlotInventory, Index: 8}},
		{"outside panel", 1, 1, GUISlotHit{Type: SlotNone, Index: -1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := HitTestCrafterGUI(width, height, test.x, test.y); got != test.want {
				t.Fatalf("HitTestCrafterGUI(%d,%d)=%+v, want %+v", test.x, test.y, got, test.want)
			}
		})
	}
}

func TestCrafterGUIDrawsDisabledSlotMarkerAndGridItem(t *testing.T) {
	fb := NewFramebuffer(320, 240)
	for i := range fb.Color {
		fb.Color[i] = 0xFFABCDEF
	}
	inv := inventory.NewPlayerInventory()
	crafter := &inventory.CrafterBlockEntity{DisabledSlots: 1 << 0}
	crafter.Slots[1] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 1}
	fb.DrawCrafterGUI(crafter, inv, inventory.ItemStack{}, -1, -1)
	if fb.Color[0] != 0xFF39444F {
		t.Fatalf("background dim pixel = %#08x, want %#08x", fb.Color[0], uint32(0xFF39444F))
	}
	scale := fb.CalculateGUIScale()
	gx, gy := fb.Width/2-176*scale/2, fb.Height/2-133*scale/2
	markX, markY := gx+35*scale, gy+22*scale
	if got := fb.Color[markY*fb.Width+markX]; got != 0xFFE34B4B {
		t.Fatalf("disabled slot cross pixel = %#08x, want red marker", got)
	}
	if got := fb.Color[(gy+17*scale+8*scale)*fb.Width+gx+48*scale+8*scale]; got == 0xFFE34B4B {
		t.Fatalf("enabled slot center unexpectedly has disabled marker: %#08x", got)
	}
}
