package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestInfestedBlockIconsUseVanillaHostTextures(t *testing.T) {
	for _, test := range []struct {
		id      int32
		texture string
	}{
		{17300, "stone"},
		{17301, "cobblestone"},
		{17302, "stone_bricks"},
		{17303, "mossy_stone_bricks"},
		{17304, "cracked_stone_bricks"},
		{17305, "chiseled_stone_bricks"},
		{17306, "deepslate"},
	} {
		if got := GetOfficialItemTextureName(test.id); got != test.texture {
			t.Errorf("item %d texture=%q, want %q", test.id, got, test.texture)
		}
		if _, ok := GetOfficialTexture("block", test.texture); !ok {
			t.Errorf("vanilla block texture %q is missing", test.texture)
		}
		if _, ok := GetOfficialItemSprite(test.id); !ok || Textures[test.id] == nil {
			t.Errorf("infested block %d has no creative icon", test.id)
		}
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return test.id
			}
			return inventory.ItemAir
		}, 0, 0, 0)
		if len(mesh.Vertices) != 24 || len(mesh.Indices) != 36 {
			t.Errorf("infested block %d mesh has %d vertices/%d indices, want 24/36", test.id, len(mesh.Vertices), len(mesh.Indices))
		}
	}
}
