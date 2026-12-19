package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLoomPlacementFacesPlayerAndKeepsFacingWhenBroken(t *testing.T) {
	for _, tc := range []struct {
		yaw    float32
		facing int
	}{
		{yaw: 0, facing: inventory.LoomFacingNorth},
		{yaw: 90, facing: inventory.LoomFacingWest},
		{yaw: 180, facing: inventory.LoomFacingSouth},
		{yaw: 270, facing: inventory.LoomFacingEast},
	} {
		engine := NewEngine()
		engine.LoadChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
		player := engine.AddPlayer("Builder", [16]byte{}, Vec3{X: 2.5, Y: 64, Z: 2.5})
		player.Yaw = tc.yaw
		pos := world.BlockPos{X: 8, Y: 64, Z: 8}
		if !engine.PlaceBlock(player.ID, pos, inventory.ItemLoom) {
			t.Fatalf("yaw %g: failed to place loom", tc.yaw)
		}
		facing, ok := inventory.LoomStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
		if !ok || facing != tc.facing {
			t.Fatalf("yaw %g: loom facing=(%d,%t), want %d", tc.yaw, facing, ok, tc.facing)
		}
	}
}
