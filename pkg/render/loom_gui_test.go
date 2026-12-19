package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestHitTestLoomGUI(t *testing.T) {
	const width, height = 320, 240
	checks := []struct {
		name string
		x, y int
		want GUISlotHit
	}{
		{"banner input", 72 + 30 + 2, 37 + 17 + 2, GUISlotHit{Type: SlotLoomInput, Index: 0}},
		{"dye input", 72 + 30 + 2, 37 + 35 + 2, GUISlotHit{Type: SlotLoomInput, Index: 1}},
		{"template input", 72 + 30 + 2, 37 + 53 + 2, GUISlotHit{Type: SlotLoomInput, Index: 2}},
		{"output", 72 + 124 + 2, 37 + 35 + 2, GUISlotHit{Type: SlotLoomOutput, Index: 0}},
		{"previous pattern", 72 + 69 + 2, 37 + 43 + 2, GUISlotHit{Type: SlotLoomPatternPrev, Index: 0}},
		{"next pattern", 72 + 101 + 2, 37 + 43 + 2, GUISlotHit{Type: SlotLoomPatternNext, Index: 0}},
		{"player inventory", 72 + 8 + 2, 37 + 84 + 2, GUISlotHit{Type: SlotInventory, Index: 9}},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			if got := HitTestLoomGUI(width, height, check.x, check.y); got != check.want {
				t.Fatalf("HitTestLoomGUI(%d,%d)=%+v, want %+v", check.x, check.y, got, check.want)
			}
		})
	}
}

func TestDrawLoomGUIAcceptsMissingOptionalSlots(t *testing.T) {
	fb := NewFramebuffer(320, 240)
	fb.DrawLoomGUI(inventory.NewPlayerInventory(), [3]inventory.ItemStack{}, inventory.ItemStack{}, "cross", inventory.ItemStack{}, -1, -1)
}
