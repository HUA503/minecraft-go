package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestJava263WoodShelfItemsHaveOfficialTextures(t *testing.T) {
	for _, shelf := range inventory.WoodShelfItemDefinitions() {
		definition, ok := inventory.ExtendedBlockByID(shelf)
		if !ok {
			t.Fatalf("missing shelf block definition for %d", shelf)
		}
		if _, ok := GetOfficialTexture("block", definition.TextureItem); !ok {
			t.Errorf("missing bundled vanilla texture %q for %s", definition.TextureItem, definition.Name)
		}
		if _, ok := GetOfficialItemSprite(shelf); !ok {
			t.Errorf("shelf %s has no creative inventory sprite", definition.Name)
		}
	}
}
