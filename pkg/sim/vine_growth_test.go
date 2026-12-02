package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestVineRandomTickGrowsDownwardAndKeepsSupportChain(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	pos := world.BlockPos{X: 8, Y: 70, Z: 8}
	chunk.SetBlock(pos.X, pos.Y, pos.Z, inventory.VineBlockState(inventory.VineFaceNorth))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	engine.randomTickState = seedForVineGrowthRoll()

	engine.mu.Lock()
	grown := engine.randomTickVineLocked(pos)
	engine.mu.Unlock()
	if !grown {
		t.Fatal("vine did not grow on a successful growth roll")
	}
	child := engine.GetBlock(pos.X, pos.Y-1, pos.Z)
	if faces, ok := inventory.VineStateProperties(child); !ok || faces != inventory.VineFaceUp {
		t.Fatalf("new lower vine state=%d faces=%05b valid=%v", child, faces, ok)
	}
	engine.BreakBlockWithTool(0, pos, inventory.ItemAir)
	if got := engine.GetBlock(pos.X, pos.Y-1, pos.Z); got != inventory.ItemAir {
		t.Fatalf("hanging vine remained after its upper support was removed: %d", got)
	}
}

func TestVineGrowthStopsAtEightSegmentsAndDoesNotOverwriteBlocks(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	for y := int32(64); y < 72; y++ {
		state := inventory.VineBlockState(inventory.VineFaceUp)
		if y == 71 {
			state = inventory.VineBlockState(inventory.VineFaceNorth)
		}
		chunk.SetBlock(8, y, 8, state)
	}
	chunk.SetBlock(9, 69, 8, inventory.ItemStone)
	chunk.SetBlock(9, 70, 8, inventory.VineBlockState(inventory.VineFaceNorth))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	engine.randomTickState = seedForVineGrowthRoll()

	engine.mu.Lock()
	grown := engine.randomTickVineLocked(world.BlockPos{X: 8, Y: 71, Z: 8})
	engine.mu.Unlock()
	if grown || engine.GetBlock(8, 63, 8) != inventory.ItemAir {
		t.Fatal("eight-segment vine exceeded its growth cap")
	}
	engine.mu.Lock()
	blockedGrowth := engine.randomTickVineLocked(world.BlockPos{X: 9, Y: 70, Z: 8})
	engine.mu.Unlock()
	if blockedGrowth || engine.GetBlock(9, 69, 8) != inventory.ItemStone {
		t.Fatal("vine growth overwrote a non-air block")
	}
}

func seedForVineGrowthRoll() uint64 {
	for seed := uint64(1); ; seed++ {
		x := seed
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		if x%4 == 0 {
			return seed
		}
	}
}
