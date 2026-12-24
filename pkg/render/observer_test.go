package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestObserverDirectionalTextures(t *testing.T) {
	worldFaces := [...]inventory.ObserverFacing{
		inventory.PistonFacingEast, inventory.PistonFacingWest, inventory.PistonFacingUp,
		inventory.PistonFacingDown, inventory.PistonFacingSouth, inventory.PistonFacingNorth,
	}
	for facing := inventory.PistonFacingDown; facing <= inventory.PistonFacingEast; facing++ {
		for _, powered := range []bool{false, true} {
			state := inventory.ObserverBlockState(facing, powered)
			for face := range worldFaces {
				name := "observer_side"
				if worldFaces[face] == facing {
					name = "observer_front"
				} else if worldFaces[face] == oppositePistonFacing(facing) {
					name = "observer_back"
					if powered {
						name = "observer_back_on"
					}
				}
				got, found := blockTextureFace(state, face)
				want, wantFound := GetOfficialTexture("block", name)
				if !found || !wantFound || got == nil || *got != BlockTexture(want) {
					t.Errorf("observer facing=%d powered=%t face=%d texture mismatch for %s", facing, powered, face, name)
				}
			}
		}
	}
}
