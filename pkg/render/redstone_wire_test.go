package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestRedstoneWireUsesVanillaLineTexturesAndFlatGeometry(t *testing.T) {
	for _, name := range []string{"redstone_dust_line0", "redstone_dust_line1", "redstone_dust_dot"} {
		if _, ok := GetOfficialTexture("block", name); !ok {
			t.Errorf("missing bundled vanilla dust texture %q", name)
		}
	}
	state := inventory.RedstoneWireBlockState(12, [4]int{
		inventory.RedstoneWireConnectionSide, inventory.RedstoneWireConnectionSide,
		inventory.RedstoneWireConnectionNone, inventory.RedstoneWireConnectionNone,
	})
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 3 && y == 4 && z == 3 {
			return state
		}
		return inventory.ItemAir
	}, 0, 0, 0)
	if len(mesh.Vertices) == 0 {
		t.Fatal("redstone wire produced no world geometry")
	}
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID != inventory.RedstoneWireTextureOn {
			t.Errorf("powered wire used texture ID %d, want %d", vertex.BlockID, inventory.RedstoneWireTextureOn)
		}
		if vertex.Y < 3.99 || vertex.Y > 4.063 {
			t.Fatalf("wire geometry is not flat on the support surface: %+v", vertex)
		}
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemRedstoneDust); !ok {
		t.Fatal("redstone dust item sprite is missing")
	}
}
