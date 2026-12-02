package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestVineTextureIconAndAttachedFaceMeshes(t *testing.T) {
	if got := GetOfficialItemTextureName(inventory.ItemVines); got != "vine" {
		t.Fatalf("vine texture=%q", got)
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemVines); !ok || Textures[inventory.ItemVines] == nil {
		t.Fatal("vine icon or block texture missing")
	}
	for _, faces := range []uint8{inventory.VineFaceNorth, inventory.VineFaceUp, inventory.VineFaceNorth | inventory.VineFaceEast | inventory.VineFaceUp} {
		state := inventory.VineBlockState(faces)
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return state
			}
			return inventory.ItemAir
		}, 0, 0, 0)
		if len(mesh.Vertices) < len(mustVineBoxes(state))*24 {
			t.Errorf("faces=%05b mesh has %d vertices", faces, len(mesh.Vertices))
		}
		for _, vertex := range mesh.Vertices {
			if vertex.BlockID != inventory.ItemVines {
				t.Errorf("faces=%05b mesh texture block ID=%d", faces, vertex.BlockID)
				break
			}
		}
	}
}

func mustVineBoxes(state int32) []inventory.BlockBox {
	boxes, _ := inventory.VineModelBoxes(state)
	return boxes
}
