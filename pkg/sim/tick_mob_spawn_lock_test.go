package sim

import (
	"math"
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestTickNaturalMobSpawnDoesNotReacquireEngineLock(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("tick-spawn", [16]byte{1}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	player.ClientDriven = true
	// Tick increments first, then runs natural spawning every 60 ticks.
	engine.TickCount = 59
	engine.WorldTime = 13000

	spawnTick := engine.TickCount + 1
	angle := float64(spawnTick%360) * math.Pi / 180
	distance := 28.0 + float64((spawnTick*17)%20)
	x := int32(math.Floor(0.5 + distance*math.Cos(angle)))
	z := int32(math.Floor(0.5 + distance*math.Sin(angle)))
	engine.SetBlock(x, 64, z, inventory.ItemStone)

	done := make(chan struct{})
	go func() {
		engine.Tick()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("simulation tick deadlocked while natural spawning created a mob")
	}
	mobs := engine.GetMobs()
	if len(mobs) != 1 {
		t.Fatalf("60th simulation tick produced %d mobs, want one", len(mobs))
	}
}
