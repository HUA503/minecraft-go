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
	engine.TickCount = 60
	engine.WorldTime = 13000

	angle := float64(engine.TickCount%360) * math.Pi / 180
	distance := 28.0 + float64((engine.TickCount*17)%20)
	x := int32(math.Floor(0.5 + distance*math.Cos(angle)))
	z := int32(math.Floor(0.5 + distance*math.Sin(angle)))
	engine.SetBlock(x, 64, z, inventory.ItemStone)

	done := make(chan struct{})
	go func() {
		engine.mu.Lock()
		engine.tickNaturalMobSpawningLocked()
		engine.mu.Unlock()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("locked natural-spawn path deadlocked while creating a mob")
	}
	if len(engine.Mobs) != 1 {
		t.Fatalf("natural spawn produced %d mobs, want one", len(engine.Mobs))
	}
}
