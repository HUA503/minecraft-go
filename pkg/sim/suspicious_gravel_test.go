package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSuspiciousGravelCanBePlacedAndDropsGravel(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("suspicious-gravel-test", [16]byte{}, Vec3{X: 16.5, Y: 64, Z: 16.5})
	pos := world.BlockPos{X: 0, Y: 64, Z: 0}
	if !engine.PlaceBlock(player.ID, pos, inventory.ItemSuspiciousGravel) {
		t.Fatal("failed to place suspicious gravel")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemSuspiciousGravel {
		t.Fatalf("placed block state=%d, want %d", got, inventory.ItemSuspiciousGravel)
	}
	if got := engine.BreakBlock(player.ID, pos); got != 13 {
		t.Fatalf("suspicious gravel break returned item %d, want gravel (13)", got)
	}
	found := false
	for _, stack := range player.Inventory.Slots {
		if stack.ItemID == 13 && stack.Count == 1 {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("breaking suspicious gravel did not add gravel to the player's inventory")
	}
}
