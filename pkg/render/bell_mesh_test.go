package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestBellBuildsOrientedPartialMeshes(t *testing.T) {
	for attachment := inventory.BellAttachmentFloor; attachment <= inventory.BellAttachmentDoubleWall; attachment++ {
		for facing := inventory.BellFacingNorth; facing <= inventory.BellFacingWest; facing++ {
			state := inventory.BellBlockState(facing, attachment, false)
			mesh := BuildSectionMesh(func(x, y, z int32) int32 {
				if x == 8 && y == 8 && z == 8 {
					return state
				}
				return 0
			}, 0, 0, 0)
			if len(mesh.Vertices) < 8 || len(mesh.Indices) < 36 {
				t.Errorf("facing=%d attachment=%d mesh has %d vertices/%d indices", facing, attachment, len(mesh.Vertices), len(mesh.Indices))
			}
			for _, vertex := range mesh.Vertices {
				if vertex.BlockID != inventory.ItemBell {
					t.Errorf("bell mesh vertex texture block=%d, want %d", vertex.BlockID, inventory.ItemBell)
					break
				}
			}
		}
	}
}
