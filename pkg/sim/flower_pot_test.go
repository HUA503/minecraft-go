package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestFlowerPotPlacementOverAirSteppingAndBreak(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("flower-pot", [16]byte{81}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	pos := world.BlockPos{X: 6, Y: 64, Z: 6}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemFlowerPot, Count: 2}
	if !engine.PlaceBlock(player.ID, pos, inventory.ItemFlowerPot) {
		t.Fatal("flower pot placement failed in midair")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemFlowerPot {
		t.Fatalf("placed flower pot state=%d", got)
	}
	if held := player.Inventory.GetSelectedItem(); held.ItemID != inventory.ItemFlowerPot || held.Count != 1 {
		t.Fatalf("flower pot placement inventory=%+v, want one remaining", held)
	}
	if !IsSolidBlock(inventory.ItemFlowerPot) {
		t.Fatal("flower pot is not a stepable collision block")
	}
	boxes := BlockCollisionAABBsAt(inventory.ItemFlowerPot, pos.X, pos.Y, pos.Z, engine.GetBlock)
	if len(boxes) != 5 {
		t.Fatalf("flower pot collision boxes=%d, want five shell pieces", len(boxes))
	}
	for _, box := range boxes {
		if box.Max.Y > float64(pos.Y)+6.0/16 {
			t.Fatalf("flower pot collision exceeds 3/8 block: %+v", box)
		}
	}
	if got := engine.BreakBlock(player.ID, pos); got != inventory.ItemFlowerPot {
		t.Fatalf("breaking flower pot returned %d, want flower pot", got)
	}
	if held := player.Inventory.GetSelectedItem(); held.ItemID != inventory.ItemFlowerPot || held.Count != 2 {
		t.Fatalf("breaking flower pot inventory=%+v, want two flower pots", held)
	}
}
