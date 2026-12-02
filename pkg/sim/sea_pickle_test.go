package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSeaPicklePlacementStacksAndPreservesWater(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, 14209) // Coral block.
	chunk.SetBlock(8, 64, 8, inventory.FluidBlockState(false, 0))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("pickle", [16]byte{1}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	player.GameMode = 1
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	for count := 1; count <= 4; count++ {
		if !engine.PlaceBlock(player.ID, pos, inventory.ItemSeaPickle) {
			t.Fatalf("sea pickle placement %d failed", count)
		}
		gotCount, waterlogged, ok := inventory.SeaPickleStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
		if !ok || gotCount != count || !waterlogged {
			t.Fatalf("placed sea pickle state = (%d,%v,%v), want (%d,true,true)", gotCount, waterlogged, ok, count)
		}
	}
	if engine.PlaceBlock(player.ID, pos, inventory.ItemSeaPickle) {
		t.Fatal("fifth pickle stacked into a four-pickle block")
	}
	if drop, harvested := engine.BreakBlockWithTool(player.ID, pos, inventory.ItemAir); !harvested || drop != inventory.ItemSeaPickle {
		t.Fatalf("breaking sea pickles returned item %d harvested=%v", drop, harvested)
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.FluidBlockState(false, 0) {
		t.Fatalf("breaking waterlogged sea pickle left state %d, want source water", got)
	}
	dropCount := 0
	for _, item := range engine.ItemDrops {
		if item.ItemID == inventory.ItemSeaPickle {
			dropCount += item.Count
		}
	}
	if dropCount != 4 {
		t.Fatalf("breaking four-pickle block dropped %d pickles, want 4", dropCount)
	}
}

func TestSeaPickleRequiresUnderwaterCoralSupport(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, 14209)
	chunk.SetBlock(8, 64, 8, inventory.ItemAir)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("pickle", [16]byte{2}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	player.GameMode = 1
	if engine.PlaceBlock(player.ID, world.BlockPos{X: 8, Y: 64, Z: 8}, inventory.ItemSeaPickle) {
		t.Fatal("sea pickle placed in air instead of water")
	}
}

func TestBreakingCoralSupportRemovesSeaPicklesAndRestoresWater(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, 14209)
	chunk.SetBlock(8, 64, 8, inventory.SeaPickleBlockState(3, true))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("pickle", [16]byte{3}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	if _, harvested := engine.BreakBlockWithTool(player.ID, world.BlockPos{X: 8, Y: 63, Z: 8}, inventory.ItemAir); !harvested {
		t.Fatal("failed to break coral support")
	}
	if got := engine.GetBlock(8, 64, 8); got != inventory.FluidBlockState(false, 0) {
		t.Fatalf("unsupported waterlogged pickle state = %d, want source water", got)
	}
	dropCount := 0
	for _, item := range engine.ItemDrops {
		if item.ItemID == inventory.ItemSeaPickle {
			dropCount += item.Count
		}
	}
	if dropCount != 3 {
		t.Fatalf("breaking support dropped %d sea pickles, want 3", dropCount)
	}
}

func TestBoneMealGrowsSeaPickleAndConsumesOnlyOnSuccess(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, 14209)
	chunk.SetBlock(8, 64, 8, inventory.SeaPickleBlockState(1, true))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("pickle", [16]byte{4}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBoneMeal, Count: 2}
	positions, ok := engine.UseBoneMealOnSeaPickle(player.ID, world.BlockPos{X: 8, Y: 64, Z: 8})
	if !ok || len(positions) != 1 {
		t.Fatal("bone meal failed to grow a supported sea pickle")
	}
	if count, waterlogged, valid := inventory.SeaPickleStateProperties(engine.GetBlock(8, 64, 8)); !valid || count != 2 || !waterlogged {
		t.Fatalf("bone meal result state = (%d,%v,%v), want (2,true,true)", count, waterlogged, valid)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("bone meal count = %d, want 1", got)
	}
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemStick, Count: 1}
	if _, ok := engine.UseBoneMealOnSeaPickle(player.ID, world.BlockPos{X: 8, Y: 64, Z: 8}); ok {
		t.Fatal("non-bone-meal item grew a sea pickle")
	}
}

func TestBoneMealCreatesSeaPickleOnCoral(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, 14209)
	chunk.SetBlock(8, 64, 8, inventory.FluidBlockState(false, 0))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("pickle", [16]byte{5}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBoneMeal, Count: 1}
	positions, ok := engine.UseBoneMealOnSeaPickle(player.ID, world.BlockPos{X: 8, Y: 63, Z: 8})
	if !ok || len(positions) != 1 || positions[0] != (world.BlockPos{X: 8, Y: 64, Z: 8}) {
		t.Fatalf("bone meal placement positions=%v ok=%v", positions, ok)
	}
	if count, waterlogged, valid := inventory.SeaPickleStateProperties(engine.GetBlock(8, 64, 8)); !valid || count != 1 || !waterlogged {
		t.Fatalf("created sea pickle state = (%d,%v,%v)", count, waterlogged, valid)
	}
	if player.Inventory.Slots[0].Count != 0 {
		t.Fatal("successful bone meal use did not consume one item")
	}
}

func TestBoneMealSpreadsFromFullSeaPickleToNearbyCoral(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, 14209)
	chunk.SetBlock(8, 64, 8, inventory.SeaPickleBlockState(4, true))
	chunk.SetBlock(9, 63, 8, 14209)
	chunk.SetBlock(9, 64, 8, inventory.FluidBlockState(false, 0))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("pickle", [16]byte{6}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBoneMeal, Count: 1}
	positions, ok := engine.UseBoneMealOnSeaPickle(player.ID, world.BlockPos{X: 8, Y: 64, Z: 8})
	want := world.BlockPos{X: 9, Y: 64, Z: 8}
	if !ok || len(positions) != 1 || positions[0] != want {
		t.Fatalf("bone meal spread positions=%v ok=%v, want %v", positions, ok, want)
	}
	if count, waterlogged, valid := inventory.SeaPickleStateProperties(engine.GetBlock(want.X, want.Y, want.Z)); !valid || count != 1 || !waterlogged {
		t.Fatalf("spread sea pickle state = (%d,%v,%v)", count, waterlogged, valid)
	}
}
