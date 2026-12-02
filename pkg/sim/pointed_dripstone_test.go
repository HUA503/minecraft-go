package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestPointedDripstonePlacementUsesFloorOrCeilingSupport(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	chunk.SetBlock(9, 66, 8, inventory.ItemStone)
	chunk.SetBlock(9, 65, 8, inventory.PointedDripstoneBlockState(true, inventory.DripstoneTip, false))
	chunk.SetBlock(11, 63, 8, inventory.ItemStone)
	chunk.SetBlock(11, 64, 8, inventory.FluidBlockState(false, 0))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	if !engine.PlaceBlock(0, world.BlockPos{X: 8, Y: 64, Z: 8}, inventory.ItemPointedDripstone) {
		t.Fatal("floor-supported pointed dripstone placement failed")
	}
	state := engine.GetBlock(8, 64, 8)
	if down, thickness, wet, ok := inventory.PointedDripstoneStateProperties(state); !ok || down || thickness != inventory.DripstoneTip || wet {
		t.Fatalf("floor placement state = (%t,%d,%t,%t)", down, thickness, wet, ok)
	}
	if !engine.PlaceBlock(0, world.BlockPos{X: 8, Y: 65, Z: 8}, inventory.ItemPointedDripstone) {
		t.Fatal("floor-growing pointed dripstone could not continue from an existing segment")
	}
	if down, thickness, _, ok := inventory.PointedDripstoneStateProperties(engine.GetBlock(8, 64, 8)); !ok || down || thickness != inventory.DripstoneBase {
		t.Fatalf("floor column anchor state = (%t,%d,%t), want upward base", down, thickness, ok)
	}
	if down, thickness, _, ok := inventory.PointedDripstoneStateProperties(engine.GetBlock(8, 65, 8)); !ok || down || thickness != inventory.DripstoneTip {
		t.Fatalf("floor column tip state = (%t,%d,%t), want upward tip", down, thickness, ok)
	}
	if !engine.PlaceBlock(0, world.BlockPos{X: 9, Y: 64, Z: 8}, inventory.ItemPointedDripstone) {
		t.Fatal("ceiling-supported pointed dripstone placement failed")
	}
	state = engine.GetBlock(9, 64, 8)
	if down, thickness, _, ok := inventory.PointedDripstoneStateProperties(state); !ok || !down || thickness != inventory.DripstoneTip {
		t.Fatalf("ceiling placement state = (%t,%d,%t), want downward tip", down, thickness, ok)
	}
	if engine.PlaceBlock(0, world.BlockPos{X: 10, Y: 64, Z: 8}, inventory.ItemPointedDripstone) {
		t.Fatal("unsupported pointed dripstone placement succeeded")
	}
	if !engine.PlaceBlock(0, world.BlockPos{X: 11, Y: 64, Z: 8}, inventory.ItemPointedDripstone) {
		t.Fatal("pointed dripstone could not replace water over solid support")
	}
	if _, _, waterlogged, ok := inventory.PointedDripstoneStateProperties(engine.GetBlock(11, 64, 8)); !ok || !waterlogged {
		t.Fatal("pointed dripstone placed in water did not retain waterlogged state")
	}
}

func TestBreakingPointedDripstoneSupportDropsWholeHangingRun(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 66, 8, inventory.ItemStone)
	chunk.SetBlock(8, 65, 8, inventory.PointedDripstoneBlockState(true, inventory.DripstoneBase, false))
	chunk.SetBlock(8, 64, 8, inventory.PointedDripstoneBlockState(true, inventory.DripstoneMiddle, true))
	chunk.SetBlock(8, 63, 8, inventory.PointedDripstoneBlockState(true, inventory.DripstoneTip, false))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	if _, harvested := engine.BreakBlockWithTool(0, world.BlockPos{X: 8, Y: 66, Z: 8}, inventory.ItemDiamondPickaxe); !harvested {
		t.Fatal("failed to mine the pointed-dripstone support")
	}
	for y := int32(63); y <= 65; y++ {
		block := engine.GetBlock(8, y, 8)
		if inventory.IsPointedDripstone(block) {
			t.Fatalf("unsupported pointed dripstone remains at y=%d (state=%d)", y, block)
		}
	}
	if !inventory.IsWaterBlock(engine.GetBlock(8, 64, 8)) {
		t.Fatal("waterlogged pointed-dripstone segment did not leave water when it fell")
	}
	engine.mu.Lock()
	dropped := 0
	for _, drop := range engine.ItemDrops {
		if drop != nil && drop.ItemID == inventory.ItemPointedDripstone {
			dropped += drop.Count
		}
	}
	engine.mu.Unlock()
	if dropped != 3 {
		t.Fatalf("support removal dropped %d pointed-dripstone items, want 3", dropped)
	}
}

func TestPointedDripstoneOpposingTipsMerge(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	chunk.SetBlock(8, 64, 8, inventory.PointedDripstoneBlockState(false, inventory.DripstoneTip, false))
	chunk.SetBlock(8, 65, 8, inventory.PointedDripstoneBlockState(true, inventory.DripstoneTip, true))
	chunk.SetBlock(8, 66, 8, inventory.ItemStone)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	engine.updatePointedDripstoneColumn(world.BlockPos{X: 8, Y: 64, Z: 8}, false)
	for _, y := range []int32{64, 65} {
		down, thickness, wet, ok := inventory.PointedDripstoneStateProperties(engine.GetBlock(8, y, 8))
		if !ok || thickness != inventory.DripstoneTipMerge || down != (y == 65) || wet != (y == 65) {
			t.Fatalf("merged tip at y=%d = (%t,%d,%t,%t)", y, down, thickness, wet, ok)
		}
	}
}
