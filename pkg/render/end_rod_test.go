package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestEndRodTextureIconAndDirectionalMeshes(t *testing.T) {
	if got := GetOfficialItemTextureName(inventory.ItemEndRod); got != "end_rod" {
		t.Fatalf("end rod item texture=%q", got)
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemEndRod); !ok || Textures[inventory.ItemEndRod] == nil {
		t.Fatal("end rod item icon or block texture missing")
	}
	for facing := 0; facing < 6; facing++ {
		state, _ := inventory.EndRodBlockState(facing)
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return state
			}
			return inventory.ItemAir
		}, 0, 0, 0)
		if len(mesh.Vertices) < 48 || len(mesh.Indices) < 72 {
			t.Errorf("facing %d mesh has %d vertices/%d indices", facing, len(mesh.Vertices), len(mesh.Indices))
		}
		for _, vertex := range mesh.Vertices {
			if vertex.BlockID != inventory.ItemEndRod {
				t.Errorf("facing %d texture block ID=%d", facing, vertex.BlockID)
				break
			}
		}
	}
}
