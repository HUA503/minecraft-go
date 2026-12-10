package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestModernNaturalEggOfficialTexturesAndMeshes(t *testing.T) {
	for _, tc := range []struct {
		id       int32
		itemName string
		blockTex string
	}{
		{inventory.ItemFrogspawn, "frogspawn", "frogspawn"},
		{inventory.ItemSnifferEgg, "sniffer_egg", "sniffer_egg_not_cracked_top"},
		{inventory.ItemDriedGhast, "dried_ghast_hydration_0_north", "dried_ghast_hydration_0_north"},
	} {
		if got := GetOfficialItemTextureName(tc.id); got != tc.itemName {
			t.Errorf("item %d texture=%q, want %q", tc.id, got, tc.itemName)
		}
		if sprite, ok := GetOfficialItemSprite(tc.id); !ok || sprite == ([16][16]uint32{}) {
			t.Errorf("item %d has no visible bundled item sprite", tc.id)
		}
		if Textures[tc.id] == nil {
			t.Errorf("block %d texture was not loaded", tc.id)
		}
		if _, ok := GetOfficialTexture("block", tc.blockTex); !ok {
			t.Errorf("bundled block texture %q is missing", tc.blockTex)
		}
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return tc.id
			}
			return 0
		}, 0, 0, 0)
		if len(mesh.Vertices) < 4 || len(mesh.Indices) < 6 {
			t.Errorf("block %d mesh has %d vertices/%d indices", tc.id, len(mesh.Vertices), len(mesh.Indices))
		}
	}
}
