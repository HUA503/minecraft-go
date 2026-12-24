package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestDispenserDirectionalTextures(t *testing.T) {
	worldFaces := [...]inventory.DispenserFacing{
		inventory.PistonFacingEast, inventory.PistonFacingWest, inventory.PistonFacingUp,
		inventory.PistonFacingDown, inventory.PistonFacingSouth, inventory.PistonFacingNorth,
	}
	for facing := inventory.PistonFacingDown; facing <= inventory.PistonFacingEast; facing++ {
		for _, triggered := range []bool{false, true} {
			state := inventory.DispenserBlockState(facing, triggered)
			for face, worldFacing := range worldFaces {
				name := "furnace_side"
				if face == 2 || face == 3 {
					name = "furnace_top"
				}
				if worldFacing == facing {
					name = "dispenser_front"
					if facing == inventory.PistonFacingUp || facing == inventory.PistonFacingDown {
						name = "dispenser_front_vertical"
					}
				}
				got, found := blockTextureFace(state, face)
				want, wantFound := GetOfficialTexture("block", name)
				if !found || !wantFound || got == nil || *got != BlockTexture(want) {
					t.Errorf("facing=%d triggered=%t face=%d texture mismatch for %s", facing, triggered, face, name)
				}
			}
		}
	}
}
