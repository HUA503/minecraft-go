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
	chunk.SetBlock(9, 65, 8, inventory.ItemStone)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	if !engine.PlaceBlock(0, world.BlockPos{X: 8, Y: 64, Z: 8}, inventory.ItemPointedDripstone) {
		t.Fatal("floor-supported pointed dripstone placement failed")
	}
	state := engine.GetBlock(8, 64, 8)
	if down, thickness, wet, ok := inventory.PointedDripstoneStateProperties(state); !ok || down || thickness != inventory.DripstoneTip || wet {
		t.Fatalf("floor placement state = (%t,%d,%t,%t)", down, thickness, wet, ok)
	}
	if !engine.PlaceBlock(0, world.BlockPos{X: 9, Y: 64, Z: 8}, inventory.ItemPointedDripstone) {
		t.Fatal("ceiling-supported pointed dripstone placement failed")
	}
	state = engine.GetBlock(9, 64, 8)
	if down, _, _, ok := inventory.PointedDripstoneStateProperties(state); !ok || !down {
		t.Fatalf("ceiling placement did not point down: state=%d valid=%v", state, ok)
	}
	if engine.PlaceBlock(0, world.BlockPos{X: 10, Y: 64, Z: 8}, inventory.ItemPointedDripstone) {
		t.Fatal("unsupported pointed dripstone placement succeeded")
	}
}
