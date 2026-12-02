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

func TestBreakingBambooRemovesAndDropsSegmentsAbove(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	for y := int32(64); y < 68; y++ {
		chunk.SetBlock(8, y, 8, inventory.ItemBamboo)
	}
	engine.LoadChunk(world.ChunkPos{}, chunk)
	if drop, ok := engine.BreakBlockWithTool(0, world.BlockPos{X: 8, Y: 65, Z: 8}, inventory.ItemAir); !ok || drop != inventory.ItemBamboo {
		t.Fatalf("breaking bamboo returned drop=%d harvested=%v", drop, ok)
	}
	if engine.GetBlock(8, 64, 8) != inventory.ItemBamboo || engine.GetBlock(8, 65, 8) != inventory.ItemAir ||
		engine.GetBlock(8, 66, 8) != inventory.ItemAir || engine.GetBlock(8, 67, 8) != inventory.ItemAir {
		t.Fatal("breaking bamboo did not remove the hit segment and connected upper stalk")
	}
	engine.mu.Lock()
	dropCount := 0
	for _, drop := range engine.ItemDrops {
		if drop.ItemID == inventory.ItemBamboo {
			dropCount += drop.Count
		}
	}
	engine.mu.Unlock()
	if dropCount != 3 {
		t.Fatalf("bamboo drops=%d, want the broken segment and two upper segments", dropCount)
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
