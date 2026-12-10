package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestBigDripleafPlacementBoneMealGrowthAndConsumption(t *testing.T) {
	engine := NewEngine()
	engine.LoadChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	player := engine.AddPlayer("big-dripleaf", [16]byte{1}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	player.Yaw = 90
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBigDripleaf, Count: 2}
	base := world.BlockPos{X: 8, Y: 64, Z: 8}
	engine.SetBlock(base.X, base.Y-1, base.Z, 82) // Clay.
	if !engine.PlaceBlock(player.ID, base, inventory.ItemBigDripleaf) {
		t.Fatal("failed to place big dripleaf on clay")
	}
	if got, want := engine.GetBlock(base.X, base.Y, base.Z), inventory.BigDripleafHeadBlockState(1, inventory.BigDripleafTiltNone, false); got != want {
		t.Fatalf("placed state=%d, want %d", got, want)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("placing plant left item count %d, want 1", got)
	}
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBoneMeal, Count: 2}
	positions, ok := engine.UseBoneMealOnDripleaf(player.ID, base)
	if !ok || len(positions) != 2 {
		t.Fatalf("one-block big dripleaf growth positions=%v ok=%t", positions, ok)
	}
	if got, want := engine.GetBlock(base.X, base.Y, base.Z), inventory.BigDripleafStemBlockState(1, false); got != want {
		t.Errorf("old head after growth=%d, want stem %d", got, want)
	}
	if _, tilt, _, ok := inventory.BigDripleafHeadStateProperties(engine.GetBlock(base.X, base.Y+1, base.Z)); !ok || tilt != inventory.BigDripleafTiltNone {
		t.Fatalf("grown top is not an upright dripleaf head")
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("bone meal count=%d, want 1", got)
	}
	if engine.PlaceBlock(player.ID, world.BlockPos{X: 12, Y: 64, Z: 8}, inventory.ItemBigDripleaf) {
		t.Fatal("placed big dripleaf on unsupported air")
	}
}

func TestSmallDripleafBoneMealBecomesTwoToFiveBlockColumn(t *testing.T) {
	engine := NewEngine()
	engine.LoadChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	player := engine.AddPlayer("small-to-big", [16]byte{2}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBoneMeal, Count: 1}
	base := world.BlockPos{X: 8, Y: 64, Z: 8}
	engine.SetBlock(base.X, base.Y-1, base.Z, 82) // Clay.
	if !engine.PlaceBlock(player.ID, base, inventory.ItemSmallDripleaf) {
		t.Fatal("failed to place small dripleaf for growth")
	}
	changed, ok := engine.UseBoneMealOnDripleaf(player.ID, world.BlockPos{X: base.X, Y: base.Y + 1, Z: base.Z})
	if !ok || len(changed) < 2 || len(changed) > 5 {
		t.Fatalf("small dripleaf grew to %d blocks, ok=%t; want 2..5", len(changed), ok)
	}
	if player.Inventory.Slots[0].ItemID != inventory.ItemAir {
		t.Fatalf("bone meal stack after growth=%+v, want consumed", player.Inventory.Slots[0])
	}
	for i, pos := range changed {
		state := engine.GetBlock(pos.X, pos.Y, pos.Z)
		if i == len(changed)-1 {
			if _, _, _, ok := inventory.BigDripleafHeadStateProperties(state); !ok {
				t.Fatalf("top position %v is not a head (state %d)", pos, state)
			}
		} else if !isBigDripleafStem(state) {
			t.Fatalf("column position %v is not a stem (state %d)", pos, state)
		}
	}
}

func TestBreakingBigDripleafPartRemovesWholeColumnAndRestoresWater(t *testing.T) {
	engine := NewEngine()
	engine.LoadChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	player := engine.AddPlayer("break-big-dripleaf", [16]byte{3}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	base := world.BlockPos{X: 8, Y: 64, Z: 8}
	for dy := int32(0); dy < 3; dy++ {
		state := inventory.BigDripleafStemBlockState(0, dy == 0)
		if dy == 2 {
			state = inventory.BigDripleafHeadBlockState(0, inventory.BigDripleafTiltNone, true)
		}
		engine.SetBlock(base.X, base.Y+dy, base.Z, state)
	}
	engine.BreakBlock(player.ID, world.BlockPos{X: base.X, Y: base.Y + 1, Z: base.Z})
	if got, want := engine.GetBlock(base.X, base.Y, base.Z), inventory.FluidBlockState(false, 0); got != want {
		t.Errorf("waterlogged stem below left state %d, want water %d", got, want)
	}
	if got := engine.GetBlock(base.X, base.Y+2, base.Z); got != inventory.FluidBlockState(false, 0) {
		t.Errorf("waterlogged head above left state %d, want water", got)
	}
}

func TestBigDripleafTiltsAndRecoversAfterPlayerStepsOnIt(t *testing.T) {
	engine := NewEngine()
	engine.LoadChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	player := engine.AddPlayer("tilting-dripleaf", [16]byte{4}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.BigDripleafHeadBlockState(2, inventory.BigDripleafTiltNone, false))
	engine.MovePlayer(player.ID, Vec3{X: 8.5, Y: 65, Z: 8.5}, 0, 0, true)
	if _, tilt, _, ok := inventory.BigDripleafHeadStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z)); !ok || tilt != inventory.BigDripleafTiltUnstable {
		t.Fatal("stepping onto the leaf did not start its tilt")
	}
	for tick, want := range []int{inventory.BigDripleafTiltPartial, inventory.BigDripleafTiltFull, inventory.BigDripleafTiltNone} {
		for range 10 {
			engine.Tick()
		}
		if _, tilt, _, ok := inventory.BigDripleafHeadStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z)); !ok || tilt != want {
			t.Fatalf("after %d tilt interval(s), tilt=%d valid=%t; want %d", tick+1, tilt, ok, want)
		}
	}
	engine.MovePlayer(player.ID, player.Position, player.Yaw, player.Pitch, true)
	if _, tilt, _, ok := inventory.BigDripleafHeadStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z)); !ok || tilt != inventory.BigDripleafTiltNone {
		t.Fatal("stationary player retriggered a recovered dripleaf")
	}
}

func TestBigDripleafTiltsWhenMobWalksOntoIt(t *testing.T) {
	engine := NewEngine()
	engine.LoadChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	engine.SetBlock(7, 64, 8, inventory.ItemStone)
	engine.SetBlock(8, 64, 8, inventory.BigDripleafHeadBlockState(0, inventory.BigDripleafTiltNone, false))
	mob := engine.SpawnMob(MobCow, Vec3{X: 7.5, Y: 65, Z: 8.5})
	mob.IsIdle = false
	mob.WanderTicks = 100
	mob.Yaw = 90
	mob.TargetYaw = 90
	for range 8 {
		engine.Tick()
	}
	if _, tilt, _, ok := inventory.BigDripleafHeadStateProperties(engine.GetBlock(8, 64, 8)); !ok || tilt != inventory.BigDripleafTiltUnstable {
		t.Fatalf("walking mob did not trigger the leaf (tilt=%d valid=%t, mob=%+v)", tilt, ok, mob.Position)
	}
}

func TestLoadedChunkResumesPendingBigDripleafTilt(t *testing.T) {
	engine := NewEngine()
	chunkPos := world.ChunkPos{X: 1, Z: -1}
	chunk := world.NewChunk(chunkPos)
	pos := world.BlockPos{X: 20, Y: 70, Z: -3}
	chunk.SetBlock(pos.X, pos.Y, pos.Z, inventory.BigDripleafHeadBlockState(3, inventory.BigDripleafTiltPartial, true))
	engine.LoadChunk(chunkPos, chunk)
	for range 10 {
		engine.Tick()
	}
	if _, tilt, wet, ok := inventory.BigDripleafHeadStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z)); !ok || tilt != inventory.BigDripleafTiltFull || !wet {
		t.Fatalf("loaded partial leaf did not resume into full tilt: tilt=%d wet=%t valid=%t", tilt, wet, ok)
	}
	for range 10 {
		engine.Tick()
	}
	if _, tilt, wet, ok := inventory.BigDripleafHeadStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z)); !ok || tilt != inventory.BigDripleafTiltNone || !wet {
		t.Fatalf("loaded leaf did not recover with waterlogging preserved: tilt=%d wet=%t valid=%t", tilt, wet, ok)
	}
}
