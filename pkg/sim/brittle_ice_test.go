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

func TestBrittleIceCracksAndBreaksWhilePlayerStandsOnIt(t *testing.T) {
	engine := NewEngine()
	engine.Difficulty = 0
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemBrittleIce)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("brittle-ice", [16]byte{2}, Vec3{X: 8.5, Y: 64, Z: 8.5})
	player.ClientDriven = true
	player.OnGround = true

	for tick := int64(1); tick < brittleIceCrackStageTicks; tick++ {
		engine.Tick()
	}
	if got := engine.GetBlock(8, 63, 8); got != inventory.ItemBrittleIce {
		t.Fatalf("brittle ice changed before the first crack interval: %d", got)
	}
	for tick := int64(0); tick < brittleIceCrackStageTicks; tick++ {
		engine.Tick()
	}
	if got := engine.GetBlock(8, 63, 8); got != inventory.BrittleIceBlockState(1) {
		t.Fatalf("first crack state = %d, want %d", got, inventory.BrittleIceBlockState(1))
	}
	for stage := 2; stage <= inventory.BrittleIceMaxAge; stage++ {
		for tick := int64(0); tick < brittleIceCrackStageTicks; tick++ {
			engine.Tick()
		}
		if got := engine.GetBlock(8, 63, 8); got != inventory.BrittleIceBlockState(stage) {
			t.Fatalf("crack stage %d = %d, want %d", stage, got, inventory.BrittleIceBlockState(stage))
		}
	}
	for tick := int64(0); tick < brittleIceCrackStageTicks; tick++ {
		engine.Tick()
	}
	if got := engine.GetBlock(8, 63, 8); got != inventory.ItemAir {
		t.Fatalf("brittle ice after its final crack interval = %d, want air", got)
	}
	if len(engine.ItemDrops) != 0 {
		t.Fatalf("breaking brittle ice without Silk Touch created %d drops", len(engine.ItemDrops))
	}
}

func TestBlueIceConvertsAdjacentSourceAndFlowingWater(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 64, 8, inventory.FluidBlockState(false, 0))
	chunk.SetBlock(8, 64, 10, inventory.FluidBlockState(false, 3))
	engine.LoadChunk(world.ChunkPos{}, chunk)

	if !engine.SetBlockChecked(9, 64, 8, inventory.ItemBlueIce) {
		t.Fatal("failed to place blue ice beside source water")
	}
	if got := engine.GetBlock(8, 64, 8); !inventory.IsBrittleIce(got) {
		t.Fatalf("source water beside newly placed blue ice = %d, want brittle ice", got)
	}

	// Check both flowing water and a chunk-border neighbor when water arrives
	// after the blue ice is already present.
	neighborChunk := world.NewChunk(world.ChunkPos{X: 1})
	engine.LoadChunk(world.ChunkPos{X: 1}, neighborChunk)
	if !engine.SetBlockChecked(16, 64, 10, inventory.ItemBlueIce) {
		t.Fatal("failed to place blue ice at the neighboring chunk edge")
	}
	if !engine.SetBlockChecked(15, 64, 10, inventory.FluidBlockState(false, 7)) {
		t.Fatal("failed to set flowing water beside blue ice across a chunk edge")
	}
	if got := engine.GetBlock(15, 64, 10); !inventory.IsBrittleIce(got) {
		t.Fatalf("flowing water beside blue ice = %d, want brittle ice", got)
	}
	if got := engine.GetBlock(8, 64, 10); got != inventory.FluidBlockState(false, 3) {
		t.Fatalf("water separated from blue ice changed to %d", got)
	}
}

func TestWaterFlowTickConvertsWaterLoadedBesideBlueIce(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 64, 8, inventory.ItemBlueIce)
	chunk.SetBlock(9, 64, 8, inventory.FluidBlockState(false, 0))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	for tick := 0; tick < 5; tick++ {
		engine.Tick()
	}
	if got := engine.GetBlock(9, 64, 8); !inventory.IsBrittleIce(got) {
		t.Fatalf("loaded source water beside blue ice = %d, want brittle ice", got)
	}
}
