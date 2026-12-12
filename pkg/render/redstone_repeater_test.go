package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestRedstoneRepeaterUsesVanillaTexturesModelAndInventoryIcon(t *testing.T) {
	for _, name := range []string{"repeater", "repeater_on"} {
		if _, ok := GetOfficialTexture("block", name); !ok {
			t.Errorf("missing bundled vanilla repeater texture %q", name)
		}
	}
	if got := GetOfficialItemTextureName(inventory.ItemRepeater); got != "repeater" {
		t.Fatalf("repeater item texture=%q, want repeater", got)
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemRepeater); !ok {
		t.Fatal("repeater item sprite is missing")
	}
	for _, tc := range []struct {
		state   int32
		texture int32
	}{
		{inventory.RepeaterBlockState(2, 1, false, false), inventory.RedstoneRepeaterTextureOff},
		{inventory.RepeaterBlockState(2, 4, true, true), inventory.RedstoneRepeaterTextureOn},
	} {
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 3 && y == 4 && z == 3 {
				return tc.state
			}
			return inventory.ItemAir
		}, 0, 0, 0)
		if len(mesh.Vertices) == 0 || len(mesh.Indices) == 0 {
			t.Fatalf("repeater state %d emitted no model geometry", tc.state)
		}
		if Textures[tc.texture] == nil {
			t.Errorf("repeater texture ID %d was not loaded", tc.texture)
		}
		for _, vertex := range mesh.Vertices {
			if vertex.BlockID != tc.texture {
				t.Errorf("repeater state %d used texture ID %d, want %d", tc.state, vertex.BlockID, tc.texture)
			}
		}
	}
}
