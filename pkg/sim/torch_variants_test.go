package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSoulAndCopperTorchesPlaceOnlyOnSolidSupportAndDropAsThemselves(t *testing.T) {
	for _, torch := range []int32{inventory.ItemRedstoneTorch, inventory.ItemSoulTorch, inventory.ItemCopperTorch} {
		engine := NewEngine()
		player := engine.AddPlayer("torch", [16]byte{byte(torch)}, Vec3{X: 8.5, Y: 64, Z: 8.5})
		pos := world.BlockPos{X: 0, Y: 64, Z: 0}
		if engine.PlaceBlock(player.ID, pos, torch) {
			t.Fatalf("torch %d placed without a supporting block", torch)
		}
		engine.SetBlock(0, 63, 0, inventory.ItemStone)
		if !engine.PlaceBlock(player.ID, pos, torch) {
			t.Fatalf("torch %d did not place on a solid block", torch)
		}
		wantState := torch
		if torch == inventory.ItemRedstoneTorch {
			wantState = 76
		}
		if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != wantState {
			t.Fatalf("placed torch state = %d, want %d", got, wantState)
		}
		if got := engine.BreakBlock(player.ID, pos); got != torch {
			t.Fatalf("breaking torch %d returned %d", torch, got)
		}
	}
}

func TestUnlitRedstoneTorchStateDropsLitItemAndUnsupportedTorchFalls(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("redstone torch", [16]byte{76}, Vec3{X: 8.5, Y: 64, Z: 8.5})
	pos := world.BlockPos{X: 0, Y: 64, Z: 0}
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	engine.SetBlock(pos.X, pos.Y, pos.Z, 75)
	if got := engine.BreakBlock(player.ID, pos); got != inventory.ItemRedstoneTorch {
		t.Fatalf("breaking unlit redstone torch returned %d, want %d", got, inventory.ItemRedstoneTorch)
	}

	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	if !engine.PlaceBlock(player.ID, pos, inventory.ItemRedstoneTorch) {
		t.Fatal("failed to place redstone torch")
	}
	engine.BreakBlock(player.ID, world.BlockPos{X: 0, Y: 63, Z: 0})
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemAir {
		t.Fatalf("torch remained after support was broken: state=%d", got)
	}
}
