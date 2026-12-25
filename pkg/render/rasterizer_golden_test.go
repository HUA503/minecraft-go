package render

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"testing"
)

func TestRasterizerPerspectiveLightingGolden(t *testing.T) {
	fb := NewFramebuffer(320, 240)
	fb.Clear(0xFF27415B)
	v0 := NewScreenVertex(ScreenPoint{X: 29.25, Y: 20.5, Depth: 3.75}, 0.03, 0.08, 1, 0, 0.61)
	v1 := NewScreenVertex(ScreenPoint{X: 298.5, Y: 73.125, Depth: 12.5}, 0.91, 0.14, 1, 0, 0.93)
	v2 := NewScreenVertex(ScreenPoint{X: 91.875, Y: 218.25, Depth: 6.25}, 0.27, 0.96, 1, 0, 0.72)
	fb.DrawVoxelTrianglePerspective(v0, v1, v2)

	hash := sha256.New()
	var encoded [8]byte
	for index, color := range fb.Color {
		binary.LittleEndian.PutUint32(encoded[:4], color)
		binary.LittleEndian.PutUint32(encoded[4:], math.Float32bits(float32(fb.Depth[index])))
		_, _ = hash.Write(encoded[:])
	}
	const want = "75fa30fff1f47874ed47c1478062f3447e80d9c1c40f01e1af13ff9fb0f93fee"
	if got := hash.Sum(nil); fmt.Sprintf("%x", got) != want {
		t.Fatalf("raster framebuffer sha256=%x, want %s", got, want)
	}
}
