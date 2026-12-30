package sim

import (
	"math"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestDrinkWaterBottleAtFullHungerReturnsGlassBottle(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("drink-water-potion", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	player.Hunger = 20
	player.Inventory.Slots[0] = inventory.CreativeStackFromItem(inventory.CreativeItem{ID: inventory.ItemWaterPotion}, 1)
	if !engine.ConsumePotion(player.ID, 0) {
		t.Fatal("water bottle could not be consumed at full hunger")
	}
	if got := player.Inventory.Slots[0]; got.ItemID != inventory.ItemGlassBottle || got.Count != 1 {
		t.Fatalf("survival remainder=%+v, want one glass bottle", got)
	}
	if player.Hunger != 20 || player.EffectCount != 0 {
		t.Fatalf("water bottle unexpectedly changed hunger/effects: hunger=%d effects=%+v", player.Hunger, player.ActiveEffects[:player.EffectCount])
	}
	foundDrinkEvent := false
	for {
		select {
		case event := <-engine.Events:
			if event.Type == "player_drink" && event.PlayerID == player.ID && event.BlockID == inventory.ItemWaterPotion {
				foundDrinkEvent = true
			}
		default:
			if !foundDrinkEvent {
				t.Fatal("water bottle did not emit a player_drink event")
			}
			return
		}
	}
}

func TestDrinkPotionAppliesPotionComponentEffectAndCreativeKeepsBottle(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("drink-healing-potion", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	player.Health = 8
	player.Inventory.Slots[0] = inventory.PotionStack(inventory.ItemWaterPotion, "minecraft:strong_healing")
	if !engine.ConsumePotion(player.ID, 0) || player.Health != 16 {
		t.Fatalf("strong healing potion result: used stack=%+v health=%v", player.Inventory.Slots[0], player.Health)
	}
	if player.Inventory.Slots[0].ItemID != inventory.ItemGlassBottle {
		t.Fatalf("survival healing remainder=%+v", player.Inventory.Slots[0])
	}

	creative := NewEngine()
	creativePlayer := creative.AddPlayer("creative-drink-potion", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	creativePlayer.GameMode = 1
	creativePlayer.Health = 8
	creativePlayer.Inventory.Slots[0] = inventory.PotionStack(inventory.ItemWaterPotion, "minecraft:healing")
	if !creative.ConsumePotion(creativePlayer.ID, 0) || creativePlayer.Health != 12 {
		t.Fatalf("creative healing result: used stack=%+v health=%v", creativePlayer.Inventory.Slots[0], creativePlayer.Health)
	}
	if got := creativePlayer.Inventory.Slots[0]; got.ItemID != inventory.ItemWaterPotion || inventory.PotionType(got) != "minecraft:healing" {
		t.Fatalf("creative drink changed potion stack: %+v", got)
	}
}

func TestDrinkPotionRejectsUnknownPayloadWithoutConsuming(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("drink-unknown-potion", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	player.Inventory.Slots[0] = inventory.PotionStack(inventory.ItemWaterPotion, "minecraft:not_real")
	if engine.ConsumePotion(player.ID, 0) {
		t.Fatal("unknown potion payload was consumed")
	}
	if got := player.Inventory.Slots[0]; got.ItemID != inventory.ItemWaterPotion || inventory.PotionType(got) != "minecraft:not_real" {
		t.Fatalf("invalid potion changed during rejection: %+v", got)
	}
}

func TestDrinkPotionAppliesSpeedSlownessAndStrengthVariants(t *testing.T) {
	for _, tc := range []struct {
		potion    string
		effect    string
		duration  int
		amplifier int
	}{
		{"minecraft:swiftness", inventory.EffectSpeed, 3600, 0},
		{"minecraft:long_swiftness", inventory.EffectSpeed, 9600, 0},
		{"minecraft:strong_swiftness", inventory.EffectSpeed, 1800, 1},
		{"minecraft:slowness", inventory.EffectSlowness, 1800, 0},
		{"minecraft:strong_slowness", inventory.EffectSlowness, 400, 3},
		{"minecraft:strength", inventory.EffectStrength, 3600, 0},
		{"minecraft:strong_strength", inventory.EffectStrength, 1800, 1},
		{"minecraft:slow_falling", inventory.EffectSlowFalling, 1800, 0},
		{"minecraft:long_slow_falling", inventory.EffectSlowFalling, 4800, 0},
		{"minecraft:water_breathing", inventory.EffectWaterBreathing, 3600, 0},
		{"minecraft:long_water_breathing", inventory.EffectWaterBreathing, 9600, 0},
		{"minecraft:invisibility", inventory.EffectInvisibility, 3600, 0},
		{"minecraft:long_invisibility", inventory.EffectInvisibility, 9600, 0},
		{"minecraft:freezing", inventory.EffectFreezing, 900, 0},
		{"minecraft:long_freezing", inventory.EffectFreezing, 1800, 0},
		{"minecraft:infested", inventory.EffectInfested, 3600, 0},
		{"minecraft:oozing", inventory.EffectOozing, 3600, 0},
		{"minecraft:weaving", inventory.EffectWeaving, 3600, 0},
		{"minecraft:wind_charged", inventory.EffectWindCharged, 3600, 0},
	} {
		engine := NewEngine()
		player := engine.AddPlayer("drink-"+tc.potion, [16]byte{}, Vec3{Y: 70})
		player.Inventory.Slots[0] = inventory.PotionStack(inventory.ItemWaterPotion, tc.potion)
		if !engine.ConsumePotion(player.ID, 0) {
			t.Fatalf("could not drink %s", tc.potion)
		}
		if player.EffectCount != 1 || player.ActiveEffects[0].ID != tc.effect || player.ActiveEffects[0].DurationTicks != tc.duration || player.ActiveEffects[0].Amplifier != tc.amplifier {
			t.Errorf("%s applied %+v, want %s duration=%d amplifier=%d", tc.potion, player.ActiveEffects[:player.EffectCount], tc.effect, tc.duration, tc.amplifier)
		}
	}
}

func TestPlayerCanHoldAllSeventeenVanillaPotionEffects(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("all-potions", [16]byte{}, Vec3{Y: 70})
	effects := []string{
		inventory.EffectFireResistance, inventory.EffectInfested, inventory.EffectInvisibility,
		inventory.EffectJumpBoost, inventory.EffectNightVision, inventory.EffectOozing,
		inventory.EffectPoison, inventory.EffectRegeneration, inventory.EffectResistance,
		inventory.EffectSlowFalling, inventory.EffectSlowness, inventory.EffectSpeed,
		inventory.EffectStrength, inventory.EffectWaterBreathing, inventory.EffectWeakness,
		inventory.EffectWeaving, inventory.EffectWindCharged,
	}
	for _, id := range effects {
		engine.addPlayerEffectLocked(player, inventory.FoodStatusEffect{ID: id, DurationTicks: 3600})
	}
	if player.EffectCount != len(effects) {
		t.Fatalf("active effect count=%d, want all %d effects", player.EffectCount, len(effects))
	}
	for _, id := range effects {
		if activeEffectIndex(player, id) < 0 {
			t.Errorf("active effect list is missing %s", id)
		}
	}
}

func TestInfestedEffectCanSpawnSilverfishWhenPlayerTakesDamage(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("infested-hit", [16]byte{}, Vec3{X: 8.5, Y: 65, Z: 8.5})
	engine.addPlayerEffectLocked(player, inventory.FoodStatusEffect{ID: inventory.EffectInfested, DurationTicks: 3600})
	seed := uint64(1)
	for ; seed < 1000; seed++ {
		state := seed
		state ^= state << 13
		state ^= state >> 7
		state ^= state << 17
		if state%10 == 0 {
			break
		}
	}
	if seed == 1000 {
		t.Fatal("could not find deterministic seed for Infested spawn test")
	}
	engine.randomTickState = seed
	engine.DamagePlayer(player.ID, 1, "test")
	mobs := engine.GetMobs()
	if len(mobs) < 1 || len(mobs) > 2 {
		t.Fatalf("Infested damage spawned %d mobs, want one or two silverfish", len(mobs))
	}
	for _, mob := range mobs {
		if mob.Type != MobSilverfish {
			t.Fatalf("Infested damage spawned mob type %v, want silverfish", mob.Type)
		}
	}
}

func TestOozingEffectSpawnsTwoMediumSlimesOnMobDeath(t *testing.T) {
	engine := NewEngine()
	victim := engine.SpawnMob(MobCow, Vec3{X: 8.5, Y: 65, Z: 8.5})
	victim.addStatusEffect(inventory.FoodStatusEffect{ID: inventory.EffectOozing, DurationTicks: 3600})
	if _, killed := engine.DamageMob(victim.ID, victim.Health); !killed {
		t.Fatal("Oozing-affected mob survived lethal damage")
	}
	mobs := engine.GetMobs()
	if len(mobs) != 2 {
		t.Fatalf("Oozing spawned %d slimes, want 2", len(mobs))
	}
	for _, mob := range mobs {
		if mob.Type != MobSlime || mob.SlimeSize != 2 || mob.Health != 4 || mob.MaxHealth != 4 {
			t.Errorf("Oozing spawned unexpected slime: %+v", mob)
		}
	}
}

func TestOozingRespectsNearbySlimeCrammingLimit(t *testing.T) {
	engine := NewEngine()
	for index := 0; index < 24; index++ {
		engine.SpawnMob(MobSlime, Vec3{X: 8.5 + float64(index%4)*.2, Y: 65, Z: 8.5})
	}
	victim := engine.SpawnMob(MobCow, Vec3{X: 8.5, Y: 65, Z: 8.5})
	victim.addStatusEffect(inventory.FoodStatusEffect{ID: inventory.EffectOozing, DurationTicks: 3600})
	if _, killed := engine.DamageMob(victim.ID, victim.Health); !killed {
		t.Fatal("Oozing-affected mob survived lethal damage")
	}
	slimes := 0
	for _, mob := range engine.GetMobs() {
		if mob.Type == MobSlime {
			slimes++
		}
	}
	if slimes != 24 {
		t.Fatalf("nearby slime count after Oozing death=%d, want cap of 24", slimes)
	}
}

func TestWeavingEffectSpreadsCobwebsOnMobDeath(t *testing.T) {
	engine := NewEngine()
	for z := int32(7); z <= 9; z++ {
		for x := int32(7); x <= 9; x++ {
			engine.SetBlock(x, 64, z, inventory.ItemStone)
		}
	}
	victim := engine.SpawnMob(MobCow, Vec3{X: 8.5, Y: 65, Z: 8.5})
	victim.addStatusEffect(inventory.FoodStatusEffect{ID: inventory.EffectWeaving, DurationTicks: 3600})
	if _, killed := engine.DamageMob(victim.ID, victim.Health); !killed {
		t.Fatal("Weaving-affected mob survived lethal damage")
	}
	webs := 0
	for z := int32(7); z <= 9; z++ {
		for y := int32(64); y <= 66; y++ {
			for x := int32(7); x <= 9; x++ {
				if engine.GetBlock(x, y, z) == inventory.ItemCobweb {
					webs++
				}
			}
		}
	}
	if webs < 2 || webs > 3 {
		t.Fatalf("Weaving death placed %d cobwebs, want 2-3", webs)
	}
}

func TestWeavingEffectSpeedsMovementThroughCobwebs(t *testing.T) {
	engine := NewEngine()
	engine.SetBlock(8, 64, 8, inventory.ItemCobweb)
	player := engine.AddPlayer("weaving-cobweb", [16]byte{}, Vec3{X: 8.5, Y: 64, Z: 8.5})
	engine.addPlayerEffectLocked(player, inventory.FoodStatusEffect{ID: inventory.EffectWeaving, DurationTicks: 3600})
	position, _, _ := engine.MovePlayerRelative(player.ID, Vec3{X: 1, Y: -1}, 0, 0)
	if math.Abs(position.X-9.0) > 1e-6 || math.Abs(position.Y-63.5) > 1e-6 {
		t.Fatalf("movement with Weaving through cobweb ended at %+v, want x=9.0 y=63.5", position)
	}
}

func TestWindChargedEffectBurstsAndOozingWorksOnPlayerDeath(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("effect-death", [16]byte{}, Vec3{X: 8.5, Y: 65, Z: 8.5})
	engine.addPlayerEffectLocked(player, inventory.FoodStatusEffect{ID: inventory.EffectOozing, DurationTicks: 3600})
	engine.addPlayerEffectLocked(player, inventory.FoodStatusEffect{ID: inventory.EffectWindCharged, DurationTicks: 3600})
	nearby := engine.SpawnMob(MobCow, Vec3{X: 9.5, Y: 65, Z: 8.5})
	engine.DamagePlayer(player.ID, 100, "test")
	if player.IsAlive {
		t.Fatal("lethal damage did not kill player")
	}
	if nearby.Velocity.Length() == 0 {
		t.Fatal("Wind Charged death did not burst nearby mob")
	}
	slimes := 0
	for _, mob := range engine.GetMobs() {
		if mob.Type == MobSlime {
			slimes++
		}
	}
	if slimes != 2 {
		t.Fatalf("player Oozing death spawned %d slimes, want 2", slimes)
	}
}

func TestInfestedEffectCanSpawnSilverfishWhenMobTakesDamage(t *testing.T) {
	engine := NewEngine()
	victim := engine.SpawnMob(MobCow, Vec3{X: 8.5, Y: 65, Z: 8.5})
	victim.addStatusEffect(inventory.FoodStatusEffect{ID: inventory.EffectInfested, DurationTicks: 3600})
	seed := uint64(1)
	for ; seed < 1000; seed++ {
		state := seed
		state ^= state << 13
		state ^= state >> 7
		state ^= state << 17
		if state%10 == 0 {
			break
		}
	}
	if seed == 1000 {
		t.Fatal("could not find deterministic seed for Infested mob test")
	}
	engine.randomTickState = seed
	if _, killed := engine.DamageMob(victim.ID, 1); killed {
		t.Fatal("nonlethal damage killed the Infested mob")
	}
	mobs := engine.GetMobs()
	if len(mobs) < 2 || len(mobs) > 3 {
		t.Fatalf("Infested mob damage produced mob set %+v, want victim plus one or two silverfish", mobs)
	}
	victimPresent := false
	silverfish := 0
	for _, mob := range mobs {
		if mob.ID == victim.ID {
			victimPresent = true
		}
		if mob.Type == MobSilverfish {
			silverfish++
		}
	}
	if !victimPresent || silverfish < 1 || silverfish > 2 {
		t.Fatalf("Infested mob damage spawned %d silverfish, want one or two", silverfish)
	}
}

func TestFreezingEffectBuildsFrostSlowsAndDealsPeriodicDamage(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("freezing-effect", [16]byte{}, Vec3{X: .5, Y: 64, Z: .5})
	engine.addPlayerEffectLocked(player, inventory.FoodStatusEffect{ID: inventory.EffectFreezing, DurationTicks: 240})
	advance := func() {
		engine.tickPlayerStatusEffectsLocked(player)
		if player.HurtTimer > 0 {
			player.HurtTimer--
		}
	}
	for i := 0; i < 70; i++ {
		advance()
	}
	delta := applyPlayerMovementEffects(player, Vec3{X: 1})
	if player.FreezingTicks != 70 || delta.X < .749 || delta.X > .751 {
		t.Fatalf("partial freezing ticks=%d movement=%v, want 70 ticks and 0.75 scale", player.FreezingTicks, delta.X)
	}
	for i := 70; i < 140; i++ {
		advance()
	}
	if player.Health != 20 || player.FreezingTicks != 140 {
		t.Fatalf("fully frozen health=%v ticks=%d, want 20 health and 140 ticks", player.Health, player.FreezingTicks)
	}
	for i := 0; i < 80; i++ {
		advance()
	}
	if player.Health != 17 || player.FreezingTicks != 140 || player.FreezingDamageTicks != 0 {
		t.Fatalf("continued freezing health=%v ticks=%d, want 17 health and a 140-tick freeze meter", player.Health, player.FreezingTicks)
	}
}

func TestLeatherArmorPreventsFreezingProgressAndDamage(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("leather-freezing", [16]byte{}, Vec3{X: .5, Y: 64, Z: .5})
	player.Inventory.Armor[0] = inventory.ItemStack{ItemID: inventory.ItemLeatherBoots, Count: 1}
	engine.addPlayerEffectLocked(player, inventory.FoodStatusEffect{ID: inventory.EffectFreezing, DurationTicks: 200})
	for tick := 0; tick < 180; tick++ {
		engine.tickPlayerStatusEffectsLocked(player)
	}
	if player.Health != 20 || player.FreezingTicks != 0 {
		t.Fatalf("leather protection health=%v ticks=%d, want 20 health and no accumulated freezing", player.Health, player.FreezingTicks)
	}
	player.FreezingTicks = 100
	if got := applyPlayerMovementEffects(player, Vec3{X: 1}); got.X != 1 {
		t.Fatalf("leather armor did not prevent freeze slowdown: %v", got.X)
	}
}

func TestLavaContactClearsPlayerFreezingAndPausesDamage(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("lava-freezing", [16]byte{}, Vec3{X: .5, Y: 64, Z: .5})
	engine.SetBlock(0, 64, 0, inventory.FluidBlockState(true, 0))
	engine.addPlayerEffectLocked(player, inventory.FoodStatusEffect{ID: inventory.EffectFreezing, DurationTicks: 100})
	player.FreezingTicks = 140
	player.FreezingDamageTicks = 39
	engine.tickPlayerStatusEffectsLocked(player)
	if player.Health != 20 || player.FreezingTicks != 138 || player.FreezingDamageTicks != 0 {
		t.Fatalf("lava contact health=%v freeze=%d damageTicks=%d, want 20, 138, and reset", player.Health, player.FreezingTicks, player.FreezingDamageTicks)
	}
}

func TestSlowFallingPotionReducesGravityAndPreventsFallDamage(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("slow-falling", [16]byte{}, Vec3{X: .5, Y: 80, Z: .5})
	player.OnGround = false
	player.ActiveEffects[0] = world.PlayerStatusEffect{ID: inventory.EffectSlowFalling, DurationTicks: 100}
	player.EffectCount = 1
	engine.Tick()
	if player.Velocity.Y < -0.011 || player.Velocity.Y > -0.009 {
		t.Fatalf("slow-falling gravity velocity=%v, want about -0.01 blocks/tick", player.Velocity.Y)
	}
	player.Health = 20
	engine.DamagePlayer(player.ID, 12, "fall")
	if player.Health != 20 {
		t.Fatalf("Slow Falling did not prevent fall damage: health=%v", player.Health)
	}

	normalEngine := NewEngine()
	normal := normalEngine.AddPlayer("normal-fall", [16]byte{}, Vec3{X: .5, Y: 80, Z: .5})
	normal.OnGround = false
	normalEngine.Tick()
	if normal.Velocity.Y > -0.078 || normal.Velocity.Y < -0.079 {
		t.Fatalf("normal gravity velocity=%v, want about -0.0784 blocks/tick after air drag", normal.Velocity.Y)
	}
}

func TestSpeedAndSlownessPotionsChangePlayerMovement(t *testing.T) {
	makeEngine := func(effect string) (*Engine, *PlayerEntity) {
		engine := NewEngine()
		player := engine.AddPlayer("movement-potion", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
		player.ActiveEffects[0] = world.PlayerStatusEffect{ID: effect, DurationTicks: 100}
		player.EffectCount = 1
		return engine, player
	}
	base := NewEngine()
	basePlayer := base.AddPlayer("movement-base", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	basePos, _, _ := base.MovePlayerRelative(basePlayer.ID, Vec3{X: 1}, 0, 0)
	baseDistance := basePos.X - basePlayer.SpawnPos.X

	speedEngine, speedPlayer := makeEngine(inventory.EffectSpeed)
	speedPos, _, _ := speedEngine.MovePlayerRelative(speedPlayer.ID, Vec3{X: 1}, 0, 0)
	if speedPos.X-speedPlayer.SpawnPos.X <= baseDistance {
		t.Fatalf("Speed potion did not increase movement: base=%v speed=%v", baseDistance, speedPos.X-speedPlayer.SpawnPos.X)
	}

	slowEngine, slowPlayer := makeEngine(inventory.EffectSlowness)
	slowPos, _, _ := slowEngine.MovePlayerRelative(slowPlayer.ID, Vec3{X: 1}, 0, 0)
	if slowPos.X-slowPlayer.SpawnPos.X >= baseDistance {
		t.Fatalf("Slowness potion did not reduce movement: base=%v slowness=%v", baseDistance, slowPos.X-slowPlayer.SpawnPos.X)
	}
}

func TestTurtleMasterPotionVariantsApplyBothVanillaEffects(t *testing.T) {
	for _, tc := range []struct {
		name                           string
		duration, slowness, resistance int
	}{
		{"minecraft:turtle_master", 400, 3, 2},
		{"minecraft:long_turtle_master", 800, 3, 2},
		{"minecraft:strong_turtle_master", 400, 5, 3},
	} {
		engine := NewEngine()
		player := engine.AddPlayer("turtle-master", [16]byte{}, Vec3{Y: 70})
		player.Inventory.Slots[0] = inventory.PotionStack(inventory.ItemWaterPotion, tc.name)
		if !engine.ConsumePotion(player.ID, 0) {
			t.Fatalf("could not drink %s", tc.name)
		}
		if player.EffectCount != 2 {
			t.Fatalf("%s applied %d effects, want 2: %+v", tc.name, player.EffectCount, player.ActiveEffects[:player.EffectCount])
		}
		if slow := player.ActiveEffects[0]; slow.ID != inventory.EffectSlowness || slow.DurationTicks != tc.duration || slow.Amplifier != tc.slowness {
			t.Errorf("%s slowness = %+v", tc.name, slow)
		}
		if resistance := player.ActiveEffects[1]; resistance.ID != inventory.EffectResistance || resistance.DurationTicks != tc.duration || resistance.Amplifier != tc.resistance {
			t.Errorf("%s resistance = %+v", tc.name, resistance)
		}
		player.HurtTimer = 0
		engine.DamagePlayer(player.ID, 10, "mob")
		wantHealth := float32(20 - (10 - 2*float32(tc.resistance+1)))
		if player.Health != wantHealth {
			t.Errorf("%s resistance health=%v, want %v", tc.name, player.Health, wantHealth)
		}
	}
}
