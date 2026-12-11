package inventory

import "testing"

func TestChestInventoryCapacityStackingAndExtraction(t *testing.T) {
	chest := NewChestBlockEntity()
	offered := ItemStack{ItemID: ItemCobblestone, Count: 65}
	if moved := chest.QuickMoveToChest(&offered); moved != 65 || !offered.IsEmpty() {
		t.Fatalf("quick move=%d remainder=%+v, want all 65 items moved", moved, offered)
	}
	if chest.Slots[0].Count != 64 || chest.Slots[1].Count != 1 {
		t.Fatalf("merged chest stacks=%+v, want 64 and 1", chest.Slots[:2])
	}
	if got := chest.TakeOne(0); got.ItemID != ItemCobblestone || got.Count != 1 || chest.Slots[0].Count != 63 {
		t.Fatalf("take one=%+v remaining=%+v", got, chest.Slots[0])
	}
	for slot := 0; slot < len(chest.Slots); slot++ {
		chest.Slots[slot] = ItemStack{ItemID: ItemDiamond, Count: 1}
	}
	remainder := ItemStack{ItemID: ItemEmerald, Count: 3}
	if moved := chest.QuickMoveToChest(&remainder); moved != 0 || remainder.Count != 3 {
		t.Fatalf("full chest moved=%d remainder=%+v, want no transfer", moved, remainder)
	}
}

func TestChestInventoryRejectsInvalidStacks(t *testing.T) {
	chest := NewChestBlockEntity()
	for _, stack := range []ItemStack{
		{ItemID: ItemAir, Count: 1},
		{ItemID: ItemCobblestone, Count: 0},
		{ItemID: ItemCobblestone, Count: 1, Damage: 32768},
		{ItemID: ItemCobblestone, Count: 1, BundleContentCount: 1},
	} {
		if chest.InsertOne(stack) {
			t.Errorf("accepted invalid stack %+v", stack)
		}
	}
	for slot, stack := range chest.Slots {
		if !stack.IsEmpty() {
			t.Fatalf("invalid insert changed slot %d: %+v", slot, stack)
		}
	}
}
