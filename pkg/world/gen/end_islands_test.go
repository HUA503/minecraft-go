package gen

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestEndGeneratesSeededOuterIslandsBeyondTheVoidGulf(t *testing.T) {
	first := NewGenerator(42, DimensionEnd)
	second := NewGenerator(42, DimensionEnd)
	voidChunk := first.GenerateChunk(world.ChunkPos{X: 40})
	for x := int32(0); x < 16; x++ {
		for z := int32(0); z < 16; z++ {
			for y := int32(0); y < 100; y++ {
				if got := voidChunk.GetBlock(x+640, y, z); got == BlockEndStone {
					t.Fatalf("unexpected End stone in the void gulf at world position (%d,%d,%d)", x+640, y, z)
				}
			}
		}
	}

	foundIsland := false
	for chunkX := int32(60); chunkX <= 72 && !foundIsland; chunkX++ {
		for chunkZ := int32(-10); chunkZ <= 10 && !foundIsland; chunkZ++ {
			pos := world.ChunkPos{X: chunkX, Z: chunkZ}
			chunk := first.GenerateChunk(pos)
			var endStoneCount int
			for x := int32(0); x < 16; x++ {
				for z := int32(0); z < 16; z++ {
					for y := int32(0); y < 100; y++ {
						worldX, worldZ := chunkX*16+x, chunkZ*16+z
						got := chunk.GetBlock(worldX, y, worldZ)
						if got != BlockEndStone {
							continue
						}
						endStoneCount++
						if worldX*worldX+worldZ*worldZ < 940*940 {
							t.Fatalf("outer island reached too close to the central island at (%d,%d)", worldX, worldZ)
						}
					}
				}
			}
			if endStoneCount == 0 {
				continue
			}
			foundIsland = true
			repeated := second.GenerateChunk(pos)
			for x := int32(0); x < 16; x++ {
				for z := int32(0); z < 16; z++ {
					for y := int32(0); y < 100; y++ {
						worldX, worldZ := chunkX*16+x, chunkZ*16+z
						if got, want := repeated.GetBlock(worldX, y, worldZ), chunk.GetBlock(worldX, y, worldZ); got != want {
							t.Fatalf("same seed generated different End terrain at (%d,%d,%d): %d != %d", chunkX*16+x, y, chunkZ*16+z, got, want)
						}
					}
				}
			}
		}
	}
	if !foundIsland {
		t.Fatal("seed 42 produced no End outer island in the scan region around 1000 blocks")
	}
}
