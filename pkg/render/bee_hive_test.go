package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestBeeNestAndBeehiveTexturesTrackFacingAndHoney(t *testing.T) {
	for _, tc := range []struct {
		itemID int32
		front  string
		honey  string
	}{
		{inventory.ItemBeeNest, "bee_nest_front", "bee_nest_front_honey"},
		{inventory.ItemBeehive, "beehive_front", "beehive_front_honey"},
	} {
		for facing := 0; facing < 4; facing++ {
			frontFace := [...]int{5, 0, 4, 1}[facing]
			for _, honey := range []int{0, 5} {
				state := inventory.BeeHiveBlockState(tc.itemID, facing, honey)
				textures := Textures[inventory.BlockTextureForState(state)]
				name := tc.front
				if honey > 0 {
					name = tc.honey
				}
				want, ok := GetOfficialTexture("block", name)
				if !ok || textures == nil || textures.SideFaces[frontFace] == nil || *textures.SideFaces[frontFace] != BlockTexture(want) {
					t.Errorf("item=%d facing=%d honey=%d front texture missing or incorrect", tc.itemID, facing, honey)
				}
			}
		}
	}
}
