package inventory

func (cm *CraftingManager) registerRespawnAnchorRecipe() {
	cryingObsidian, ok := ExtendedBlockByName("minecraft:crying_obsidian")
	if !ok {
		return
	}
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:  3,
		Height: 3,
		Pattern: []int32{
			cryingObsidian.RuntimeID, cryingObsidian.RuntimeID, cryingObsidian.RuntimeID,
			ItemGlowstoneBlock, ItemGlowstoneBlock, ItemGlowstoneBlock,
			cryingObsidian.RuntimeID, cryingObsidian.RuntimeID, cryingObsidian.RuntimeID,
		},
		Output: ItemStack{ItemID: ItemRespawnAnchor, Count: 1},
	})
}
