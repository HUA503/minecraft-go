package render

import (
	"reflect"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestWaterFluidMeshSelectsBiomeTintForAnimatedFaces(t *testing.T) {
	biomes := []int32{0, 3, 5} // plains, taiga, swamp
	var topFrames, sideFrames []BlockTexture
	for _, biome := range biomes {
		mesh := BuildSectionMeshAtOriginWithBiomeAndBannerPatterns(
			func(x, y, z int32) int32 {
				if x == 0 && y == 0 && z == 0 {
					return inventory.FluidBlockState(false, 0)
				}
				return 0
			}, nil, func(x, y, z int32) int32 { return biome }, 0, 0, 0,
		)
		faces := [6]bool{}
		for _, vertex := range mesh.Vertices {
			if vertex.FaceIndex > 5 {
				continue
			}
			if vertex.BlockID != waterBiomeTextureID(biome) {
				t.Fatalf("biome %d face %d texture ID=%d, want %d", biome, vertex.FaceIndex, vertex.BlockID, waterBiomeTextureID(biome))
			}
			faces[vertex.FaceIndex] = true
		}
		for face, found := range faces {
			if !found {
				t.Fatalf("biome %d source water mesh is missing face %d", biome, face)
			}
		}
		top, ok := blockTextureFace(waterBiomeTextureID(biome), 2)
		if !ok {
			t.Fatalf("biome %d has no animated still water texture", biome)
		}
		side, ok := blockTextureFace(waterBiomeTextureID(biome), 0)
		if !ok {
			t.Fatalf("biome %d has no animated flowing water texture", biome)
		}
		topFrames = append(topFrames, *top)
		sideFrames = append(sideFrames, *side)
	}
	if reflect.DeepEqual(topFrames[0], topFrames[1]) || reflect.DeepEqual(topFrames[0], topFrames[2]) {
		t.Fatal("still-water frame did not change across biome tints")
	}
	if reflect.DeepEqual(sideFrames[0], sideFrames[1]) || reflect.DeepEqual(sideFrames[0], sideFrames[2]) {
		t.Fatal("flowing-water frame did not change across biome tints")
	}
	if len(fluidAnimations[waterBiomeTextureID(0)].still) < 2 || len(fluidAnimations[waterBiomeTextureID(0)].flow) < 2 {
		t.Fatal("water biome variants lost their animated frame sequences")
	}
}
