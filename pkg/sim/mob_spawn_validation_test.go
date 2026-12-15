package sim

import (
	"math"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestSpawnMobRejectsInvalidTypeAndCoordinates(t *testing.T) {
	engine := NewEngine()
	firstMobID := engine.nextMobID
	invalid := []struct {
		name   string
		typeID MobType
		pos    Vec3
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

func TestMobDamageAPIsRejectNonFiniteAndNonPositiveDamage(t *testing.T) {
	engine := NewEngine()
	mob := engine.SpawnMob(MobZombie, Vec3{X: 0.5, Y: 64, Z: 2})
	if mob == nil {
		t.Fatal("failed to set up damage target")
	}
	invalidDamage := []struct {
		name   string
		amount float32
	}{
		{name: "zero", amount: 0},
		{name: "negative", amount: -1},
		{name: "nan", amount: float32(math.NaN())},
		{name: "positive infinity", amount: float32(math.Inf(1))},
		{name: "negative infinity", amount: float32(math.Inf(-1))},
	}
	for _, test := range invalidDamage {
		t.Run(test.name, func(t *testing.T) {
			if drops, killed := engine.DamageMob(mob.ID, test.amount); killed || len(drops) != 0 {
				t.Fatalf("DamageMob returned drops=%v killed=%v for %v damage", drops, killed, test.amount)
			}
			if id, killed, hit, _, _ := engine.AttackMobInFront(
				Vec3{X: 0.5, Y: 64, Z: 0.5}, Vec3{Z: 1}, 5, test.amount,
			); id != 0 || killed || hit {
				t.Fatalf("AttackMobInFront returned id=%d killed=%v hit=%v for %v damage", id, killed, hit, test.amount)
			}
			if results := engine.AttackMobsAlongRay(
				Vec3{X: 0.5, Y: 64, Z: 0.5}, Vec3{Z: 1}, 0, 5, 0, test.amount,
			); len(results) != 0 {
				t.Fatalf("AttackMobsAlongRay returned %v for %v damage", results, test.amount)
			}
			if mob.Health != mob.MaxHealth || mob.HurtTime != 0 || !mob.IsAlive || engine.Mobs[mob.ID] != mob {
				t.Fatalf("invalid damage changed mob state: health=%v hurt=%d alive=%v", mob.Health, mob.HurtTime, mob.IsAlive)
			}
		})
	}
}

func TestMobAttackAPIsRejectNonFiniteGeometry(t *testing.T) {
	engine := NewEngine()
	mob := engine.SpawnMob(MobZombie, Vec3{X: 0.5, Y: 64, Z: 2})
	if mob == nil {
		t.Fatal("failed to set up attack target")
	}
	if id, killed, hit, _, _ := engine.AttackMobInFront(
		Vec3{X: math.NaN(), Y: 64}, Vec3{Z: 1}, 5, 2,
	); id != 0 || killed || hit {
		t.Fatalf("AttackMobInFront accepted a NaN origin: id=%d killed=%v hit=%v", id, killed, hit)
	}
	if results := engine.AttackMobsAlongRay(
		Vec3{X: 0.5, Y: 64, Z: 0.5}, Vec3{Z: math.Inf(1)}, 0, 5, 0, 2,
	); len(results) != 0 {
		t.Fatalf("AttackMobsAlongRay accepted an infinite look vector: %v", results)
	}
	properties, ok := inventory.GetSpearProperties(inventory.ItemWoodenSpear)
	if !ok {
		t.Fatal("wooden spear properties are missing")
	}
	if results := engine.AttackMobsWithSpearCharge(
		Vec3{X: 0.5, Y: 64}, Vec3{Z: 1}, Vec3{X: math.NaN()}, properties, 20,
	); len(results) != 0 {
		t.Fatalf("AttackMobsWithSpearCharge accepted a NaN velocity: %v", results)
	}
	if mob.Health != mob.MaxHealth || mob.HurtTime != 0 || !mob.IsAlive {
		t.Fatalf("invalid geometry changed mob state: health=%v hurt=%d alive=%v", mob.Health, mob.HurtTime, mob.IsAlive)
	}
}

func TestSpawnItemDropRejectsInvalidInputsWithoutConsumingID(t *testing.T) {
	engine := NewEngine()
	firstDropID := engine.nextItemDropID
	invalid := []struct {
		name   string
		itemID int32
		count  int
		pos    Vec3
		vel    Vec3
		delay  float64
	}{
		{name: "air item", itemID: inventory.ItemAir, count: 1, pos: Vec3{Y: 64}, delay: 0.2},
		{name: "zero count", itemID: inventory.ItemStone, count: 0, pos: Vec3{Y: 64}, delay: 0.2},
		{name: "oversized stack", itemID: inventory.ItemStone, count: 65, pos: Vec3{Y: 64}, delay: 0.2},
		{name: "nan position", itemID: inventory.ItemStone, count: 1, pos: Vec3{X: math.NaN(), Y: 64}, delay: 0.2},
		{name: "infinite velocity", itemID: inventory.ItemStone, count: 1, pos: Vec3{Y: 64}, vel: Vec3{Z: math.Inf(1)}, delay: 0.2},
		{name: "negative delay", itemID: inventory.ItemStone, count: 1, pos: Vec3{Y: 64}, delay: -1},
		{name: "nan delay", itemID: inventory.ItemStone, count: 1, pos: Vec3{Y: 64}, delay: math.NaN()},
	}
	for _, test := range invalid {
		t.Run(test.name, func(t *testing.T) {
			if drop := engine.SpawnItemDropWithDelay(test.itemID, test.count, test.pos, test.vel, test.delay); drop != nil {
				t.Fatalf("invalid item drop input created entity %+v", drop)
			}
		})
	}
	if len(engine.ItemDrops) != 0 || engine.nextItemDropID != firstDropID {
		t.Fatalf("invalid drops mutated state: drops=%d nextID=%d want nextID=%d", len(engine.ItemDrops), engine.nextItemDropID, firstDropID)
	}
	if drop := engine.SpawnItemDrop(inventory.ItemStone, 1, Vec3{Y: 64}, Vec3{}); drop == nil || drop.ID != firstDropID {
		t.Fatalf("valid item drop = %+v, want first ID %d", drop, firstDropID)
	}
}

func TestTickRemovesCorruptedItemDropStatesBeforePhysics(t *testing.T) {
	engine := NewEngine()
	engine.ItemDrops[1] = nil
	engine.ItemDrops[2] = &ItemDrop{ID: 2, ItemID: inventory.ItemStone, Count: 1, Position: Vec3{X: math.NaN(), Y: 64}}
	engine.ItemDrops[3] = &ItemDrop{ID: 3, ItemID: inventory.ItemStone, Count: 1, Position: Vec3{Y: 64}, Velocity: Vec3{X: math.Inf(1)}}
	engine.ItemDrops[4] = &ItemDrop{ID: 4, ItemID: inventory.ItemStone, Count: 1, Position: Vec3{Y: 64}, Age: math.NaN()}

	engine.Tick()
	if len(engine.ItemDrops) != 0 {
		t.Fatalf("tick retained %d corrupted item drops: %+v", len(engine.ItemDrops), engine.ItemDrops)
	}
}

func TestMaceKnockbackRejectsInvalidNumericInputs(t *testing.T) {
	engine := NewEngine()
	primary := engine.SpawnMob(MobZombie, Vec3{X: 0, Y: 64, Z: 0})
	victim := engine.SpawnMob(MobCow, Vec3{X: 1, Y: 64, Z: 0})
	if primary == nil || victim == nil {
		t.Fatal("failed to set up mace knockback targets")
	}
	invalid := []struct {
		name     string
		center   Vec3
		radius   float64
		strength float64
	}{
		{name: "nan center", center: Vec3{X: math.NaN()}, radius: 3, strength: 1},
		{name: "nan radius", center: Vec3{}, radius: math.NaN(), strength: 1},
		{name: "infinite radius", center: Vec3{}, radius: math.Inf(1), strength: 1},
		{name: "negative radius", center: Vec3{}, radius: -1, strength: 1},
		{name: "nan strength", center: Vec3{}, radius: 3, strength: math.NaN()},
		{name: "infinite strength", center: Vec3{}, radius: 3, strength: math.Inf(1)},
		{name: "excessive strength", center: Vec3{}, radius: 3, strength: 129},
	}
	for _, test := range invalid {
		t.Run(test.name, func(t *testing.T) {
			engine.ApplyMaceSmashKnockback(primary.ID, test.center, test.radius, test.strength)
			if victim.Velocity != (Vec3{}) {
				t.Fatalf("invalid knockback changed velocity to %+v", victim.Velocity)
			}
		})
	}
}

func TestRespawnRejectsInvalidPositionWithoutResurrectingPlayer(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("tester", [16]byte{}, Vec3{X: 1, Y: 64, Z: 1})
	engine.DamagePlayer(player.ID, 1000, "command")
	if player.IsAlive {
		t.Fatal("test setup did not kill the player")
	}
	originalPosition := player.Position
	for _, pos := range []Vec3{
		{X: math.NaN(), Y: 64, Z: 1},
		{X: 1, Y: math.Inf(1), Z: 1},
		{X: 30_000_000, Y: 64, Z: 1},
	} {
		engine.RespawnPlayer(player.ID, pos)
		if player.IsAlive || player.Position != originalPosition || player.SpawnPos != originalPosition {
			t.Fatalf("invalid respawn at %+v changed player state: alive=%v pos=%+v spawn=%+v", pos, player.IsAlive, player.Position, player.SpawnPos)
		}
	}
}

func TestEnderDragonRejectsInvalidDamageWithoutHealthCorruption(t *testing.T) {
	engine := NewEngine()
	engine.EnderDragon = &EnderDragon{Health: 200, IsAlive: true}
	for _, damage := range []float32{0, -1, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		if engine.DamageEnderDragon(damage) {
			t.Fatalf("invalid dragon damage %v reported a kill", damage)
		}
		if engine.EnderDragon.Health != 200 || !engine.EnderDragon.IsAlive || engine.EnderDragon.IsDying {
			t.Fatalf("invalid damage %v changed dragon state: %+v", damage, engine.EnderDragon)
		}
	}
}

func TestGetMobsAndTickIgnoreCorruptedMobStates(t *testing.T) {
	engine := NewEngine()
	valid := engine.SpawnMob(MobCow, Vec3{X: 1, Y: 64, Z: 1})
	if valid == nil {
		t.Fatal("failed to set up valid mob")
	}
	engine.Mobs[1] = nil
	engine.Mobs[2] = NewMobEntity(2, MobZombie, Vec3{X: math.NaN(), Y: 64, Z: 1})
	engine.Mobs[3] = NewMobEntity(3, MobSpider, Vec3{X: 1, Y: 64, Z: 1})
	engine.Mobs[3].Velocity.X = math.Inf(1)
	engine.Mobs[4] = NewMobEntity(4, MobType(99), Vec3{X: 1, Y: 64, Z: 1})
	engine.Mobs[5] = NewMobEntity(5, MobSheep, Vec3{X: 1, Y: 64, Z: 1})
	engine.Mobs[5].Health = float32(math.NaN())

	if got := engine.GetMobs(); len(got) != 1 || got[0].ID != valid.ID {
		t.Fatalf("GetMobs returned invalid entries: %+v", got)
	}
	if _, killed := engine.DamageMob(2, 1); killed {
		t.Fatal("DamageMob accepted a corrupted mob")
	}
	engine.Tick()
	if len(engine.Mobs) != 1 || engine.Mobs[valid.ID] != valid {
		t.Fatalf("tick did not retain only the valid mob: %+v", engine.Mobs)
	}
}

func TestTickAndNaturalSpawningDropNilEntityEntriesWithoutPanicking(t *testing.T) {
	engine := NewEngine()
	engine.Mobs[42] = nil
	engine.Players[42] = nil
	if players := engine.GetPlayerList(); len(players) != 0 {
		t.Fatalf("GetPlayerList returned nil entries as players: %+v", players)
	}
	engine.Players[42] = nil
	engine.mu.Lock()
	engine.tickNaturalMobSpawningLocked()
	engine.mu.Unlock()
	if _, exists := engine.Mobs[42]; exists {
		t.Fatal("natural mob spawning left a nil map entry behind")
	}
	engine.Players[42] = nil
	engine.Tick()
	if _, exists := engine.Players[42]; exists {
		t.Fatal("tick left a nil player map entry behind")
	}
}

func TestHostileMobAIHandlesExactPlayerOverlap(t *testing.T) {
	position := Vec3{X: 0.5, Y: 64, Z: 0.5}
	for _, mobType := range []MobType{MobZombie, MobHusk, MobSkeleton, MobStray, MobCreeper, MobEnderman, MobSpider, MobCaveSpider} {
		t.Run(mobType.String(), func(t *testing.T) {
			engine := NewEngine()
			engine.WorldTime = 13000 // spiders are hostile at night
			player := &PlayerEntity{ID: 1, IsAlive: true, Position: position, Inventory: inventory.NewPlayerInventory()}
			engine.Players[player.ID] = player

			mob := NewMobEntity(1, mobType, position)
			if mobType == MobEnderman {
				mob.IsAggro = true
			}
			mob.TickMob(engine)

			if !finiteVec3(mob.Velocity) {
				t.Fatalf("overlap produced non-finite velocity: %+v", mob.Velocity)
			}
			if !validMobState(mob) {
				t.Fatalf("overlap corrupted mob state: %+v", mob)
			}
		})
	}
}

func TestHuskDoesNotBurnInDaylight(t *testing.T) {
	engine := NewEngine()
	engine.WorldTime = 6000
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	husk := engine.SpawnMob(MobHusk, Vec3{X: 0.5, Y: 64, Z: 0.5})
	if husk == nil {
		t.Fatal("failed to spawn husk")
	}
	husk.TickMob(engine)
	if husk.BurningTicks != 0 || husk.Health != husk.MaxHealth {
		t.Fatalf("daylight husk state: burning=%d health=%.1f, want no ignition or damage", husk.BurningTicks, husk.Health)
	}
}

func TestZombieVillagerBurnsInDaylightLikeAZombie(t *testing.T) {
	engine := NewEngine()
	engine.WorldTime = 6000
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	mob := engine.SpawnMob(MobZombieVillager, Vec3{X: 0.5, Y: 64, Z: 0.5})
	if mob == nil {
		t.Fatal("failed to spawn zombie villager")
	}
	mob.TickMob(engine)
	if mob.BurningTicks == 0 || mob.Health != mob.MaxHealth-1 {
		t.Fatalf("daylight zombie villager state: burning=%d health=%.1f, want lit and one damage", mob.BurningTicks, mob.Health)
	}
}

func TestCaveSpiderPoisonsOnDaylightAttackByDifficulty(t *testing.T) {
	for _, tc := range []struct {
		name            string
		difficulty      int
		wantPoisonTicks int
		wantHealth      float32
	}{
		{"easy", 1, 0, 18},
		{"normal", 2, 140, 18},
		{"hard", 3, 300, 17},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := NewEngine()
			engine.WorldTime = 6000 // Unlike ordinary spiders, cave spiders stay hostile in daylight.
			engine.Difficulty = tc.difficulty
			player := engine.AddPlayer("cave spider target", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 1.5})
			engine.SetBlock(0, 63, 0, inventory.ItemStone)
			mob := engine.SpawnMob(MobCaveSpider, Vec3{X: 0.5, Y: 64, Z: 0.5})
			if mob == nil {
				t.Fatal("failed to spawn cave spider")
			}
			mob.TickMob(engine)
			if player.Health != tc.wantHealth {
				t.Fatalf("player health=%.1f, want %.1f", player.Health, tc.wantHealth)
			}
			poisonTicks := 0
			for index := 0; index < player.EffectCount; index++ {
				if player.ActiveEffects[index].ID == inventory.EffectPoison {
					poisonTicks = player.ActiveEffects[index].DurationTicks
				}
			}
			if poisonTicks != tc.wantPoisonTicks {
				t.Fatalf("poison duration=%d ticks, want %d", poisonTicks, tc.wantPoisonTicks)
			}
		})
	}
}

func TestCaveSpiderPoisonIsBlockedWithShieldedAttack(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("shielded cave spider target", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemShield, Count: 1}
	player.ShieldBlocking = true
	poison := inventory.FoodStatusEffect{ID: inventory.EffectPoison, DurationTicks: 140}
	engine.DamagePlayerFromWithEffect(player.ID, 2, "spider", Vec3{X: 0.5, Y: 64, Z: 2.5}, &poison)
	if player.Health != 20 {
		t.Fatalf("shielded player health=%.1f, want 20", player.Health)
	}
	for index := 0; index < player.EffectCount; index++ {
		if player.ActiveEffects[index].ID == inventory.EffectPoison {
			t.Fatalf("shielded attack applied poison for %d ticks", player.ActiveEffects[index].DurationTicks)
		}
	}
}

func TestStrayBurnsInDaylightLikeASkeleton(t *testing.T) {
	engine := NewEngine()
	engine.WorldTime = 6000
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	mob := engine.SpawnMob(MobStray, Vec3{X: 0.5, Y: 64, Z: 0.5})
	if mob == nil {
		t.Fatal("failed to spawn stray")
	}
	mob.TickMob(engine)
	if mob.BurningTicks == 0 || mob.Health != mob.MaxHealth-1 {
		t.Fatalf("daylight stray state: burning=%d health=%.1f, want lit and one damage", mob.BurningTicks, mob.Health)
	}
}

func TestRabbitMobHealthAndDrops(t *testing.T) {
	mob := NewMobEntity(1, MobRabbit, Vec3{X: 1, Y: 64, Z: 1})
	if mob.Health != 3 || mob.MaxHealth != 3 {
		t.Fatalf("rabbit health = %v/%v, want 3/3", mob.Health, mob.MaxHealth)
	}
	meat, hide, feet := 0, 0, 0
	const trials = 10000
	for seed := uint64(0); seed < trials; seed++ {
		for _, drop := range mob.DeathDropsWithSeed(seed) {
			if drop.Count != 1 {
				t.Fatalf("rabbit loot count = %+v, want a single item", drop)
			}
			switch drop.ItemID {
			case inventory.ItemRabbit:
				meat++
			case inventory.ItemRabbitHide:
				hide++
			case inventory.ItemRabbitFoot:
				feet++
			default:
				t.Fatalf("unexpected rabbit drop: %+v", drop)
			}
		}
	}
	if meat != trials/2 || hide != trials/2 || feet != trials/10 {
		t.Fatalf("rabbit drop distribution meat=%d hide=%d feet=%d over %d seeds", meat, hide, feet, trials)
	}
}

func TestRabbitVariantsAndHopping(t *testing.T) {
	seen := make(map[RabbitVariant]bool)
	for id := int32(1); id <= 100; id++ {
		mob := NewMobEntity(id, MobRabbit, Vec3{X: 1, Y: 64, Z: 1})
		if mob.RabbitVariant >= rabbitVariantCount {
			t.Fatalf("rabbit %d has invalid variant %d", id, mob.RabbitVariant)
		}
		seen[mob.RabbitVariant] = true
		if mob.RabbitVariant != NewMobEntity(id, MobRabbit, Vec3{}).RabbitVariant {
			t.Fatalf("rabbit %d variant is not stable", id)
		}
	}
	if len(seen) != rabbitNaturalVariantCount {
		t.Fatalf("rabbit spawn distribution covered %d of %d natural coat variants: %v", len(seen), rabbitNaturalVariantCount, seen)
	}

	engine := NewEngine()
	mob := NewMobEntity(1, MobRabbit, Vec3{X: 1, Y: 64, Z: 1})
	mob.IsIdle = false
	mob.WanderTicks = 1
	mob.TickMob(engine)
	if mob.Velocity.Y <= 0 || mob.HopCooldown == 0 {
		t.Fatalf("walking rabbit failed to hop: velocity=%+v cooldown=%d", mob.Velocity, mob.HopCooldown)
	}
	if !validMobState(mob) {
		t.Fatalf("rabbit hop corrupted entity state: %+v", mob)
	}
}

func TestBatHangsByDayAndFliesAtNight(t *testing.T) {
	engine := NewEngine()
	engine.SetBlock(0, 65, 0, inventory.ItemStone)
	mob := NewMobEntity(2, MobBat, Vec3{X: 0.5, Y: 64, Z: 0.5})
	mob.TickMob(engine)
	if !mob.IsHanging || mob.IsMoving || mob.Velocity != (Vec3{}) {
		t.Fatalf("bat under a ceiling did not hang in daytime: %+v", mob)
	}

	engine.SetBlock(0, 65, 0, inventory.ItemAir)
	engine.SetWorldTime(14000)
	mob.WanderTicks = 0
	mob.TickMob(engine)
	if mob.IsHanging || !mob.IsMoving || !finiteVec3(mob.Velocity) || mob.Position.Y <= 64 {
		t.Fatalf("bat failed to enter finite flight at night: %+v", mob)
	}
	if mob.Health != 6 || mob.MaxHealth != 6 || len(mob.DeathDrops()) != 0 {
		t.Fatalf("bat defaults are incorrect: health=%v/%v drops=%+v", mob.Health, mob.MaxHealth, mob.DeathDrops())
	}
}

func TestNaturalBatSpawnUsesRoofedCavesBelowSeaLevel(t *testing.T) {
	engine := NewEngine()
	engine.AddPlayer("bat-cave-test", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	engine.TickCount = 60
	angle := float64(engine.TickCount%360) * math.Pi / 180
	distance := 28.0 + float64((engine.TickCount*17)%20)
	x := int32(math.Floor(0.5 + distance*math.Cos(angle)))
	z := int32(math.Floor(0.5 + distance*math.Sin(angle)))
	for _, y := range []int32{50, 53} {
		engine.SetBlock(x, y, z, inventory.ItemStone)
	}

	engine.tickNaturalMobSpawningLocked()
	var bat *MobEntity
	for _, mob := range engine.Mobs {
		if mob.Type == MobBat {
			bat = mob
			break
		}
	}
	if bat == nil {
		t.Fatal("roofed cave below sea level did not spawn a bat")
	}
	if bat.Position.X != 0.5+distance*math.Cos(angle) || bat.Position.Y != 51 || bat.Position.Z != 0.5+distance*math.Sin(angle) {
		t.Fatalf("bat spawned at unexpected cave position: %+v", bat.Position)
	}
	bat.TickMob(engine)
	if !bat.IsHanging {
		t.Fatal("naturally spawned daytime cave bat did not hang beneath its roof")
	}
}

func TestNaturalBatSpawnRejectsOpenOrTooHighColumns(t *testing.T) {
	engine := NewEngine()
	engine.AddPlayer("bat-cave-test", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	engine.TickCount = 60
	angle := float64(engine.TickCount%360) * math.Pi / 180
	distance := 28.0 + float64((engine.TickCount*17)%20)
	x := int32(math.Floor(0.5 + distance*math.Cos(angle)))
	z := int32(math.Floor(0.5 + distance*math.Sin(angle)))
	engine.SetBlock(x, 65, z, inventory.ItemStone) // too high for bat caves
	engine.SetBlock(x, 66, z, inventory.ItemStone)
	engine.SetBlock(x, 40, z, inventory.ItemStone) // open cavity below

	engine.tickNaturalMobSpawningLocked()
	for _, mob := range engine.Mobs {
		if mob.Type == MobBat {
			t.Fatalf("bat spawned without a valid cave cavity: %+v", mob.Position)
		}
	}
}

func TestNaturalBatSpawnRespectsNearbyPopulationCap(t *testing.T) {
	engine := NewEngine()
	engine.AddPlayer("bat-cave-test", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	engine.TickCount = 60
	angle := float64(engine.TickCount%360) * math.Pi / 180
	distance := 28.0 + float64((engine.TickCount*17)%20)
	x := int32(math.Floor(0.5 + distance*math.Cos(angle)))
	z := int32(math.Floor(0.5 + distance*math.Sin(angle)))
	for _, y := range []int32{50, 53} {
		engine.SetBlock(x, y, z, inventory.ItemStone)
	}
	for i := int32(0); i < 8; i++ {
		if engine.SpawnMob(MobBat, Vec3{X: float64(i) + 0.5, Y: 64, Z: 0.5}) == nil {
			t.Fatalf("failed to install bat %d for population-cap setup", i)
		}
	}

	engine.tickNaturalMobSpawningLocked()
	if len(engine.Mobs) != 8 {
		t.Fatalf("natural bat spawn exceeded the nearby cap: got %d mobs, want 8", len(engine.Mobs))
	}
}
