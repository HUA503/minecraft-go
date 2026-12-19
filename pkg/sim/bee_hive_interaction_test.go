package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestHarvestFullBeehiveWithShearsAndWithoutSmokeAngersBees(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	player := engine.AddPlayer("beekeeper", [16]byte{1}, Vec3{X: 3.5, Y: 64, Z: 3.5})
	pos := world.BlockPos{X: 4, Y: 64, Z: 4}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.BeeHiveBlockState(inventory.ItemBeehive, 2, 5))
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemShears, Count: 1}
	bee := engine.SpawnMob(MobBee, Vec3{X: 5.5, Y: 64, Z: 4.5})
	if bee == nil {
		t.Fatal("failed to spawn bee")
	}
	targeted, harvested := engine.HarvestBeeHive(player.ID, pos)
	if !targeted || !harvested {
		t.Fatalf("harvest result=(%v,%v), want targeted and harvested", targeted, harvested)
	}
	if state := engine.GetBlock(pos.X, pos.Y, pos.Z); state != inventory.BeeHiveBlockState(inventory.ItemBeehive, 2, 0) {
		t.Fatalf("hive state=%d, want honey level reset while keeping facing", state)
	}
	if player.Inventory.Slots[0].Damage != 1 {
		t.Fatalf("shears damage=%d, want 1", player.Inventory.Slots[0].Damage)
	}
	got := 0
	for _, stack := range player.Inventory.Slots {
		if stack.ItemID == inventory.ItemHoneycomb {
			got += stack.Count
		}
	}
	if got != 3 {
		t.Fatalf("honeycomb count=%d, want 3", got)
	}
	if !bee.BeeAngry {
		t.Fatal("nearby bee stayed calm after harvesting without smoke")
	}
}

func TestHarvestBeeNestWithBottleAndCampfireSmoke(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	player := engine.AddPlayer("beekeeper", [16]byte{2}, Vec3{X: 3.5, Y: 64, Z: 3.5})
	pos := world.BlockPos{X: 4, Y: 64, Z: 4}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.BeeHiveBlockState(inventory.ItemBeeNest, 1, 5))
	engine.SetBlock(pos.X, pos.Y-1, pos.Z, inventory.CampfireBlockState(inventory.ItemCampfire, inventory.CampfireFacingNorth, true, false, false))
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemGlassBottle, Count: 1}
	bee := engine.SpawnMob(MobBee, Vec3{X: 5.5, Y: 64, Z: 4.5})
	if bee == nil {
		t.Fatal("failed to spawn bee")
	}
	targeted, harvested := engine.HarvestBeeHive(player.ID, pos)
	if !targeted || !harvested {
		t.Fatalf("harvest result=(%v,%v), want targeted and harvested", targeted, harvested)
	}
	if got := player.Inventory.Slots[0]; got.ItemID != inventory.ItemHoneyBottle || got.Count != 1 {
		t.Fatalf("held item after bottle harvest=%+v, want one honey bottle", got)
	}
	if bee.BeeAngry {
		t.Fatal("lit campfire smoke should keep nearby bees calm")
	}
}

func TestUnripeBeehiveDoesNotConsumeTool(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	player := engine.AddPlayer("beekeeper", [16]byte{3}, Vec3{X: 3.5, Y: 64, Z: 3.5})
	pos := world.BlockPos{X: 4, Y: 64, Z: 4}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.BeeHiveBlockState(inventory.ItemBeehive, 0, 4))
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemShears, Count: 1}
	targeted, harvested := engine.HarvestBeeHive(player.ID, pos)
	if !targeted || harvested {
		t.Fatalf("unripe harvest result=(%v,%v), want targeted but not harvested", targeted, harvested)
	}
	if player.Inventory.Slots[0].Damage != 0 || engine.GetBlock(pos.X, pos.Y, pos.Z) != inventory.BeeHiveBlockState(inventory.ItemBeehive, 0, 4) {
		t.Fatal("unripe hive interaction changed the tool or hive state")
	}
}
