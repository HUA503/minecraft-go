package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestConduitFrameHas42UniquePositionsAndTierRadius(t *testing.T) {
	if got := len(conduitFrameOffsets); got != 42 {
		t.Fatalf("conduit frame positions = %d, want 42", got)
	}
	for _, tc := range []struct {
		blocks int
		want   float64
	}{{15, 0}, {16, 32}, {20, 32}, {21, 48}, {28, 64}, {35, 80}, {42, 96}} {
		if got := conduitRadius(tc.blocks); got != tc.want {
			t.Errorf("conduitRadius(%d) = %v, want %v", tc.blocks, got, tc.want)
		}
	}
}

func TestConduitPowerRequiresWaterFrameAndUnderwaterPlayer(t *testing.T) {
	e := NewEngine()
	center := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !e.SetBlockChecked(center.X, center.Y, center.Z, inventory.ItemConduit) {
		t.Fatal("could not place conduit")
	}
	for i := 0; i < 16; i++ {
		pos := conduitFrameOffsets[i]
		e.SetBlock(pos.X+center.X, pos.Y+center.Y, pos.Z+center.Z, 169)
	}
	for _, offset := range [...]world.BlockPos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {Z: 1}, {Z: -1}} {
		e.SetBlock(center.X+offset.X, center.Y+offset.Y, center.Z+offset.Z, inventory.FluidBlockState(false, 0))
	}
	player := e.AddPlayer("diver", [16]byte{}, Vec3{X: 8.5, Y: 64, Z: 8.5})
	e.SetBlock(8, 65, 8, inventory.FluidBlockState(false, 0))

	e.TickCount = 19
	e.Tick()
	if activeEffectIndex(player, inventory.EffectConduitPower) < 0 {
		t.Fatal("underwater player did not receive conduit power from a valid 16-block frame")
	}

	player.ActiveEffects = [16]world.PlayerStatusEffect{}
	player.EffectCount = 0
	e.SetBlock(8, 65, 8, 0)
	e.TickCount = 39
	e.Tick()
	if activeEffectIndex(player, inventory.EffectConduitPower) >= 0 {
		t.Fatal("player above water received conduit power")
	}

	player.Position = Vec3{X: 8.5, Y: 64, Z: 8.5}
	e.SetBlock(8, 65, 8, inventory.FluidBlockState(false, 0))
	e.SetBlock(center.X+1, center.Y, center.Z, 0)
	player.ActiveEffects = [16]world.PlayerStatusEffect{}
	player.EffectCount = 0
	e.TickCount = 59
	e.Tick()
	if activeEffectIndex(player, inventory.EffectConduitPower) >= 0 {
		t.Fatal("conduit powered without its six water neighbors")
	}
}
