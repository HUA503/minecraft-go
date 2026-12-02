package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestSeaPickleOfficialAssetsAndCountModel(t *testing.T) {
	if got := GetOfficialItemTextureName(inventory.ItemSeaPickle); got != "sea_pickle" {
		t.Fatalf("sea pickle item texture = %q, want sea_pickle", got)
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemSeaPickle); !ok || Textures[inventory.ItemSeaPickle] == nil {
		t.Fatal("official sea pickle item or block texture is unavailable")
	}
	for count := 1; count <= 4; count++ {
		state := inventory.SeaPickleBlockState(count, true)
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return state
			}
			return 0
		}, 0, 0, 0)
		if len(mesh.Vertices) < (count+1)*24 {
			t.Errorf("sea pickle count %d mesh has only %d vertices", count, len(mesh.Vertices))
		}
		maxY := float32(0)
		for _, vertex := range mesh.Vertices {
			if vertex.BlockID != inventory.ItemSeaPickle {
				t.Errorf("sea pickle model used texture ID %d", vertex.BlockID)
			}
			if vertex.Y > maxY {
				maxY = vertex.Y
			}
		}
		if maxY > 0.51 {
			t.Errorf("sea pickle count %d model reaches y=%.2f, want a low block model", count, maxY)
		}
	}
}
