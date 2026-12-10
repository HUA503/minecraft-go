package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestBrittleIceDoesNotDropWithoutSilkTouchSupport(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("brittle-ice", [16]byte{1}, Vec3{X: 8.5, Y: 64, Z: 10.5})
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.PlaceBlock(player.ID, pos, inventory.ItemBrittleIce) {
		t.Fatal("failed to place brittle ice")
	}
	if dropped, _ := engine.BreakBlockWithTool(player.ID, pos, inventory.ItemDiamondPickaxe); dropped != inventory.ItemAir {
		t.Fatalf("brittle ice without modeled Silk Touch dropped %d, want no item", dropped)
	}
	for _, drop := range engine.ItemDrops {
		if drop.ItemID == inventory.ItemBrittleIce {
			t.Fatal("brittle ice without modeled Silk Touch created an item entity")
		}
	}
}
