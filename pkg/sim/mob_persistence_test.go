package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestMobsPersistAcrossSaveUnloadAndReload(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	defer storage.Close()

	engine := NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("set storage: %v", err)
	}
	chunk := world.NewChunk(world.ChunkPos{})
	foreign := nbt.NewCompound()
	foreign.Put("id", &nbt.StringTag{Value: "minecraft:allay"})
	foreign.Put("Pos", floatList(2.5, 65, 2.5))
	if err := chunk.SetEntities([]*nbt.CompoundTag{foreign}); err != nil {
		t.Fatalf("set foreign entity: %v", err)
	}
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	mob := engine.SpawnMob(MobRabbit, Vec3{X: 4.25, Y: 65.5, Z: 7.75})
	if mob == nil {
		t.Fatal("failed to spawn rabbit")
	}
	mob.Health = 2
	mob.RabbitVariant = RabbitToast
	mob.IsBaby = true
	mob.Velocity = Vec3{X: 0.12, Y: 0.03, Z: -0.04}
	mob.Yaw = 123.5
	mob.Pitch = -5.25
	mob.GlowingTicks = 157
	mob.addStatusEffect(inventory.FoodStatusEffect{ID: inventory.EffectPoison, DurationTicks: 83, Amplifier: 1})
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save mob chunk: %v", err)
	}
	if err := engine.UnloadChunk(chunk.Pos); err != nil {
		t.Fatalf("unload mob chunk: %v", err)
	}
	if len(engine.GetMobs()) != 0 {
		t.Fatalf("unloaded chunk kept active mobs: %+v", engine.GetMobs())
	}
	if _, err := engine.GetChunkInDimensionWithError(0, chunk.Pos); err != nil {
		t.Fatalf("reload mob chunk: %v", err)
	}
	mobs := engine.GetMobs()
	if len(mobs) != 1 {
		t.Fatalf("reloaded mobs = %+v, want one", mobs)
	}
	got := mobs[0]
	if got.ID != mob.ID || got.Dimension != 0 || got.Type != MobRabbit || got.RabbitVariant != RabbitToast || got.IsBaby != mob.IsBaby ||
		got.Position != mob.Position || got.Velocity != mob.Velocity || got.Yaw != mob.Yaw || got.Pitch != mob.Pitch || got.Health != mob.Health || got.GlowingTicks != mob.GlowingTicks ||
		got.EffectCount != 1 || got.ActiveEffects[0] != mob.ActiveEffects[0] {
		t.Fatalf("restored mob = %+v, want ID/type/state from %+v", got, *mob)
	}
	reloaded := engine.GetChunk(chunk.Pos)
	entities, err := reloaded.Entities()
	if err != nil {
		t.Fatalf("read reloaded entities: %v", err)
	}
	foundForeign := false
	for _, entity := range entities {
		if entity.GetString("id") == "minecraft:allay" {
			foundForeign = true
		}
	}
	if !foundForeign {
		t.Fatal("mob persistence discarded an unsupported entity from the chunk")
	}
}

func TestChickenEggTimerPersists(t *testing.T) {
	mob := NewMobEntity(19, MobChicken, Vec3{X: 4.5, Y: 65, Z: 4.5})
	mob.EggLayTicks = 3210
	encoded, err := mobEntityNBT(mob)
	if err != nil {
		t.Fatalf("encode chicken: %v", err)
	}
	decoded, recognized, err := parseMobEntity(encoded, 0)
	if err != nil || !recognized || decoded == nil {
		t.Fatalf("decode chicken=(%+v,%v,%v)", decoded, recognized, err)
	}
	if decoded.EggLayTicks != mob.EggLayTicks {
		t.Fatalf("restored egg timer=%d, want %d", decoded.EggLayTicks, mob.EggLayTicks)
	}
}

func TestSheepShearedStatePersists(t *testing.T) {
	mob := NewMobEntity(20, MobSheep, Vec3{X: 4.5, Y: 65, Z: 4.5})
	mob.Sheared = true
	encoded, err := mobEntityNBT(mob)
	if err != nil {
		t.Fatalf("encode sheep: %v", err)
	}
	decoded, recognized, err := parseMobEntity(encoded, 0)
	if err != nil || !recognized || decoded == nil || !decoded.Sheared {
		t.Fatalf("decode sheep=(%+v,%v,%v), want sheared state", decoded, recognized, err)
	}
}

func TestMooshroomEntityPersists(t *testing.T) {
	mob := NewMobEntity(21, MobMooshroom, Vec3{X: 4.5, Y: 65, Z: 4.5})
	encoded, err := mobEntityNBT(mob)
	if err != nil {
		t.Fatalf("encode mooshroom: %v", err)
	}
	if encoded.GetString("id") != "minecraft:mooshroom" {
		t.Fatalf("mooshroom entity id=%q", encoded.GetString("id"))
	}
	decoded, recognized, err := parseMobEntity(encoded, 0)
	if err != nil || !recognized || decoded == nil || decoded.Type != MobMooshroom {
		t.Fatalf("decode mooshroom=(%+v,%v,%v)", decoded, recognized, err)
	}
}

func TestSlimeSizePersists(t *testing.T) {
	mob := NewMobEntity(22, MobSlime, Vec3{X: 4.5, Y: 65, Z: 4.5})
	mob.SlimeSize = 2
	mob.MaxHealth = 4
	mob.Health = 3
	encoded, err := mobEntityNBT(mob)
	if err != nil {
		t.Fatalf("encode slime: %v", err)
	}
	decoded, recognized, err := parseMobEntity(encoded, 0)
	if err != nil || !recognized || decoded == nil || decoded.Type != MobSlime || decoded.SlimeSize != 2 || decoded.MaxHealth != 4 || decoded.Health != 3 {
		t.Fatalf("decode slime=(%+v,%v,%v)", decoded, recognized, err)
	}
}

func TestBeeStatePersists(t *testing.T) {
	mob := NewMobEntity(23, MobBee, Vec3{X: 4.5, Y: 65, Z: 4.5})
	mob.BeeHasNectar = true
	mob.BeeAngry = true
	mob.BeeNectarTicks = 140
	encoded, err := mobEntityNBT(mob)
	if err != nil {
		t.Fatalf("encode bee: %v", err)
	}
	if encoded.GetString("id") != "minecraft:bee" {
		t.Fatalf("bee id=%q", encoded.GetString("id"))
	}
	decoded, recognized, err := parseMobEntity(encoded, 0)
	if err != nil || !recognized || decoded == nil || decoded.Type != MobBee || !decoded.BeeHasNectar || !decoded.BeeAngry || decoded.BeeNectarTicks != 140 {
		t.Fatalf("decode bee=(%+v,%v,%v), want nectar and angry states", decoded, recognized, err)
	}
	mob.BeeHasNectar, mob.BeeNectarTicks, mob.BeeGoalKind = false, 0, 1
	mob.BeeGoalX, mob.BeeGoalY, mob.BeeGoalZ = 7, 65, 9
	encoded, err = mobEntityNBT(mob)
	if err != nil {
		t.Fatalf("encode foraging bee: %v", err)
	}
	decoded, recognized, err = parseMobEntity(encoded, 0)
	if err != nil || !recognized || decoded == nil || decoded.BeeGoalKind != 1 || decoded.BeeGoalX != 7 || decoded.BeeGoalY != 65 || decoded.BeeGoalZ != 9 {
		t.Fatalf("decode foraging bee=(%+v,%v,%v), want saved flower target", decoded, recognized, err)
	}
}

func TestStrayEntityUsesVanillaIdentityAndDrops(t *testing.T) {
	mob := NewMobEntity(17, MobStray, Vec3{X: 4.5, Y: 65, Z: 6.5})
	encoded, err := mobEntityNBT(mob)
	if err != nil {
		t.Fatalf("encode stray: %v", err)
	}
	if encoded.GetString("id") != "minecraft:stray" {
		t.Fatalf("stray entity name=%q, want minecraft:stray", encoded.GetString("id"))
	}
	decoded, recognized, err := parseMobEntity(encoded, 0)
	if err != nil || !recognized || decoded == nil || decoded.Type != MobStray {
		t.Fatalf("stray entity round trip=(%+v,%v,%v)", decoded, recognized, err)
	}
	if drops := decoded.DeathDrops(); len(drops) != 2 || drops[0].ItemID != 352 || drops[1].ItemID != 262 {
		t.Fatalf("stray drops=%+v, want bones and arrows", drops)
	}
}

func TestHuskEntityUsesVanillaIdentityAndDrops(t *testing.T) {
	mob := NewMobEntity(18, MobHusk, Vec3{X: 4.5, Y: 65, Z: 6.5})
	encoded, err := mobEntityNBT(mob)
	if err != nil {
		t.Fatalf("encode husk: %v", err)
	}
	if encoded.GetString("id") != "minecraft:husk" {
		t.Fatalf("husk entity name=%q, want minecraft:husk", encoded.GetString("id"))
	}
	decoded, recognized, err := parseMobEntity(encoded, 0)
	if err != nil || !recognized || decoded == nil || decoded.Type != MobHusk {
		t.Fatalf("husk entity round trip=(%+v,%v,%v)", decoded, recognized, err)
	}
	if drops := decoded.DeathDrops(); len(drops) != 1 || drops[0].ItemID != 367 {
		t.Fatalf("husk drops=%+v, want rotten flesh", drops)
	}
}

func TestZombieVillagerEntityUsesVanillaIdentityAndDrops(t *testing.T) {
	mob := NewMobEntity(19, MobZombieVillager, Vec3{X: 4.5, Y: 65, Z: 6.5})
	encoded, err := mobEntityNBT(mob)
	if err != nil {
		t.Fatalf("encode zombie villager: %v", err)
	}
	if encoded.GetString("id") != "minecraft:zombie_villager" {
		t.Fatalf("entity name=%q, want minecraft:zombie_villager", encoded.GetString("id"))
	}
	decoded, recognized, err := parseMobEntity(encoded, 0)
	if err != nil || !recognized || decoded == nil || decoded.Type != MobZombieVillager {
		t.Fatalf("zombie villager entity round trip=(%+v,%v,%v)", decoded, recognized, err)
	}
	if drops := decoded.DeathDrops(); len(drops) != 1 || drops[0].ItemID != 367 {
		t.Fatalf("zombie villager drops=%+v, want rotten flesh", drops)
	}
}

func TestCaveSpiderEntityUsesVanillaIdentityAndDrops(t *testing.T) {
	mob := NewMobEntity(20, MobCaveSpider, Vec3{X: 4.5, Y: 65, Z: 6.5})
	encoded, err := mobEntityNBT(mob)
	if err != nil {
		t.Fatalf("encode cave spider: %v", err)
	}
	if encoded.GetString("id") != "minecraft:cave_spider" {
		t.Fatalf("entity name=%q, want minecraft:cave_spider", encoded.GetString("id"))
	}
	decoded, recognized, err := parseMobEntity(encoded, 0)
	if err != nil || !recognized || decoded == nil || decoded.Type != MobCaveSpider {
		t.Fatalf("cave spider entity round trip=(%+v,%v,%v)", decoded, recognized, err)
	}
	if drops := decoded.DeathDrops(); len(drops) != 2 || drops[0].ItemID != 287 || drops[1].ItemID != 375 {
		t.Fatalf("cave spider drops=%+v, want string and spider eye", drops)
	}
}

func TestMalformedMobEntityDoesNotPartiallyRestoreChunkMobs(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	defer storage.Close()

	chunk := world.NewChunk(world.ChunkPos{})
	valid, err := mobEntityNBT(NewMobEntity(7, MobCow, Vec3{X: 1.5, Y: 65, Z: 1.5}))
	if err != nil {
		t.Fatalf("encode valid mob: %v", err)
	}
	malformed := nbt.NewCompound()
	malformed.Put("id", &nbt.StringTag{Value: "minecraft:zombie"})
	malformed.Put("Pos", floatList(2.5, 65, 2.5))
	malformed.Put("MinecraftGoMobType", &nbt.IntTag{Value: int32(MobZombie)})
	if err := chunk.SetEntities([]*nbt.CompoundTag{valid, malformed}); err != nil {
		t.Fatalf("set malformed entities: %v", err)
	}
	if err := storage.SaveChunk(chunk); err != nil {
		t.Fatalf("save malformed chunk: %v", err)
	}
	engine := NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("set storage: %v", err)
	}
	loaded, err := engine.GetChunkInDimensionWithError(0, chunk.Pos)
	if err == nil || loaded != nil {
		t.Fatalf("loaded chunk with malformed mob entity: chunk=%v err=%v", loaded, err)
	}
	if len(engine.Mobs) != 0 {
		t.Fatalf("partially restored mobs from rejected chunk: %+v", engine.Mobs)
	}
}

func TestKilledMobDoesNotReappearAfterChunkSaveAndReload(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	defer storage.Close()

	engine := NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("set storage: %v", err)
	}
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	mob := engine.SpawnMob(MobCow, Vec3{X: 1.5, Y: 65, Z: 1.5})
	if mob == nil {
		t.Fatal("failed to spawn cow")
	}
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save living mob: %v", err)
	}
	if _, killed := engine.DamageMob(mob.ID, 100); !killed {
		t.Fatal("cow was not killed")
	}
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save mob death: %v", err)
	}
	if err := engine.UnloadChunk(chunk.Pos); err != nil {
		t.Fatalf("unload mob chunk: %v", err)
	}
	if _, err := engine.GetChunkInDimensionWithError(0, chunk.Pos); err != nil {
		t.Fatalf("reload mob chunk: %v", err)
	}
	if mobs := engine.GetMobs(); len(mobs) != 0 {
		t.Fatalf("killed mob reappeared after reload: %+v", mobs)
	}
}

func TestTickDropsMobWithInvalidDimension(t *testing.T) {
	engine := NewEngine()
	mob := NewMobEntity(42, MobCow, Vec3{X: 1.5, Y: 65, Z: 1.5})
	mob.Dimension = 3
	engine.Mobs[mob.ID] = mob
	engine.Tick()
	if _, exists := engine.Mobs[mob.ID]; exists {
		t.Fatalf("mob with invalid dimension remained active: %+v", mob)
	}
}
