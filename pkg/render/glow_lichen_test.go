package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestGlowLichenTextureIconAndMultiFaceMeshes(t *testing.T) {
	if got := GetOfficialItemTextureName(inventory.ItemGlowLichen); got != "glow_lichen" {
		t.Fatalf("glow lichen texture=%q", got)
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemGlowLichen); !ok || Textures[inventory.ItemGlowLichen] == nil {
		t.Fatal("glow lichen icon or block texture missing")
	}
	for _, faces := range []uint8{inventory.LichenFaceUp, inventory.LichenFaceNorth, inventory.LichenFaceUp | inventory.LichenFaceNorth | inventory.LichenFaceWest} {
		state := inventory.GlowLichenBlockState(faces, false)
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return state
			}
			return inventory.ItemAir
		}, 0, 0, 0)
		boxes, _ := inventory.GlowLichenModelBoxes(state)
		if len(mesh.Vertices) < len(boxes)*24 {
			t.Errorf("faces=%06b mesh has %d vertices", faces, len(mesh.Vertices))
		}
		for _, vertex := range mesh.Vertices {
			if vertex.BlockID != inventory.ItemGlowLichen {
				t.Errorf("faces=%06b mesh texture block ID=%d", faces, vertex.BlockID)
				break
			}
		}
	}
}
