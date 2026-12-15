package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestWoodShelfHitMapsThreeFrontSlots(t *testing.T) {
	pos := world.BlockPos{X: 4, Y: 65, Z: 9}
	face := world.BlockPos{Z: -1}
	for index, localX := range []float64{.16, .5, .84} {
		slot, ok := woodShelfSlotAtHit(pos, face, sim.Vec3{X: float64(pos.X) + localX, Y: 65.5, Z: 8.99})
		if !ok || slot != index {
			t.Errorf("hit x=%v maps to (%d,%v), want slot %d", localX, slot, ok, index)
		}
	}
	if _, ok := woodShelfSlotAtHit(pos, world.BlockPos{Z: 1}, sim.Vec3{X: 4.5, Y: 65.5, Z: 10}); ok {
		t.Fatal("accepted the back face as the shelf front")
	}
}
