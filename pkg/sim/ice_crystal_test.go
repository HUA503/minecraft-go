package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestIceCrystalPlacementRequiresFaceSupportAndSupportLossDropsIt(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	support := world.BlockPos{X: 8, Y: 63, Z: 8}
	chunk.SetBlock(support.X, support.Y, support.Z, inventory.ItemStone)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("ice-crystal-test", [16]byte{}, Vec3{})

	state, _ := inventory.IceCrystalPlacementState(0, 1, 0)
	crystalPos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.PlaceBlock(0, crystalPos, state) {
		t.Fatal("ice crystal failed to attach to a solid top face")
	}
	if got := engine.GetBlock(crystalPos.X, crystalPos.Y, crystalPos.Z); got != state {
		t.Fatalf("placed crystal state = %d, want %d", got, state)
	}
	unsupported, _ := inventory.IceCrystalPlacementState(1, 0, 0)
	if engine.PlaceBlock(0, world.BlockPos{X: 12, Y: 64, Z: 8}, unsupported) {
		t.Fatal("ice crystal attached without a solid support")
	}
	if dropped := engine.BreakBlock(player.ID, support); dropped != inventory.ItemCobblestone {
		t.Fatalf("breaking crystal support dropped item %d, want cobblestone", dropped)
	}
	if got := engine.GetBlock(crystalPos.X, crystalPos.Y, crystalPos.Z); got != 0 {
		t.Fatalf("unsupported crystal remains as block state %d", got)
	}
	foundItem := false
	for _, stack := range player.Inventory.Slots {
		if stack.ItemID == inventory.ItemIceCrystal && stack.Count == 1 {
			foundItem = true
			break
		}
	}
	if !foundItem {
		t.Fatal("breaking crystal support did not return the unsupported ice crystal")
	}
}
