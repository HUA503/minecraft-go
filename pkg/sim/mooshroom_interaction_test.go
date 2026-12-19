package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func setupMooshroomInteraction(t *testing.T, itemID int32, count int) (*Engine, *PlayerEntity, *MobEntity) {
	t.Helper()
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	player := engine.AddPlayer("mooshroom", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: itemID, Count: count}
	mob := engine.SpawnMob(MobMooshroom, Vec3{X: 0.5, Y: 64, Z: 2.5})
	if mob == nil {
		t.Fatal("failed to spawn mooshroom")
	}
	t.Cleanup(func() { _ = engine.CloseStorage() })
	return engine, player, mob
}

func TestBowlMilksMooshroomIntoStew(t *testing.T) {
	engine, player, mob := setupMooshroomInteraction(t, inventory.ItemModernBowl, 1)
	_, used := engine.UseMooshroomInFront(player.ID, Vec3{X: 0.5, Y: 65, Z: 0.5}, Vec3{Z: 1}, 5)
	if !used || player.Inventory.Slots[0] != (inventory.ItemStack{ItemID: inventory.ItemMushroomStew, Count: 1}) {
		t.Fatalf("milking used=%v slot=%+v", used, player.Inventory.Slots[0])
	}
	if mob.Type != MobMooshroom || len(engine.GetItemDrops()) != 0 {
		t.Fatalf("milking changed entity or dropped items: type=%v drops=%+v", mob.Type, engine.GetItemDrops())
	}
}

func TestShearsTurnMooshroomIntoCowAndDropMushrooms(t *testing.T) {
	engine, player, mob := setupMooshroomInteraction(t, inventory.ItemShears, 1)
	_, used := engine.UseMooshroomInFront(player.ID, Vec3{X: 0.5, Y: 65, Z: 0.5}, Vec3{Z: 1}, 5)
	if !used || mob.Type != MobCow {
		t.Fatalf("shearing used=%v mob type=%v, want cow", used, mob.Type)
	}
	encoded, err := mobEntityNBT(mob)
	if err != nil {
		t.Fatalf("save cow after shearing: %v", err)
	}
	if encoded.GetString("id") != "minecraft:cow" {
		t.Fatalf("sheared mooshroom saved as type %q", encoded.GetString("id"))
	}
	drops := engine.GetItemDrops()
	if len(drops) != 1 || drops[0].ItemID != inventory.ItemRedMushroom || drops[0].Count != 5 {
		t.Fatalf("shearing drops=%+v, want five red mushrooms", drops)
	}
	if player.Inventory.Slots[0].Damage != 1 {
		t.Fatalf("shears durability damage=%d, want 1", player.Inventory.Slots[0].Damage)
	}
}

func TestMooshroomDeathDropsCowLootAndMushrooms(t *testing.T) {
	mob := NewMobEntity(7, MobMooshroom, Vec3{X: 1.5, Y: 65, Z: 1.5})
	drops := mob.DeathDropsWithSeed(2)
	if len(drops) != 3 || drops[0].ItemID != 363 || drops[1].ItemID != 334 || drops[2].ItemID != inventory.ItemRedMushroom || drops[2].Count != 2 {
		t.Fatalf("mooshroom loot=%+v, want beef, leather, and two mushrooms", drops)
	}
}
