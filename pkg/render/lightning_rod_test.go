package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestLightningRodVanillaTextureIconAndDirectionalMeshes(t *testing.T) {
	if got := GetOfficialItemTextureName(inventory.ItemLightningRod); got != "lightning_rod" {
		t.Fatalf("lightning rod item texture=%q", got)
	}
	if _, ok := GetOfficialTexture("block", "lightning_rod"); !ok {
		t.Fatal("bundled vanilla lightning rod texture is missing")
	}
	if _, ok := GetOfficialTexture("block", "lightning_rod_on"); !ok || Textures[inventory.LightningRodPoweredTextureID] == nil {
		t.Fatal("bundled powered lightning rod texture is missing")
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemLightningRod); !ok || Textures[inventory.ItemLightningRod] == nil {
		t.Fatal("lightning rod item icon or block texture missing")
	}
	for facing := 0; facing < 6; facing++ {
		state, _ := inventory.LightningRodBlockState(facing, false, false)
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
			if vertex.BlockID != inventory.ItemLightningRod {
				t.Errorf("facing %d mesh texture block ID=%d", facing, vertex.BlockID)
				break
			}
		}
	}
}
