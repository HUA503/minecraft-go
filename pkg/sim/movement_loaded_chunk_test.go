package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLoadedChunkMovementDoesNotSynchronouslyLoadNeighborFromSave(t *testing.T) {
	worldDir := t.TempDir()
	seedStorage, err := world.NewSaveManager(worldDir)
	if err != nil {
		t.Fatal(err)
	}
	neighbor := world.NewChunk(world.ChunkPos{X: 1})
	neighbor.SetBlock(16, 63, 8, 1)
	if err := seedStorage.SaveChunk(neighbor); err != nil {
		t.Fatalf("seed persisted neighbor: %v", err)
	}
	if err := seedStorage.Close(); err != nil {
		t.Fatal(err)
	}

	storage, err := world.NewSaveManager(worldDir)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()

	engine := NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("set engine storage: %v", err)
	}
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(15, 63, 8, 1)
	engine.LoadGeneratedChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("stream-boundary", [16]byte{}, Vec3{X: 15.5, Y: 64, Z: 8.5})

	position, _, _ := engine.MovePlayerRelativeWithSneakingLoaded(player.ID, Vec3{X: 1}, 0, 0, false)
	if position.X > 15.701 {
		t.Fatalf("movement crossed into an unloaded chunk: x=%f", position.X)
	}
	if engine.IsChunkLoadedInDimension(0, world.ChunkPos{X: 1}) {
		t.Fatal("client movement synchronously loaded a persisted neighboring chunk")
	}
}
