package inventory

import "testing"

func TestCrafterDisabledSlotsRejectInputAndPersistMask(t *testing.T) {
	crafter := CrafterBlockEntity{}
	if !crafter.SetSlotDisabled(0, true) || !crafter.SetSlotDisabled(8, true) {
		t.Fatal("failed to disable empty crafter slots")
	}
	if crafter.InsertAt(0, ItemStack{ItemID: ItemIronIngot, Count: 1}) {
		t.Fatal("disabled slot accepted direct insertion")
	}
	if !crafter.InsertOne(ItemStack{ItemID: ItemIronIngot, Count: 1}) {
		t.Fatal("crafter rejected input for an enabled slot")
	}
	if crafter.Slots[0].Count != 0 || crafter.Slots[8].Count != 0 || crafter.Slots[1].ItemID != ItemIronIngot {
		t.Fatalf("unexpected insertion routing: slots=%+v", crafter.Slots)
	}
	if crafter.SetSlotDisabled(1, true) {
		t.Fatal("occupied slot was disabled without first removing its item")
	}
	if crafter.DisabledSlots != (1<<0)|(1<<8) {
		t.Fatalf("disabled slot mask=%09b, want %09b", crafter.DisabledSlots, (1<<0)|(1<<8))
	}
	if !crafter.SetSlotDisabled(0, false) || crafter.IsSlotDisabled(0) {
		t.Fatal("failed to re-enable a disabled slot")
	}
	// Even if a caller constructs an invalid internal state directly, bulk
	// insertion must never merge into a disabled slot.
	crafter.DisabledSlots = 1
	crafter.Slots[0] = ItemStack{ItemID: ItemIronIngot, Count: 2}
	if !crafter.InsertOne(ItemStack{ItemID: ItemIronIngot, Count: 1}) {
		t.Fatal("enabled slot did not accept input while disabled slot was occupied")
	}
	if crafter.Slots[0].Count != 2 || crafter.Slots[1].Count != 2 {
		t.Fatalf("bulk insertion merged into disabled slot: %+v", crafter.Slots[:2])
	}
}

func TestCrafterCraftOneConsumesOneFromMatchingSlots(t *testing.T) {
	crafter := CrafterBlockEntity{}
	grid := []int32{
		ItemIronIngot, ItemIronIngot, ItemIronIngot,
		ItemIronIngot, ItemCraftingTable, ItemIronIngot,
		ItemRedstoneDust, ItemDropper, ItemRedstoneDust,
	}
	for slot, id := range grid {
		crafter.Slots[slot] = ItemStack{ItemID: id, Count: 2}
	}
	if crafter.SetSlotDisabled(8, true) {
		t.Fatal("expected nonempty last slot to reject disabling")
	}
	output, remainders, ok := crafter.CraftOne(NewCraftingManager())
	if !ok || output != (ItemStack{ItemID: ItemCrafter, Count: 1}) || len(remainders) != 0 {
		t.Fatalf("craft result=(%+v,%+v,%t), want one crafter and no remainders", output, remainders, ok)
	}
	for slot, before := range grid {
		if crafter.Slots[slot].ItemID != before || crafter.Slots[slot].Count != 1 {
			t.Errorf("slot %d after craft=%+v, want one item ID %d", slot, crafter.Slots[slot], before)
		}
	}
}
