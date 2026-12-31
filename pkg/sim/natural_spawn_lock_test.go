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
	engine.TickCount = 59 // this Tick reaches the 60-tick natural spawn interval
	chunk := world.NewChunk(world.ChunkPos{Z: 1})
	chunk.SetBlock(14, 64, 24, inventory.ItemGrass)
	engine.World[chunk.Pos] = chunk

	done := make(chan struct{})
	go func() {
		engine.Tick()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Tick blocked while natural spawning created a mob under the tick lock")
	}
	if got := len(engine.Mobs); got != 1 {
		t.Fatalf("natural spawning created %d mobs, want 1", got)
	}
}
