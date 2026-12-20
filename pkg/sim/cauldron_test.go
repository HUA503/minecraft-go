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

func TestCauldronBottleStackConsumesExactlyOneAndRejectsFullInventory(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("cauldron-bottle-stack-test", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	pos := world.BlockPos{X: 10, Y: 64, Z: 10}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.CauldronBlockState(inventory.CauldronWater, 2)) {
		t.Fatal("failed to set cauldron")
	}
	slot := player.Inventory.SelectedHotbar
	player.Inventory.Slots[slot] = inventory.ItemStack{ItemID: inventory.ItemGlassBottle, Count: 2}
	if _, used := engine.UseCauldronBucket(player.ID, pos); !used {
		t.Fatal("stacked bottle interaction failed")
	}
	if got := player.Inventory.Slots[slot]; got.ItemID != inventory.ItemGlassBottle || got.Count != 1 {
		t.Fatalf("remaining bottle stack = %+v", got)
	}
	foundPotion := false
	for _, stack := range player.Inventory.Slots {
		if inventory.IsWaterPotion(stack) {
			foundPotion = true
			break
		}
	}
	if !foundPotion {
		t.Fatal("water potion was not inserted")
	}

	blocked := NewEngine()
	full := blocked.AddPlayer("cauldron-bottle-full-test", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	blockedPos := world.BlockPos{X: 11, Y: 64, Z: 11}
	if !blocked.SetBlockChecked(blockedPos.X, blockedPos.Y, blockedPos.Z, inventory.CauldronBlockState(inventory.CauldronWater, 2)) {
		t.Fatal("failed to set full-inventory cauldron")
	}
	for i := range full.Inventory.Slots {
		full.Inventory.Slots[i] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 64}
	}
	fullSlot := full.Inventory.SelectedHotbar
	full.Inventory.Slots[fullSlot] = inventory.ItemStack{ItemID: inventory.ItemGlassBottle, Count: 2}
	if _, used := blocked.UseCauldronBucket(full.ID, blockedPos); used {
		t.Fatal("consumed bottle when no room for potion")
	}
	if got := full.Inventory.Slots[fullSlot]; got.ItemID != inventory.ItemGlassBottle || got.Count != 2 {
		t.Fatalf("failed transfer changed bottle stack: %+v", got)
	}
	if got := blocked.GetBlock(blockedPos.X, blockedPos.Y, blockedPos.Z); got != inventory.CauldronBlockState(inventory.CauldronWater, 2) {
		t.Fatalf("failed transfer changed cauldron: %d", got)
	}
}

func TestCauldronBucketStackConsumesExactlyOneAndRejectsFullInventory(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("cauldron-bucket-stack-test", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	pos := world.BlockPos{X: 12, Y: 64, Z: 12}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.CauldronBlockState(inventory.CauldronWater, 3)) {
		t.Fatal("failed to set full water cauldron")
	}
	slot := player.Inventory.SelectedHotbar
	player.Inventory.Slots[slot] = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 2}
	if _, used := engine.UseCauldronBucket(player.ID, pos); !used {
		t.Fatal("stacked bucket interaction failed")
	}
	if got := player.Inventory.Slots[slot]; got.ItemID != inventory.ItemBucket || got.Count != 1 {
		t.Fatalf("remaining empty bucket stack = %+v", got)
	}
	foundWaterBucket := false
	for _, stack := range player.Inventory.Slots {
		if stack.ItemID == inventory.ItemWaterBucket && stack.Count == 1 {
			foundWaterBucket = true
			break
		}
	}
	if !foundWaterBucket {
		t.Fatal("water bucket was not inserted")
	}

	blocked := NewEngine()
	full := blocked.AddPlayer("cauldron-bucket-full-test", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	blockedPos := world.BlockPos{X: 13, Y: 64, Z: 13}
	if !blocked.SetBlockChecked(blockedPos.X, blockedPos.Y, blockedPos.Z, inventory.CauldronBlockState(inventory.CauldronWater, 3)) {
		t.Fatal("failed to set full-inventory cauldron")
	}
	for i := range full.Inventory.Slots {
		full.Inventory.Slots[i] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 64}
	}
	fullSlot := full.Inventory.SelectedHotbar
	full.Inventory.Slots[fullSlot] = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 2}
	if _, used := blocked.UseCauldronBucket(full.ID, blockedPos); used {
		t.Fatal("consumed bucket when no room for filled bucket")
	}
	if got := full.Inventory.Slots[fullSlot]; got.ItemID != inventory.ItemBucket || got.Count != 2 {
		t.Fatalf("failed transfer changed empty bucket stack: %+v", got)
	}
	if got := blocked.GetBlock(blockedPos.X, blockedPos.Y, blockedPos.Z); got != inventory.CauldronBlockState(inventory.CauldronWater, 3) {
		t.Fatalf("failed transfer changed cauldron: %d", got)
	}
}

func TestCreativeCauldronStackTransfersDoNotRequireInventorySpace(t *testing.T) {
	for _, tc := range []struct {
		name  string
		item  int32
		level int
	}{
		{name: "empty bucket", item: inventory.ItemBucket, level: 3},
		{name: "glass bottle", item: inventory.ItemGlassBottle, level: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := NewEngine()
			player := engine.AddPlayer("creative-cauldron-stack-test", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
			player.GameMode = 1
			pos := world.BlockPos{X: 14, Y: 64, Z: 14}
			if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.CauldronBlockState(inventory.CauldronWater, tc.level)) {
				t.Fatal("failed to set cauldron")
			}
			for i := range player.Inventory.Slots {
				player.Inventory.Slots[i] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 64}
			}
			slot := player.Inventory.SelectedHotbar
			player.Inventory.Slots[slot] = inventory.ItemStack{ItemID: tc.item, Count: 2}
			state, used := engine.UseCauldronBucket(player.ID, pos)
			if !used {
				t.Fatal("creative cauldron interaction was blocked by full inventory")
			}
			if got := player.Inventory.Slots[slot]; got.ItemID != tc.item || got.Count != 2 {
				t.Fatalf("creative interaction changed selected stack: %+v", got)
			}
			if tc.item == inventory.ItemBucket {
				if state != inventory.ItemCauldron {
					t.Fatalf("creative bucket interaction left cauldron state %d", state)
				}
			} else {
				kind, level, filled := inventory.CauldronStateProperties(state)
				if !filled || kind != inventory.CauldronWater || level != tc.level-1 {
					t.Fatalf("creative bottle interaction cauldron state = %d (kind=%d level=%d filled=%t)", state, kind, level, filled)
				}
			}
		})
	}
}
