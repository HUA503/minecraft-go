package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestBeeDamagedByPlayerFightsBackAndAppliesPoison(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	player := engine.AddPlayer("beekeeper", [16]byte{1}, Vec3{X: 1.2, Y: 64, Z: 0.5})
	bee := engine.SpawnMob(MobBee, Vec3{X: 0.5, Y: 64, Z: 0.5})
	if bee == nil {
		t.Fatal("failed to spawn bee")
	}
	if _, killed := engine.DamageMob(bee.ID, 1); killed {
		t.Fatal("bee died from a nonlethal hit")
	}
	if !bee.BeeAngry {
		t.Fatal("bee did not become angry after being damaged")
	}
	bee.tickBeeAI(engine, player, 0.7, engine.GetBlock)
	if bee.BeeAngry || bee.AttackCooldown != 40 {
		t.Fatalf("bee state after sting: angry=%v cooldown=%d", bee.BeeAngry, bee.AttackCooldown)
	}
	if player.Health != 18 {
		t.Fatalf("player health=%v, want 18 after bee sting", player.Health)
	}
	poisoned := false
	for _, effect := range player.ActiveEffects {
		if effect.ID == inventory.EffectPoison && effect.DurationTicks == 200 {
			poisoned = true
		}
	}
	if !poisoned {
		t.Fatalf("player effects=%+v, want 200-tick poison", player.ActiveEffects)
	}
}

func TestBeeFlightUsesControlledVerticalMovement(t *testing.T) {
	bee := NewMobEntity(4, MobBee, Vec3{X: 0.5, Y: 65, Z: 0.5})
	bee.BatTargetY = 67
	bee.tickBeeAI(nil, nil, 0, func(int32, int32, int32) int32 { return 0 })
	if bee.Velocity.Y <= 0 || bee.Velocity.Y > 0.08 {
		t.Fatalf("bee vertical velocity=%v, want controlled upward flight in (0, 0.08]", bee.Velocity.Y)
	}
}
