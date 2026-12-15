package sim

import (
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestNaturalMobSpawnDuringTickDoesNotDeadlock(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()

	// Tick 60 samples a spawn column at (14, 24) for a player near the origin.
	// Keep that column loaded and grassy so the periodic natural-spawn path
	// reaches spawnMobLocked while Tick owns both engine locks.
	chunk := world.NewChunk(world.ChunkPos{X: 0, Z: 1})
	chunk.SetBlock(14, 63, 24, 2)
	engine.LoadGeneratedChunkInDimension(0, chunk.Pos, chunk)
	engine.AddPlayer("Steve", [16]byte{1}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	engine.mu.Lock()
	engine.TickCount = 59
	engine.WorldTime = 6000
	engine.mu.Unlock()

	done := make(chan struct{})
	go func() {
		engine.Tick()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("natural mob spawning deadlocked the simulation tick")
	}

	engine.mobMu.Lock()
	defer engine.mobMu.Unlock()
	if len(engine.Mobs) == 0 {
		t.Fatal("natural mob spawn path completed without spawning an eligible passive mob")
	}
}
