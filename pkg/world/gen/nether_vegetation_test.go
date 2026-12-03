package gen

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestNetherBiomesAndVegetationAreSeededAndPersisted(t *testing.T) {
	generator := NewGenerator(42, DimensionNether)
	foundCrimson, foundWarped := false, false
	foundWeeping, foundTwisting := false, false
	wartBlock, _ := inventory.ItemIDByRegistryName("minecraft:nether_wart_block")
	crimsonStem, _ := inventory.ItemIDByRegistryName("minecraft:crimson_stem")
	warpedStem, _ := inventory.ItemIDByRegistryName("minecraft:warped_stem")
	warpedCap, _ := inventory.ItemIDByRegistryName("minecraft:warped_wart_block")
	foundCrimsonStem, foundWarpedStem, foundCrimsonCap, foundWarpedCap := false, false, false, false
	for cx := int32(-8); cx <= 8 && !(foundWeeping && foundTwisting && foundCrimsonStem && foundWarpedStem && foundCrimsonCap && foundWarpedCap); cx++ {
		for cz := int32(-8); cz <= 8 && !(foundWeeping && foundTwisting && foundCrimsonStem && foundWarpedStem && foundCrimsonCap && foundWarpedCap); cz++ {
			chunkPos := world.ChunkPos{X: cx, Z: cz}
			chunk := generator.GenerateChunk(chunkPos)
			for lx := int32(0); lx < 16; lx++ {
				for lz := int32(0); lz < 16; lz++ {
					x, z := cx*16+lx, cz*16+lz
					biome := BiomeType(chunk.GetBiome(x, 64, z))
					if biome == BiomeCrimsonForest {
						foundCrimson = true
					}
					if biome == BiomeWarpedForest {
						foundWarped = true
					}
					for y := int32(32); y < 112; y++ {
						state := chunk.GetBlock(x, y, z)
						if state == crimsonStem && biome == BiomeCrimsonForest {
							foundCrimsonStem = true
							baseY := y
							for baseY > 32 && chunk.GetBlock(x, baseY-1, z) == crimsonStem {
								baseY--
							}
							if chunk.GetBlock(x, baseY-1, z) != BlockCrimsonNylium {
								t.Fatalf("crimson stem at (%d,%d,%d) has no crimson nylium base", x, y, z)
							}
							capAbove := false
							for capY := y + 1; capY <= y+12 && capY < 112; capY++ {
								capAbove = capAbove || chunk.GetBlock(x, capY, z) == wartBlock
							}
							if !capAbove {
								t.Fatalf("crimson stem at (%d,%d,%d) has no cap above", x, y, z)
							}
						}
						if state == warpedStem && biome == BiomeWarpedForest {
							foundWarpedStem = true
							baseY := y
							for baseY > 32 && chunk.GetBlock(x, baseY-1, z) == warpedStem {
								baseY--
							}
							if chunk.GetBlock(x, baseY-1, z) != BlockWarpedNylium {
								t.Fatalf("warped stem at (%d,%d,%d) has no warped nylium base", x, y, z)
							}
							capAbove := false
							for capY := y + 1; capY <= y+12 && capY < 112; capY++ {
								capAbove = capAbove || chunk.GetBlock(x, capY, z) == warpedCap
							}
							if !capAbove {
								t.Fatalf("warped stem at (%d,%d,%d) has no cap above", x, y, z)
							}
						}
						if state == wartBlock && biome == BiomeCrimsonForest {
							foundCrimsonCap = true
						}
						if state == warpedCap && biome == BiomeWarpedForest {
							foundWarpedCap = true
						}
						item, _, isVine := inventory.NetherVineItem(state)
						if !isVine {
							continue
						}
						if item == inventory.ItemWeepingVines && biome == BiomeCrimsonForest {
							foundWeeping = true
							above := chunk.GetBlock(x, y+1, z)
							if above != wartBlock && !inventory.IsNetherVine(above) {
								t.Fatalf("weeping vine at (%d,%d,%d) has invalid ceiling support %d", x, y, z, above)
							}
						}
						if item == inventory.ItemTwistingVines && biome == BiomeWarpedForest {
							foundTwisting = true
							below := chunk.GetBlock(x, y-1, z)
							if below != BlockWarpedNylium && !inventory.IsNetherVine(below) {
								t.Fatalf("twisting vine at (%d,%d,%d) has invalid floor support %d", x, y, z, below)
							}
						}
					}
				}
			}
		}
	}
	if !foundCrimson || !foundWarped || !foundWeeping || !foundTwisting || !foundCrimsonStem || !foundWarpedStem || !foundCrimsonCap || !foundWarpedCap {
		t.Fatalf("generated Nether has crimson=%v warped=%v weeping=%v twisting=%v crimson fungus=%v/%v warped fungus=%v/%v", foundCrimson, foundWarped, foundWeeping, foundTwisting, foundCrimsonStem, foundCrimsonCap, foundWarpedStem, foundWarpedCap)
	}

	chunk := generator.GenerateChunk(world.ChunkPos{X: -2, Z: 3})
	encoded := chunk.ToNBT()
	restored, err := world.ChunkFromNBT(encoded)
	if err != nil {
		t.Fatalf("round-trip Nether chunk: %v", err)
	}
	for x := int32(-32); x < -16; x++ {
		for z := int32(48); z < 64; z++ {
			for _, y := range []int32{-64, 0, 64, 128, 256} {
				if got, want := restored.GetBiome(x, y, z), chunk.GetBiome(x, y, z); got != want {
					t.Fatalf("biome at (%d,%d,%d) after NBT=%d, want %d", x, y, z, got, want)
				}
			}
			for y := int32(32); y < 112; y++ {
				if got, want := restored.GetBlock(x, y, z), chunk.GetBlock(x, y, z); got != want {
					t.Fatalf("block at (%d,%d,%d) after NBT=%d, want %d", x, y, z, got, want)
				}
			}
		}
	}
}
