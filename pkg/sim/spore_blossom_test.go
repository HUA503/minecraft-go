package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSporeBlossomHangsFromCeilingAndDropsWhenSupportBreaks(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("spore-blossom", [16]byte{}, Vec3{X: 8.5, Y: 64, Z: 8.5})
	if player == nil {
		t.Fatal("failed to create player")
	}
	pos := world.BlockPos{X: 0, Y: 64, Z: 0}
	if engine.PlaceBlock(player.ID, pos, inventory.ItemSporeBlossom) {
		t.Fatal("spore blossom placed without a solid block above")
	}
	engine.SetBlock(pos.X, pos.Y+1, pos.Z, inventory.ItemStone)
	if !engine.PlaceBlock(player.ID, pos, inventory.ItemSporeBlossom) {
		t.Fatal("spore blossom failed to attach under a solid ceiling block")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemSporeBlossom {
		t.Fatalf("placed spore blossom state = %d, want %d", got, inventory.ItemSporeBlossom)
	}
	engine.BreakBlock(player.ID, world.BlockPos{X: pos.X, Y: pos.Y + 1, Z: pos.Z})
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != 0 {
		t.Fatalf("spore blossom remained after ceiling was broken: block ID %d", got)
	}
	count := 0
	for _, stack := range player.Inventory.Slots {
		if stack.ItemID == inventory.ItemSporeBlossom {
			count += stack.Count
		}
	}
	if count != 1 {
		t.Fatalf("breaking ceiling returned %d spore blossoms, want one", count)
	}
}
