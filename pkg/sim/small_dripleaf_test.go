package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSmallDripleafPlacementValidationAndPairedBreak(t *testing.T) {
	engine := NewEngine()
	engine.LoadChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	player := engine.AddPlayer("dripleaf", [16]byte{1}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	player.GameMode = 1
	player.Yaw = 90
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	engine.SetBlock(pos.X, pos.Y-1, pos.Z, 82) // Clay.
	if !engine.PlaceBlock(player.ID, pos, inventory.ItemSmallDripleaf) {
		t.Fatal("failed to place small dripleaf on clay")
	}
	if got, want := engine.GetBlock(pos.X, pos.Y, pos.Z), inventory.SmallDripleafBlockState(1, false, false); got != want {
		t.Errorf("lower state=%d, want %d", got, want)
	}
	if got, want := engine.GetBlock(pos.X, pos.Y+1, pos.Z), inventory.SmallDripleafBlockState(1, true, false); got != want {
		t.Errorf("upper state=%d, want %d", got, want)
	}
	engine.SetBlock(10, 65, 8, inventory.ItemStone)
	blocked := world.BlockPos{X: 10, Y: 65, Z: 8}
	engine.SetBlock(blocked.X, blocked.Y-1, blocked.Z, 82)
	if engine.PlaceBlock(player.ID, blocked, inventory.ItemSmallDripleaf) {
		t.Fatal("placed dripleaf when its upper cell was occupied")
	}
	if engine.PlaceBlock(player.ID, world.BlockPos{X: 12, Y: 64, Z: 8}, inventory.ItemSmallDripleaf) {
		t.Fatal("placed dry dripleaf on unsupported air")
	}
	if drop, broken := engine.BreakBlockWithTool(player.ID, pos, inventory.ItemAir); !broken || drop != inventory.ItemAir {
		t.Fatalf("bare-hand break=(%d,%t), want no drop and broken", drop, broken)
	}
	if engine.GetBlock(pos.X+1, pos.Y, pos.Z) != 0 {
		t.Fatal("breaking lower half left paired upper half behind")
	}
}

func TestSmallDripleafWaterloggedPlacementAndShearsDrop(t *testing.T) {
	engine := NewEngine()
	engine.LoadChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	player := engine.AddPlayer("wet-dripleaf", [16]byte{2}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	player.GameMode = 1
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	engine.SetBlock(pos.X, pos.Y-1, pos.Z, inventory.ItemDirt)
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.FluidBlockState(false, 0))
	engine.SetBlock(pos.X, pos.Y+1, pos.Z, inventory.FluidBlockState(false, 0))
	if !engine.PlaceBlock(player.ID, pos, inventory.ItemSmallDripleaf) {
		t.Fatal("underwater dripleaf placement on dirt failed")
	}
	if got, want := engine.GetBlock(pos.X, pos.Y, pos.Z), inventory.SmallDripleafBlockState(0, false, true); got != want {
		t.Errorf("waterlogged lower state=%d, want %d", got, want)
	}
	if got, want := engine.GetBlock(pos.X, pos.Y+1, pos.Z), inventory.SmallDripleafBlockState(0, true, true); got != want {
		t.Errorf("waterlogged upper state=%d, want %d", got, want)
	}
	if drop, broken := engine.BreakBlockWithTool(player.ID, world.BlockPos{X: 8, Y: 65, Z: 8}, inventory.ItemShears); !broken || drop != inventory.ItemSmallDripleaf {
		t.Fatalf("shears break=(%d,%t), want item %d", drop, broken, inventory.ItemSmallDripleaf)
	}
	if got, want := engine.GetBlock(pos.X, pos.Y, pos.Z), inventory.FluidBlockState(false, 0); got != want {
		t.Fatalf("breaking upper half left lower state=%d, want restored water %d", got, want)
	}
}

func TestSmallDripleafSupportBreakRemovesPlantWithoutDrop(t *testing.T) {
	engine := NewEngine()
	engine.LoadChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	player := engine.AddPlayer("support-break", [16]byte{3}, Vec3{X: 2.5, Y: 64, Z: 2.5})
	player.GameMode = 1
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	engine.SetBlock(pos.X, pos.Y-1, pos.Z, 82) // Clay.
	if !engine.PlaceBlock(player.ID, pos, inventory.ItemSmallDripleaf) {
		t.Fatal("failed to place support-loss test plant")
	}
	engine.BreakBlock(player.ID, world.BlockPos{X: pos.X, Y: pos.Y - 1, Z: pos.Z})
	if engine.GetBlock(pos.X, pos.Y, pos.Z) != 0 || engine.GetBlock(pos.X, pos.Y+1, pos.Z) != 0 {
		t.Fatal("breaking the substrate left a small dripleaf half behind")
	}
}
