package inventory

import "strings"

// ExtendedBlockDefinition provides namespaced identity for recently added
// vanilla blocks while the rest of the game is migrated off legacy numeric IDs.
// RuntimeID is an internal save/protocol value and is not a Mojang registry ID.
type ExtendedBlockDefinition struct {
	RuntimeID            int32
	Name                 string
	TextureTop           string
	TextureBottom        string
	TextureSide          string
	TextureItem          string
	Category             CreativeCategory
	DropsOnlyWithShears  bool
	Hardness             float64
	HarvestTool          ToolType
	RequiresHarvestTool  bool
	RequiredHarvestLevel int
	DropRuntimeID        int32
	DropsNothing         bool
	DropCountMin         int
	DropCountMax         int
	StrippedVariantID    int32
}

var modernOreDropRanges = map[string][2]int{
	"minecraft:copper_ore":             {2, 5},
	"minecraft:deepslate_copper_ore":   {2, 5},
	"minecraft:deepslate_lapis_ore":    {4, 9},
	"minecraft:deepslate_redstone_ore": {4, 5},
}

var extendedBlockDefinitions = buildExtendedBlockDefinitions()

const (
	ItemStonecutter            int32 = 14500
	ItemCartographyTable       int32 = 14501
	ItemFletchingTable         int32 = 14502
	ItemSmithingTable          int32 = 14503
	ItemSmoker                 int32 = 14504
	ItemBlastFurnace           int32 = 14505
	ItemComposter              int32 = 14506
	ItemEnchantingTable        int32 = 14509
	ItemBrewingStand           int32 = 14510
	ItemLectern                int32 = 14511
	ItemBarrel                 int32 = 17200
	ItemBell                   int32 = 17600
	ItemDecoratedPot           int32 = 17632
	ItemShulkerBox             int32 = 17400
	FirstDyedShulkerBox        int32 = 17401
	LastDyedShulkerBox         int32 = FirstDyedShulkerBox + 15
	FirstCopperBulbItem        int32 = 17420
	LastCopperBulbItem         int32 = FirstCopperBulbItem + 3
	ItemChiseledBookshelf      int32 = 17440
	FirstWoodShelfItem         int32 = 17450
	LastWoodShelfItem          int32 = FirstWoodShelfItem + 12
	CopperBulbStateBase        int32 = 54500
	ChiseledBookshelfStateBase int32 = 54600

	FirstCushionBlock         int32 = 16200
	LastCushionBlock          int32 = FirstCushionBlock + 15
	FirstSmallFlower          int32 = 16300
	LastSmallFlower           int32 = FirstSmallFlower + 9
	ItemBrownMushroom         int32 = 16330
	ItemRedMushroom           int32 = 16331
	ItemCrimsonFungus         int32 = 16332
	ItemWarpedFungus          int32 = 16333
	ItemCrimsonRoots          int32 = 16334
	ItemWarpedRoots           int32 = 16335
	ItemNetherSprouts         int32 = 16336
	ItemDandelion             int32 = 16321
	ItemPoppy                 int32 = 16322
	ItemWitherRose            int32 = 16323
	ItemTorchflower           int32 = 16324
	ItemClosedEyeblossom      int32 = 16325
	ItemOpenEyeblossom        int32 = 16326
	ItemSporeBlossom          int32 = 16342
	ItemPitcherPlant          int32 = 16347
	ItemCarvedPumpkin         int32 = 16504
	ItemMushroomStem          int32 = 16505
	ItemBrownMushroomBlock    int32 = 16506
	ItemRedMushroomBlock      int32 = 16507
	ItemMangroveRoots         int32 = 16508
	ItemHangingRoots          int32 = 16509
	ItemFireflyBush           int32 = 16510
	ItemSeagrass              int32 = 16511
	ItemHoneyBlock            int32 = 16512
	ItemBuddingAmethyst       int32 = 16540
	ItemSuspiciousSand        int32 = 16545
	ItemSuspiciousGravel      int32 = 16546
	ItemSoulTorch             int32 = 16513
	ItemCopperTorch           int32 = 16514
	ItemLantern               int32 = 16517
	ItemSoulLantern           int32 = 16518
	ItemCopperLantern         int32 = 16519
	ItemCopperChain           int32 = 16520
	ItemEndRod                int32 = 16521
	ItemGlowLichen            int32 = 16522
	ItemSculkVein             int32 = 16550
	ItemSculk                 int32 = 16551
	ItemSculkCatalyst         int32 = 16552
	ItemSculkShrieker         int32 = 16553
	ItemSculkSensor           int32 = 16554
	ItemCalibratedSculkSensor int32 = 16555
	ItemChiseledSoulshale     int32 = 16603
	ItemPackedIceBricks       int32 = 16604
	ItemSnowBricks            int32 = 16605
	ItemPolishedCalcite       int32 = 16606
	ItemPolishedCalciteBricks int32 = 16607
	ItemFrogspawn             int32 = 16619
	ItemSnifferEgg            int32 = 16620
	ItemDriedGhast            int32 = 16621
	ItemFlowerPot             int32 = 16622
	ItemSnowLayer             int32 = 16523
	ItemVines                 int32 = 16524
	ItemWeepingVines          int32 = 16528
	ItemTwistingVines         int32 = 16529
	ItemBamboo                int32 = 16525
	ItemPointedDripstone      int32 = 16526
	ItemKelp                  int32 = 16527
	SporeBlossomStemTextureID int32 = 54120
	ItemPinkPetals            int32 = 16343
	PinkPetalsStemTextureID   int32 = 54130
	ItemWildflowers           int32 = 16344
	WildflowersStemTextureID  int32 = 54140
	ItemLeafLitter            int32 = 16345
	ItemPaleHangingMoss       int32 = 16346
	FirstLiveCoralPlant       int32 = 16350
	FirstDeadCoralPlant       int32 = FirstLiveCoralPlant + 5
	FirstLiveCoralFan         int32 = FirstDeadCoralPlant + 5
	FirstDeadCoralFan         int32 = FirstLiveCoralFan + 5
	FirstTallFlower           int32 = LastSmallFlower + 1
	LastTallFlower            int32 = FirstTallFlower + 3
	TallFlowerStateBase       int32 = 52000
	ItemTallGrass             int32 = 16340
	ItemLargeFern             int32 = 16341
	FirstCarpetBlock          int32 = 19600
	LastCarpetBlock           int32 = FirstCarpetBlock + 15
	FirstCandleItem           int32 = 17133
	LastCandleItem            int32 = FirstCandleItem + 16
	CandleStateBase           int32 = 40000
	FirstAdditionalLeaves     int32 = 10400
	FirstAdditionalSapling    int32 = 10410
	FirstConcretePowder       int32 = 10420
)

const BambooSmallLeavesTextureID int32 = 54150
const BambooLargeLeavesTextureID int32 = 54151
const WeepingVinesPlantTextureID int32 = 54160
const TwistingVinesPlantTextureID int32 = 54161

var cushionColors = [...]struct {
	name, display string
}{
	{"white", "\u767d\u8272"}, {"orange", "\u6a59\u8272"}, {"magenta", "\u54c1\u7ea2\u8272"}, {"light_blue", "\u6d45\u84dd\u8272"},
	{"yellow", "\u9ec4\u8272"}, {"lime", "\u9ec4\u7eff\u8272"}, {"pink", "\u7c89\u8272"}, {"gray", "\u7070\u8272"},
	{"light_gray", "\u6d45\u7070\u8272"}, {"cyan", "\u9752\u8272"}, {"purple", "\u7d2b\u8272"}, {"blue", "\u84dd\u8272"},
	{"brown", "\u68d5\u8272"}, {"green", "\u7eff\u8272"}, {"red", "\u7ea2\u8272"}, {"black", "\u9ed1\u8272"},
}

func IsCushionBlock(runtimeID int32) bool {
	return runtimeID >= FirstCushionBlock && runtimeID <= LastCushionBlock
}

func CushionItemID(colorIndex int) (int32, bool) {
	if colorIndex < 0 || colorIndex >= len(cushionColors) {
		return 0, false
	}
	return FirstCushionBlock + int32(colorIndex), true
}

func buildExtendedBlockDefinitions() []ExtendedBlockDefinition {
	definitions := []ExtendedBlockDefinition{
		daylightDetectorBlockDefinition(),
		loomBlockDefinition(),
		grindstoneBlockDefinition(),
	}
	definitions = append(definitions, anvilDefinitions()...)
	definitions = append(definitions, ExtendedBlockDefinition{RuntimeID: ItemCauldron, Name: "minecraft:cauldron", TextureTop: "cauldron_top", TextureBottom: "cauldron_bottom", TextureSide: "cauldron_side", TextureItem: "cauldron_side", Category: CreativeFunctional, Hardness: 2, HarvestTool: ToolPickaxe, DropRuntimeID: ItemCauldron})
	definitions = append(definitions, []ExtendedBlockDefinition{
		{RuntimeID: ItemBarrel, Name: "minecraft:barrel", TextureTop: "barrel_top", TextureBottom: "barrel_bottom", TextureSide: "barrel_side", TextureItem: "barrel_side", Category: CreativeFunctional, Hardness: 2.5, HarvestTool: ToolAxe, DropRuntimeID: ItemBarrel},
		{RuntimeID: ItemBell, Name: "minecraft:bell", TextureTop: "bell_top", TextureBottom: "bell_bottom", TextureSide: "bell_side", TextureItem: "bell", Category: CreativeFunctional, Hardness: 5, HarvestTool: ToolPickaxe, DropRuntimeID: ItemBell},
		{RuntimeID: ItemDecoratedPot, Name: "minecraft:decorated_pot", TextureTop: "decorated_pot_base", TextureBottom: "decorated_pot_base", TextureSide: "decorated_pot_side", TextureItem: "decorated_pot", Category: CreativeFunctional, Hardness: 0, DropRuntimeID: ItemDecoratedPot},
		{RuntimeID: ItemChiseledBookshelf, Name: "minecraft:chiseled_bookshelf", TextureTop: "chiseled_bookshelf_top", TextureBottom: "chiseled_bookshelf_side", TextureSide: "chiseled_bookshelf_side", TextureItem: "chiseled_bookshelf_empty", Category: CreativeFunctional, Hardness: 2.5, HarvestTool: ToolAxe, DropRuntimeID: ItemChiseledBookshelf},
		{RuntimeID: ItemFlowerPot, Name: "minecraft:flower_pot", TextureTop: "flower_pot", TextureBottom: "flower_pot", TextureSide: "flower_pot", TextureItem: "flower_pot", Category: CreativeFunctional, Hardness: 0, DropRuntimeID: ItemFlowerPot},
		{RuntimeID: ItemShulkerBox, Name: "minecraft:shulker_box", TextureTop: "shulker_box", TextureBottom: "shulker_box", TextureSide: "shulker_box", TextureItem: "shulker_box", Category: CreativeFunctional, Hardness: 2, HarvestTool: ToolPickaxe, DropRuntimeID: ItemShulkerBox},
		baseExtendedBlock(10000, "minecraft:cinnabar", "cinnabar", "cinnabar", "cinnabar", CreativeBlocks),
		baseExtendedBlock(10001, "minecraft:polished_cinnabar", "polished_cinnabar", "polished_cinnabar", "polished_cinnabar", CreativeBlocks),
		baseExtendedBlock(10002, "minecraft:chiseled_cinnabar", "chiseled_cinnabar", "chiseled_cinnabar", "chiseled_cinnabar", CreativeBlocks),
		baseExtendedBlock(10003, "minecraft:cinnabar_bricks", "cinnabar_bricks", "cinnabar_bricks", "cinnabar_bricks", CreativeBlocks),
		baseExtendedBlock(10004, "minecraft:sulfur", "sulfur", "sulfur", "sulfur", CreativeBlocks),
		baseExtendedBlock(10005, "minecraft:polished_sulfur", "polished_sulfur", "polished_sulfur", "polished_sulfur", CreativeBlocks),
		baseExtendedBlock(10006, "minecraft:chiseled_sulfur", "chiseled_sulfur", "chiseled_sulfur", "chiseled_sulfur", CreativeBlocks),
		baseExtendedBlock(10007, "minecraft:sulfur_bricks", "sulfur_bricks", "sulfur_bricks", "sulfur_bricks", CreativeBlocks),
		baseExtendedBlock(10008, "minecraft:potent_sulfur", "potent_sulfur", "potent_sulfur", "potent_sulfur", CreativeBlocks),
		baseExtendedBlock(10009, "minecraft:poplar_planks", "poplar_planks", "poplar_planks", "poplar_planks", CreativeBlocks),
		{RuntimeID: 10010, Name: "minecraft:poplar_log", TextureTop: "poplar_log_top", TextureBottom: "poplar_log_top", TextureSide: "poplar_log", Category: CreativeBlocks, Hardness: 2, HarvestTool: ToolAxe, StrippedVariantID: 10011},
		baseExtendedBlock(10011, "minecraft:stripped_poplar_log", "stripped_poplar_log_top", "stripped_poplar_log_top", "stripped_poplar_log", CreativeBlocks),
		{RuntimeID: 10101, Name: "minecraft:poplar_wood", TextureTop: "poplar_log", TextureBottom: "poplar_log", TextureSide: "poplar_log", Category: CreativeBlocks, Hardness: 2, HarvestTool: ToolAxe, StrippedVariantID: 10102},
		{RuntimeID: 10102, Name: "minecraft:stripped_poplar_wood", TextureTop: "stripped_poplar_log", TextureBottom: "stripped_poplar_log", TextureSide: "stripped_poplar_log", Category: CreativeBlocks, Hardness: 2, HarvestTool: ToolAxe},
		baseExtendedBlock(10060, "minecraft:red_poplar_leaves", "red_poplar_leaves", "red_poplar_leaves", "red_poplar_leaves", CreativeNatural),
		baseExtendedBlock(10061, "minecraft:orange_poplar_leaves", "orange_poplar_leaves", "orange_poplar_leaves", "orange_poplar_leaves", CreativeNatural),
		baseExtendedBlock(10062, "minecraft:yellow_poplar_leaves", "yellow_poplar_leaves", "yellow_poplar_leaves", "yellow_poplar_leaves", CreativeNatural),
		baseExtendedBlock(10063, "minecraft:poplar_sapling", "poplar_sapling", "poplar_sapling", "poplar_sapling", CreativeNatural),
		{RuntimeID: 10100, Name: "minecraft:red_shrub", TextureTop: "red_shrub", TextureBottom: "red_shrub", TextureSide: "red_shrub", Category: CreativeNatural, Hardness: 0.1, DropRuntimeID: 10100},
	}...)
	extendedBlockDisplayNames["minecraft:barrel"] = "木桶"
	extendedBlockDisplayNames["minecraft:bell"] = "铃铛"
	extendedBlockDisplayNames["minecraft:decorated_pot"] = "饰纹陶罐"
	extendedBlockDisplayNames["minecraft:grindstone"] = "砂轮"
	extendedBlockDisplayNames["minecraft:anvil"] = "铁砧"
	extendedBlockDisplayNames["minecraft:chipped_anvil"] = "开裂的铁砧"
	extendedBlockDisplayNames["minecraft:damaged_anvil"] = "损坏的铁砧"
	extendedBlockDisplayNames["minecraft:cauldron"] = "炼药锅"
	extendedBlockDisplayNames["minecraft:chiseled_bookshelf"] = "雕纹书架"
	extendedBlockDisplayNames["minecraft:flower_pot"] = "花盆"
	extendedBlockDisplayNames["minecraft:shulker_box"] = "潜影盒"
	for colorIndex, color := range cushionColors {
		name := "minecraft:" + color.name + "_shulker_box"
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: FirstDyedShulkerBox + int32(colorIndex), Name: name,
			TextureTop: color.name + "_shulker_box", TextureBottom: color.name + "_shulker_box",
			TextureSide: color.name + "_shulker_box", TextureItem: color.name + "_shulker_box",
			Category: CreativeFunctional, Hardness: 2, HarvestTool: ToolPickaxe,
			DropRuntimeID: FirstDyedShulkerBox + int32(colorIndex),
		})
		extendedBlockDisplayNames[name] = color.display + "潜影盒"
	}
	definitions = append(definitions, copperBulbDefinitions()...)
	definitions = append(definitions, woodShelfBlockDefinitions()...)
	definitions = append(definitions, modernFullCubeDefinitions()...)
	definitions = append(definitions, infestedBlockDefinitions()...)
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: ItemChiseledSoulshale, Name: "minecraft:chiseled_soulshale",
		TextureTop: "chiseled_soulshale", TextureBottom: "chiseled_soulshale",
		TextureSide: "chiseled_soulshale", TextureItem: "chiseled_soulshale",
		Category: CreativeBlocks, Hardness: 1.5, HarvestTool: ToolPickaxe,
		RequiresHarvestTool: true, DropRuntimeID: ItemChiseledSoulshale,
	})
	extendedBlockDisplayNames["minecraft:chiseled_soulshale"] = "雕纹灵魂页岩"
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: ItemIceCrystal, Name: "minecraft:ice_crystal",
		TextureTop: "ice_crystal", TextureBottom: "ice_crystal", TextureSide: "ice_crystal", TextureItem: "ice_crystal",
		Category: CreativeNatural, Hardness: 0.2, DropRuntimeID: ItemIceCrystal,
	})
	extendedBlockDisplayNames["minecraft:ice_crystal"] = "冰晶"
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: ItemIcicle, Name: "minecraft:icicle",
		TextureTop: "icicle_tip", TextureBottom: "icicle_base", TextureSide: "icicle_middle", TextureItem: "icicle",
		Category: CreativeNatural, Hardness: 0.5, DropRuntimeID: ItemIcicle,
	})
	extendedBlockDisplayNames["minecraft:icicle"] = "冰锥"
	definitions = append(definitions,
		ExtendedBlockDefinition{RuntimeID: ItemChorusPlant, Name: "minecraft:chorus_plant", TextureTop: "chorus_plant", TextureBottom: "chorus_plant", TextureSide: "chorus_plant", TextureItem: "chorus_plant", Category: CreativeNatural, Hardness: 0.4, DropRuntimeID: ItemChorusFruit, DropCountMax: 1},
		ExtendedBlockDefinition{RuntimeID: ItemChorusFlower, Name: "minecraft:chorus_flower", TextureTop: "chorus_flower", TextureBottom: "chorus_flower", TextureSide: "chorus_flower", TextureItem: "chorus_flower", Category: CreativeNatural, Hardness: 0.4, DropRuntimeID: ItemChorusFlower},
	)
	extendedBlockDisplayNames["minecraft:chorus_plant"] = "紫颂植物"
	extendedBlockDisplayNames["minecraft:chorus_flower"] = "紫颂花"
	for _, block := range []struct {
		id       int32
		name     string
		display  string
		hardness float64
	}{
		{ItemPackedIceBricks, "packed_ice_bricks", "浮冰砖", 0.5},
		{ItemSnowBricks, "snow_bricks", "雪砖", 0.2},
		{ItemPolishedCalcite, "polished_calcite", "磨制方解石", 0.75},
		{ItemPolishedCalciteBricks, "polished_calcite_bricks", "磨制方解石砖", 0.75},
	} {
		texture := block.name
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: block.id, Name: "minecraft:" + block.name,
			TextureTop: texture, TextureBottom: texture, TextureSide: texture, TextureItem: texture,
			Category: CreativeBlocks, Hardness: block.hardness, HarvestTool: ToolPickaxe,
			RequiresHarvestTool: true, DropRuntimeID: block.id,
		})
		extendedBlockDisplayNames["minecraft:"+block.name] = block.display
	}
	definitions = append(definitions, strawBedBlockDefinition())
	definitions = append(definitions, coloredBedBlockDefinitions()...)
	definitions = append(definitions, woodCubeDefinitions()...)
	definitions = append(definitions, coloredBlockDefinitions()...)
	definitions = append(definitions, coloredConcretePowderDefinitions()...)
	definitions = append(definitions, stainedGlassBlockDefinitions()...)
	definitions = append(definitions, glassPaneBlockDefinitions()...)
	definitions = append(definitions, candleBlockDefinitions()...)
	definitions = append(definitions, glazedTerracottaDefinitions()...)
	definitions = append(definitions, carpetBlockDefinitions()...)
	definitions = append(definitions, additionalFullCubeDefinitions()...)
	definitions = append(definitions, additionalCommonCubeDefinitions()...)
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: ItemBuddingAmethyst, Name: "minecraft:budding_amethyst",
		TextureTop: "budding_amethyst", TextureBottom: "budding_amethyst", TextureSide: "budding_amethyst", TextureItem: "budding_amethyst",
		Category: CreativeNatural, Hardness: 1.5, HarvestTool: ToolPickaxe, RequiresHarvestTool: true, DropsNothing: true,
	})
	extendedBlockDisplayNames["minecraft:budding_amethyst"] = "紫水晶母岩"
	amethystBudDefinitions := [...]struct {
		id, drop               int32
		name, display, texture string
		minDrop, maxDrop       int
	}{
		{ItemSmallAmethystBud, 0, "small_amethyst_bud", "小型紫水晶芽", "small_amethyst_bud", 0, 0},
		{ItemMediumAmethystBud, 0, "medium_amethyst_bud", "中型紫水晶芽", "medium_amethyst_bud", 0, 0},
		{ItemLargeAmethystBud, 0, "large_amethyst_bud", "大型紫水晶芽", "large_amethyst_bud", 0, 0},
		{ItemAmethystCluster, ItemAmethystShard, "amethyst_cluster", "紫水晶簇", "amethyst_cluster", 4, 4},
	}
	for _, bud := range amethystBudDefinitions {
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: bud.id, Name: "minecraft:" + bud.name,
			TextureTop: bud.texture, TextureBottom: bud.texture, TextureSide: bud.texture, TextureItem: bud.texture,
			Category: CreativeNatural, Hardness: 1.5, HarvestTool: ToolPickaxe, RequiresHarvestTool: true,
			DropRuntimeID: bud.drop, DropCountMin: bud.minDrop, DropCountMax: bud.maxDrop,
			DropsNothing: bud.drop == 0,
		})
		extendedBlockDisplayNames["minecraft:"+bud.name] = bud.display
	}
	definitions = append(definitions, functionalWorkstationDefinitions()...)
	definitions = append(definitions, composterBlockDefinition())
	if campfire, ok := CampfireBlockDefinition(ItemCampfire); ok {
		definitions = append(definitions, campfire)
	}
	if campfire, ok := CampfireBlockDefinition(ItemSoulCampfire); ok {
		definitions = append(definitions, campfire)
	}
	definitions = append(definitions, additionalSpecialCubeDefinitions()...)
	definitions = append(definitions,
		ExtendedBlockDefinition{
			RuntimeID: ItemTrialSpawner, Name: "minecraft:trial_spawner",
			TextureTop: "trial_spawner_top_inactive", TextureBottom: "trial_spawner_bottom",
			TextureSide: "trial_spawner_side_inactive", TextureItem: "trial_spawner_side_inactive",
			Category: CreativeSpawnEggs, Hardness: 3.5, HarvestTool: ToolPickaxe,
			RequiresHarvestTool: true, DropsNothing: true,
		},
		ExtendedBlockDefinition{
			RuntimeID: ItemCreakingHeart, Name: "minecraft:creaking_heart",
			TextureTop: "creaking_heart_top_dormant", TextureBottom: "creaking_heart_top_dormant",
			TextureSide: "creaking_heart_dormant", TextureItem: "creaking_heart",
			Category: CreativeSpawnEggs, Hardness: 10, HarvestTool: ToolAxe,
			RequiresHarvestTool: true, DropsNothing: true,
		},
	)
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: 14224, Name: "minecraft:tinted_glass",
		TextureTop: "tinted_glass", TextureBottom: "tinted_glass", TextureSide: "tinted_glass",
		Category: CreativeDecoration, Hardness: 0.3, DropsNothing: true,
	})
	extendedBlockDisplayNames["minecraft:tinted_glass"] = "遮光玻璃"
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: ItemBlueIce, Name: "minecraft:blue_ice",
		TextureTop: "blue_ice", TextureBottom: "blue_ice", TextureSide: "blue_ice", TextureItem: "blue_ice",
		Category: CreativeNatural, Hardness: 2.8, HarvestTool: ToolPickaxe,
		RequiresHarvestTool: true, DropRuntimeID: ItemBlueIce,
	})
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: ItemCake, Name: "minecraft:cake",
		TextureTop: "cake_top", TextureBottom: "cake_bottom", TextureSide: "cake_side", TextureItem: "cake",
		Category: CreativeFood, Hardness: 0.5, DropsNothing: true,
	})
	extendedBlockDisplayNames["minecraft:cake"] = "蛋糕"
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: ItemBrittleIce, Name: "minecraft:brittle_ice",
		TextureTop: "brittle_ice_0", TextureBottom: "brittle_ice_0", TextureSide: "brittle_ice_0", TextureItem: "brittle_ice_0",
		// The default drop is suppressed; stack-aware mining explicitly restores
		// the block item when the held tool has Silk Touch.
		Category: CreativeNatural, Hardness: 0.5, DropsNothing: true,
	})
	definitions = append(definitions,
		ExtendedBlockDefinition{RuntimeID: ItemSoulTorch, Name: "minecraft:soul_torch", TextureTop: "soul_torch", TextureBottom: "soul_torch", TextureSide: "soul_torch", TextureItem: "soul_torch", Category: CreativeFunctional, Hardness: 0, DropRuntimeID: ItemSoulTorch},
		ExtendedBlockDefinition{RuntimeID: ItemCopperTorch, Name: "minecraft:copper_torch", TextureTop: "copper_torch", TextureBottom: "copper_torch", TextureSide: "copper_torch", TextureItem: "copper_torch", Category: CreativeFunctional, Hardness: 0, DropRuntimeID: ItemCopperTorch},
		ExtendedBlockDefinition{RuntimeID: ItemLantern, Name: "minecraft:lantern", TextureTop: "lantern", TextureBottom: "lantern", TextureSide: "lantern", TextureItem: "lantern", Category: CreativeFunctional, Hardness: 3.5, HarvestTool: ToolPickaxe, DropRuntimeID: ItemLantern},
		ExtendedBlockDefinition{RuntimeID: ItemSoulLantern, Name: "minecraft:soul_lantern", TextureTop: "soul_lantern", TextureBottom: "soul_lantern", TextureSide: "soul_lantern", TextureItem: "soul_lantern", Category: CreativeFunctional, Hardness: 3.5, HarvestTool: ToolPickaxe, DropRuntimeID: ItemSoulLantern},
		ExtendedBlockDefinition{RuntimeID: ItemCopperLantern, Name: "minecraft:copper_lantern", TextureTop: "copper_lantern", TextureBottom: "copper_lantern", TextureSide: "copper_lantern", TextureItem: "copper_lantern", Category: CreativeFunctional, Hardness: 3.5, HarvestTool: ToolPickaxe, DropRuntimeID: ItemCopperLantern},
	)
	extendedBlockDisplayNames["minecraft:soul_torch"] = "灵魂火把"
	extendedBlockDisplayNames["minecraft:copper_torch"] = "铜火把"
	extendedBlockDisplayNames["minecraft:lantern"] = "灯笼"
	extendedBlockDisplayNames["minecraft:soul_lantern"] = "灵魂灯笼"
	extendedBlockDisplayNames["minecraft:copper_lantern"] = "铜灯笼"
	extendedBlockDisplayNames["minecraft:blue_ice"] = "蓝冰"
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: ItemDirtPath, Name: "minecraft:dirt_path",
		TextureTop: "dirt_path_top", TextureBottom: "dirt", TextureSide: "dirt_path_side", TextureItem: "dirt_path_top",
		Category: CreativeNatural, Hardness: 0.65, HarvestTool: ToolShovel, DropRuntimeID: ItemDirt,
	})
	extendedBlockDisplayNames["minecraft:dirt_path"] = "泥土径"
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: ItemSeaPickle, Name: "minecraft:sea_pickle",
		TextureTop: "sea_pickle", TextureBottom: "sea_pickle", TextureSide: "sea_pickle", TextureItem: "sea_pickle",
		Category: CreativeNatural, Hardness: 0, DropRuntimeID: ItemSeaPickle,
	})
	extendedBlockDisplayNames["minecraft:sea_pickle"] = "海泡菜"
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: ItemTurtleEgg, Name: "minecraft:turtle_egg",
		TextureTop: "turtle_egg", TextureBottom: "turtle_egg", TextureSide: "turtle_egg", TextureItem: "turtle_egg",
		Category: CreativeNatural, Hardness: 0.5, DropsNothing: true,
	})
	extendedBlockDisplayNames["minecraft:turtle_egg"] = "海龟蛋"
	definitions = append(definitions,
		ExtendedBlockDefinition{
			RuntimeID: ItemFrogspawn, Name: "minecraft:frogspawn",
			TextureTop: "frogspawn", TextureBottom: "frogspawn", TextureSide: "frogspawn", TextureItem: "frogspawn",
			Category: CreativeNatural, Hardness: 0, DropsNothing: true,
		},
		ExtendedBlockDefinition{
			RuntimeID: ItemSnifferEgg, Name: "minecraft:sniffer_egg",
			TextureTop: "sniffer_egg_not_cracked_top", TextureBottom: "sniffer_egg_not_cracked_bottom",
			TextureSide: "sniffer_egg_not_cracked_north", TextureItem: "sniffer_egg",
			Category: CreativeNatural, Hardness: 0.5, DropsNothing: true,
		},
		ExtendedBlockDefinition{
			RuntimeID: ItemDriedGhast, Name: "minecraft:dried_ghast",
			TextureTop: "dried_ghast_hydration_0_top", TextureBottom: "dried_ghast_hydration_0_bottom",
			TextureSide: "dried_ghast_hydration_0_north", TextureItem: "dried_ghast_hydration_0_north",
			Category: CreativeNatural, Hardness: 0.2, DropRuntimeID: ItemDriedGhast,
		},
	)
	extendedBlockDisplayNames["minecraft:frogspawn"] = "蛙卵"
	extendedBlockDisplayNames["minecraft:sniffer_egg"] = "嗅探兽蛋"
	extendedBlockDisplayNames["minecraft:dried_ghast"] = "干恶魂"
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: ItemSuspiciousSand, Name: "minecraft:suspicious_sand",
		TextureTop: "suspicious_sand_0", TextureBottom: "sandstone_bottom", TextureSide: "suspicious_sand_0", TextureItem: "suspicious_sand_0",
		Category: CreativeFunctional, Hardness: 0.25, HarvestTool: ToolShovel, DropRuntimeID: 12,
	})
	extendedBlockDisplayNames["minecraft:suspicious_sand"] = "可疑的沙子"
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: ItemSuspiciousGravel, Name: "minecraft:suspicious_gravel",
		TextureTop: "suspicious_gravel_0", TextureBottom: "gravel", TextureSide: "suspicious_gravel_0", TextureItem: "suspicious_gravel_0",
		Category: CreativeFunctional, Hardness: 0.25, HarvestTool: ToolShovel, DropRuntimeID: 13,
	})
	extendedBlockDisplayNames["minecraft:suspicious_gravel"] = "可疑的沙砾"
	definitions = append(definitions, woodSlabBlockDefinitions()...)
	definitions = append(definitions, colorSlabBlockDefinitions()...)
	definitions = append(definitions, colorStairBlockDefinitions()...)
	definitions = append(definitions, woodStairBlockDefinitions()...)
	definitions = append(definitions, masonrySlabBlockDefinitions()...)
	definitions = append(definitions, masonryStairBlockDefinitions()...)
	definitions = append(definitions, woodFenceBlockDefinitions()...)
	definitions = append(definitions, netherBrickFenceBlockDefinition())
	definitions = append(definitions, woodFenceGateBlockDefinitions()...)
	definitions = append(definitions, woodDoorBlockDefinitions()...)
	definitions = append(definitions, woodTrapdoorBlockDefinitions()...)
	definitions = append(definitions, ironTrapdoorDefinition())
	definitions = append(definitions, ironChainDefinition())
	definitions = append(definitions, copperChainDefinition())
	definitions = append(definitions, ExtendedBlockDefinition{RuntimeID: ItemEndRod, Name: "minecraft:end_rod", TextureTop: "end_rod", TextureBottom: "end_rod", TextureSide: "end_rod", TextureItem: "end_rod", Category: CreativeFunctional, Hardness: 0, DropRuntimeID: ItemEndRod})
	extendedBlockDisplayNames["minecraft:end_rod"] = "末地烛"
	definitions = append(definitions, ExtendedBlockDefinition{RuntimeID: ItemLightningRod, Name: "minecraft:lightning_rod", TextureTop: "lightning_rod", TextureBottom: "lightning_rod", TextureSide: "lightning_rod", TextureItem: "lightning_rod", Category: CreativeFunctional, Hardness: 3, HarvestTool: ToolPickaxe, RequiresHarvestTool: true, DropRuntimeID: ItemLightningRod})
	extendedBlockDisplayNames["minecraft:lightning_rod"] = "避雷针"
	definitions = append(definitions, ExtendedBlockDefinition{RuntimeID: ItemGlowLichen, Name: "minecraft:glow_lichen", TextureTop: "glow_lichen", TextureBottom: "glow_lichen", TextureSide: "glow_lichen", TextureItem: "glow_lichen", Category: CreativeNatural, Hardness: 0.2, DropsNothing: true, DropsOnlyWithShears: true})
	extendedBlockDisplayNames["minecraft:glow_lichen"] = "发光地衣"
	definitions = append(definitions, ExtendedBlockDefinition{RuntimeID: ItemSculkVein, Name: "minecraft:sculk_vein", TextureTop: "sculk_vein", TextureBottom: "sculk_vein", TextureSide: "sculk_vein", TextureItem: "sculk_vein", Category: CreativeNatural, Hardness: 0.2, DropsNothing: true})
	extendedBlockDisplayNames["minecraft:sculk_vein"] = "幽匿脉络"
	definitions = append(definitions, ExtendedBlockDefinition{RuntimeID: ItemSculk, Name: "minecraft:sculk", TextureTop: "sculk", TextureBottom: "sculk", TextureSide: "sculk", TextureItem: "sculk", Category: CreativeNatural, Hardness: 0.6, HarvestTool: ToolHoe, DropsNothing: true})
	extendedBlockDisplayNames["minecraft:sculk"] = "幽匿块"
	definitions = append(definitions,
		ExtendedBlockDefinition{RuntimeID: ItemSculkCatalyst, Name: "minecraft:sculk_catalyst", TextureTop: "sculk_catalyst_top", TextureBottom: "sculk_catalyst_bottom", TextureSide: "sculk_catalyst_side", TextureItem: "sculk_catalyst_top", Category: CreativeNatural, Hardness: 3, HarvestTool: ToolHoe, DropsNothing: true},
		ExtendedBlockDefinition{RuntimeID: ItemSculkShrieker, Name: "minecraft:sculk_shrieker", TextureTop: "sculk_shrieker_top", TextureBottom: "sculk_shrieker_bottom", TextureSide: "sculk_shrieker_side", TextureItem: "sculk_shrieker_top", Category: CreativeNatural, Hardness: 3, HarvestTool: ToolHoe, DropsNothing: true},
		ExtendedBlockDefinition{RuntimeID: ItemSculkSensor, Name: "minecraft:sculk_sensor", TextureTop: "sculk_sensor_top", TextureBottom: "sculk_sensor_bottom", TextureSide: "sculk_sensor_side", TextureItem: "sculk_sensor_top", Category: CreativeNatural, Hardness: 1.5, HarvestTool: ToolHoe, DropsNothing: true},
		ExtendedBlockDefinition{RuntimeID: ItemCalibratedSculkSensor, Name: "minecraft:calibrated_sculk_sensor", TextureTop: "calibrated_sculk_sensor_top", TextureBottom: "sculk_sensor_bottom", TextureSide: "sculk_sensor_side", TextureItem: "calibrated_sculk_sensor_top", Category: CreativeNatural, Hardness: 1.5, HarvestTool: ToolHoe, DropsNothing: true},
	)
	extendedBlockDisplayNames["minecraft:sculk_catalyst"] = "幽匿催发体"
	extendedBlockDisplayNames["minecraft:sculk_shrieker"] = "幽匿尖啸体"
	extendedBlockDisplayNames["minecraft:sculk_sensor"] = "幽匿感测体"
	extendedBlockDisplayNames["minecraft:calibrated_sculk_sensor"] = "校频幽匿感测体"
	definitions = append(definitions, ExtendedBlockDefinition{RuntimeID: ItemSnowLayer, Name: "minecraft:snow", TextureTop: "snow", TextureBottom: "snow", TextureSide: "snow", TextureItem: "snow", Category: CreativeNatural, Hardness: 0.1, HarvestTool: ToolShovel, DropsNothing: true})
	extendedBlockDisplayNames["minecraft:snow"] = "雪"
	definitions = append(definitions, ExtendedBlockDefinition{RuntimeID: ItemVines, Name: "minecraft:vine", TextureTop: "vine", TextureBottom: "vine", TextureSide: "vine", TextureItem: "vine", Category: CreativeNatural, Hardness: 0.2, DropsNothing: true, DropsOnlyWithShears: true})
	extendedBlockDisplayNames["minecraft:vine"] = "藤蔓"
	definitions = append(definitions,
		ExtendedBlockDefinition{RuntimeID: ItemWeepingVines, Name: "minecraft:weeping_vines", TextureTop: "weeping_vines", TextureBottom: "weeping_vines", TextureSide: "weeping_vines", TextureItem: "weeping_vines", Category: CreativeNatural, Hardness: 0.2, DropsOnlyWithShears: true},
		ExtendedBlockDefinition{RuntimeID: ItemTwistingVines, Name: "minecraft:twisting_vines", TextureTop: "twisting_vines", TextureBottom: "twisting_vines", TextureSide: "twisting_vines", TextureItem: "twisting_vines", Category: CreativeNatural, Hardness: 0.2, DropsOnlyWithShears: true},
	)
	extendedBlockDisplayNames["minecraft:weeping_vines"] = "垂泪藤"
	extendedBlockDisplayNames["minecraft:twisting_vines"] = "缠怨藤"
	definitions = append(definitions, ExtendedBlockDefinition{RuntimeID: ItemBamboo, Name: "minecraft:bamboo", TextureTop: "bamboo_stage0", TextureBottom: "bamboo_stage0", TextureSide: "bamboo_stalk", TextureItem: "bamboo", Category: CreativeNatural, Hardness: 1.0, DropRuntimeID: ItemBamboo})
	extendedBlockDisplayNames["minecraft:bamboo"] = "竹子"
	definitions = append(definitions, ExtendedBlockDefinition{RuntimeID: ItemPointedDripstone, Name: "minecraft:pointed_dripstone", TextureTop: "pointed_dripstone_up_tip", TextureBottom: "pointed_dripstone_down_tip", TextureSide: "pointed_dripstone_up_middle", TextureItem: "pointed_dripstone", Category: CreativeNatural, Hardness: 1.5, DropRuntimeID: ItemPointedDripstone})
	extendedBlockDisplayNames["minecraft:pointed_dripstone"] = "滴水石锥"
	definitions = append(definitions, ExtendedBlockDefinition{RuntimeID: ItemSulfurSpike, Name: "minecraft:sulfur_spike", TextureTop: "sulfur_spike_up_tip", TextureBottom: "sulfur_spike_down_tip", TextureSide: "sulfur_spike_up_middle", TextureItem: "sulfur_spike", Category: CreativeNatural, Hardness: 0.8, DropRuntimeID: ItemSulfurSpike})
	extendedBlockDisplayNames["minecraft:sulfur_spike"] = "硫磺尖刺"
	definitions = append(definitions,
		ExtendedBlockDefinition{RuntimeID: ItemBeeNest, Name: "minecraft:bee_nest", TextureTop: "bee_nest_top", TextureBottom: "bee_nest_bottom", TextureSide: "bee_nest_side", TextureItem: "bee_nest_front", Category: CreativeNatural, Hardness: 0.3, HarvestTool: ToolAxe, DropRuntimeID: ItemBeeNest},
		ExtendedBlockDefinition{RuntimeID: ItemBeehive, Name: "minecraft:beehive", TextureTop: "beehive_end", TextureBottom: "beehive_end", TextureSide: "beehive_side", TextureItem: "beehive_front", Category: CreativeFunctional, Hardness: 0.6, HarvestTool: ToolAxe, DropRuntimeID: ItemBeehive},
	)
	extendedBlockDisplayNames["minecraft:bee_nest"] = "蜂巢"
	extendedBlockDisplayNames["minecraft:beehive"] = "蜂箱"
	definitions = append(definitions, ControlBlockDefinitions()...)
	definitions = append(definitions, standingSignBlockDefinitions()...)
	definitions = append(definitions, hangingSignBlockDefinitions()...)
	definitions = append(definitions, masonryWallBlockDefinitions()...)
	definitions = append(definitions, cushionBlockDefinitions()...)
	definitions = append(definitions, smallFlowerBlockDefinitions()...)
	definitions = append(definitions, sporeBlossomBlockDefinition())
	definitions = append(definitions, seagrassBlockDefinition())
	definitions = append(definitions, kelpBlockDefinition())
	definitions = append(definitions, honeyBlockDefinition())
	definitions = append(definitions, groundCoverAndHangingPlantDefinitions()...)
	definitions = append(definitions, coralPlantAndFanDefinitions()...)
	definitions = append(definitions, mushroomPlantDefinitions()...)
	definitions = append(definitions, tallFlowerBlockDefinitions()...)
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: ItemSmallDripleaf, Name: "minecraft:small_dripleaf",
		TextureTop: "small_dripleaf_stem_top", TextureBottom: "small_dripleaf_stem_bottom",
		TextureSide: "small_dripleaf_side", TextureItem: "small_dripleaf_top",
		Category: CreativeNatural, Hardness: 0.1, DropRuntimeID: ItemSmallDripleaf,
		DropsOnlyWithShears: true,
	})
	extendedBlockDisplayNames["minecraft:small_dripleaf"] = "小型垂滴叶"
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: ItemBigDripleaf, Name: "minecraft:big_dripleaf",
		TextureTop: "big_dripleaf_top", TextureBottom: "big_dripleaf_tip",
		TextureSide: "big_dripleaf_side", TextureItem: "big_dripleaf_top",
		Category: CreativeNatural, Hardness: 0.1, HarvestTool: ToolAxe, DropRuntimeID: ItemBigDripleaf,
	})
	extendedBlockDisplayNames["minecraft:big_dripleaf"] = "大型垂滴叶"
	definitions = append(definitions, mossCarpetBlockDefinitions()...)
	definitions = append(definitions, springPlantBlockDefinitions()...)
	definitions = append(definitions, dryGrassBlockDefinitions()...)
	definitions = append(definitions, additionalTreeFoliageDefinitions()...)
	definitions = append(definitions, naturalSolidBlockDefinitions()...)
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: ItemShelfMushroom, Name: "minecraft:shelf_mushroom",
		TextureTop: "shelf_mushroom_stage0", TextureBottom: "shelf_mushroom_stage0", TextureSide: "shelf_mushroom_stage0", TextureItem: "shelf_mushroom_stage0",
		Category: CreativeNatural, Hardness: 0.2, DropRuntimeID: ItemShelfMushroom,
	})
	extendedBlockDisplayNames["minecraft:shelf_mushroom"] = "架子蘑菇"
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: ItemScaffolding, Name: "minecraft:scaffolding",
		TextureTop: "scaffolding_top", TextureBottom: "scaffolding_bottom",
		TextureSide: "scaffolding_side", TextureItem: "scaffolding_side",
		Category: CreativeFunctional, Hardness: 0.4, DropRuntimeID: ItemScaffolding,
	})
	extendedBlockDisplayNames["minecraft:scaffolding"] = "脚手架"
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: ItemPowderSnow, Name: "minecraft:powder_snow",
		TextureTop: "powder_snow", TextureBottom: "powder_snow", TextureSide: "powder_snow", TextureItem: "powder_snow",
		Category: CreativeNatural, Hardness: 0.25, DropRuntimeID: ItemPowderSnow,
	})
	extendedBlockDisplayNames["minecraft:powder_snow"] = "细雪"
	return definitions
}

func naturalSolidBlockDefinitions() []ExtendedBlockDefinition {
	blocks := [...]struct {
		id                               int32
		name, display, top, bottom, side string
		drop                             int32
		minDrop, maxDrop                 int
	}{{
		ItemCarvedPumpkin, "carved_pumpkin", "雕刻南瓜", "pumpkin_top", "pumpkin_top", "carved_pumpkin", ItemCarvedPumpkin, 1, 1,
	}, {
		ItemMushroomStem, "mushroom_stem", "蘑菇柄", "mushroom_stem", "mushroom_stem", "mushroom_stem", ItemMushroomStem, 1, 1,
	}, {
		ItemBrownMushroomBlock, "brown_mushroom_block", "棕色蘑菇方块", "brown_mushroom_block", "mushroom_block_inside", "brown_mushroom_block", ItemBrownMushroom, 0, 2,
	}, {
		ItemRedMushroomBlock, "red_mushroom_block", "红色蘑菇方块", "red_mushroom_block", "mushroom_block_inside", "red_mushroom_block", ItemRedMushroom, 0, 2,
	}, {
		ItemMangroveRoots, "mangrove_roots", "红树根", "mangrove_roots_top", "mangrove_roots_top", "mangrove_roots_side", ItemMangroveRoots, 1, 1,
	}}
	definitions := make([]ExtendedBlockDefinition, 0, len(blocks))
	for _, block := range blocks {
		name := "minecraft:" + block.name
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: block.id, Name: name, TextureTop: block.top, TextureBottom: block.bottom,
			TextureSide: block.side, TextureItem: block.side, Category: CreativeNatural,
			Hardness: 1.0, HarvestTool: ToolAxe, DropRuntimeID: block.drop,
			DropCountMin: block.minDrop, DropCountMax: block.maxDrop,
		})
		if block.id == ItemMushroomStem {
			definitions[len(definitions)-1].DropsNothing = true
		}
		extendedBlockDisplayNames[name] = block.display
	}
	return definitions
}

func IsGiantMushroomCapBlock(blockID int32) bool {
	return blockID == ItemBrownMushroomBlock || blockID == ItemRedMushroomBlock
}

func mushroomPlantDefinitions() []ExtendedBlockDefinition {
	plants := [...]struct {
		id      int32
		name    string
		display string
	}{
		{ItemBrownMushroom, "brown_mushroom", "棕色蘑菇"},
		{ItemRedMushroom, "red_mushroom", "红色蘑菇"},
		{ItemCrimsonFungus, "crimson_fungus", "绯红菌"},
		{ItemWarpedFungus, "warped_fungus", "诡异菌"},
		{ItemCrimsonRoots, "crimson_roots", "绯红菌索"},
		{ItemWarpedRoots, "warped_roots", "诡异菌索"},
		{ItemNetherSprouts, "nether_sprouts", "下界蕨"},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(plants))
	for _, plant := range plants {
		name := "minecraft:" + plant.name
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: plant.id, Name: name, TextureTop: plant.name, TextureBottom: plant.name,
			TextureSide: plant.name, TextureItem: plant.name, Category: CreativeNatural,
			Hardness: 0, DropRuntimeID: plant.id,
		})
		extendedBlockDisplayNames[name] = plant.display
	}
	return definitions
}

func smallFlowerBlockDefinitions() []ExtendedBlockDefinition {
	flowers := [...]struct {
		name, display string
	}{
		{"blue_orchid", "兰花"}, {"allium", "绒球葱"}, {"azure_bluet", "蓝花美耳草"},
		{"red_tulip", "红色郁金香"}, {"orange_tulip", "橙色郁金香"}, {"white_tulip", "白色郁金香"},
		{"pink_tulip", "粉红色郁金香"}, {"oxeye_daisy", "滨菊"}, {"cornflower", "矢车菊"},
		{"lily_of_the_valley", "铃兰"},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(flowers)+8)
	for index, flower := range flowers {
		id := FirstSmallFlower + int32(index)
		name := "minecraft:" + flower.name
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: id, Name: name, TextureTop: flower.name, TextureBottom: flower.name, TextureSide: flower.name,
			Category: CreativeNatural, DropRuntimeID: id,
		})
		extendedBlockDisplayNames[name] = flower.display
	}
	for _, flower := range [...]struct {
		id      int32
		name    string
		display string
	}{{ItemDandelion, "dandelion", "蒲公英"}, {ItemPoppy, "poppy", "虞美人"}, {ItemWitherRose, "wither_rose", "凋灵玫瑰"},
		{ItemTorchflower, "torchflower", "火把花"}, {ItemClosedEyeblossom, "closed_eyeblossom", "闭合眼眸花"}, {ItemOpenEyeblossom, "open_eyeblossom", "开放眼眸花"}} {
		name := "minecraft:" + flower.name
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: flower.id, Name: name, TextureTop: flower.name, TextureBottom: flower.name,
			TextureSide: flower.name, TextureItem: flower.name, Category: CreativeNatural,
			DropRuntimeID: flower.id,
		})
		extendedBlockDisplayNames[name] = flower.display
	}
	name := "minecraft:firefly_bush"
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: ItemFireflyBush, Name: name, TextureTop: "firefly_bush", TextureBottom: "firefly_bush",
		TextureSide: "firefly_bush", TextureItem: "firefly_bush", Category: CreativeNatural,
		DropRuntimeID: ItemFireflyBush,
	})
	extendedBlockDisplayNames[name] = "萤火虫灌木"
	for _, plant := range [...]struct {
		id, stemTexture int32
		name, display   string
	}{
		{ItemPinkPetals, PinkPetalsStemTextureID, "pink_petals", "粉红色花簇"},
		{ItemWildflowers, WildflowersStemTextureID, "wildflowers", "野花"},
	} {
		name := "minecraft:" + plant.name
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: plant.id, Name: name, TextureTop: plant.name, TextureBottom: plant.name,
			TextureSide: plant.name, TextureItem: plant.name, Category: CreativeNatural,
			DropRuntimeID: plant.id,
		})
		extendedBlockDisplayNames[name] = plant.display
	}
	return definitions
}

func sporeBlossomBlockDefinition() ExtendedBlockDefinition {
	name := "minecraft:spore_blossom"
	extendedBlockDisplayNames[name] = "孢子花"
	return ExtendedBlockDefinition{
		RuntimeID: ItemSporeBlossom, Name: name,
		TextureTop: "spore_blossom_base", TextureBottom: "spore_blossom_base", TextureSide: "spore_blossom",
		TextureItem: "spore_blossom", Category: CreativeNatural, Hardness: 0, DropRuntimeID: ItemSporeBlossom,
	}
}

func seagrassBlockDefinition() ExtendedBlockDefinition {
	name := "minecraft:seagrass"
	extendedBlockDisplayNames[name] = "海草"
	return ExtendedBlockDefinition{
		RuntimeID: ItemSeagrass, Name: name,
		TextureTop: "seagrass", TextureBottom: "seagrass", TextureSide: "seagrass", TextureItem: "seagrass",
		Category: CreativeNatural, Hardness: 0, DropRuntimeID: ItemSeagrass,
	}
}

func kelpBlockDefinition() ExtendedBlockDefinition {
	name := "minecraft:kelp"
	extendedBlockDisplayNames[name] = "海带"
	return ExtendedBlockDefinition{
		RuntimeID: ItemKelp, Name: name,
		TextureTop: "kelp_plant", TextureBottom: "kelp_plant", TextureSide: "kelp_plant", TextureItem: "kelp",
		Category: CreativeNatural, Hardness: 0, DropRuntimeID: ItemKelp,
	}
}

func honeyBlockDefinition() ExtendedBlockDefinition {
	name := "minecraft:honey_block"
	extendedBlockDisplayNames[name] = "蜂蜜块"
	return ExtendedBlockDefinition{
		RuntimeID: ItemHoneyBlock, Name: name,
		TextureTop: "honey_block_top", TextureBottom: "honey_block_bottom",
		TextureSide: "honey_block_side", TextureItem: "honey_block_side",
		Category: CreativeNatural, Hardness: 0,
		DropRuntimeID: ItemHoneyBlock,
	}
}

func groundCoverAndHangingPlantDefinitions() []ExtendedBlockDefinition {
	blocks := [...]struct {
		id            int32
		name, display string
	}{
		{ItemLeafLitter, "leaf_litter", "枯叶堆"},
		{ItemPaleHangingMoss, "pale_hanging_moss", "苍白垂挂苔藓"},
		{ItemHangingRoots, "hanging_roots", "垂根"},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(blocks))
	for _, block := range blocks {
		name := "minecraft:" + block.name
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: block.id, Name: name, TextureTop: block.name, TextureBottom: block.name,
			TextureSide: block.name, TextureItem: block.name, Category: CreativeNatural,
			DropRuntimeID: block.id,
		})
		extendedBlockDisplayNames[name] = block.display
	}
	return definitions
}

func coralPlantAndFanDefinitions() []ExtendedBlockDefinition {
	corals := [...]struct {
		name, display string
	}{
		{"tube_coral", "管珊瑚"}, {"brain_coral", "脑纹珊瑚"}, {"bubble_coral", "气泡珊瑚"},
		{"fire_coral", "火珊瑚"}, {"horn_coral", "鹿角珊瑚"},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(corals)*4)
	for index, coral := range corals {
		for kind := 0; kind < 4; kind++ {
			name := coral.name
			id := FirstLiveCoralPlant + int32(index)
			dropID := FirstDeadCoralPlant + int32(index)
			display := coral.display
			switch kind {
			case 1:
				name = "dead_" + name
				id = FirstDeadCoralPlant + int32(index)
				dropID = id
				display = "死" + display
			case 2:
				name += "_fan"
				id = FirstLiveCoralFan + int32(index)
				dropID = FirstDeadCoralFan + int32(index)
				display += "扇"
			case 3:
				name = "dead_" + name + "_fan"
				id = FirstDeadCoralFan + int32(index)
				dropID = id
				display = "死" + display + "扇"
			}
			registryName := "minecraft:" + name
			definitions = append(definitions, ExtendedBlockDefinition{
				RuntimeID: id, Name: registryName,
				TextureTop: name, TextureBottom: name, TextureSide: name, TextureItem: name,
				Category: CreativeNatural, Hardness: 0.1, DropRuntimeID: dropID,
			})
			extendedBlockDisplayNames[registryName] = display
		}
	}
	return definitions
}

func tallFlowerBlockDefinitions() []ExtendedBlockDefinition {
	flowers := [...]struct {
		name, display, lower, upper, icon string
	}{
		{"sunflower", "向日葵", "sunflower_bottom", "sunflower_top", "sunflower_front"},
		{"lilac", "丁香", "lilac_bottom", "lilac_top", "lilac_bottom"},
		{"rose_bush", "玫瑰丛", "rose_bush_bottom", "rose_bush_top", "rose_bush_bottom"},
		{"peony", "牡丹", "peony_bottom", "peony_top", "peony_bottom"},
		{"tall_grass", "高草", "tall_grass_bottom", "tall_grass_top", "tall_grass_bottom"},
		{"large_fern", "大型蕨", "large_fern_bottom", "large_fern_top", "large_fern_bottom"},
		{"pitcher_plant", "瓶子草", "pitcher_crop_bottom_stage_4", "pitcher_crop_top_stage_4", "pitcher_plant"},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(flowers))
	ids := [...]int32{FirstTallFlower, FirstTallFlower + 1, FirstTallFlower + 2, FirstTallFlower + 3, ItemTallGrass, ItemLargeFern, ItemPitcherPlant}
	for index, flower := range flowers {
		id := ids[index]
		name := "minecraft:" + flower.name
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: id, Name: name, TextureTop: flower.upper, TextureBottom: flower.lower, TextureSide: flower.lower, TextureItem: flower.icon,
			Category: CreativeNatural, DropRuntimeID: id,
			DropsNothing: id == ItemTallGrass || id == ItemLargeFern,
		})
		extendedBlockDisplayNames[name] = flower.display
	}
	return definitions
}

func carpetBlockDefinitions() []ExtendedBlockDefinition {
	colors := [...]struct{ id, display string }{
		{"white", "白色"}, {"orange", "橙色"}, {"magenta", "品红色"}, {"light_blue", "淡蓝色"},
		{"yellow", "黄色"}, {"lime", "黄绿色"}, {"pink", "粉红色"}, {"gray", "灰色"},
		{"light_gray", "淡灰色"}, {"cyan", "青色"}, {"purple", "紫色"}, {"blue", "蓝色"},
		{"brown", "棕色"}, {"green", "绿色"}, {"red", "红色"}, {"black", "黑色"},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(colors))
	for i, color := range colors {
		name := "minecraft:" + color.id + "_carpet"
		texture := color.id + "_wool"
		id := FirstCarpetBlock + int32(i)
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: id, Name: name,
			TextureTop: texture, TextureBottom: texture, TextureSide: texture,
			Category: CreativeDecoration, Hardness: 0.1, DropRuntimeID: id,
		})
		extendedBlockDisplayNames[name] = color.display + "地毯"
	}
	return definitions
}

// IsCarpetBlock reports whether the runtime ID is a colored carpet block.
func IsCarpetBlock(runtimeID int32) bool {
	return runtimeID >= FirstCarpetBlock && runtimeID <= LastCarpetBlock
}

const (
	ItemMossCarpet     int32 = 16314
	ItemPaleMossCarpet int32 = 16315
)

func mossCarpetBlockDefinitions() []ExtendedBlockDefinition {
	blocks := []struct {
		id                   int32
		name, label, texture string
	}{
		{ItemMossCarpet, "moss_carpet", "苔藓地毯", "moss_block"},
		{ItemPaleMossCarpet, "pale_moss_carpet", "苍白苔藓地毯", "pale_moss_carpet"},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(blocks))
	for _, block := range blocks {
		name := "minecraft:" + block.name
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: block.id, Name: name,
			TextureTop: block.texture, TextureBottom: block.texture, TextureSide: block.texture,
			Category: CreativeNatural, Hardness: 0.1, DropRuntimeID: block.id,
		})
		extendedBlockDisplayNames[name] = block.label
	}
	return definitions
}

// IsThinCarpetBlock identifies carpet blocks that use the 1/16 block model.
func IsThinCarpetBlock(blockID int32) bool {
	return IsCarpetBlock(blockID) || blockID == ItemMossCarpet || blockID == ItemPaleMossCarpet
}

const (
	ItemBush                 int32 = 16316
	ItemCactusFlower         int32 = 16317
	ItemDryShortGrass        int32 = 16318
	ItemDryTallGrass         int32 = 16319
	ItemShelfMushroom        int32 = 16320
	ShelfMushroomStateBase   int32 = 54100
	ShelfMushroomTextureBase int32 = 54110
)

// ShelfMushroomBlockState encodes facing (north, east, south, west) and age.
func ShelfMushroomBlockState(facing, age int) int32 {
	if facing < 0 || facing > 3 || age < 0 || age > 1 {
		return ItemShelfMushroom
	}
	return ShelfMushroomStateBase + int32(facing*2+age)
}

// ShelfMushroomStateProperties decodes a shelf mushroom state.
func ShelfMushroomStateProperties(state int32) (itemID int32, facing, age int, ok bool) {
	offset := state - ShelfMushroomStateBase
	if offset >= 0 && offset < 8 {
		return ItemShelfMushroom, int(offset / 2), int(offset % 2), true
	}
	if state == ItemShelfMushroom {
		return ItemShelfMushroom, 0, 0, true
	}
	return 0, 0, 0, false
}

func IsShelfMushroom(blockID int32) bool {
	_, _, _, ok := ShelfMushroomStateProperties(blockID)
	return ok
}

// ShelfMushroomPlacementState uses the clicked horizontal face as its facing.
func ShelfMushroomPlacementState(itemID, faceX, faceY, faceZ int32) (int32, bool) {
	if itemID != ItemShelfMushroom || faceY != 0 {
		return itemID, false
	}
	switch {
	case faceZ == -1:
		return ShelfMushroomBlockState(0, 0), true
	case faceX == 1:
		return ShelfMushroomBlockState(1, 0), true
	case faceZ == 1:
		return ShelfMushroomBlockState(2, 0), true
	case faceX == -1:
		return ShelfMushroomBlockState(3, 0), true
	default:
		return itemID, false
	}
}

func springPlantBlockDefinitions() []ExtendedBlockDefinition {
	blocks := [...]struct {
		id          int32
		name, label string
		shearsOnly  bool
	}{
		{ItemBush, "bush", "灌木", true},
		{ItemCactusFlower, "cactus_flower", "仙人掌花", false},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(blocks))
	for _, block := range blocks {
		name := "minecraft:" + block.name
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: block.id, Name: name,
			TextureTop: block.name, TextureBottom: block.name, TextureSide: block.name,
			Category: CreativeNatural, Hardness: 0, DropRuntimeID: block.id,
			DropsOnlyWithShears: block.shearsOnly,
		})
		extendedBlockDisplayNames[name] = block.label
	}
	return definitions
}

func IsBush(blockID int32) bool { return blockID == ItemBush }

func IsCactusFlower(blockID int32) bool { return blockID == ItemCactusFlower }

func IsDecorativePlantBlock(blockID int32) bool {
	return IsFlowerPlantBlock(blockID) || IsSmallDripleaf(blockID) || IsBigDripleaf(blockID) || IsSporeBlossom(blockID) || IsSeagrass(blockID) || IsKelp(blockID) || IsLeafLitter(blockID) || IsPaleHangingMoss(blockID) || IsHangingRoots(blockID) || IsCoralPlantBlock(blockID) || IsCoralFanBlock(blockID) || IsBush(blockID) || IsCactusFlower(blockID) || IsDryGrass(blockID) || IsShelfMushroom(blockID) || IsAdditionalTreeSapling(blockID) || IsChorusBlock(blockID)
}

func IsSeagrass(blockID int32) bool { return blockID == ItemSeagrass }

func IsKelp(blockID int32) bool { return blockID == ItemKelp }

func IsHoneyBlock(blockID int32) bool { return blockID == ItemHoneyBlock }

func IsSporeBlossom(blockID int32) bool { return blockID == ItemSporeBlossom }

func IsCeilingPlant(blockID int32) bool {
	return IsSporeBlossom(blockID) || IsPaleHangingMoss(blockID) || IsHangingRoots(blockID)
}

func CeilingPlantItem(blockID int32) int32 {
	if IsCeilingPlant(blockID) {
		return blockID
	}
	return 0
}

func IsLeafLitter(blockID int32) bool { return blockID == ItemLeafLitter }

func IsPaleHangingMoss(blockID int32) bool { return blockID == ItemPaleHangingMoss }

func IsHangingRoots(blockID int32) bool { return blockID == ItemHangingRoots }

func IsCoralPlantBlock(blockID int32) bool {
	return blockID >= FirstLiveCoralPlant && blockID < FirstLiveCoralFan
}

func IsCoralFanBlock(blockID int32) bool {
	return blockID >= FirstLiveCoralFan && blockID < FirstDeadCoralFan+5
}

func IsLiveCoralBlock(blockID int32) bool {
	return blockID >= 14209 && blockID <= 14213 ||
		blockID >= FirstLiveCoralPlant && blockID < FirstDeadCoralPlant ||
		blockID >= FirstLiveCoralFan && blockID < FirstDeadCoralFan
}

func DeadCoralBlockForLive(blockID int32) int32 {
	switch {
	case blockID >= 14209 && blockID <= 14213:
		return blockID + 5
	case blockID >= FirstLiveCoralPlant && blockID < FirstDeadCoralPlant:
		return blockID + 5
	case blockID >= FirstLiveCoralFan && blockID < FirstDeadCoralFan:
		return blockID + 5
	default:
		return 0
	}
}

func IsCoralBlockOrPlant(blockID int32) bool {
	return blockID >= 14209 && blockID <= 14218 || IsCoralPlantBlock(blockID) || IsCoralFanBlock(blockID)
}

func dryGrassBlockDefinitions() []ExtendedBlockDefinition {
	blocks := [...]struct {
		id                   int32
		name, label, texture string
	}{
		{ItemDryShortGrass, "dry_short_grass", "短干草", "short_dry_grass"},
		{ItemDryTallGrass, "dry_tall_grass", "高干草", "tall_dry_grass"},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(blocks))
	for _, block := range blocks {
		name := "minecraft:" + block.name
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: block.id, Name: name,
			TextureTop: block.texture, TextureBottom: block.texture, TextureSide: block.texture,
			Category: CreativeNatural, Hardness: 0, DropRuntimeID: block.id,
		})
		extendedBlockDisplayNames[name] = block.label
	}
	return definitions
}

func IsDryGrass(blockID int32) bool {
	return blockID == ItemDryShortGrass || blockID == ItemDryTallGrass
}

func additionalTreeFoliageDefinitions() []ExtendedBlockDefinition {
	type foliage struct {
		name, display, texture string
		id                     int32
	}
	leaves := [...]foliage{
		{"jungle_leaves", "丛林树叶", "jungle_leaves", FirstAdditionalLeaves},
		{"acacia_leaves", "金合欢树叶", "acacia_leaves", FirstAdditionalLeaves + 1},
		{"dark_oak_leaves", "深色橡树叶", "dark_oak_leaves", FirstAdditionalLeaves + 2},
		{"mangrove_leaves", "红树树叶", "mangrove_leaves", FirstAdditionalLeaves + 3},
		{"cherry_leaves", "樱花树叶", "cherry_leaves", FirstAdditionalLeaves + 4},
		{"pale_oak_leaves", "苍白橡树叶", "pale_oak_leaves", FirstAdditionalLeaves + 5},
		{"azalea_leaves", "杜鹃树叶", "azalea_leaves", FirstAdditionalLeaves + 6},
		{"flowering_azalea_leaves", "盛开的杜鹃树叶", "flowering_azalea_leaves", FirstAdditionalLeaves + 7},
	}
	saplings := [...]foliage{
		{"spruce_sapling", "云杉树苗", "spruce_sapling", FirstAdditionalSapling},
		{"birch_sapling", "白桦树苗", "birch_sapling", FirstAdditionalSapling + 1},
		{"jungle_sapling", "丛林树苗", "jungle_sapling", FirstAdditionalSapling + 2},
		{"acacia_sapling", "金合欢树苗", "acacia_sapling", FirstAdditionalSapling + 3},
		{"dark_oak_sapling", "深色橡树树苗", "dark_oak_sapling", FirstAdditionalSapling + 4},
		{"mangrove_propagule", "红树胎生苗", "mangrove_propagule", FirstAdditionalSapling + 5},
		{"cherry_sapling", "樱花树苗", "cherry_sapling", FirstAdditionalSapling + 6},
		{"pale_oak_sapling", "苍白橡树树苗", "pale_oak_sapling", FirstAdditionalSapling + 7},
		{"azalea", "杜鹃花丛", "azalea_side", FirstAdditionalSapling + 8},
		{"flowering_azalea", "盛开的杜鹃花丛", "flowering_azalea_side", FirstAdditionalSapling + 9},
	}
	saplingByLeaf := map[string]int32{
		"jungle_leaves": FirstAdditionalSapling + 2, "acacia_leaves": FirstAdditionalSapling + 3,
		"dark_oak_leaves": FirstAdditionalSapling + 4, "mangrove_leaves": FirstAdditionalSapling + 5,
		"cherry_leaves": FirstAdditionalSapling + 6, "pale_oak_leaves": FirstAdditionalSapling + 7,
		"azalea_leaves": FirstAdditionalSapling + 8, "flowering_azalea_leaves": FirstAdditionalSapling + 9,
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(leaves)+len(saplings))
	for _, block := range leaves {
		name := "minecraft:" + block.name
		definitions = append(definitions, ExtendedBlockDefinition{RuntimeID: block.id, Name: name, TextureTop: block.texture, TextureBottom: block.texture, TextureSide: block.texture, Category: CreativeNatural, DropRuntimeID: saplingByLeaf[block.name]})
		extendedBlockDisplayNames[name] = block.display
	}
	for _, block := range saplings {
		name := "minecraft:" + block.name
		definitions = append(definitions, ExtendedBlockDefinition{RuntimeID: block.id, Name: name, TextureTop: block.texture, TextureBottom: block.texture, TextureSide: block.texture, TextureItem: block.texture, Category: CreativeNatural, DropRuntimeID: block.id})
		extendedBlockDisplayNames[name] = block.display
	}
	return definitions
}

func IsAdditionalTreeSapling(runtimeID int32) bool {
	return runtimeID >= FirstAdditionalSapling && runtimeID < FirstAdditionalSapling+10
}

// IsDryVegetationSupport matches the vanilla support tags used by dry grass.
func IsDryVegetationSupport(blockID int32) bool {
	switch blockID {
	case ItemGrass, ItemDirt, 12, 60: // Grass/dirt, sand, farmland.
		return true
	}
	for _, name := range []string{"podzol", "mycelium", "coarse_dirt", "rooted_dirt", "mud"} {
		if definition, ok := ExtendedBlockByName("minecraft:" + name); ok && definition.RuntimeID == blockID {
			return true
		}
	}
	if definition, ok := ExtendedBlockByID(blockID); ok {
		return definition.Name == "minecraft:terracotta" || strings.HasSuffix(definition.Name, "_terracotta") || definition.Name == "minecraft:red_sand"
	}
	return false
}

// IsDirtPathSoil reports blocks that a shovel can flatten into a dirt path.
func IsDirtPathSoil(blockID int32) bool {
	if blockID == ItemGrass || blockID == ItemDirt {
		return true
	}
	for _, name := range []string{"coarse_dirt", "rooted_dirt", "podzol", "mycelium"} {
		if definition, ok := ExtendedBlockByName("minecraft:" + name); ok && definition.RuntimeID == blockID {
			return true
		}
	}
	return false
}

func additionalSpecialCubeDefinitions() []ExtendedBlockDefinition {
	blocks := []struct {
		id                int32
		name, display     string
		top, bottom, side string
		category          CreativeCategory
		hardness          float64
		tool              ToolType
		requiresTool      bool
		requiredTier      int
		drop              int32
		minDrop           int
		maxDrop           int
	}{
		{14200, "crying_obsidian", "哭泣的黑曜石", "crying_obsidian", "crying_obsidian", "crying_obsidian", CreativeBlocks, 50, ToolPickaxe, true, 3, 14200, 1, 1},
		{14201, "crimson_nylium", "绯红菌岩", "crimson_nylium", "netherrack", "crimson_nylium_side", CreativeNatural, 0.4, ToolNone, false, 0, 87, 1, 1},
		{14202, "warped_nylium", "诡异菌岩", "warped_nylium", "netherrack", "warped_nylium_side", CreativeNatural, 0.4, ToolNone, false, 0, 87, 1, 1},
		{14203, "warped_wart_block", "诡异疣块", "warped_wart_block", "warped_wart_block", "warped_wart_block", CreativeNatural, 1, ToolHoe, false, 0, 14203, 1, 1},
		{14204, "nether_gold_ore", "下界金矿石", "nether_gold_ore", "nether_gold_ore", "nether_gold_ore", CreativeNatural, 3, ToolPickaxe, true, 0, ItemGoldNugget, 2, 6},
		{14205, "podzol", "灰化土", "podzol_top", "dirt", "podzol_side", CreativeNatural, 0.5, ToolShovel, false, 0, ItemDirt, 1, 1},
		{14206, "mycelium", "菌丝", "mycelium_top", "dirt", "mycelium_side", CreativeNatural, 0.6, ToolShovel, false, 0, ItemDirt, 1, 1},
		{14207, "magma_block", "岩浆块", "magma", "magma", "magma", CreativeNatural, 0.5, ToolPickaxe, false, 0, 14207, 1, 1},
		{14208, "dried_kelp_block", "干海带块", "dried_kelp_top", "dried_kelp_bottom", "dried_kelp_side", CreativeNatural, 0.5, ToolHoe, false, 0, 14208, 1, 1},
		{14209, "tube_coral_block", "管珊瑚块", "tube_coral_block", "tube_coral_block", "tube_coral_block", CreativeNatural, 1.5, ToolPickaxe, false, 0, 14214, 1, 1},
		{14210, "brain_coral_block", "脑纹珊瑚块", "brain_coral_block", "brain_coral_block", "brain_coral_block", CreativeNatural, 1.5, ToolPickaxe, false, 0, 14215, 1, 1},
		{14211, "bubble_coral_block", "气泡珊瑚块", "bubble_coral_block", "bubble_coral_block", "bubble_coral_block", CreativeNatural, 1.5, ToolPickaxe, false, 0, 14216, 1, 1},
		{14212, "fire_coral_block", "火珊瑚块", "fire_coral_block", "fire_coral_block", "fire_coral_block", CreativeNatural, 1.5, ToolPickaxe, false, 0, 14217, 1, 1},
		{14213, "horn_coral_block", "鹿角珊瑚块", "horn_coral_block", "horn_coral_block", "horn_coral_block", CreativeNatural, 1.5, ToolPickaxe, false, 0, 14218, 1, 1},
		{14214, "dead_tube_coral_block", "死管珊瑚块", "dead_tube_coral_block", "dead_tube_coral_block", "dead_tube_coral_block", CreativeNatural, 1.5, ToolPickaxe, false, 0, 14214, 1, 1},
		{14215, "dead_brain_coral_block", "死脑纹珊瑚块", "dead_brain_coral_block", "dead_brain_coral_block", "dead_brain_coral_block", CreativeNatural, 1.5, ToolPickaxe, false, 0, 14215, 1, 1},
		{14216, "dead_bubble_coral_block", "死气泡珊瑚块", "dead_bubble_coral_block", "dead_bubble_coral_block", "dead_bubble_coral_block", CreativeNatural, 1.5, ToolPickaxe, false, 0, 14216, 1, 1},
		{14217, "dead_fire_coral_block", "死火珊瑚块", "dead_fire_coral_block", "dead_fire_coral_block", "dead_fire_coral_block", CreativeNatural, 1.5, ToolPickaxe, false, 0, 14217, 1, 1},
		{14218, "dead_horn_coral_block", "死鹿角珊瑚块", "dead_horn_coral_block", "dead_horn_coral_block", "dead_horn_coral_block", CreativeNatural, 1.5, ToolPickaxe, false, 0, 14218, 1, 1},
		{14219, "ochre_froglight", "赭黄蛙明灯", "ochre_froglight_top", "ochre_froglight_top", "ochre_froglight_side", CreativeNatural, 0.3, ToolNone, false, 0, 14219, 1, 1},
		{14220, "verdant_froglight", "青翠蛙明灯", "verdant_froglight_top", "verdant_froglight_top", "verdant_froglight_side", CreativeNatural, 0.3, ToolNone, false, 0, 14220, 1, 1},
		{14221, "pearlescent_froglight", "珠光蛙明灯", "pearlescent_froglight_top", "pearlescent_froglight_top", "pearlescent_froglight_side", CreativeNatural, 0.3, ToolNone, false, 0, 14221, 1, 1},
		{14223, "gilded_blackstone", "镶金黑石", "gilded_blackstone", "gilded_blackstone", "gilded_blackstone", CreativeBlocks, 1.5, ToolPickaxe, true, 0, ItemGoldNugget, 2, 5},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(blocks))
	for _, block := range blocks {
		name := "minecraft:" + block.name
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: block.id, Name: name,
			TextureTop: block.top, TextureBottom: block.bottom, TextureSide: block.side,
			Category: block.category, Hardness: block.hardness, HarvestTool: block.tool,
			RequiresHarvestTool: block.requiresTool, RequiredHarvestLevel: block.requiredTier,
			DropRuntimeID: block.drop, DropCountMin: block.minDrop, DropCountMax: block.maxDrop,
		})
		extendedBlockDisplayNames[name] = block.display
	}
	name := "minecraft:reinforced_deepslate"
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: 14222, Name: name,
		TextureTop: "reinforced_deepslate_top", TextureBottom: "reinforced_deepslate_bottom", TextureSide: "reinforced_deepslate_side",
		Category: CreativeBlocks, Hardness: 55, DropsNothing: true,
	})
	extendedBlockDisplayNames[name] = "强化深板岩"
	return definitions
}

func cushionBlockDefinitions() []ExtendedBlockDefinition {
	definitions := make([]ExtendedBlockDefinition, 0, len(cushionColors))
	for i, color := range cushionColors {
		name := "minecraft:" + color.name + "_cushion"
		texture := color.name + "_cushion"
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: FirstCushionBlock + int32(i), Name: name,
			TextureTop: texture, TextureBottom: texture, TextureSide: texture,
			Category: CreativeDecoration, Hardness: 0.2, DropRuntimeID: FirstCushionBlock + int32(i),
		})
		extendedBlockDisplayNames[name] = color.display + "\u5750\u57ab"
	}
	return definitions
}

func colorSlabBlockDefinitions() []ExtendedBlockDefinition {
	definitions := make([]ExtendedBlockDefinition, 0, len(colorSlabDefinitions))
	for _, slab := range colorSlabDefinitions {
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: slab.ItemID, Name: slab.Name,
			TextureTop: slab.Texture, TextureBottom: slab.Texture, TextureSide: slab.Texture,
			Category: CreativeDecoration, Hardness: slab.Hardness,
			HarvestTool: slab.HarvestTool, RequiresHarvestTool: slab.RequiresTool,
		})
	}
	return definitions
}

func masonrySlabBlockDefinitions() []ExtendedBlockDefinition {
	definitions := make([]ExtendedBlockDefinition, 0, len(masonrySlabDefinitions))
	for _, slab := range masonrySlabDefinitions {
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: slab.ItemID, Name: slab.Name,
			TextureTop: slab.TextureTop, TextureBottom: slab.TextureBottom, TextureSide: slab.TextureSide,
			Category: CreativeBlocks, Hardness: slab.Hardness, HarvestTool: ToolPickaxe,
			RequiresHarvestTool: true,
		})
	}
	return definitions
}

func woodSlabBlockDefinitions() []ExtendedBlockDefinition {
	definitions := make([]ExtendedBlockDefinition, 0, len(woodSlabDefinitions))
	for _, slab := range woodSlabDefinitions {
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: slab.ItemID, Name: slab.Name,
			TextureTop: slab.Texture, TextureBottom: slab.Texture, TextureSide: slab.Texture,
			Category: CreativeBlocks, Hardness: 2, HarvestTool: ToolAxe,
		})
	}
	return definitions
}

func baseExtendedBlock(id int32, name, top, bottom, side string, category CreativeCategory) ExtendedBlockDefinition {
	return ExtendedBlockDefinition{
		RuntimeID: id, Name: name, TextureTop: top, TextureBottom: bottom,
		TextureSide: side, Category: category,
	}
}

// additionalFullCubeDefinitions adds vanilla 26.3 full-cube blocks that use
// ordinary placement and self-drop rules. Stateful and special-drop blocks
// stay out of this table until their behavior can be represented accurately.
func additionalFullCubeDefinitions() []ExtendedBlockDefinition {
	type spec struct {
		name, display string
		hardness      float64
		tool          ToolType
		category      CreativeCategory
	}
	blocks := [...]spec{
		{"amethyst_block", "紫水晶块", 1.5, ToolPickaxe, CreativeBlocks},
		{"bamboo_mosaic", "竹马赛克", 2, ToolAxe, CreativeBlocks},
		{"chiseled_nether_bricks", "錾制下界砖块", 2, ToolPickaxe, CreativeBlocks},
		{"chiseled_polished_blackstone", "錾制磨制黑石", 1.5, ToolPickaxe, CreativeBlocks},
		{"chiseled_stone_bricks", "錾制石砖", 1.5, ToolPickaxe, CreativeBlocks},
		{"cracked_nether_bricks", "裂纹下界砖块", 2, ToolPickaxe, CreativeBlocks},
		{"cracked_stone_bricks", "裂纹石砖", 1.5, ToolPickaxe, CreativeBlocks},
		{"dark_prismarine", "暗海晶石", 1.5, ToolPickaxe, CreativeBlocks},
		{"mossy_stone_bricks", "苔石砖", 1.5, ToolPickaxe, CreativeBlocks},
		{"nether_wart_block", "下界疣块", 1, ToolHoe, CreativeNatural},
		{"netherite_block", "下界合金块", 50, ToolPickaxe, CreativeBlocks},
		{"pale_moss_block", "苍白苔藓块", 0.1, ToolHoe, CreativeNatural},
		{"prismarine", "海晶石", 1.5, ToolPickaxe, CreativeBlocks},
		{"prismarine_bricks", "海晶石砖", 1.5, ToolPickaxe, CreativeBlocks},
		{"purpur_block", "紫珀块", 1.5, ToolPickaxe, CreativeBlocks},
		{"quartz_bricks", "石英砖", 0.8, ToolPickaxe, CreativeBlocks},
		{"red_nether_bricks", "红色下界砖块", 2, ToolPickaxe, CreativeBlocks},
		{"resin_block", "树脂块", 5, ToolNone, CreativeBlocks},
		{"resin_bricks", "树脂砖", 1.5, ToolPickaxe, CreativeBlocks},
		{"chiseled_resin_bricks", "錾制树脂砖", 1.5, ToolPickaxe, CreativeBlocks},
		{"lapis_block", "青金石块", 3, ToolPickaxe, CreativeBlocks},
		{"cut_sandstone", "切制砂岩", 0.8, ToolPickaxe, CreativeBlocks},
		{"cut_red_sandstone", "切制红砂岩", 0.8, ToolPickaxe, CreativeBlocks},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(blocks))
	for i, block := range blocks {
		id := int32(14000 + i)
		texture := block.name
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: id, Name: "minecraft:" + block.name,
			TextureTop: texture, TextureBottom: texture, TextureSide: texture,
			Category: block.category, Hardness: block.hardness,
			HarvestTool: block.tool, RequiresHarvestTool: block.name == "netherite_block" || block.name == "lapis_block" || block.name == "cut_sandstone" || block.name == "cut_red_sandstone",
			DropRuntimeID: id, DropCountMin: 1, DropCountMax: 1,
		})
		if block.name == "netherite_block" {
			definitions[len(definitions)-1].RequiredHarvestLevel = 3 // The official loot table requires a diamond-tier tool.
		} else if block.name == "lapis_block" {
			definitions[len(definitions)-1].RequiredHarvestLevel = 1 // Lapis blocks require a stone-tier pickaxe for drops.
		}
		extendedBlockDisplayNames["minecraft:"+block.name] = block.display
	}
	return definitions
}

// additionalCommonCubeDefinitions uses the 26.3 block-model face textures for
// another group of ordinary cube blocks. Pillars retain the vanilla vertical
// end texture; block-axis state rotation is handled separately from this list.
func additionalCommonCubeDefinitions() []ExtendedBlockDefinition {
	type spec struct {
		name, display, top, bottom, side string
		hardness                         float64
		tool                             ToolType
		category                         CreativeCategory
	}
	blocks := [...]spec{
		{"bone_block", "骨块", "bone_block_top", "bone_block_top", "bone_block_side", 2, ToolPickaxe, CreativeBlocks},
		{"chiseled_quartz_block", "錾制石英块", "chiseled_quartz_block_top", "chiseled_quartz_block_top", "chiseled_quartz_block", 0.8, ToolPickaxe, CreativeBlocks},
		{"chiseled_red_sandstone", "錾制红砂岩", "red_sandstone_top", "red_sandstone_top", "chiseled_red_sandstone", 0.8, ToolPickaxe, CreativeBlocks},
		{"chiseled_sandstone", "錾制砂岩", "sandstone_top", "sandstone_top", "chiseled_sandstone", 0.8, ToolPickaxe, CreativeBlocks},
		{"coarse_dirt", "砂土", "coarse_dirt", "coarse_dirt", "coarse_dirt", 0.5, ToolShovel, CreativeNatural},
		{"end_stone_bricks", "末地石砖", "end_stone_bricks", "end_stone_bricks", "end_stone_bricks", 3, ToolPickaxe, CreativeBlocks},
		{"honeycomb_block", "蜂巢块", "honeycomb_block", "honeycomb_block", "honeycomb_block", 0.6, ToolNone, CreativeBlocks},
		{"lodestone", "磁石", "lodestone_top", "lodestone_top", "lodestone_side", 3.5, ToolPickaxe, CreativeFunctional},
		{"muddy_mangrove_roots", "沾泥的红树根", "muddy_mangrove_roots_top", "muddy_mangrove_roots_top", "muddy_mangrove_roots_side", 1, ToolShovel, CreativeNatural},
		{"purpur_pillar", "紫珀柱", "purpur_pillar_top", "purpur_pillar_top", "purpur_pillar_side", 1.5, ToolPickaxe, CreativeBlocks},
		{"quartz_pillar", "石英柱", "quartz_pillar_top", "quartz_pillar_top", "quartz_pillar_side", 0.8, ToolPickaxe, CreativeBlocks},
		{"rooted_dirt", "缠根泥土", "rooted_dirt", "rooted_dirt", "rooted_dirt", 0.5, ToolShovel, CreativeNatural},
		{"shroomlight", "菌光体", "shroomlight", "shroomlight", "shroomlight", 1, ToolHoe, CreativeNatural},
		{"smooth_quartz", "平滑石英块", "quartz_block_bottom", "quartz_block_bottom", "quartz_block_bottom", 0.8, ToolPickaxe, CreativeBlocks},
		{"smooth_red_sandstone", "平滑红砂岩", "red_sandstone_top", "red_sandstone_top", "red_sandstone_top", 0.8, ToolPickaxe, CreativeBlocks},
		{"smooth_sandstone", "平滑砂岩", "sandstone_top", "sandstone_top", "sandstone_top", 0.8, ToolPickaxe, CreativeBlocks},
		{"smooth_stone", "平滑石头", "smooth_stone", "smooth_stone", "smooth_stone", 2, ToolPickaxe, CreativeBlocks},
		{"soul_soil", "灵魂土", "soul_soil", "soul_soil", "soul_soil", 0.5, ToolShovel, CreativeNatural},
		{"wet_sponge", "湿海绵", "wet_sponge", "wet_sponge", "wet_sponge", 0.6, ToolHoe, CreativeNatural},
		{"red_sand", "红沙", "red_sand", "red_sand", "red_sand", 0.5, ToolShovel, CreativeNatural},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(blocks))
	for i, block := range blocks {
		id := int32(14100 + i)
		name := "minecraft:" + block.name
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: id, Name: name, TextureTop: block.top, TextureBottom: block.bottom, TextureSide: block.side,
			Category: block.category, Hardness: block.hardness, HarvestTool: block.tool,
			DropRuntimeID: id,
		})
		extendedBlockDisplayNames[name] = block.display
	}
	return definitions
}

func functionalWorkstationDefinitions() []ExtendedBlockDefinition {
	blocks := [...]struct {
		id                         int32
		name, display, top, bottom string
		side, item                 string
	}{
		{ItemStonecutter, "stonecutter", "切石机", "stonecutter_top", "stonecutter_bottom", "stonecutter_side", "stonecutter_top"},
		{ItemCartographyTable, "cartography_table", "制图台", "cartography_table_top", "cartography_table_side1", "cartography_table_side2", "cartography_table_top"},
		{ItemFletchingTable, "fletching_table", "制箭台", "fletching_table_top", "fletching_table_side", "fletching_table_side", "fletching_table_top"},
		{ItemSmithingTable, "smithing_table", "锻造台", "smithing_table_top", "smithing_table_bottom", "smithing_table_side", "smithing_table_top"},
		{ItemSmoker, "smoker", "烟熏炉", "smoker_top", "smoker_bottom", "smoker_side", "smoker_front"},
		{ItemBlastFurnace, "blast_furnace", "高炉", "blast_furnace_top", "blast_furnace_top", "blast_furnace_side", "blast_furnace_front"},
		{ItemEnchantingTable, "enchanting_table", "附魔台", "enchanting_table_top", "enchanting_table_bottom", "enchanting_table_side", "enchanting_table_top"},
		{ItemBrewingStand, "brewing_stand", "酿造台", "brewing_stand_base", "brewing_stand_base", "brewing_stand", "brewing_stand"},
		{ItemLectern, "lectern", "讲台", "lectern_top", "lectern_base", "lectern_sides", "lectern_base"},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(blocks))
	for _, block := range blocks {
		name := "minecraft:" + block.name
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: block.id, Name: name,
			TextureTop: block.top, TextureBottom: block.bottom, TextureSide: block.side, TextureItem: block.item,
			Category: CreativeFunctional, Hardness: 2.5, HarvestTool: ToolPickaxe, DropRuntimeID: block.id,
		})
		extendedBlockDisplayNames[name] = block.display
	}
	return definitions
}

func woodCubeDefinitions() []ExtendedBlockDefinition {
	type woodType struct {
		name, texture string
	}
	woods := [...]woodType{
		{"oak_wood", "oak_log"},
		{"spruce_wood", "spruce_log"},
		{"birch_wood", "birch_log"},
		{"jungle_wood", "jungle_log"},
		{"acacia_wood", "acacia_log"},
		{"dark_oak_wood", "dark_oak_log"},
		{"mangrove_wood", "mangrove_log"},
		{"cherry_wood", "cherry_log"},
		{"pale_oak_wood", "pale_oak_log"},
		{"crimson_hyphae", "crimson_stem"},
		{"warped_hyphae", "warped_stem"},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(woods)*2)
	for i, wood := range woods {
		id := int32(10200 + i*2)
		name := "minecraft:" + wood.name
		strippedName := "minecraft:stripped_" + wood.name
		strippedTexture := "stripped_" + wood.texture
		definitions = append(definitions,
			ExtendedBlockDefinition{
				RuntimeID: id, Name: name, TextureTop: wood.texture, TextureBottom: wood.texture, TextureSide: wood.texture,
				Category: CreativeBlocks, Hardness: 2, HarvestTool: ToolAxe, DropRuntimeID: id,
				StrippedVariantID: id + 1,
			},
			ExtendedBlockDefinition{
				RuntimeID: id + 1, Name: strippedName, TextureTop: strippedTexture, TextureBottom: strippedTexture, TextureSide: strippedTexture,
				Category: CreativeBlocks, Hardness: 2, HarvestTool: ToolAxe, DropRuntimeID: id + 1,
			},
		)
	}
	return definitions
}

func modernFullCubeDefinitions() []ExtendedBlockDefinition {
	type spec struct {
		name, display, top, bottom, side string
		category                         CreativeCategory
		hardness                         float64
		harvestTool                      ToolType
		requiresTool                     bool
		requiredLevel                    int
		drop                             string
	}
	blocks := []spec{
		{"andesite", "安山岩", "andesite", "andesite", "andesite", CreativeBlocks, 1.5, ToolPickaxe, true, 0, ""},
		{"polished_andesite", "磨制安山岩", "polished_andesite", "polished_andesite", "polished_andesite", CreativeBlocks, 1.5, ToolPickaxe, true, 0, ""},
		{"diorite", "闪长岩", "diorite", "diorite", "diorite", CreativeBlocks, 1.5, ToolPickaxe, true, 0, ""},
		{"polished_diorite", "磨制闪长岩", "polished_diorite", "polished_diorite", "polished_diorite", CreativeBlocks, 1.5, ToolPickaxe, true, 0, ""},
		{"granite", "花岗岩", "granite", "granite", "granite", CreativeBlocks, 1.5, ToolPickaxe, true, 0, ""},
		{"polished_granite", "磨制花岗岩", "polished_granite", "polished_granite", "polished_granite", CreativeBlocks, 1.5, ToolPickaxe, true, 0, ""},
		{"deepslate", "深板岩", "deepslate_top", "deepslate_top", "deepslate", CreativeNatural, 3.0, ToolPickaxe, true, 1, "cobbled_deepslate"},
		{"cobbled_deepslate", "深板岩圆石", "cobbled_deepslate", "cobbled_deepslate", "cobbled_deepslate", CreativeBlocks, 3.5, ToolPickaxe, true, 1, ""},
		{"polished_deepslate", "磨制深板岩", "polished_deepslate", "polished_deepslate", "polished_deepslate", CreativeBlocks, 3.5, ToolPickaxe, true, 1, ""},
		{"chiseled_deepslate", "錾制深板岩", "chiseled_deepslate", "chiseled_deepslate", "chiseled_deepslate", CreativeBlocks, 3.5, ToolPickaxe, true, 1, ""},
		{"deepslate_bricks", "深板岩砖", "deepslate_bricks", "deepslate_bricks", "deepslate_bricks", CreativeBlocks, 3.5, ToolPickaxe, true, 1, ""},
		{"cracked_deepslate_bricks", "裂纹深板岩砖", "cracked_deepslate_bricks", "cracked_deepslate_bricks", "cracked_deepslate_bricks", CreativeBlocks, 3.5, ToolPickaxe, true, 1, ""},
		{"deepslate_tiles", "深板岩瓦", "deepslate_tiles", "deepslate_tiles", "deepslate_tiles", CreativeBlocks, 3.5, ToolPickaxe, true, 1, ""},
		{"cracked_deepslate_tiles", "裂纹深板岩瓦", "cracked_deepslate_tiles", "cracked_deepslate_tiles", "cracked_deepslate_tiles", CreativeBlocks, 3.5, ToolPickaxe, true, 1, ""},
		{"calcite", "方解石", "calcite", "calcite", "calcite", CreativeNatural, 0.75, ToolPickaxe, true, 0, ""},
		{"tuff", "凝灰岩", "tuff", "tuff", "tuff", CreativeNatural, 1.5, ToolPickaxe, true, 0, ""},
		{"polished_tuff", "磨制凝灰岩", "polished_tuff", "polished_tuff", "polished_tuff", CreativeBlocks, 1.5, ToolPickaxe, true, 0, ""},
		{"chiseled_tuff", "錾制凝灰岩", "chiseled_tuff", "chiseled_tuff", "chiseled_tuff", CreativeBlocks, 1.5, ToolPickaxe, true, 0, ""},
		{"tuff_bricks", "凝灰岩砖", "tuff_bricks", "tuff_bricks", "tuff_bricks", CreativeBlocks, 1.5, ToolPickaxe, true, 0, ""},
		{"chiseled_tuff_bricks", "錾制凝灰岩砖", "chiseled_tuff_bricks", "chiseled_tuff_bricks", "chiseled_tuff_bricks", CreativeBlocks, 1.5, ToolPickaxe, true, 0, ""},
		{"dripstone_block", "滴水石块", "dripstone_block", "dripstone_block", "dripstone_block", CreativeNatural, 1.5, ToolPickaxe, true, 0, ""},
		{"moss_block", "苔藓块", "moss_block", "moss_block", "moss_block", CreativeNatural, 0.1, ToolHoe, false, 0, ""},
		{"mud", "泥巴块", "mud", "mud", "mud", CreativeNatural, 0.5, ToolShovel, false, 0, ""},
		{"packed_mud", "黏土块", "packed_mud", "packed_mud", "packed_mud", CreativeBlocks, 1.0, ToolShovel, false, 0, ""},
		{"mud_bricks", "泥砖", "mud_bricks", "mud_bricks", "mud_bricks", CreativeBlocks, 1.5, ToolPickaxe, true, 0, ""},
		{"raw_iron_block", "粗铁块", "raw_iron_block", "raw_iron_block", "raw_iron_block", CreativeNatural, 5.0, ToolPickaxe, true, 1, ""},
		{"raw_copper_block", "粗铜块", "raw_copper_block", "raw_copper_block", "raw_copper_block", CreativeNatural, 5.0, ToolPickaxe, true, 1, ""},
		{"raw_gold_block", "粗金块", "raw_gold_block", "raw_gold_block", "raw_gold_block", CreativeNatural, 5.0, ToolPickaxe, true, 2, ""},
		{"copper_block", "铜块", "copper_block", "copper_block", "copper_block", CreativeBlocks, 3.0, ToolPickaxe, true, 1, ""},
		{"exposed_copper", "斑驳的铜块", "exposed_copper", "exposed_copper", "exposed_copper", CreativeBlocks, 3.0, ToolPickaxe, true, 1, ""},
		{"weathered_copper", "锈蚀的铜块", "weathered_copper", "weathered_copper", "weathered_copper", CreativeBlocks, 3.0, ToolPickaxe, true, 1, ""},
		{"oxidized_copper", "氧化的铜块", "oxidized_copper", "oxidized_copper", "oxidized_copper", CreativeBlocks, 3.0, ToolPickaxe, true, 1, ""},
		{"blackstone", "黑石", "blackstone", "blackstone", "blackstone", CreativeNatural, 1.5, ToolPickaxe, true, 0, ""},
		{"polished_blackstone", "磨制黑石", "polished_blackstone", "polished_blackstone", "polished_blackstone", CreativeBlocks, 2.0, ToolPickaxe, true, 0, ""},
		{"polished_blackstone_bricks", "磨制黑石砖", "polished_blackstone_bricks", "polished_blackstone_bricks", "polished_blackstone_bricks", CreativeBlocks, 1.5, ToolPickaxe, true, 0, ""},
		{"cracked_polished_blackstone_bricks", "裂纹磨制黑石砖", "cracked_polished_blackstone_bricks", "cracked_polished_blackstone_bricks", "cracked_polished_blackstone_bricks", CreativeBlocks, 1.5, ToolPickaxe, true, 0, ""},
		{"basalt", "玄武岩", "basalt_top", "basalt_top", "basalt_side", CreativeNatural, 1.25, ToolPickaxe, true, 0, ""},
		{"polished_basalt", "磨制玄武岩", "polished_basalt_top", "polished_basalt_top", "polished_basalt_side", CreativeBlocks, 1.25, ToolPickaxe, true, 0, ""},
		{"smooth_basalt", "平滑玄武岩", "smooth_basalt", "smooth_basalt", "smooth_basalt", CreativeNatural, 1.25, ToolPickaxe, true, 0, ""},
		{"crimson_planks", "绯红木板", "crimson_planks", "crimson_planks", "crimson_planks", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"warped_planks", "诡异木板", "warped_planks", "warped_planks", "warped_planks", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"mangrove_planks", "红树木板", "mangrove_planks", "mangrove_planks", "mangrove_planks", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"cherry_planks", "樱花木板", "cherry_planks", "cherry_planks", "cherry_planks", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"bamboo_planks", "竹板", "bamboo_planks", "bamboo_planks", "bamboo_planks", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"pale_oak_planks", "苍白橡木木板", "pale_oak_planks", "pale_oak_planks", "pale_oak_planks", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"spruce_planks", "云杉木板", "spruce_planks", "spruce_planks", "spruce_planks", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"birch_planks", "白桦木板", "birch_planks", "birch_planks", "birch_planks", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"jungle_planks", "丛林木板", "jungle_planks", "jungle_planks", "jungle_planks", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"acacia_planks", "金合欢木板", "acacia_planks", "acacia_planks", "acacia_planks", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"dark_oak_planks", "深色橡木木板", "dark_oak_planks", "dark_oak_planks", "dark_oak_planks", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"birch_log", "白桦原木", "birch_log_top", "birch_log_top", "birch_log", CreativeNatural, 2.0, ToolAxe, false, 0, ""},
		{"jungle_log", "丛林原木", "jungle_log_top", "jungle_log_top", "jungle_log", CreativeNatural, 2.0, ToolAxe, false, 0, ""},
		{"acacia_log", "金合欢原木", "acacia_log_top", "acacia_log_top", "acacia_log", CreativeNatural, 2.0, ToolAxe, false, 0, ""},
		{"dark_oak_log", "深色橡木原木", "dark_oak_log_top", "dark_oak_log_top", "dark_oak_log", CreativeNatural, 2.0, ToolAxe, false, 0, ""},
		{"stripped_oak_log", "去皮橡木原木", "stripped_oak_log_top", "stripped_oak_log_top", "stripped_oak_log", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"stripped_spruce_log", "去皮云杉原木", "stripped_spruce_log_top", "stripped_spruce_log_top", "stripped_spruce_log", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"stripped_birch_log", "去皮白桦原木", "stripped_birch_log_top", "stripped_birch_log_top", "stripped_birch_log", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"stripped_jungle_log", "去皮丛林原木", "stripped_jungle_log_top", "stripped_jungle_log_top", "stripped_jungle_log", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"stripped_acacia_log", "去皮金合欢原木", "stripped_acacia_log_top", "stripped_acacia_log_top", "stripped_acacia_log", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"stripped_dark_oak_log", "去皮深色橡木原木", "stripped_dark_oak_log_top", "stripped_dark_oak_log_top", "stripped_dark_oak_log", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"mangrove_log", "红树原木", "mangrove_log_top", "mangrove_log_top", "mangrove_log", CreativeNatural, 2.0, ToolAxe, false, 0, ""},
		{"stripped_mangrove_log", "去皮红树原木", "stripped_mangrove_log_top", "stripped_mangrove_log_top", "stripped_mangrove_log", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"cherry_log", "樱花原木", "cherry_log_top", "cherry_log_top", "cherry_log", CreativeNatural, 2.0, ToolAxe, false, 0, ""},
		{"stripped_cherry_log", "去皮樱花原木", "stripped_cherry_log_top", "stripped_cherry_log_top", "stripped_cherry_log", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"pale_oak_log", "苍白橡木原木", "pale_oak_log_top", "pale_oak_log_top", "pale_oak_log", CreativeNatural, 2.0, ToolAxe, false, 0, ""},
		{"stripped_pale_oak_log", "去皮苍白橡木原木", "stripped_pale_oak_log_top", "stripped_pale_oak_log_top", "stripped_pale_oak_log", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"crimson_stem", "绯红菌柄", "crimson_stem_top", "crimson_stem_top", "crimson_stem", CreativeNatural, 2.0, ToolAxe, false, 0, ""},
		{"stripped_crimson_stem", "去皮绯红菌柄", "stripped_crimson_stem_top", "stripped_crimson_stem_top", "stripped_crimson_stem", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"warped_stem", "诡异菌柄", "warped_stem_top", "warped_stem_top", "warped_stem", CreativeNatural, 2.0, ToolAxe, false, 0, ""},
		{"stripped_warped_stem", "去皮诡异菌柄", "stripped_warped_stem_top", "stripped_warped_stem_top", "stripped_warped_stem", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"bamboo_block", "竹块", "bamboo_block_top", "bamboo_block_top", "bamboo_block", CreativeNatural, 2.0, ToolAxe, false, 0, ""},
		{"stripped_bamboo_block", "去皮竹块", "stripped_bamboo_block_top", "stripped_bamboo_block_top", "stripped_bamboo_block", CreativeBlocks, 2.0, ToolAxe, false, 0, ""},
		{"copper_ore", "铜矿石", "copper_ore", "copper_ore", "copper_ore", CreativeNatural, 3.0, ToolPickaxe, true, 1, "raw_copper"},
		{"deepslate_copper_ore", "深层铜矿石", "deepslate_copper_ore", "deepslate_copper_ore", "deepslate_copper_ore", CreativeNatural, 4.5, ToolPickaxe, true, 1, "raw_copper"},
		{"deepslate_coal_ore", "深层煤矿石", "deepslate_coal_ore", "deepslate_coal_ore", "deepslate_coal_ore", CreativeNatural, 4.5, ToolPickaxe, true, 0, "coal"},
		{"deepslate_iron_ore", "深层铁矿石", "deepslate_iron_ore", "deepslate_iron_ore", "deepslate_iron_ore", CreativeNatural, 4.5, ToolPickaxe, true, 1, "raw_iron"},
		{"deepslate_gold_ore", "深层金矿石", "deepslate_gold_ore", "deepslate_gold_ore", "deepslate_gold_ore", CreativeNatural, 4.5, ToolPickaxe, true, 2, "raw_gold"},
		{"deepslate_diamond_ore", "深层钻石矿石", "deepslate_diamond_ore", "deepslate_diamond_ore", "deepslate_diamond_ore", CreativeNatural, 4.5, ToolPickaxe, true, 2, "diamond"},
		{"deepslate_emerald_ore", "深层绿宝石矿石", "deepslate_emerald_ore", "deepslate_emerald_ore", "deepslate_emerald_ore", CreativeNatural, 4.5, ToolPickaxe, true, 2, "emerald"},
		{"deepslate_lapis_ore", "深层青金石矿石", "deepslate_lapis_ore", "deepslate_lapis_ore", "deepslate_lapis_ore", CreativeNatural, 4.5, ToolPickaxe, true, 1, "lapis_lazuli"},
		{"deepslate_redstone_ore", "深层红石矿石", "deepslate_redstone_ore", "deepslate_redstone_ore", "deepslate_redstone_ore", CreativeNatural, 4.5, ToolPickaxe, true, 2, "redstone"},
		{"nether_quartz_ore", "下界石英矿石", "nether_quartz_ore", "nether_quartz_ore", "nether_quartz_ore", CreativeNatural, 3.0, ToolPickaxe, true, 0, "quartz"},
		{"ancient_debris", "远古残骸", "ancient_debris_top", "ancient_debris_top", "ancient_debris_side", CreativeNatural, 30.0, ToolPickaxe, true, 3, ""},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(blocks))
	idsByName := make(map[string]int32, len(blocks))
	for i, block := range blocks {
		idsByName[block.name] = 12000 + int32(i)
	}
	for i, block := range blocks {
		definition := ExtendedBlockDefinition{
			RuntimeID: 12000 + int32(i), Name: "minecraft:" + block.name,
			TextureTop: block.top, TextureBottom: block.bottom, TextureSide: block.side,
			Category: block.category, Hardness: block.hardness, HarvestTool: block.harvestTool,
			RequiresHarvestTool: block.requiresTool, RequiredHarvestLevel: block.requiredLevel,
		}
		if block.drop != "" {
			definition.DropRuntimeID = idsByName[block.drop]
			if definition.DropRuntimeID == 0 {
				definition.DropRuntimeID = map[string]int32{
					"raw_copper": ItemRawCopper, "raw_iron": ItemRawIron, "raw_gold": ItemRawGold,
					"coal": ItemCoal, "diamond": ItemDiamond, "emerald": ItemEmerald, "quartz": ItemNetherQuartz,
					"lapis_lazuli": ItemLapisLazuli, "redstone": 331,
				}[block.drop]
			}
		}
		if dropRange, ok := modernOreDropRanges[definition.Name]; ok {
			definition.DropCountMin = dropRange[0]
			definition.DropCountMax = dropRange[1]
		}
		definitions = append(definitions, definition)
		extendedBlockDisplayNames[definition.Name] = block.display
	}
	for i := range definitions {
		if strippedName := strippedWoodNames[definitions[i].Name]; strippedName != "" {
			definitions[i].StrippedVariantID = idsByName[strippedName]
		}
	}
	return definitions
}

var strippedWoodNames = map[string]string{
	"minecraft:birch_log":    "stripped_birch_log",
	"minecraft:jungle_log":   "stripped_jungle_log",
	"minecraft:acacia_log":   "stripped_acacia_log",
	"minecraft:dark_oak_log": "stripped_dark_oak_log",
	"minecraft:mangrove_log": "stripped_mangrove_log",
	"minecraft:cherry_log":   "stripped_cherry_log",
	"minecraft:pale_oak_log": "stripped_pale_oak_log",
	"minecraft:crimson_stem": "stripped_crimson_stem",
	"minecraft:warped_stem":  "stripped_warped_stem",
	"minecraft:bamboo_block": "stripped_bamboo_block",
}

func coloredBlockDefinitions() []ExtendedBlockDefinition {
	colors := []struct{ id, name string }{
		{"white", "白"}, {"orange", "橙"}, {"magenta", "品红"}, {"light_blue", "淡蓝"},
		{"yellow", "黄"}, {"lime", "黄绿"}, {"pink", "粉红"}, {"gray", "灰"},
		{"light_gray", "淡灰"}, {"cyan", "青"}, {"purple", "紫"}, {"blue", "蓝"},
		{"brown", "棕"}, {"green", "绿"}, {"red", "红"}, {"black", "黑"},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(colors)*3)
	nextID := int32(10012)
	for _, color := range colors {
		for _, blockType := range []struct {
			suffix, texture string
		}{
			{"wool", color.id + "_wool"},
			{"concrete", color.id + "_concrete"},
			{"terracotta", color.id + "_terracotta"},
		} {
			name := "minecraft:" + color.id + "_" + blockType.suffix
			if name == "minecraft:white_wool" {
				// White wool already has the legacy runtime ID 35; keep its
				// modern-colored-block slot reserved without exposing a duplicate item.
				nextID++
				continue
			}
			definitions = append(definitions, ExtendedBlockDefinition{
				RuntimeID: nextID, Name: name, TextureTop: blockType.texture,
				TextureBottom: blockType.texture, TextureSide: blockType.texture,
				Category: CreativeDecoration,
			})
			extendedBlockDisplayNames[name] = color.name + map[string]string{"wool": "色羊毛", "concrete": "色混凝土", "terracotta": "色陶瓦"}[blockType.suffix]
			nextID++
		}
	}
	return definitions
}

func coloredConcretePowderDefinitions() []ExtendedBlockDefinition {
	colors := []struct{ id, name string }{
		{"white", "白"}, {"orange", "橙"}, {"magenta", "品红"}, {"light_blue", "淡蓝"},
		{"yellow", "黄"}, {"lime", "黄绿"}, {"pink", "粉红"}, {"gray", "灰"},
		{"light_gray", "淡灰"}, {"cyan", "青"}, {"purple", "紫"}, {"blue", "蓝"},
		{"brown", "棕"}, {"green", "绿"}, {"red", "红"}, {"black", "黑"},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(colors))
	for index, color := range colors {
		name := "minecraft:" + color.id + "_concrete_powder"
		texture := color.id + "_concrete_powder"
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: FirstConcretePowder + int32(index), Name: name,
			TextureTop: texture, TextureBottom: texture, TextureSide: texture,
			Category: CreativeDecoration, Hardness: 0.5, DropRuntimeID: FirstConcretePowder + int32(index),
		})
		extendedBlockDisplayNames[name] = color.name + "色混凝土粉末"
	}
	return definitions
}

// ConcretePowderHardenedBlock returns the solid concrete block for a powder block.
func ConcretePowderHardenedBlock(powderID int32) (int32, bool) {
	powder, ok := ExtendedBlockByID(powderID)
	if !ok || !strings.HasSuffix(powder.Name, "_concrete_powder") {
		return 0, false
	}
	concreteName := strings.TrimSuffix(powder.Name, "_powder")
	concrete, ok := ExtendedBlockByName(concreteName)
	return concrete.RuntimeID, ok
}

func IsConcretePowderBlock(runtimeID int32) bool {
	return runtimeID >= FirstConcretePowder && runtimeID < FirstConcretePowder+16
}

func stainedGlassBlockDefinitions() []ExtendedBlockDefinition {
	colors := []struct{ id, name string }{
		{"white", "白"}, {"orange", "橙"}, {"magenta", "品红"}, {"light_blue", "淡蓝"},
		{"yellow", "黄"}, {"lime", "黄绿"}, {"pink", "粉红"}, {"gray", "灰"},
		{"light_gray", "淡灰"}, {"cyan", "青"}, {"purple", "紫"}, {"blue", "蓝"},
		{"brown", "棕"}, {"green", "绿"}, {"red", "红"}, {"black", "黑"},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(colors))
	for i, color := range colors {
		texture := color.id + "_stained_glass"
		name := "minecraft:" + texture
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: 17100 + int32(i), Name: name,
			TextureTop: texture, TextureBottom: texture, TextureSide: texture,
			Category: CreativeDecoration, Hardness: 0.3,
			DropsNothing: true,
		})
		extendedBlockDisplayNames[name] = color.name + "色染色玻璃"
	}
	return definitions
}

// IsStainedGlassBlock reports whether the runtime ID is one of Java's colored glass blocks.
func IsStainedGlassBlock(runtimeID int32) bool {
	definition, ok := ExtendedBlockByID(runtimeID)
	return ok && len(definition.Name) >= len("_stained_glass") &&
		definition.Name[len(definition.Name)-len("_stained_glass"):] == "_stained_glass"
}

// IsTintedGlassBlock reports whether the block uses tinted glass rendering.
func IsTintedGlassBlock(runtimeID int32) bool {
	return runtimeID == 14224
}

func glassPaneBlockDefinitions() []ExtendedBlockDefinition {
	colors := []struct{ id, name string }{
		{"white", "白"}, {"orange", "橙"}, {"magenta", "品红"}, {"light_blue", "淡蓝"},
		{"yellow", "黄"}, {"lime", "黄绿"}, {"pink", "粉红"}, {"gray", "灰"},
		{"light_gray", "淡灰"}, {"cyan", "青"}, {"purple", "紫"}, {"blue", "蓝"},
		{"brown", "棕"}, {"green", "绿"}, {"red", "红"}, {"black", "黑"},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(colors)+1)
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: 17116, Name: "minecraft:glass_pane",
		TextureTop: "glass_pane_top", TextureBottom: "glass_pane_top", TextureSide: "glass_pane_top",
		Category: CreativeDecoration, Hardness: 0.3, DropsNothing: true,
	})
	extendedBlockDisplayNames["minecraft:glass_pane"] = "玻璃板"
	for i, color := range colors {
		name := "minecraft:" + color.id + "_stained_glass_pane"
		texture := color.id + "_stained_glass_pane_top"
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: 17117 + int32(i), Name: name,
			TextureTop: texture, TextureBottom: texture, TextureSide: texture,
			Category: CreativeDecoration, Hardness: 0.3, DropsNothing: true,
		})
		extendedBlockDisplayNames[name] = color.name + "色染色玻璃板"
	}
	definitions = append(definitions, ExtendedBlockDefinition{
		RuntimeID: ItemIronBars, Name: "minecraft:iron_bars",
		TextureTop: "iron_bars", TextureBottom: "iron_bars", TextureSide: "iron_bars",
		Category: CreativeBlocks, Hardness: 5, HarvestTool: ToolPickaxe,
		RequiresHarvestTool: true, DropRuntimeID: ItemIronBars,
	})
	extendedBlockDisplayNames["minecraft:iron_bars"] = "铁栏杆"
	return definitions
}

// IsGlassPaneBlock reports whether a runtime ID is a clear or colored glass pane.
func IsGlassPaneBlock(runtimeID int32) bool {
	definition, ok := ExtendedBlockByID(runtimeID)
	if !ok {
		return false
	}
	return definition.Name == "minecraft:glass_pane" ||
		(len(definition.Name) >= len("_stained_glass_pane") && definition.Name[len(definition.Name)-len("_stained_glass_pane"):] == "_stained_glass_pane")
}

// IsIronBarsBlock reports whether a runtime ID is the iron bars block.
func IsIronBarsBlock(runtimeID int32) bool { return runtimeID == ItemIronBars }

// IsPaneBlock includes glass panes and iron bars, which share a connected
// center-post footprint while retaining separate material and render behavior.
func IsPaneBlock(runtimeID int32) bool {
	return IsGlassPaneBlock(runtimeID) || IsIronBarsBlock(runtimeID)
}

func IsIronChainBlock(runtimeID int32) bool {
	_, ok := IronChainStateProperties(runtimeID)
	return ok
}

func IsCopperChainBlock(runtimeID int32) bool {
	_, ok := CopperChainStateProperties(runtimeID)
	return ok
}

func IsEndRodBlock(runtimeID int32) bool {
	_, ok := EndRodStateProperties(runtimeID)
	return ok
}

func IsLightningRodBlock(runtimeID int32) bool {
	_, _, _, ok := LightningRodStateProperties(runtimeID)
	return ok
}

func candleBlockDefinitions() []ExtendedBlockDefinition {
	colors := []struct{ id, name string }{
		{"", ""}, {"white", "白"}, {"orange", "橙"}, {"magenta", "品红"}, {"light_blue", "淡蓝"},
		{"yellow", "黄"}, {"lime", "黄绿"}, {"pink", "粉红"}, {"gray", "灰"},
		{"light_gray", "淡灰"}, {"cyan", "青"}, {"purple", "紫"}, {"blue", "蓝"},
		{"brown", "棕"}, {"green", "绿"}, {"red", "红"}, {"black", "黑"},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(colors))
	for i, color := range colors {
		name := "candle"
		display := "蜡烛"
		if color.id != "" {
			name = color.id + "_candle"
			display = color.name + "色蜡烛"
		}
		registryName := "minecraft:" + name
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: FirstCandleItem + int32(i), Name: registryName,
			TextureTop: name, TextureBottom: name, TextureSide: name,
			Category: CreativeDecoration, Hardness: 0.1, DropRuntimeID: FirstCandleItem + int32(i),
		})
		extendedBlockDisplayNames[registryName] = display
	}
	return definitions
}

// IsCandleBlock reports whether a runtime ID belongs to a candle item/block.
func IsCandleBlock(runtimeID int32) bool {
	if _, _, _, ok := CandleStateProperties(runtimeID); ok {
		return true
	}
	return IsCandleItem(runtimeID)
}

func IsCandleItem(itemID int32) bool {
	return itemID >= FirstCandleItem && itemID <= LastCandleItem
}

// CandleBlockState encodes the vanilla candle count and lit properties in an
// internal runtime ID, keeping candle items separate from placed block states.
func CandleBlockState(itemID int32, count int, lit bool) int32 {
	if !IsCandleItem(itemID) || count < 1 || count > 4 {
		return 0
	}
	state := CandleStateBase + (itemID-FirstCandleItem)*8 + int32((count-1)*2)
	if lit {
		state++
	}
	return state
}

// CandleStateProperties decodes the candle item, count, and lit flag.
func CandleStateProperties(stateID int32) (itemID int32, count int, lit bool, ok bool) {
	offset := stateID - CandleStateBase
	if offset < 0 || offset >= (LastCandleItem-FirstCandleItem+1)*8 {
		return 0, 0, false, false
	}
	itemID = FirstCandleItem + offset/8
	properties := offset % 8
	return itemID, int(properties/2) + 1, properties%2 == 1, true
}

// BlockTextureForState preserves candle lighting in render texture lookup.
func BlockTextureForState(blockID int32) int32 {
	if itemID, _, _, ok := SkullStateProperties(blockID); ok {
		return itemID
	}
	if _, ok := SkullDefinitionByItem(blockID); ok {
		return blockID
	}
	if IsCauldronBlockState(blockID) {
		return ItemCauldron
	}
	if itemID, _, ok := AnvilStateProperties(blockID); ok {
		return itemID
	}
	if blockID >= GrindstoneStateBase && blockID < GrindstoneStateBase+12 {
		return ItemGrindstone
	}
	if _, ok := LoomStateProperties(blockID); ok {
		return blockID
	}
	if _, _, ok := DaylightDetectorStateProperties(blockID); ok {
		return blockID
	}
	if itemID, _, _, _, ok := ColoredBannerStateProperties(blockID); ok {
		return ColoredBannerTextureID(itemID)
	}
	if IsScaffolding(blockID) {
		return ItemScaffolding
	}
	if _, _, _, ok := WoodShelfStateProperties(blockID); ok {
		return BlockItemForState(blockID)
	}
	if _, _, ok := ChiseledBookshelfStateProperties(blockID); ok {
		return blockID
	}
	if IsCopperBulbState(blockID) {
		return blockID
	}
	if _, _, powered, _, ok := ComparatorStateProperties(blockID); ok {
		if powered {
			return RedstoneComparatorTextureOn
		}
		return RedstoneComparatorTextureOff
	}
	if _, ok := TargetStatePower(blockID); ok {
		return blockID
	}
	if _, _, _, powered, ok := RepeaterStateProperties(blockID); ok {
		if powered {
			return RedstoneRepeaterTextureOn
		}
		return RedstoneRepeaterTextureOff
	}
	if power, _, ok := RedstoneWireStateProperties(blockID); ok {
		if power > 0 {
			return RedstoneWireTextureOn
		}
		return RedstoneWireTextureOff
	}
	if _, powered, _, ok := LightningRodStateProperties(blockID); ok && powered {
		return LightningRodPoweredTextureID
	}
	if itemID, _, _, _, _, ok := CampfireStateProperties(blockID); ok {
		return int32(itemID)
	}
	if _, _, ok := HopperStateProperties(blockID); ok {
		return blockID
	}
	if _, ok := ComposterStateProperties(blockID); ok {
		return blockID
	}
	if blockID == ItemComposter {
		return ItemComposter
	}
	if itemID, facing, lit, ok := FurnaceStateProperties(blockID); ok {
		return FurnaceBlockState(itemID, facing, lit)
	}
	if blockID == 75 { // Unlit redstone torch block state.
		return 75
	}
	if blockID == 76 {
		return 76
	}
	if head, berries, ok := CaveVinesStateProperties(blockID); ok {
		if head {
			if berries {
				return CaveVinesTextureHeadLit
			}
			return CaveVinesTextureHead
		}
		if berries {
			return CaveVinesTexturePlantLit
		}
		return CaveVinesTexturePlant
	}
	if isSmallDripleafState(blockID) {
		return blockID
	}
	if _, _, stem := BigDripleafStemStateProperties(blockID); stem {
		return blockID
	}
	if _, _, _, head := BigDripleafHeadStateProperties(blockID); head {
		return blockID
	}
	if age, ok := ChorusFlowerAge(blockID); ok {
		if age == 5 {
			return ChorusFlowerStateBase + 5
		}
		return ItemChorusFlower
	}
	if _, ok := CakeStateProperties(blockID); ok {
		return blockID
	}
	if age, ok := BrittleIceStateProperties(blockID); ok {
		return BrittleIceTextureBase + int32(age)
	}
	if _, _, _, ok := BeeHiveStateProperties(blockID); ok {
		return blockID
	}
	if _, hatch, ok := TurtleEggStateProperties(blockID); ok {
		return TurtleEggTextureBase + int32(hatch)
	}
	if itemID, _, _, ok := AmethystBudStateProperties(blockID); ok {
		return itemID
	}
	if itemID, head, ok := NetherVineItem(blockID); ok {
		if head {
			return itemID
		}
		if itemID == ItemWeepingVines {
			return WeepingVinesPlantTextureID
		}
		return TwistingVinesPlantTextureID
	}
	if IsPointedDripstone(blockID) {
		return blockID
	}
	if IsSulfurSpike(blockID) {
		return blockID
	}
	if IsIcicle(blockID) {
		return blockID
	}
	if lava, _, ok := FluidStateProperties(blockID); ok {
		if lava {
			return 10
		}
		return 8
	}
	if IsCocoaPod(blockID) {
		return blockID
	}
	if IsSeaPickleBlock(blockID) {
		return ItemSeaPickle
	}
	if _, ok := FarmlandMoisture(blockID); ok && blockID != 60 {
		return blockID
	}
	if IsCrop(blockID) {
		return blockID
	}
	if _, _, _, ok := BedStateProperties(blockID); ok {
		return blockID
	}
	if _, _, age, ok := ShelfMushroomStateProperties(blockID); ok {
		return ShelfMushroomTextureBase + int32(age)
	}
	if _, _, _, ok := CandleStateProperties(blockID); ok {
		return blockID
	}
	if _, _, _, _, _, ok := WoodDoorStateProperties(blockID); ok {
		return blockID
	}
	if _, _, ok := TallFlowerStateProperties(blockID); ok {
		return blockID
	}
	if _, _, ok := PistonStateProperties(blockID); ok {
		return blockID
	}
	return BlockItemForState(blockID)
}

func glazedTerracottaDefinitions() []ExtendedBlockDefinition {
	colors := []struct{ id, name string }{
		{"white", "白"}, {"orange", "橙"}, {"magenta", "品红"}, {"light_blue", "淡蓝"},
		{"yellow", "黄"}, {"lime", "黄绿"}, {"pink", "粉红"}, {"gray", "灰"},
		{"light_gray", "淡灰"}, {"cyan", "青"}, {"purple", "紫"}, {"blue", "蓝"},
		{"brown", "棕"}, {"green", "绿"}, {"red", "红"}, {"black", "黑"},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(colors))
	for i, color := range colors {
		name := "minecraft:" + color.id + "_glazed_terracotta"
		texture := color.id + "_glazed_terracotta"
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: 10064 + int32(i), Name: name,
			TextureTop: texture, TextureBottom: texture, TextureSide: texture,
			Category: CreativeDecoration, Hardness: 1.4, HarvestTool: ToolPickaxe,
		})
		extendedBlockDisplayNames[name] = color.name + "色带釉陶瓦"
	}
	return definitions
}

var extendedBlockByID = func() map[int32]ExtendedBlockDefinition {
	definitions := make(map[int32]ExtendedBlockDefinition, len(extendedBlockDefinitions))
	for _, definition := range extendedBlockDefinitions {
		definitions[definition.RuntimeID] = definition
	}
	return definitions
}()

var extendedBlockByName = func() map[string]ExtendedBlockDefinition {
	definitions := make(map[string]ExtendedBlockDefinition, len(extendedBlockDefinitions))
	for _, definition := range extendedBlockDefinitions {
		definitions[definition.Name] = definition
	}
	return definitions
}()

// ExtendedBlockDefinitions returns the supported namespaced blocks in stable order.
func ExtendedBlockDefinitions() []ExtendedBlockDefinition {
	return append([]ExtendedBlockDefinition(nil), extendedBlockDefinitions...)
}

// ExtendedBlockByID resolves an internal runtime ID to its namespaced definition.
func ExtendedBlockByID(runtimeID int32) (ExtendedBlockDefinition, bool) {
	// Barrel and bell block states intentionally share the vanilla item-ID
	// range, so normalize those before the base-definition lookup. Other local
	// state ranges start at CandleStateBase; ordinary terrain IDs can use the
	// registry map directly without running every state decoder.
	if runtimeID >= ItemBarrel && runtimeID < ItemBarrel+24 {
		if _, _, _, ok := BarrelWaterloggedStateProperties(runtimeID); ok {
			runtimeID = ItemBarrel
		}
	}
	if runtimeID >= ItemBell && runtimeID < ItemBell+bellStateCount {
		if _, _, _, ok := BellStateProperties(runtimeID); ok {
			runtimeID = ItemBell
		}
	}
	if runtimeID >= GrindstoneStateBase && runtimeID < GrindstoneStateBase+12 {
		runtimeID = ItemGrindstone
	}
	if definition, ok := extendedBlockByID[runtimeID]; ok {
		return definition, true
	}
	if runtimeID < CandleStateBase {
		return ExtendedBlockDefinition{}, false
	}
	if _, ok := LoomStateProperties(runtimeID); ok {
		runtimeID = ItemLoom
	}
	if _, _, ok := DaylightDetectorStateProperties(runtimeID); ok {
		runtimeID = ItemDaylightDetector
	}
	if IsScaffolding(runtimeID) {
		runtimeID = ItemScaffolding
	}
	if definition, ok := copperBulbStateDefinition(runtimeID); ok {
		return definition, true
	}
	if IsChiseledBookshelfBlock(runtimeID) {
		runtimeID = ItemChiseledBookshelf
	}
	definition, ok := extendedBlockByID[runtimeID]
	return definition, ok
}

// ExtendedBlockByName resolves a namespaced block name to its internal runtime definition.
func ExtendedBlockByName(name string) (ExtendedBlockDefinition, bool) {
	definition, ok := extendedBlockByName[name]
	return definition, ok
}

// IsChestOrBarrelBlock reports the vanilla 27-slot storage blocks currently
// backed by ChestBlockEntity-compatible inventory state.
func IsChestOrBarrelBlock(blockID int32) bool {
	itemID := BlockItemForState(blockID)
	return itemID == ItemChest || itemID == ItemTrappedChest || itemID == ItemBarrel || IsCopperChestItem(itemID)
}

// IsContainerBlock reports blocks backed by the local block-entity storage map.
func IsContainerBlock(blockID int32) bool {
	return IsChestOrBarrelBlock(blockID) || IsShulkerBoxBlock(blockID) || IsChiseledBookshelfBlock(blockID) || IsWoodShelfBlock(blockID) || IsLecternBlock(blockID) || IsDispenserBlock(blockID)
}

func IsShulkerBoxItem(itemID int32) bool {
	return itemID == ItemShulkerBox || itemID >= FirstDyedShulkerBox && itemID <= LastDyedShulkerBox
}

func IsShulkerBoxBlock(blockID int32) bool {
	return IsShulkerBoxItem(BlockItemForState(blockID))
}

const ChiseledBookshelfSlotCount = 6

// ChiseledBookshelfBlockState packs the horizontal facing and six occupied-slot
// flags into an internal state ID. mask bit zero is slot zero.
func ChiseledBookshelfBlockState(facing int, occupiedMask uint8) int32 {
	if facing < 0 || facing > 3 || occupiedMask >= 1<<ChiseledBookshelfSlotCount {
		return 0
	}
	return ChiseledBookshelfStateBase + int32(facing*(1<<ChiseledBookshelfSlotCount)) + int32(occupiedMask)
}

func ChiseledBookshelfStateProperties(state int32) (facing int, occupiedMask uint8, ok bool) {
	offset := state - ChiseledBookshelfStateBase
	if offset < 0 || offset >= 4*(1<<ChiseledBookshelfSlotCount) {
		return 0, 0, false
	}
	return int(offset >> ChiseledBookshelfSlotCount), uint8(offset & ((1 << ChiseledBookshelfSlotCount) - 1)), true
}

func IsChiseledBookshelfBlock(state int32) bool {
	_, _, ok := ChiseledBookshelfStateProperties(state)
	return ok || state == ItemChiseledBookshelf
}

var copperBulbOxidationNames = [...]string{"copper", "exposed_copper", "weathered_copper", "oxidized_copper"}

func CopperBulbBlockState(itemID int32, lit, powered bool) int32 {
	oxidation := itemID - FirstCopperBulbItem
	if oxidation < 0 || oxidation > 3 {
		return 0
	}
	state := CopperBulbStateBase + oxidation*4
	if lit {
		state++
	}
	if powered {
		state += 2
	}
	return state
}

func CopperBulbStateProperties(state int32) (itemID int32, lit, powered, ok bool) {
	offset := state - CopperBulbStateBase
	if offset < 0 || offset >= 16 {
		return 0, false, false, false
	}
	itemID = FirstCopperBulbItem + offset/4
	return itemID, offset&1 != 0, offset&2 != 0, true
}

// CopperBulbAxe removes one oxidation stage while preserving the bulb's
// powered and lit state. The unoxidized copper bulb has no further stage to
// scrape.
func CopperBulbAxe(state int32) (int32, bool) {
	itemID, lit, powered, ok := CopperBulbStateProperties(state)
	if !ok || itemID == FirstCopperBulbItem {
		return state, false
	}
	return CopperBulbBlockState(itemID-1, lit, powered), true
}

func IsCopperBulbState(state int32) bool {
	_, _, _, ok := CopperBulbStateProperties(state)
	return ok
}

func copperBulbDefinitions() []ExtendedBlockDefinition {
	definitions := make([]ExtendedBlockDefinition, 0, 4)
	for oxidation, prefix := range copperBulbOxidationNames {
		itemID := FirstCopperBulbItem + int32(oxidation)
		name := "minecraft:" + prefix + "_bulb"
		texture := prefix + "_bulb"
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: itemID, Name: name, TextureTop: texture, TextureBottom: texture,
			TextureSide: texture, TextureItem: texture, Category: CreativeFunctional,
			Hardness: 3, HarvestTool: ToolPickaxe, DropRuntimeID: itemID,
		})
		localizedOxidation := [...]string{"铜", "斑驳的铜", "风化的铜", "氧化的铜"}[oxidation]
		extendedBlockDisplayNames[name] = localizedOxidation + "灯泡"
	}
	return definitions
}

func copperBulbStateDefinition(state int32) (ExtendedBlockDefinition, bool) {
	itemID, lit, powered, ok := CopperBulbStateProperties(state)
	if !ok {
		return ExtendedBlockDefinition{}, false
	}
	base, exists := extendedBlockByID[itemID]
	if !exists {
		return ExtendedBlockDefinition{}, false
	}
	texture := base.TextureItem
	if lit {
		texture += "_lit"
	}
	if powered {
		texture += "_powered"
	}
	base.RuntimeID = state
	base.TextureTop, base.TextureBottom, base.TextureSide, base.TextureItem = texture, texture, texture, texture
	return base, true
}

// BlockDropCountRange returns the base quantity range before enchantment bonuses.
func BlockDropCountRange(blockID int32) (int, int) {
	if count, _, ok := SeaPickleStateProperties(blockID); ok {
		return count, count
	}
	if _, _, age, ok := ShelfMushroomStateProperties(blockID); ok && age == 1 {
		return 2, 2
	}
	if definition, ok := ExtendedBlockByID(BlockItemForState(blockID)); ok {
		if definition.DropsNothing {
			return 0, 0
		}
		if definition.DropCountMax > definition.DropCountMin || definition.DropCountMin > 0 {
			return definition.DropCountMin, definition.DropCountMax
		}
	}
	if IsDoubleSlabState(blockID) {
		return 2, 2
	}
	switch blockID {
	case ItemSeaLantern:
		return 2, 3
	case 89: // Glowstone
		return 2, 4
	case 103: // Melon
		return 3, 7
	case 73: // Redstone ore
		return 4, 5
	case 74: // Lapis lazuli ore
		return 4, 9
	default:
		return 1, 1
	}
}

// StrippedWoodBlockVariant returns the stripped-log or stripped-stem runtime ID
// corresponding to a wood block, including legacy oak and spruce log IDs.
func StrippedWoodBlockVariant(runtimeID int32) (int32, bool) {
	switch runtimeID {
	case 17:
		runtimeID = extendedBlockByName["minecraft:stripped_oak_log"].RuntimeID
	case 22:
		runtimeID = extendedBlockByName["minecraft:stripped_spruce_log"].RuntimeID
	default:
		definition, ok := ExtendedBlockByID(runtimeID)
		if !ok || definition.StrippedVariantID == 0 {
			return 0, false
		}
		return definition.StrippedVariantID, true
	}
	return runtimeID, runtimeID != 0
}

func IsExtendedLeaves(runtimeID int32) bool {
	return runtimeID == 18 || runtimeID == 21 || runtimeID == 23 ||
		runtimeID >= 10060 && runtimeID <= 10062 || runtimeID >= FirstAdditionalLeaves && runtimeID < FirstAdditionalLeaves+8
}

func LeafSaplingDropID(blockID int32) int32 {
	switch blockID {
	case 18: // Oak leaves
		return 6
	case 21: // Birch leaves
		return FirstAdditionalSapling + 1
	case 23: // Spruce leaves
		return FirstAdditionalSapling
	}
	if blockID >= 10060 && blockID <= 10062 {
		return 10063
	}
	if !IsExtendedLeaves(blockID) {
		return 0
	}
	if definition, ok := ExtendedBlockByID(blockID); ok {
		return definition.DropRuntimeID
	}
	return 0
}

func IsExtendedFoliage(runtimeID int32) bool {
	return runtimeID == ItemCobweb || IsCocoaPod(runtimeID) || IsCeilingPlant(runtimeID) || IsSeagrass(runtimeID) || IsKelp(runtimeID) || IsSmallDripleaf(runtimeID) || IsBigDripleaf(runtimeID) || IsLeafLitter(runtimeID) || IsCoralPlantBlock(runtimeID) || IsCoralFanBlock(runtimeID) || runtimeID == 10063 || runtimeID == 10100 || IsSmallFlower(runtimeID) || IsTallFlowerBlock(runtimeID) || IsBush(runtimeID) || IsCactusFlower(runtimeID) || IsDryGrass(runtimeID) || IsAdditionalTreeSapling(runtimeID) || IsTorch(runtimeID) || IsChorusBlock(runtimeID)
}

// IsBambooBlock reports whether a runtime state is a bamboo stalk segment.
func IsBambooBlock(runtimeID int32) bool { return runtimeID == ItemBamboo }

// IsBambooSoil reports the common soil blocks bamboo can root into.
func IsBambooSoil(blockID int32) bool {
	if blockID == ItemDirt || blockID == ItemGrass || blockID == 2 || blockID == 3 || blockID == 12 || blockID == 13 || blockID == 60 || blockID == 110 || blockID == 14206 || blockID == 14205 {
		return true
	}
	for _, name := range [...]string{"coarse_dirt", "rooted_dirt", "moss_block", "mud", "muddy_mangrove_roots", "red_sand"} {
		if block, ok := ExtendedBlockByName("minecraft:" + name); ok && block.RuntimeID == blockID {
			return true
		}
	}
	return false
}

// IsCocoaSupportBlock reports the jungle logs and wood blocks cocoa may grow on.
func IsCocoaSupportBlock(state int32) bool {
	for _, name := range [...]string{"jungle_log", "jungle_wood", "stripped_jungle_log", "stripped_jungle_wood"} {
		if definition, ok := ExtendedBlockByName("minecraft:" + name); ok && definition.RuntimeID == state {
			return true
		}
	}
	return false
}

// IsTorch reports whether a runtime ID uses the crossed-plane torch model.
func IsTorch(runtimeID int32) bool {
	return runtimeID == ItemTorch || runtimeID == ItemSoulTorch || runtimeID == ItemCopperTorch || runtimeID == ItemRedstoneTorch || runtimeID == 75 || runtimeID == 76
}

func IsFlowerPlantBlock(blockID int32) bool {
	return IsSmallFlower(blockID) || IsTallFlowerBlock(blockID)
}

// IsSmallFlower reports whether runtimeID uses the single-block crossed-plane plant model.
func IsSmallFlower(runtimeID int32) bool {
	return runtimeID >= FirstSmallFlower && runtimeID <= LastSmallFlower ||
		runtimeID == ItemDandelion || runtimeID == ItemPoppy || runtimeID == ItemWitherRose ||
		runtimeID == ItemTorchflower || runtimeID == ItemClosedEyeblossom || runtimeID == ItemOpenEyeblossom ||
		runtimeID == ItemFireflyBush ||
		runtimeID == ItemPinkPetals || runtimeID == ItemWildflowers ||
		runtimeID >= ItemBrownMushroom && runtimeID <= ItemNetherSprouts
}

func IsGroundPetalPlant(runtimeID int32) bool {
	return runtimeID == ItemPinkPetals || runtimeID == ItemWildflowers
}

func GroundPetalStemTextureID(runtimeID int32) int32 {
	switch runtimeID {
	case ItemPinkPetals:
		return PinkPetalsStemTextureID
	case ItemWildflowers:
		return WildflowersStemTextureID
	default:
		return 0
	}
}

func IsTallFlowerItem(itemID int32) bool {
	return itemID >= FirstTallFlower && itemID <= LastTallFlower || itemID == ItemTallGrass || itemID == ItemLargeFern || itemID == ItemPitcherPlant
}

func IsTallGrassOrLargeFern(itemID int32) bool {
	return itemID == ItemTallGrass || itemID == ItemLargeFern
}

func IsTallFlowerBlock(blockID int32) bool {
	if IsTallFlowerItem(blockID) {
		return true
	}
	return blockID >= TallFlowerStateBase && blockID < TallFlowerStateBase+7
}

// TallFlowerBlockState returns the lower item block or its paired upper-half state.
func TallFlowerBlockState(itemID int32, upper bool) (int32, bool) {
	if !IsTallFlowerItem(itemID) {
		return itemID, false
	}
	if !upper {
		return itemID, true
	}
	index := itemID - FirstTallFlower
	if itemID == ItemTallGrass {
		index = 4
	} else if itemID == ItemLargeFern {
		index = 5
	} else if itemID == ItemPitcherPlant {
		index = 6
	}
	return TallFlowerStateBase + index, true
}

// TallFlowerStateProperties resolves a double-height flower block state.
func TallFlowerStateProperties(blockID int32) (itemID int32, upper bool, ok bool) {
	if IsTallFlowerItem(blockID) {
		return blockID, false, true
	}
	if blockID < TallFlowerStateBase || blockID >= TallFlowerStateBase+7 {
		return 0, false, false
	}
	index := blockID - TallFlowerStateBase
	if index < 4 {
		return FirstTallFlower + index, true, true
	}
	if index == 4 {
		return ItemTallGrass, true, true
	}
	if index == 5 {
		return ItemLargeFern, true, true
	}
	return ItemPitcherPlant, true, true
}

// TallFlowerOtherHalf returns the paired block position offset and state.
func TallFlowerOtherHalf(blockID int32) (itemID int32, dy int32, otherState int32, ok bool) {
	itemID, upper, ok := TallFlowerStateProperties(blockID)
	if !ok {
		return 0, 0, 0, false
	}
	other, _ := TallFlowerBlockState(itemID, !upper)
	if upper {
		return itemID, -1, other, true
	}
	return itemID, 1, other, true
}

func TallFlowerItemTextureName(itemID int32) string {
	if !IsTallFlowerItem(itemID) {
		return ""
	}
	definition, ok := ExtendedBlockByID(itemID)
	if !ok {
		return ""
	}
	if definition.TextureItem != "" {
		return definition.TextureItem
	}
	return definition.TextureSide
}

// IsFlowerSoilBlock reports whether a block can support a small flower.
func IsFlowerSoilBlock(blockID int32) bool {
	if blockID == ItemGrass || blockID == ItemDirt || blockID == 87 { // netherrack
		return true
	}
	definition, ok := ExtendedBlockByID(blockID)
	if !ok {
		return false
	}
	switch definition.Name {
	case "minecraft:podzol", "minecraft:mycelium", "minecraft:coarse_dirt", "minecraft:rooted_dirt", "minecraft:moss_block", "minecraft:mud", "minecraft:muddy_mangrove_roots", "minecraft:farmland", "minecraft:crimson_nylium", "minecraft:warped_nylium", "minecraft:soul_soil", "minecraft:soul_sand", "minecraft:netherrack":
		return true
	default:
		return false
	}
}

func ExtendedBlockItemTextureName(runtimeID int32) string {
	if runtimeID >= TurtleEggTextureBase && runtimeID <= TurtleEggTextureBase+2 {
		return [...]string{"turtle_egg", "turtle_egg_slightly_cracked", "turtle_egg_very_cracked"}[runtimeID-TurtleEggTextureBase]
	}
	if texture := TallFlowerItemTextureName(runtimeID); texture != "" {
		return texture
	}
	if IsCushionBlock(runtimeID) {
		return cushionColors[runtimeID-FirstCushionBlock].name + "_cushion"
	}
	switch runtimeID {
	case 10060:
		return "red_poplar_leaves"
	case 10061:
		return "orange_poplar_leaves"
	case 10062:
		return "yellow_poplar_leaves"
	case 10063:
		return "poplar_sapling"
	case 10100:
		return "red_shrub"
	case ItemShelfMushroom:
		return "shelf_mushroom_stage0"
	default:
		if definition, ok := ExtendedBlockByID(runtimeID); ok {
			if definition.TextureItem != "" {
				return definition.TextureItem
			}
			return definition.TextureSide
		}
		return ""
	}
}

var extendedBlockDisplayNames = map[string]string{
	"minecraft:brittle_ice":             "脆冰",
	"minecraft:ice_crystal":             "冰晶",
	"minecraft:chiseled_soulshale":      "雕纹灵魂页岩",
	"minecraft:packed_ice_bricks":       "浮冰砖",
	"minecraft:snow_bricks":             "雪砖",
	"minecraft:polished_calcite":        "磨制方解石",
	"minecraft:polished_calcite_bricks": "磨制方解石砖",
	"minecraft:trial_spawner":           "试炼刷怪笼",
	"minecraft:creaking_heart":          "嘎枝之心",
	"minecraft:spruce_slab":             "云杉木台阶",
	"minecraft:birch_slab":              "白桦木台阶",
	"minecraft:jungle_slab":             "丛林木台阶",
	"minecraft:acacia_slab":             "金合欢木台阶",
	"minecraft:dark_oak_slab":           "深色橡木台阶",
	"minecraft:mangrove_slab":           "红树木台阶",
	"minecraft:cherry_slab":             "樱花木台阶",
	"minecraft:pale_oak_slab":           "苍白橡木台阶",
	"minecraft:poplar_slab":             "杨木台阶",
	"minecraft:bamboo_slab":             "竹台阶",
	"minecraft:bamboo_mosaic_slab":      "竹马赛克台阶",
	"minecraft:crimson_slab":            "绯红菌柄台阶",
	"minecraft:warped_slab":             "诡异菌柄台阶",
	"minecraft:cinnabar":                "朱砂块",
	"minecraft:polished_cinnabar":       "磨制朱砂块",
	"minecraft:chiseled_cinnabar":       "錾制朱砂块",
	"minecraft:cinnabar_bricks":         "朱砂砖",
	"minecraft:sulfur":                  "硫磺块",
	"minecraft:polished_sulfur":         "磨制硫磺块",
	"minecraft:chiseled_sulfur":         "錾制硫磺块",
	"minecraft:sulfur_bricks":           "硫磺砖",
	"minecraft:potent_sulfur":           "强效硫磺块",
	"minecraft:poplar_planks":           "杨木木板",
	"minecraft:poplar_log":              "杨木原木",
	"minecraft:stripped_poplar_log":     "去皮杨木原木",
	"minecraft:poplar_wood":             "杨木",
	"minecraft:stripped_poplar_wood":    "去皮杨木",
	"minecraft:oak_wood":                "橡木",
	"minecraft:stripped_oak_wood":       "去皮橡木",
	"minecraft:spruce_wood":             "云杉木",
	"minecraft:stripped_spruce_wood":    "去皮云杉木",
	"minecraft:birch_wood":              "白桦木",
	"minecraft:stripped_birch_wood":     "去皮白桦木",
	"minecraft:jungle_wood":             "丛林木",
	"minecraft:stripped_jungle_wood":    "去皮丛林木",
	"minecraft:acacia_wood":             "金合欢木",
	"minecraft:stripped_acacia_wood":    "去皮金合欢木",
	"minecraft:dark_oak_wood":           "深色橡木",
	"minecraft:stripped_dark_oak_wood":  "去皮深色橡木",
	"minecraft:mangrove_wood":           "红树木",
	"minecraft:stripped_mangrove_wood":  "去皮红树木",
	"minecraft:cherry_wood":             "樱花木",
	"minecraft:stripped_cherry_wood":    "去皮樱花木",
	"minecraft:pale_oak_wood":           "苍白橡木",
	"minecraft:stripped_pale_oak_wood":  "去皮苍白橡木",
	"minecraft:crimson_hyphae":          "绯红菌核",
	"minecraft:stripped_crimson_hyphae": "去皮绯红菌核",
	"minecraft:warped_hyphae":           "诡异菌核",
	"minecraft:stripped_warped_hyphae":  "去皮诡异菌核",
	"minecraft:red_poplar_leaves":       "红色杨木树叶",
	"minecraft:orange_poplar_leaves":    "橙色杨木树叶",
	"minecraft:yellow_poplar_leaves":    "黄色杨木树叶",
	"minecraft:poplar_sapling":          "杨木树苗",
	"minecraft:red_shrub":               "红灌木",
	"minecraft:straw_bed":               "稻草床",
}

func init() {
	for _, slab := range colorSlabDefinitions {
		extendedBlockDisplayNames[slab.Name] = slab.DisplayName
	}
	for _, slab := range masonrySlabDefinitions {
		extendedBlockDisplayNames[slab.Name] = slab.DisplayName
	}
	for _, stair := range colorStairDefinitions {
		extendedBlockDisplayNames[stair.Name] = stair.DisplayName
	}
}
