package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestSnowLayerHasTextureIconAndLayeredMesh(t *testing.T) {
	if got := GetOfficialItemTextureName(inventory.ItemSnowLayer); got != "snow" {
		t.Fatalf("snow texture=%q", got)
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemSnowLayer); !ok || Textures[inventory.ItemSnowLayer] == nil {
		t.Fatal("snow icon or block texture missing")
	}
	for layers := 1; layers <= 8; layers++ {
		state := inventory.SnowLayerBlockState(layers)
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return state
			}
			return inventory.ItemAir
		}, 0, 0, 0)
		if len(mesh.Vertices) < 24 {
			t.Errorf("layers=%d mesh has %d vertices", layers, len(mesh.Vertices))
		}
		for _, vertex := range mesh.Vertices {
			if vertex.BlockID != inventory.ItemSnowLayer {
				t.Errorf("layers=%d mesh texture block ID=%d", layers, vertex.BlockID)
				break
			}
		}
	}
}
