package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestDispenserInventoryPersistsNineSlotsAndRejectsExtraSlots(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()
	engine := NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	pos := world.BlockPos{X: 3, Y: 65, Z: 4}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.DispenserBlockState(inventory.PistonFacingNorth, false)) {
		t.Fatal("place dispenser block state")
	}
	if !engine.UpdateDispenser(pos, func(dispenser inventory.DispenserBlockEntity) inventory.DispenserBlockEntity {
		dispenser.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemArrow, Count: 12}
		dispenser.Slots[8] = inventory.ItemStack{ItemID: inventory.ItemBow, Count: 1}
		return dispenser
	}) {
		t.Fatal("store dispenser inventory")
	}
	if engine.UpdateChest(pos, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		chest.Slots[9] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 1}
		return chest
	}) {
		t.Fatal("generic chest update accepted slot 9 in a dispenser")
	}
	if err := engine.SaveAll(); err != nil {
		t.Fatal(err)
	}
	if err := engine.UnloadChunk(chunk.Pos); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.GetChunkInDimensionWithError(0, chunk.Pos); err != nil {
		t.Fatal(err)
	}
	got := engine.DispenserSnapshot(pos)
	if got.Slots[0] != (inventory.ItemStack{ItemID: inventory.ItemArrow, Count: 12}) || got.Slots[8] != (inventory.ItemStack{ItemID: inventory.ItemBow, Count: 1}) {
		t.Fatalf("restored dispenser slots = %+v", got.Slots)
	}
}

func TestDispenserQuickMoveAndTakeOne(t *testing.T) {
	var dispenser inventory.DispenserBlockEntity
	dispenser.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemArrow, Count: 60}
	stack := inventory.ItemStack{ItemID: inventory.ItemArrow, Count: 10}
	if moved := dispenser.QuickMoveFrom(&stack); moved != 10 || !stack.IsEmpty() {
		t.Fatalf("quick move=%d remainder=%+v", moved, stack)
	}
	if dispenser.Slots[0].Count != 64 || dispenser.Slots[1].Count != 6 {
		t.Fatalf("dispenser slots after quick move=%+v", dispenser.Slots)
	}
	if got := dispenser.TakeOne(1); got.ItemID != inventory.ItemArrow || got.Count != 1 || dispenser.Slots[1].Count != 5 {
		t.Fatalf("take one got=%+v remaining=%+v", got, dispenser.Slots[1])
	}
}
