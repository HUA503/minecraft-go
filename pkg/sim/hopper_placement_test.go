package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestHopperPlacementConsumesItemAndStoresDefaultState(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("hopper-place", [16]byte{49}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	pos := world.BlockPos{X: 10, Y: 64, Z: 10}
	if !engine.SetBlockChecked(pos.X, pos.Y-1, pos.Z, inventory.ItemStone) {
		t.Fatal("failed to set hopper support")
	}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemHopper, Count: 2}
	if !engine.PlaceBlock(player.ID, pos, inventory.ItemHopper) {
		t.Fatal("failed to place hopper")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.HopperBlockState(inventory.HopperFacingDown, true) {
		t.Fatalf("placed hopper state=%d", got)
	}
	if got := player.Inventory.GetSelectedItem(); got.ItemID != inventory.ItemHopper || got.Count != 1 {
		t.Fatalf("hopper placement inventory=%+v, want one hopper", got)
	}
}
