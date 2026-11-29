package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestCollectSpawnChunkChangesRebuildsPlacementsAndRemovals(t *testing.T) {
	chunk := createInitialSpawnChunk()
	chunk.SetBlock(5, 65, 5, 57)
	chunk.SetBlock(5, 64, 5, 0)

	changes := collectSpawnChunkChanges(chunk)
	if len(changes) != 2 {
		t.Fatalf("spawn chunk diff has %d entries, want placement and removal", len(changes))
	}
	if got := changes[world.BlockPos{X: 5, Y: 65, Z: 5}]; got != 57 {
		t.Errorf("placed diamond block diff = %d, want 57", got)
	}
	if got, ok := changes[world.BlockPos{X: 5, Y: 64, Z: 5}]; !ok || got != 0 {
		t.Errorf("removed surface block diff = %d, present=%t; want air state 0", got, ok)
	}
}

func TestCollectSpawnChunkChangesEmptyOnInitialTerrain(t *testing.T) {
	if got := len(collectSpawnChunkChanges(createInitialSpawnChunk())); got != 0 {
		t.Fatalf("initial spawn terrain diff has %d entries, want none", got)
	}
}
