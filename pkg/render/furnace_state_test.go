package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestFurnaceTexturesTrackFacingAndLitState(t *testing.T) {
	for _, test := range []struct {
		itemID int32
		front  string
		lit    string
	}{
		{inventory.ItemFurnace, "furnace_front", "furnace_front_on"},
		{inventory.ItemSmoker, "smoker_front", "smoker_front_on"},
		{inventory.ItemBlastFurnace, "blast_furnace_front", "blast_furnace_front_on"},
	} {
		for facing := 0; facing < 4; facing++ {
			frontFace := [...]int{5, 0, 4, 1}[facing]
			for _, burning := range []bool{false, true} {
				state := inventory.FurnaceBlockState(test.itemID, facing, burning)
				textures := Textures[inventory.BlockTextureForState(state)]
				frontName := test.front
				if burning {
					frontName = test.lit
				}
				wantFront, frontOK := GetOfficialTexture("block", frontName)
				if !frontOK || textures == nil || textures.SideFaces[frontFace] == nil || *textures.SideFaces[frontFace] != BlockTexture(wantFront) {
					t.Errorf("furnace=%d facing=%d lit=%t front texture missing or incorrect", test.itemID, facing, burning)
					continue
				}
				for face, texture := range textures.SideFaces {
					if face != frontFace && texture != nil {
						t.Errorf("furnace=%d facing=%d lit=%t has an unexpected front texture on face %d", test.itemID, facing, burning, face)
					}
				}
			}
		}
	}
}
