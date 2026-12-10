package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestChorusFlowerRandomTickGrowsInEndAndStopsAtAgeFive(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, 121)
	engine.LoadChunkInDimension(2, world.ChunkPos{}, chunk)
	engine.SwitchDimension(2)
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	engine.SetBlock(pos.X, pos.Y-1, pos.Z, inventory.ItemChorusPlant)
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.ChorusFlowerBlockState(2))
	engine.mu.Lock()
	for seed := uint64(1); seed < 10000 && engine.getBlockLocked(pos.X, pos.Y+1, pos.Z) == inventory.ItemAir; seed++ {
		engine.randomTickState = seed
		engine.randomTickChorusFlowerLocked(pos, engine.getBlockLocked(pos.X, pos.Y, pos.Z))
	}
	engine.mu.Unlock()
	if engine.GetBlock(pos.X, pos.Y, pos.Z) != inventory.ItemChorusPlant {
		t.Fatal("flower did not become a plant segment")
	}
	age, ok := inventory.ChorusFlowerAge(engine.GetBlock(pos.X, pos.Y+1, pos.Z))
	if !ok || age != 3 {
		t.Fatalf("new flower age=%d valid=%v", age, ok)
	}
	engine.SetBlock(pos.X, pos.Y+1, pos.Z, inventory.ChorusFlowerBlockState(5))
	engine.mu.Lock()
	engine.randomTickState = 1
	grew := engine.randomTickChorusFlowerLocked(world.BlockPos{X: pos.X, Y: pos.Y + 1, Z: pos.Z}, inventory.ChorusFlowerBlockState(5))
	engine.mu.Unlock()
	if grew {
		t.Fatal("age-five flower grew")
	}
}

func TestChorusFlowerRandomTickRequiresEndDimensionAndPlantSupport(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	chunk.SetBlock(pos.X, pos.Y-1, pos.Z, inventory.ItemChorusPlant)
	chunk.SetBlock(pos.X, pos.Y, pos.Z, inventory.ChorusFlowerBlockState(0))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	engine.mu.Lock()
	grewOutsideEnd := engine.randomTickChorusFlowerLocked(pos, inventory.ChorusFlowerBlockState(0))
	engine.mu.Unlock()
	if grewOutsideEnd {
		t.Fatal("flower grew outside End")
	}
	engine.SwitchDimension(2)
	engine.SetBlock(pos.X, pos.Y-1, pos.Z, inventory.ItemAir)
	engine.mu.Lock()
	grewUnsupported := engine.randomTickChorusFlowerLocked(pos, inventory.ChorusFlowerBlockState(0))
	engine.mu.Unlock()
	if grewUnsupported {
		t.Fatal("unsupported flower grew")
	}
}
