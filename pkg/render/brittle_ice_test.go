package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestBrittleIceOfficialCrackTexturesAndStateMesh(t *testing.T) {
	for age := 0; age <= inventory.BrittleIceMaxAge; age++ {
		name := "brittle_ice_" + string(rune('0'+age))
		if _, ok := GetOfficialTexture("block", name); !ok {
			t.Fatalf("official brittle ice texture %q is not bundled", name)
		}
		state := inventory.BrittleIceBlockState(age)
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 4 && y == 64 && z == 4 {
				return state
			}
			return 0
		}, 0, 64, 0)
		if len(mesh.Vertices) == 0 {
			t.Fatalf("age %d brittle ice generated an empty mesh", age)
		}
		for _, vertex := range mesh.Vertices {
			if vertex.BlockID != inventory.BrittleIceTextureBase+int32(age) {
				t.Fatalf("age %d mesh texture ID = %d", age, vertex.BlockID)
			}
		}
	}
}
