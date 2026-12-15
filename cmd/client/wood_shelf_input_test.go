package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestWoodShelfHitMapsThreeFrontSlots(t *testing.T) {
	pos := world.BlockPos{X: 4, Y: 65, Z: 9}
	faces := []world.BlockPos{{Z: -1}, {X: 1}, {Z: 1}, {X: -1}}
	for faceIndex, face := range faces {
		for index, fraction := range []float64{.16, .5, .84} {
			hit := sim.Vec3{X: float64(pos.X) + .5, Y: 65.5, Z: float64(pos.Z) + .5}
			switch faceIndex {
			case 0:
				hit.X = float64(pos.X) + 1 - fraction
			case 1:
				hit.Z = float64(pos.Z) + 1 - fraction
			case 2:
				hit.X = float64(pos.X) + fraction
			case 3:
				hit.Z = float64(pos.Z) + fraction
			}
			slot, ok := woodShelfSlotAtHit(pos, face, hit)
			if !ok || slot != index {
				t.Errorf("face=%+v fraction=%v maps to (%d,%v), want slot %d", face, fraction, slot, ok, index)
			}
		}
	}
	if _, ok := woodShelfSlotAtHit(pos, world.BlockPos{Y: 1}, sim.Vec3{X: 4.5, Y: 66, Z: 9.5}); ok {
		t.Fatal("accepted a vertical face as the shelf front")
	}
}
