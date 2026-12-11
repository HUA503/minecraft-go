package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestRejectedHopperSlotClickRestoresCursorAndContents(t *testing.T) {
	engine := sim.NewEngine()
	pos := world.BlockPos{X: 2, Y: 64, Z: 3}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.HopperBlockState(inventory.HopperFacingDown, true))
	if !engine.UpdateHopper(pos, func(hopper inventory.HopperBlockEntity) inventory.HopperBlockEntity {
		hopper.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemApple, Count: 2}
		return hopper
	}) {
		t.Fatal("failed to initialize hopper test contents")
	}

	client := &Client{
		engine: engine,
		cursorItem: inventory.ItemStack{ItemID: inventory.ItemBundle, Count: 1, BundleContents: [inventory.BundleCapacity]inventory.BundleContentStack{
			{ItemID: inventory.ItemDiamond, Count: 255},
		}, BundleContentCount: 1},
	}
	if client.clickHopperSlot(pos, 0, 1) {
		t.Fatal("accepted a hopper update containing a malformed bundle")
	}
	if want := (inventory.ItemStack{ItemID: inventory.ItemBundle, Count: 1, BundleContents: [inventory.BundleCapacity]inventory.BundleContentStack{
		{ItemID: inventory.ItemDiamond, Count: 255},
	}, BundleContentCount: 1}); client.cursorItem != want {
		t.Fatalf("cursor after rejected click=%+v, want original bundle %+v", client.cursorItem, want)
	}
	if got, want := engine.HopperSnapshot(pos).Slots[0], (inventory.ItemStack{ItemID: inventory.ItemApple, Count: 2}); got != want {
		t.Fatalf("hopper slot after rejected click=%+v, want original stack %+v", got, want)
	}
}
