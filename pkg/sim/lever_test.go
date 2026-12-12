package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLeverPlacementRequiresSupportAndTogglePreservesOrientation(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	chunk.SetBlock(9, 64, 8, inventory.ItemStone)
	engine.LoadChunk(world.ChunkPos{}, chunk)

	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	state := inventory.LeverPlacementState(0, 1, 0, 90)
	if !engine.PlaceBlock(0, pos, state) {
		t.Fatal("lever placement on a supported floor face failed")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != state {
		t.Fatalf("placed lever state=%d, want %d", got, state)
	}
	if IsSolidBlock(state) {
		t.Fatal("lever should not block player movement")
	}
	if !engine.ToggleLever(pos) {
		t.Fatal("unpowered lever did not toggle on")
	}
	face, facing, powered, ok := inventory.LeverStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
	if !ok || face != inventory.LeverFaceFloor || facing != 3 || !powered {
		t.Fatalf("powered lever properties=(%d,%d,%t,%t), want (floor, west, true, true)", face, facing, powered, ok)
	}
	if !engine.ToggleLever(pos) {
		t.Fatal("powered lever did not toggle off")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != state {
		t.Fatalf("lever state after toggling off=%d, want original %d", got, state)
	}

	wallPos := world.BlockPos{X: 10, Y: 64, Z: 8}
	wallState := inventory.LeverPlacementState(1, 0, 0, 0)
	if !engine.PlaceBlock(0, wallPos, wallState) {
		t.Fatal("lever placement against a supported wall failed")
	}
	if !engine.SetBlockChecked(9, 64, 8, inventory.ItemAir) {
		t.Fatal("failed to remove wall support")
	}
	engine.removeUnsupportedLevers(world.BlockPos{X: 9, Y: 64, Z: 8})
	if got := engine.GetBlock(wallPos.X, wallPos.Y, wallPos.Z); got != inventory.ItemAir {
		t.Fatalf("lever remained after support removal: state=%d", got)
	}
	foundDrop := false
	for _, drop := range engine.GetItemDrops() {
		if drop.ItemID == inventory.ItemLever && drop.Count == 1 {
			foundDrop = true
		}
	}
	if !foundDrop {
		t.Fatal("unsupported lever did not drop its item")
	}
	unsupported := inventory.LeverPlacementState(-1, 0, 0, 0)
	if engine.PlaceBlock(0, world.BlockPos{X: 14, Y: 64, Z: 8}, unsupported) {
		t.Fatal("lever placement without an adjacent support succeeded")
	}
}

func TestLegacyLeverItemGetsDefaultBlockState(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.PlaceBlock(0, pos, inventory.ItemLever) {
		t.Fatal("legacy lever item placement failed")
	}
	face, facing, powered, ok := inventory.LeverStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
	if !ok || face != inventory.LeverFaceFloor || facing != 0 || powered {
		t.Fatalf("legacy lever default state=(%d,%d,%t,%t)", face, facing, powered, ok)
	}
}
