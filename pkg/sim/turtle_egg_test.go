package sim

import (
	"math"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestTurtleEggPlacementStacksOnAnySolidSupport(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, 12) // Sand.
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("egg", [16]byte{1}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	player.GameMode = 1
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	for eggs := 1; eggs <= 4; eggs++ {
		if !engine.PlaceBlock(player.ID, pos, inventory.ItemTurtleEgg) {
			t.Fatalf("placing turtle egg %d failed", eggs)
		}
		gotEggs, hatch, ok := inventory.TurtleEggStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
		if !ok || gotEggs != eggs || hatch != 0 {
			t.Fatalf("placed eggs state=(%d,%d,%v), want (%d,0,true)", gotEggs, hatch, ok, eggs)
		}
	}
	if engine.PlaceBlock(player.ID, pos, inventory.ItemTurtleEgg) {
		t.Fatal("fifth turtle egg stacked into a block")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.TurtleEggBlockState(4, 0) {
		t.Fatalf("failed fifth placement changed block to %d", got)
	}

	other := world.BlockPos{X: 9, Y: 64, Z: 8}
	if !engine.SetBlockChecked(other.X, other.Y-1, other.Z, inventory.ItemStone) {
		t.Fatal("failed to set nonsand support block")
	}
	if !engine.PlaceBlock(player.ID, other, inventory.ItemTurtleEgg) {
		t.Fatal("failed to place turtle egg on a nonsand solid block")
	}
	unsupported := world.BlockPos{X: 10, Y: 64, Z: 8}
	if engine.PlaceBlock(player.ID, unsupported, inventory.ItemTurtleEgg) {
		t.Fatal("placed turtle egg without a supporting block")
	}
}

func TestTurtleEggCrackStagesNeedSandAndUseJavaDefaultChance(t *testing.T) {
	suspiciousSand, ok := inventory.ExtendedBlockByName("minecraft:suspicious_sand")
	if !ok {
		t.Fatal("suspicious sand is not registered")
	}
	redSand, ok := inventory.ExtendedBlockByName("minecraft:red_sand")
	if !ok {
		t.Fatal("red sand is not registered")
	}
	for _, tc := range []struct {
		name     string
		support  int32
		canHatch bool
	}{
		{name: "sand", support: 12, canHatch: true},
		{name: "red sand", support: redSand.RuntimeID, canHatch: true},
		{name: "suspicious sand", support: suspiciousSand.RuntimeID, canHatch: true},
		{name: "stone", support: inventory.ItemStone},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := NewEngine()
			chunk := world.NewChunk(world.ChunkPos{})
			chunk.SetBlock(8, 63, 8, tc.support)
			chunk.SetBlock(8, 64, 8, inventory.TurtleEggBlockState(3, 0))
			engine.LoadChunk(world.ChunkPos{}, chunk)
			engine.mu.Lock()
			engine.randomTickState = seedForEggTrampleRollModulo(0, 500)
			changed := engine.randomTickTurtleEggLocked(world.BlockPos{X: 8, Y: 64, Z: 8})
			state := engine.getBlockLocked(8, 64, 8)
			engine.mu.Unlock()
			if changed != tc.canHatch {
				t.Fatalf("crack change=%v, want %v", changed, tc.canHatch)
			}
			_, hatch, valid := inventory.TurtleEggStateProperties(state)
			if !valid || hatch != map[bool]int{true: 1, false: 0}[tc.canHatch] {
				t.Fatalf("state=%d hatch=%d valid=%v; want hatch %d", state, hatch, valid, map[bool]int{true: 1, false: 0}[tc.canHatch])
			}
		})
	}
}

func TestTurtleEggHatchesAtDefaultChanceAcrossDayAndNight(t *testing.T) {
	newEngine := func(timeOfDay int64) *Engine {
		engine := NewEngine()
		chunk := world.NewChunk(world.ChunkPos{})
		chunk.SetBlock(8, 63, 8, 12)
		chunk.SetBlock(8, 64, 8, inventory.TurtleEggBlockState(2, 2))
		engine.LoadChunk(world.ChunkPos{}, chunk)
		engine.WorldTime = timeOfDay
		engine.randomTickState = seedForEggTrampleRollModulo(0, 500)
		return engine
	}

	for _, timeOfDay := range []int64{6000, 18000} {
		engine := newEngine(timeOfDay)
		engine.mu.Lock()
		hatched := engine.randomTickTurtleEggLocked(world.BlockPos{X: 8, Y: 64, Z: 8})
		egg := engine.getBlockLocked(8, 64, 8)
		engine.mu.Unlock()
		if !hatched || egg != 0 {
			t.Fatalf("time=%d egg hatch=%v block=%d; want egg removed", timeOfDay, hatched, egg)
		}
		mobs := engine.GetMobs()
		if len(mobs) != 2 {
			t.Fatalf("time=%d hatched turtles=%d, want one for each of the two eggs", timeOfDay, len(mobs))
		}
		for _, mob := range mobs {
			if mob.Type != MobTurtle || !mob.IsBaby || mob.Dimension != 0 {
				t.Fatalf("time=%d hatched entity=%+v; want overworld baby turtle", timeOfDay, mob)
			}
		}
	}
}

func TestPlayerTramplesTurtleEggsOneAtATimeAndSneakingProtectsThem(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	chunk.SetBlock(8, 64, 8, inventory.TurtleEggBlockState(3, 1))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := &PlayerEntity{
		IsAlive: true, OnGround: true, GameMode: 0,
		Position: Vec3{X: 8.5, Y: 64 + 7.0/16, Z: 8.5},
	}

	engine.mu.Lock()
	player.Sneaking = true
	engine.randomTickState = seedForEggTrampleRoll(0)
	if trampled, _ := engine.trampleTurtleEggsUnderPlayerLocked(player, 100); trampled {
		engine.mu.Unlock()
		t.Fatal("sneaking player trampled a turtle egg")
	}
	if got := engine.getBlockLocked(8, 64, 8); got != inventory.TurtleEggBlockState(3, 1) {
		engine.mu.Unlock()
		t.Fatalf("sneaking changed egg state to %d", got)
	}

	player.Sneaking = false
	engine.randomTickState = seedForEggTrampleRoll(0)
	if trampled, _ := engine.trampleTurtleEggsUnderPlayerLocked(player, 100); !trampled {
		engine.mu.Unlock()
		t.Fatal("deterministic 1% trample roll did not break an egg")
	}
	gotEggs, gotHatch, ok := inventory.TurtleEggStateProperties(engine.getBlockLocked(8, 64, 8))
	engine.mu.Unlock()
	if !ok || gotEggs != 2 || gotHatch != 1 {
		t.Fatalf("trampled turtle egg state=(%d,%d,%v), want (2,1,true)", gotEggs, gotHatch, ok)
	}
}

func TestFallingPlayerTramplesTurtleEggsWithOneInThreeChance(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	chunk.SetBlock(8, 64, 8, inventory.TurtleEggBlockState(2, 0))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("falling egg", [16]byte{2}, Vec3{X: 8.5, Y: 66, Z: 8.5})
	player.GameMode = 0
	player.OnGround = false
	player.FallDistance = 1.5
	engine.randomTickState = seedForEggTrampleRollModulo(0, 3)

	position, onGround, _ := engine.MovePlayerRelativeWithSneaking(player.ID, Vec3{Y: -2}, 0, 0, false)
	if !onGround || math.Abs(position.Y-(64+7.0/16)) > 1e-4 {
		t.Fatalf("fall landed at y=%.4f, onGround=%v; want egg surface at %.4f", position.Y, onGround, 64+7.0/16)
	}
	if eggs, _, ok := inventory.TurtleEggStateProperties(engine.GetBlock(8, 64, 8)); !ok || eggs != 1 {
		t.Fatalf("falling player left turtle egg state eggs=%d valid=%v, want one egg", eggs, ok)
	}
}

func TestServerTickTramplesTurtleEggsWhenPlayerFalls(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	chunk.SetBlock(8, 64, 8, inventory.TurtleEggBlockState(2, 0))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("server fall", [16]byte{3}, Vec3{X: 8.5, Y: 66, Z: 8.5})
	player.ClientDriven = false
	player.OnGround = false
	player.Velocity.Y = -2
	player.FallDistance = 1.5
	engine.randomTickState = seedForEggTrampleRollModulo(0, 3)

	engine.Tick()
	if eggs, _, ok := inventory.TurtleEggStateProperties(engine.GetBlock(8, 64, 8)); !ok || eggs != 1 {
		t.Fatalf("server-driven fall left turtle egg state eggs=%d valid=%v, want one egg", eggs, ok)
	}
}

func TestMobTramplesTurtleEggs(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	chunk.SetBlock(8, 64, 8, inventory.TurtleEggBlockState(2, 0))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	mob := NewMobEntity(100, MobRabbit, Vec3{X: 8.5, Y: 64 + 7.0/16, Z: 8.5})
	mob.WanderTicks = 100
	mob.IsIdle = true
	engine.mu.Lock()
	engine.randomTickState = seedForEggTrampleRoll(0)
	engine.mu.Unlock()

	mob.TickMob(engine)
	if eggs, _, ok := inventory.TurtleEggStateProperties(engine.GetBlock(8, 64, 8)); !ok || eggs != 1 {
		t.Fatalf("standing mob left turtle egg state eggs=%d valid=%v, want one egg", eggs, ok)
	}
}

func TestTurtleDoesNotTrampleTurtleEggs(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, 12)
	chunk.SetBlock(8, 64, 8, inventory.TurtleEggBlockState(2, 1))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	turtle := NewMobEntity(9, MobTurtle, Vec3{X: 8.5, Y: 64.5, Z: 8.5})
	turtle.IsIdle = true
	turtle.WanderTicks = 20
	turtle.Dimension = 0
	turtle.TickMob(engine)
	if got := engine.GetBlock(8, 64, 8); got != inventory.TurtleEggBlockState(2, 1) {
		t.Fatalf("turtle trampled egg state to %d", got)
	}
}

func seedForEggTrampleRoll(want uint64) uint64 {
	return seedForEggTrampleRollModulo(want, 100)
}

func seedForEggTrampleRollModulo(want, modulo uint64) uint64 {
	for seed := uint64(1); seed < 100_000; seed++ {
		x := seed
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		if x%modulo == want {
			return seed
		}
	}
	return 0
}
