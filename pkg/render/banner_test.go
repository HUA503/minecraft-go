package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestColoredBannerStatesRenderOrientedClothAndHaveIcons(t *testing.T) {
	for color := int32(0); color < 16; color++ {
		itemID := inventory.FirstColoredBannerItem + color
		if _, ok := GetOfficialItemSprite(itemID); !ok {
			t.Errorf("banner item %d has no icon", itemID)
		}
		textureID := inventory.ColoredBannerTextureID(itemID)
		if Textures[textureID] == nil {
			t.Fatalf("banner item %d world cloth texture %d is missing", itemID, textureID)
		}
		for _, state := range []int32{
			inventory.ColoredBannerBlockState(itemID, 0, false, 0),
			inventory.ColoredBannerBlockState(itemID, 8, false, 0),
			inventory.ColoredBannerBlockState(itemID, 0, true, inventory.SignFacingNorth),
			inventory.ColoredBannerBlockState(itemID, 0, true, inventory.SignFacingEast),
		} {
			mesh := BuildSectionMeshAtOrigin(func(x, y, z int32) int32 {
				if x == 4 && y == 8 && z == 4 {
					return state
				}
				return 0
			}, 0, 0, 0)
			if len(mesh.Vertices) < 8 {
				t.Errorf("banner state %d generated only %d vertices", state, len(mesh.Vertices))
				continue
			}
			foundTexture := false
			for _, vertex := range mesh.Vertices {
				if vertex.BlockID == textureID {
					foundTexture = true
					break
				}
			}
			if !foundTexture {
				t.Errorf("banner state %d mesh does not use its color texture %d", state, textureID)
			}
		}
	}
}

func TestColoredBannerIconsHaveAllDistinctDyeColors(t *testing.T) {
	icons := make(map[[16][16]uint32]struct{})
	for color := int32(0); color < 16; color++ {
		sprite, _ := GetOfficialItemSprite(inventory.FirstColoredBannerItem + color)
		icons[sprite] = struct{}{}
	}
	if len(icons) != 16 {
		t.Fatalf("colored banner icon variants=%d, want 16", len(icons))
	}
}
