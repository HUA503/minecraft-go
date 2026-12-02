package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestEndRodPlacementCollisionAndDropPreserveFacing(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("end rod", [16]byte{1}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	player.GameMode = 1
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	state, _ := inventory.EndRodBlockState(4)
	if !engine.PlaceBlock(player.ID, pos, state) {
		t.Fatal("failed to place west-facing end rod")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != state {
		t.Fatalf("placed end rod state=%d, want=%d", got, state)
	}
	if boxes := BlockCollisionAABBs(state, pos.X, pos.Y, pos.Z); len(boxes) != 2 {
		t.Fatalf("end rod collision boxes=%d, want shaft and cap", len(boxes))
	}
	if drop, harvested := engine.BreakBlockWithTool(player.ID, pos, inventory.ItemAir); !harvested || drop != inventory.ItemEndRod {
		t.Fatalf("breaking end rod returned item=%d harvested=%v", drop, harvested)
	}
}
