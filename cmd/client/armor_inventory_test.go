package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSavedArmorRestoresOnlyMatchingEquipmentSlots(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	restoreSavedArmor(inv, []world.SavedItemStack{
		{Slot: 0, ItemID: inventory.ItemDiamondBoots, Count: 3, Damage: 4},
		{Slot: 1, ItemID: inventory.ItemDiamondHelmet, Count: 1}, // wrong position
		{Slot: 3, ItemID: inventory.ItemDiamondHelmet, Count: 1, Damage: 2},
		{Slot: 4, ItemID: inventory.ItemDiamondBoots, Count: 1}, // out of range
	})
	if got := inv.Armor[0]; got.ItemID != inventory.ItemDiamondBoots || got.Count != 1 || got.Damage != 4 {
		t.Fatalf("boots restore = %+v", got)
	}
	if got := inv.Armor[1]; !got.IsEmpty() {
		t.Fatalf("invalid armor slot was restored: %+v", got)
	}
	if got := inv.Armor[3]; got.ItemID != inventory.ItemDiamondHelmet || got.Count != 1 || got.Damage != 2 {
		t.Fatalf("helmet restore = %+v", got)
	}
	saved := savedArmorStacks(inv)
	if len(saved) != 2 || saved[0].Slot != 0 || saved[1].Slot != 3 {
		t.Fatalf("saved armor stacks = %+v", saved)
	}
}

func TestSavedOffhandRestoresFromLegacyPlayerSlot(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	restoreSavedInventory(inv, []world.SavedItemStack{
		{Slot: world.PlayerOffhandInventorySlot, ItemID: inventory.ItemTorch, Count: 80, Damage: 3},
		{Slot: world.PlayerOffhandInventorySlot, ItemID: inventory.ItemDiamond, Count: 1},
	})
	if got := inv.Offhand; got.ItemID != inventory.ItemTorch || got.Count != 64 || got.Damage != 3 {
		t.Fatalf("offhand restore = %+v, want first valid item clamped to 64", got)
	}
	inv = inventory.NewPlayerInventory()
	restoreSavedInventory(inv, []world.SavedItemStack{{Slot: world.PlayerOffhandInventorySlot, ItemID: inventory.ItemTorch, Count: 2}})
	if got := inv.Slots[0]; !got.IsEmpty() {
		t.Fatalf("offhand item was incorrectly restored to hotbar: %+v", got)
	}
}

func TestSavedInventoryStacksIncludesOffhandSlot(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 32, Damage: 2}
	inv.Offhand = inventory.ItemStack{ItemID: inventory.ItemTorch, Count: 1, Damage: 7}

	saved := savedInventoryStacks(inv)
	if len(saved) != 2 {
		t.Fatalf("saved inventory has %d stacks, want hotbar and offhand: %+v", len(saved), saved)
	}
	if saved[0] != (world.SavedItemStack{Slot: 0, ItemID: inventory.ItemStone, Count: 32, Damage: 2}) {
		t.Fatalf("saved hotbar stack = %+v", saved[0])
	}
	if saved[1] != (world.SavedItemStack{Slot: world.PlayerOffhandInventorySlot, ItemID: inventory.ItemTorch, Count: 1, Damage: 7}) {
		t.Fatalf("saved offhand stack = %+v", saved[1])
	}

	restored := inventory.NewPlayerInventory()
	restoreSavedInventory(restored, saved)
	if restored.Offhand != inv.Offhand {
		t.Fatalf("restored offhand = %+v, want %+v", restored.Offhand, inv.Offhand)
	}
}

func TestSavedBundleInventoryPreservesContents(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	want := inventory.ItemStack{ItemID: inventory.ItemBundle, Count: 1, BundleContentCount: 1}
	want.BundleContents[0] = inventory.BundleContentStack{ItemID: inventory.ItemDiamondPickaxe, Count: 1, Damage: 23}
	inv.Slots[4] = want
	inv.Offhand = inventory.ItemStack{ItemID: inventory.ItemRedBundle, Count: 1, BundleContentCount: 1}
	inv.Offhand.BundleContents[0] = inventory.BundleContentStack{ItemID: inventory.ItemTorch, Count: 1}

	saved := savedInventoryStacks(inv)
	if len(saved) != 2 || saved[0].BundleContents != want.BundleContents || saved[0].BundleContentCount != want.BundleContentCount {
		t.Fatalf("saved bundle contents = %+v", saved)
	}
	restored := inventory.NewPlayerInventory()
	restoreSavedInventory(restored, saved)
	if restored.Slots[4] != want {
		t.Fatalf("restored hotbar bundle = %+v, want %+v", restored.Slots[4], want)
	}
	if restored.Offhand != inv.Offhand {
		t.Fatalf("restored offhand bundle = %+v, want %+v", restored.Offhand, inv.Offhand)
	}
}

func TestRestoreSavedInventoryRejectsMalformedBundlePayload(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	var contents [inventory.BundleCapacity]inventory.BundleContentStack
	contents[1] = inventory.BundleContentStack{ItemID: inventory.ItemStone, Count: 1}
	restoreSavedInventory(inv, []world.SavedItemStack{
		{Slot: 0, ItemID: inventory.ItemBundle, Count: 1, BundleContents: contents, BundleContentCount: 1},
		{Slot: 1, ItemID: inventory.ItemStone, Count: 1, BundleContents: contents, BundleContentCount: 0},
	})
	if !inv.Slots[0].IsEmpty() || !inv.Slots[1].IsEmpty() {
		t.Fatalf("malformed saved inventory was restored: %+v", inv.Slots[:2])
	}
}
