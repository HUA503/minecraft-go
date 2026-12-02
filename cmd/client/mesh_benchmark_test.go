package main

import (
	"fmt"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
	"github.com/HUA503/minecraft-go/pkg/world/gen"
)

func BenchmarkBuildSectionMeshBlockLookup(b *testing.B) {
	engine := benchmarkSolidSectionEngine()
	const originX, originY, originZ = 0, 0, 0
	b.Run("read_lock_per_sample", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			render.BuildSectionMesh(engine.GetBlockIfLoaded, originX, originY, originZ)
		}
	})
	b.Run("one_locked_snapshot", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			snapshot := engine.SnapshotSectionBlocks(originX, originY, originZ)
			render.BuildSectionMesh(snapshot.GetBlock, originX, originY, originZ)
		}
	})
}

func BenchmarkBuildTerrainSectionMeshBlockLookup(b *testing.B) {
	engine := benchmarkTerrainSectionEngine()
	for _, originY := range []int32{48, 64, 80} {
		b.Run(fmt.Sprintf("surface_y_%d", originY), func(b *testing.B) {
			b.Run("read_lock_per_sample", func(b *testing.B) {
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					render.BuildSectionMesh(engine.GetBlockIfLoaded, 0, originY, 0)
				}
			})
			b.Run("one_locked_snapshot", func(b *testing.B) {
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					snapshot := engine.SnapshotSectionBlocks(0, originY, 0)
					render.BuildSectionMesh(snapshot.GetBlock, 0, originY, 0)
				}
			})
			b.Run("client_section_fast_path", func(b *testing.B) {
				key := [3]int32{0, originY / 16, 0}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					buildSectionMeshSafely(engine, key)
				}
			})
		})
	}
}

func BenchmarkMeshBlockClassification(b *testing.B) {
	for _, test := range []struct {
		name string
		id   int32
	}{
		{"air", 0},
		{"stone", 1},
		{"farmland", 60},
		{"dirt_path", inventory.ItemDirtPath},
		{"honey", inventory.ItemHoneyBlock},
	} {
		b.Run(test.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_ = render.IsOpaqueCube(test.id)
			}
		})
	}
}

func BenchmarkMeshBlockTextureLookup(b *testing.B) {
	for _, test := range []struct {
		name string
		id   int32
	}{
		{"stone", 1},
		{"farmland", 60},
		{"honey", inventory.ItemHoneyBlock},
	} {
		b.Run(test.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_ = inventory.BlockTextureForState(test.id)
			}
		})
	}
}

func benchmarkSolidSectionEngine() *sim.Engine {
	engine := sim.NewEngine()
	pos := world.ChunkPos{}
	chunk := world.NewChunk(pos)
	for y := int32(0); y < 16; y++ {
		for z := int32(0); z < 16; z++ {
			for x := int32(0); x < 16; x++ {
				chunk.SetBlock(x, y, z, 1)
			}
		}
	}
	engine.LoadGeneratedChunkInDimension(0, pos, chunk)
	return engine
}

func benchmarkTerrainSectionEngine() *sim.Engine {
	engine := sim.NewEngine()
	generator := gen.NewGenerator(42, gen.DimensionOverworld)
	for chunkZ := int32(-1); chunkZ <= 1; chunkZ++ {
		for chunkX := int32(-1); chunkX <= 1; chunkX++ {
			pos := world.ChunkPos{X: chunkX, Z: chunkZ}
			engine.LoadGeneratedChunkInDimension(0, pos, generator.GenerateChunk(pos))
		}
	}
	return engine
}
