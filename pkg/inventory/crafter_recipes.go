package inventory

func (cm *CraftingManager) registerCrafterRecipe() {
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:  3,
		Height: 3,
		Pattern: []int32{
			ItemIronIngot, ItemIronIngot, ItemIronIngot,
			ItemIronIngot, ItemCraftingTable, ItemIronIngot,
			ItemRedstoneDust, ItemDropper, ItemRedstoneDust,
		},
		Output: ItemStack{ItemID: ItemCrafter, Count: 1},
	})
}
