package inventory

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/nbt"
)

func TestDispenserBlockEntityEmptySlotsSetAndTake(t *testing.T) {
	dispenser := NewDispenserBlockEntity()
	if dispenser == nil {
		t.Fatal("constructor returned nil")
	}
	if got := dispenser.TakeOne(0); got != (ItemStack{}) {
		t.Fatalf("taking from empty slot returned %+v", got)
	}
	if dispenser.SetSlot(-1, ItemStack{ItemID: ItemStone, Count: 1}) || dispenser.SetSlot(9, ItemStack{ItemID: ItemStone, Count: 1}) {
		t.Fatal("out-of-range slot accepted")
	}
	if !dispenser.SetSlot(0, ItemStack{ItemID: ItemStone, Count: 3}) {
		t.Fatal("set valid stack")
	}
	if got := dispenser.TakeOne(0); got != (ItemStack{ItemID: ItemStone, Count: 1}) {
		t.Fatalf("TakeOne returned %+v", got)
	}
	if got := dispenser.Slots[0]; got != (ItemStack{ItemID: ItemStone, Count: 2}) {
		t.Fatalf("slot after TakeOne=%+v", got)
	}
	if !dispenser.SetSlot(0, ItemStack{}) || dispenser.Slots[0] != (ItemStack{}) {
		t.Fatal("canonical empty stack did not clear slot")
	}
}

func TestDispenserBlockEntityInsertStacksAndRejectsIncompatibleComponents(t *testing.T) {
	dispenser := NewDispenserBlockEntity()
	first := ItemStack{ItemID: ItemStone, Count: 1}
	second := ItemStack{ItemID: ItemStone, Count: 4}
	if dispenser.QuickMoveFrom(&first) != 1 || dispenser.QuickMoveFrom(&second) != 4 {
		t.Fatal("could not transfer compatible stone stacks")
	}
	if got := dispenser.Slots[0]; got != (ItemStack{ItemID: ItemStone, Count: 5}) {
		t.Fatalf("compatible stacks were not merged: %+v", got)
	}
	damaged := ItemStack{ItemID: ItemStone, Count: 1, Damage: 1}
	if dispenser.QuickMoveFrom(&damaged) != 1 {
		t.Fatal("different damage value did not get a separate slot")
	}
	components := nbt.NewCompound()
	components.Put("minecraft:custom_name", &nbt.StringTag{Value: "named"})
	named := ItemStack{ItemID: ItemStone, Count: 1, Components: components}
	if dispenser.QuickMoveFrom(&named) != 1 {
		t.Fatal("different components did not get a separate slot")
	}
	if dispenser.Slots[1].Damage != 1 || dispenser.Slots[2].Components == nil {
		t.Fatalf("incompatible stacks were merged: %+v", dispenser.Slots[:3])
	}
}

func TestDispenserBlockEntityCapacityRefusalLeavesSourceUnchanged(t *testing.T) {
	dispenser := NewDispenserBlockEntity()
	unique := []int32{ItemWoodenSword, ItemStoneSword, ItemIronSword, ItemDiamondSword, ItemNetheriteSword, ItemBow, ItemDiamondPickaxe, ItemShears, ItemFlintAndSteel}
	for slot, itemID := range unique {
		if !dispenser.SetSlot(slot, ItemStack{ItemID: itemID, Count: 1}) {
			t.Fatalf("fill slot %d with item %d", slot, itemID)
		}
	}
	source := ItemStack{ItemID: ItemEmerald, Count: 5}
	if moved := dispenser.QuickMoveFrom(&source); moved != 0 {
		t.Fatalf("moved %d items into full dispenser", moved)
	}
	if source != (ItemStack{ItemID: ItemEmerald, Count: 5}) {
		t.Fatalf("failed transfer changed source: %+v", source)
	}
}

func TestDispenserBlockEntityQuickMoveTransfersWholeSlot(t *testing.T) {
	dispenser := NewDispenserBlockEntity()
	if !dispenser.SetSlot(8, ItemStack{ItemID: ItemStone, Count: 37}) {
		t.Fatal("set source slot")
	}
	player := &PlayerInventory{}
	if moved := dispenser.QuickMoveToPlayer(8, player); moved != 37 {
		t.Fatalf("moved %d items, want 37", moved)
	}
	if dispenser.Slots[8] != (ItemStack{}) || player.Slots[0] != (ItemStack{ItemID: ItemStone, Count: 37}) {
		t.Fatalf("dispenser slot=%+v player slot=%+v", dispenser.Slots[8], player.Slots[0])
	}
}

func TestDispenserBlockEntitySnapshotDetachesItemComponents(t *testing.T) {
	components := nbt.NewCompound()
	components.Put("minecraft:custom_name", &nbt.StringTag{Value: "before"})
	dispenser := NewDispenserBlockEntity()
	if !dispenser.SetSlot(3, ItemStack{ItemID: ItemStone, Count: 1, Components: components}) {
		t.Fatal("set component stack")
	}
	snapshot := dispenser.Snapshot()
	snapshot.Slots[3].Components.Put("minecraft:custom_name", &nbt.StringTag{Value: "after"})
	if got := dispenser.Slots[3].Components.GetString("minecraft:custom_name"); got != "before" {
		t.Fatalf("snapshot mutation changed source components: %q", got)
	}
}
