package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestHoneyBlockUsesOfficialFacesAndSolidCubeMesh(t *testing.T) {
	if _, ok := GetOfficialItemSprite(inventory.ItemHoneyBlock); !ok {
		t.Fatal("honey block item sprite is missing")
	}
	texture := Textures[inventory.ItemHoneyBlock]
	if texture == nil || texture.Top == (BlockTexture{}) || texture.Bottom == (BlockTexture{}) || texture.Side == (BlockTexture{}) {
		t.Fatal("official honey block top, bottom or side texture was not loaded")
	}
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 0 && y == 0 && z == 0 {
			return inventory.ItemHoneyBlock
		}
		return inventory.ItemAir
	}, 0, 0, 0)
	if len(mesh.Vertices) != 24 || len(mesh.Indices) != 36 {
		t.Fatalf("honey block mesh has %d vertices/%d indices, want full cube 24/36", len(mesh.Vertices), len(mesh.Indices))
	}
}
