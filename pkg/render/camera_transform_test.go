package render

import (
	"math"
	"testing"
)

func TestCameraTransformMatchesCameraPointAndProjection(t *testing.T) {
	cases := []struct {
		name   string
		camera Camera
		width  int
		height int
	}{
		{name: "default view", camera: Camera{X: 8, Y: 66.62, Z: 8, Yaw: 0, Pitch: 0, Fov: 70}, width: 800, height: 600},
		{name: "rotated odd framebuffer", camera: Camera{X: -12.5, Y: 72, Z: 31, Yaw: 135, Pitch: -28, Fov: 90}, width: 641, height: 479},
		{name: "narrow field of view", camera: Camera{X: 0.25, Y: -20, Z: 0.75, Yaw: -73, Pitch: 41, Fov: 35}, width: 1280, height: 720},
	}
	points := [][3]float64{{0, 0, 0}, {8.5, 65, 10.25}, {-20.75, 90.5, 44}}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			transform := NewCameraTransform(&tc.camera, tc.width, tc.height)
			for _, point := range points {
				vx, vy, vz := tc.camera.ToViewSpace(point[0], point[1], point[2])
				gotX, gotY, gotZ := transform.ToViewSpace(point[0], point[1], point[2])
				if !nearlyEqual(gotX, vx) || !nearlyEqual(gotY, vy) || !nearlyEqual(gotZ, vz) {
					t.Fatalf("view transform at %v = (%g, %g, %g), want (%g, %g, %g)", point, gotX, gotY, gotZ, vx, vy, vz)
				}
				want := tc.camera.ProjectViewToScreen(vx, vy, vz, tc.width, tc.height)
				got := transform.ProjectViewToScreen(gotX, gotY, gotZ)
				if math.Abs(float64(got.X-want.X)) > 1e-4 || math.Abs(float64(got.Y-want.Y)) > 1e-4 || got.Depth != want.Depth {
					t.Fatalf("projection at %v = %+v, want %+v", point, got, want)
				}
			}
		})
	}
}

func nearlyEqual(a, b float64) bool {
	return math.Abs(a-b) <= 1e-12*math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
}
