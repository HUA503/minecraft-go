package render

import (
	"math"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestFluidMeshUsesJavaSourceSurfaceHeight(t *testing.T) {
	for _, tc := range []struct {
		blockID int32
		height  float64
	}{
		{8, 8.0 / 9.0},
		{inventory.FluidBlockState(false, 1), 7.0 / 9.0},
		{inventory.FluidBlockState(false, 7), 1.0 / 9.0},
		{inventory.FluidBlockState(false, 8), 1},
		{10, 8.0 / 9.0},
	} {
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return tc.blockID
			}
			return 0
		}, 0, 0, 0)
		if len(mesh.Vertices) != 24 {
			t.Fatalf("isolated fluid %d produced %d vertices, want 24", tc.blockID, len(mesh.Vertices))
		}
		var topFound bool
		for _, vertex := range mesh.Vertices {
			if vertex.FaceIndex == 2 {
				topFound = true
				if math.Abs(float64(vertex.Y)-tc.height) > 1e-6 {
					t.Fatalf("fluid %d top vertex Y = %f, want %f", tc.blockID, vertex.Y, tc.height)
				}
			}
		}
		if !topFound {
			t.Fatalf("isolated fluid %d has no top face", tc.blockID)
		}
	}
}

func TestAdjacentAndStackedFluidsCullInternalFaces(t *testing.T) {
	for _, blocks := range []map[[3]int32]int32{
		{{0, 0, 0}: inventory.FluidBlockState(false, 4), {1, 0, 0}: inventory.FluidBlockState(false, 4)},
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

func TestFluidMeshBlendsUnevenFluidCornersAcrossSharedEdge(t *testing.T) {
	blocks := map[[3]int32]int32{
		{0, 0, 0}: inventory.FluidBlockState(false, 0),
		{1, 0, 0}: inventory.FluidBlockState(false, 1),
	}
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		return blocks[[3]int32{x, y, z}]
	}, 0, 0, 0)
	minY, maxY := float32(2), float32(-1)
	var sharedEdge []float32
	var internalSideVertices int
	for _, vertex := range mesh.Vertices {
		if vertex.FaceIndex == 2 {
			if vertex.Y < minY {
				minY = vertex.Y
			}
			if vertex.Y > maxY {
				maxY = vertex.Y
			}
			if vertex.X == 1 {
				sharedEdge = append(sharedEdge, vertex.Y)
			}
		}
		if vertex.FaceIndex == 0 && vertex.X == 1 || vertex.FaceIndex == 1 && vertex.X == 1 {
			internalSideVertices++
		}
	}
	if len(sharedEdge) != 4 {
		t.Fatalf("shared fluid edge has %d top vertices, want 4", len(sharedEdge))
	}
	for i := 0; i < len(sharedEdge); i += 2 {
		if math.Abs(float64(sharedEdge[i]-sharedEdge[i+1])) > 1e-6 {
			t.Fatalf("neighboring fluid tops disagree at shared corner: %v", sharedEdge)
		}
	}
	if internalSideVertices != 0 || math.Abs(float64(minY)-7.0/9.0) > 1e-6 || math.Abs(float64(maxY)-8.0/9.0) > 1e-6 {
		t.Fatalf("uneven fluid surface span=%f..%f internal-side-vertices=%d, want sloped tops 7/9..8/9 and no shared vertical wall", minY, maxY, internalSideVertices)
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

func TestFluidTextureSamplingAdvancesOfficialAnimationFrames(t *testing.T) {
	previousTick := fluidAnimationTick.Load()
	defer SetFluidAnimationTick(previousTick)

	for _, tc := range []struct {
		name     string
		blockID  int32
		face     int
		nextTick int64
	}{
		{name: "still water", blockID: 8, face: 2, nextTick: 2},
		{name: "flowing water", blockID: 8, face: 0, nextTick: 1},
		{name: "still lava", blockID: 10, face: 2, nextTick: 2},
		{name: "flowing lava", blockID: 10, face: 0, nextTick: 3},
	} {
		SetFluidAnimationTick(0)
		first, ok := blockTextureFace(tc.blockID, tc.face)
		if !ok || first == nil {
			t.Fatalf("%s animation has no first frame", tc.name)
		}
		firstFrame := *first
		SetFluidAnimationTick(tc.nextTick)
		second, ok := blockTextureFace(tc.blockID, tc.face)
		if !ok || second == nil || *second == firstFrame {
			t.Errorf("%s did not advance to a distinct official frame at tick %d", tc.name, tc.nextTick)
		}
	}
}

func TestFluidAnimationMetadataControlsFrameOrderAndDuration(t *testing.T) {
	previousTick := fluidAnimationTick.Load()
	defer SetFluidAnimationTick(previousTick)
	stillDuration, stillOrder := GetOfficialTextureAnimationMetadata("block", "lava_still")
	if stillDuration != 2 || len(stillOrder) != 38 || stillOrder[20] != 18 || stillOrder[37] != 1 {
		t.Fatalf("lava still animation metadata duration/order = %d/%v, want 2 ticks and ping-pong sequence", stillDuration, stillOrder)
	}
	flowDuration, flowOrder := GetOfficialTextureAnimationMetadata("block", "lava_flow")
	if flowDuration != 3 || len(flowOrder) != 0 {
		t.Fatalf("lava flow animation metadata duration/order = %d/%v, want 3 ticks and implicit sequential frames", flowDuration, flowOrder)
	}

	SetFluidAnimationTick(40) // sequence frame 20 should point back at image frame 18.
	got, ok := blockTextureFace(10, 2)
	if !ok || got == nil || *got != fluidAnimations[10].still[18] {
		t.Fatal("lava still animation ignored its explicit ping-pong frame order")
	}
}
