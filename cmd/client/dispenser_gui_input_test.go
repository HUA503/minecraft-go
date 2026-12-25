package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestDispenserGUIInputTransfersStacksAndRejectsOtherBlocks(t *testing.T) {
	engine := sim.NewEngine()
	defer engine.CloseStorage()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	pos := world.BlockPos{X: 2, Y: 65, Z: 2}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.DispenserBlockState(inventory.PistonFacingNorth, false))
	player := engine.AddPlayer("dispenser gui", [16]byte{}, sim.Vec3{X: 2.5, Y: 65, Z: 2.5})
	player.Inventory.Slots[9] = inventory.ItemStack{ItemID: inventory.ItemArrow, Count: 10}
	client := &Client{engine: engine, player: player}
	if !engine.UpdateDispenser(pos, func(dispenser inventory.DispenserBlockEntity) inventory.DispenserBlockEntity {
		dispenser.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemArrow, Count: 60}
		return dispenser
	}) {
		t.Fatal("seed dispenser stack")
	}
	if !client.quickMoveDispenserSlot(pos, render.SlotInventory, 9) {
		t.Fatal("quick move player stack into dispenser")
	}
	got := engine.DispenserSnapshot(pos)
	if got.Slots[0].Count != 64 || got.Slots[1].Count != 6 || player.Inventory.Slots[9].Count != 0 {
		t.Fatalf("after insert dispenser=%+v player=%+v", got.Slots, player.Inventory.Slots[9])
	}
	if !client.clickDispenserSlot(pos, 0, 1) || client.cursorItem.Count != 64 || !engine.DispenserSnapshot(pos).Slots[0].IsEmpty() {
		t.Fatalf("left click did not pick up stack: cursor=%+v dispenser=%+v", client.cursorItem, engine.DispenserSnapshot(pos).Slots)
	}
	chestPos := world.BlockPos{X: 3, Y: 65, Z: 2}
	engine.SetBlock(chestPos.X, chestPos.Y, chestPos.Z, inventory.ItemChest)
	if client.clickDispenserSlot(chestPos, 0, 1) {
		t.Fatal("dispenser input accepted a chest")
	}
}
