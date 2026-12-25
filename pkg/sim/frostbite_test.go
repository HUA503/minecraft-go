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

func TestFrostbiteThrowsIceBallAtRange(t *testing.T) {
	engine := NewEngine()
	engine.WorldTime = 14000
	player := engine.AddPlayer("frostbite ranged target", [16]byte{}, Vec3{X: .5, Y: 64, Z: 8.5})
	mob := engine.SpawnMob(MobFrostbite, Vec3{X: .5, Y: 64, Z: .5})
	mob.TickMob(engine)
	projectiles := engine.GetIceBallProjectiles()
	if len(projectiles) != 1 {
		t.Fatalf("frostbite projectiles=%d, want 1 ranged attack", len(projectiles))
	}
	if projectiles[0].OwnerID != -mob.ID || mob.AttackCooldown != 40 {
		t.Fatalf("projectile=%+v cooldown=%d, want mob-owned ice ball and 40 tick cooldown", projectiles[0], mob.AttackCooldown)
	}
	if player.Health != 20 {
		t.Fatalf("ranged attack directly changed player health to %.1f", player.Health)
	}
}

func TestFrostbiteUsesHostileMobRules(t *testing.T) {
	if !conduitHostileMob(MobFrostbite) {
		t.Fatal("conduit does not recognize frostbite as hostile")
	}
	engine := NewEngine()
	engine.mu.Lock()
	got := engine.mobExperienceRewardLocked(NewMobEntity(1, MobFrostbite, Vec3{Y: 64}))
	engine.mu.Unlock()
	if got != 5 {
		t.Fatalf("frostbite experience reward=%d, want 5", got)
	}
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
