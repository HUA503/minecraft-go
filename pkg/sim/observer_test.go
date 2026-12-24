package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestObserverDetectsFacingBlockAndEmitsShortPulse(t *testing.T) {
	e := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	e.LoadGeneratedChunk(chunk.Pos, chunk)
	observer := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !e.SetBlockChecked(observer.X, observer.Y, observer.Z, inventory.ObserverBlockState(inventory.PistonFacingEast, false)) {
		t.Fatal("failed to place observer")
	}
	watched := world.BlockPos{X: observer.X + 1, Y: observer.Y, Z: observer.Z}
	if !e.SetBlockChecked(watched.X, watched.Y, watched.Z, inventory.ItemStone) {
		t.Fatal("failed to update observed block")
	}
	if _, powered, ok := inventory.ObserverStateProperties(e.GetBlock(observer.X, observer.Y, observer.Z)); !ok || powered {
		t.Fatal("observer powered synchronously instead of scheduling the pulse")
	}
	e.Tick()
	if _, powered, ok := inventory.ObserverStateProperties(e.GetBlock(observer.X, observer.Y, observer.Z)); !ok || !powered {
		t.Fatal("observer did not power one tick after its facing block changed")
	}
	output := world.BlockPos{X: observer.X - 1, Y: observer.Y, Z: observer.Z}
	state := e.GetBlock(observer.X, observer.Y, observer.Z)
	if got := redstonePowerTo(state, observer, output); got != 15 {
		t.Fatalf("observer output power=%d, want 15", got)
	}
	if got := redstonePowerTo(state, observer, watched); got != 0 {
		t.Fatalf("observer powered its watched side: power=%d", got)
	}
	e.Tick()
	if _, powered, _ := inventory.ObserverStateProperties(e.GetBlock(observer.X, observer.Y, observer.Z)); !powered {
		t.Fatal("observer pulse ended after one powered tick")
	}
	e.Tick()
	if _, powered, _ := inventory.ObserverStateProperties(e.GetBlock(observer.X, observer.Y, observer.Z)); powered {
		t.Fatal("observer pulse did not end after two powered ticks")
	}
}

func TestLoadedPoweredObserverIsScheduledToTurnOff(t *testing.T) {
	e := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	pos := world.BlockPos{X: 4, Y: 64, Z: 4}
	chunk.SetBlock(pos.X, pos.Y, pos.Z, inventory.ObserverBlockState(inventory.PistonFacingSouth, true))
	e.LoadGeneratedChunk(chunk.Pos, chunk)
	e.Tick()
	if _, powered, ok := inventory.ObserverStateProperties(e.GetBlock(pos.X, pos.Y, pos.Z)); !ok || powered {
		t.Fatalf("loaded powered observer did not return to off state: powered=%t valid=%t", powered, ok)
	}
}
