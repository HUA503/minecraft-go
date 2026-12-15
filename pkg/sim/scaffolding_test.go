package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestScaffoldingPlacementUsesSupportRangeAndWaterState(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("scaffolding-test", [16]byte{44}, Vec3{X: 2.5, Y: 70, Z: 2.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemScaffolding, Count: 8}
	base := world.BlockPos{X: 8, Y: 64, Z: 8}
	engine.SetBlock(base.X, base.Y-1, base.Z, inventory.ItemStone)
	if !engine.PlaceBlock(player.ID, base, inventory.ItemScaffolding) {
		t.Fatal("failed to place scaffolding on solid ground")
	}
	distance, bottom, wet, ok := inventory.ScaffoldingStateProperties(engine.GetBlock(base.X, base.Y, base.Z))
	if !ok || distance != 0 || !bottom || wet {
		t.Fatalf("base scaffolding state=(%d,%v,%v,%v)", distance, bottom, wet, ok)
	}
	next := world.BlockPos{X: 9, Y: 64, Z: 8}
	if !engine.PlaceBlock(player.ID, next, inventory.ItemScaffolding) {
		t.Fatal("failed to extend scaffolding horizontally")
	}
	distance, bottom, _, ok = inventory.ScaffoldingStateProperties(engine.GetBlock(next.X, next.Y, next.Z))
	if !ok || distance != 1 || !bottom {
		t.Fatalf("extended scaffolding state=(%d,%v,%v)", distance, bottom, ok)
	}
	unsupported := world.BlockPos{X: 20, Y: 64, Z: 8}
	if engine.PlaceBlock(player.ID, unsupported, inventory.ItemScaffolding) {
		t.Fatal("placed scaffolding outside its support network")
	}
	water := world.BlockPos{X: 8, Y: 64, Z: 9}
	engine.SetBlock(water.X, water.Y, water.Z, 9)
	if !engine.PlaceBlock(player.ID, water, inventory.ItemScaffolding) {
		t.Fatal("failed to waterlog supported scaffolding")
	}
	_, _, wet, ok = inventory.ScaffoldingStateProperties(engine.GetBlock(water.X, water.Y, water.Z))
	if !ok || !wet {
		t.Fatalf("waterlogged scaffolding state=(%v,%v)", wet, ok)
	}
}
