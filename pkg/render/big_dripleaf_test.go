package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestBigDripleafUsesStateTexturesAndPlantGeometry(t *testing.T) {
	for _, textureID := range []int32{
		inventory.BigDripleafStemTextureID, inventory.BigDripleafSideTextureID,
		inventory.BigDripleafTopTextureID, inventory.BigDripleafTipTextureID,
	} {
		if Textures[textureID] == nil {
			t.Errorf("big dripleaf texture %d not loaded", textureID)
		}
	}
	stem := inventory.BigDripleafStemBlockState(1, false)
	head := inventory.BigDripleafHeadBlockState(1, inventory.BigDripleafTiltPartial, false)
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		switch {
		case x == 4 && y == 4 && z == 4:
			return stem
		case x == 5 && y == 4 && z == 4:
			return head
		default:
			return inventory.ItemAir
		}
	}, 0, 0, 0)
	if len(mesh.Vertices) == 0 || len(mesh.Indices) == 0 {
		t.Fatal("big dripleaf produced no mesh")
	}
	foundStem, foundHead := false, false
	for _, vertex := range mesh.Vertices {
		foundStem = foundStem || vertex.BlockID == inventory.BigDripleafStemTextureID
		foundHead = foundHead || vertex.BlockID == inventory.BigDripleafTopTextureID
		if vertex.X < 4 || vertex.X > 6 || vertex.Y < 4 || vertex.Y > 5 || vertex.Z < 4 || vertex.Z > 5 {
			t.Errorf("big dripleaf mesh vertex escaped its block footprint: %+v", vertex)
			break
		}
	}
	if !foundStem || !foundHead {
		t.Fatalf("mesh textures stem=%t leaf=%t", foundStem, foundHead)
	}
}
