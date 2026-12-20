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
