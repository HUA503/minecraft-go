package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestSmallDripleafTexturesAndHalfMeshes(t *testing.T) {
	for _, textureID := range []int32{
		inventory.SmallDripleafStemTopTextureID,
		inventory.SmallDripleafStemBottomTextureID,
		inventory.SmallDripleafSideTextureID,
		inventory.SmallDripleafTopTextureID,
	} {
		if Textures[textureID] == nil {
			t.Fatalf("small dripleaf texture %d was not loaded", textureID)
		}
	}
	for facing := 0; facing < 4; facing++ {
		for _, upper := range []bool{false, true} {
			state := inventory.SmallDripleafBlockState(facing, upper, false)
			mesh := BuildSectionMesh(func(x, y, z int32) int32 {
				if x == 1 && y == 1 && z == 1 {
					return state
				}
				return 0
			}, 0, 0, 0)
			if len(mesh.Vertices) < 8 || len(mesh.Indices) < 12 {
				t.Fatalf("facing=%d upper=%t mesh too small: vertices=%d indices=%d", facing, upper, len(mesh.Vertices), len(mesh.Indices))
			}
			wantTexture := inventory.SmallDripleafSideTextureID
			if upper {
				wantTexture = inventory.SmallDripleafTopTextureID
			}
			found := false
			for _, vertex := range mesh.Vertices {
				if vertex.BlockID == wantTexture {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("facing=%d upper=%t mesh does not use texture %d", facing, upper, wantTexture)
			}
		}
	}
}
