package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestLoomUsesBundledVanillaBlockTextures(t *testing.T) {
	definition, ok := inventory.ExtendedBlockByID(inventory.ItemLoom)
	if !ok {
		t.Fatal("loom has no extended block definition")
	}
	for _, name := range []string{definition.TextureTop, definition.TextureBottom, definition.TextureSide, definition.TextureItem} {
		if _, ok := GetOfficialTexture("block", name); !ok {
			t.Errorf("missing bundled loom texture %q", name)
		}
	}
	if Textures[inventory.ItemLoom] == nil {
		t.Fatal("loom block textures were not initialized")
	}
}
