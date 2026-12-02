package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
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
