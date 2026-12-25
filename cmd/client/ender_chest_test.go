package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestEnderChestUsesPlayerInventoryAcrossLocationsAndPersists(t *testing.T) {
	engine := sim.NewEngine()
	first := world.BlockPos{X: 2, Y: 64, Z: 2}
	second := world.BlockPos{X: 90, Y: 64, Z: -40}
	for _, pos := range []world.BlockPos{first, second} {
		if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemEnderChest) {
			t.Fatalf("place ender chest at %+v", pos)
		}
	}
	player := engine.AddPlayer("ender-test", [16]byte{}, sim.Vec3{X: 2, Y: 64, Z: 2})
	client := &Client{engine: engine, player: player, isLocal: true, framebuf: render.NewFramebuffer(320, 240)}
	client.cursorItem = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 5}
	client.openChest(first)
	if !client.isChestOpen || !client.isEnderChestOpen || client.currentChestTitle != "末影箱" {
		t.Fatalf("ender chest open state: open=%v ender=%v title=%q", client.isChestOpen, client.isEnderChestOpen, client.currentChestTitle)
	}
	if !client.clickEnderChestSlot(26, 1) {
		t.Fatal("ender chest rejected the last slot")
	}
	if got := client.enderChestInventory.Slots[26]; got != (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 5}) {
		t.Fatalf("ender chest slot 26=%+v", got)
	}
	client.CloseCurrentGUI()
	client.openChest(second)
	if got := client.enderChestInventory.Slots[26]; got != (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 5}) {
		t.Fatalf("second location did not share the player's ender inventory: %+v", got)
	}
	saved := savedEnderChestItems(&client.enderChestInventory)
	restored := restoreSavedEnderChestItems(saved)
	if got := restored.Slots[26]; got != (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 5}) {
		t.Fatalf("saved ender chest slot 26=%+v", got)
	}
}
