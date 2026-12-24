package inventory

func (cm *CraftingManager) registerDispenserRecipe() {
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 3,
		Pattern: []int32{
			ItemCobblestone, ItemCobblestone, ItemCobblestone,
			ItemCobblestone, ItemBow, ItemCobblestone,
			ItemCobblestone, ItemRedstoneDust, ItemCobblestone,
		},
		Output: ItemStack{ItemID: ItemDispenser, Count: 1},
	})
}
