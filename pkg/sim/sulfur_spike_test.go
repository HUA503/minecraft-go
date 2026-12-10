package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSulfurSpikePlacementColumnAndUnsupportedDrop(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 67, 8, sulfurBlockID)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	for _, y := range []int32{66, 65} {
		if !engine.PlaceBlock(0, world.BlockPos{X: 8, Y: y, Z: 8}, inventory.ItemSulfurSpike) {
			t.Fatalf("could not place hanging sulfur spike at y=%d", y)
		}
	}
	for y, want := range map[int32]inventory.PointedDripstoneThickness{65: inventory.DripstoneTip, 66: inventory.DripstoneBase} {
		down, thickness, _, ok := inventory.SulfurSpikeStateProperties(engine.GetBlock(8, y, 8))
		if !ok || !down || thickness != want {
			t.Fatalf("spike y=%d state = (%t,%d,%t), want downward thickness %d", y, down, thickness, ok, want)
		}
	}
	if _, ok := engine.BreakBlockWithTool(0, world.BlockPos{X: 8, Y: 67, Z: 8}, inventory.ItemDiamondPickaxe); !ok {
		t.Fatal("failed to remove sulfur spike anchor")
	}
	for _, y := range []int32{65, 66} {
		if inventory.IsSulfurSpike(engine.GetBlock(8, y, 8)) {
			t.Fatalf("unsupported sulfur spike remained at y=%d", y)
		}
	}
	engine.mu.Lock()
	dropped := 0
	for _, drop := range engine.ItemDrops {
		if drop != nil && drop.ItemID == inventory.ItemSulfurSpike {
			dropped += drop.Count
		}
	}
	engine.mu.Unlock()
	if dropped != 2 {
		t.Fatalf("unsupported column dropped %d items, want 2", dropped)
	}
}

func TestSulfurSpikeRandomGrowthCapsAtThreeSegments(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 65, 8, sulfurBlockID)
	chunk.SetBlock(8, 64, 8, inventory.SulfurSpikeBlockState(true, inventory.DripstoneTip, false))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	for i := 0; i < 2; i++ {
		engine.randomTickState = seedForSulfurSpikeGrowth()
		engine.mu.Lock()
		state := engine.getBlockLocked(8, 64, 8)
		grew := engine.randomTickSulfurSpikeLocked(world.BlockPos{X: 8, Y: 64, Z: 8}, state)
		engine.mu.Unlock()
		if !grew {
			t.Fatalf("valid sulfur spike failed growth step %d", i+1)
		}
	}
	for y := int32(62); y <= 64; y++ {
		if !inventory.IsSulfurSpike(engine.GetBlock(8, y, 8)) {
			t.Fatalf("growth missing spike at y=%d", y)
		}
	}
	engine.randomTickState = seedForSulfurSpikeGrowth()
	engine.mu.Lock()
	grew := engine.randomTickSulfurSpikeLocked(world.BlockPos{X: 8, Y: 64, Z: 8}, engine.getBlockLocked(8, 64, 8))
	engine.mu.Unlock()
	if grew || inventory.IsSulfurSpike(engine.GetBlock(8, 61, 8)) {
		t.Fatal("sulfur spike grew past Java's three-segment maximum")
	}
}

func seedForSulfurSpikeGrowth() uint64 {
	engine := NewEngine()
	for seed := uint64(1); ; seed++ {
		engine.randomTickState = seed
		if engine.nextRandomTickValueLocked()%5625 < 64 {
			return seed
		}
	}
}
