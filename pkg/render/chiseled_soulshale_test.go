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

func TestJava264ConstructionBlocksUseBundledVanillaTextures(t *testing.T) {
	cases := []struct {
		id      int32
		texture string
	}{
		{inventory.ItemPackedIceBricks, "packed_ice_bricks"},
		{inventory.ItemSnowBricks, "snow_bricks"},
		{inventory.ItemPolishedCalcite, "polished_calcite"},
		{inventory.ItemPolishedCalciteBricks, "polished_calcite_bricks"},
	}
	for _, tc := range cases {
		block, ok := inventory.ExtendedBlockByID(tc.id)
		if !ok {
			t.Fatalf("block ID %d is not registered", tc.id)
		}
		for face, name := range map[string]string{"top": block.TextureTop, "bottom": block.TextureBottom, "side": block.TextureSide, "item": block.TextureItem} {
			if name != tc.texture {
				t.Errorf("%s %s texture = %q, want %q", block.Name, face, name, tc.texture)
			}
			if _, ok := GetOfficialTexture("block", name); !ok {
				t.Errorf("%s %s texture %q is not bundled", block.Name, face, name)
			}
		}
	}
}
