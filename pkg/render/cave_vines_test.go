package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestCaveVinesMeshUsesBerryAndGrowthTextures(t *testing.T) {
	for _, tc := range []struct {
		state   int32
		texture int32
	}{
		{inventory.CaveVinesState(true, false), inventory.CaveVinesTextureHead},
		{inventory.CaveVinesState(true, true), inventory.CaveVinesTextureHeadLit},
		{inventory.CaveVinesState(false, false), inventory.CaveVinesTexturePlant},
		{inventory.CaveVinesState(false, true), inventory.CaveVinesTexturePlantLit},
	} {
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return tc.state
			}
			return inventory.ItemAir
		}, 0, 0, 0)
		if len(mesh.Vertices) != 8 || len(mesh.Indices) != 24 {
			t.Fatalf("state %d mesh has %d vertices and %d indices", tc.state, len(mesh.Vertices), len(mesh.Indices))
		}
		for _, vertex := range mesh.Vertices {
			if vertex.BlockID != tc.texture {
				t.Fatalf("state %d vertex texture=%d, want %d", tc.state, vertex.BlockID, tc.texture)
			}
		}
		if Textures[tc.texture] == nil {
			t.Errorf("cave vine texture %d was not loaded", tc.texture)
		}
	}
}
