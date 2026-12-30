package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestCartographyGUIHitTargets(t *testing.T) {
	for name, tc := range map[string]struct {
		x, y int
		want GUISlotHit
	}{
		"map input":   {127, 84, GUISlotHit{Type: SlotCartographyInput, Index: 0}},
		"paper input": {127, 120, GUISlotHit{Type: SlotCartographyInput, Index: 1}},
		"output":      {226, 102, GUISlotHit{Type: SlotCartographyOutput}},
		"inventory":   {120, 151, GUISlotHit{Type: SlotInventory, Index: 9}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := HitTestCartographyGUI(400, 300, tc.x, tc.y); got != tc.want {
				t.Fatalf("hit = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestDrawCartographyGUIHeadless(t *testing.T) {
	fb := NewFramebuffer(400, 300)
	fb.DrawCartographyGUI(inventory.NewPlayerInventory(), [2]inventory.ItemStack{}, inventory.ItemStack{}, inventory.ItemStack{}, -1, -1)
}
