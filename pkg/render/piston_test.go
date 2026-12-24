package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestPistonTexturesFollowAllSixBlockFacings(t *testing.T) {
	worldFaces := [...]inventory.PistonFacing{
		inventory.PistonFacingEast, inventory.PistonFacingWest, inventory.PistonFacingUp,
		inventory.PistonFacingDown, inventory.PistonFacingSouth, inventory.PistonFacingNorth,
	}
	for _, itemID := range []int32{inventory.ItemPiston, inventory.ItemStickyPiston} {
		definition, ok := inventory.ExtendedBlockByID(itemID)
		if !ok {
			t.Fatalf("missing piston definition for %d", itemID)
		}
		for facing := inventory.PistonFacingDown; facing <= inventory.PistonFacingEast; facing++ {
			state := inventory.PistonBlockState(itemID, facing)
			for face := 0; face < 6; face++ {
				texture, found := blockTextureFace(state, face)
				if !found || texture == nil {
					t.Fatalf("missing texture for piston=%d facing=%d face=%d", itemID, facing, face)
				}
				name := "piston_side"
				if worldFaces[face] == facing {
					name = definition.TextureTop
				} else if worldFaces[face] == oppositePistonFacing(facing) {
					name = definition.TextureBottom
				}
				want, ok := GetOfficialTexture("block", name)
				if !ok || *texture != BlockTexture(want) {
					t.Errorf("piston=%d facing=%d face=%d texture mismatch for %s", itemID, facing, face, name)
				}
			}
		}
	}
}
