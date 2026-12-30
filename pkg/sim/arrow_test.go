package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
)

func TestArrowProjectileDamagesMobAndExpiresOnHit(t *testing.T) {
	e := NewEngine()
	mob := e.SpawnMob(MobZombie, Vec3{X: 2, Y: 64, Z: 0})
	if mob == nil {
		t.Fatal("failed to spawn target")
	}
	if e.SpawnArrowProjectile(1, Vec3{X: 0, Y: 64.8, Z: 0}, Vec3{X: 3, Y: 0, Z: 0}, true) == nil {
		t.Fatal("failed to spawn arrow")
	}
	e.mu.Lock()
	e.tickArrowProjectilesLocked(func(int32, int32, int32) int32 { return 0 })
	e.mu.Unlock()
	if mob.Health >= 20 {
		t.Fatalf("arrow left mob health unchanged: %v", mob.Health)
	}
	if got := e.GetArrowProjectiles(); len(got) != 0 {
		t.Fatalf("hit arrow remained active: %+v", got)
	}
}

func TestPiercingArrowContinuesThroughDistinctMobsAndStopsAtLevel(t *testing.T) {
	e := NewEngine()
	first := e.SpawnMob(MobZombie, Vec3{X: 0, Y: 64, Z: 2})
	second := e.SpawnMob(MobSkeleton, Vec3{X: 0, Y: 64, Z: 5})
	if first == nil || second == nil {
		t.Fatal("failed to spawn targets")
	}
	if e.SpawnArrowProjectileStack(1, inventory.ItemStack{ItemID: inventory.ItemArrow, Count: 1}, Vec3{Y: 64.8}, Vec3{Z: 3}, true, 1) == nil {
		t.Fatal("failed to spawn piercing arrow")
	}
	getAir := func(int32, int32, int32) int32 { return 0 }
	e.mu.Lock()
	e.tickArrowProjectilesLocked(getAir)
	e.mu.Unlock()
	if first.Health >= 20 || second.Health != 20 {
		t.Fatalf("after first impact healths=(%v,%v)", first.Health, second.Health)
	}
	active := e.GetArrowProjectiles()
	if len(active) != 1 || active[0].PiercedCount != 1 || len(active[0].HitMobIDs) != 1 || active[0].HitMobIDs[0] != first.ID {
		t.Fatalf("piercing state after first target=%+v", active)
	}
	e.mu.Lock()
	e.tickArrowProjectilesLocked(getAir)
	e.mu.Unlock()
	if second.Health >= 20 {
		t.Fatalf("piercing arrow did not damage second mob: %v", second.Health)
	}
	if active = e.GetArrowProjectiles(); len(active) != 0 {
		t.Fatalf("level-one piercing arrow remained after its second hit: %+v", active)
	}
}

func TestArrowPiercingLevelRejectsOutOfRange(t *testing.T) {
	e := NewEngine()
	stack := inventory.ItemStack{ItemID: inventory.ItemArrow, Count: 1}
	if e.SpawnArrowProjectileStack(1, stack, Vec3{}, Vec3{Z: 1}, true, 5) != nil {
		t.Fatal("accepted piercing level above IV")
	}
	if e.SpawnArrowProjectileStackWithOptions(1, stack, Vec3{}, Vec3{Z: 1}, true, ArrowProjectileOptions{ShotID: -1}) != nil {
		t.Fatal("accepted negative crossbow shot ID")
	}
}

func TestArrowHitEventPreservesCrossbowShotID(t *testing.T) {
	e := NewEngine()
	mob := e.SpawnMob(MobZombie, Vec3{X: 2, Y: 64, Z: 0})
	mob.Health = 1
	if e.SpawnArrowProjectileStackWithOptions(9, inventory.ItemStack{ItemID: inventory.ItemArrow, Count: 1}, Vec3{X: 0, Y: 64.8}, Vec3{X: 3}, false, ArrowProjectileOptions{ShotID: 42}) == nil {
		t.Fatal("failed to spawn shot-tagged arrow")
	}
	e.mu.Lock()
	e.tickArrowProjectilesLocked(func(int32, int32, int32) int32 { return 0 })
	e.mu.Unlock()
	select {
	case event := <-e.Events:
		if event.Type != "arrow_hit_entity" || event.ShotID != 42 || !event.Killed {
			t.Fatalf("arrow hit event=%+v, want killed event with shot ID 42", event)
		}
	default:
		t.Fatal("arrow hit did not emit an event")
	}
}

func TestSpectralArrowAppliesAndExpiresGlowingOnMob(t *testing.T) {
	e := NewEngine()
	mob := e.SpawnMob(MobZombie, Vec3{X: 2, Y: 64, Z: 0})
	if mob == nil {
		t.Fatal("failed to spawn target")
	}
	if e.SpawnArrowProjectileStack(1, inventory.ItemStack{ItemID: inventory.ItemSpectralArrow, Count: 1}, Vec3{X: 0, Y: 64.8, Z: 0}, Vec3{X: 3, Y: 0, Z: 0}, true) == nil {
		t.Fatal("failed to spawn spectral arrow")
	}
	e.mu.Lock()
	e.tickArrowProjectilesLocked(func(int32, int32, int32) int32 { return 0 })
	e.mu.Unlock()
	if mob.GlowingTicks != 200 {
		t.Fatalf("spectral arrow glowing timer=%d, want 200 ticks", mob.GlowingTicks)
	}
	mob.tickMobWithBlockReader(e, func(int32, int32, int32) int32 { return 0 })
	if mob.GlowingTicks != 199 {
		t.Fatalf("glowing timer after one tick=%d, want 199", mob.GlowingTicks)
	}
}

func TestSpectralArrowAppliesGlowingToPlayer(t *testing.T) {
	e := NewEngine()
	player := e.AddPlayer("spectral target", [16]byte{8}, Vec3{X: 2, Y: 64, Z: 0})
	if e.SpawnArrowProjectileStack(99, inventory.ItemStack{ItemID: inventory.ItemSpectralArrow, Count: 1}, Vec3{X: 0, Y: 64.8, Z: 0}, Vec3{X: 3, Y: 0, Z: 0}, false) == nil {
		t.Fatal("failed to spawn spectral arrow")
	}
	e.mu.Lock()
	e.tickArrowProjectilesLocked(func(int32, int32, int32) int32 { return 0 })
	e.mu.Unlock()
	if player.EffectCount != 1 || player.ActiveEffects[0].ID != inventory.EffectGlowing || player.ActiveEffects[0].DurationTicks != 200 {
		t.Fatalf("spectral player effects=%+v", player.ActiveEffects[:player.EffectCount])
	}
}

func TestTippedPoisonArrowAppliesScaledPotionEffectToPlayer(t *testing.T) {
	e := NewEngine()
	player := e.AddPlayer("potion arrow target", [16]byte{9}, Vec3{X: 2, Y: 64, Z: 0})
	contents := nbt.NewCompound()
	contents.Put("potion", &nbt.StringTag{Value: "minecraft:poison"})
	components := nbt.NewCompound()
	components.Put("minecraft:potion_contents", contents)
	stack := inventory.ItemStack{ItemID: inventory.ItemTippedArrow, Count: 1, Components: components}
	if e.SpawnArrowProjectileStack(99, stack, Vec3{X: 0, Y: 64.8, Z: 0}, Vec3{X: 3, Y: 0, Z: 0}, false) == nil {
		t.Fatal("failed to spawn tipped arrow")
	}
	e.mu.Lock()
	e.tickArrowProjectilesLocked(func(int32, int32, int32) int32 { return 0 })
	e.mu.Unlock()
	if player.EffectCount != 1 || player.ActiveEffects[0].ID != inventory.EffectPoison || player.ActiveEffects[0].DurationTicks != 112 {
		t.Fatalf("tipped arrow effects=%+v, want poison scaled to 112 ticks", player.ActiveEffects[:player.EffectCount])
	}
}

func TestTippedPoisonArrowAppliesScaledPotionEffectToMob(t *testing.T) {
	e := NewEngine()
	mob := e.SpawnMob(MobZombie, Vec3{X: 2, Y: 64, Z: 0})
	contents := nbt.NewCompound()
	contents.Put("potion", &nbt.StringTag{Value: "minecraft:poison"})
	components := nbt.NewCompound()
	components.Put("minecraft:potion_contents", contents)
	stack := inventory.ItemStack{ItemID: inventory.ItemTippedArrow, Count: 1, Components: components}
	if e.SpawnArrowProjectileStack(99, stack, Vec3{X: 0, Y: 64.8, Z: 0}, Vec3{X: 3, Y: 0, Z: 0}, false) == nil {
		t.Fatal("failed to spawn tipped arrow")
	}
	e.mu.Lock()
	e.tickArrowProjectilesLocked(func(int32, int32, int32) int32 { return 0 })
	e.mu.Unlock()
	if mob.EffectCount != 1 || mob.ActiveEffects[0].ID != inventory.EffectPoison || mob.ActiveEffects[0].DurationTicks != 112 {
		t.Fatalf("tipped mob effects=%+v, want poison scaled to 112 ticks", mob.ActiveEffects[:mob.EffectCount])
	}
	mob.Health = 20
	mob.HurtTime = 0
	beforePoison := mob.Health
	for i := 0; i < 87; i++ {
		mob.HurtTime = 0
		if mob.tickStatusEffects(e) {
			t.Fatal("poison unexpectedly killed target")
		}
	}
	if mob.Health != beforePoison-4 {
		t.Fatalf("poison tick health=%v, want four poison ticks below %v", mob.Health, beforePoison)
	}
}

func TestMobWitherEffectCanKillAndRemovesMob(t *testing.T) {
	e := NewEngine()
	mob := e.SpawnMob(MobZombie, Vec3{X: 2, Y: 64, Z: 0})
	mob.Health = 1
	mob.addStatusEffect(inventory.FoodStatusEffect{ID: inventory.EffectWither, DurationTicks: 41})
	for i := 0; i < 40; i++ {
		if mob.tickStatusEffects(e) {
			if _, ok := e.Mobs[mob.ID]; ok {
				t.Fatal("dead mob remains in engine")
			}
			return
		}
	}
	t.Fatal("wither did not kill mob at its damage interval")
}

func TestArrowProjectileRejectsInvalidVelocity(t *testing.T) {
	e := NewEngine()
	if e.SpawnArrowProjectile(1, Vec3{}, Vec3{}, true) != nil {
		t.Fatal("accepted zero velocity")
	}
	if e.SpawnArrowProjectile(1, Vec3{}, Vec3{X: 129}, true) != nil {
		t.Fatal("accepted excessive velocity")
	}
}

func TestRecoverableArrowDropsOnBlockImpact(t *testing.T) {
	e := NewEngine()
	potionContents := nbt.NewCompound()
	potionContents.Put("potion", &nbt.StringTag{Value: "minecraft:strong_poison"})
	components := nbt.NewCompound()
	components.Put("minecraft:potion_contents", potionContents)
	stack := inventory.ItemStack{ItemID: inventory.ItemTippedArrow, Count: 1, Components: components}
	if e.SpawnArrowProjectileStack(1, stack, Vec3{X: .5, Y: 64.5, Z: .5}, Vec3{X: 1, Y: 0, Z: 0}, true) == nil {
		t.Fatal("failed to spawn recoverable arrow")
	}
	e.mu.Lock()
	e.tickArrowProjectilesLocked(func(x, y, z int32) int32 {
		if x == 1 && y == 64 && z == 0 {
			return inventory.ItemStone
		}
		return 0
	})
	e.mu.Unlock()
	if got := e.GetItemDrops(); len(got) != 1 || got[0].ItemID != inventory.ItemTippedArrow || got[0].PickupDelay <= 0 || got[0].Components.Get("minecraft:potion_contents").(*nbt.CompoundTag).GetString("potion") != "minecraft:strong_poison" {
		t.Fatalf("block-hit arrow drop = %+v", got)
	}
}

func TestCreativeArrowDoesNotDropOnBlockImpact(t *testing.T) {
	e := NewEngine()
	if e.SpawnArrowProjectile(1, Vec3{X: .5, Y: 64.5, Z: .5}, Vec3{X: 1, Y: 0, Z: 0}, false) == nil {
		t.Fatal("failed to spawn creative arrow")
	}
	e.mu.Lock()
	e.tickArrowProjectilesLocked(func(x, y, z int32) int32 {
		if x == 1 && y == 64 && z == 0 {
			return inventory.ItemStone
		}
		return 0
	})
	e.mu.Unlock()
	if got := e.GetItemDrops(); len(got) != 0 {
		t.Fatalf("creative arrow created drops: %+v", got)
	}
}
