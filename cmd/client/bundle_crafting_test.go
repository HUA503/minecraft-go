package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestCraftResultUsesStackAwareBundleDyeRecipe(t *testing.T) {
	client := &Client{craftingMgr: inventory.NewCraftingManager()}
	bundle := inventory.ItemStack{ItemID: inventory.ItemBundle, Count: 1, BundleContentCount: 1}
	bundle.BundleContents[0] = inventory.BundleContentStack{ItemID: inventory.ItemStone, Count: 12}
	client.craftGrid[0] = bundle
	client.craftGrid[3] = inventory.ItemStack{ItemID: inventory.ItemCyanDye, Count: 4}

	client.updateCraftResult()
	want := bundle
	want.ItemID = inventory.ItemCyanBundle
	if client.craftResult != want {
		t.Fatalf("craft result = %+v, want %+v", client.craftResult, want)
	}

	client.isCraftingTableOpen = true
	client.craftGrid[8] = inventory.ItemStack{ItemID: inventory.ItemAir}
	client.updateCraftResult()
	if client.craftResult != want {
		t.Fatalf("crafting-table result = %+v, want %+v", client.craftResult, want)
	}
}
