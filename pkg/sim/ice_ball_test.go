package sim

import (
	"math"
	"testing"
)

func TestIceBallProjectileDamageScalesWithImpactSpeed(t *testing.T) {
	engine := NewEngine()
	mob := engine.SpawnMob(MobZombie, Vec3{Y: 64, Z: 3})
	if engine.SpawnIceBallProjectile(91, Vec3{Y: 65}, Vec3{Z: 3}) == nil {
		t.Fatal("valid ice ball projectile was rejected")
	}
	engine.Tick()
	if want := mob.MaxHealth - 5; mob.Health != want {
		t.Fatalf("impact health=%.1f, want %.1f (ceil(3*1.395) damage)", mob.Health, want)
	}
	if mob.Velocity.Z <= 0 {
		t.Fatalf("ice ball did not knock mob away: velocity=%+v", mob.Velocity)
	}
	if len(engine.GetIceBallProjectiles()) != 0 {
		t.Fatal("ice ball remained after entity impact")
	}
}

func TestIceBallProjectileStopsAtBlockAndRejectsInvalidState(t *testing.T) {
	engine := NewEngine()
	for z := int32(0); z <= 2; z++ {
		engine.SetBlock(0, 63, z, 1)
	}
	engine.SetBlock(0, 65, 2, 1)
	engine.SpawnIceBallProjectile(1, Vec3{Y: 65}, Vec3{Z: 3})
	engine.Tick()
	if got := engine.GetIceBallProjectiles(); len(got) != 0 {
		t.Fatalf("ice ball passed through block: %+v", got)
	}
	if engine.SpawnIceBallProjectile(1, Vec3{Y: math.NaN()}, Vec3{Z: 1}) != nil {
		t.Fatal("accepted non-finite projectile position")
	}
}

func TestIceBallProjectileDamagesOtherPlayer(t *testing.T) {
	engine := NewEngine()
	owner := engine.AddPlayer("ice-ball-owner", [16]byte{1}, Vec3{Y: 65})
	target := engine.AddPlayer("ice-ball-target", [16]byte{2}, Vec3{Y: 65, Z: 3})
	engine.SpawnIceBallProjectile(owner.ID, Vec3{Y: 65.9}, Vec3{Z: 3})
	engine.mu.Lock()
	engine.tickIceBallProjectilesLocked(engine.getBlockLocked)
	engine.mu.Unlock()
	if target.Health != 15 {
		t.Fatalf("target health=%.1f, want 15 after ceil(3*1.395)=5 damage", target.Health)
	}
	if target.Velocity.Z <= 0 {
		t.Fatalf("ice ball did not knock player away: velocity=%+v", target.Velocity)
	}
}
