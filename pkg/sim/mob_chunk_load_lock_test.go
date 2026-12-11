package sim

import (
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestMobTickLoadsAdjacentPersistedChunkWithoutDeadlocking(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()

	adjacent := world.NewChunk(world.ChunkPos{X: 1, Z: 0})
	adjacent.SetBlock(16, 64, 0, 1)
	if err := storage.SaveChunk(adjacent); err != nil {
		t.Fatalf("save adjacent chunk: %v", err)
	}

	engine := NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	origin := world.NewChunk(world.ChunkPos{})
	origin.SetBlock(15, 63, 0, 1)
	engine.LoadGeneratedChunkInDimension(0, origin.Pos, origin)
	engine.mu.RLock()
	_, adjacentAlreadyLoaded := engine.World[adjacent.Pos]
	engine.mu.RUnlock()
	if adjacentAlreadyLoaded {
		t.Fatal("test setup unexpectedly loaded the adjacent chunk")
	}
	engine.SetWorldTime(13000)
	engine.AddPlayer("Steve", [16]byte{1}, Vec3{X: 16.5, Y: 64, Z: 0.5})
	if mob := engine.SpawnMob(MobZombie, Vec3{X: 15.5, Y: 64, Z: 0.5}); mob == nil {
		t.Fatal("failed to spawn boundary zombie")
	}

	done := make(chan struct{})
	go func() {
		engine.Tick()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("mob AI deadlocked while loading a persisted adjacent chunk")
	}

	if got := engine.GetBlock(16, 64, 0); got != 1 {
		t.Fatalf("adjacent persisted block = %d, want stone (1)", got)
	}
}
