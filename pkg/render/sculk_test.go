package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestSculkBlockUsesBundledTextureAndFullCubeMesh(t *testing.T) {
	if got := GetOfficialItemTextureName(inventory.ItemSculk); got != "sculk" {
		t.Fatalf("sculk item texture=%q", got)
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemSculk); !ok || Textures[inventory.ItemSculk] == nil {
		t.Fatal("sculk item sprite or block texture is missing")
	}
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 0 && y == 0 && z == 0 {
			return inventory.ItemSculk
		}
		return inventory.ItemAir
	}, 0, 0, 0)
	if len(mesh.Vertices) != 24 || len(mesh.Indices) != 36 {
		t.Fatalf("isolated sculk mesh has %d vertices/%d indices, want a six-face cube", len(mesh.Vertices), len(mesh.Indices))
	}
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID != inventory.ItemSculk {
			t.Fatalf("sculk mesh vertex uses block texture ID %d", vertex.BlockID)
		}
	}
}
