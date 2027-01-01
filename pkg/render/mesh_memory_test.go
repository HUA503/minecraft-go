package render

import (
	"math"
	"testing"
	"unsafe"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestVertexStaysCompactForLargeChunkMeshes(t *testing.T) {
	if size := unsafe.Sizeof(Vertex{}); size > 28 {
		t.Fatalf("mesh vertex size = %d bytes, want at most 28 bytes", size)
	}
}

func TestLightingMultiplierQuantizationPreservesRenderPrecision(t *testing.T) {
	for _, want := range []float32{0, 0.5, 0.6, 0.65, 0.8, 0.9, 0.95, 1} {
		got := DecodeLightingMultiplier(encodeLightingMultiplier(want))
		if difference := math.Abs(float64(got - want)); difference > 0.5/float64(maxLightingMultiplier) {
			t.Errorf("lighting multiplier %.6f decoded as %.8f (error %.8f)", want, got, difference)
		}
	}
	for _, test := range []struct {
		input, want float32
	}{{-1, 0}, {2, 1}, {float32(math.NaN()), 0}, {float32(math.Inf(1)), 1}} {
		got := DecodeLightingMultiplier(encodeLightingMultiplier(test.input))
		if got != test.want {
			t.Errorf("out-of-range light %v decoded as %v, want %v", test.input, got, test.want)
		}
	}
}

func TestCommonSolidCubeFastPathKeepsVisibleFaces(t *testing.T) {
	for _, blockID := range []int32{
		inventory.ItemStone, inventory.ItemGrass, inventory.ItemDirt, inventory.ItemCobblestone,
		inventory.ItemOakPlanks, inventory.ItemOakLog, inventory.ItemIronBlock,
		inventory.ItemObsidian, inventory.ItemHayBale, inventory.ItemSeaLantern,
	} {
		if !isCommonSolidCube(blockID) || !IsOpaqueCube(blockID) {
			t.Errorf("fast-path block %d is not an opaque full cube", blockID)
			continue
		}
		getOne := func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return blockID
			}
			return 0
		}
		one := BuildSectionMesh(getOne, 0, 0, 0)
		if len(one.Vertices) != 24 || len(one.Indices) != 36 {
			t.Errorf("single block %d mesh has %d vertices and %d indices, want 24 and 36", blockID, len(one.Vertices), len(one.Indices))
		}
		for _, vertex := range one.Vertices {
			if vertex.BlockID != blockID {
				t.Errorf("single block %d emitted vertex with texture block %d", blockID, vertex.BlockID)
				break
			}
		}

		getPair := func(x, y, z int32) int32 {
			if y == 0 && z == 0 && (x == 0 || x == 1) {
				return blockID
			}
			return 0
		}
		pair := BuildSectionMesh(getPair, 0, 0, 0)
		if len(pair.Vertices) != 40 || len(pair.Indices) != 60 {
			t.Errorf("adjacent blocks %d mesh has %d vertices and %d indices, want 40 and 60", blockID, len(pair.Vertices), len(pair.Indices))
		}
	}
}
