package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestSeagrassUsesOfficialTextureAndCrossedPlantMesh(t *testing.T) {
	if _, ok := GetOfficialItemSprite(inventory.ItemSeagrass); !ok {
		t.Fatal("official seagrass item sprite is missing")
	}
	if Textures[inventory.ItemSeagrass] == nil {
		t.Fatal("official seagrass block texture was not loaded")
	}
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 0 && y == 0 && z == 0 {
			return inventory.ItemSeagrass
		}
		return inventory.ItemAir
	}, 0, 0, 0)
	if len(mesh.Vertices) != 8 || len(mesh.Indices) != 24 {
		t.Fatalf("seagrass mesh has %d vertices/%d indices, want crossed planes 8/24", len(mesh.Vertices), len(mesh.Indices))
	}
}
