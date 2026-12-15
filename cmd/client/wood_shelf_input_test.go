package main

import (
	"math"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestWoodShelfHitMapsThreeFrontSlots(t *testing.T) {
	pos := world.BlockPos{X: 4, Y: 65, Z: 9}
	states := []int32{
		inventory.WoodShelfStateBase + inventory.WoodShelfFacingNorth,
		inventory.WoodShelfStateBase + inventory.WoodShelfFacingEast,
		inventory.WoodShelfStateBase + inventory.WoodShelfFacingSouth,
		inventory.WoodShelfStateBase + inventory.WoodShelfFacingWest,
	}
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
			slot, ok := woodShelfSlotAtHit(pos, face, hit, states[faceIndex])
			if !ok || slot != index {
				t.Errorf("face=%+v fraction=%v maps to (%d,%v), want slot %d", face, fraction, slot, ok, index)
			}
		}
	}
	if _, ok := woodShelfSlotAtHit(pos, world.BlockPos{Y: 1}, sim.Vec3{X: 4.5, Y: 66, Z: 9.5}, states[0]); ok {
		t.Fatal("accepted a vertical face as the shelf front")
	}
	if _, ok := woodShelfSlotAtHit(pos, world.BlockPos{Z: 1}, sim.Vec3{X: 4.5, Y: 65.5, Z: 10}, states[0]); ok {
		t.Fatal("accepted a back face as the shelf front")
	}
}

func TestDrawWoodShelfDisplayProjectsOfficialItemSprite(t *testing.T) {
	engine := sim.NewEngine()
	fb := render.NewFramebuffer(200, 160)
	fb.Clear(0)
	camera := render.NewCamera(.5, .5, -2)
	client := &Client{engine: engine, framebuf: fb, camera: camera}
	display := sim.WoodShelfDisplay{
		Position: world.BlockPos{},
		BlockID:  inventory.WoodShelfStateBase + inventory.WoodShelfFacingNorth,
	}
	display.Items[1] = inventory.ItemDiamond
	client.drawWoodShelfDisplay(display)
	painted := 0
	for _, pixel := range fb.Color {
		if pixel != 0 {
			painted++
		}
	}
	if painted == 0 {
		t.Fatal("shelf display did not draw the stored item's official sprite")
	}
}

func TestWoodShelfDisplaySlotsFaceOutwardAndAlignWithClickableColumns(t *testing.T) {
	pos := world.BlockPos{X: 4, Y: 65, Z: 9}
	for _, tc := range []struct {
		facing int
		want   [3][3]float64
		yaw    float64
	}{
		{inventory.WoodShelfFacingNorth, [3][3]float64{{4 + 5.0/6, 65.5, 9 + 13.0/16}, {4.5, 65.5, 9 + 13.0/16}, {4 + 1.0/6, 65.5, 9 + 13.0/16}}, 180},
		{inventory.WoodShelfFacingEast, [3][3]float64{{4 + 3.0/16, 65.5, 9 + 5.0/6}, {4 + 3.0/16, 65.5, 9.5}, {4 + 3.0/16, 65.5, 9 + 1.0/6}}, 90},
		{inventory.WoodShelfFacingSouth, [3][3]float64{{4 + 1.0/6, 65.5, 9 + 3.0/16}, {4.5, 65.5, 9 + 3.0/16}, {4 + 5.0/6, 65.5, 9 + 3.0/16}}, 0},
		{inventory.WoodShelfFacingWest, [3][3]float64{{4 + 13.0/16, 65.5, 9 + 1.0/6}, {4 + 13.0/16, 65.5, 9.5}, {4 + 13.0/16, 65.5, 9 + 5.0/6}}, -90},
	} {
		state := inventory.WoodShelfStateBase + int32(tc.facing)
		for slot := 0; slot < inventory.WoodShelfSlotCount; slot++ {
			x, y, z, yaw, ok := woodShelfDisplayTransform(pos, state, slot)
			got := [3]float64{x, y, z}
			if !ok || math.Abs(x-tc.want[slot][0]) > 1e-9 || math.Abs(y-tc.want[slot][1]) > 1e-9 || math.Abs(z-tc.want[slot][2]) > 1e-9 || math.Abs(yaw-tc.yaw) > 1e-9 {
				t.Errorf("facing=%d slot=%d display transform=%v yaw=%v ok=%v, want %v yaw=%v", tc.facing, slot, got, yaw, ok, tc.want[slot], tc.yaw)
			}
		}
	}
	if _, _, _, _, ok := woodShelfDisplayTransform(pos, inventory.WoodShelfStateBase, inventory.WoodShelfSlotCount); ok {
		t.Fatal("accepted an out-of-range display slot")
	}
}
