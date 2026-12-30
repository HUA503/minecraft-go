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
