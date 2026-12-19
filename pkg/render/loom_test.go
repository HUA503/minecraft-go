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
	frontFaces := [...]int{5, 0, 4, 1} // north, east, south, west
	front, _ := GetOfficialTexture("block", definition.TextureItem)
	wantFront := BlockTexture(front)
	for facing := inventory.LoomFacingNorth; facing <= inventory.LoomFacingWest; facing++ {
		state := inventory.LoomBlockState(facing)
		face, ok := blockTextureFace(state, frontFaces[facing])
		if !ok || *face != wantFront {
			t.Errorf("loom facing=%d front face does not use %s", facing, definition.TextureItem)
		}
		if inventory.BlockTextureForState(state) != state {
			t.Errorf("loom facing=%d texture ID lost its state", facing)
		}
	}
}
