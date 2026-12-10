package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSculkVeinPlacementMergesFacesPreservesWaterAndLosesUnsupportedFaces(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	chunk.SetBlock(8, 64, 7, inventory.ItemStone)
	chunk.SetBlock(8, 64, 8, inventory.FluidBlockState(false, 0))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("sculk-vein", [16]byte{1}, Vec3{X: 8.5, Y: 64, Z: 10.5})
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemSculkVein, Count: 2}
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}

	first := inventory.SculkVeinBlockState(inventory.LichenFaceUp, false)
	if !engine.PlaceBlock(player.ID, pos, first) {
		t.Fatal("failed to place sculk vein on the top face of its support")
	}
	second := inventory.SculkVeinBlockState(inventory.LichenFaceNorth, false)
	if !engine.PlaceBlock(player.ID, pos, second) {
		t.Fatal("failed to attach a second sculk vein face")
	}
	faces, waterlogged, ok := inventory.SculkVeinStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
	if !ok || faces != inventory.LichenFaceUp|inventory.LichenFaceNorth || !waterlogged {
		t.Fatalf("merged sculk vein state=(%06b,%v,%v)", faces, waterlogged, ok)
	}
	if got := player.Inventory.Slots[player.Inventory.SelectedHotbar].Count; got != 0 {
		t.Fatalf("placing two faces consumed %d sculk vein items, want 2", 2-got)
	}

	engine.BreakBlockWithTool(player.ID, world.BlockPos{X: 8, Y: 63, Z: 8}, inventory.ItemAir)
	faces, waterlogged, ok = inventory.SculkVeinStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
	if !ok || faces != inventory.LichenFaceNorth || !waterlogged {
		t.Fatalf("sculk vein state after bottom support break=(%06b,%v,%v)", faces, waterlogged, ok)
	}
	engine.BreakBlockWithTool(player.ID, world.BlockPos{X: 8, Y: 64, Z: 7}, inventory.ItemAir)
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.FluidBlockState(false, 0) {
		t.Fatalf("unsupported waterlogged sculk vein state=%d, want source water", got)
	}
}

func TestSculkVeinDropsNothingWithoutSilkTouchSupport(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("sculk-vein", [16]byte{2}, Vec3{X: 8.5, Y: 64, Z: 10.5})
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.PlaceBlock(player.ID, pos, inventory.SculkVeinBlockState(inventory.LichenFaceUp, false)) {
		t.Fatal("failed to place sculk vein")
	}
	if dropped, _ := engine.BreakBlockWithTool(player.ID, pos, inventory.ItemDiamondPickaxe); dropped != inventory.ItemAir {
		t.Fatalf("sculk vein without modeled Silk Touch dropped %d, want no item", dropped)
	}
	for _, drop := range engine.ItemDrops {
		if drop.ItemID == inventory.ItemSculkVein {
			t.Fatal("sculk vein without modeled Silk Touch created an item entity")
		}
	}
}
