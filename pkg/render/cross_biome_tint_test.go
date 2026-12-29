package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestBiomeTintedCrossPlantsSelectBiomeVariantsAndPreserveAlpha(t *testing.T) {
	plants := []int32{
		31, // short grass
		33, // fern
		inventory.ItemTallGrass,
		inventory.ItemLargeFern,
		inventory.TallFlowerStateBase + 4, // upper tall grass
		inventory.TallFlowerStateBase + 5, // upper large fern
	}
	biomes := []int32{0, 3, 5} // plains, taiga, swamp
	for _, plantID := range plants {
		base, ok := Textures[plantID]
		if !ok {
			t.Fatalf("plant texture %d missing", plantID)
		}
		var firstOpaque uint32
		for biomeIndex, biome := range biomes {
			variantID := crossBiomeTextureID(plantID, biome)
			variant, exists := Textures[variantID]
			if !exists {
				t.Fatalf("plant texture %d biome %d variant %d missing", plantID, biome, variantID)
			}
			var opaque uint32
			for y := 0; y < 16; y++ {
				for x := 0; x < 16; x++ {
					for face, textures := range [][2]BlockTexture{
						{base.Top, variant.Top}, {base.Bottom, variant.Bottom}, {base.Side, variant.Side},
					} {
						if textures[0][y][x]>>24 != textures[1][y][x]>>24 {
							t.Fatalf("plant %d biome %d face %d changed alpha at (%d,%d)", plantID, biome, face, x, y)
						}
						if opaque>>24 == 0 && textures[1][y][x]>>24 != 0 {
							opaque = textures[1][y][x]
						}
					}
				}
			}
			if opaque>>24 == 0 {
				t.Fatalf("plant texture %d biome %d has no opaque pixels", plantID, biome)
			}
			if biomeIndex == 0 {
				firstOpaque = opaque
			} else if opaque == firstOpaque {
				t.Fatalf("plant texture %d biome %d did not change visible tint", plantID, biome)
			}

			mesh := BuildSectionMeshAtOriginWithBiomeAndBannerPatterns(
				func(x, y, z int32) int32 {
					if x == 0 && y == 0 && z == 0 {
						return plantID
					}
					return 0
				}, nil, func(int32, int32, int32) int32 { return biome }, 0, 0, 0,
			)
			crossVertices := 0
			for _, vertex := range mesh.Vertices {
				if vertex.FaceIndex != 6 {
					continue
				}
				crossVertices++
				if vertex.BlockID != variantID {
					t.Fatalf("plant %d biome %d cross used texture %d, want %d", plantID, biome, vertex.BlockID, variantID)
				}
			}
			if crossVertices != 8 {
				t.Fatalf("plant %d emitted %d cross vertices, want two quads (8)", plantID, crossVertices)
			}
		}
	}
}

func TestFixedColorCrossFoliageDoesNotUseBiomeTintVariants(t *testing.T) {
	for _, plantID := range []int32{32, 37, 38, inventory.ItemDryShortGrass} {
		if _, tinted := crossTextureBaseID(plantID); tinted {
			t.Errorf("fixed-color plant texture %d was included in biome tint set", plantID)
		}
	}
}
