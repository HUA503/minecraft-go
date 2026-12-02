package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestGlowLichenMergesFacesAndDropsFacesWhenSupportBreaks(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	chunk.SetBlock(8, 64, 7, inventory.ItemStone)
	chunk.SetBlock(8, 64, 8, inventory.FluidBlockState(false, 0))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("lichen", [16]byte{1}, Vec3{X: 8.5, Y: 64, Z: 9.5})
	player.GameMode = 1
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	first := inventory.GlowLichenBlockState(inventory.LichenFaceUp, true)
	if !engine.PlaceBlock(player.ID, pos, first) {
		t.Fatal("failed to place lichen on top face of support")
	}
	second := inventory.GlowLichenBlockState(inventory.LichenFaceNorth, false)
	if !engine.PlaceBlock(player.ID, pos, second) {
		t.Fatal("failed to add lichen face to an existing waterlogged lichen")
	}
	faces, waterlogged, ok := inventory.GlowLichenStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
	if !ok || faces != inventory.LichenFaceUp|inventory.LichenFaceNorth || !waterlogged {
		t.Fatalf("merged lichen state=(%06b,%v,%v)", faces, waterlogged, ok)
	}
	engine.BreakBlockWithTool(player.ID, world.BlockPos{X: 8, Y: 63, Z: 8}, inventory.ItemAir)
	if engine.GetBlock(8, 63, 8) != inventory.ItemAir {
		t.Fatal("lower support was not removed")
	}
	faces, waterlogged, ok = inventory.GlowLichenStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
	if !ok || faces != inventory.LichenFaceNorth || !waterlogged {
		t.Fatalf("lichen state after lower support break=(%06b,%v,%v)", faces, waterlogged, ok)
	}
	engine.BreakBlockWithTool(player.ID, world.BlockPos{X: 8, Y: 64, Z: 7}, inventory.ItemAir)
	if engine.GetBlock(8, 64, 7) != inventory.ItemAir {
		t.Fatal("northern support was not removed")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.FluidBlockState(false, 0) {
		t.Fatalf("unsupported wet lichen state=%d, want source water", got)
	}
}

func TestGlowLichenRequiresSupportAndShearsDropItem(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 64, 8, inventory.ItemAir)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("lichen", [16]byte{2}, Vec3{X: 8.5, Y: 64, Z: 9.5})
	player.GameMode = 1
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	state := inventory.GlowLichenBlockState(inventory.LichenFaceUp, false)
	if engine.PlaceBlock(player.ID, pos, state) {
		t.Fatal("lichen placed without a solid block supporting its up face")
	}
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	if !engine.PlaceBlock(player.ID, pos, state) {
		t.Fatal("lichen placement on solid support failed")
	}
	if drop, _ := engine.BreakBlockWithTool(player.ID, pos, inventory.ItemShears); drop != inventory.ItemGlowLichen {
		t.Fatalf("shears break returned item=%d", drop)
	}
	lichenDrops := 0
	for _, item := range engine.ItemDrops {
		if item.ItemID == inventory.ItemGlowLichen {
			lichenDrops += item.Count
		}
	}
	if lichenDrops != 1 {
		t.Fatalf("shears yielded %d glow lichen, want 1", lichenDrops)
	}
}

func TestGlowLichenBreakBlockUsesSelectedShears(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("lichen", [16]byte{3}, Vec3{X: 8.5, Y: 64, Z: 9.5})
	player.GameMode = 1
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemShears, Count: 1}
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.PlaceBlock(player.ID, pos, inventory.GlowLichenBlockState(inventory.LichenFaceUp, false)) {
		t.Fatal("lichen placement on solid support failed")
	}
	if drop := engine.BreakBlock(player.ID, pos); drop != inventory.ItemGlowLichen {
		t.Fatalf("shears-selected break returned item=%d, want glow lichen", drop)
	}
}
