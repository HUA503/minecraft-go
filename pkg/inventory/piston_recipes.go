package inventory

import "strings"

func (cm *CraftingManager) registerPistonRecipes() {
	planks := make([]int32, 0, 20)
	for _, item := range CreativeCatalogView(CreativeAll) {
		if strings.HasSuffix(creativeItemRegistryName(item.ID), "_planks") {
			planks = append(planks, item.ID)
		}
	}
	cm.Recipes = append(cm.Recipes,
		Recipe{
			Width: 3, Height: 3,
			Pattern: []int32{
				ItemOakPlanks, ItemOakPlanks, ItemOakPlanks,
				ItemCobblestone, ItemIronIngot, ItemCobblestone,
				ItemCobblestone, ItemRedstoneDust, ItemCobblestone,
			},
			IngredientAlternatives: map[int][]int32{0: planks, 1: planks, 2: planks},
			Output:                 ItemStack{ItemID: ItemPiston, Count: 1},
		},
		Recipe{
			Width: 1, Height: 2,
			Pattern: []int32{ItemSlimeBall, ItemPiston},
			Output:  ItemStack{ItemID: ItemStickyPiston, Count: 1},
		},
	)
}
