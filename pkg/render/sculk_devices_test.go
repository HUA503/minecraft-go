package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestSculkDevicesUseBundledBlockTexturesAndItemSprites(t *testing.T) {
	for _, itemID := range []int32{
		inventory.ItemSculkCatalyst,
		inventory.ItemSculkShrieker,
		inventory.ItemSculkSensor,
		inventory.ItemCalibratedSculkSensor,
	} {
		definition, ok := inventory.ExtendedBlockByID(itemID)
		if !ok {
			t.Fatalf("block %d has no extended definition", itemID)
		}
		for _, name := range []string{definition.TextureTop, definition.TextureBottom, definition.TextureSide, definition.TextureItem} {
			if _, ok := GetOfficialTexture("block", name); !ok {
				t.Errorf("%s has no bundled block texture %q", definition.Name, name)
			}
		}
		if _, ok := GetOfficialItemSprite(itemID); !ok {
			t.Errorf("%s has no creative item sprite", definition.Name)
		}
		if Textures[itemID] == nil {
			t.Errorf("%s has no loaded block texture", definition.Name)
		}
	}
}
