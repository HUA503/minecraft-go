package inventory

func (cm *CraftingManager) registerConduitRecipe() {
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 3,
		Pattern: []int32{
			ItemNautilusShell, ItemNautilusShell, ItemNautilusShell,
			ItemNautilusShell, ItemHeartOfTheSea, ItemNautilusShell,
			ItemNautilusShell, ItemNautilusShell, ItemNautilusShell,
		},
		Output: ItemStack{ItemID: ItemConduit, Count: 1},
	})
}
