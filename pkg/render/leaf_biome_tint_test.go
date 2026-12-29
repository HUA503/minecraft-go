package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestBiomeTintedLeavesSelectBiomeTextureAndPreserveAlphaMasks(t *testing.T) {
	leaves := []int32{
		18,
		inventory.FirstAdditionalLeaves,     // jungle
		inventory.FirstAdditionalLeaves + 6, // azalea
	}
	biomes := []int32{0, 3, 5} // plains, taiga, swamp
	for _, leafID := range leaves {
		base, exists := Textures[leafID]
		if !exists {
			t.Fatalf("leaf texture %d is missing", leafID)
		}
		var firstTint uint32
		for index, biome := range biomes {
			variantID := leafBiomeTextureID(leafID, biome)
			variant, found := Textures[variantID]
			if !found {
				t.Fatalf("leaf texture %d biome %d variant %d is missing", leafID, biome, variantID)
			}
			for y := 0; y < 16; y++ {
				for x := 0; x < 16; x++ {
					for face, textures := range [][2]BlockTexture{
						{base.Top, variant.Top}, {base.Bottom, variant.Bottom}, {base.Side, variant.Side},
					} {
						if textures[0][y][x]>>24 != textures[1][y][x]>>24 {
							t.Fatalf("leaf texture %d biome %d face %d changed alpha at (%d,%d)", leafID, biome, face, x, y)
						}
					}
				}
			}
			var topSample uint32
			for y := 0; y < 16 && topSample>>24 == 0; y++ {
				for x := 0; x < 16; x++ {
					if variant.Top[y][x]>>24 != 0 {
						topSample = variant.Top[y][x]
						break
					}
				}
			}
			if topSample>>24 == 0 {
				t.Fatalf("leaf texture %d biome %d has no opaque top pixels", leafID, biome)
			}
			if index == 0 {
				firstTint = topSample
			} else if topSample == firstTint {
				t.Fatalf("leaf texture %d has identical opaque tint for biome %d", leafID, biome)
			}
			mesh := BuildSectionMeshAtOriginWithBiomeAndBannerPatterns(
				func(x, y, z int32) int32 {
					if x == 0 && y == 0 && z == 0 {
						return leafID
					}
					return 0
				}, nil, func(int32, int32, int32) int32 { return biome }, 0, 0, 0,
			)
			if len(mesh.Vertices) == 0 {
				t.Fatalf("leaf texture %d produced no mesh", leafID)
			}
			for _, vertex := range mesh.Vertices {
				if vertex.BlockID != variantID {
					t.Fatalf("leaf texture %d biome %d used texture %d, want %d", leafID, biome, vertex.BlockID, variantID)
				}
			}
		}
	}
}

func TestFixedColorLeavesDoNotUseBiomeTintVariants(t *testing.T) {
	fixedLeaves := []int32{
		21, 23, // birch and spruce
		inventory.FirstAdditionalLeaves + 4, // cherry
		inventory.FirstAdditionalLeaves + 5, // pale oak
	}
	for _, leafID := range fixedLeaves {
		if _, tinted := leafTextureBaseID(leafID); tinted {
			t.Errorf("fixed-color leaf texture %d was included in biome tint set", leafID)
		}
	}
}
