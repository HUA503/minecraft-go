package inventory

import "testing"

func TestBlueIceCreativeBlockAndRecipe(t *testing.T) {
	block, ok := ExtendedBlockByID(ItemBlueIce)
	if !ok {
		t.Fatal("blue ice block definition is missing")
	}
	if block.Name != "minecraft:blue_ice" || block.Category != CreativeNatural ||
		block.Hardness != 2.8 || block.HarvestTool != ToolPickaxe || !block.RequiresHarvestTool ||
		block.DropRuntimeID != ItemBlueIce {
		t.Fatalf("blue ice definition = %+v", block)
	}
	if !IsPlaceableBlock(ItemBlueIce) {
		t.Fatal("blue ice is not placeable")
	}
	if got := ExtendedBlockItemTextureName(ItemBlueIce); got != "blue_ice" {
		t.Fatalf("blue ice inventory texture = %q, want blue_ice", got)
	}
	if got := SearchCreativeCatalog(CreativeNatural, "minecraft:blue_ice"); len(got) != 1 || got[0].ID != ItemBlueIce {
		t.Fatalf("blue ice creative search result = %+v", got)
	}

	grid := make([]int32, 9)
	for i := range grid {
		grid[i] = ItemPackedIce
	}
	if output, ok := NewCraftingManager().MatchCrafting(grid, 3); !ok || output != (ItemStack{ItemID: ItemBlueIce, Count: 1}) {
		t.Fatalf("nine packed ice recipe = (%+v, %v)", output, ok)
	}
	grid[8] = ItemAir
	if output, ok := NewCraftingManager().MatchCrafting(grid, 3); ok {
		t.Fatalf("eight packed ice unexpectedly crafted blue ice: %+v", output)
	}
}
