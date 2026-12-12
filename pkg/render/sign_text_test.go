package render

import (
	"math"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSignTextNormalTracksFrontAndBackForAllMountTypes(t *testing.T) {
	cases := []struct {
		name  string
		state int32
		front [3]float64
	}{
		{"standing", inventory.SignBlockState(inventory.FirstSignItem, 0, 0, false, false), [3]float64{0, 0, 1}},
		{"wall", inventory.SignBlockState(inventory.FirstSignItem, 0, inventory.SignFacingWest, true, false), [3]float64{-1, 0, 0}},
		{"hanging", inventory.HangingSignBlockState(inventory.FirstSignItem+1, 4, false, false), [3]float64{1, 0, 0}},
		{"wall hanging", inventory.WallHangingSignBlockState(inventory.FirstSignItem+1, inventory.SignFacingNorth, false), [3]float64{0, 0, -1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			front, ok := SignTextNormal(tc.state, true)
			if !ok || !closeNormal(front, tc.front) {
				t.Fatalf("front normal = %v, %v; want %v", front, ok, tc.front)
			}
			back, ok := SignTextNormal(tc.state, false)
			wantBack := [3]float64{-tc.front[0], 0, -tc.front[2]}
			if !ok || !closeNormal(back, wantBack) {
				t.Fatalf("back normal = %v, %v", back, ok)
			}
		})
	}
}

func closeNormal(actual, expected [3]float64) bool {
	for index := range actual {
		if math.Abs(actual[index]-expected[index]) > 1e-9 {
			return false
		}
	}
	return true
}

func TestDrawWorldSignTextProjectsVisibleTextOntoBoard(t *testing.T) {
	const width, height = 240, 180
	fb := &Framebuffer{Width: width, Height: height, Color: make([]uint32, width*height), Depth: make([]float32, width*height)}
	for index := range fb.Depth {
		fb.Depth[index] = 100
	}
	camera := &Camera{X: .5, Y: 64.5, Z: 3, Yaw: 180, Pitch: 0, Fov: 70}
	state := inventory.SignBlockState(inventory.FirstSignItem, 0, 0, false, false)
	fb.DrawWorldSignText(NewCameraTransform(camera, width, height), world.BlockPos{Y: 64}, state, [4]string{"TEST", "世界"}, true, "black", false)
	drawn := 0
	for index, pixel := range fb.Color {
		if pixel>>24 != 0 && fb.Depth[index] < 100 {
			drawn++
		}
	}
	if drawn == 0 {
		t.Fatal("sign text did not draw any depth-tested pixels")
	}
}

func TestSignTextColorPaletteAndGlowingBrightness(t *testing.T) {
	if got := signTextColor("red"); got != 0xFFFF5555 {
		t.Fatalf("red sign ink = %#08x", got)
	}
	if got := signTextColor("invalid"); got != signTextColor("black") {
		t.Fatalf("unknown sign color fallback = %#08x", got)
	}
	if got, base := brightenSignInk(signTextColor("red")), signTextColor("red"); got == base || got&0xFF000000 != 0xFF000000 {
		t.Fatalf("glowing ink did not brighten while preserving alpha: %#08x", got)
	}
}
