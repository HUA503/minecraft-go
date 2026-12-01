package sim

import (
	"math"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestWindChargeKnocksBackWithoutDamage(t *testing.T) {
	e := NewEngine()
	e.SetWorldTime(18000)
	mob := e.SpawnMob(MobZombie, Vec3{Y: 64, Z: 2})
	if e.SpawnWindChargeProjectile(1, Vec3{X: 0, Y: 65, Z: 0}, Vec3{Z: 3}) == nil {
		t.Fatal("valid wind charge spawn rejected")
	}
	e.Tick()
	if mob.Health != mob.MaxHealth {
		t.Fatalf("wind charge dealt damage: health %.1f, want %.1f", mob.Health, mob.MaxHealth)
	}
	if mob.Velocity.Z <= 0 || mob.Velocity.Y <= 0 {
		t.Fatalf("wind charge failed to knock mob away/up: velocity %+v", mob.Velocity)
	}
	if len(e.GetWindChargeProjectiles()) != 0 {
		t.Fatal("projectile remained after entity impact")
	}
}

func TestWindChargeBlockImpactPushesNearbyPlayerIncludingOwner(t *testing.T) {
	e := NewEngine()
	e.SetWorldTime(18000)
	e.SetBlock(0, 65, 1, inventory.ItemStone)
	owner := &PlayerEntity{ID: 1, Position: Vec3{Y: 64, Z: 0}, IsAlive: true, Inventory: inventory.NewPlayerInventory()}
	nearby := &PlayerEntity{ID: 2, Position: Vec3{Y: 64, Z: 1.8}, IsAlive: true, Inventory: inventory.NewPlayerInventory()}
	e.Players[owner.ID], e.Players[nearby.ID] = owner, nearby
	e.SpawnWindChargeProjectile(owner.ID, Vec3{Y: 65, Z: 0}, Vec3{Z: 2})
	e.Tick()
	if owner.Velocity.Y <= 0 || nearby.Velocity.Y <= 0 {
		t.Fatalf("wind burst failed to launch nearby players: owner=%+v nearby=%+v", owner.Velocity, nearby.Velocity)
	}
	if len(e.GetWindChargeProjectiles()) != 0 {
		t.Fatal("projectile remained after block impact")
	}
}

func TestWindChargeKnockbackUpdatesClientDrivenPlayerSnapshot(t *testing.T) {
	e := NewEngine()
	e.SetWorldTime(18000)
	e.SetBlock(0, 65, 1, inventory.ItemStone)
	player := &PlayerEntity{ID: 1, Position: Vec3{Y: 64, Z: 0}, IsAlive: true, Inventory: inventory.NewPlayerInventory()}
	e.Players[player.ID] = player
	e.SetPlayerClientDriven(player.ID, true)
	e.SpawnWindChargeProjectile(player.ID, Vec3{Y: 65, Z: 0}, Vec3{Z: 2})
	e.Tick()
	players := e.GetPlayerList()
	if len(players) != 1 || players[0].Velocity != player.Velocity || players[0].Velocity.Y <= 0 {
		t.Fatalf("client-driven snapshot velocity=%+v, live velocity=%+v", players[0].Velocity, player.Velocity)
	}
}

func TestWindChargeRejectsInvalidAndPrunesCorruptedState(t *testing.T) {
	e := NewEngine()
	if got := e.SpawnWindChargeProjectile(1, Vec3{Y: math.NaN()}, Vec3{Z: 1}); got != nil {
		t.Fatalf("invalid position spawn accepted: %+v", got)
	}
	if got := e.SpawnWindChargeProjectile(1, Vec3{Y: 64}, Vec3{Z: math.Inf(1)}); got != nil {
		t.Fatalf("invalid velocity spawn accepted: %+v", got)
	}
	e.WindChargeProjectiles[9] = nil
	e.WindChargeProjectiles[10] = &WindChargeProjectile{ID: 10, Position: Vec3{X: math.NaN()}, Velocity: Vec3{Z: 1}}
	e.Tick()
	if len(e.WindChargeProjectiles) != 0 {
		t.Fatalf("corrupt projectiles survived tick: %+v", e.WindChargeProjectiles)
	}
}
