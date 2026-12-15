package sim

import (
	"math"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestThrownTridentDamagesMobAndDropsWornStack(t *testing.T) {
	engine := NewEngine()
	engine.SetWorldTime(18000)
	mob := engine.SpawnMob(MobZombie, Vec3{Y: 64, Z: 3})
	engine.SpawnTridentProjectile(1, inventory.ItemStack{ItemID: inventory.ItemTrident, Count: 1, Damage: 27}, Vec3{Y: 65}, Vec3{Z: 3}, true)
	engine.Tick()
	if mob.Health != mob.MaxHealth-8 {
		t.Fatalf("trident damage left zombie at %.1f health, want %.1f", mob.Health, mob.MaxHealth-8)
	}
	if len(engine.GetTridentProjectiles()) != 0 {
		t.Fatal("trident projectile remained active after hitting a mob")
	}
	drops := engine.GetItemDrops()
	var returned bool
	for _, drop := range drops {
		if drop.ItemID == inventory.ItemTrident && drop.Count == 1 && drop.Damage == 27 {
			returned = true
		}
	}
	if !returned {
		t.Fatalf("trident impact did not create a worn recoverable item: %+v", drops)
	}
}

func TestThrownTridentHitEmitsThrowerScopedEvent(t *testing.T) {
	engine := NewEngine()
	engine.SetWorldTime(18000)
	engine.SpawnMob(MobZombie, Vec3{Y: 64, Z: 3})
	engine.SpawnTridentProjectile(27, inventory.ItemStack{ItemID: inventory.ItemTrident, Count: 1}, Vec3{Y: 65}, Vec3{Z: 3}, true)
	engine.Tick()
	for len(engine.Events) > 0 {
		event := <-engine.Events
		if event.Type == "trident_hit_entity" {
			if event.PlayerID != 27 {
				t.Fatalf("trident hit event owner=%d, want 27", event.PlayerID)
			}
			return
		}
	}
	t.Fatal("trident hit did not emit an advancement event")
}

func TestThrownTridentStopsAtBlockAndCanBePickedUpWithDamage(t *testing.T) {
	engine := NewEngine()
	engine.SetWorldTime(18000)
	for z := int32(0); z <= 2; z++ {
		engine.SetBlock(0, 63, z, inventory.ItemStone)
	}
	engine.SetBlock(0, 65, 2, inventory.ItemStone)
	inv := inventory.NewPlayerInventory()
	engine.Players[1] = &PlayerEntity{ID: 1, Position: Vec3{Y: 64, Z: 2}, IsAlive: true, Inventory: inv}
	engine.SpawnTridentProjectile(1, inventory.ItemStack{ItemID: inventory.ItemTrident, Count: 1, Damage: 41}, Vec3{Y: 65, Z: 0}, Vec3{Z: 3}, true)
	engine.Tick()
	if len(engine.GetTridentProjectiles()) != 0 {
		t.Fatal("trident passed through a solid block")
	}
	for i := 0; i < 8; i++ {
		engine.Tick()
	}
	if got := inv.Slots[0]; got.ItemID != inventory.ItemTrident || got.Damage != 41 {
		t.Fatalf("picked-up trident = %+v, want original damage 41; drops=%+v players=%+v", got, engine.GetItemDrops(), engine.GetPlayerList())
	}
}

func TestThrownTridentRingsBellOnImpact(t *testing.T) {
	engine := NewEngine()
	engine.SetWorldTime(18000)
	bellPos := world.BlockPos{X: 0, Y: 65, Z: 2}
	engine.SetBlock(0, 64, 2, inventory.ItemStone)
	engine.SetBlock(bellPos.X, bellPos.Y, bellPos.Z,
		inventory.BellBlockState(inventory.BellFacingNorth, inventory.BellAttachmentFloor, false))
	if got := engine.GetBlock(bellPos.X, bellPos.Y, bellPos.Z); got == 0 {
		t.Fatal("bell fixture was not placed")
	}
	if hit := RaycastBlocks(Vec3{X: 0.5, Y: 65.5, Z: 0}, Vec3{Z: 1}, 3, engine.GetBlock); !hit.Hit || hit.BlockX != bellPos.X || hit.BlockY != bellPos.Y || hit.BlockZ != bellPos.Z {
		t.Fatalf("trident test raycast=%+v", hit)
	}
	engine.SpawnTridentProjectile(17,
		inventory.ItemStack{ItemID: inventory.ItemTrident, Count: 1},
		Vec3{X: 0.5, Y: 65.5, Z: 0}, Vec3{Z: 3}, false)
	engine.Tick()

	for len(engine.Events) > 0 {
		event := <-engine.Events
		if event.Type == "bell_ring" {
			if event.PlayerID != -1 || event.BlockPos != bellPos {
				t.Fatalf("projectile bell event=%+v, want position %v and world event owner", event, bellPos)
			}
			return
		}
	}
	t.Fatal("trident impact did not ring the bell")
}

func TestTridentProjectileRejectsInvalidLaunch(t *testing.T) {
	engine := NewEngine()
	firstID := engine.nextTridentID
	if got := engine.SpawnTridentProjectile(1, inventory.ItemStack{ItemID: inventory.ItemStone, Count: 1}, Vec3{}, Vec3{Z: 1}, true); got != nil {
		t.Fatalf("non-trident launch created projectile: %+v", got)
	}
	if got := engine.SpawnTridentProjectile(1, inventory.ItemStack{ItemID: inventory.ItemTrident, Count: 1}, Vec3{}, Vec3{}, true); got != nil {
		t.Fatalf("zero-velocity launch created projectile: %+v", got)
	}
	invalid := []struct {
		name     string
		stack    inventory.ItemStack
		position Vec3
		velocity Vec3
	}{
		{name: "nan position", stack: inventory.ItemStack{ItemID: inventory.ItemTrident, Count: 1}, position: Vec3{X: math.NaN()}, velocity: Vec3{Z: 1}},
		{name: "infinite velocity", stack: inventory.ItemStack{ItemID: inventory.ItemTrident, Count: 1}, velocity: Vec3{Z: math.Inf(1)}},
		{name: "excessive velocity", stack: inventory.ItemStack{ItemID: inventory.ItemTrident, Count: 1}, velocity: Vec3{Z: 129}},
		{name: "invalid stack count", stack: inventory.ItemStack{ItemID: inventory.ItemTrident, Count: 2}, velocity: Vec3{Z: 1}},
	}
	for _, test := range invalid {
		t.Run(test.name, func(t *testing.T) {
			if got := engine.SpawnTridentProjectile(1, test.stack, test.position, test.velocity, true); got != nil {
				t.Fatalf("invalid trident launch created projectile: %+v", got)
			}
		})
	}
	if engine.nextTridentID != firstID || len(engine.TridentProjectiles) != 0 {
		t.Fatalf("invalid launches mutated projectile state: nextID=%d projectiles=%d", engine.nextTridentID, len(engine.TridentProjectiles))
	}
}

func TestTickRemovesCorruptedTridentProjectilesBeforeRaycasting(t *testing.T) {
	engine := NewEngine()
	engine.TridentProjectiles = make(map[int32]*TridentProjectile)
	engine.TridentProjectiles[1] = nil
	engine.TridentProjectiles[2] = &TridentProjectile{
		ID: 2, Stack: inventory.ItemStack{ItemID: inventory.ItemTrident, Count: 1},
		Position: Vec3{X: math.NaN()}, Velocity: Vec3{Z: 1}, Recoverable: true,
	}
	engine.TridentProjectiles[3] = &TridentProjectile{
		ID: 3, Stack: inventory.ItemStack{ItemID: inventory.ItemTrident, Count: 1},
		Position: Vec3{Y: 64}, Velocity: Vec3{Y: math.Inf(1)}, Recoverable: true,
	}
	engine.TridentProjectiles[4] = &TridentProjectile{
		ID: 4, Stack: inventory.ItemStack{ItemID: inventory.ItemStone, Count: 1},
		Position: Vec3{Y: 64}, Velocity: Vec3{Z: 1}, Recoverable: true,
	}

	engine.Tick()
	if len(engine.TridentProjectiles) != 0 {
		t.Fatalf("tick retained %d corrupted trident projectiles", len(engine.TridentProjectiles))
	}
	if len(engine.ItemDrops) != 0 {
		t.Fatalf("corrupted projectiles produced item drops: %+v", engine.ItemDrops)
	}
}

func TestSegmentIntersectsAABBCoversHitAndMiss(t *testing.T) {
	min, max := Vec3{X: 2, Y: 0, Z: -1}, Vec3{X: 3, Y: 2, Z: 1}
	if tHit, hit := segmentIntersectsAABB(Vec3{}, Vec3{X: 4}, min, max); !hit || tHit < 0.49 || tHit > 0.51 {
		t.Fatalf("segment AABB hit = (%.3f, %t), want entry at 0.5", tHit, hit)
	}
	if _, hit := segmentIntersectsAABB(Vec3{}, Vec3{X: 1, Z: 4}, min, max); hit {
		t.Fatal("segment outside AABB reported a hit")
	}
}
