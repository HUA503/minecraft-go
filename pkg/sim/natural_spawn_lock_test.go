package sim

import (
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestNaturalMobSpawningUsesLockSafeMobCreation(t *testing.T) {
	engine := NewEngine()
	engine.AddPlayer("spawn lock regression", [16]byte{}, Vec3{X: 0.5, Y: 65, Z: 0.5})
	engine.TickCount = 0 // spawn point is exactly (28, 0)
	chunk := world.NewChunk(world.ChunkPos{X: 1})
	chunk.SetBlock(28, 64, 0, inventory.ItemGrass)
	engine.World[chunk.Pos] = chunk

	done := make(chan struct{})
	go func() {
		engine.mobMu.Lock()
		engine.mu.Lock()
		engine.tickNaturalMobSpawningLocked()
		engine.mu.Unlock()
		engine.mobMu.Unlock()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("natural mob spawning blocked while creating a mob under the tick lock")
	}
	if got := len(engine.Mobs); got != 1 {
		t.Fatalf("natural spawning created %d mobs, want 1", got)
	}
}
