package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestSulfurSpikeOfficialTexturesAndTaperedMesh(t *testing.T) {
	for _, down := range []bool{false, true} {
		for thickness := inventory.DripstoneTip; thickness <= inventory.DripstoneBase; thickness++ {
			for _, wet := range []bool{false, true} {
				state := inventory.SulfurSpikeBlockState(down, thickness, wet)
				if Textures[state] == nil {
					t.Errorf("sulfur spike state %d texture %q is not registered", state, inventory.SulfurSpikeSegmentTexture(state))
				}
			}
		}
	}
	state := inventory.SulfurSpikeBlockState(false, inventory.DripstoneTip, false)
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 4 && y == 64 && z == 4 {
			return state
		}
		return 0
	}, 0, 64, 0)
	if len(mesh.Vertices) != 24 {
		t.Fatalf("isolated spike has %d vertices, want six tapered faces", len(mesh.Vertices))
	}
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID != inventory.BlockTextureForState(state) {
			t.Fatalf("spike vertex texture ID %d", vertex.BlockID)
		}
	}
}

func TestSulfurSpikeDoesNotCullFacesAgainstDifferentSpikeFamily(t *testing.T) {
	sulfur := inventory.SulfurSpikeBlockState(false, inventory.DripstoneMiddle, false)
	pointed := inventory.PointedDripstoneBlockState(false, inventory.DripstoneMiddle, false)
	meshFor := func(below int32) *Mesh {
		return BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 4 && y == 64 && z == 4 {
				return sulfur
			}
			if x == 4 && y == 63 && z == 4 {
				return below
			}
			return 0
		}, 0, 64, 0)
	}
	open := meshFor(0)
	otherFamily := meshFor(pointed)
	if len(otherFamily.Vertices) != len(open.Vertices) {
		t.Fatalf("sulfur spike culled a face against pointed dripstone: vertices=%d, open=%d", len(otherFamily.Vertices), len(open.Vertices))
	}
}
