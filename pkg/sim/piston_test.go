package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestBreakingUnextendedPistonDropsMatchingVariant(t *testing.T) {
	for _, itemID := range []int32{inventory.ItemPiston, inventory.ItemStickyPiston} {
		engine := NewEngine()
		chunk := world.NewChunk(world.ChunkPos{})
		engine.LoadGeneratedChunk(chunk.Pos, chunk)
		player := engine.AddPlayer("piston-break-test", [16]byte{}, Vec3{X: 8, Y: 65, Z: 8})
		state := inventory.PistonBlockState(itemID, inventory.PistonFacingEast)
		engine.SetBlock(1, 65, 1, state)
		if got := engine.BreakBlock(player.ID, world.BlockPos{X: 1, Y: 65, Z: 1}); got != itemID {
			t.Errorf("breaking piston state %d dropped item %d, want %d", state, got, itemID)
		}
		found := false
		for _, stack := range player.Inventory.Slots {
			if stack.ItemID == itemID && stack.Count == 1 {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("breaking piston %d did not give the matching item", itemID)
		}
	}
}
