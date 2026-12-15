package inventory

import "testing"

func TestJava263WoodShelvesAreCreativeItemsWithMatchingRecipes(t *testing.T) {
	if len(woodShelfDefinitions) != 13 || LastWoodShelfItem-FirstWoodShelfItem+1 != 13 {
		t.Fatalf("shelf definitions=%d item range=%d..%d", len(woodShelfDefinitions), FirstWoodShelfItem, LastWoodShelfItem)
	}

	crafting := NewCraftingManager()
	for index, shelf := range woodShelfDefinitions {
		definition, ok := ExtendedBlockByID(shelf.itemID)
		wantName := "minecraft:" + shelf.wood + "_shelf"
		if !ok || definition.Name != wantName || definition.Category != CreativeFunctional ||
			definition.TextureItem != shelf.wood+"_shelf" || definition.DropRuntimeID != shelf.itemID || !IsPlaceableBlock(shelf.itemID) {
			t.Errorf("shelf %s definition=%+v found=%v", wantName, definition, ok)
		}
		if got, exists := ItemRegistryName(shelf.itemID); !exists || got != wantName {
			t.Errorf("shelf %d registry name=(%q,%v), want %q", shelf.itemID, got, exists, wantName)
		}
		if matches := SearchCreativeCatalog(CreativeFunctional, wantName); len(matches) != 1 || matches[0].ID != shelf.itemID {
			t.Errorf("shelf %s creative entries=%+v", wantName, matches)
		}

		var recipe *Recipe
		for i := range crafting.Recipes {
			if crafting.Recipes[i].Output.ItemID == shelf.itemID {
				recipe = &crafting.Recipes[i]
				break
			}
		}
		if recipe == nil {
			t.Errorf("shelf %s has no recipe", wantName)
			continue
		}
		if recipe.Width != 3 || recipe.Height != 3 || recipe.Output.Count != 6 || recipe.Pattern[3] != ItemAir || recipe.Pattern[4] != ItemAir || recipe.Pattern[5] != ItemAir {
			t.Errorf("shelf %s recipe=%+v", wantName, recipe)
		}
		for _, slot := range []int{0, 1, 2, 6, 7, 8} {
			if recipe.Pattern[slot] == ItemAir {
				t.Errorf("shelf %s has empty ingredient slot %d", wantName, slot)
			}
		}
		ingredient, exists := ExtendedBlockByName(shelf.ingredient)
		if !exists {
			t.Errorf("shelf %s recipe ingredient %s is not registered", wantName, shelf.ingredient)
		} else {
			grid := []int32{
				ingredient.RuntimeID, ingredient.RuntimeID, ingredient.RuntimeID,
				ItemAir, ItemAir, ItemAir,
				ingredient.RuntimeID, ingredient.RuntimeID, ingredient.RuntimeID,
			}
			result, matched := crafting.MatchCrafting(grid, 3)
			if !matched || result.ItemID != shelf.itemID || result.Count != 6 {
				t.Errorf("shelf %s craft result=(%d,%d,%v), want (%d,6,true)", wantName, result.ItemID, result.Count, matched, shelf.itemID)
			}
		}
		if index > 0 && recipe.Output.ItemID == woodShelfDefinitions[index-1].itemID {
			t.Errorf("shelf recipe %s duplicates previous output", wantName)
		}
	}
}
