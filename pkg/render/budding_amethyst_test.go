package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestBuddingAmethystUsesOfficialTextureAndFullCubeMesh(t *testing.T) {
	definition, ok := inventory.ExtendedBlockByID(inventory.ItemBuddingAmethyst)
	if !ok {
		t.Fatal("budding amethyst block definition is missing")
	}
	for _, face := range []struct{ name, texture string }{
		{"top", definition.TextureTop}, {"bottom", definition.TextureBottom}, {"side", definition.TextureSide},
	} {
		if _, ok := GetOfficialTexture("block", face.texture); !ok {
			t.Fatalf("budding amethyst %s texture %q is missing from bundled vanilla assets", face.name, face.texture)
		}
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemBuddingAmethyst); !ok {
		t.Fatal("budding amethyst has no inventory icon")
	}
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 1 && y == 2 && z == 3 {
			return inventory.ItemBuddingAmethyst
		}
		return 0
	}, 0, 0, 0)
	if len(mesh.Vertices) != 24 || len(mesh.Indices) != 36 {
		t.Fatalf("budding amethyst isolated mesh = %d vertices/%d indices, want 24/36", len(mesh.Vertices), len(mesh.Indices))
	}
}
