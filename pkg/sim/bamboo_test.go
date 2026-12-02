package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestBambooPlacementGrowthAndCap(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemDirt)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.PlaceBlock(0, pos, inventory.ItemBamboo) {
		t.Fatal("bamboo placement on dirt failed")
	}
	if engine.PlaceBlock(0, world.BlockPos{X: 9, Y: 64, Z: 8}, inventory.ItemBamboo) {
		t.Fatal("bamboo placement on stone/air support unexpectedly succeeded")
	}
	engine.randomTickState = seedForBambooGrowthRoll()
	engine.mu.Lock()
	grown := engine.randomTickBambooLocked(pos)
	engine.mu.Unlock()
	if !grown || engine.GetBlock(8, 65, 8) != inventory.ItemBamboo {
		t.Fatal("bamboo did not grow one segment on successful random tick")
	}
	for y := int32(66); y < 80; y++ {
		if !engine.SetBlockChecked(8, y, 8, inventory.ItemBamboo) {
			t.Fatalf("set bamboo segment y=%d", y)
		}
	}
	engine.randomTickState = seedForBambooGrowthRoll()
	engine.mu.Lock()
	grown = engine.randomTickBambooLocked(world.BlockPos{X: 8, Y: 79, Z: 8})
	engine.mu.Unlock()
	if grown || engine.GetBlock(8, 80, 8) != inventory.ItemAir {
		t.Fatal("bamboo exceeded 16 segment growth cap")
	}
}

func seedForBambooGrowthRoll() uint64 {
	for seed := uint64(1); ; seed++ {
		x := seed
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		if x%3 == 0 {
			return seed
		}
	}
}
