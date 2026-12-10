package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSculkBlockPlacementAndBreakPath(t *testing.T) {
	engine := NewEngine()
	engine.LoadChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	player := engine.AddPlayer("sculk", [16]byte{1}, Vec3{X: 8.5, Y: 64, Z: 10.5})
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemSculk, Count: 1}
	position := world.BlockPos{X: 8, Y: 64, Z: 8}

	if !engine.PlaceBlock(player.ID, position, inventory.ItemSculk) {
		t.Fatal("failed to place sculk block")
	}
	if got := engine.GetBlock(position.X, position.Y, position.Z); got != inventory.ItemSculk {
		t.Fatalf("placed block state = %d, want sculk %d", got, inventory.ItemSculk)
	}
	if got := player.Inventory.Slots[player.Inventory.SelectedHotbar].Count; got != 0 {
		t.Fatalf("sculk placement left %d items, want 0", got)
	}
	if dropped, ok := engine.BreakBlockWithTool(player.ID, position, inventory.ItemDiamondHoe); !ok || dropped != inventory.ItemAir {
		t.Fatalf("unenchanted sculk break=(%d,%v), want no item drop", dropped, ok)
	}
	if got := engine.GetBlock(position.X, position.Y, position.Z); got != inventory.ItemAir {
		t.Fatalf("broken sculk block state = %d, want air", got)
	}
	if len(engine.ItemDrops) != 0 {
		t.Fatalf("unenchanted sculk break created %d item drops, want none", len(engine.ItemDrops))
	}
}
