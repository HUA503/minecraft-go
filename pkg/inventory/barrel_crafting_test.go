package inventory

import "testing"

func TestBarrelRecipeAcceptsPlanksAndWoodenSlabsTags(t *testing.T) {
	creativeID := func(name string) int32 {
		for _, item := range CreativeCatalog(CreativeAll) {
			if creativeItemRegistryName(item.ID) == name {
				return item.ID
			}
		}
		t.Fatalf("missing creative item %s", name)
		return 0
	}
	grid := []int32{
		ItemOakPlanks, ItemOakSlab, creativeID("minecraft:spruce_planks"),
		creativeID("minecraft:birch_planks"), ItemAir, creativeID("minecraft:dark_oak_planks"),
		creativeID("minecraft:cherry_planks"), FirstWoodSlabItem + 9, creativeID("minecraft:warped_planks"),
	}
	output, ok := NewCraftingManager().MatchCrafting(grid, 3)
	if !ok || output != (ItemStack{ItemID: ItemBarrel, Count: 1}) {
		t.Fatalf("mixed wood barrel recipe output=%+v valid=%v", output, ok)
	}
}

func TestBarrelRecipeRejectsNonWoodSlabsAndIncompletePattern(t *testing.T) {
	manager := NewCraftingManager()
	grid := []int32{
		ItemOakPlanks, ItemStoneSlab, ItemOakPlanks,
		ItemOakPlanks, ItemAir, ItemOakPlanks,
		ItemOakPlanks, FirstWoodSlabItem, ItemOakPlanks,
	}
	if _, ok := manager.MatchCrafting(grid, 3); ok {
		t.Fatal("barrel recipe accepted a non-wooden slab")
	}
	grid[1] = FirstWoodSlabItem
	grid[6] = ItemAir
	if _, ok := manager.MatchCrafting(grid, 3); ok {
		t.Fatal("barrel recipe accepted an incomplete pattern")
	}
}
