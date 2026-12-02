package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestCopperChainOfficialTextureAndAxisMeshes(t *testing.T) {
	if got := GetOfficialItemTextureName(inventory.ItemCopperChain); got != "copper_chain" {
		t.Fatalf("copper chain texture = %q", got)
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemCopperChain); !ok || Textures[inventory.ItemCopperChain] == nil {
		t.Fatal("official copper-chain item/block texture is missing")
	}
	for axis := 0; axis <= 2; axis++ {
		state, ok := inventory.CopperChainBlockState(axis)
		if !ok {
			t.Fatalf("invalid axis %d", axis)
		}
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return state
			}
			return inventory.ItemAir
		}, 0, 0, 0)
		if len(mesh.Vertices) != 24 || len(mesh.Indices) != 36 {
			t.Errorf("axis %d copper chain mesh = %d vertices/%d indices", axis, len(mesh.Vertices), len(mesh.Indices))
		}
		for _, vertex := range mesh.Vertices {
			if vertex.BlockID != inventory.ItemCopperChain {
				t.Errorf("axis %d mesh texture ID=%d", axis, vertex.BlockID)
				break
			}
		}
	}
}
