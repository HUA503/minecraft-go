package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestGlowBerriesPlaceCaveVinesUnderCeiling(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{X: 0, Z: 0})
	chunk.SetBlock(8, 70, 8, inventory.ItemStone)
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	player := engine.AddPlayer("tester", [16]byte{}, Vec3{X: 8.5, Y: 68, Z: 8.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemGlowBerries, Count: 2}

	pos := world.BlockPos{X: 8, Y: 69, Z: 8}
	if !engine.PlaceBlock(player.ID, pos, inventory.ItemGlowBerries) {
		t.Fatal("glow berries did not place a cave vine under a solid ceiling")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.CaveVinesState(true, true) {
		t.Fatalf("placed state = %d, want berry-bearing cave vine tip", got)
	}
	if player.Inventory.Slots[0].Count != 1 {
		t.Fatalf("remaining berries = %d, want 1", player.Inventory.Slots[0].Count)
	}

	unsupported := world.BlockPos{X: 9, Y: 69, Z: 8}
	if engine.PlaceBlock(player.ID, unsupported, inventory.ItemGlowBerries) {
		t.Fatal("glow berries placed without a solid ceiling")
	}
}

func TestCaveVineTipGrowsDownAndBecomesPlant(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{X: 0, Z: 0})
	chunk.SetBlock(8, 70, 8, inventory.CaveVinesState(true, true))
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	engine.randomTickState = seedForVineGrowthRoll()
	if !engine.randomTickCaveVinesLocked(world.BlockPos{X: 8, Y: 70, Z: 8}) {
		t.Fatal("cave vine tip did not grow on a successful random tick")
	}
	if got := engine.GetBlock(8, 70, 8); got != inventory.CaveVinesState(false, true) {
		t.Fatalf("old tip state = %d, want berry-bearing plant", got)
	}
	if got := engine.GetBlock(8, 69, 8); !inventory.IsCaveVines(got) {
		t.Fatalf("new lower segment = %d, want cave vine tip", got)
	}
}

func TestCaveVineBerriesCanBeHarvestedAndReapplied(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{X: 0, Z: 0})
	pos := world.BlockPos{X: 8, Y: 70, Z: 8}
	chunk.SetBlock(pos.X, pos.Y, pos.Z, inventory.CaveVinesState(false, true))
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	player := engine.AddPlayer("tester", [16]byte{}, Vec3{X: 8.5, Y: 68, Z: 8.5})

	if !engine.HarvestCaveVineBerries(player.ID, pos) {
		t.Fatal("berry-bearing vine could not be harvested")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.CaveVinesState(false, false) {
		t.Fatalf("harvested vine state = %d, want unfruited plant", got)
	}
	if got := player.Inventory.Slots[0]; got.ItemID != inventory.ItemGlowBerries || got.Count != 1 {
		t.Fatalf("harvested inventory stack = %+v, want one glow berry", got)
	}
	if !engine.ApplyGlowBerriesToCaveVine(player.ID, pos) {
		t.Fatal("glow berry could not be applied to an unfruited vine")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.CaveVinesState(false, true) {
		t.Fatalf("refruited vine state = %d, want berry-bearing plant", got)
	}
}

func TestBreakingCaveVinesDropsOnlyAttachedBerries(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{X: 0, Z: 0})
	plain := world.BlockPos{X: 7, Y: 70, Z: 8}
	fruiting := world.BlockPos{X: 9, Y: 70, Z: 8}
	chunk.SetBlock(plain.X, plain.Y, plain.Z, inventory.CaveVinesState(false, false))
	chunk.SetBlock(fruiting.X, fruiting.Y, fruiting.Z, inventory.CaveVinesState(false, true))
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	player := engine.AddPlayer("tester", [16]byte{}, Vec3{X: 8.5, Y: 68, Z: 8.5})

	engine.BreakBlock(player.ID, plain)
	if got := player.Inventory.Slots[0]; !got.IsEmpty() {
		t.Fatalf("unfruited vine drop = %+v, want no item", got)
	}
	engine.BreakBlock(player.ID, fruiting)
	if got := player.Inventory.Slots[0]; got.ItemID != inventory.ItemGlowBerries || got.Count != 1 {
		t.Fatalf("fruiting vine drop = %+v, want one glow berry", got)
	}
}

func TestBreakingCaveVineCeilingClearsUnsupportedStalk(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{X: 0, Z: 0})
	chunk.SetBlock(8, 70, 8, inventory.ItemStone)
	chunk.SetBlock(8, 69, 8, inventory.CaveVinesState(true, false))
	chunk.SetBlock(8, 68, 8, inventory.CaveVinesState(false, true))
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	player := engine.AddPlayer("tester", [16]byte{}, Vec3{X: 8.5, Y: 66, Z: 8.5})

	engine.BreakBlock(player.ID, world.BlockPos{X: 8, Y: 70, Z: 8})
	for _, y := range []int32{69, 68} {
		if got := engine.GetBlock(8, y, 8); got != inventory.ItemAir {
			t.Errorf("unsupported vine at y=%d remains as state %d", y, got)
		}
	}
}
