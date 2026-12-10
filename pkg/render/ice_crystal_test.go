package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestIceCrystalUsesOfficialTextureAndFacingCrossModel(t *testing.T) {
	if _, ok := GetOfficialTexture("block", "ice_crystal"); !ok {
		t.Fatal("official ice-crystal texture is not bundled")
	}
	for facing := inventory.AmethystBudDown; facing <= inventory.AmethystBudEast; facing++ {
		state := inventory.IceCrystalBlockState(facing)
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 4 && y == 64 && z == 4 {
				return state
			}
			return 0
		}, 0, 64, 0)
		if len(mesh.Vertices) != 8 || len(mesh.Indices) != 12 {
			t.Fatalf("facing %d ice-crystal mesh = %d vertices/%d indices, want 8/12", facing, len(mesh.Vertices), len(mesh.Indices))
		}
		for _, vertex := range mesh.Vertices {
			if vertex.BlockID != inventory.ItemIceCrystal {
				t.Fatalf("facing %d mesh texture ID = %d, want %d", facing, vertex.BlockID, inventory.ItemIceCrystal)
			}
		}
	}
}
