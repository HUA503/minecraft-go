package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestRepeaterAppliesAndRemovesSignalAfterConfiguredDelay(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	for x := int32(7); x <= 9; x++ {
		chunk.SetBlock(x, 63, 8, inventory.ItemStone)
	}
	chunk.SetBlock(8, 64, 7, 152)
	chunk.SetBlock(8, 64, 9, 123)
	engine.LoadChunk(world.ChunkPos{}, chunk)

	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.PlaceBlock(0, pos, inventory.RepeaterBlockState(2, 2, false, false)) {
		t.Fatal("failed to place repeater")
	}
	for tick := 0; tick < 5; tick++ {
		engine.Tick()
		_, _, _, powered, ok := inventory.RepeaterStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
		if !ok || powered != (tick == 4) {
			t.Fatalf("repeater powered at tick %d = (%t,%t), want %t", tick+1, powered, ok, tick == 4)
		}
	}
	if got := engine.GetBlock(8, 64, 9); got != 124 {
		t.Fatalf("repeater did not power lamp in its output direction: %d", got)
	}
	if !engine.SetBlockChecked(8, 64, 7, inventory.ItemAir) {
		t.Fatal("failed to remove input")
	}
	for tick := 0; tick < 5; tick++ {
		engine.Tick()
		_, _, _, powered, ok := inventory.RepeaterStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
		if !ok || powered != (tick < 4) {
			t.Fatalf("repeater output after input removal at tick %d = (%t,%t), want %t", tick+1, powered, ok, tick < 4)
		}
	}
	if got := engine.GetBlock(8, 64, 9); got != 123 {
		t.Fatalf("lamp remained powered after repeater output went off: %d", got)
	}
}

func TestRepeaterDelayCyclesAndSideInputLocks(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	chunk.SetBlock(9, 63, 8, inventory.ItemStone)
	chunk.SetBlock(8, 64, 8, inventory.RepeaterBlockState(2, 1, false, false))
	chunk.SetBlock(9, 64, 8, inventory.RepeaterBlockState(0, 1, false, true))
	engine.LoadChunk(world.ChunkPos{}, chunk)
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	for want := 2; want <= 4; want++ {
		if !engine.CycleRepeaterDelay(pos) {
			t.Fatal("failed to cycle repeater delay")
		}
		_, delay, _, _, ok := inventory.RepeaterStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
		if !ok || delay != want {
			t.Fatalf("cycled delay=(%d,%t), want %d", delay, ok, want)
		}
	}
	if !engine.CycleRepeaterDelay(pos) {
		t.Fatal("failed to wrap repeater delay")
	}
	_, delay, _, _, _ := inventory.RepeaterStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
	if delay != 1 {
		t.Fatalf("wrapped delay=%d, want 1", delay)
	}
	engine.Tick()
	_, _, locked, _, ok := inventory.RepeaterStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
	if !ok || !locked {
		t.Fatalf("side-powered repeater lock=(%t,%t), want true", locked, ok)
	}
}

func TestRepeaterRequiresSupportAndDropsWhenSupportBreaks(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.PlaceBlock(0, pos, inventory.ItemRepeater) {
		t.Fatal("failed to place supported repeater item")
	}
	if !engine.SetBlockChecked(8, 63, 8, inventory.ItemAir) {
		t.Fatal("failed to remove support")
	}
	engine.removeUnsupportedRepeaters(world.BlockPos{X: 8, Y: 63, Z: 8})
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemAir {
		t.Fatalf("unsupported repeater remained with state %d", got)
	}
	found := false
	for _, drop := range engine.GetItemDrops() {
		if drop.ItemID == inventory.ItemRepeater && drop.Count == 1 {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("unsupported repeater did not drop a repeater")
	}
}
