package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestGroundPetalPlantsRequireFlowerSoilAndDropTheirItem(t *testing.T) {
	for _, itemID := range []int32{inventory.ItemPinkPetals, inventory.ItemWildflowers} {
		engine := NewEngine()
		player := engine.AddPlayer("ground-petals", [16]byte{byte(itemID)}, Vec3{X: 8, Y: 64, Z: 8})
		pos := world.BlockPos{X: 0, Y: 64, Z: 0}
		engine.SetBlock(pos.X, pos.Y-1, pos.Z, inventory.ItemStone)
		if engine.PlaceBlock(player.ID, pos, itemID) {
			t.Errorf("ground petal plant %d placed on non-flower soil", itemID)
		}
		engine.SetBlock(pos.X, pos.Y-1, pos.Z, inventory.ItemGrass)
		if !engine.PlaceBlock(player.ID, pos, itemID) {
			t.Errorf("ground petal plant %d was rejected on grass", itemID)
			continue
		}
		if !inventory.IsGroundPetalPlant(engine.GetBlock(pos.X, pos.Y, pos.Z)) {
			t.Errorf("placed block %d lost ground-petal state", itemID)
		}
		engine.BreakBlock(player.ID, pos)
		count := 0
		for _, stack := range player.Inventory.Slots {
			if stack.ItemID == itemID {
				count += stack.Count
			}
		}
		if count != 1 {
			t.Errorf("breaking ground petal %d returned inventory count %d, want 1", itemID, count)
		}
	}
}
