package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestNetherBrewPotionAdvancementUsesVanillaTree(t *testing.T) {
	client := &Client{advancements: make(map[string]bool)}
	intoFire := advancementNodeByID(client.advancementNodes(), "minecraft:nether/obtain_blaze_rod")
	if intoFire.ID == "" || intoFire.ParentID != "minecraft:nether/find_fortress" || intoFire.IconItemID != inventory.ItemBlazeRod {
		t.Fatalf("Into Fire node = %+v", intoFire)
	}
	brewPotion := advancementNodeByID(client.advancementNodes(), "minecraft:nether/brew_potion")
	if brewPotion.ID == "" || brewPotion.ParentID != intoFire.ID || brewPotion.IconItemID != inventory.ItemWaterPotion || brewPotion.Title != "本地酿造厂" {
		t.Fatalf("Local Brewery node = %+v", brewPotion)
	}

	client.recordObtainedItem(inventory.ItemBlazeRod)
	if !client.advancements[intoFire.ID] {
		t.Fatal("obtaining a blaze rod did not unlock Into Fire")
	}
	if client.advancements["minecraft:nether/root"] {
		t.Fatal("obtaining a blaze rod incorrectly unlocked the Nether root")
	}
}

func TestBrewingBottleSlotControlsAndLocalBreweryAdvancement(t *testing.T) {
	engine := sim.NewEngine()
	defer engine.CloseStorage()
	pos := world.BlockPos{X: 3, Y: 64, Z: 5}
	engine.UpdateBrewingStand(pos, func(stand inventory.BrewingStandBlockEntity) inventory.BrewingStandBlockEntity {
		stand.BottleSlots[0] = inventory.PotionStack(inventory.ItemWaterPotion, "minecraft:water")
		return stand
	})
	client := &Client{engine: engine, advancements: make(map[string]bool)}

	if !client.clickBrewingBottleSlot(pos, 0, 0) {
		t.Fatal("right-click did not take the single bottle from an empty cursor")
	}
	if client.cursorItem.ItemID != inventory.ItemWaterPotion || !engine.BrewingStandSnapshot(pos).BottleSlots[0].IsEmpty() {
		t.Fatalf("right-click transfer left cursor=%+v stand=%+v", client.cursorItem, engine.BrewingStandSnapshot(pos))
	}
	if client.advancements["minecraft:nether/brew_potion"] {
		t.Fatal("taking an unbrewed water bottle incorrectly unlocked Local Brewery")
	}

	client.advancements = make(map[string]bool)
	client.cursorItem = inventory.PotionStack(inventory.ItemWaterPotion, "minecraft:water")
	if !client.clickBrewingBottleSlot(pos, 1, 0) {
		t.Fatal("right-click did not insert a bottle")
	}
	if !client.cursorItem.IsEmpty() || engine.BrewingStandSnapshot(pos).BottleSlots[1].Count != 1 {
		t.Fatalf("single-bottle insertion left cursor=%+v stand=%+v", client.cursorItem, engine.BrewingStandSnapshot(pos))
	}
	if client.advancements["minecraft:nether/brew_potion"] {
		t.Fatal("putting a bottle into the stand incorrectly unlocked Local Brewery")
	}
	if !client.clickBrewingBottleSlot(pos, 1, 1) {
		t.Fatal("left-click did not take the bottle back from the stand")
	}
	if client.advancements["minecraft:nether/brew_potion"] {
		t.Fatal("taking an unbrewed water bottle with left-click incorrectly unlocked Local Brewery")
	}
	if client.advancementToast != nil {
		t.Fatalf("unbrewed water bottle produced advancement toast: %+v", client.advancementToast)
	}

	engine.UpdateBrewingStand(pos, func(stand inventory.BrewingStandBlockEntity) inventory.BrewingStandBlockEntity {
		stand.BottleSlots[2] = inventory.PotionStack(inventory.ItemWaterPotion, "minecraft:water")
		stand.Ingredient = inventory.ItemStack{ItemID: inventory.ItemNetherWart, Count: 1}
		stand.Fuel = 1
		for range inventory.BrewingDurationTicks {
			stand.Tick()
		}
		return stand
	})
	client.cursorItem = inventory.ItemStack{}
	if !client.clickBrewingBottleSlot(pos, 2, 0) {
		t.Fatal("taking the brewed awkward potion did not change the bottle slot")
	}
	if !client.advancements["minecraft:nether/brew_potion"] {
		t.Fatal("taking a brewed potion did not unlock Local Brewery")
	}
	if client.advancementToast == nil || client.advancementToast.iconItemID != inventory.ItemWaterPotion {
		t.Fatalf("Local Brewery toast = %+v", client.advancementToast)
	}

	if client.clickBrewingBottleSlot(pos, -1, 1) || client.clickBrewingBottleSlot(pos, 3, 0) {
		t.Fatal("invalid brewing bottle slot unexpectedly changed state")
	}
	if node := advancementNodeByID(client.advancementNodes(), "minecraft:nether/brew_potion"); node.ID == "" || !node.Unlocked {
		t.Fatalf("Local Brewery tree node = %+v", node)
	}
}
