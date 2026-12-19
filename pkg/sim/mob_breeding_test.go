package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestFeedMobInFrontConsumesSpeciesFoodAndStartsLove(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	player := engine.AddPlayer("breeder", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWheat, Count: 2}
	mob := engine.SpawnMob(MobCow, Vec3{X: 0.5, Y: 64, Z: 2.5})
	if mob == nil {
		t.Fatal("failed to spawn cow")
	}
	origin := Vec3{X: 0.5, Y: 65, Z: 0.5}
	if gotType, targeted, fed := engine.FeedMobInFront(player.ID, origin, Vec3{Z: 1}, 5); gotType != MobCow || !targeted || !fed {
		t.Fatalf("FeedMobInFront()=(%v,%v,%v), want cow targeted and fed", gotType, targeted, fed)
	}
	if mob.LoveTicks != animalLoveDurationTicks || mob.LovePlayerID != player.ID {
		t.Fatalf("cow love state=(%d,%d), want (%d,%d)", mob.LoveTicks, mob.LovePlayerID, animalLoveDurationTicks, player.ID)
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemWheat, Count: 1}) {
		t.Fatalf("remaining wheat=%+v, want one", got)
	}
}

func TestFeedBabyAnimalConsumesFoodAndAdvancesGrowth(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	player := engine.AddPlayer("breeder", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWheat, Count: 2}
	baby := engine.SpawnMob(MobCow, Vec3{X: 0.5, Y: 64, Z: 2.5})
	if baby == nil {
		t.Fatal("failed to spawn calf")
	}
	baby.IsBaby, baby.AgeTicks = true, -24000
	origin := Vec3{X: 0.5, Y: 65, Z: 0.5}
	if _, targeted, fed := engine.FeedMobInFront(player.ID, origin, Vec3{Z: 1}, 5); !targeted || !fed {
		t.Fatalf("FeedMobInFront() targeted=%v fed=%v, want calf growth", targeted, fed)
	}
	if !baby.IsBaby || baby.AgeTicks != -21600 {
		t.Fatalf("calf growth state=(baby:%v age:%d), want age -21600", baby.IsBaby, baby.AgeTicks)
	}
	if got := player.Inventory.Slots[0]; got.Count != 1 || got.ItemID != inventory.ItemWheat {
		t.Fatalf("remaining wheat=%+v, want one", got)
	}
	select {
	case event := <-engine.Events:
		if event.Type != "player_join" { // The feed event is drained below.
			t.Fatalf("first event=%+v, want player_join", event)
		}
	default:
		t.Fatal("missing player_join event")
	}
	select {
	case event := <-engine.Events:
		if event.Type != "animal_grown" || event.PlayerID != player.ID {
			t.Fatalf("growth event=%+v", event)
		}
	default:
		t.Fatal("baby feeding did not emit animal_grown")
	}
}

func TestCreativeFeedingBabyDoesNotConsumeFood(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	player := engine.AddPlayer("creative", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	player.GameMode = 1
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWheat, Count: 1}
	baby := engine.SpawnMob(MobCow, Vec3{X: 0.5, Y: 64, Z: 2.5})
	if baby == nil {
		t.Fatal("failed to spawn calf")
	}
	baby.IsBaby, baby.AgeTicks = true, -100
	_, _, fed := engine.FeedMobInFront(player.ID, Vec3{X: 0.5, Y: 65, Z: 0.5}, Vec3{Z: 1}, 5)
	if !fed || baby.AgeTicks != -90 {
		t.Fatalf("creative feed result=(fed:%v age:%d)", fed, baby.AgeTicks)
	}
	if got := player.Inventory.Slots[0]; got.Count != 1 {
		t.Fatalf("creative feed consumed food: %+v", got)
	}
}

func TestAnimalBreedingFoodMatchesSpecies(t *testing.T) {
	cases := []struct {
		mob  MobType
		item int32
		want bool
	}{
		{MobCow, inventory.ItemWheat, true},
		{MobSheep, inventory.ItemWheat, true},
		{MobPig, inventory.ItemCarrot, true},
		{MobPig, inventory.ItemWheat, false},
		{MobChicken, inventory.ItemPumpkinSeeds, true},
		{MobChicken, inventory.ItemWheat, false},
		{MobRabbit, inventory.ItemGoldenCarrot, true},
		{MobTurtle, inventory.ItemSeagrass, true},
		{MobBee, inventory.ItemDandelion, true},
		{MobBee, inventory.ItemPinkPetals, true},
		{MobBee, inventory.FirstTallFlower + 2, true},
		{MobBee, inventory.ItemBrownMushroom, false},
		{MobBee, inventory.ItemWheat, false},
		{MobZombie, inventory.ItemWheat, false},
	}
	for _, tc := range cases {
		if got := animalBreedingFood(tc.mob, tc.item); got != tc.want {
			t.Errorf("animalBreedingFood(%v,%d)=%v, want %v", tc.mob, tc.item, got, tc.want)
		}
	}
}

func TestBeesCanBreedAndPersistBabyAge(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	player := engine.AddPlayer("beekeeper", [16]byte{6}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemDandelion, Count: 2}
	first := engine.SpawnMob(MobBee, Vec3{X: 0.5, Y: 64, Z: 2.5})
	second := engine.SpawnMob(MobBee, Vec3{X: 2.5, Y: 64, Z: 0.5})
	if first == nil || second == nil {
		t.Fatal("failed to spawn parent bees")
	}
	origin := Vec3{X: 0.5, Y: 64.33, Z: 0.5}
	if got, targeted, fed := engine.FeedMobInFront(player.ID, origin, Vec3{Z: 1}, 5); got != MobBee || !targeted || !fed {
		t.Fatalf("feed first bee=(%v,%v,%v)", got, targeted, fed)
	}
	if got, targeted, fed := engine.FeedMobInFront(player.ID, origin, Vec3{X: 1}, 5); got != MobBee || !targeted || !fed {
		t.Fatalf("feed second bee=(%v,%v,%v)", got, targeted, fed)
	}
	engine.mobMu.Lock()
	engine.mu.Lock()
	engine.tryBreedAnimalsLocked()
	engine.mu.Unlock()
	engine.mobMu.Unlock()
	var baby *MobEntity
	for _, mob := range engine.GetMobs() {
		if mob.Type == MobBee && mob.IsBaby {
			baby = &mob
			break
		}
	}
	if baby == nil || baby.AgeTicks != -24000 {
		t.Fatalf("bred bee=%+v, want newborn bee age -24000", baby)
	}
	encoded, err := mobEntityNBT(baby)
	if err != nil {
		t.Fatalf("encode baby bee: %v", err)
	}
	decoded, recognized, err := parseMobEntity(encoded, 0)
	if err != nil || !recognized || decoded == nil || decoded.Type != MobBee || !decoded.IsBaby || decoded.AgeTicks != -24000 {
		t.Fatalf("round-trip baby bee=(%+v,%v,%v)", decoded, recognized, err)
	}
}

func TestFeedMobDoesNotReadOutsideHotbar(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	player := engine.AddPlayer("breeder", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	player.Inventory.SelectedHotbar = 9
	player.Inventory.Slots[9] = inventory.ItemStack{ItemID: inventory.ItemWheat, Count: 1}
	mob := engine.SpawnMob(MobCow, Vec3{X: 0.5, Y: 64, Z: 2.5})
	if mob == nil {
		t.Fatal("failed to spawn cow")
	}
	_, targeted, fed := engine.FeedMobInFront(player.ID, Vec3{X: 0.5, Y: 65, Z: 0.5}, Vec3{Z: 1}, 5)
	if !targeted || fed {
		t.Fatalf("FeedMobInFront() targeted=%v fed=%v, want target but no feed", targeted, fed)
	}
	if got := player.Inventory.Slots[9]; got != (inventory.ItemStack{ItemID: inventory.ItemWheat, Count: 1}) {
		t.Fatalf("non-hotbar wheat was modified: %+v", got)
	}
}

func TestBreedReadyPairCreatesBabyAndCooldown(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	first := engine.SpawnMob(MobCow, Vec3{X: 2.5, Y: 64, Z: 2.5})
	second := engine.SpawnMob(MobCow, Vec3{X: 3.5, Y: 64, Z: 2.5})
	if first == nil || second == nil {
		t.Fatal("failed to spawn parent cows")
	}
	first.LoveTicks, first.LovePlayerID = 300, 1
	second.LoveTicks, second.LovePlayerID = 300, 1
	engine.mobMu.Lock()
	engine.mu.Lock()
	engine.tryBreedAnimalsLocked()
	engine.mu.Unlock()
	engine.mobMu.Unlock()

	mobs := engine.GetMobs()
	if len(mobs) != 3 {
		t.Fatalf("mob count=%d, want two parents plus baby", len(mobs))
	}
	var babies int
	for _, mob := range mobs {
		if mob.IsBaby {
			babies++
			if mob.Type != MobCow || mob.AgeTicks != -24000 {
				t.Fatalf("baby state=%+v, want a newborn cow", mob)
			}
		}
	}
	if babies != 1 {
		t.Fatalf("baby count=%d, want 1", babies)
	}
	if first.LoveTicks != 0 || second.LoveTicks != 0 || first.BreedingCooldown != animalBreedCooldownTicks || second.BreedingCooldown != animalBreedCooldownTicks {
		t.Fatalf("parent post-breed states=(%+v,%+v)", first, second)
	}
	select {
	case event := <-engine.Events:
		if event.Type != "animal_bred" || event.PlayerID != 1 {
			t.Fatalf("breed event=%+v", event)
		}
	default:
		t.Fatal("breeding did not emit animal_bred event")
	}
}

func TestLoveAnimalsChooseEachOtherAsStableTargets(t *testing.T) {
	first := NewMobEntity(10, MobCow, Vec3{X: 1, Y: 64, Z: 1})
	second := NewMobEntity(11, MobCow, Vec3{X: 9, Y: 64, Z: 1})
	otherSpecies := NewMobEntity(12, MobPig, Vec3{X: 2, Y: 64, Z: 1})
	first.LoveTicks, second.LoveTicks, otherSpecies.LoveTicks = 300, 300, 300
	targets := mobBreedingTargets([]*MobEntity{second, otherSpecies, first})
	if targets[first.ID] == nil || *targets[first.ID] != second.Position || targets[second.ID] == nil || *targets[second.ID] != first.Position {
		t.Fatalf("mutual breeding targets=%+v", targets)
	}
	if targets[otherSpecies.ID] != nil {
		t.Fatal("different species were paired as breeding targets")
	}
}

func TestLoveAnimalMovesTowardItsBreedingTarget(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	mob := NewMobEntity(10, MobCow, Vec3{X: 1, Y: 64, Z: 1})
	mob.LoveTicks = 300
	mob.IsIdle = true
	mob.Yaw = 90 // Facing toward +X.
	target := Vec3{X: 9, Y: 64, Z: 1}
	mob.tickPassiveAI(engine, engine.GetBlock, &target)
	if mob.IsIdle || mob.Velocity.X <= 0 {
		t.Fatalf("love animal did not move toward mate: idle=%v velocity=%+v", mob.IsIdle, mob.Velocity)
	}
}

func TestEngineTickMovesLoveAnimalsTowardTheirPair(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	for x := int32(0); x <= 10; x++ {
		engine.SetBlock(x, 63, 1, inventory.ItemDirt)
	}
	first := engine.SpawnMob(MobCow, Vec3{X: 1.5, Y: 64, Z: 1.5})
	second := engine.SpawnMob(MobCow, Vec3{X: 9.5, Y: 64, Z: 1.5})
	if first == nil || second == nil {
		t.Fatal("failed to spawn parent cows")
	}
	first.Yaw, second.Yaw = 90, 270
	first.LoveTicks, second.LoveTicks = 300, 300
	engine.Tick()
	if first.Position.X <= 1.5 || second.Position.X >= 9.5 {
		t.Fatalf("engine tick did not move parents toward each other: first=%v second=%v", first.Position, second.Position)
	}
}

func TestEngineTickMakesAnimalsFollowBreedingFood(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	for x := int32(0); x <= 10; x++ {
		engine.SetBlock(x, 63, 1, inventory.ItemDirt)
	}
	player := engine.AddPlayer("farmer", [16]byte{}, Vec3{X: 9.5, Y: 64, Z: 1.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWheat, Count: 1}
	cow := engine.SpawnMob(MobCow, Vec3{X: 1.5, Y: 64, Z: 1.5})
	if cow == nil {
		t.Fatal("failed to spawn cow")
	}
	cow.Yaw = 90
	engine.Tick()
	if cow.Position.X <= 1.5 {
		t.Fatalf("cow did not follow wheat-holding player: position=%v", cow.Position)
	}
}

func TestAdultChickenLaysEggAndResetsTimer(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	chicken := engine.SpawnMob(MobChicken, Vec3{X: 4.5, Y: 65, Z: 4.5})
	if chicken == nil {
		t.Fatal("failed to spawn chicken")
	}
	if chicken.EggLayTicks < 6000 || chicken.EggLayTicks > 12000 {
		t.Fatalf("initial egg timer=%d, want 6000..12000 ticks", chicken.EggLayTicks)
	}
	chicken.EggLayTicks = 1
	chicken.tickMobWithBlockReader(engine, engine.GetBlock)
	drops := engine.GetItemDrops()
	if len(drops) != 1 || drops[0].ItemID != inventory.ItemEgg || drops[0].Count != 1 {
		t.Fatalf("egg drops=%+v, want one egg item", drops)
	}
	if chicken.EggLayTicks < 6000 || chicken.EggLayTicks > 12000 {
		t.Fatalf("egg timer after laying=%d, want reset to 6000..12000", chicken.EggLayTicks)
	}
}

func TestBabyChickenDoesNotLayEgg(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	chicken := engine.SpawnMob(MobChicken, Vec3{X: 4.5, Y: 65, Z: 4.5})
	if chicken == nil {
		t.Fatal("failed to spawn chicken")
	}
	chicken.IsBaby = true
	chicken.AgeTicks = -100
	chicken.EggLayTicks = 1
	chicken.tickMobWithBlockReader(engine, engine.GetBlock)
	if drops := engine.GetItemDrops(); len(drops) != 0 {
		t.Fatalf("baby chicken laid eggs: %+v", drops)
	}
	if chicken.EggLayTicks != 1 {
		t.Fatalf("baby chicken egg timer=%d, want paused at 1", chicken.EggLayTicks)
	}
}

func TestTurtleBreedingLaysEggsOnSand(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	engine.SetBlock(8, 64, 8, 12) // sand
	first := engine.SpawnMob(MobTurtle, Vec3{X: 8.25, Y: 65, Z: 8.5})
	second := engine.SpawnMob(MobTurtle, Vec3{X: 8.75, Y: 65, Z: 8.5})
	if first == nil || second == nil {
		t.Fatal("failed to spawn parent turtles")
	}
	first.LoveTicks, first.LovePlayerID = 300, 1
	second.LoveTicks, second.LovePlayerID = 300, 1
	engine.mobMu.Lock()
	engine.mu.Lock()
	engine.tryBreedAnimalsLocked()
	engine.mu.Unlock()
	engine.mobMu.Unlock()

	eggs, hatch, ok := inventory.TurtleEggStateProperties(engine.GetBlock(8, 65, 8))
	if !ok || eggs < 1 || eggs > 4 || hatch != 0 {
		t.Fatalf("turtle egg state=(%d,%d,%v), want 1-4 fresh eggs", eggs, hatch, ok)
	}
	if got := len(engine.GetMobs()); got != 2 {
		t.Fatalf("turtle breeding created %d mobs, want parents only; offspring hatch from eggs", got)
	}
}

func TestMobBreedingStatePersists(t *testing.T) {
	mob := NewMobEntity(1, MobCow, Vec3{X: 2.5, Y: 64, Z: 2.5})
	mob.LoveTicks, mob.LovePlayerID, mob.BreedingCooldown = 123, 4, 55
	encoded, err := mobEntityNBT(mob)
	if err != nil {
		t.Fatalf("encode breeding mob: %v", err)
	}
	decoded, recognized, err := parseMobEntity(encoded, 0)
	if err != nil || !recognized {
		t.Fatalf("parse breeding mob=(%v,%v,%v)", decoded, recognized, err)
	}
	if decoded.LoveTicks != mob.LoveTicks || decoded.LovePlayerID != mob.LovePlayerID || decoded.BreedingCooldown != mob.BreedingCooldown {
		t.Fatalf("decoded breeding state=(%d,%d,%d), want (%d,%d,%d)", decoded.LoveTicks, decoded.LovePlayerID, decoded.BreedingCooldown, mob.LoveTicks, mob.LovePlayerID, mob.BreedingCooldown)
	}
}
