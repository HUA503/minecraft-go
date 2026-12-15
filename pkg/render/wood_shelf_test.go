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

func TestWoodShelfSectionMeshUsesOpenRackGeometry(t *testing.T) {
	state := inventory.WoodShelfStateBase + (inventory.FirstWoodShelfItem-inventory.FirstWoodShelfItem)*4 + inventory.WoodShelfFacingNorth
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 2 && y == 3 && z == 4 {
			return state
		}
		return 0
	}, 0, 0, 0)
	if len(mesh.Vertices) != 3*6*4 {
		t.Fatalf("shelf mesh has %d vertices, want 72 for the back and two boards", len(mesh.Vertices))
	}
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID != inventory.FirstWoodShelfItem {
			t.Fatalf("shelf mesh texture block ID=%d", vertex.BlockID)
		}
		if vertex.X < 2 || vertex.X > 3 || vertex.Y < 3 || vertex.Y > 4 || vertex.Z < 4 || vertex.Z > 5 {
			t.Fatalf("shelf mesh vertex outside its block: %+v", vertex)
		}
	}
}
