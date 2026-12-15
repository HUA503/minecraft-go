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
		{MobZombie, inventory.ItemWheat, false},
	}
	for _, tc := range cases {
		if got := animalBreedingFood(tc.mob, tc.item); got != tc.want {
			t.Errorf("animalBreedingFood(%v,%d)=%v, want %v", tc.mob, tc.item, got, tc.want)
		}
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
