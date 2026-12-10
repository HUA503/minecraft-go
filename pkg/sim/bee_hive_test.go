package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestBeeNestAndBeehivePlacementFacesPlayerAndKeepsState(t *testing.T) {
	for _, tc := range []struct {
		yaw    float32
		facing int
	}{
		{0, 0}, {90, 1}, {180, 2}, {-90, 3},
	} {
		engine := NewEngine()
		engine.LoadChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
		player := engine.AddPlayer("beekeeper", [16]byte{1}, Vec3{X: 2.5, Y: 64, Z: 2.5})
		player.GameMode = 1
		player.Yaw = tc.yaw
		pos := world.BlockPos{X: 8, Y: 64, Z: 8}
		if !engine.PlaceBlock(player.ID, pos, inventory.ItemBeehive) {
			t.Fatalf("placing beehive at yaw %v failed", tc.yaw)
		}
		want := inventory.BeeHiveBlockState(inventory.ItemBeehive, tc.facing, 0)
		if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != want {
			t.Errorf("yaw %v placed state=%d, want=%d", tc.yaw, got, want)
		}
	}

	engine := NewEngine()
	engine.LoadChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	player := engine.AddPlayer("beekeeper", [16]byte{2}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	player.GameMode = 1
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	want := inventory.BeeHiveBlockState(inventory.ItemBeeNest, 2, 4)
	if !engine.PlaceBlock(player.ID, pos, want) || engine.GetBlock(pos.X, pos.Y, pos.Z) != want {
		t.Fatalf("placing saved bee nest state failed: got=%d want=%d", engine.GetBlock(pos.X, pos.Y, pos.Z), want)
	}
}
