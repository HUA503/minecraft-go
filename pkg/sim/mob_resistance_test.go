package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestMobResistanceReducesDirectDamage(t *testing.T) {
	engine := NewEngine()
	mob := engine.SpawnMob(MobZombie, Vec3{X: 10, Y: 65, Z: 10})
	mob.addStatusEffect(inventory.FoodStatusEffect{ID: inventory.EffectResistance, DurationTicks: 100, Amplifier: 0})

	if _, killed := engine.DamageMob(mob.ID, 5); killed {
		t.Fatal("non-lethal hit killed mob")
	}
	if want := mob.MaxHealth - 4; mob.Health != want {
		t.Fatalf("Resistance I health = %.2f, want %.2f after 5 damage", mob.Health, want)
	}
}

func TestMobResistanceVBlocksDamageWithoutSettingHurtCooldown(t *testing.T) {
	engine := NewEngine()
	mob := engine.SpawnMob(MobZombie, Vec3{X: 10, Y: 65, Z: 10})
	mob.addStatusEffect(inventory.FoodStatusEffect{ID: inventory.EffectResistance, DurationTicks: 100, Amplifier: 4})

	if _, killed := engine.DamageMob(mob.ID, 5); killed {
		t.Fatal("fully resisted hit killed mob")
	}
	if mob.Health != mob.MaxHealth || mob.HurtTime != 0 {
		t.Fatalf("fully resisted hit changed mob: health %.2f/%.2f, hurt %d", mob.Health, mob.MaxHealth, mob.HurtTime)
	}
}

func TestMobFireResistancePreventsDaylightBurning(t *testing.T) {
	engine := NewEngine()
	engine.WorldTime = 6000
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	mob := engine.SpawnMob(MobZombie, Vec3{X: 0.5, Y: 64, Z: 0.5})
	mob.addStatusEffect(inventory.FoodStatusEffect{ID: inventory.EffectFireResistance, DurationTicks: 100})

	mob.TickMob(engine)
	if mob.BurningTicks != 0 || mob.Health != mob.MaxHealth {
		t.Fatalf("fire-resistant mob in daylight: burning=%d health=%.1f, want no burning or damage", mob.BurningTicks, mob.Health)
	}
}
