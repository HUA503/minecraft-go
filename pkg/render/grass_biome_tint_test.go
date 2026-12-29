package render

import "testing"

func TestGrassBlockTopTextureUsesBiomeTintAndSidesStayUntinted(t *testing.T) {
	biomes := []int32{0, 4, 5, 3} // plains, desert, swamp, taiga
	var topPixels []uint32
	var sidePixels []uint32
	var sideID int32
	for _, biome := range biomes {
		mesh := BuildSectionMeshAtOriginWithBiomeAndBannerPatterns(
			func(x, y, z int32) int32 {
				if x == 0 && y == 0 && z == 0 {
					return 2
				}
				return 0
			}, nil,
			func(x, y, z int32) int32 { return biome }, 0, 0, 0,
		)
		var foundTop bool
		var foundSide bool
		var topPixel uint32
		var sidePixel uint32
		for _, vertex := range mesh.Vertices {
			if vertex.FaceIndex == 2 {
				if vertex.BlockID != grassBiomeTextureID(biome) {
					t.Fatalf("biome %d top texture ID=%d, want %d", biome, vertex.BlockID, grassBiomeTextureID(biome))
				}
				topPixel = Textures[vertex.BlockID].Top[8][8]
				foundTop = true
			} else if vertex.FaceIndex == 0 {
				if sideID == 0 {
					sideID = vertex.BlockID
				} else if sideID != vertex.BlockID {
					t.Fatalf("biome %d changed grass side texture ID to %d, expected %d", biome, vertex.BlockID, sideID)
				}
				sidePixel = Textures[vertex.BlockID].Side[8][8]
				foundSide = true
			}
		}
		if !foundTop {
			t.Fatalf("biome %d mesh has no visible grass top", biome)
		}
		topPixels = append(topPixels, topPixel)
		if !foundSide {
			t.Fatalf("biome %d mesh has no visible grass side", biome)
		}
		sidePixels = append(sidePixels, sidePixel)
	}
	for i := 1; i < len(topPixels); i++ {
		if topPixels[i] == topPixels[0] {
			t.Fatalf("biome top tint at index %d equals plains: %#08x", i, topPixels[i])
		}
	}
	for i := 1; i < len(sidePixels); i++ {
		if sidePixels[i] != sidePixels[0] {
			t.Fatalf("biome side texture pixel at index %d changed: %#08x != %#08x", i, sidePixels[i], sidePixels[0])
		}
	}
}
