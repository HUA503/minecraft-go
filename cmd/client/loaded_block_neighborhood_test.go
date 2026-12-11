package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestBlockNeighborhoodLoadedRequiresAllAdjacentChunks(t *testing.T) {
	engine := sim.NewEngine()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	client := &Client{engine: engine}
	position := world.BlockPos{X: 15, Y: 64, Z: 15}
	if client.blockNeighborhoodLoaded(position) {
		t.Fatal("block action should wait for adjacent chunks around a chunk corner")
	}

	for dx := int32(-1); dx <= 1; dx++ {
		for dz := int32(-1); dz <= 1; dz++ {
			chunkPos := world.ChunkPos{X: dx, Z: dz}
			if dx == 0 && dz == 0 {
				continue
			}
			engine.LoadGeneratedChunk(chunkPos, world.NewChunk(chunkPos))
		}
	}
	if !client.blockNeighborhoodLoaded(position) {
		t.Fatal("block action should proceed after all adjacent chunks are resident")
	}
}
