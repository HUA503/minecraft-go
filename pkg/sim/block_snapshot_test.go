package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSnapshotSectionBlocksIncludesBorderAndStaysStable(t *testing.T) {
	engine := NewEngine()
	leftPos := world.ChunkPos{X: -1, Z: 0}
	left := world.NewChunk(leftPos)
	left.SetBlock(-1, 0, 0, 2)
	centerPos := world.ChunkPos{X: 0, Z: 0}
	center := world.NewChunk(centerPos)
	center.SetBlock(0, 0, 0, 3)
	engine.LoadGeneratedChunkInDimension(0, leftPos, left)
	engine.LoadGeneratedChunkInDimension(0, centerPos, center)

	snapshot := engine.SnapshotSectionBlocks(0, 0, 0)
	if got := snapshot.GetBlock(-1, 0, 0); got != 2 {
		t.Fatalf("snapshot missed west neighbor chunk: block=%d, want 2", got)
	}
	if got := snapshot.GetBlock(0, 0, 0); got != 3 {
		t.Fatalf("snapshot center block=%d, want 3", got)
	}
	if got := snapshot.GetBlock(-2, 0, 0); got != 0 {
		t.Fatalf("snapshot returned out-of-window block %d, want air", got)
	}

	engine.SetBlock(0, 0, 0, 4)
	if got := snapshot.GetBlock(0, 0, 0); got != 3 {
		t.Fatalf("snapshot changed after world mutation: block=%d, want captured value 3", got)
	}
	if got := engine.GetBlockIfLoaded(0, 0, 0); got != 4 {
		t.Fatalf("live world block=%d, want updated value 4", got)
	}
}

func TestSnapshotSectionBlocksMatchesLoadedWorldAcrossNineChunks(t *testing.T) {
	engine := NewEngine()
	for chunkZ := int32(-1); chunkZ <= 1; chunkZ++ {
		for chunkX := int32(-1); chunkX <= 1; chunkX++ {
			position := world.ChunkPos{X: chunkX, Z: chunkZ}
			chunk := world.NewChunk(position)
			for y := int32(-1); y <= 16; y++ {
				for z := chunkZ * 16; z < chunkZ*16+16; z++ {
					for x := chunkX * 16; x < chunkX*16+16; x++ {
						block := int32(1 + ((x*31 + y*17 + z*13) & 0x3FFF))
						chunk.SetBlock(x, y, z, block)
					}
				}
			}
			engine.LoadGeneratedChunkInDimension(0, position, chunk)
		}
	}

	snapshot := engine.SnapshotSectionBlocks(0, 0, 0)
	for y := int32(-1); y <= 16; y++ {
		for z := int32(-1); z <= 16; z++ {
			for x := int32(-1); x <= 16; x++ {
				want := engine.GetBlockIfLoaded(x, y, z)
				if got := snapshot.GetBlock(x, y, z); got != want {
					t.Fatalf("snapshot block (%d,%d,%d)=%d, live loaded world=%d", x, y, z, got, want)
				}
				if got := snapshot.GetBlockLocal(x, y, z); got != want {
					t.Fatalf("local snapshot block (%d,%d,%d)=%d, live loaded world=%d", x, y, z, got, want)
				}
			}
		}
	}
}

func TestSnapshotSectionBlocksTreatsWorldBoundsAsAir(t *testing.T) {
	engine := NewEngine()
	snapshot := engine.SnapshotSectionBlocks(0, world.MinWorldY, 0)
	if got := snapshot.GetBlock(0, world.MinWorldY-1, 0); got != 0 {
		t.Fatalf("block below world minimum=%d, want air", got)
	}
}

func TestSnapshotSectionBlocksCopiesBiomeSamples(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBiome(4, 0, 8, 5)
	engine.LoadGeneratedChunkInDimension(0, world.ChunkPos{}, chunk)
	snapshot := engine.SnapshotSectionBlocks(0, 0, 0)
	if got := snapshot.GetBiome(7, 3, 11); got != 5 {
		t.Fatalf("captured biome=%d, want biome 5 in the same 4x4x4 cell", got)
	}
	if got := snapshot.GetBiome(8, 0, 8); got == 5 {
		t.Fatalf("adjacent biome cell unexpectedly captured biome 5")
	}
	chunk.SetBiome(4, 0, 8, 4)
	if got := snapshot.GetBiome(4, 0, 8); got != 5 {
		t.Fatalf("snapshot biome changed after world mutation: got %d, want captured 5", got)
	}
}

func TestSectionIsEmptyTracksLoadedSectionMutations(t *testing.T) {
	engine := NewEngine()
	originY := int32(64)
	if !engine.SectionIsEmpty(0, originY, 0) {
		t.Fatal("missing chunk section should be empty")
	}
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunkInDimension(0, world.ChunkPos{}, chunk)
	if !engine.SectionIsEmpty(0, originY, 0) {
		t.Fatal("new chunk section should be empty")
	}
	engine.SetBlock(0, originY, 0, 1)
	if engine.SectionIsEmpty(0, originY, 0) {
		t.Fatal("section with a non-air block should not be empty")
	}
	engine.SetBlock(0, originY, 0, 0)
	if !engine.SectionIsEmpty(0, originY, 0) {
		t.Fatal("section should become empty after removing its last block")
	}
}
