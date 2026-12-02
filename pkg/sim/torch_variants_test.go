package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSoulAndCopperTorchesPlaceOnlyOnSolidSupportAndDropAsThemselves(t *testing.T) {
	for _, torch := range []int32{inventory.ItemSoulTorch, inventory.ItemCopperTorch} {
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
		if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != torch {
			t.Fatalf("placed torch state = %d, want %d", got, torch)
		}
		if got := engine.BreakBlock(player.ID, pos); got != torch {
			t.Fatalf("breaking torch %d returned %d", torch, got)
		}
	}
}
