package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLanternPlacementSupportsFloorCeilingAndWater(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	chunk.SetBlock(10, 65, 8, inventory.ItemStone)
	chunk.SetBlock(12, 63, 8, inventory.ItemStone)
	chunk.SetBlock(12, 64, 8, inventory.FluidBlockState(false, 0))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("lantern", [16]byte{1}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	player.GameMode = 1
	if !engine.PlaceBlock(player.ID, world.BlockPos{X: 8, Y: 64, Z: 8}, inventory.ItemLantern) {
		t.Fatal("floor lantern placement failed")
	}
	if state := engine.GetBlock(8, 64, 8); state != inventory.ItemLantern {
		t.Fatalf("floor lantern state = %d, want default state %d", state, inventory.ItemLantern)
	}
	if !engine.PlaceBlock(player.ID, world.BlockPos{X: 10, Y: 64, Z: 8}, inventory.ItemSoulLantern) {
		t.Fatal("hanging lantern placement failed")
	}
	if state := engine.GetBlock(10, 64, 8); state != inventory.LanternBlockState(inventory.ItemSoulLantern, true, false) {
		t.Fatalf("hanging lantern state = %d", state)
	}
	if !engine.PlaceBlock(player.ID, world.BlockPos{X: 12, Y: 64, Z: 8}, inventory.ItemCopperLantern) {
		t.Fatal("waterlogged lantern placement failed")
	}
	if state := engine.GetBlock(12, 64, 8); state != inventory.LanternBlockState(inventory.ItemCopperLantern, false, true) {
		t.Fatalf("waterlogged lantern state = %d", state)
	}
	if !IsSolidBlock(engine.GetBlock(8, 64, 8)) {
		t.Fatal("lantern model should collide with players")
	}
}

func TestLanternBreakRestoresWaterAndSupportLossDropsLantern(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	chunk.SetBlock(8, 64, 8, inventory.LanternBlockState(inventory.ItemCopperLantern, false, true))
	chunk.SetBlock(10, 65, 8, inventory.ItemStone)
	chunk.SetBlock(10, 64, 8, inventory.LanternBlockState(inventory.ItemSoulLantern, true, false))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("lantern", [16]byte{2}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	if _, harvested := engine.BreakBlockWithTool(player.ID, world.BlockPos{X: 8, Y: 64, Z: 8}, inventory.ItemStonePickaxe); !harvested {
		t.Fatal("failed to break waterlogged lantern")
	}
	if got := engine.GetBlock(8, 64, 8); got != inventory.FluidBlockState(false, 0) {
		t.Fatalf("broken waterlogged lantern left state %d, want source water", got)
	}
	if !engine.PlaceBlock(player.ID, world.BlockPos{X: 8, Y: 64, Z: 8}, inventory.ItemLantern) {
		t.Fatal("failed to replace lantern for support-loss test")
	}
	if _, harvested := engine.BreakBlockWithTool(player.ID, world.BlockPos{X: 8, Y: 63, Z: 8}, inventory.ItemWoodenPickaxe); !harvested {
		t.Fatal("failed to break lantern support")
	}
	if got := engine.GetBlock(8, 64, 8); got != inventory.FluidBlockState(false, 0) {
		t.Fatalf("unsupported lantern was not removed to source water: %d", got)
	}
	lanternDrops := 0
	for _, drop := range engine.ItemDrops {
		if drop.ItemID == inventory.ItemLantern {
			lanternDrops += drop.Count
		}
	}
	if lanternDrops != 1 {
		t.Fatalf("support break dropped %d lanterns, want 1", lanternDrops)
	}
	if _, harvested := engine.BreakBlockWithTool(player.ID, world.BlockPos{X: 10, Y: 65, Z: 8}, inventory.ItemWoodenPickaxe); !harvested {
		t.Fatal("failed to break hanging lantern support")
	}
	if got := engine.GetBlock(10, 64, 8); got != inventory.ItemAir {
		t.Fatalf("unsupported hanging lantern remained as block %d", got)
	}
	lanternDrops = 0
	for _, drop := range engine.ItemDrops {
		if drop.ItemID == inventory.ItemSoulLantern {
			lanternDrops += drop.Count
		}
	}
	if lanternDrops != 1 {
		t.Fatalf("hanging support break dropped %d soul lanterns, want 1", lanternDrops)
	}
}

func TestBreakingWaterloggedBarrelRestoresSourceWater(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	chunk.SetBlock(pos.X, pos.Y, pos.Z, inventory.BarrelBlockState(inventory.BarrelFacingNorth, false, true))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("barrel", [16]byte{3}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	if _, harvested := engine.BreakBlockWithTool(player.ID, pos, inventory.ItemWoodenPickaxe); !harvested {
		t.Fatal("failed to break waterlogged barrel")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.FluidBlockState(false, 0) {
		t.Fatalf("broken waterlogged barrel left state %d, want source water", got)
	}
}

func TestPlaceWaterloggedBarrelIntoSourceWater(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	chunk.SetBlock(pos.X, pos.Y, pos.Z, inventory.FluidBlockState(false, 0))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("barrel", [16]byte{4}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	player.GameMode = 1
	state := inventory.BarrelBlockState(inventory.BarrelFacingNorth, false, true)
	if !engine.PlaceBlock(player.ID, pos, state) {
		t.Fatal("failed to place barrel into source water")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != state {
		t.Fatalf("placed barrel state = %d, want waterlogged state %d", got, state)
	}
}
