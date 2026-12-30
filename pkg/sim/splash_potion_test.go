package sim

import (
	"math"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestSplashPotionProjectileAppliesComponentEffectOnImpact(t *testing.T) {
	engine := NewEngine()
	owner := engine.AddPlayer("splash-owner", [16]byte{}, Vec3{Y: 64})
	target := engine.AddPlayer("splash-target", [16]byte{}, Vec3{Y: 64, Z: 2})
	target.Health = 8
	stack := inventory.PotionStack(inventory.ItemSplashPotion, "minecraft:strong_healing")
	if engine.SpawnSplashPotionProjectile(owner.ID, stack, Vec3{Y: 65, Z: 0}, Vec3{Z: 3}) == nil {
		t.Fatal("valid splash potion projectile was rejected")
	}
	engine.Tick()
	if target.Health <= 8 {
		t.Fatalf("splash healing did not affect nearby target: health=%v", target.Health)
	}
	if got := engine.GetSplashPotionProjectiles(); len(got) != 0 {
		t.Fatalf("impacted splash potion projectiles remain: %+v", got)
	}
}

func TestSplashFreezingPotionAffectsCowAndZombieIsImmune(t *testing.T) {
	engine := NewEngine()
	engine.SetWorldTime(18000)
	cow := engine.SpawnMob(MobCow, Vec3{X: .5, Y: 64, Z: .5})
	zombie := engine.SpawnMob(MobZombie, Vec3{X: 1, Y: 64, Z: .5})
	stray := engine.SpawnMob(MobStray, Vec3{X: 1.5, Y: 64, Z: .5})
	center := cow.Position.Add(Vec3{Y: mobProjectileHeightForMob(cow) * .5})
	engine.mu.Lock()
	engine.applySplashPotionLocked("minecraft:freezing", center)
	engine.mu.Unlock()
	if cow.FreezingEffectTicks != 900 {
		t.Fatalf("cow freezing duration=%d, want 900 ticks", cow.FreezingEffectTicks)
	}
	if zombie.FreezingEffectTicks != 0 {
		t.Fatalf("zombie freezing duration=%d, want immune", zombie.FreezingEffectTicks)
	}
	if stray.FreezingEffectTicks != 0 {
		t.Fatalf("stray freezing duration=%d, want immune", stray.FreezingEffectTicks)
	}
	for tick := 0; tick < 180; tick++ {
		cow.tickMobWithBlockReader(engine, engine.GetBlock)
	}
	if cow.Health != cow.MaxHealth-1.5 || cow.FreezingTicks != 140 {
		t.Fatalf("cow after freezing health=%v freeze=%d, want one 1.5 damage tick at full freeze", cow.Health, cow.FreezingTicks)
	}
}

func TestLavaContactClearsMobFreezingAndPausesDamage(t *testing.T) {
	engine := NewEngine()
	cow := engine.SpawnMob(MobCow, Vec3{X: .5, Y: 64, Z: .5})
	engine.SetBlock(0, 64, 0, inventory.FluidBlockState(true, 0))
	cow.FreezingEffectTicks = 100
	cow.FreezingTicks = 140
	cow.FreezingDamageTicks = 39
	if cow.tickFreezingEffect(engine, engine.GetBlock) {
		t.Fatal("cow unexpectedly died from freezing while touching lava")
	}
	if cow.Health != cow.MaxHealth || cow.FreezingTicks != 138 || cow.FreezingDamageTicks != 0 {
		t.Fatalf("lava contact mob health=%v freeze=%d damageTicks=%d, want unchanged health, 138, and reset", cow.Health, cow.FreezingTicks, cow.FreezingDamageTicks)
	}
}

func TestSplashPotionProjectileAppliesScaledTimedEffectAndExpiresAtImpact(t *testing.T) {
	engine := NewEngine()
	owner := engine.AddPlayer("splash-poison-owner", [16]byte{}, Vec3{Y: 64})
	target := engine.AddPlayer("splash-poison-target", [16]byte{}, Vec3{Y: 64, Z: 2})
	stack := inventory.PotionStack(inventory.ItemSplashPotion, "minecraft:long_poison")
	if engine.SpawnSplashPotionProjectile(owner.ID, stack, Vec3{Y: 65, Z: 0}, Vec3{Z: 3}) == nil {
		t.Fatal("valid poison splash was rejected")
	}
	engine.Tick()
	if target.EffectCount == 0 || target.ActiveEffects[0].ID != inventory.EffectPoison || target.ActiveEffects[0].DurationTicks <= 0 || target.ActiveEffects[0].DurationTicks >= 1800 {
		t.Fatalf("splash poison effect=%+v", target.ActiveEffects[:target.EffectCount])
	}
}

func TestSplashPotionAppliesTimedAndSecondaryEffectsToMobs(t *testing.T) {
	engine := NewEngine()
	cow := engine.SpawnMob(MobCow, Vec3{X: .5, Y: 64, Z: .5})
	player := engine.AddPlayer("turtle-master-target", [16]byte{3}, cow.Position)
	engine.mu.Lock()
	engine.applySplashPotionLocked("minecraft:long_turtle_master", cow.Position.Add(Vec3{Y: mobProjectileHeightForMob(cow) * .5}))
	engine.mu.Unlock()
	if cow.EffectCount != 2 {
		t.Fatalf("turtle master mob effects=%+v, want slowness and resistance", cow.ActiveEffects[:cow.EffectCount])
	}
	if cow.ActiveEffects[0].ID != inventory.EffectSlowness || cow.ActiveEffects[1].ID != inventory.EffectResistance {
		t.Fatalf("turtle master mob effects=%+v", cow.ActiveEffects[:cow.EffectCount])
	}
	if player.EffectCount != 2 || player.ActiveEffects[0].ID != inventory.EffectSlowness || player.ActiveEffects[1].ID != inventory.EffectResistance {
		t.Fatalf("turtle master player effects=%+v", player.ActiveEffects[:player.EffectCount])
	}

	poisoned := engine.SpawnMob(MobCow, Vec3{X: 1.5, Y: 64, Z: .5})
	engine.mu.Lock()
	engine.applySplashPotionLocked("minecraft:poison", poisoned.Position.Add(Vec3{Y: mobProjectileHeightForMob(poisoned) * .5}))
	engine.mu.Unlock()
	if poisoned.EffectCount != 1 || poisoned.ActiveEffects[0].ID != inventory.EffectPoison {
		t.Fatalf("splash poison mob effects=%+v", poisoned.ActiveEffects[:poisoned.EffectCount])
	}
}

func TestInstantPotionHealingAndHarmingFollowUndeadRules(t *testing.T) {
	engine := NewEngine()
	cow := engine.SpawnMob(MobCow, Vec3{X: .5, Y: 64, Z: .5})
	zombie := engine.SpawnMob(MobZombie, Vec3{X: 10.5, Y: 64, Z: .5})
	cow.Health, zombie.Health = 2, 10
	engine.mu.Lock()
	engine.applySplashPotionLocked("minecraft:healing", cow.Position.Add(Vec3{Y: mobProjectileHeightForMob(cow) * .5}))
	engine.applySplashPotionLocked("minecraft:harming", zombie.Position.Add(Vec3{Y: mobProjectileHeightForMob(zombie) * .5}))
	engine.mu.Unlock()
	if cow.Health != 6 {
		t.Fatalf("healing potion cow health=%v, want 6", cow.Health)
	}
	if zombie.Health != 16 {
		t.Fatalf("harming potion zombie health=%v, want 16", zombie.Health)
	}
}

func TestSplashPotionProjectileDoesNotCollideWithThrowerAtSpawn(t *testing.T) {
	engine := NewEngine()
	owner := engine.AddPlayer("splash-owner-clear", [16]byte{}, Vec3{Y: 64})
	stack := inventory.PotionStack(inventory.ItemSplashPotion, "minecraft:water")
	if engine.SpawnSplashPotionProjectile(owner.ID, stack, Vec3{Y: 65.6}, Vec3{Z: .5}) == nil {
		t.Fatal("valid splash potion projectile was rejected")
	}
	engine.Tick()
	if got := engine.GetSplashPotionProjectiles(); len(got) != 1 {
		t.Fatalf("projectile collided with its owner at spawn: %+v", got)
	}
}

func TestLingeringPotionImpactCreatesDecayingEffectCloud(t *testing.T) {
	engine := NewEngine()
	owner := engine.AddPlayer("lingering-owner", [16]byte{}, Vec3{Y: 64})
	target := engine.AddPlayer("lingering-target", [16]byte{}, Vec3{Y: 64, Z: 2})
	mob := engine.SpawnMob(MobCow, Vec3{Y: 64, Z: 2})
	stack := inventory.PotionStack(inventory.ItemLingeringPotion, "minecraft:long_poison")
	if engine.SpawnLingeringPotionProjectile(owner.ID, stack, Vec3{Y: 65, Z: 0}, Vec3{Z: 3}) == nil {
		t.Fatal("valid lingering potion projectile was rejected")
	}
	engine.Tick()
	clouds := engine.GetLingeringPotionClouds()
	if len(clouds) != 1 || clouds[0].Potion != "minecraft:long_poison" || clouds[0].Radius <= 0 || clouds[0].DurationTicks >= 600 {
		t.Fatalf("lingering cloud snapshot=%+v", clouds)
	}
	if target.EffectCount == 0 || target.ActiveEffects[0].ID != inventory.EffectPoison || target.ActiveEffects[0].DurationTicks <= 0 {
		t.Fatalf("cloud did not apply poison: %+v", target.ActiveEffects[:target.EffectCount])
	}
	if mob.EffectCount == 0 || mob.ActiveEffects[0].ID != inventory.EffectPoison || mob.ActiveEffects[0].DurationTicks <= 0 {
		t.Fatalf("cloud did not apply poison to mob: %+v", mob.ActiveEffects[:mob.EffectCount])
	}
	clouds[0].ReapplyAtTick[target.ID] = 0
	if got := engine.GetLingeringPotionClouds()[0].ReapplyAtTick[target.ID]; got == 0 {
		t.Fatal("cloud snapshot exposed mutable reapplication state")
	}
	clouds[0].ReapplyAtMobTick[mob.ID] = 0
	if got := engine.GetLingeringPotionClouds()[0].ReapplyAtMobTick[mob.ID]; got == 0 {
		t.Fatal("cloud snapshot exposed mutable mob reapplication state")
	}
}

func TestLingeringPotionCloudExpires(t *testing.T) {
	engine := NewEngine()
	engine.mu.Lock()
	engine.spawnLingeringPotionCloudLocked("minecraft:water", Vec3{Y: 64})
	for _, cloud := range engine.LingeringPotionClouds {
		cloud.DurationTicks = 1
		cloud.Radius = .01
	}
	engine.tickLingeringPotionCloudsLocked()
	engine.mu.Unlock()
	if got := engine.GetLingeringPotionClouds(); len(got) != 0 {
		t.Fatalf("expired clouds remain: %+v", got)
	}
}

func TestSplashPotionProjectileRejectsInvalidPayloadAndPrunesCorruption(t *testing.T) {
	engine := NewEngine()
	if got := engine.SpawnSplashPotionProjectile(1, inventory.ItemStack{ItemID: inventory.ItemSplashPotion, Count: 1}, Vec3{Y: 64}, Vec3{Z: 1}); got != nil {
		t.Fatalf("payload-free splash was accepted: %+v", got)
	}
	if got := engine.SpawnSplashPotionProjectile(1, inventory.PotionStack(inventory.ItemSplashPotion, "minecraft:water"), Vec3{Y: math.NaN()}, Vec3{Z: 1}); got != nil {
		t.Fatalf("invalid splash position was accepted: %+v", got)
	}
	engine.SplashPotionProjectiles[9] = nil
	engine.SplashPotionProjectiles[10] = &SplashPotionProjectile{ID: 10, Position: Vec3{X: math.NaN()}, Potion: "minecraft:water", Velocity: Vec3{Z: 1}}
	engine.Tick()
	if len(engine.GetSplashPotionProjectiles()) != 0 {
		t.Fatalf("corrupted splash projectiles survived tick: %+v", engine.GetSplashPotionProjectiles())
	}
}
