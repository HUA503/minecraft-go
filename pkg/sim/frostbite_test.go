package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world/gen"
)

func TestFrostbiteMeleeAppliesFreezingEffect(t *testing.T) {
	engine := NewEngine()
	engine.WorldTime = 14000
	player := engine.AddPlayer("frostbite target", [16]byte{}, Vec3{X: .5, Y: 64, Z: .5})
	mob := engine.SpawnMob(MobFrostbite, Vec3{X: .5, Y: 64, Z: 1.5})
	if mob == nil {
		t.Fatal("failed to spawn frostbite")
	}
	mob.AttackCooldown = 0
	mob.TickMob(engine)
	if player.Health != 17 {
		t.Fatalf("player health=%.1f, want 17 after frostbite melee", player.Health)
	}
	for index := 0; index < player.EffectCount; index++ {
		if effect := player.ActiveEffects[index]; effect.ID == inventory.EffectFreezing {
			if effect.DurationTicks != 200 {
				t.Fatalf("freezing duration=%d ticks, want 200 on normal difficulty", effect.DurationTicks)
			}
			return
		}
	}
	t.Fatal("frostbite melee did not apply freezing")
}

func TestFrostbiteThrowsIceBallAtRange(t *testing.T) {
	engine := NewEngine()
	engine.WorldTime = 14000
	player := engine.AddPlayer("frostbite ranged target", [16]byte{}, Vec3{X: .5, Y: 64, Z: 8.5})
	mob := engine.SpawnMob(MobFrostbite, Vec3{X: .5, Y: 64, Z: .5})
	mob.IceBallAmmo = 1
	mob.TickMob(engine)
	projectiles := engine.GetIceBallProjectiles()
	if len(projectiles) != 1 {
		t.Fatalf("frostbite projectiles=%d, want 1 ranged attack", len(projectiles))
	}
	if projectiles[0].OwnerID != -mob.ID || mob.AttackCooldown != 40 {
		t.Fatalf("projectile=%+v cooldown=%d, want mob-owned ice ball and 40 tick cooldown", projectiles[0], mob.AttackCooldown)
	}
	if mob.IceBallAmmo != 0 {
		t.Fatalf("frostbite ammo after one throw=%d, want 0", mob.IceBallAmmo)
	}
	if player.Health != 20 {
		t.Fatalf("ranged attack directly changed player health to %.1f", player.Health)
	}
}

func TestFrostbiteWithoutIceBallsDoesNotThrowAndApproaches(t *testing.T) {
	engine := NewEngine()
	engine.WorldTime = 14000
	engine.AddPlayer("frostbite empty target", [16]byte{}, Vec3{X: .5, Y: 64, Z: 8.5})
	mob := engine.SpawnMob(MobFrostbite, Vec3{X: .5, Y: 64, Z: .5})
	mob.IceBallAmmo = 0
	mob.TickMob(engine)
	if got := engine.GetIceBallProjectiles(); len(got) != 0 {
		t.Fatalf("empty frostbite threw projectiles: %+v", got)
	}
	if mob.Velocity.Z <= 0 {
		t.Fatalf("empty frostbite did not approach its target: velocity=%+v", mob.Velocity)
	}
}

func TestFrostbiteUsesHostileMobRules(t *testing.T) {
	if !conduitHostileMob(MobFrostbite) {
		t.Fatal("conduit does not recognize frostbite as hostile")
	}
	engine := NewEngine()
	engine.mu.Lock()
	got := engine.mobExperienceRewardLocked(NewMobEntity(1, MobFrostbite, Vec3{Y: 64}))
	engine.mu.Unlock()
	if got != 5 {
		t.Fatalf("frostbite experience reward=%d, want 5", got)
	}
}

func TestFrostbiteDropsVariableRottenFleshAndIceBalls(t *testing.T) {
	mob := NewMobEntity(1, MobFrostbite, Vec3{Y: 64})
	seenFlesh := make(map[int]bool)
	seenIceBalls := make(map[int]bool)
	for seed := uint64(0); seed < 16; seed++ {
		drops := mob.DeathDropsWithSeed(seed)
		counts := map[int32]int{}
		for _, drop := range drops {
			counts[drop.ItemID] = drop.Count
		}
		if got := counts[inventory.ItemRottenFlesh]; got < 0 || got > 2 {
			t.Fatalf("seed %d rotten flesh count=%d, want 0..2", seed, got)
		}
		if got := counts[inventory.ItemIceBall]; got < 0 || got > 3 {
			t.Fatalf("seed %d ice ball count=%d, want 0..3", seed, got)
		}
		seenFlesh[counts[inventory.ItemRottenFlesh]] = true
		seenIceBalls[counts[inventory.ItemIceBall]] = true
	}
	for count := 0; count <= 2; count++ {
		if !seenFlesh[count] {
			t.Fatalf("rotten flesh roll never produced %d", count)
		}
	}
	for count := 0; count <= 3; count++ {
		if !seenIceBalls[count] {
			t.Fatalf("ice ball roll never produced %d", count)
		}
	}
}

func TestFrostbitePersistenceRoundTrip(t *testing.T) {
	mob := NewMobEntity(63, MobFrostbite, Vec3{X: 4.5, Y: 65, Z: 6.5})
	mob.Dimension = 0
	mob.Health = 13
	mob.IsBaby = true
	mob.IceBallAmmo = 2
	mob.UnderwaterTicks = 1200
	mob.WaterConversionTicks = 42
	mob.WaterConversionStarted = true
	encoded, err := mobEntityNBT(mob)
	if err != nil {
		t.Fatalf("encode frostbite: %v", err)
	}
	decoded, recognized, err := parseMobEntity(encoded, 0)
	if err != nil || !recognized || decoded == nil {
		t.Fatalf("decode frostbite: mob=%+v recognized=%v err=%v", decoded, recognized, err)
	}
	if decoded.Type != MobFrostbite || decoded.Position != mob.Position || decoded.Health != 13 || !decoded.IsBaby || decoded.IceBallAmmo != 2 || decoded.UnderwaterTicks != 1200 || decoded.WaterConversionTicks != 42 || !decoded.WaterConversionStarted {
		t.Fatalf("round-trip frostbite = %+v, want preserved type, position, health, baby, ammo, and conversion state", decoded)
	}
}

func TestFrostbiteWaterConversionWaitsAndContinuesAfterLeavingWater(t *testing.T) {
	mob := NewMobEntity(1, MobFrostbite, Vec3{X: .5, Y: 64, Z: .5})
	underwater := func(int32, int32, int32) int32 { return 8 }
	for tick := 0; tick < 1199; tick++ {
		if tickFrostbiteWaterConversion(mob, underwater) {
			t.Fatalf("frostbite converted after only %d underwater ticks", tick+1)
		}
	}
	if mob.UnderwaterTicks != 1199 || mob.WaterConversionStarted {
		t.Fatalf("conversion started too early: underwater=%d started=%v", mob.UnderwaterTicks, mob.WaterConversionStarted)
	}
	tickFrostbiteWaterConversion(mob, underwater)
	if !mob.WaterConversionStarted || mob.WaterConversionTicks != 0 {
		t.Fatalf("conversion state after 1200 underwater ticks: %+v", mob)
	}
	air := func(int32, int32, int32) int32 { return 0 }
	for tick := 0; tick < 299; tick++ {
		if tickFrostbiteWaterConversion(mob, air) {
			t.Fatalf("frostbite converted after only %d conversion ticks", tick+1)
		}
	}
	if mob.Type != MobFrostbite || mob.WaterConversionTicks != 299 {
		t.Fatalf("conversion before 300 ticks: type=%v ticks=%d", mob.Type, mob.WaterConversionTicks)
	}
	if !tickFrostbiteWaterConversion(mob, air) || mob.Type != MobZombie {
		t.Fatalf("frostbite did not become zombie after 300 conversion ticks: %+v", mob)
	}
}

func TestNaturalFrostbiteSpawnPoolIsLimitedToColdBiomes(t *testing.T) {
	for _, biome := range []gen.BiomeType{gen.BiomeTaiga, gen.BiomeMountains} {
		found := false
		for _, mobType := range naturalHostileMobTypesForBiome(biome) {
			found = found || mobType == MobFrostbite
		}
		if !found {
			t.Errorf("cold biome %d spawn pool omitted frostbite", biome)
		}
	}
	for _, biome := range []gen.BiomeType{gen.BiomePlains, gen.BiomeForest, gen.BiomeDesert} {
		for _, mobType := range naturalHostileMobTypesForBiome(biome) {
			if mobType == MobFrostbite {
				t.Errorf("warm biome %d spawn pool included frostbite", biome)
			}
		}
	}
}

func TestIceBallHitEventRecordsFrostbiteKill(t *testing.T) {
	engine := NewEngine()
	mob := engine.SpawnMob(MobFrostbite, Vec3{Y: 64, Z: 3})
	mob.Health = 1
	engine.SpawnIceBallProjectile(91, Vec3{Y: 65}, Vec3{Z: 3})
	engine.Tick()
	select {
	case event := <-engine.Events:
		if event.Type != "ice_ball_hit" || event.PlayerID != 91 || event.MobType != MobFrostbite || !event.Killed {
			t.Fatalf("ice ball kill event = %+v, want frostbite kill by player 91", event)
		}
	default:
		t.Fatal("ice ball hit did not publish an event")
	}
}
