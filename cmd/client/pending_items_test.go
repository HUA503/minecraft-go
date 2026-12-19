package main

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
	"testing"
)

func TestPendingItemsSurviveAutosaveAndQuit(t *testing.T) {
	dir := t.TempDir()
	storage, err := world.NewSaveManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	e := sim.NewEngine()
	defer e.CloseStorage()
	if err = e.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	c := &Client{engine: e, player: e.AddPlayer("pending", [16]byte{}, sim.Vec3{Y: 64}), camera: render.NewCamera(0, 65, 0), saveMgr: storage, currentWorldName: "pending"}
	tag := nbt.NewCompound()
	tag.Put("label", &nbt.StringTag{Value: "keep"})
	c.cursorItem = inventory.ItemStack{ItemID: inventory.ItemWoodenPickaxe, Count: 1, Damage: 7, Components: tag}
	c.craftGrid[8] = inventory.ItemStack{ItemID: inventory.ItemBundle, Count: 1, BundleContentCount: 1}
	c.craftGrid[8].BundleContents[0] = inventory.BundleContentStack{ItemID: inventory.ItemStone, Count: 3}
	c.loomInputs[1] = inventory.ItemStack{ItemID: inventory.ItemWhiteDye, Count: 5}
	c.grindstoneInputs[0] = inventory.ItemStack{ItemID: inventory.ItemBook, Count: 1}
	c.craftResult = c.cursorItem
	c.loomResult = c.cursorItem
	c.grindstoneResult = c.cursorItem
	snap, err := c.snapshotLevelData()
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Player.Inventory) != 4 || snap.Player.Inventory[3].Components == tag || len(c.pendingItems()) != 4 || !c.player.Inventory.Slots[0].IsEmpty() {
		t.Fatal("snapshot lost, aliased or duplicated temporary items")
	}
	if err = c.SaveAndQuitToTitle(); err != nil {
		t.Fatal(err)
	}
	if len(c.pendingItems()) != 0 || !c.craftResult.IsEmpty() || !c.loomResult.IsEmpty() || !c.grindstoneResult.IsEmpty() {
		t.Fatal("items leaked into next session")
	}
	reopened, err := world.NewSaveManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	level, err := reopened.LoadLevel()
	if err != nil {
		t.Fatal(err)
	}
	c.player = &sim.PlayerEntity{Inventory: &inventory.PlayerInventory{}}
	c.restorePlayerItems(level.Player.Inventory)
	slots := c.player.Inventory.Slots
	if slots[0].BundleContentCount != 1 || slots[0].BundleContents[0].Count != 3 || slots[1].Count != 5 || slots[2].ItemID != inventory.ItemBook || slots[3].Damage != 7 || slots[3].Components == nil || slots[3].Components.Get("label") == nil || !slots[4].IsEmpty() {
		t.Fatal("incorrect temporary item recovery")
	}
}

func TestCloseReturnsFullStacksAndDropsOnlyOverflow(t *testing.T) {
	c := &Client{engine: sim.NewEngine(), player: &sim.PlayerEntity{Inventory: &inventory.PlayerInventory{}}}
	inv := c.player.Inventory
	for i := range inv.Slots {
		inv.Slots[i] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 64}
	}
	inv.Slots[0].Count = 62
	c.craftGrid[0] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 4}
	c.cursorItem = inventory.ItemStack{ItemID: inventory.ItemWoodenPickaxe, Damage: 9, Count: 1}
	c.CloseCurrentGUI()
	c.CloseCurrentGUI()
	drops := c.engine.GetItemDrops()
	if inv.Slots[0].Count != 64 || len(drops) != 2 {
		t.Fatal("incorrect overflow")
	}
	for _, drop := range drops {
		if drop.ItemID == inventory.ItemStone && drop.Count == 2 {
			continue
		}
		if drop.ItemID == inventory.ItemWoodenPickaxe && drop.Damage == 9 {
			continue
		}
		t.Fatal("incorrect drop count or damage")
	}
}
