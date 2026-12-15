package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestCopperBulbStatesUseVanillaTexturesAndItemSprites(t *testing.T) {
	for oxidation := int32(0); oxidation < 4; oxidation++ {
		itemID := inventory.FirstCopperBulbItem + oxidation
		if _, ok := GetOfficialItemSprite(itemID); !ok {
			t.Errorf("copper bulb item %d has no official sprite", itemID)
		}
		for _, lit := range []bool{false, true} {
			for _, powered := range []bool{false, true} {
				state := inventory.CopperBulbBlockState(itemID, lit, powered)
				definition, ok := inventory.ExtendedBlockByID(inventory.BlockTextureForState(state))
				if !ok {
					t.Fatalf("copper bulb state %d has no render texture definition", state)
				}
				if _, ok := GetOfficialTexture("block", definition.TextureTop); !ok {
					t.Errorf("copper bulb state %d has no official top texture %q", state, definition.TextureTop)
				}
				if _, ok := GetOfficialTexture("block", definition.TextureSide); !ok {
					t.Errorf("copper bulb state %d has no official side texture %q", state, definition.TextureSide)
				}
			}
		}
	}
}
