package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestTurtleEggPlacementStacksOnSandAndRequiresSandSupport(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, 12) // Sand.
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("egg", [16]byte{1}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	player.GameMode = 1
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	for eggs := 1; eggs <= 4; eggs++ {
		if !engine.PlaceBlock(player.ID, pos, inventory.ItemTurtleEgg) {
			t.Fatalf("placing turtle egg %d failed", eggs)
		}
		gotEggs, hatch, ok := inventory.TurtleEggStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
		if !ok || gotEggs != eggs || hatch != 0 {
			t.Fatalf("placed eggs state=(%d,%d,%v), want (%d,0,true)", gotEggs, hatch, ok, eggs)
		}
	}
	if engine.PlaceBlock(player.ID, pos, inventory.ItemTurtleEgg) {
		t.Fatal("fifth turtle egg stacked into a block")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.TurtleEggBlockState(4, 0) {
		t.Fatalf("failed fifth placement changed block to %d", got)
	}

	other := world.BlockPos{X: 9, Y: 64, Z: 8}
	if !engine.SetBlockChecked(other.X, other.Y-1, other.Z, inventory.ItemStone) {
		t.Fatal("failed to set nonsand support block")
	}
	if !engine.PlaceBlock(player.ID, other, inventory.ItemTurtleEgg) {
		t.Fatal("failed to place turtle egg on a nonsand solid block")
	}
	unsupported := world.BlockPos{X: 10, Y: 64, Z: 8}
	if engine.PlaceBlock(player.ID, unsupported, inventory.ItemTurtleEgg) {
		t.Fatal("placed turtle egg without a supporting block")
	}
}
