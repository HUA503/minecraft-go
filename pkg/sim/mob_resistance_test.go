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

func TestMobResistanceReducesFreezingDamageButNotPoison(t *testing.T) {
	engine := NewEngine()
	frozen := engine.SpawnMob(MobCow, Vec3{X: 10, Y: 65, Z: 10})
	frozen.addStatusEffect(inventory.FoodStatusEffect{ID: inventory.EffectResistance, DurationTicks: 100})
	if engine.damageMobDuringTickWithResistance(frozen, 1.5, true) {
		t.Fatal("non-lethal freezing damage killed mob")
	}
	if want := frozen.MaxHealth - 1.2; frozen.Health != want {
		t.Fatalf("Resistance I freezing health = %.2f, want %.2f", frozen.Health, want)
	}

	poisoned := engine.SpawnMob(MobCow, Vec3{X: 12, Y: 65, Z: 10})
	poisoned.addStatusEffect(inventory.FoodStatusEffect{ID: inventory.EffectResistance, DurationTicks: 100})
	if engine.damageMobDuringTick(poisoned, 1) {
		t.Fatal("non-lethal poison damage killed mob")
	}
	if want := poisoned.MaxHealth - 1; poisoned.Health != want {
		t.Fatalf("Resistance incorrectly reduced poison damage: health %.2f, want %.2f", poisoned.Health, want)
	}
}
