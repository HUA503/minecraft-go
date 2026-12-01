package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestTrialSpawnerAndCreakingHeartArePlaceableInertBlocks(t *testing.T) {
	for _, block := range []struct {
		id   int32
		name string
	}{
		{inventory.ItemTrialSpawner, "trial spawner"},
		{inventory.ItemCreakingHeart, "creaking heart"},
	} {
		t.Run(block.name, func(t *testing.T) {
			e := NewEngine()
			player := e.AddPlayer("builder", [16]byte{}, Vec3{X: 8, Y: 65, Z: 8})
			pos := world.BlockPos{X: 12, Y: 64, Z: 12}
			if !e.PlaceBlock(player.ID, pos, block.id) {
				t.Fatalf("PlaceBlock rejected %s", block.name)
			}
			if got := e.GetBlock(pos.X, pos.Y, pos.Z); got != block.id {
				t.Fatalf("placed state=%d, want %d", got, block.id)
			}
			if got := e.BreakBlock(player.ID, pos); got != 0 {
				t.Fatalf("inert %s unexpectedly dropped item %d", block.name, got)
			}
			if got := e.GetBlock(pos.X, pos.Y, pos.Z); got != 0 {
				t.Fatalf("broken state=%d, want air", got)
			}
			if drops := e.GetItemDrops(); len(drops) != 0 {
				t.Fatalf("inert %s produced unsupported drops: %+v", block.name, drops)
			}
		})
	}
}
