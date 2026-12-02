package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestFunctionalWorkstationCatalogUsesBundledBlockTextures(t *testing.T) {
	for _, itemID := range []int32{
		inventory.ItemStonecutter,
		inventory.ItemCartographyTable,
		inventory.ItemFletchingTable,
		inventory.ItemSmithingTable,
	} {
		definition, ok := inventory.ExtendedBlockByID(itemID)
		if !ok {
			t.Fatalf("missing workstation block definition for item %d", itemID)
		}
		for _, textureName := range []string{definition.TextureTop, definition.TextureBottom, definition.TextureSide, definition.TextureItem} {
			if _, ok := GetOfficialTexture("block", textureName); !ok {
				t.Errorf("workstation %s references missing bundled texture %q", definition.Name, textureName)
			}
		}
		if got := GetOfficialItemTextureName(itemID); got != definition.TextureItem {
			t.Errorf("workstation %s item texture = %q, want %q", definition.Name, got, definition.TextureItem)
		}
	}
}
