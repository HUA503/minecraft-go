package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestAmethystBudVariantsUseOfficialTexturesAndPartialModels(t *testing.T) {
	variants := []int32{
		inventory.ItemSmallAmethystBud, inventory.ItemMediumAmethystBud,
		inventory.ItemLargeAmethystBud, inventory.ItemAmethystCluster,
	}
	for _, itemID := range variants {
		definition, ok := inventory.ExtendedBlockByID(itemID)
		if !ok {
			t.Fatalf("amethyst block %d has no definition", itemID)
		}
		if _, ok := GetOfficialTexture("block", definition.TextureItem); !ok {
			t.Errorf("amethyst item %s has no bundled vanilla texture %q", definition.Name, definition.TextureItem)
		}
		if _, ok := GetOfficialItemSprite(itemID); !ok {
			t.Errorf("amethyst item %s has no inventory sprite", definition.Name)
		}
		state := inventory.AmethystBudBlockState(itemID, inventory.AmethystBudUp, false)
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 4 && y == 64 && z == 4 {
				return state
			}
			return 0
		}, 0, 64, 0)
		if len(mesh.Vertices) == 0 || len(mesh.Indices) == 0 {
			t.Fatalf("amethyst state %d produced no mesh", state)
		}
		var minY, maxY float32 = 999, -999
		for _, vertex := range mesh.Vertices {
			if vertex.BlockID != itemID {
				t.Fatalf("state %d rendered with texture ID %d, want item texture %d", state, vertex.BlockID, itemID)
			}
			if vertex.Y < minY {
				minY = vertex.Y
			}
			if vertex.Y > maxY {
				maxY = vertex.Y
			}
		}
		box, _ := inventory.AmethystBudModelBox(state)
		if minY != 64+box.MinY || maxY != 64+box.MaxY {
			t.Errorf("state %d mesh vertical extent = %v..%v, want %v..%v", state, minY, maxY, 64+box.MinY, 64+box.MaxY)
		}
	}
}
