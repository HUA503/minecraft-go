package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestChestSlotClicksCommitOrRestoreCursor(t *testing.T) {
	engine := sim.NewEngine()
	pos := world.BlockPos{X: 3, Y: 64, Z: 5}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemChest) {
		t.Fatal("place chest")
	}
	client := &Client{engine: engine, cursorItem: inventory.ItemStack{ItemID: inventory.ItemApple, Count: 5}}
	if !client.clickChestSlot(pos, 0, 2) {
		t.Fatal("right-click into chest was rejected")
	}
	if got := engine.ChestSnapshot(pos).Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemApple, Count: 1}) {
		t.Fatalf("chest slot after right-click=%+v, want one apple", got)
	}
	if want := (inventory.ItemStack{ItemID: inventory.ItemApple, Count: 4}); client.cursorItem != want {
		t.Fatalf("cursor after right-click=%+v, want %+v", client.cursorItem, want)
	}

	client.cursorItem = inventory.ItemStack{ItemID: inventory.ItemBundle, Count: 1, BundleContents: [inventory.BundleCapacity]inventory.BundleContentStack{
		{ItemID: inventory.ItemDiamond, Count: 255},
	}, BundleContentCount: 1}
	if client.clickChestSlot(pos, 1, 1) {
		t.Fatal("accepted a chest update containing a malformed bundle")
	}
	if got, want := engine.ChestSnapshot(pos).Slots[1], (inventory.ItemStack{}); got != want {
		t.Fatalf("chest slot after rejected click=%+v, want empty", got)
	}
	wantCursor := inventory.ItemStack{ItemID: inventory.ItemBundle, Count: 1, BundleContents: [inventory.BundleCapacity]inventory.BundleContentStack{
		{ItemID: inventory.ItemDiamond, Count: 255},
	}, BundleContentCount: 1}
	if client.cursorItem != wantCursor {
		t.Fatalf("cursor after rejected click=%+v, want original bundle %+v", client.cursorItem, wantCursor)
	}
}
