package sim

import (
	"math"
	"testing"
)

func TestSpawnMobRejectsInvalidTypeAndCoordinates(t *testing.T) {
	engine := NewEngine()
	firstMobID := engine.nextMobID
	invalid := []struct {
		name string
		typeID MobType
		pos Vec3
	}{
		{name: "unknown mob type", typeID: MobType(99), pos: Vec3{X: 1, Y: 64, Z: 1}},
		{name: "nan x", typeID: MobZombie, pos: Vec3{X: math.NaN(), Y: 64, Z: 1}},
		{name: "infinite y", typeID: MobCow, pos: Vec3{X: 1, Y: math.Inf(1), Z: 1}},
		{name: "outside world border", typeID: MobPig, pos: Vec3{X: 30_000_000, Y: 64, Z: 1}},
	}
	for _, test := range invalid {
		t.Run(test.name, func(t *testing.T) {
			if mob := engine.SpawnMob(test.typeID, test.pos); mob != nil {
				t.Fatalf("SpawnMob(%v, %+v) = %+v, want nil", test.typeID, test.pos, mob)
			}
		})
	}
	if len(engine.Mobs) != 0 {
		t.Fatalf("invalid spawns inserted %d mobs", len(engine.Mobs))
	}
	if engine.nextMobID != firstMobID {
		t.Fatalf("invalid spawns advanced nextMobID to %d, want %d", engine.nextMobID, firstMobID)
	}

	mob := engine.SpawnMob(MobZombie, Vec3{X: 1, Y: 64, Z: 1})
	if mob == nil || mob.ID != firstMobID || engine.Mobs[firstMobID] != mob {
		t.Fatalf("valid spawn = %+v, want mob ID %d installed in the engine", mob, firstMobID)
	}
}
