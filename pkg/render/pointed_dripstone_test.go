package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestPointedDripstoneOfficialTexturesAndStateMesh(t *testing.T) {
	for _, down := range []bool{false, true} {
		for thickness := inventory.DripstoneTip; thickness <= inventory.DripstoneBase; thickness++ {
			for _, wet := range []bool{false, true} {
				state := inventory.PointedDripstoneBlockState(down, thickness, wet)
				if Textures[state] == nil {
					t.Errorf("pointed dripstone state %d texture %q is not registered", state, inventory.PointedDripstoneSegmentTexture(state))
				}
			}
		}
	}
	state := inventory.PointedDripstoneBlockState(false, inventory.DripstoneTip, false)
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 4 && y == 64 && z == 4 {
			return state
		}
		return 0
	}, 0, 64, 0)
	if len(mesh.Vertices) == 0 {
		t.Fatal("pointed dripstone state produced no section mesh")
	}
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID != state {
			t.Fatalf("pointed dripstone vertex uses texture ID %d, want state texture %d", vertex.BlockID, state)
		}
	}
}
