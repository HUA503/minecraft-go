package sim

import (
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestNaturalMobSpawnTickDoesNotReenterEngineLock(t *testing.T) {
	engine := NewEngine()
	spawnChunk := world.NewChunk(world.ChunkPos{X: 1, Z: 2})
	engine.LoadGeneratedChunk(spawnChunk.Pos, spawnChunk)
	spawnChunk.SetBlock(22, 63, 32, inventory.ItemGrass)
	engine.AddPlayer("spawn-lock-regression", [16]byte{1}, Vec3{X: 8.5, Y: 64, Z: 8.5})

	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 60 {
			engine.Tick()
		}
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("natural mob spawn tick deadlocked while entering a public Engine lock")
	}
	if got := len(engine.Mobs); got == 0 {
		t.Fatal("tick 60 completed without spawning the expected passive mob")
	}
}
