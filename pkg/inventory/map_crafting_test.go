package inventory

import "testing"

func TestEmptyMapCraftingRecipe(t *testing.T) {
	grid := []int32{
		ItemPaper, ItemPaper, ItemPaper,
		ItemPaper, ItemCompass, ItemPaper,
		ItemPaper, ItemPaper, ItemPaper,
	}
	result, ok := NewCraftingManager().MatchCrafting(grid, 3)
	if !ok || result.ItemID != ItemMap || result.Count != 1 {
		t.Fatalf("map recipe result = %#v, matched=%v", result, ok)
	}
	grid[1] = ItemAir
	if result, ok := NewCraftingManager().MatchCrafting(grid, 3); ok {
		t.Fatalf("incomplete map recipe matched %#v", result)
	}
}
