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
