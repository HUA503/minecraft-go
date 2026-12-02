package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestKelpUsesOfficialItemSpriteAndCrossedPlantMesh(t *testing.T) {
	if got := GetOfficialItemTextureName(inventory.ItemKelp); got != "kelp" {
		t.Fatalf("kelp item texture = %q, want kelp", got)
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemKelp); !ok {
		t.Fatal("official kelp item sprite is missing")
	}
	definition, ok := inventory.ExtendedBlockByID(inventory.ItemKelp)
	if !ok {
		t.Fatal("kelp block definition is missing")
	}
	if _, ok := GetOfficialTexture("block", definition.TextureSide); !ok {
		t.Fatalf("official kelp block texture %q is missing", definition.TextureSide)
	}
	if Textures[inventory.ItemKelp] == nil {
		t.Fatal("official kelp block texture was not loaded")
	}
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 0 && y == 0 && z == 0 {
			return inventory.ItemKelp
		}
		return inventory.ItemAir
	}, 0, 0, 0)
	if len(mesh.Vertices) != 8 || len(mesh.Indices) != 24 {
		t.Fatalf("kelp mesh has %d vertices/%d indices, want crossed planes 8/24", len(mesh.Vertices), len(mesh.Indices))
	}
}
