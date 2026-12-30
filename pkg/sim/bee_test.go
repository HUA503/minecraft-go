package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestBeeDamagedByPlayerFightsBackAndAppliesPoison(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	player := engine.AddPlayer("beekeeper", [16]byte{1}, Vec3{X: 1.2, Y: 64, Z: 0.5})
	bee := engine.SpawnMob(MobBee, Vec3{X: 0.5, Y: 64, Z: 0.5})
	if bee == nil {
		t.Fatal("failed to spawn bee")
	}
	if _, killed := engine.DamageMob(bee.ID, 1); killed {
		t.Fatal("bee died from a nonlethal hit")
	}
	if !bee.BeeAngry {
		t.Fatal("bee did not become angry after being damaged")
	}
	bee.tickBeeAI(engine, player, 0.7, engine.GetBlock)
	if bee.BeeAngry || bee.AttackCooldown != 40 || bee.BeeStingDeathTicks != 1200 {
		t.Fatalf("bee state after sting: angry=%v cooldown=%d deathTicks=%d", bee.BeeAngry, bee.AttackCooldown, bee.BeeStingDeathTicks)
	}
	if player.Health != 18 {
		t.Fatalf("player health=%v, want 18 after bee sting", player.Health)
	}
	poisoned := false
	for _, effect := range player.ActiveEffects {
		if effect.ID == inventory.EffectPoison && effect.DurationTicks == 200 {
			poisoned = true
		}
	}
	if !poisoned {
		t.Fatalf("player effects=%+v, want 200-tick poison", player.ActiveEffects)
	}
}

func TestBeeDiesAfterStingingAndTimerSurvivesSave(t *testing.T) {
	bee := NewMobEntity(7, MobBee, Vec3{X: 0.5, Y: 64, Z: 0.5})
	bee.BeeStingDeathTicks = 2
	bee.tickBeeAI(nil, nil, 0, func(int32, int32, int32) int32 { return 0 })
	if !bee.IsAlive || bee.BeeStingDeathTicks != 1 {
		t.Fatalf("bee after first death countdown tick: alive=%v ticks=%d", bee.IsAlive, bee.BeeStingDeathTicks)
	}
	bee.tickBeeAI(nil, nil, 0, func(int32, int32, int32) int32 { return 0 })
	if bee.IsAlive || bee.Health != 0 || bee.BeeStingDeathTicks != 0 {
		t.Fatalf("bee after final death countdown tick: alive=%v health=%v ticks=%d", bee.IsAlive, bee.Health, bee.BeeStingDeathTicks)
	}

	bee = NewMobEntity(8, MobBee, Vec3{X: 0.5, Y: 64, Z: 0.5})
	bee.BeeStingDeathTicks = 1199
	encoded, err := mobEntityNBT(bee)
	if err != nil {
		t.Fatalf("encode bee with sting timer: %v", err)
	}
	decoded, recognized, err := parseMobEntity(encoded, 0)
	if err != nil || !recognized || decoded.BeeStingDeathTicks != 1199 {
		t.Fatalf("decode bee sting timer: recognized=%v ticks=%d err=%v", recognized, decoded.BeeStingDeathTicks, err)
	}
}

func TestBeeStingDeathRunsOozingEffect(t *testing.T) {
	engine := NewEngine()
	bee := engine.SpawnMob(MobBee, Vec3{X: 8.5, Y: 65, Z: 8.5})
	bee.BeeStingDeathTicks = 1
	bee.addStatusEffect(inventory.FoodStatusEffect{ID: inventory.EffectOozing, DurationTicks: 1200})
	bee.tickBeeAI(engine, nil, 0, engine.GetBlock)
	if bee.IsAlive {
		t.Fatal("bee survived final post-sting tick")
	}
	slimes := 0
	for _, mob := range engine.GetMobs() {
		if mob.Type == MobSlime {
			slimes++
		}
	}
	if slimes != 2 {
		t.Fatalf("bee with Oozing spawned %d slimes on sting death, want 2", slimes)
	}
}

func TestBeeFlightUsesControlledVerticalMovement(t *testing.T) {
	bee := NewMobEntity(4, MobBee, Vec3{X: 0.5, Y: 65, Z: 0.5})
	bee.BatTargetY = 67
	bee.tickBeeAI(nil, nil, 0, func(int32, int32, int32) int32 { return 0 })
	if bee.Velocity.Y <= 0 || bee.Velocity.Y > 0.08 {
		t.Fatalf("bee vertical velocity=%v, want controlled upward flight in (0, 0.08]", bee.Velocity.Y)
	}
}

func TestBeeMovesTowardMateWhileInLove(t *testing.T) {
	bee := NewMobEntity(4, MobBee, Vec3{X: 1, Y: 64, Z: 1})
	bee.LoveTicks = 300
	target := Vec3{X: 9, Y: 65, Z: 1}
	bee.tickBeeAI(nil, nil, 0, func(int32, int32, int32) int32 { return 0 }, &target)
	if bee.IsIdle || !bee.IsMoving || bee.Velocity.X <= 0 {
		t.Fatalf("bee did not fly toward mate: idle=%v moving=%v velocity=%+v", bee.IsIdle, bee.IsMoving, bee.Velocity)
	}
}

func TestPollenCarryingBeeCanGrowNearbyCrop(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	engine.SetBlock(1, 63, 1, inventory.FarmlandBlockState(7))
	cropPos := world.BlockPos{X: 1, Y: 64, Z: 1}
	engine.SetBlock(cropPos.X, cropPos.Y, cropPos.Z, inventory.CropBlockState(inventory.CropWheat, 2))
	engine.randomTickState = seedForBeePollination()
	bee := NewMobEntity(4, MobBee, Vec3{X: 1.5, Y: 65, Z: 1.5})
	bee.BeeHasNectar = true
	bee.BeeNectarTicks = 200
	engine.TickCount = 4
	bee.tickBeeAI(engine, nil, 0, engine.GetBlock)
	if age, ok := inventory.WheatCropAge(engine.GetBlock(cropPos.X, cropPos.Y, cropPos.Z)); !ok || age != 3 {
		t.Fatalf("pollinated wheat age=(%d,%v), want 3", age, ok)
	}
}

func seedForBeePollination() uint64 {
	for seed := uint64(1); ; seed++ {
		x := seed
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		if x%3 == 0 {
			return seed
		}
	}
}

func TestBeePollinatesFlowerAndDeliversNectarToHive(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	flower := world.BlockPos{X: 2, Y: 64, Z: 2}
	hive := world.BlockPos{X: 5, Y: 64, Z: 2}
	engine.SetBlock(flower.X, flower.Y, flower.Z, inventory.ItemDandelion)
	engine.SetBlock(hive.X, hive.Y, hive.Z, inventory.BeeHiveBlockState(inventory.ItemBeehive, 3, 2))
	bee := engine.SpawnMob(MobBee, Vec3{X: 2.5, Y: 64.5, Z: 2.5})
	if bee == nil {
		t.Fatal("failed to spawn bee")
	}
	engine.TickCount = int64(uint32(bee.ID) % 20)
	bee.tickBeeAI(engine, nil, 0, engine.GetBlock)
	if !bee.BeeHasNectar || bee.BeeNectarTicks != 200 {
		t.Fatalf("bee after flower visit: nectar=%v timer=%d", bee.BeeHasNectar, bee.BeeNectarTicks)
	}
	bee.BeeNectarTicks = 0
	bee.Position = Vec3{X: 5.5, Y: 64.5, Z: 2.5}
	bee.BeeGoalKind = 2
	bee.BeeGoalX, bee.BeeGoalY, bee.BeeGoalZ = hive.X, hive.Y, hive.Z
	engine.Tick()
	if bee.BeeHasNectar {
		t.Fatalf("bee retained nectar after return tick: goal=%d target=(%d,%d,%d) pos=%+v timer=%d tick=%d", bee.BeeGoalKind, bee.BeeGoalX, bee.BeeGoalY, bee.BeeGoalZ, bee.Position, bee.BeeNectarTicks, engine.TickCount)
	}
	if got := engine.GetBlock(hive.X, hive.Y, hive.Z); got != inventory.BeeHiveBlockState(inventory.ItemBeehive, 3, 3) {
		t.Fatalf("hive state after nectar delivery=%d, want honey level 3", got)
	}
}
