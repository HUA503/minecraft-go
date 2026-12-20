package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestPlayerAirDrownsAndWaterBreathingPreventsIt(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("air-test", [16]byte{}, Vec3{X: .5, Y: 64, Z: .5})
	engine.SetBlock(0, 65, 0, inventory.FluidBlockState(false, 0))
	player.Air = 1

	tick := func() {
		engine.mu.Lock()
		engine.tickPlayerAirLocked(player)
		engine.mu.Unlock()
	}
	tick()
	if player.Air != 0 {
		t.Fatalf("air after first underwater tick=%d, want 0", player.Air)
	}
	for range 19 {
		tick()
	}
	if player.Air != -19 || player.Health != 20 {
		t.Fatalf("before drowning hit air=%d health=%v, want -19 and 20", player.Air, player.Health)
	}
	tick()
	if player.Air != 0 || player.Health != 18 {
		t.Fatalf("after drowning hit air=%d health=%v, want 0 and 18", player.Air, player.Health)
	}

	player.Health = 20
	player.Air = 120
	player.ActiveEffects[0] = world.PlayerStatusEffect{ID: inventory.EffectWaterBreathing, DurationTicks: 100}
	player.EffectCount = 1
	for range 40 {
		tick()
	}
	if player.Air != 300 || player.Health != 20 {
		t.Fatalf("water breathing left air=%d health=%v, want 300 and 20", player.Air, player.Health)
	}
}

func TestPlayerAirRecoversOutOfWaterAndCreativeStaysFull(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("air-recovery-test", [16]byte{}, Vec3{X: .5, Y: 64, Z: .5})
	player.Air = 250
	engine.mu.Lock()
	engine.tickPlayerAirLocked(player)
	engine.mu.Unlock()
	if player.Air != 254 {
		t.Fatalf("air recovery=%d, want 254", player.Air)
	}
	player.GameMode = 1
	player.Air = 80
	engine.mu.Lock()
	engine.tickPlayerAirLocked(player)
	engine.mu.Unlock()
	if player.Air != 300 {
		t.Fatalf("creative air=%d, want 300", player.Air)
	}
}
