package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestCrafterDirectionalTexturesUseBundledVanillaAssets(t *testing.T) {
	for _, name := range []string{"crafter_north", "crafter_east", "crafter_south", "crafter_west", "crafter_top", "crafter_bottom"} {
		if _, ok := GetOfficialTexture("block", name); !ok {
			t.Fatalf("missing bundled crafter texture %q", name)
		}
	}
	worldFaces := [...]inventory.CrafterFacing{
		inventory.PistonFacingEast, inventory.PistonFacingWest, inventory.PistonFacingUp,
		inventory.PistonFacingDown, inventory.PistonFacingSouth, inventory.PistonFacingNorth,
	}
	front, _ := GetOfficialTexture("block", "crafter_north")
	frontTexture := BlockTexture(front)
	for facing := inventory.PistonFacingDown; facing <= inventory.PistonFacingEast; facing++ {
		for _, triggered := range []bool{false, true} {
			state := inventory.CrafterBlockState(facing, triggered)
			textures := Textures[renderTextureID(state)]
			if textures == nil {
				t.Fatalf("state %d has no loaded textures", state)
			}
			if facing == inventory.PistonFacingUp {
				if textures.Top != frontTexture {
					t.Errorf("up-facing state %d top texture does not use crafter front", state)
				}
			} else if facing == inventory.PistonFacingDown {
				if textures.Bottom != frontTexture {
					t.Errorf("down-facing state %d bottom texture does not use crafter front", state)
				}
			} else {
				frontFace := -1
				for face, worldFacing := range worldFaces {
					if worldFacing == facing {
						frontFace = face
						break
					}
				}
				if frontFace < 0 || textures.SideFaces[frontFace] == nil || *textures.SideFaces[frontFace] != frontTexture {
					t.Errorf("facing %d state %d lacks the front texture on its face", facing, state)
				}
			}
		}
	}
	if Textures[inventory.ItemCrafter] == nil {
		t.Fatal("crafter item icon/block texture was not registered")
	}
}
