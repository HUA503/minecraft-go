package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLiveCoralPlantsAndFansNeedWaterAndDieWhenDried(t *testing.T) {
	for _, itemID := range []int32{inventory.FirstLiveCoralPlant, inventory.FirstLiveCoralFan} {
		engine := NewEngine()
		pos := world.BlockPos{X: 0, Y: 64, Z: 0}
		engine.SetBlock(pos.X, pos.Y-1, pos.Z, inventory.ItemStone)
		if engine.PlaceBlock(0, pos, itemID) {
			t.Errorf("live coral %d placed without water", itemID)
			continue
		}
		engine.SetBlock(pos.X+1, pos.Y, pos.Z, 9)
		if !engine.PlaceBlock(0, pos, itemID) {
			t.Errorf("live coral %d was rejected beside water", itemID)
			continue
		}
		engine.SetBlock(pos.X+1, pos.Y, pos.Z, 0)
		engine.mu.Lock()
		changed := engine.tickCoralBlockLocked(pos.X, pos.Y, pos.Z)
		engine.mu.Unlock()
		want := inventory.DeadCoralBlockForLive(itemID)
		if !changed || engine.GetBlock(pos.X, pos.Y, pos.Z) != want {
			t.Errorf("dried coral %d became %d (changed=%t), want dead coral %d", itemID, engine.GetBlock(pos.X, pos.Y, pos.Z), changed, want)
		}
	}
}

func TestDeadCoralPlantsAndFansPlaceOnDryGround(t *testing.T) {
	for _, itemID := range []int32{inventory.FirstDeadCoralPlant, inventory.FirstDeadCoralFan} {
		engine := NewEngine()
		player := engine.AddPlayer("dead-coral", [16]byte{byte(itemID)}, Vec3{X: 8, Y: 64, Z: 8})
		pos := world.BlockPos{X: 0, Y: 64, Z: 0}
		engine.SetBlock(pos.X, pos.Y-1, pos.Z, inventory.ItemStone)
		if !engine.PlaceBlock(player.ID, pos, itemID) {
			t.Errorf("dead coral %d failed to place on dry ground", itemID)
			continue
		}
		engine.BreakBlock(player.ID, pos)
		count := 0
		for _, stack := range player.Inventory.Slots {
			if stack.ItemID == itemID {
				count += stack.Count
			}
		}
		if count != 1 {
			t.Errorf("breaking dead coral %d returned count %d, want 1", itemID, count)
		}
	}
}
