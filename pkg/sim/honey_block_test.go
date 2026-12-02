package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestHoneyBlockPlacementAndHarvest(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("honey-block-test", [16]byte{1}, Vec3{X: 8.5, Y: 64, Z: 8.5})
	pos := world.BlockPos{X: 0, Y: 64, Z: 0}
	if !engine.PlaceBlock(player.ID, pos, inventory.ItemHoneyBlock) {
		t.Fatal("honey block placement failed")
	}
	if got := engine.BreakBlock(player.ID, pos); got != inventory.ItemHoneyBlock {
		t.Fatalf("breaking honey block dropped %d, want %d", got, inventory.ItemHoneyBlock)
	}
}

func TestHoneyBlockSlowsWalkingAndWallSliding(t *testing.T) {
	t.Run("walking on top", func(t *testing.T) {
		engine := NewEngine()
		engine.SetBlock(8, 63, 8, inventory.ItemHoneyBlock)
		player := engine.AddPlayer("honey-walk", [16]byte{1}, Vec3{X: 8.5, Y: 64, Z: 8.5})
		position, _, _ := engine.MovePlayerRelative(player.ID, Vec3{X: 1}, 0, 0)
		if delta := position.X - 8.5; delta < 0.399 || delta > 0.401 {
			t.Fatalf("horizontal movement over honey = %.3f, want 0.4", delta)
		}
	})

	t.Run("sliding down a side", func(t *testing.T) {
		engine := NewEngine()
		engine.SetBlock(9, 65, 8, inventory.ItemHoneyBlock)
		player := engine.AddPlayer("honey-slide", [16]byte{2}, Vec3{X: 8.7, Y: 65, Z: 8.5})
		player.FallDistance = 8
		position, _, _ := engine.MovePlayerRelative(player.ID, Vec3{Y: -1}, 0, 0)
		if delta := position.Y - 65; delta < -0.051 || delta > -0.049 {
			t.Fatalf("vertical movement beside honey = %.3f, want -0.05", delta)
		}
		if player.FallDistance != 0 {
			t.Fatalf("honey slide retained fall distance %.2f", player.FallDistance)
		}
	})
}
