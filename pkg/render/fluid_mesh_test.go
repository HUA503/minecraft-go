package render

import (
	"math"
	"testing"
)

func TestFluidMeshUsesJavaSourceSurfaceHeight(t *testing.T) {
	for _, blockID := range []int32{8, 10} {
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return blockID
			}
			return 0
		}, 0, 0, 0)
		if len(mesh.Vertices) != 24 {
			t.Fatalf("isolated fluid %d produced %d vertices, want 24", blockID, len(mesh.Vertices))
		}
		var topFound bool
		for _, vertex := range mesh.Vertices {
			if vertex.FaceIndex == 2 {
				topFound = true
				if math.Abs(float64(vertex.Y)-8.0/9.0) > 1e-6 {
					t.Fatalf("fluid %d top vertex Y = %f, want 8/9", blockID, vertex.Y)
				}
			}
		}
		if !topFound {
			t.Fatalf("isolated fluid %d has no top face", blockID)
		}
	}
}

func TestAdjacentAndStackedFluidsCullInternalFaces(t *testing.T) {
	for _, blocks := range []map[[3]int32]int32{
		{{0, 0, 0}: 8, {1, 0, 0}: 9},
		{{0, 0, 0}: 8, {0, 1, 0}: 9},
	} {
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			return blocks[[3]int32{x, y, z}]
		}, 0, 0, 0)
		if len(mesh.Vertices) != 40 {
			t.Fatalf("two connected fluid cells produced %d vertices, want 40", len(mesh.Vertices))
		}
		for _, vertex := range mesh.Vertices {
			if vertex.Y == 1 && (vertex.FaceIndex == 2 || vertex.FaceIndex == 3) {
				t.Fatal("stacked fluids emitted an internal horizontal face")
			}
		}
	}
}

func TestFluidTexturesUseOfficialAnimationFrameAssets(t *testing.T) {
	for _, tc := range []struct {
		ids         [2]int32
		still, flow string
	}{
		{ids: [2]int32{8, 9}, still: "water_still", flow: "water_flow"},
		{ids: [2]int32{10, 11}, still: "lava_still", flow: "lava_flow"},
	} {
		wantTop, ok := GetOfficialTextureFirstFrame("block", tc.still)
		if !ok {
			t.Fatalf("missing official %s texture", tc.still)
		}
		wantSide, ok := GetOfficialTextureFirstFrame("block", tc.flow)
		if !ok {
			t.Fatalf("missing official %s texture", tc.flow)
		}
		for _, id := range tc.ids {
			textures := Textures[id]
			if textures == nil || textures.Top != wantTop || textures.Bottom != wantTop || textures.Side != wantSide {
				t.Errorf("fluid %d textures do not use the first frames of %s and %s", id, tc.still, tc.flow)
			}
		}
	}
}
