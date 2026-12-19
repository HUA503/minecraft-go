package sim

import (
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestFloweringGrassCanSpawnBeeDuringNaturalSpawnTick(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	chunk := world.NewChunk(world.ChunkPos{X: 0, Z: -2})
	chunk.SetBlock(14, 63, -24, inventory.ItemGrass)
	chunk.SetBlock(14, 64, -23, inventory.ItemDandelion)
	engine.LoadGeneratedChunkInDimension(0, chunk.Pos, chunk)
	player := engine.AddPlayer("flower-field", [16]byte{1}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	player.ClientDriven = true
	engine.mu.Lock()
	engine.TickCount = 299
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
		t.Fatal("bee natural spawn deadlocked the simulation tick")
	}
	mobs := engine.GetMobs()
	if len(mobs) != 1 || mobs[0].Type != MobBee {
		t.Fatalf("natural spawns=%+v, want one bee near flowering grass", mobs)
	}
}
