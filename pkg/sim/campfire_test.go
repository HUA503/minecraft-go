package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestCampfirePlacementUsesValidStateAndConsumesItem(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("campfire", [16]byte{21}, Vec3{X: .5, Y: 70, Z: .5})
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(pos.X, pos.Y-1, pos.Z, inventory.ItemStone) {
		t.Fatal("could not place campfire support")
	}
	for index, itemID := range []int32{inventory.ItemCampfire, inventory.ItemSoulCampfire} {
		support := inventory.ItemStone
		if index == 1 {
			support = inventory.ItemHayBale
		}
		if !engine.SetBlockChecked(pos.X, pos.Y-1, pos.Z, support) {
			t.Fatalf("could not replace support with %d", support)
		}
		player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: itemID, Count: 1}
		if !engine.PlaceBlock(player.ID, pos, itemID) {
			t.Fatalf("could not place item %d", itemID)
		}
		blockID := engine.GetBlock(pos.X, pos.Y, pos.Z)
		gotItem, facing, lit, signal, water, ok := inventory.CampfireStateProperties(blockID)
		if !ok || gotItem != itemID || facing != inventory.CampfireFacingNorth || !lit || signal != (index == 1) || water {
			t.Fatalf("placed campfire state=%d props=%d/%d/%t/%t/%t/%t", blockID, gotItem, facing, lit, signal, water, ok)
		}
		if !player.Inventory.GetSelectedItem().IsEmpty() {
			t.Fatalf("placement did not consume item %d", itemID)
		}
		if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, 0) {
			t.Fatal("could not clear test position")
		}
	}
}
