package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSnowLayerStackingSupportAndShovelDrops(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("snow", [16]byte{1}, Vec3{X: 8.5, Y: 64, Z: 9.5})
	player.GameMode = 1
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	for layer := 1; layer <= 8; layer++ {
		if !engine.PlaceBlock(player.ID, pos, inventory.SnowLayerBlockState(1)) {
			t.Fatalf("failed to place layer %d", layer)
		}
		if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.SnowLayerBlockState(layer) {
			t.Fatalf("after placement %d state=%d", layer, got)
		}
	}
	if engine.PlaceBlock(player.ID, pos, inventory.SnowLayerBlockState(1)) {
		t.Fatal("placed more than eight layers")
	}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemStoneShovel, Count: 1}
	if got := engine.BreakBlock(player.ID, pos); got != inventory.ItemSnowball {
		t.Fatalf("shovel break item=%d, want snowball", got)
	}
	gotSnowballs := 0
	for _, stack := range player.Inventory.Slots {
		if stack.ItemID == inventory.ItemSnowball {
			gotSnowballs += stack.Count
		}
	}
	if got := gotSnowballs; got != 8 {
		t.Fatalf("snowballs=%d, want 8", got)
	}

	if !engine.PlaceBlock(player.ID, pos, inventory.SnowLayerBlockState(1)) {
		t.Fatal("failed to place supported snow layer after break")
	}
	engine.BreakBlockWithTool(player.ID, world.BlockPos{X: 8, Y: 63, Z: 8}, inventory.ItemAir)
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemAir {
		t.Fatalf("snow layer remained after support removal: %d", got)
	}
}
