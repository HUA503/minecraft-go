package inventory

import "strings"

// Recipe defines a craftable output from an input grid.
type Recipe struct {
	Width   int
	Height  int
	Pattern []int32
	// IngredientAlternatives maps pattern-cell indices to the item IDs accepted
	// by that cell (for vanilla item tags such as planks and wooden slabs).
	IngredientAlternatives map[int][]int32
	Shapeless              bool
	RemainderItems         map[int32]int32
	Output                 ItemStack
}

// CraftingManager holds known recipes and matches crafting grids.
type CraftingManager struct {
	Recipes []Recipe
}

func NewCraftingManager() *CraftingManager {
	cm := &CraftingManager{}
	cm.registerDefaults()
	return cm
}

func (cm *CraftingManager) registerDefaults() {
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 3,
		Pattern: []int32{
			ItemPaper, ItemPaper, ItemPaper,
			ItemPaper, ItemCompass, ItemPaper,
			ItemPaper, ItemPaper, ItemPaper,
		},
		Output: ItemStack{ItemID: ItemMap, Count: 1},
	})

	grindstonePlanks := make([]int32, 0, 20)
	for _, item := range CreativeCatalog(CreativeAll) {
		if strings.HasSuffix(creativeItemRegistryName(item.ID), "_planks") {
			grindstonePlanks = append(grindstonePlanks, item.ID)
		}
	}
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 3,
		Pattern: []int32{
			ItemStick, ItemAir, ItemStick,
			ItemOakPlanks, ItemStoneSlab, ItemOakPlanks,
			ItemAir, ItemAir, ItemAir,
		},
		IngredientAlternatives: map[int][]int32{3: grindstonePlanks, 5: grindstonePlanks},
		Output:                 ItemStack{ItemID: ItemGrindstone, Count: 1},
	})

	loomPlanks := make([]int32, 0, 20)
	for _, item := range CreativeCatalog(CreativeAll) {
		if strings.HasSuffix(creativeItemRegistryName(item.ID), "_planks") {
			loomPlanks = append(loomPlanks, item.ID)
		}
	}
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 3,
		Pattern:                []int32{ItemAir, ItemString, ItemAir, ItemAir, ItemString, ItemAir, ItemOakPlanks, ItemOakPlanks, ItemOakPlanks},
		IngredientAlternatives: map[int][]int32{6: loomPlanks, 7: loomPlanks, 8: loomPlanks},
		Output:                 ItemStack{ItemID: ItemLoom, Count: 1},
	})

	daylightDetectorSlabs := make([]int32, 0, len(woodSlabDefinitions)+1)
	daylightDetectorSlabs = append(daylightDetectorSlabs, ItemOakSlab)
	for _, slab := range woodSlabDefinitions {
		daylightDetectorSlabs = append(daylightDetectorSlabs, slab.ItemID)
	}
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 3,
		Pattern: []int32{
			ItemGlass, ItemGlass, ItemGlass,
			ItemNetherQuartz, ItemNetherQuartz, ItemNetherQuartz,
			ItemOakSlab, ItemOakSlab, ItemOakSlab,
		},
		IngredientAlternatives: map[int][]int32{6: daylightDetectorSlabs, 7: daylightDetectorSlabs, 8: daylightDetectorSlabs},
		Output:                 ItemStack{ItemID: ItemDaylightDetector, Count: 1},
	})

	// Bamboo and string craft six vanilla scaffolding blocks.
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 3,
		Pattern: []int32{
			ItemBamboo, ItemString, ItemBamboo,
			ItemBamboo, ItemAir, ItemBamboo,
			ItemBamboo, ItemAir, ItemBamboo,
		},
		Output: ItemStack{ItemID: ItemScaffolding, Count: 6},
	})

	// Three bricks form a flower pot.
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 3,
		Pattern: []int32{
			ItemAir, ItemBrick, ItemAir,
			ItemBrick, ItemAir, ItemBrick,
			ItemAir, ItemAir, ItemAir,
		},
		Output: ItemStack{ItemID: ItemFlowerPot, Count: 1},
	})

	// Four bricks form a decorated pot.
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 3,
		Pattern: []int32{
			ItemAir, ItemBrick, ItemAir,
			ItemBrick, ItemAir, ItemBrick,
			ItemAir, ItemBrick, ItemAir,
		},
		Output: ItemStack{ItemID: ItemDecoratedPot, Count: 1},
	})

	// Cake consumes its milk buckets into empty buckets in the crafting grid.
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 3,
		Pattern: []int32{
			ItemMilkBucket, ItemMilkBucket, ItemMilkBucket,
			ItemSugar, 344, ItemSugar, // 344 is the egg item ID.
			ItemWheat, ItemWheat, ItemWheat,
		},
		RemainderItems: map[int32]int32{ItemMilkBucket: ItemBucket},
		Output:         ItemStack{ItemID: ItemCake, Count: 1},
	})

	// Eight gold nuggets surrounding a dandelion make one golden dandelion.
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 3,
		Pattern: []int32{
			ItemGoldNugget, ItemGoldNugget, ItemGoldNugget,
			ItemGoldNugget, ItemDandelion, ItemGoldNugget,
			ItemGoldNugget, ItemGoldNugget, ItemGoldNugget,
		},
		Output: ItemStack{ItemID: ItemGoldenDandelion, Count: 1},
	})

	// Item frames use eight sticks around leather; glow item frames combine a
	// normal frame with a glow ink sac in any two-slot arrangement.
	cm.Recipes = append(cm.Recipes,
		Recipe{
			Width: 3, Height: 3,
			Pattern: []int32{
				ItemStick, ItemStick, ItemStick,
				ItemStick, 334, ItemStick, // 334 is the legacy leather item ID.
				ItemStick, ItemStick, ItemStick,
			},
			Output: ItemStack{ItemID: ItemFrame, Count: 1},
		},
		Recipe{
			Width: 2, Height: 2, Shapeless: true,
			Pattern: []int32{ItemFrame, 16105}, // 16105 is the registered glow ink sac.
			Output:  ItemStack{ItemID: ItemGlowItemFrame, Count: 1},
		},
	)
	// Paintings accept any of the sixteen wool colors around a stick frame.
	for _, color := range [...]string{
		"white", "orange", "magenta", "light_blue", "yellow", "lime", "pink", "gray",
		"light_gray", "cyan", "purple", "blue", "brown", "green", "red", "black",
	} {
		woolID := int32(35) // White wool retains the legacy block/item ID.
		if color != "white" {
			wool, ok := ExtendedBlockByName("minecraft:" + color + "_wool")
			if !ok {
				continue
			}
			woolID = wool.RuntimeID
		}
		cm.Recipes = append(cm.Recipes, Recipe{
			Width: 3, Height: 3,
			Pattern: []int32{
				ItemStick, ItemStick, ItemStick,
				ItemStick, woolID, ItemStick,
				ItemStick, ItemStick, ItemStick,
			},
			Output: ItemStack{ItemID: ItemPainting, Count: 1},
		})
	}

	// Bone -> bone meal.
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 1, Height: 1,
		Pattern: []int32{ItemBone},
		Output:  ItemStack{ItemID: ItemBoneMeal, Count: 3},
	})
	// One cocoa bean makes one brown dye.
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 1, Height: 1,
		Pattern: []int32{ItemCocoaBeans},
		Output:  ItemStack{ItemID: ItemBrownDye, Count: 1},
	})
	// Nine packed ice blocks make one blue ice block.
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 3,
		Pattern: []int32{
			ItemPackedIce, ItemPackedIce, ItemPackedIce,
			ItemPackedIce, ItemPackedIce, ItemPackedIce,
			ItemPackedIce, ItemPackedIce, ItemPackedIce,
		},
		Output: ItemStack{ItemID: ItemBlueIce, Count: 1},
	})
	// Four sulfur spikes craft into one sulfur block.
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 2, Height: 2, Shapeless: true,
		Pattern: []int32{ItemSulfurSpike, ItemSulfurSpike, ItemSulfurSpike, ItemSulfurSpike},
		Output:  ItemStack{ItemID: 10004, Count: 1},
	})
	// Java 26.3 adds shelf mushrooms as a rabbit stew ingredient.
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 3, Shapeless: true,
		Pattern: []int32{ItemBakedPotato, ItemCookedRabbit, ItemModernBowl, ItemCarrot, ItemShelfMushroom},
		Output:  ItemStack{ItemID: ItemRabbitStew, Count: 1},
	})
	mushrooms := []int32{ItemBrownMushroom, ItemRedMushroom, ItemShelfMushroom}
	for i, first := range mushrooms {
		for _, second := range mushrooms[i:] {
			cm.Recipes = append(cm.Recipes, Recipe{
				Width: 2, Height: 2, Shapeless: true,
				Pattern: []int32{first, second, ItemModernBowl}, RemainderItems: map[int32]int32{ItemModernBowl: ItemModernBowl},
				Output: ItemStack{ItemID: ItemMushroomStew, Count: 1},
			})
		}
	}

	// Mace: the Heavy Core and Breeze Rod occupy opposite corners.
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 2, Height: 2,
		Pattern: []int32{ItemAir, ItemHeavyCore, ItemBreezeRod, ItemAir},
		Output:  ItemStack{ItemID: ItemMace, Count: 1},
	})

	// Three hay bales produce four disposable straw beds.
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 1,
		Pattern: []int32{ItemHayBale, ItemHayBale, ItemHayBale},
		Output:  ItemStack{ItemID: ItemStrawBed, Count: 4},
	})
	for _, shelf := range woodShelfDefinitions {
		ingredient, ok := ExtendedBlockByName(shelf.ingredient)
		if !ok {
			continue
		}
		cm.Recipes = append(cm.Recipes, Recipe{
			Width: 3, Height: 3,
			Pattern: []int32{
				ingredient.RuntimeID, ingredient.RuntimeID, ingredient.RuntimeID,
				ItemAir, ItemAir, ItemAir,
				ingredient.RuntimeID, ingredient.RuntimeID, ingredient.RuntimeID,
			},
			Output: ItemStack{ItemID: shelf.itemID, Count: 6},
		})
	}
	cm.registerSpearRecipes()

	// 1. Oak Log -> 4 Oak Planks (1x1)
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:   1,
		Height:  1,
		Pattern: []int32{ItemOakLog},
		Output:  ItemStack{ItemID: ItemOakPlanks, Count: 4},
	})

	// 2. 2 Oak Planks (vertical 1x2) -> 4 Sticks
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:   1,
		Height:  2,
		Pattern: []int32{ItemOakPlanks, ItemOakPlanks},
		Output:  ItemStack{ItemID: ItemStick, Count: 4},
	})

	// 3. 4 Oak Planks (2x2) -> 1 Crafting Table
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:  2,
		Height: 2,
		Pattern: []int32{
			ItemOakPlanks, ItemOakPlanks,
			ItemOakPlanks, ItemOakPlanks,
		},
		Output: ItemStack{ItemID: ItemCraftingTable, Count: 1},
	})

	// 3b. Book, two diamonds and four obsidian -> Enchanting Table.
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:  3,
		Height: 3,
		Pattern: []int32{
			ItemAir, ItemBook, ItemAir,
			ItemDiamond, ItemObsidian, ItemDiamond,
			ItemObsidian, ItemObsidian, ItemObsidian,
		},
		Output: ItemStack{ItemID: ItemEnchantingTable, Count: 1},
	})
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:   3,
		Height:  3,
		Pattern: []int32{ItemAir, ItemBlazeRod, ItemAir, ItemCobblestone, ItemCobblestone, ItemCobblestone, ItemAir, ItemAir, ItemAir},
		Output:  ItemStack{ItemID: ItemBrewingStand, Count: 1},
	})
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 3,
		Pattern: []int32{ItemOakSlab, ItemOakSlab, ItemOakSlab, ItemAir, 47, ItemAir, ItemAir, ItemOakSlab, ItemAir},
		Output:  ItemStack{ItemID: ItemLectern, Count: 1},
	})

	// 4. Wooden Pickaxe (3x3)
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:  3,
		Height: 3,
		Pattern: []int32{
			ItemOakPlanks, ItemOakPlanks, ItemOakPlanks,
			ItemAir, ItemStick, ItemAir,
			ItemAir, ItemStick, ItemAir,
		},
		Output: ItemStack{ItemID: ItemWoodenPickaxe, Count: 1},
	})

	// 5. Stone Pickaxe (3x3)
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:  3,
		Height: 3,
		Pattern: []int32{
			ItemCobblestone, ItemCobblestone, ItemCobblestone,
			ItemAir, ItemStick, ItemAir,
			ItemAir, ItemStick, ItemAir,
		},
		Output: ItemStack{ItemID: ItemStonePickaxe, Count: 1},
	})
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 3,
		Pattern: []int32{ItemCopperIngot, ItemCopperIngot, ItemCopperIngot, ItemAir, ItemStick, ItemAir, ItemAir, ItemStick, ItemAir},
		Output:  ItemStack{ItemID: ItemCopperPickaxe, Count: 1},
	})

	// 6. Diamond Pickaxe (3x3)
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:  3,
		Height: 3,
		Pattern: []int32{
			ItemDiamond, ItemDiamond, ItemDiamond,
			ItemAir, ItemStick, ItemAir,
			ItemAir, ItemStick, ItemAir,
		},
		Output: ItemStack{ItemID: ItemDiamondPickaxe, Count: 1},
	})

	// 7. Furnace (3x3)
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:  3,
		Height: 3,
		Pattern: []int32{
			ItemCobblestone, ItemCobblestone, ItemCobblestone,
			ItemCobblestone, ItemAir, ItemCobblestone,
			ItemCobblestone, ItemCobblestone, ItemCobblestone,
		},
		Output: ItemStack{ItemID: ItemFurnace, Count: 1},
	})

	// 8. Torches (1 Coal over 1 Stick, 1x2)
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:   1,
		Height:  2,
		Pattern: []int32{ItemCoal, ItemStick},
		Output:  ItemStack{ItemID: ItemTorch, Count: 4},
	})
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 1, Height: 2,
		Pattern: []int32{331, ItemStick}, // Redstone dust over a stick.
		Output:  ItemStack{ItemID: ItemRedstoneTorch, Count: 1},
	})

	// 9. Swords (1x3: 2 material over 1 stick)
	cm.Recipes = append(cm.Recipes,
		Recipe{
			Width:   1,
			Height:  3,
			Pattern: []int32{ItemOakPlanks, ItemOakPlanks, ItemStick},
			Output:  ItemStack{ItemID: ItemWoodenSword, Count: 1},
		},
		Recipe{
			Width:   1,
			Height:  3,
			Pattern: []int32{ItemCobblestone, ItemCobblestone, ItemStick},
			Output:  ItemStack{ItemID: ItemStoneSword, Count: 1},
		},
		Recipe{
			Width:   1,
			Height:  3,
			Pattern: []int32{ItemCopperIngot, ItemCopperIngot, ItemStick},
			Output:  ItemStack{ItemID: ItemCopperSword, Count: 1},
		},
		Recipe{
			Width:   1,
			Height:  3,
			Pattern: []int32{ItemIronIngot, ItemIronIngot, ItemStick},
			Output:  ItemStack{ItemID: ItemIronSword, Count: 1},
		},
		Recipe{
			Width:   1,
			Height:  3,
			Pattern: []int32{ItemDiamond, ItemDiamond, ItemStick},
			Output:  ItemStack{ItemID: ItemDiamondSword, Count: 1},
		},
	)

	// 10. Shovels (1x3: 1 material over 2 sticks)
	cm.Recipes = append(cm.Recipes,
		Recipe{
			Width:   1,
			Height:  3,
			Pattern: []int32{ItemOakPlanks, ItemStick, ItemStick},
			Output:  ItemStack{ItemID: ItemWoodenShovel, Count: 1},
		},
		Recipe{
			Width:   1,
			Height:  3,
			Pattern: []int32{ItemCobblestone, ItemStick, ItemStick},
			Output:  ItemStack{ItemID: ItemStoneShovel, Count: 1},
		},
		Recipe{
			Width:   1,
			Height:  3,
			Pattern: []int32{ItemCopperIngot, ItemStick, ItemStick},
			Output:  ItemStack{ItemID: ItemCopperShovel, Count: 1},
		},
		Recipe{
			Width:   1,
			Height:  3,
			Pattern: []int32{ItemIronIngot, ItemStick, ItemStick},
			Output:  ItemStack{ItemID: ItemIronShovel, Count: 1},
		},
		Recipe{
			Width:   1,
			Height:  3,
			Pattern: []int32{ItemDiamond, ItemStick, ItemStick},
			Output:  ItemStack{ItemID: ItemDiamondShovel, Count: 1},
		},
	)

	// 11. Axes (2x3: 3 material, 2 sticks)
	cm.Recipes = append(cm.Recipes,
		Recipe{
			Width:  2,
			Height: 3,
			Pattern: []int32{
				ItemOakPlanks, ItemOakPlanks,
				ItemOakPlanks, ItemStick,
				ItemAir, ItemStick,
			},
			Output: ItemStack{ItemID: ItemWoodenAxe, Count: 1},
		},
		Recipe{
			Width:  2,
			Height: 3,
			Pattern: []int32{
				ItemCobblestone, ItemCobblestone,
				ItemCobblestone, ItemStick,
				ItemAir, ItemStick,
			},
			Output: ItemStack{ItemID: ItemStoneAxe, Count: 1},
		},
		Recipe{
			Width:  2,
			Height: 3,
			Pattern: []int32{
				ItemCopperIngot, ItemCopperIngot,
				ItemCopperIngot, ItemStick,
				ItemAir, ItemStick,
			},
			Output: ItemStack{ItemID: ItemCopperAxe, Count: 1},
		},
		Recipe{
			Width:  2,
			Height: 3,
			Pattern: []int32{
				ItemIronIngot, ItemIronIngot,
				ItemIronIngot, ItemStick,
				ItemAir, ItemStick,
			},
			Output: ItemStack{ItemID: ItemIronAxe, Count: 1},
		},
		Recipe{
			Width:  2,
			Height: 3,
			Pattern: []int32{
				ItemDiamond, ItemDiamond,
				ItemDiamond, ItemStick,
				ItemAir, ItemStick,
			},
			Output: ItemStack{ItemID: ItemDiamondAxe, Count: 1},
		},
	)
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 3,
		Pattern: []int32{ItemCopperIngot, ItemCopperIngot, ItemAir, ItemAir, ItemStick, ItemAir, ItemAir, ItemStick, ItemAir},
		Output:  ItemStack{ItemID: ItemCopperHoe, Count: 1},
	})

	// 12. Iron Pickaxe (3x3)
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:  3,
		Height: 3,
		Pattern: []int32{
			ItemIronIngot, ItemIronIngot, ItemIronIngot,
			ItemAir, ItemStick, ItemAir,
			ItemAir, ItemStick, ItemAir,
		},
		Output: ItemStack{ItemID: ItemIronPickaxe, Count: 1},
	})

	// 13. Blocks (3x3: 9 ingots / gems)
	cm.Recipes = append(cm.Recipes,
		Recipe{
			Width:  3,
			Height: 3,
			Pattern: []int32{
				ItemIronIngot, ItemIronIngot, ItemIronIngot,
				ItemIronIngot, ItemIronIngot, ItemIronIngot,
				ItemIronIngot, ItemIronIngot, ItemIronIngot,
			},
			Output: ItemStack{ItemID: ItemIronBlock, Count: 1},
		},
		Recipe{
			Width:  3,
			Height: 3,
			Pattern: []int32{
				ItemGoldIngot, ItemGoldIngot, ItemGoldIngot,
				ItemGoldIngot, ItemGoldIngot, ItemGoldIngot,
				ItemGoldIngot, ItemGoldIngot, ItemGoldIngot,
			},
			Output: ItemStack{ItemID: ItemGoldBlock, Count: 1},
		},
		Recipe{
			Width:  3,
			Height: 3,
			Pattern: []int32{
				ItemDiamond, ItemDiamond, ItemDiamond,
				ItemDiamond, ItemDiamond, ItemDiamond,
				ItemDiamond, ItemDiamond, ItemDiamond,
			},
			Output: ItemStack{ItemID: ItemDiamondBlock, Count: 1},
		},
	)

	// 14. Chest (3x3: 8 planks hollow)
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:  3,
		Height: 3,
		Pattern: []int32{
			ItemOakPlanks, ItemOakPlanks, ItemOakPlanks,
			ItemOakPlanks, ItemAir, ItemOakPlanks,
			ItemOakPlanks, ItemOakPlanks, ItemOakPlanks,
		},
		Output: ItemStack{ItemID: ItemChest, Count: 1},
	})
	cm.Recipes = append(cm.Recipes,
		Recipe{Width: 1, Height: 3, Pattern: []int32{ItemIronIngot, ItemStick, ItemOakPlanks}, Output: ItemStack{ItemID: ItemTripwireHook, Count: 2}},
		Recipe{Width: 2, Height: 1, Shapeless: true, Pattern: []int32{ItemChest, ItemTripwireHook}, Output: ItemStack{ItemID: ItemTrappedChest, Count: 1}},
	)

	// A barrel uses the vanilla #planks and #wooden_slabs ingredient tags. The
	// two tags are independent, so mixed wood types are valid as in Java.
	planks := make([]int32, 0, 16)
	for _, item := range CreativeCatalog(CreativeAll) {
		if strings.HasSuffix(creativeItemRegistryName(item.ID), "_planks") {
			planks = append(planks, item.ID)
		}
	}
	slabs := make([]int32, 0, len(woodSlabDefinitions)+1)
	slabs = append(slabs, ItemOakSlab)
	for _, slab := range woodSlabDefinitions {
		slabs = append(slabs, slab.ItemID)
	}
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 3,
		Pattern: []int32{
			ItemAir, ItemAir, ItemAir,
			ItemAir, ItemAir, ItemAir,
			ItemAir, ItemAir, ItemAir,
		},
		IngredientAlternatives: map[int][]int32{
			0: planks, 2: planks, 3: planks, 5: planks, 6: planks, 8: planks,
			1: slabs, 7: slabs,
		},
		Output: ItemStack{ItemID: ItemBarrel, Count: 1},
	})

	// 15. Torch (1x2 vertical: Coal over Stick)
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:   1,
		Height:  2,
		Pattern: []int32{ItemCoal, ItemStick},
		Output:  ItemStack{ItemID: ItemTorch, Count: 4},
	})

	// 16. Bread (3x1: 3 Wheat)
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:   3,
		Height:  1,
		Pattern: []int32{ItemWheat, ItemWheat, ItemWheat},
		Output:  ItemStack{ItemID: ItemBread, Count: 1},
	})

	// 17. Bucket (3x2: 3 Iron Ingots in V shape)
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:  3,
		Height: 2,
		Pattern: []int32{
			ItemIronIngot, ItemAir, ItemIronIngot,
			ItemAir, ItemIronIngot, ItemAir,
		},
		Output: ItemStack{ItemID: ItemBucket, Count: 1},
	})

	// 18. Shears (2x2 diagonal Iron Ingots)
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:  2,
		Height: 2,
		Pattern: []int32{
			ItemAir, ItemIronIngot,
			ItemIronIngot, ItemAir,
		},
		Output: ItemStack{ItemID: ItemShears, Count: 1},
	})

	// 19. Golden Apple (3x3: 8 Gold Ingots surrounding Apple)
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:  3,
		Height: 3,
		Pattern: []int32{
			ItemGoldIngot, ItemGoldIngot, ItemGoldIngot,
			ItemGoldIngot, ItemApple, ItemGoldIngot,
			ItemGoldIngot, ItemGoldIngot, ItemGoldIngot,
		},
		Output: ItemStack{ItemID: ItemGoldenApple, Count: 1},
	})

	// 20. Iron Armor Set
	cm.Recipes = append(cm.Recipes,
		// Iron Helmet
		Recipe{
			Width:  3,
			Height: 2,
			Pattern: []int32{
				ItemIronIngot, ItemIronIngot, ItemIronIngot,
				ItemIronIngot, ItemAir, ItemIronIngot,
			},
			Output: ItemStack{ItemID: ItemIronHelmet, Count: 1},
		},
		// Iron Chestplate
		Recipe{
			Width:  3,
			Height: 3,
			Pattern: []int32{
				ItemIronIngot, ItemAir, ItemIronIngot,
				ItemIronIngot, ItemIronIngot, ItemIronIngot,
				ItemIronIngot, ItemIronIngot, ItemIronIngot,
			},
			Output: ItemStack{ItemID: ItemIronChestplate, Count: 1},
		},
		// Iron Leggings
		Recipe{
			Width:  3,
			Height: 3,
			Pattern: []int32{
				ItemIronIngot, ItemIronIngot, ItemIronIngot,
				ItemIronIngot, ItemAir, ItemIronIngot,
				ItemIronIngot, ItemAir, ItemIronIngot,
			},
			Output: ItemStack{ItemID: ItemIronLeggings, Count: 1},
		},
		// Iron Boots
		Recipe{
			Width:  3,
			Height: 2,
			Pattern: []int32{
				ItemIronIngot, ItemAir, ItemIronIngot,
				ItemIronIngot, ItemAir, ItemIronIngot,
			},
			Output: ItemStack{ItemID: ItemIronBoots, Count: 1},
		},
	)

	// 21. Diamond Armor Set
	cm.Recipes = append(cm.Recipes,
		// Diamond Helmet
		Recipe{
			Width:  3,
			Height: 2,
			Pattern: []int32{
				ItemDiamond, ItemDiamond, ItemDiamond,
				ItemDiamond, ItemAir, ItemDiamond,
			},
			Output: ItemStack{ItemID: ItemDiamondHelmet, Count: 1},
		},
		// Diamond Chestplate
		Recipe{
			Width:  3,
			Height: 3,
			Pattern: []int32{
				ItemDiamond, ItemAir, ItemDiamond,
				ItemDiamond, ItemDiamond, ItemDiamond,
				ItemDiamond, ItemDiamond, ItemDiamond,
			},
			Output: ItemStack{ItemID: ItemDiamondChestplate, Count: 1},
		},
		// Diamond Leggings
		Recipe{
			Width:  3,
			Height: 3,
			Pattern: []int32{
				ItemDiamond, ItemDiamond, ItemDiamond,
				ItemDiamond, ItemAir, ItemDiamond,
				ItemDiamond, ItemAir, ItemDiamond,
			},
			Output: ItemStack{ItemID: ItemDiamondLeggings, Count: 1},
		},
		// Diamond Boots
		Recipe{
			Width:  3,
			Height: 2,
			Pattern: []int32{
				ItemDiamond, ItemAir, ItemDiamond,
				ItemDiamond, ItemAir, ItemDiamond,
			},
			Output: ItemStack{ItemID: ItemDiamondBoots, Count: 1},
		},
	)

	// 22. Wooden Slab & Stone Slab
	cm.Recipes = append(cm.Recipes,
		Recipe{
			Width:   3,
			Height:  1,
			Pattern: []int32{ItemOakPlanks, ItemOakPlanks, ItemOakPlanks},
			Output:  ItemStack{ItemID: ItemOakSlab, Count: 6},
		},
		Recipe{
			Width:   3,
			Height:  1,
			Pattern: []int32{ItemStone, ItemStone, ItemStone},
			Output:  ItemStack{ItemID: ItemStoneSlab, Count: 6},
		},
	)
	for _, slab := range woodSlabDefinitions {
		planks, ok := ExtendedBlockByName(slab.PlankBlock)
		if !ok {
			continue
		}
		cm.Recipes = append(cm.Recipes, Recipe{
			Width:   3,
			Height:  1,
			Pattern: []int32{planks.RuntimeID, planks.RuntimeID, planks.RuntimeID},
			Output:  ItemStack{ItemID: slab.ItemID, Count: 6},
		})
	}
	composterSlabs := append([]woodSlabDefinition{{ItemID: ItemOakSlab, PlankBlock: "minecraft:oak_planks"}}, woodSlabDefinitions[:]...)
	for _, slab := range composterSlabs {
		cm.Recipes = append(cm.Recipes, Recipe{
			Width: 3, Height: 3,
			Pattern: []int32{slab.ItemID, ItemAir, slab.ItemID, slab.ItemID, ItemAir, slab.ItemID, slab.ItemID, slab.ItemID, slab.ItemID},
			Output:  ItemStack{ItemID: ItemComposter, Count: 1},
		})
	}
	for _, slab := range colorSlabDefinitions {
		var blockID int32
		for _, item := range CreativeCatalog(CreativeAll) {
			if creativeItemRegistryName(item.ID) == slab.BlockName {
				blockID = item.ID
				break
			}
		}
		if blockID == 0 {
			continue
		}
		cm.Recipes = append(cm.Recipes, Recipe{
			Width: 3, Height: 1,
			Pattern: []int32{blockID, blockID, blockID},
			Output:  ItemStack{ItemID: slab.ItemID, Count: 6},
		})
	}
	for i, color := range cushionColors {
		woolSlabName := "minecraft:" + color.name + "_wool_slab"
		var woolSlabID int32
		for _, slab := range colorSlabDefinitions {
			if slab.Name == woolSlabName {
				woolSlabID = slab.ItemID
				break
			}
		}
		if woolSlabID == 0 {
			continue
		}
		cm.Recipes = append(cm.Recipes, Recipe{
			Width: 3, Height: 1,
			Pattern: []int32{woolSlabID, woolSlabID, woolSlabID},
			Output:  ItemStack{ItemID: FirstCushionBlock + int32(i), Count: 1},
		})
	}
	for _, slab := range masonrySlabDefinitions {
		var blockID int32
		for _, item := range CreativeCatalog(CreativeAll) {
			if creativeItemRegistryName(item.ID) == slab.BlockName {
				blockID = item.ID
				break
			}
		}
		if blockID == 0 {
			continue
		}
		cm.Recipes = append(cm.Recipes, Recipe{
			Width: 3, Height: 1,
			Pattern: []int32{blockID, blockID, blockID},
			Output:  ItemStack{ItemID: slab.ItemID, Count: 6},
		})
	}
	for _, stair := range colorStairDefinitions {
		block, ok := ExtendedBlockByName(stair.SourceBlock)
		if !ok {
			for _, item := range CreativeCatalog(CreativeAll) {
				if creativeItemRegistryName(item.ID) == stair.SourceBlock {
					block = ExtendedBlockDefinition{RuntimeID: item.ID}
					ok = true
					break
				}
			}
		}
		if !ok {
			continue
		}
		cm.Recipes = append(cm.Recipes, Recipe{
			Width: 3, Height: 3,
			Pattern: []int32{
				block.RuntimeID, ItemAir, ItemAir,
				block.RuntimeID, block.RuntimeID, ItemAir,
				block.RuntimeID, block.RuntimeID, block.RuntimeID,
			},
			Output: ItemStack{ItemID: stair.ItemID, Count: 4},
		})
	}
	for _, stair := range woodStairDefinitions {
		var blockID int32
		for _, item := range CreativeCatalog(CreativeAll) {
			if creativeItemRegistryName(item.ID) == stair.SourceBlock {
				blockID = item.ID
				break
			}
		}
		if blockID == 0 {
			continue
		}
		cm.Recipes = append(cm.Recipes, Recipe{
			Width: 3, Height: 3,
			Pattern: []int32{
				blockID, ItemAir, ItemAir,
				blockID, blockID, ItemAir,
				blockID, blockID, blockID,
			},
			Output: ItemStack{ItemID: stair.ItemID, Count: 4},
		})
	}
	for _, stair := range masonryStairDefinitions {
		var blockID int32
		if block, ok := ExtendedBlockByName(stair.SourceBlock); ok {
			blockID = block.RuntimeID
		} else {
			for _, item := range CreativeCatalog(CreativeAll) {
				if creativeItemRegistryName(item.ID) == stair.SourceBlock {
					blockID = item.ID
					break
				}
			}
		}
		if blockID == 0 {
			continue
		}
		cm.Recipes = append(cm.Recipes, Recipe{
			Width: 3, Height: 3,
			Pattern: []int32{
				blockID, ItemAir, ItemAir,
				blockID, blockID, ItemAir,
				blockID, blockID, blockID,
			},
			Output: ItemStack{ItemID: stair.ItemID, Count: 4},
		})
	}
	for _, fence := range woodFenceDefinitions {
		var planksID int32
		if block, ok := ExtendedBlockByName(fence.Source); ok {
			planksID = block.RuntimeID
		} else {
			for _, item := range CreativeCatalog(CreativeAll) {
				if creativeItemRegistryName(item.ID) == fence.Source {
					planksID = item.ID
					break
				}
			}
		}
		if planksID == 0 {
			continue
		}
		cm.Recipes = append(cm.Recipes, Recipe{
			Width: 3, Height: 2,
			Pattern: []int32{planksID, ItemStick, planksID, planksID, ItemStick, planksID},
			Output:  ItemStack{ItemID: fence.ItemID, Count: 3},
		})
	}
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 2,
		Pattern: []int32{
			112, ItemNetherBrick, 112,
			112, ItemNetherBrick, 112,
		},
		Output: ItemStack{ItemID: ItemNetherBrickFence, Count: 6},
	})
	for _, gate := range woodFenceGateDefinitions {
		var planksID int32
		if block, ok := ExtendedBlockByName(gate.Source); ok {
			planksID = block.RuntimeID
		} else {
			for _, item := range CreativeCatalog(CreativeAll) {
				if creativeItemRegistryName(item.ID) == gate.Source {
					planksID = item.ID
					break
				}
			}
		}
		if planksID == 0 {
			continue
		}
		cm.Recipes = append(cm.Recipes, Recipe{
			Width: 3, Height: 2,
			Pattern: []int32{ItemStick, planksID, ItemStick, ItemStick, planksID, ItemStick},
			Output:  ItemStack{ItemID: gate.ItemID, Count: 1},
		})
	}
	for index, door := range woodDoorDefinitions {
		var planksID int32
		if block, ok := ExtendedBlockByName(door.Source); ok {
			planksID = block.RuntimeID
		} else {
			for _, item := range CreativeCatalog(CreativeAll) {
				if creativeItemRegistryName(item.ID) == door.Source {
					planksID = item.ID
					break
				}
			}
		}
		if planksID == 0 {
			continue
		}
		cm.Recipes = append(cm.Recipes,
			Recipe{Width: 2, Height: 3, Pattern: []int32{planksID, planksID, planksID, planksID, planksID, planksID}, Output: ItemStack{ItemID: door.ItemID, Count: 3}},
			Recipe{Width: 3, Height: 2, Pattern: []int32{planksID, planksID, planksID, planksID, planksID, planksID}, Output: ItemStack{ItemID: woodTrapdoorDefinitions[index].ItemID, Count: 2}},
		)
	}
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 2, Height: 2, Pattern: []int32{ItemIronIngot, ItemIronIngot, ItemIronIngot, ItemIronIngot},
		Output: ItemStack{ItemID: ItemIronTrapdoor, Count: 1},
	})
	for _, wall := range masonryWallDefinitions {
		var sourceID int32
		for _, item := range CreativeCatalog(CreativeAll) {
			if creativeItemRegistryName(item.ID) == wall.Source {
				sourceID = item.ID
				break
			}
		}
		if sourceID == 0 {
			continue
		}
		cm.Recipes = append(cm.Recipes, Recipe{
			Width: 3, Height: 2,
			Pattern: []int32{sourceID, sourceID, sourceID, sourceID, sourceID, sourceID},
			Output:  ItemStack{ItemID: wall.ItemID, Count: 6},
		})
	}

	// 23. Ladder (7 Sticks in H pattern)
	cm.Recipes = append(cm.Recipes, Recipe{
		Width:  3,
		Height: 3,
		Pattern: []int32{
			ItemStick, ItemAir, ItemStick,
			ItemStick, ItemStick, ItemStick,
			ItemStick, ItemAir, ItemStick,
		},
		Output: ItemStack{ItemID: ItemLadder, Count: 3},
	})

	// Modern material conversions supported by the vanilla crafting grid.
	cm.Recipes = append(cm.Recipes,
		Recipe{Width: 1, Height: 1, Pattern: []int32{ItemBlazeRod}, Output: ItemStack{ItemID: ItemBlazePowder, Count: 2}},
		Recipe{Width: 1, Height: 1, Pattern: []int32{ItemCopperIngot}, Output: ItemStack{ItemID: ItemCopperNugget, Count: 9}},
		Recipe{Width: 3, Height: 3, Pattern: []int32{ItemCopperNugget, ItemCopperNugget, ItemCopperNugget, ItemCopperNugget, ItemCopperNugget, ItemCopperNugget, ItemCopperNugget, ItemCopperNugget, ItemCopperNugget}, Output: ItemStack{ItemID: ItemCopperIngot, Count: 1}},
		Recipe{Width: 1, Height: 1, Pattern: []int32{ItemIronIngot}, Output: ItemStack{ItemID: ItemIronNugget, Count: 9}},
		Recipe{Width: 3, Height: 3, Pattern: []int32{ItemIronNugget, ItemIronNugget, ItemIronNugget, ItemIronNugget, ItemIronNugget, ItemIronNugget, ItemIronNugget, ItemIronNugget, ItemIronNugget}, Output: ItemStack{ItemID: ItemIronIngot, Count: 1}},
		Recipe{Width: 1, Height: 3, Pattern: []int32{ItemIronNugget, ItemIronIngot, ItemIronNugget}, Output: ItemStack{ItemID: ItemIronChain, Count: 1}},
		Recipe{Width: 1, Height: 2, Pattern: []int32{ItemCharcoal, ItemStick}, Output: ItemStack{ItemID: ItemTorch, Count: 4}},
		Recipe{Width: 2, Height: 3, Pattern: []int32{ItemIronIngot, ItemIronIngot, ItemIronIngot, ItemIronIngot, ItemIronIngot, ItemIronIngot}, Output: ItemStack{ItemID: ItemIronBars, Count: 16}},
		Recipe{Width: 1, Height: 1, Pattern: []int32{ItemSugarCane}, Output: ItemStack{ItemID: ItemSugar, Count: 1}},
		Recipe{Width: 3, Height: 1, Pattern: []int32{ItemSugarCane, ItemSugarCane, ItemSugarCane}, Output: ItemStack{ItemID: ItemPaper, Count: 3}},
		Recipe{Width: 1, Height: 1, Pattern: []int32{ItemGlowstoneBlock}, Output: ItemStack{ItemID: ItemGlowstoneDust, Count: 4}},
		Recipe{Width: 2, Height: 2, Pattern: []int32{ItemGlowstoneDust, ItemGlowstoneDust, ItemGlowstoneDust, ItemGlowstoneDust}, Output: ItemStack{ItemID: ItemGlowstoneBlock, Count: 1}},
		Recipe{Width: 1, Height: 1, Pattern: []int32{ItemSlimeBlock}, Output: ItemStack{ItemID: ItemSlimeBall, Count: 9}},
		Recipe{Width: 3, Height: 3, Pattern: []int32{ItemSlimeBall, ItemSlimeBall, ItemSlimeBall, ItemSlimeBall, ItemSlimeBall, ItemSlimeBall, ItemSlimeBall, ItemSlimeBall, ItemSlimeBall}, Output: ItemStack{ItemID: ItemSlimeBlock, Count: 1}},
	)
	if amethystBlock, ok := ExtendedBlockByName("minecraft:amethyst_block"); ok {
		cm.Recipes = append(cm.Recipes, Recipe{
			Width: 2, Height: 2,
			Pattern: []int32{ItemAmethystShard, ItemAmethystShard, ItemAmethystShard, ItemAmethystShard},
			Output:  ItemStack{ItemID: amethystBlock.RuntimeID, Count: 1},
		})
	}
	if tintedGlass, ok := ExtendedBlockByName("minecraft:tinted_glass"); ok {
		cm.Recipes = append(cm.Recipes, Recipe{
			Width: 3, Height: 3,
			Pattern: []int32{ItemAir, ItemAmethystShard, ItemAir, ItemAmethystShard, ItemGlass, ItemAmethystShard, ItemAir, ItemAmethystShard, ItemAir},
			Output:  ItemStack{ItemID: tintedGlass.RuntimeID, Count: 2},
		})
	}
	if honeycombBlock, ok := ExtendedBlockByName("minecraft:honeycomb_block"); ok {
		cm.Recipes = append(cm.Recipes, Recipe{
			Width: 2, Height: 2,
			Pattern: []int32{ItemHoneycomb, ItemHoneycomb, ItemHoneycomb, ItemHoneycomb},
			Output:  ItemStack{ItemID: honeycombBlock.RuntimeID, Count: 1},
		})
	}
	if resinBricks, ok := ExtendedBlockByName("minecraft:resin_bricks"); ok {
		cm.Recipes = append(cm.Recipes,
			Recipe{Width: 2, Height: 2, Pattern: []int32{ItemResinBrick, ItemResinBrick, ItemResinBrick, ItemResinBrick}, Output: ItemStack{ItemID: resinBricks.RuntimeID, Count: 1}},
			Recipe{Width: 1, Height: 1, Pattern: []int32{resinBricks.RuntimeID}, Output: ItemStack{ItemID: ItemResinBrick, Count: 4}},
		)
	}
	cm.Recipes = append(cm.Recipes, Recipe{
		Width: 3, Height: 3,
		Pattern: []int32{ItemGoldNugget, ItemGoldNugget, ItemGoldNugget, ItemGoldNugget, ItemMelonSlice, ItemGoldNugget, ItemGoldNugget, ItemGoldNugget, ItemGoldNugget},
		Output:  ItemStack{ItemID: ItemGlisteringMelon, Count: 1},
	})
	for _, controls := range [][]controlBlockDefinition{allPressurePlateDefinitions(), buttonDefinitions} {
		for _, control := range controls {
			var inputID int32
			if block, ok := ExtendedBlockByName(control.source); ok {
				inputID = block.RuntimeID
			} else {
				for _, item := range CreativeCatalog(CreativeAll) {
					if creativeItemRegistryName(item.ID) == control.source {
						inputID = item.ID
						break
					}
				}
			}
			if inputID == 0 {
				continue
			}
			if control.kind == "button" {
				cm.Recipes = append(cm.Recipes, Recipe{
					Width: 1, Height: 1, Pattern: []int32{inputID},
					Output: ItemStack{ItemID: control.itemID, Count: 1},
				})
			} else {
				cm.Recipes = append(cm.Recipes, Recipe{
					Width: 2, Height: 1, Pattern: []int32{inputID, inputID},
					Output: ItemStack{ItemID: control.itemID, Count: 1},
				})
			}
		}
	}
	cm.registerDyeRecipes()
	cm.registerConcretePowderRecipes()
	cm.registerPistonRecipes()
	cm.registerRespawnAnchorRecipe()
	cm.registerDispenserRecipe()
	cm.registerCrafterRecipe()
	cm.registerConduitRecipe()
}

func (cm *CraftingManager) registerConcretePowderRecipes() {
	colors := []struct {
		name string
		dye  int32
	}{
		{"white", ItemWhiteDye}, {"orange", ItemOrangeDye}, {"magenta", ItemMagentaDye}, {"light_blue", ItemLightBlueDye},
		{"yellow", ItemYellowDye}, {"lime", ItemLimeDye}, {"pink", ItemPinkDye}, {"gray", ItemGrayDye},
		{"light_gray", ItemLightGrayDye}, {"cyan", ItemCyanDye}, {"purple", ItemPurpleDye}, {"blue", ItemBlueDye},
		{"brown", ItemBrownDye}, {"green", ItemGreenDye}, {"red", ItemRedDye}, {"black", ItemBlackDye},
	}
	for _, color := range colors {
		powder, ok := ExtendedBlockByName("minecraft:" + color.name + "_concrete_powder")
		if !ok {
			continue
		}
		cm.Recipes = append(cm.Recipes, Recipe{
			Width: 3, Height: 3,
			Pattern: []int32{12, 13, 12, 13, color.dye, 13, 12, 13, 12},
			Output:  ItemStack{ItemID: powder.RuntimeID, Count: 8},
		})
	}
}

// registerSpearRecipes mirrors Java 26.3's diagonal spear recipe pattern and
// expands the vanilla material tags over the material items implemented here.
func (cm *CraftingManager) registerSpearRecipes() {
	pattern := func(material int32) []int32 {
		return []int32{
			ItemAir, ItemAir, material,
			ItemAir, ItemStick, ItemAir,
			ItemStick, ItemAir, ItemAir,
		}
	}
	appendVariants := func(output int32, materials []int32) {
		seen := make(map[int32]struct{}, len(materials))
		for _, material := range materials {
			if material == ItemAir {
				continue
			}
			if _, exists := seen[material]; exists {
				continue
			}
			seen[material] = struct{}{}
			cm.Recipes = append(cm.Recipes, Recipe{
				Width: 3, Height: 3,
				Pattern: pattern(material),
				Output:  ItemStack{ItemID: output, Count: 1},
			})
		}
	}

	woodenPlanks := []int32{ItemOakPlanks}
	for _, block := range ExtendedBlockDefinitions() {
		if strings.HasSuffix(block.Name, "_planks") {
			woodenPlanks = append(woodenPlanks, block.RuntimeID)
		}
	}
	appendVariants(ItemWoodenSpear, woodenPlanks)

	stoneMaterials := []int32{ItemCobblestone}
	for _, name := range []string{"minecraft:blackstone", "minecraft:cobbled_deepslate"} {
		if block, ok := ExtendedBlockByName(name); ok {
			stoneMaterials = append(stoneMaterials, block.RuntimeID)
		}
	}
	appendVariants(ItemStoneSpear, stoneMaterials)
	appendVariants(ItemCopperSpear, []int32{ItemCopperIngot})
	appendVariants(ItemIronSpear, []int32{ItemIronIngot})
	appendVariants(ItemGoldenSpear, []int32{ItemGoldIngot})
	appendVariants(ItemDiamondSpear, []int32{ItemDiamond})
}

func (cm *CraftingManager) registerDyeRecipes() {
	plankIDs := []int32{ItemOakPlanks}
	seenPlanks := map[int32]struct{}{ItemOakPlanks: {}}
	for _, block := range ExtendedBlockDefinitions() {
		if !strings.HasSuffix(block.Name, "_planks") {
			continue
		}
		if _, seen := seenPlanks[block.RuntimeID]; seen {
			continue
		}
		seenPlanks[block.RuntimeID] = struct{}{}
		plankIDs = append(plankIDs, block.RuntimeID)
	}
	colors := []struct {
		name  string
		dyeID int32
	}{
		{"white", ItemWhiteDye}, {"orange", ItemOrangeDye}, {"magenta", ItemMagentaDye}, {"light_blue", ItemLightBlueDye},
		{"yellow", ItemYellowDye}, {"lime", ItemLimeDye}, {"pink", ItemPinkDye}, {"gray", ItemGrayDye},
		{"light_gray", ItemLightGrayDye}, {"cyan", ItemCyanDye}, {"purple", ItemPurpleDye}, {"blue", ItemBlueDye},
		{"brown", ItemBrownDye}, {"green", ItemGreenDye}, {"red", ItemRedDye}, {"black", ItemBlackDye},
	}
	if candle, ok := ExtendedBlockByName("minecraft:candle"); ok {
		cm.Recipes = append(cm.Recipes, Recipe{
			Width: 1, Height: 2,
			Pattern: []int32{ItemString, ItemHoneycomb},
			Output:  ItemStack{ItemID: candle.RuntimeID, Count: 1},
		})
	}
	for _, color := range colors {
		if candle, ok := ExtendedBlockByName("minecraft:" + color.name + "_candle"); ok {
			cm.Recipes = append(cm.Recipes, Recipe{
				Shapeless: true,
				Pattern:   []int32{17133, color.dyeID},
				Output:    ItemStack{ItemID: candle.RuntimeID, Count: 1},
			})
		}
	}
	if pane, ok := ExtendedBlockByName("minecraft:glass_pane"); ok {
		cm.Recipes = append(cm.Recipes, Recipe{
			Width: 3, Height: 2,
			Pattern: []int32{20, 20, 20, 20, 20, 20},
			Output:  ItemStack{ItemID: pane.RuntimeID, Count: 16},
		})
	}
	for _, color := range colors {
		woolID := int32(0)
		if color.name == "white" {
			woolID = 35
		} else if wool, ok := ExtendedBlockByName("minecraft:" + color.name + "_wool"); ok {
			woolID = wool.RuntimeID
		}
		if carpet, ok := ExtendedBlockByName("minecraft:" + color.name + "_carpet"); ok && woolID != 0 {
			cm.Recipes = append(cm.Recipes,
				Recipe{Width: 2, Height: 1, Pattern: []int32{woolID, woolID}, Output: ItemStack{ItemID: carpet.RuntimeID, Count: 3}},
				Recipe{Width: 1, Height: 2, Pattern: []int32{woolID, woolID}, Output: ItemStack{ItemID: carpet.RuntimeID, Count: 3}},
			)
		}
		if bed, ok := ExtendedBlockByName("minecraft:" + color.name + "_bed"); ok && woolID != 0 {
			for _, plankID := range plankIDs {
				cm.Recipes = append(cm.Recipes, Recipe{
					Width: 3, Height: 2,
					Pattern: []int32{woolID, woolID, woolID, plankID, plankID, plankID},
					Output:  ItemStack{ItemID: bed.RuntimeID, Count: 1},
				})
			}
		}
		if color.name != "white" {
			if bed, ok := ExtendedBlockByName("minecraft:" + color.name + "_bed"); ok {
				cm.Recipes = append(cm.Recipes, Recipe{
					Shapeless: true, Pattern: []int32{FirstColoredBedItem, color.dyeID},
					Output: ItemStack{ItemID: bed.RuntimeID, Count: 1},
				})
			}
		}
		if stainedGlass, ok := ExtendedBlockByName("minecraft:" + color.name + "_stained_glass"); ok {
			cm.Recipes = append(cm.Recipes, Recipe{
				Width: 3, Height: 3,
				Pattern: []int32{
					20, 20, 20,
					20, color.dyeID, 20,
					20, 20, 20,
				},
				Output: ItemStack{ItemID: stainedGlass.RuntimeID, Count: 8},
			})
		}
		if pane, ok := ExtendedBlockByName("minecraft:" + color.name + "_stained_glass_pane"); ok {
			glassID := int32(20)
			if stainedGlass, exists := ExtendedBlockByName("minecraft:" + color.name + "_stained_glass"); exists {
				glassID = stainedGlass.RuntimeID
			}
			cm.Recipes = append(cm.Recipes, Recipe{
				Width: 3, Height: 2,
				Pattern: []int32{glassID, glassID, glassID, glassID, glassID, glassID},
				Output:  ItemStack{ItemID: pane.RuntimeID, Count: 16},
			})
		}
		if color.name == "white" {
			continue // White dye cannot recolor white wool to a different item.
		}
		if woolID == 0 {
			continue
		}
		cm.Recipes = append(cm.Recipes, Recipe{
			Pattern:   []int32{35, color.dyeID},
			Shapeless: true,
			Output:    ItemStack{ItemID: woolID, Count: 1},
		})
	}
	for _, recipe := range []struct{ carpet, source string }{
		{"moss_carpet", "moss_block"}, {"pale_moss_carpet", "pale_moss_block"},
	} {
		carpetBlock, carpetOK := ExtendedBlockByName("minecraft:" + recipe.carpet)
		sourceBlock, sourceOK := ExtendedBlockByName("minecraft:" + recipe.source)
		if carpetOK && sourceOK {
			cm.Recipes = append(cm.Recipes,
				Recipe{Width: 2, Height: 1, Pattern: []int32{sourceBlock.RuntimeID, sourceBlock.RuntimeID}, Output: ItemStack{ItemID: carpetBlock.RuntimeID, Count: 3}},
				Recipe{Width: 1, Height: 2, Pattern: []int32{sourceBlock.RuntimeID, sourceBlock.RuntimeID}, Output: ItemStack{ItemID: carpetBlock.RuntimeID, Count: 3}},
			)
		}
	}
	if _, ok := ExtendedBlockByID(ItemCactusFlower); ok {
		cm.Recipes = append(cm.Recipes, Recipe{
			Pattern: []int32{ItemCactusFlower}, Shapeless: true,
			Output: ItemStack{ItemID: ItemPinkDye, Count: 1},
		})
	}
	cm.Recipes = append(cm.Recipes,
		Recipe{Pattern: []int32{ItemDandelion}, Shapeless: true, Output: ItemStack{ItemID: ItemYellowDye, Count: 1}},
		Recipe{Pattern: []int32{ItemPoppy}, Shapeless: true, Output: ItemStack{ItemID: ItemRedDye, Count: 1}},
	)
}

// MatchCrafting finds matching recipe for grid (gridSize = 2 for 2x2, 3 for 3x3).
func (cm *CraftingManager) MatchCrafting(grid []int32, gridSize int) (ItemStack, bool) {
	output, _, ok := cm.MatchCraftingWithRemainders(grid, gridSize)
	return output, ok
}

// MatchCraftingStacksWithRemainders matches stack-aware recipes whose outputs
// must retain item data, then falls back to the registry-ID recipe table.
func (cm *CraftingManager) MatchCraftingStacksWithRemainders(grid []ItemStack, gridSize int) (ItemStack, []int32, bool) {
	if cm == nil || (gridSize != 2 && gridSize != 3) || len(grid) != gridSize*gridSize {
		return ItemStack{}, nil, false
	}
	if output, remainders, ok := matchSuspiciousStew(grid); ok {
		return output, remainders, true
	}
	var bundleIndex, dyeIndex = -1, -1
	occupied := 0
	for index, stack := range grid {
		if stack.IsEmpty() {
			continue
		}
		occupied++
		if IsBundleItem(stack.ItemID) {
			if bundleIndex >= 0 || !ValidateBundleContents(stack.ItemID, stack.Count, stack.BundleContents, stack.BundleContentCount) {
				return ItemStack{}, nil, false
			}
			bundleIndex = index
			continue
		}
		if dyeBundleItemID(stack.ItemID) != 0 {
			if dyeIndex >= 0 {
				return ItemStack{}, nil, false
			}
			dyeIndex = index
		}
	}
	if occupied == 2 && bundleIndex >= 0 && dyeIndex >= 0 {
		bundle := grid[bundleIndex]
		output := bundle
		output.ItemID = dyeBundleItemID(grid[dyeIndex].ItemID)
		if output.ItemID == bundle.ItemID {
			return ItemStack{}, nil, false
		}
		return output, make([]int32, len(grid)), true
	}

	ids := make([]int32, len(grid))
	for index, stack := range grid {
		if !stack.IsEmpty() {
			ids[index] = stack.ItemID
		}
	}
	return cm.MatchCraftingWithRemainders(ids, gridSize)
}

func matchSuspiciousStew(grid []ItemStack) (ItemStack, []int32, bool) {
	if len(grid) != 4 {
		return ItemStack{}, nil, false
	}
	mushrooms, bowls, flowerID := 0, 0, int32(0)
	remainders := make([]int32, len(grid))
	for index, stack := range grid {
		if stack.IsEmpty() {
			continue
		}
		if stack.Count < 1 {
			return ItemStack{}, nil, false
		}
		switch stack.ItemID {
		case ItemBrownMushroom, ItemRedMushroom:
			mushrooms++
		case ItemModernBowl:
			bowls++
			remainders[index] = ItemModernBowl
		default:
			if flowerID != 0 || !isSuspiciousStewFlower(stack.ItemID) {
				return ItemStack{}, nil, false
			}
			flowerID = stack.ItemID
		}
	}
	if mushrooms != 2 || bowls != 1 || flowerID == 0 {
		return ItemStack{}, nil, false
	}
	return ItemStack{ItemID: ItemSuspiciousStew, Count: 1, Damage: int(flowerID)}, remainders, true
}

func isSuspiciousStewFlower(itemID int32) bool {
	return itemID >= FirstSmallFlower && itemID <= LastSmallFlower ||
		itemID == ItemDandelion || itemID == ItemPoppy || itemID == ItemWitherRose ||
		itemID == ItemTorchflower || itemID == ItemClosedEyeblossom || itemID == ItemOpenEyeblossom
}

func dyeBundleItemID(dyeID int32) int32 {
	switch dyeID {
	case ItemWhiteDye:
		return ItemWhiteBundle
	case ItemOrangeDye:
		return ItemOrangeBundle
	case ItemMagentaDye:
		return ItemMagentaBundle
	case ItemLightBlueDye:
		return ItemLightBlueBundle
	case ItemYellowDye:
		return ItemYellowBundle
	case ItemLimeDye:
		return ItemLimeBundle
	case ItemPinkDye:
		return ItemPinkBundle
	case ItemGrayDye:
		return ItemGrayBundle
	case ItemLightGrayDye:
		return ItemLightGrayBundle
	case ItemCyanDye:
		return ItemCyanBundle
	case ItemPurpleDye:
		return ItemPurpleBundle
	case ItemBlueDye:
		return ItemBlueBundle
	case ItemBrownDye:
		return ItemBrownBundle
	case ItemGreenDye:
		return ItemGreenBundle
	case ItemRedDye:
		return ItemRedBundle
	case ItemBlackDye:
		return ItemBlackBundle
	default:
		return 0
	}
}

// MatchCraftingWithRemainders returns the matching output and one container
// remainder item per occupied input slot, in grid order.
func (cm *CraftingManager) MatchCraftingWithRemainders(grid []int32, gridSize int) (ItemStack, []int32, bool) {
	if cm == nil || (gridSize != 2 && gridSize != 3) || len(grid) != gridSize*gridSize {
		return ItemStack{}, nil, false
	}
	match := func(recipe Recipe) bool {
		if recipe.Shapeless {
			return matchShapeless(grid, recipe.Pattern)
		}
		if recipe.Width > gridSize || recipe.Height > gridSize {
			return false
		}
		maxOX, maxOY := gridSize-recipe.Width, gridSize-recipe.Height
		for ox := 0; ox <= maxOX; ox++ {
			for oy := 0; oy <= maxOY; oy++ {
				if matchAtOffset(grid, gridSize, recipe, ox, oy, false) || matchAtOffset(grid, gridSize, recipe, ox, oy, true) {
					return true
				}
			}
		}
		return false
	}
	for _, recipe := range cm.Recipes {
		if !match(recipe) {
			continue
		}
		remainders := make([]int32, len(grid))
		for i, itemID := range grid {
			remainders[i] = recipe.RemainderItems[itemID]
		}
		return recipe.Output, remainders, true
	}
	return ItemStack{}, nil, false
}

func matchShapeless(grid, inputs []int32) bool {
	remaining := make(map[int32]int, len(inputs))
	for _, input := range inputs {
		if input != ItemAir {
			remaining[input]++
		}
	}
	for _, item := range grid {
		if item == ItemAir {
			continue
		}
		if remaining[item] == 0 {
			return false
		}
		remaining[item]--
	}
	for _, count := range remaining {
		if count != 0 {
			return false
		}
	}
	return len(remaining) != 0
}

func matchAtOffset(grid []int32, gridSize int, r Recipe, ox, oy int, mirrored bool) bool {
	for gy := 0; gy < gridSize; gy++ {
		for gx := 0; gx < gridSize; gx++ {
			expectedItem := ItemAir
			patternIndex := -1
			rx := gx - ox
			ry := gy - oy

			if rx >= 0 && rx < r.Width && ry >= 0 && ry < r.Height {
				if mirrored {
					rx = r.Width - 1 - rx
				}
				patternIndex = ry*r.Width + rx
				expectedItem = r.Pattern[patternIndex]
			}

			gridItem := grid[gy*gridSize+gx]
			if !recipeIngredientMatches(r, patternIndex, gridItem, expectedItem) {
				return false
			}
		}
	}
	return true
}

func recipeIngredientMatches(recipe Recipe, patternIndex int, itemID, expected int32) bool {
	if alternatives, ok := recipe.IngredientAlternatives[patternIndex]; ok {
		for _, candidate := range alternatives {
			if itemID == candidate {
				return true
			}
		}
		return false
	}
	return itemID == expected
}
