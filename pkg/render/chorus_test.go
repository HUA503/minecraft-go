package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestChorusTexturesAndModels(t *testing.T) {
	for _, id := range []int32{inventory.ItemChorusPlant, inventory.ItemChorusFlower} {
		if _, ok := GetOfficialItemSprite(id); !ok {
			t.Errorf("official item sprite missing for %d", id)
		}
	}
	for _, state := range []int32{inventory.ItemChorusPlant, inventory.ChorusFlowerBlockState(0), inventory.ChorusFlowerBlockState(5)} {
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return state
			}
			return inventory.ItemAir
		}, 0, 0, 0)
		if len(mesh.Vertices) != 8 || len(mesh.Indices) != 24 {
			t.Errorf("chorus state %d mesh has %d vertices/%d indices", state, len(mesh.Vertices), len(mesh.Indices))
		}
		if Textures[inventory.BlockTextureForState(state)] == nil {
			t.Errorf("texture not loaded for chorus state %d (texture ID %d)", state, inventory.BlockTextureForState(state))
		}
	}
}
