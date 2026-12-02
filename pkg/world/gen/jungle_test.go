package gen

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestJungleBiomeAndNaturalCocoaGeneration(t *testing.T) {
	generator := NewGenerator(1337, DimensionOverworld)
	var tree world.BlockPos
	foundTreeSite := false
	for x := int32(-8192); x <= 8192 && !foundTreeSite; x += 7 {
		for z := int32(-8192); z <= 8192; z += 11 {
			wx, wz := float64(x), float64(z)
			elevation := generator.noise.FBM2D(wx*0.014, wz*0.014, 4, 0.5, 2.0)
			height := int32(65 + elevation*16)
			if generator.SampleBiome(wx, wz) == BiomeJungle && height >= 62 &&
				(x%16 >= 2 && x%16 <= 13) && (z%16 >= 2 && z%16 <= 13) &&
				generator.noise.Noise2D(wx*0.31+17.0, wz*0.31-29.0) > -0.18 {
				tree = world.BlockPos{X: x, Y: height + 1, Z: z}
				foundTreeSite = true
				break
			}
		}
	}
	if !foundTreeSite {
		t.Fatal("seed 1337 produced no sampled jungle tree site in the search area")
	}
	chunkPos := tree.ToChunkPos()
	chunk := generator.GenerateChunk(chunkPos)
	foundCocoa, foundJungleLog, foundVine := false, false, false
	cocoaStates := make(map[world.BlockPos]int32)
	vineStates := make(map[world.BlockPos]int32)
	for x := chunkPos.X * 16; x < (chunkPos.X+1)*16; x++ {
		for z := chunkPos.Z * 16; z < (chunkPos.Z+1)*16; z++ {
			for y := tree.Y; y < tree.Y+16 && y <= world.MaxWorldY; y++ {
				block := chunk.GetBlock(x, y, z)
				if inventory.IsCocoaPod(block) {
					foundCocoa = true
					cocoaStates[world.BlockPos{X: x, Y: y, Z: z}] = block
				}
				if inventory.IsVineBlock(block) {
					foundVine = true
					vineStates[world.BlockPos{X: x, Y: y, Z: z}] = block
				}
				foundJungleLog = foundJungleLog || inventory.IsCocoaSupportBlock(block)
			}
		}
	}
	if !foundJungleLog || !foundCocoa || !foundVine {
		t.Fatalf("generated jungle chunk has jungle log=%v cocoa pod=%v vine=%v around tree site %+v", foundJungleLog, foundCocoa, foundVine, tree)
	}
	biomeID := chunk.GetBiome(tree.X, tree.Y, tree.Z)
	if biomeID != int32(BiomeJungle) {
		t.Fatalf("generated tree biome ID = %d, want jungle %d", biomeID, BiomeJungle)
	}
	encoded := chunk.ToNBT()
	restored, err := world.ChunkFromNBT(encoded)
	if err != nil {
		t.Fatalf("round-trip generated jungle chunk: %v", err)
	}
	for pos, state := range cocoaStates {
		if got := restored.GetBlock(pos.X, pos.Y, pos.Z); got != state {
			t.Fatalf("natural cocoa pod at %+v restored as %d, want %d", pos, got, state)
		}
	}
	for pos, state := range vineStates {
		if got := restored.GetBlock(pos.X, pos.Y, pos.Z); got != state {
			t.Fatalf("natural vine at %+v restored as %d, want %d", pos, got, state)
		}
	}
	if got := restored.GetBiome(tree.X, tree.Y, tree.Z); got != int32(BiomeJungle) {
		t.Fatalf("restored jungle biome ID = %d, want %d", got, BiomeJungle)
	}
}

func TestGrowBambooRequiresSoilAndClearCells(t *testing.T) {
	generator := NewGenerator(1, DimensionOverworld)
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemDirt)
	generator.growBamboo(chunk, 8, 64, 8, 4)
	for y := int32(64); y < 68; y++ {
		if got := chunk.GetBlock(8, y, 8); got != inventory.ItemBamboo {
			t.Fatalf("generated bamboo y=%d block=%d", y, got)
		}
	}
	blocked := world.NewChunk(world.ChunkPos{})
	blocked.SetBlock(8, 63, 8, inventory.ItemStone)
	generator.growBamboo(blocked, 8, 64, 8, 4)
	if got := blocked.GetBlock(8, 64, 8); got != BlockAir {
		t.Fatalf("bamboo generated on invalid soil: %d", got)
	}
}
