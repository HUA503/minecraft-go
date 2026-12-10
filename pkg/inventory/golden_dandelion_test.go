package inventory

import "testing"

func TestGoldenDandelionCraftingRecipe(t *testing.T) {
	grid := []int32{
		ItemGoldNugget, ItemGoldNugget, ItemGoldNugget,
		ItemGoldNugget, ItemDandelion, ItemGoldNugget,
		ItemGoldNugget, ItemGoldNugget, ItemGoldNugget,
	}
	crafted, ok := NewCraftingManager().MatchCrafting(grid, 3)
	if !ok || crafted != (ItemStack{ItemID: ItemGoldenDandelion, Count: 1}) {
		t.Fatalf("golden dandelion recipe = %+v, matched=%v", crafted, ok)
	}
	grid[0] = ItemDandelion
	if _, ok := NewCraftingManager().MatchCrafting(grid, 3); ok {
		t.Fatal("recipe accepted an incorrect ingredient layout")
	}
}
