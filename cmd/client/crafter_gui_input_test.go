package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func newCrafterInputClient(t *testing.T, pos world.BlockPos) *Client {
	t.Helper()
	engine := sim.NewEngine()
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.CrafterBlockState(inventory.PistonFacingNorth, false))
	player := engine.AddPlayer("crafter-input-test", [16]byte{}, sim.Vec3{X: .5, Y: 64, Z: .5})
	return &Client{engine: engine, player: player}
}

func TestCrafterInputClickTogglesAndTransfersItems(t *testing.T) {
	pos := world.BlockPos{X: 1, Y: 64, Z: 2}
	client := newCrafterInputClient(t, pos)
	if !client.clickCrafterSlot(pos, 0, 1) {
		t.Fatal("failed to disable empty input slot")
	}
	crafter := client.engine.CrafterSnapshot(pos)
	if !crafter.IsSlotDisabled(0) {
		t.Fatal("empty input slot did not become disabled")
	}
	client.cursorItem = inventory.ItemStack{ItemID: inventory.ItemApple, Count: 3}
	if !client.clickCrafterSlot(pos, 0, 1) {
		t.Fatal("disabled slot click was rejected")
	}
	if client.cursorItem.Count != 3 || !client.engine.CrafterSnapshot(pos).Slots[0].IsEmpty() {
		t.Fatal("disabled slot accepted items")
	}
	client.cursorItem = inventory.ItemStack{}
	if !client.clickCrafterSlot(pos, 0, 1) {
		t.Fatal("failed to re-enable empty input slot")
	}
	client.cursorItem = inventory.ItemStack{ItemID: inventory.ItemApple, Count: 3}
	if !client.clickCrafterSlot(pos, 0, 1) {
		t.Fatal("failed to place cursor stack into enabled slot")
	}
	if !client.cursorItem.IsEmpty() || client.engine.CrafterSnapshot(pos).Slots[0] != (inventory.ItemStack{ItemID: inventory.ItemApple, Count: 3}) {
		t.Fatal("enabled slot did not receive cursor stack")
	}
}

func TestCrafterShiftMoveSkipsDisabledInputsAndCanReturnStack(t *testing.T) {
	pos := world.BlockPos{X: 3, Y: 64, Z: 4}
	client := newCrafterInputClient(t, pos)
	if !client.engine.UpdateCrafter(pos, func(crafter inventory.CrafterBlockEntity) inventory.CrafterBlockEntity {
		crafter.SetSlotDisabled(0, true)
		return crafter
	}) {
		t.Fatal("failed to disable first input")
	}
	client.player.Inventory.Slots[10] = inventory.ItemStack{ItemID: inventory.ItemApple, Count: 12}
	if !client.quickMoveCrafterSlot(pos, render.SlotInventory, 10) {
		t.Fatal("failed to shift-move player stack into crafter")
	}
	got := client.engine.CrafterSnapshot(pos)
	if !got.Slots[0].IsEmpty() || got.Slots[1] != (inventory.ItemStack{ItemID: inventory.ItemApple, Count: 12}) || !client.player.Inventory.Slots[10].IsEmpty() {
		t.Fatalf("shift move did not skip disabled input: slots=%+v player=%+v", got.Slots, client.player.Inventory.Slots[10])
	}
	if !client.quickMoveCrafterSlot(pos, render.SlotCrafterItem, 1) {
		t.Fatal("failed to shift-move crafter stack to player")
	}
	got = client.engine.CrafterSnapshot(pos)
	playerAppleCount := 0
	for _, stack := range client.player.Inventory.Slots {
		if stack.ItemID == inventory.ItemApple {
			playerAppleCount += stack.Count
		}
	}
	if !got.Slots[1].IsEmpty() || playerAppleCount != 12 {
		t.Fatalf("shift move did not return crafter stack: slots=%+v player apples=%d", got.Slots, playerAppleCount)
	}
}
