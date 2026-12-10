package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestIcicleOfficialTexturesAndCrossedModel(t *testing.T) {
	if _, ok := GetOfficialTexture("item", "icicle"); !ok {
		t.Fatal("official icicle item texture is missing")
	}
	for _, texture := range []string{"icicle_base", "icicle_frustum", "icicle_middle", "icicle_tip", "icicle_tip_merge"} {
		if _, ok := GetOfficialTexture("block", texture); !ok {
			t.Errorf("official block texture %q is missing", texture)
		}
	}
	for _, down := range []bool{false, true} {
		for thickness := inventory.DripstoneTip; thickness <= inventory.DripstoneBase; thickness++ {
			for _, attached := range []bool{false, true} {
				state := inventory.IcicleBlockState(down, thickness, attached)
				if Textures[state] == nil {
					t.Errorf("state %d segment texture %q is not registered", state, inventory.IcicleSegmentTexture(state))
				}
			}
		}
	}
	state := inventory.IcicleBlockState(true, inventory.DripstoneMiddle, false)
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 4 && y == 64 && z == 4 {
			return state
		}
		return 0
	}, 0, 64, 0)
	if len(mesh.Vertices) != 8 || len(mesh.Indices) != 12 {
		t.Fatalf("crossed icicle mesh has %d vertices and %d indices, want 8/12", len(mesh.Vertices), len(mesh.Indices))
	}
	var sawFirstDiagonal, sawSecondDiagonal bool
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID != state || vertex.FaceIndex != 6 {
			t.Fatalf("icicle vertex = %+v, want cutout texture state %d and cross face", vertex, state)
		}
		if vertex.X < 4.05 || vertex.X > 4.95 || vertex.Z < 4.05 || vertex.Z > 4.95 {
			t.Fatalf("icicle vertex exceeds the rotated vanilla model bounds: %+v", vertex)
		}
		if vertex.X == vertex.Z {
			sawFirstDiagonal = true
		}
		if vertex.X+vertex.Z == 9 {
			sawSecondDiagonal = true
		}
	}
	if !sawFirstDiagonal || !sawSecondDiagonal {
		t.Fatalf("icicle model is missing the two diagonal planes: first=%t second=%t", sawFirstDiagonal, sawSecondDiagonal)
	}
}
