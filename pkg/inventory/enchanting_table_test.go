package inventory

import "testing"

func TestEnchantingTableCreativeCraftAndBlockIdentity(t *testing.T) {
	catalog := CreativeCatalog(CreativeFunctional)
	found := false
	for _, item := range catalog {
		if item.ID == ItemEnchantingTable && item.Name == "附魔台" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("enchanting table is missing from the Functional creative tab")
	}
	if name, ok := ItemRegistryName(ItemEnchantingTable); !ok || name != "minecraft:enchanting_table" {
		t.Fatalf("enchanting table registry name = %q, %v", name, ok)
	}
	if !IsPlaceableBlock(ItemEnchantingTable) {
		t.Fatal("enchanting table is not placeable")
	}
	stateName, properties, ok := BlockStateNBT(ItemEnchantingTable)
	if !ok || stateName != "minecraft:enchanting_table" || len(properties) != 0 {
		t.Fatalf("enchanting table block state = %q %v %v", stateName, properties, ok)
	}
	stateID, ok := BlockStateFromNBT(stateName, properties)
	if !ok || stateID != ItemEnchantingTable {
		t.Fatalf("enchanting table state round trip = %d, %v", stateID, ok)
	}

	grid := []int32{
		ItemAir, ItemBook, ItemAir,
		ItemDiamond, ItemObsidian, ItemDiamond,
		ItemObsidian, ItemObsidian, ItemObsidian,
	}
	got, matched := NewCraftingManager().MatchCrafting(grid, 3)
	if !matched || got != (ItemStack{ItemID: ItemEnchantingTable, Count: 1}) {
		t.Fatalf("enchanting table recipe = %+v, matched=%v", got, matched)
	}
}
