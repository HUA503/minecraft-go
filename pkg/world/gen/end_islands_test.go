package gen

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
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

func TestEndOuterIslandsGenerateSeededChorusPlants(t *testing.T) {
	generator := NewGenerator(42, DimensionEnd)
	found := false
	for chunkX := int32(60); chunkX <= 72 && !found; chunkX++ {
		for chunkZ := int32(-10); chunkZ <= 10 && !found; chunkZ++ {
			chunk := generator.GenerateChunk(world.ChunkPos{X: chunkX, Z: chunkZ})
			for x := int32(0); x < 16 && !found; x++ {
				for z := int32(0); z < 16 && !found; z++ {
					worldX, worldZ := chunkX*16+x, chunkZ*16+z
					for y := int32(31); y < 100; y++ {
						if chunk.GetBlock(worldX, y, worldZ) != inventory.ItemChorusPlant {
							continue
						}
						if chunk.GetBlock(worldX, y-1, worldZ) != BlockEndStone {
							t.Fatalf("generated chorus plant at (%d,%d,%d) lacks End-stone support", worldX, y, worldZ)
						}
						if age, ok := inventory.ChorusFlowerAge(chunk.GetBlock(worldX, y+1, worldZ)); !ok || age != 0 {
							t.Fatalf("generated chorus plant at (%d,%d,%d) has flower age %d (valid=%v)", worldX, y, worldZ, age, ok)
						}
						found = true
						break
					}
				}
			}
		}
	}
	if !found {
		t.Fatal("seed 42 generated no chorus plant in the scanned outer-island region")
	}
}
