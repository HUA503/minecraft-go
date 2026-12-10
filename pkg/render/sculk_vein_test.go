package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestSculkVeinUsesBundledTextureAndPartialAttachedFaceMesh(t *testing.T) {
	if got := GetOfficialItemTextureName(inventory.ItemSculkVein); got != "sculk_vein" {
		t.Fatalf("sculk vein icon texture=%q", got)
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemSculkVein); !ok || Textures[inventory.ItemSculkVein] == nil {
		t.Fatal("sculk vein item sprite or block texture is missing")
	}
	for _, faces := range []uint8{
		inventory.LichenFaceUp,
		inventory.LichenFaceNorth,
		inventory.LichenFaceUp | inventory.LichenFaceNorth | inventory.LichenFaceEast,
	} {
		state := inventory.SculkVeinBlockState(faces, false)
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return state
			}
			return inventory.ItemAir
		}, 0, 0, 0)
		if len(mesh.Vertices) == 0 || len(mesh.Indices) == 0 {
			t.Fatalf("faces=%06b produced an empty mesh", faces)
		}
		for _, vertex := range mesh.Vertices {
			if vertex.BlockID != inventory.ItemSculkVein {
				t.Fatalf("faces=%06b mesh uses texture block ID %d", faces, vertex.BlockID)
			}
		}
	}
}
