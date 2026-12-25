package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestFrostbiteMeleeAppliesFreezingEffect(t *testing.T) {
	engine := NewEngine()
	engine.WorldTime = 14000
	player := engine.AddPlayer("frostbite target", [16]byte{}, Vec3{X: .5, Y: 64, Z: .5})
	mob := engine.SpawnMob(MobFrostbite, Vec3{X: .5, Y: 64, Z: 1.5})
	if mob == nil {
		t.Fatal("failed to spawn frostbite")
	}
	mob.AttackCooldown = 0
	mob.TickMob(engine)
	if player.Health != 17 {
		t.Fatalf("player health=%.1f, want 17 after frostbite melee", player.Health)
	}
	for index := 0; index < player.EffectCount; index++ {
		if effect := player.ActiveEffects[index]; effect.ID == inventory.EffectFreezing {
			if effect.DurationTicks != 200 {
				t.Fatalf("freezing duration=%d ticks, want 200 on normal difficulty", effect.DurationTicks)
			}
			return
		}
	}
	t.Fatal("frostbite melee did not apply freezing")
}

func TestIceBallHitEventRecordsFrostbiteKill(t *testing.T) {
	engine := NewEngine()
	mob := engine.SpawnMob(MobFrostbite, Vec3{Y: 64, Z: 3})
	mob.Health = 1
	engine.SpawnIceBallProjectile(91, Vec3{Y: 65}, Vec3{Z: 3})
	engine.Tick()
	select {
	case event := <-engine.Events:
		if event.Type != "ice_ball_hit" || event.PlayerID != 91 || event.MobType != MobFrostbite || !event.Killed {
			t.Fatalf("ice ball kill event = %+v, want frostbite kill by player 91", event)
		}
	default:
		t.Fatal("ice ball hit did not publish an event")
	}
}
