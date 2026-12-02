package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLoadedFluidSchedulesSpreadAndPersistsLevels(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	for x := int32(7); x <= 10; x++ {
		chunk.SetBlock(x, 63, 8, inventory.ItemStone)
	}
	chunk.SetBlock(8, 64, 8, inventory.FluidBlockState(false, 0))
	engine.LoadChunk(world.ChunkPos{}, chunk)

	for range 4 {
		engine.Tick()
	}
	if got := engine.GetBlock(9, 64, 8); got != inventory.ItemAir {
		t.Fatalf("fluid spread before five-tick delay: adjacent block = %d", got)
	}
	engine.Tick()
	if got := engine.GetBlock(9, 64, 8); got != inventory.FluidBlockState(false, 1) {
		t.Fatalf("first scheduled water flow level = %d, want level 1", got)
	}
	for range 5 {
		engine.Tick()
	}
	if got := engine.GetBlock(10, 64, 8); got != inventory.FluidBlockState(false, 2) {
		t.Fatalf("second scheduled water flow level = %d, want level 2", got)
	}
}
