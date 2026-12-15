package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestChiseledBookshelfTexturesShowOccupiedSlotsAndFacing(t *testing.T) {
	empty, ok := GetOfficialTexture("block", "chiseled_bookshelf_empty")
	if !ok {
		t.Fatal("missing official empty bookshelf texture")
	}
	occupied, ok := GetOfficialTexture("block", "chiseled_bookshelf_occupied")
	if !ok {
		t.Fatal("missing official occupied bookshelf texture")
	}
	side, ok := GetOfficialTexture("block", "chiseled_bookshelf_side")
	if !ok {
		t.Fatal("missing official bookshelf side texture")
	}
	frontFaces := [...]int{5, 0, 4, 1}
	for facing := 0; facing < 4; facing++ {
		for mask := uint8(0); mask < 1<<inventory.ChiseledBookshelfSlotCount; mask++ {
			state := inventory.ChiseledBookshelfBlockState(facing, mask)
			if got := inventory.BlockTextureForState(state); got != state {
				t.Errorf("BlockTextureForState(%d)=%d", state, got)
			}
			front, ok := blockTextureFace(state, frontFaces[facing])
			if !ok {
				t.Fatalf("missing texture for facing=%d mask=%06b", facing, mask)
			}
			want := chiseledBookshelfFrontTexture(empty, occupied, mask)
			if *front != want {
				t.Errorf("front texture mismatch for facing=%d mask=%06b", facing, mask)
			}
			if mask == 0 && *front != BlockTexture(empty) {
				t.Errorf("empty mask for facing=%d does not match vanilla empty texture", facing)
			}
			if mask == (1<<inventory.ChiseledBookshelfSlotCount)-1 && *front != BlockTexture(occupied) {
				t.Errorf("full mask for facing=%d does not match vanilla occupied texture", facing)
			}
		}
		state := inventory.ChiseledBookshelfBlockState(facing, 1)
		for face := 0; face < 6; face++ {
			if face == frontFaces[facing] || face == 2 || face == 3 {
				continue
			}
			got, ok := blockTextureFace(state, face)
			if !ok || *got != BlockTexture(side) {
				t.Errorf("side face %d for facing %d does not use official side texture", face, facing)
			}
		}
	}
}

func TestBookVariantsAreInCreativeCatalogWithBundledIcons(t *testing.T) {
	for _, itemID := range []int32{inventory.ItemWrittenBook, inventory.ItemEnchantedBook} {
		definition, ok := inventory.ModernCreativeItemByID(itemID)
		if !ok {
			t.Fatalf("book item %d is not registered in the creative item table", itemID)
		}
		if got, found := inventory.ItemRegistryName(itemID); !found || got != definition.Name {
			t.Errorf("item %d registry name=(%q,%t), want %q", itemID, got, found, definition.Name)
		}
		if _, found := GetOfficialTexture("item", definition.Texture); !found {
			t.Errorf("book item %q is missing bundled icon %q", definition.Name, definition.Texture)
		}
		catalogued := false
		for _, item := range inventory.CreativeCatalog(definition.Category) {
			if item.ID == itemID {
				catalogued = true
				break
			}
		}
		if !catalogued {
			t.Errorf("book item %q is absent from category %d", definition.Name, definition.Category)
		}
	}
}
