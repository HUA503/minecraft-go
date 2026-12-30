package sim

import "testing"

func TestArrowProjectileDamagesMobAndExpiresOnHit(t *testing.T) {
	e := NewEngine()
	mob := e.SpawnMob(MobZombie, Vec3{X: 2, Y: 64, Z: 0})
	if mob == nil {
		t.Fatal("failed to spawn target")
	}
	if e.SpawnArrowProjectile(1, Vec3{X: 0, Y: 64.8, Z: 0}, Vec3{X: 3, Y: 0, Z: 0}) == nil {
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
	if e.SpawnArrowProjectile(1, Vec3{}, Vec3{}) != nil {
		t.Fatal("accepted zero velocity")
	}
	if e.SpawnArrowProjectile(1, Vec3{}, Vec3{X: 129}) != nil {
		t.Fatal("accepted excessive velocity")
	}
}
