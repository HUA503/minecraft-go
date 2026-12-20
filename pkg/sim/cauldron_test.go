package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestCauldronBucketFillAndDrain(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		filledBucket, emptyBucket int32
		kind                      int
	}{
		{"water", inventory.ItemWaterBucket, inventory.ItemWaterBucket, inventory.CauldronWater},
		{"lava", inventory.ItemLavaBucket, inventory.ItemLavaBucket, inventory.CauldronLava},
		{"powder-snow", inventory.ItemPowderSnowBucket, inventory.ItemPowderSnowBucket, inventory.CauldronPowderSnow},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := NewEngine()
			player := engine.AddPlayer("cauldron-test", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
			pos := world.BlockPos{X: 8, Y: 64, Z: 8}
			if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemCauldron) {
				t.Fatal("failed to place cauldron")
			}
			player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: tc.filledBucket, Count: 1}
			filled, used := engine.UseCauldronBucket(player.ID, pos)
			if !used {
				t.Fatal("bucket did not fill cauldron")
			}
			kind, level, ok := inventory.CauldronStateProperties(filled)
			if !ok || kind != tc.kind || (kind != inventory.CauldronLava && level != 3) {
				t.Fatalf("filled state=%d kind=%d level=%d", filled, kind, level)
			}
			if player.Inventory.GetSelectedItem().ItemID != inventory.ItemBucket {
				t.Fatal("filled bucket was not returned as empty bucket")
			}
			player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}
			empty, used := engine.UseCauldronBucket(player.ID, pos)
			if !used || empty != inventory.ItemCauldron || player.Inventory.GetSelectedItem().ItemID != tc.emptyBucket {
				t.Fatal("full cauldron did not return its fluid to a bucket")
			}
		})
	}
}

func TestCauldronBucketRefusesPartialDrainAndDoesNotConsumeInCreative(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("cauldron-creative-test", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	state := inventory.CauldronBlockState(inventory.CauldronWater, 2)
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
		t.Fatal("failed to set partial cauldron")
	}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}
	if _, used := engine.UseCauldronBucket(player.ID, pos); used {
		t.Fatal("drained a partial cauldron into a bucket")
	}
	player.GameMode = 1
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemLavaBucket, Count: 1}
	if _, used := engine.UseCauldronBucket(player.ID, pos); used {
		t.Fatal("overwrote occupied cauldron in creative")
	}
	if player.Inventory.GetSelectedItem().ItemID != inventory.ItemLavaBucket {
		t.Fatal("failed interaction changed creative inventory")
	}
}

func TestCauldronGlassBottleTransfersOneWaterLevel(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("cauldron-bottle-test", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	pos := world.BlockPos{X: 9, Y: 64, Z: 9}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.CauldronBlockState(inventory.CauldronWater, 2)) {
		t.Fatal("failed to set water cauldron")
	}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemGlassBottle, Count: 1}
	state, used := engine.UseCauldronBucket(player.ID, pos)
	kind, level, ok := inventory.CauldronStateProperties(state)
	if !used || !ok || kind != inventory.CauldronWater || level != 1 || !inventory.IsWaterPotion(player.Inventory.GetSelectedItem()) {
		t.Fatal("glass bottle did not take exactly one water level")
	}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.CreativeItemStack(inventory.ItemWaterPotion, 2)
	state, used = engine.UseCauldronBucket(player.ID, pos)
	kind, level, ok = inventory.CauldronStateProperties(state)
	if !used || !ok || kind != inventory.CauldronWater || level != 2 || player.Inventory.GetSelectedItem().ItemID != inventory.ItemGlassBottle {
		t.Fatal("water potion did not add exactly one water level")
	}
}
