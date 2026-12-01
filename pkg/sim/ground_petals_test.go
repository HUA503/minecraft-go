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

func TestLeafLitterAndPaleHangingMossPlacementSupportAndDrop(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("natural-ground-cover", [16]byte{1}, Vec3{X: 8, Y: 64, Z: 8})
	ground := world.BlockPos{X: 0, Y: 64, Z: 0}
	engine.SetBlock(ground.X, ground.Y-1, ground.Z, inventory.ItemAir)
	if engine.PlaceBlock(player.ID, ground, inventory.ItemLeafLitter) {
		t.Fatal("leaf litter placed without a solid supporting block")
	}
	engine.SetBlock(ground.X, ground.Y-1, ground.Z, inventory.ItemGrass)
	if !engine.PlaceBlock(player.ID, ground, inventory.ItemLeafLitter) {
		t.Fatal("leaf litter failed to place on a solid block")
	}
	engine.BreakBlock(player.ID, ground)
	leafCount := 0
	for _, stack := range player.Inventory.Slots {
		if stack.ItemID == inventory.ItemLeafLitter {
			leafCount += stack.Count
		}
	}
	if leafCount != 1 {
		t.Fatalf("breaking leaf litter returned %d, want one", leafCount)
	}

	hanging := world.BlockPos{X: 2, Y: 64, Z: 0}
	if engine.PlaceBlock(player.ID, hanging, inventory.ItemPaleHangingMoss) {
		t.Fatal("pale hanging moss placed without a solid ceiling")
	}
	engine.SetBlock(hanging.X, hanging.Y+1, hanging.Z, inventory.ItemStone)
	if !engine.PlaceBlock(player.ID, hanging, inventory.ItemPaleHangingMoss) {
		t.Fatal("pale hanging moss failed to attach to a solid ceiling")
	}
	engine.BreakBlock(player.ID, world.BlockPos{X: hanging.X, Y: hanging.Y + 1, Z: hanging.Z})
	if got := engine.GetBlock(hanging.X, hanging.Y, hanging.Z); got != 0 {
		t.Fatalf("unsupported pale hanging moss remained: block ID %d", got)
	}
	mossCount := 0
	for _, stack := range player.Inventory.Slots {
		if stack.ItemID == inventory.ItemPaleHangingMoss {
			mossCount += stack.Count
		}
	}
	if mossCount != 1 {
		t.Fatalf("breaking moss ceiling returned %d, want one", mossCount)
	}
}
