package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestTargetBlockUsesBundledVanillaTexturesAndCreativeIcon(t *testing.T) {
	for _, name := range []string{"target_top", "target_side"} {
		if _, ok := GetOfficialTexture("block", name); !ok {
			t.Errorf("missing bundled target texture %q", name)
		}
	}
	if got := GetOfficialItemTextureName(inventory.ItemTarget); got != "target_top" {
		t.Fatalf("target item texture=%q, want target_top", got)
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemTarget); !ok {
		t.Fatal("target inventory sprite is missing")
	}
	for power := 0; power <= 15; power++ {
		state := inventory.TargetBlockState(power)
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 3 && y == 4 && z == 3 {
				return state
			}
			return inventory.ItemAir
		}, 0, 0, 0)
		if len(mesh.Vertices) == 0 || len(mesh.Indices) == 0 {
			t.Fatalf("target power state %d emitted no geometry", power)
		}
	}
}
