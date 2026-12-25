package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestDecoratedPotPlaceAndBreakReturnsBlock(t *testing.T) {
	e := NewEngine()
	p := e.AddPlayer("decorated-pot", [16]byte{91}, Vec3{X: .5, Y: 70, Z: .5})
	pos := world.BlockPos{X: 4, Y: 64, Z: 4}
	p.Inventory.Slots[p.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemDecoratedPot, Count: 2}
	if !e.PlaceBlock(p.ID, pos, inventory.ItemDecoratedPot) {
		t.Fatal("decorated pot placement failed")
	}
	if got := e.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemDecoratedPot {
		t.Fatalf("placed state=%d", got)
	}
	if got := p.Inventory.GetSelectedItem(); got.ItemID != inventory.ItemDecoratedPot || got.Count != 1 {
		t.Fatalf("post-place inventory=%+v", got)
	}
	if got := e.BreakBlock(p.ID, pos); got != inventory.ItemDecoratedPot {
		t.Fatalf("break returned %d, want decorated pot", got)
	}
	if got := p.Inventory.GetSelectedItem(); got.ItemID != inventory.ItemDecoratedPot || got.Count != 2 {
		t.Fatalf("post-break inventory=%+v", got)
	}
}
