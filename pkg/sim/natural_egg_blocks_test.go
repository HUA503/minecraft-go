package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestFrogspawnPlacementRequiresWaterSupport(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 64, 8, inventory.FluidBlockState(false, 0))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("frogspawn", [16]byte{1}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemFrogspawn, Count: 2}
	pos := world.BlockPos{X: 8, Y: 65, Z: 8}
	if !engine.PlaceBlock(player.ID, pos, inventory.ItemFrogspawn) {
		t.Fatal("frogspawn did not place above water")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemFrogspawn {
		t.Fatalf("placed state=%d, want frogspawn", got)
	}
	if got := engine.GetBlock(pos.X, pos.Y-1, pos.Z); got != inventory.FluidBlockState(false, 0) {
		t.Fatalf("support water changed to %d", got)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("remaining frogspawn=%d, want 1", got)
	}

	unsupported := world.BlockPos{X: 9, Y: 65, Z: 8}
	if engine.PlaceBlock(player.ID, unsupported, inventory.ItemFrogspawn) {
		t.Fatal("frogspawn placed without water below")
	}
}

func TestSnifferEggPlacementRequiresSolidSupport(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	moss, ok := inventory.ExtendedBlockByName("minecraft:moss_block")
	if !ok {
		t.Fatal("moss block is not registered")
	}
	chunk.SetBlock(8, 63, 8, moss.RuntimeID)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("sniffer egg", [16]byte{2}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemSnifferEgg, Count: 2}
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.PlaceBlock(player.ID, pos, inventory.ItemSnifferEgg) {
		t.Fatal("sniffer egg did not place on a solid support")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemSnifferEgg {
		t.Fatalf("placed state=%d, want sniffer egg", got)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("remaining eggs=%d, want 1", got)
	}

	unsupported := world.BlockPos{X: 9, Y: 64, Z: 8}
	if engine.PlaceBlock(player.ID, unsupported, inventory.ItemSnifferEgg) {
		t.Fatal("sniffer egg placed without a supporting block")
	}
}
