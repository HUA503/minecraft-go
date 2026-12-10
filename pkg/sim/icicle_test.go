package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestIciclePlacementBuildsUpAndDownColumns(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	chunk.SetBlock(10, 67, 8, inventory.ItemStone)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	for _, pos := range []world.BlockPos{{X: 8, Y: 64, Z: 8}, {X: 8, Y: 65, Z: 8}} {
		if !engine.PlaceBlock(0, pos, inventory.ItemIcicle) {
			t.Fatalf("floor-supported placement failed at %+v", pos)
		}
	}
	for y, want := range map[int32]inventory.PointedDripstoneThickness{64: inventory.DripstoneBase, 65: inventory.DripstoneTip} {
		down, thickness, attached, ok := inventory.IcicleStateProperties(engine.GetBlock(8, y, 8))
		if !ok || down || thickness != want || attached != (y == 64) {
			t.Fatalf("floor column at y=%d = (%t,%d,%t,%t)", y, down, thickness, attached, ok)
		}
	}
	for _, pos := range []world.BlockPos{{X: 10, Y: 66, Z: 8}, {X: 10, Y: 65, Z: 8}} {
		if !engine.PlaceBlock(0, pos, inventory.ItemIcicle) {
			t.Fatalf("ceiling-supported placement failed at %+v", pos)
		}
	}
	for y, want := range map[int32]inventory.PointedDripstoneThickness{65: inventory.DripstoneTip, 66: inventory.DripstoneBase} {
		down, thickness, attached, ok := inventory.IcicleStateProperties(engine.GetBlock(10, y, 8))
		if !ok || !down || thickness != want || attached != (y == 66) {
			t.Fatalf("ceiling column at y=%d = (%t,%d,%t,%t)", y, down, thickness, attached, ok)
		}
	}
	if engine.PlaceBlock(0, world.BlockPos{X: 12, Y: 64, Z: 8}, inventory.ItemIcicle) {
		t.Fatal("unsupported icicle placement succeeded")
	}
}

func TestBreakingIcicleSupportDropsWholeColumn(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 66, 8, inventory.ItemStone)
	chunk.SetBlock(8, 65, 8, inventory.IcicleBlockState(true, inventory.DripstoneBase, true))
	chunk.SetBlock(8, 64, 8, inventory.IcicleBlockState(true, inventory.DripstoneTip, false))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	if _, harvested := engine.BreakBlockWithTool(0, world.BlockPos{X: 8, Y: 66, Z: 8}, inventory.ItemDiamondPickaxe); !harvested {
		t.Fatal("failed to mine the icicle support")
	}
	for y := int32(64); y <= 65; y++ {
		if inventory.IsIcicle(engine.GetBlock(8, y, 8)) {
			t.Fatalf("unsupported icicle remains at y=%d", y)
		}
	}
	engine.mu.Lock()
	dropped := 0
	for _, drop := range engine.ItemDrops {
		if drop != nil && drop.ItemID == inventory.ItemIcicle {
			dropped += drop.Count
		}
	}
	engine.mu.Unlock()
	if dropped != 2 {
		t.Fatalf("support removal dropped %d icicles, want 2", dropped)
	}
}

func TestIcicleRandomTickGrowsFromPackedIceToFourSegments(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 65, 8, inventory.ItemPackedIce)
	chunk.SetBlock(8, 64, 8, inventory.IcicleBlockState(true, inventory.DripstoneTip, false))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	engine.randomTickState = seedForIcicleGrowth()

	engine.mu.Lock()
	if !engine.randomTickIcicleLocked(world.BlockPos{X: 8, Y: 64, Z: 8}, engine.getBlockLocked(8, 64, 8)) {
		engine.mu.Unlock()
		t.Fatal("valid packed-ice icicle did not grow")
	}
	engine.mu.Unlock()
	if got := engine.GetBlock(8, 63, 8); !inventory.IsIcicle(got) {
		t.Fatalf("growth placed state %d below the tip, want icicle", got)
	}

	// Add two more natural growth steps and verify the Java max length of four.
	for i := 0; i < 2; i++ {
		engine.randomTickState = seedForIcicleGrowth()
		engine.mu.Lock()
		state := engine.getBlockLocked(8, 64, 8)
		grew := engine.randomTickIcicleLocked(world.BlockPos{X: 8, Y: 64, Z: 8}, state)
		engine.mu.Unlock()
		if !grew {
			t.Fatalf("growth step %d failed before reaching max length", i+2)
		}
	}
	engine.randomTickState = seedForIcicleGrowth()
	engine.mu.Lock()
	grew := engine.randomTickIcicleLocked(world.BlockPos{X: 8, Y: 64, Z: 8}, engine.getBlockLocked(8, 64, 8))
	engine.mu.Unlock()
	if grew || inventory.IsIcicle(engine.GetBlock(8, 60, 8)) {
		t.Fatal("icicle grew past the four-segment maximum")
	}
}

func TestIcicleMeltsBesideMagmaBelowRoot(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 65, 8, inventory.ItemPackedIce)
	chunk.SetBlock(8, 64, 8, inventory.IcicleBlockState(true, inventory.DripstoneBase, true))
	chunk.SetBlock(8, 63, 8, inventory.IcicleBlockState(true, inventory.DripstoneTip, false))
	chunk.SetBlock(8, 62, 8, 14207) // Java magma_block runtime ID
	engine.LoadChunk(world.ChunkPos{}, chunk)

	engine.mu.Lock()
	melted := engine.randomTickIcicleLocked(world.BlockPos{X: 8, Y: 63, Z: 8}, engine.getBlockLocked(8, 63, 8))
	engine.mu.Unlock()
	if !melted || inventory.IsIcicle(engine.GetBlock(8, 63, 8)) {
		t.Fatal("icicle tip directly above magma did not break")
	}
	if !inventory.IsIcicle(engine.GetBlock(8, 64, 8)) {
		t.Fatal("melting an unrooted segment incorrectly removed the rooted base")
	}
}

func seedForIcicleGrowth() uint64 {
	engine := NewEngine()
	for seed := uint64(1); ; seed++ {
		engine.randomTickState = seed
		if engine.nextRandomTickValueLocked()%1_000_000 < 11_378 {
			return seed
		}
	}
}
