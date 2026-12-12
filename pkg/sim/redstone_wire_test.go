package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLeverPowersWireNetworkAndRedstoneLamp(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	for x := int32(8); x <= 10; x++ {
		chunk.SetBlock(x, 63, 8, inventory.ItemStone)
	}
	engine.LoadChunk(world.ChunkPos{}, chunk)

	leverPos := world.BlockPos{X: 8, Y: 64, Z: 8}
	lever := inventory.LeverPlacementState(0, 1, 0, 0)
	if !engine.PlaceBlock(0, leverPos, lever) {
		t.Fatal("failed to place lever source")
	}
	for x := int32(9); x <= 10; x++ {
		if !engine.PlaceBlock(0, world.BlockPos{X: x, Y: 64, Z: 8}, inventory.ItemRedstoneDust) {
			t.Fatalf("failed to place redstone wire at x=%d support=%d current=%d", x, engine.GetBlock(x, 63, 8), engine.GetBlock(x, 64, 8))
		}
	}
	lampPos := world.BlockPos{X: 11, Y: 64, Z: 8}
	if !engine.SetBlockChecked(lampPos.X, lampPos.Y, lampPos.Z, 123) {
		t.Fatal("failed to place unlit redstone lamp test state")
	}
	if !engine.ToggleLever(leverPos) {
		t.Fatal("failed to power lever")
	}
	engine.Tick()
	for x, want := range map[int32]int{9: 15, 10: 14} {
		power, _, ok := inventory.RedstoneWireStateProperties(engine.GetBlock(x, 64, 8))
		if !ok || power != want {
			t.Errorf("wire power at x=%d=(%d,%t), want %d", x, power, ok, want)
		}
	}
	if got := engine.GetBlock(lampPos.X, lampPos.Y, lampPos.Z); got != 124 {
		t.Fatalf("powered lamp state=%d, want lit state 124", got)
	}
	if !engine.ToggleLever(leverPos) {
		t.Fatal("failed to unpower lever")
	}
	engine.Tick()
	for x := int32(9); x <= 10; x++ {
		power, _, ok := inventory.RedstoneWireStateProperties(engine.GetBlock(x, 64, 8))
		if !ok || power != 0 {
			t.Errorf("wire at x=%d did not lose power: power=%d valid=%t", x, power, ok)
		}
	}
	if got := engine.GetBlock(lampPos.X, lampPos.Y, lampPos.Z); got != 123 {
		t.Fatalf("unpowered lamp state=%d, want unlit state 123", got)
	}
}

func TestRedstoneWireDropsWhenSupportIsRemoved(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.PlaceBlock(0, pos, inventory.ItemRedstoneDust) {
		t.Fatal("failed to place wire on solid support")
	}
	if !engine.SetBlockChecked(8, 63, 8, inventory.ItemAir) {
		t.Fatal("failed to remove wire support")
	}
	engine.removeUnsupportedRedstoneWire(world.BlockPos{X: 8, Y: 63, Z: 8})
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemAir {
		t.Fatalf("wire remained unsupported: block=%d", got)
	}
	foundDrop := false
	for _, drop := range engine.GetItemDrops() {
		if drop.ItemID == inventory.ItemRedstoneDust && drop.Count == 1 {
			foundDrop = true
		}
	}
	if !foundDrop {
		t.Fatal("unsupported wire did not drop redstone dust")
	}
}

func TestLoadedChunkRebuildsRedstoneWireIndex(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 64, 8, inventory.LeverBlockState(inventory.LeverFaceFloor, 0, true))
	chunk.SetBlock(9, 63, 8, inventory.ItemStone)
	chunk.SetBlock(9, 64, 8, inventory.RedstoneWireBlockState(0, [4]int{}))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	engine.Tick()
	power, _, ok := inventory.RedstoneWireStateProperties(engine.GetBlock(9, 64, 8))
	if !ok || power != 15 {
		t.Fatalf("wire loaded from chunk power=(%d,%t), want 15", power, ok)
	}
}

func TestRemovingLastPoweredWireExtinguishesAdjacentLamp(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 64, 8, inventory.RedstoneWireBlockState(15, [4]int{}))
	chunk.SetBlock(9, 64, 8, 124)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	if !engine.SetBlockChecked(8, 64, 8, inventory.ItemAir) {
		t.Fatal("failed to remove powered wire")
	}
	if got := engine.GetBlock(9, 64, 8); got != 123 {
		t.Fatalf("lamp remained lit after its last powered wire was removed: %d", got)
	}
}

func TestLoadingAdjacentChunkRefreshesWireConnections(t *testing.T) {
	engine := NewEngine()
	left := world.NewChunk(world.ChunkPos{X: 0, Z: 0})
	left.SetBlock(15, 64, 0, inventory.RedstoneWireBlockState(0, [4]int{}))
	engine.LoadChunk(world.ChunkPos{X: 0, Z: 0}, left)
	right := world.NewChunk(world.ChunkPos{X: 1, Z: 0})
	right.SetBlock(16, 64, 0, inventory.RedstoneWireBlockState(0, [4]int{}))
	engine.LoadChunk(world.ChunkPos{X: 1, Z: 0}, right)
	_, connections, ok := inventory.RedstoneWireStateProperties(engine.GetBlock(15, 64, 0))
	if !ok || connections[inventory.RedstoneWireEast] != inventory.RedstoneWireConnectionSide {
		t.Fatalf("left boundary wire east connection=%v valid=%t, want side", connections, ok)
	}
}
