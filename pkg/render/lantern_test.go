package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestLanternOfficialAssetsAndPlacedModels(t *testing.T) {
	for _, test := range []struct {
		id      int32
		texture string
	}{
		{inventory.ItemLantern, "lantern"},
		{inventory.ItemSoulLantern, "soul_lantern"},
		{inventory.ItemCopperLantern, "copper_lantern"},
	} {
		if got := GetOfficialItemTextureName(test.id); got != test.texture {
			t.Errorf("item %d texture = %q, want %q", test.id, got, test.texture)
		}
		if _, ok := GetOfficialItemSprite(test.id); !ok || Textures[test.id] == nil {
			t.Errorf("lantern item/block texture %q is missing", test.texture)
		}
		for _, hanging := range []bool{false, true} {
			state := inventory.LanternBlockState(test.id, hanging, false)
			mesh := BuildSectionMesh(func(x, y, z int32) int32 {
				if x == 0 && y == 0 && z == 0 {
					return state
				}
				return inventory.ItemAir
			}, 0, 0, 0)
			if len(mesh.Vertices) < 72 || len(mesh.Indices) < 108 {
				t.Errorf("lantern %q hanging=%v mesh has %d vertices/%d indices", test.texture, hanging, len(mesh.Vertices), len(mesh.Indices))
			}
			for _, vertex := range mesh.Vertices {
				if vertex.BlockID != test.id {
					t.Errorf("lantern mesh used texture ID %d, want %d", vertex.BlockID, test.id)
					break
				}
			}
		}
	}
}
