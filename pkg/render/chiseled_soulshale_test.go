package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestChiseledSoulshaleUsesBundledVanillaTextureAndCubeMesh(t *testing.T) {
	block, ok := inventory.ExtendedBlockByID(inventory.ItemChiseledSoulshale)
	if !ok {
		t.Fatal("chiseled soulshale is not registered")
	}
	if _, ok := GetOfficialTexture("block", "chiseled_soulshale"); !ok {
		t.Fatal("official chiseled soulshale block texture is not bundled")
	}
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 0 && y == 0 && z == 0 {
			return inventory.ItemChiseledSoulshale
		}
		return 0
	}, 0, 0, 0)
	if len(mesh.Vertices) != 24 || len(mesh.Indices) != 36 {
		t.Fatalf("single exposed cube mesh has %d vertices and %d indices, want 24 and 36", len(mesh.Vertices), len(mesh.Indices))
	}
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID != inventory.BlockTextureForState(inventory.ItemChiseledSoulshale) {
			t.Fatalf("mesh uses texture ID %d, want block texture ID for %s", vertex.BlockID, block.Name)
		}
	}
}
