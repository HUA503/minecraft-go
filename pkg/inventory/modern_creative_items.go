package inventory

// ModernCreativeItemDefinition describes a vanilla creative item added beyond
// the project's legacy numeric item table, with its registry name and sprite.
type ModernCreativeItemDefinition struct {
	RuntimeID int32
	Name      string
	Display   string
	Texture   string
	Category  CreativeCategory
	MaxStack  int
}

const FirstColoredBannerItem int32 = 30000

const ItemOminousBottle int32 = 16184

const (
	ItemPrismarineCrystals     int32 = 16110
	ItemRedstoneTorch          int32 = 16618
	ItemFrame                  int32 = 16600
	ItemGlowItemFrame          int32 = 16601
	ItemPainting               int32 = 16625
	ItemPowderSnow             int32 = 16626
	ItemAmethystShard          int32 = 16000
	ItemBlazePowder            int32 = 16001
	ItemBlazeRod               int32 = 16002
	ItemCopperNugget           int32 = 16003
	ItemModernBowl             int32 = 281 // Shared with the bowl returned by soups.
	ItemCharcoal               int32 = 16005
	ItemGhastTear              int32 = 16006
	ItemEchoShard              int32 = 16007
	ItemNautilusShell          int32 = 16008
	ItemArmorStand             int32 = 16850
	ItemDiscFragment5          int32 = 16009
	ItemDragonBreath           int32 = 16010
	ItemFermentedSpiderEye     int32 = 16011
	ItemGlassBottle            int32 = 16012
	ItemHoneycomb              int32 = 16013
	ItemRabbitHide             int32 = 16014
	ItemRabbitFoot             int32 = 16124
	ItemPumpkinSeeds           int32 = 16500
	ItemMelonSeeds             int32 = 16501
	ItemTorchflowerSeeds       int32 = 16502
	ItemPitcherPod             int32 = 16503
	ItemCocoaBeans             int32 = 16515
	ItemIronNugget             int32 = 16100
	ItemNetherBrick            int32 = 16117
	ItemResinClump             int32 = 16103
	ItemSlimeBall              int32 = 16108
	ItemResinBrick             int32 = 16118
	ItemPaper                  int32 = 16119
	ItemNetherWart             int32 = 16121
	ItemGlowstoneDust          int32 = 16122
	ItemSugar                  int32 = 16123
	ItemGlisteringMelon        int32 = 16125
	ItemMagmaCream             int32 = 16126
	ItemTurtleHelmet           int32 = 16127
	ItemBreezeRod              int32 = 16113
	ItemMace                   int32 = 16216
	ItemHeavyCore              int32 = 16217
	ItemStrawBed               int32 = 16218
	ItemWoodenSpear            int32 = 16219
	ItemStoneSpear             int32 = 16220
	ItemCopperSpear            int32 = 16221
	ItemIronSpear              int32 = 16222
	ItemGoldenSpear            int32 = 16223
	ItemDiamondSpear           int32 = 16224
	ItemNetheriteSpear         int32 = 16225
	ItemSpyglass               int32 = 16226
	ItemTrident                int32 = 16227
	ItemLeatherHorseArmor      int32 = 16228
	ItemCopperHorseArmor       int32 = 16229
	ItemIronHorseArmor         int32 = 16230
	ItemGoldenHorseArmor       int32 = 16231
	ItemDiamondHorseArmor      int32 = 16232
	ItemNetheriteHorseArmor    int32 = 16233
	ItemWolfArmor              int32 = 16234
	ItemCopperNautilusArmor    int32 = 16235
	ItemIronNautilusArmor      int32 = 16236
	ItemGoldenNautilusArmor    int32 = 16237
	ItemDiamondNautilusArmor   int32 = 16238
	ItemNetheriteNautilusArmor int32 = 16239
	ItemTotemOfUndying         int32 = 16256
	ItemShield                 int32 = 16257
	ItemEndCrystal             int32 = 16258
	ItemWindCharge             int32 = 16259
	ItemCrossbow               int32 = 16260
	ItemSpectralArrow          int32 = 16261
	ItemTippedArrow            int32 = 16262
	ItemTrialSpawner           int32 = 16263
	ItemCreakingHeart          int32 = 16264
	ItemWhiteDye               int32 = 17000
	ItemOrangeDye              int32 = 17001
	ItemMagentaDye             int32 = 17002
	ItemLightBlueDye           int32 = 17003
	ItemYellowDye              int32 = 17004
	ItemLimeDye                int32 = 17005
	ItemPinkDye                int32 = 17006
	ItemGrayDye                int32 = 17007
	ItemLightGrayDye           int32 = 17008
	ItemCyanDye                int32 = 17009
	ItemPurpleDye              int32 = 17010
	ItemBlueDye                int32 = 17011
	ItemBrownDye               int32 = 17012
	ItemGreenDye               int32 = 17013
	ItemRedDye                 int32 = 17014
	ItemBlackDye               int32 = 17015
)

const (
	ItemJukebox int32 = 84

	ItemMusicDisc13              int32 = 16265
	ItemMusicDiscCat             int32 = 16266
	ItemMusicDiscBlocks          int32 = 16267
	ItemMusicDiscChirp           int32 = 16268
	ItemMusicDiscFar             int32 = 16269
	ItemMusicDiscMall            int32 = 16270
	ItemMusicDiscMellohi         int32 = 16271
	ItemMusicDiscStal            int32 = 16272
	ItemMusicDiscStrad           int32 = 16273
	ItemMusicDiscWard            int32 = 16274
	ItemMusicDisc11              int32 = 16275
	ItemMusicDiscCreatorMusicBox int32 = 16276
	ItemMusicDiscWait            int32 = 16277
	ItemMusicDiscCreator         int32 = 16278
	ItemMusicDiscPrecipice       int32 = 16279
	ItemMusicDiscOtherside       int32 = 16280
	ItemMusicDiscRelic           int32 = 16281
	ItemMusicDisc5               int32 = 16282
	ItemMusicDiscPigstep         int32 = 16283
	ItemMusicDiscTears           int32 = 16284
	ItemMusicDiscLavaChicken     int32 = 16285
	ItemMusicDiscBounce          int32 = 16286
	ItemMusicDiscFlurry          int32 = 16287
	ItemIceBall                  int32 = 16288
)

const (
	ItemCodBucket            int32 = 16400
	ItemSalmonBucket         int32 = 16401
	ItemTropicalFishBucket   int32 = 16402
	ItemPufferfishBucket     int32 = 16403
	ItemAxolotlBucket        int32 = 16404
	ItemTadpoleBucket        int32 = 16405
	ItemSulfurCubeBucket     int32 = 16406
	ItemPowderSnowBucket     int32 = 16407
	ItemBrush                int32 = 16408
	ItemNameTag              int32 = 16409
	ItemLead                 int32 = 16410
	ItemBundle               int32 = 16411
	ItemRecoveryCompass      int32 = 16412
	ItemClock                int32 = 16413
	ItemMap                  int32 = 16414
	ItemCompass              int32 = 345
	ItemWritableBook         int32 = 16415
	ItemWrittenBook          int32 = 16465
	ItemEnchantedBook        int32 = 16466
	ItemElytra               int32 = 16416
	ItemSaddle               int32 = 16417
	ItemHarness              int32 = 16418
	ItemCarrotOnAStick       int32 = 16419
	ItemWarpedFungusOnAStick int32 = 16420
	ItemOakChestBoat         int32 = 16421
	ItemSpruceBoat           int32 = 16422
	ItemSpruceChestBoat      int32 = 16423
	ItemBirchBoat            int32 = 16424
	ItemBirchChestBoat       int32 = 16425
	ItemJungleBoat           int32 = 16426
	ItemJungleChestBoat      int32 = 16427
	ItemAcaciaBoat           int32 = 16428
	ItemAcaciaChestBoat      int32 = 16429
	ItemDarkOakBoat          int32 = 16430
	ItemDarkOakChestBoat     int32 = 16431
	ItemMangroveBoat         int32 = 16432
	ItemMangroveChestBoat    int32 = 16433
	ItemCherryBoat           int32 = 16434
	ItemCherryChestBoat      int32 = 16435
	ItemPaleOakBoat          int32 = 16436
	ItemPaleOakChestBoat     int32 = 16437
	ItemPoplarBoat           int32 = 16438
	ItemPoplarChestBoat      int32 = 16439
	ItemBambooRaft           int32 = 16440
	ItemBambooChestRaft      int32 = 16441
	ItemRail                 int32 = 16442
	ItemPoweredRail          int32 = 16443
	ItemDetectorRail         int32 = 16444
	ItemWaterPotion          int32 = 17804
	ItemSplashPotion         int32 = 17805
	ItemLingeringPotion      int32 = 17806
	ItemActivatorRail        int32 = 16445
	ItemHopperMinecart       int32 = 16446
	ItemTNTMinecart          int32 = 16447
	ItemGoatHorn             int32 = 16448
)

const (
	ItemWhiteBundle     int32 = 16449
	ItemOrangeBundle    int32 = 16450
	ItemMagentaBundle   int32 = 16451
	ItemLightBlueBundle int32 = 16452
	ItemYellowBundle    int32 = 16453
	ItemLimeBundle      int32 = 16454
	ItemPinkBundle      int32 = 16455
	ItemGrayBundle      int32 = 16456
	ItemLightGrayBundle int32 = 16457
	ItemCyanBundle      int32 = 16458
	ItemPurpleBundle    int32 = 16459
	ItemBlueBundle      int32 = 16460
	ItemBrownBundle     int32 = 16461
	ItemGreenBundle     int32 = 16462
	ItemRedBundle       int32 = 16463
	ItemBlackBundle     int32 = 16464
)

const FirstSignItem int32 = 16700

const FirstOperatorItem int32 = 21000

var modernCreativeItemDefinitions = [...]ModernCreativeItemDefinition{
	{FirstOperatorItem + 0, "minecraft:command_block", "命令方块", "command_block_front", CreativeOperator, 64},
	{FirstOperatorItem + 1, "minecraft:chain_command_block", "连锁型命令方块", "chain_command_block_front", CreativeOperator, 64},
	{FirstOperatorItem + 2, "minecraft:repeating_command_block", "循环型命令方块", "repeating_command_block_front", CreativeOperator, 64},
	{FirstOperatorItem + 3, "minecraft:command_block_minecart", "命令方块矿车", "command_block_minecart", CreativeOperator, 1},
	{FirstOperatorItem + 4, "minecraft:jigsaw", "拼图方块", "jigsaw_top", CreativeOperator, 64},
	{FirstOperatorItem + 5, "minecraft:structure_block", "结构方块", "structure_block", CreativeOperator, 64},
	{FirstOperatorItem + 6, "minecraft:structure_void", "结构空位", "structure_void", CreativeOperator, 64},
	{FirstOperatorItem + 7, "minecraft:barrier", "屏障", "barrier", CreativeOperator, 64},
	{FirstOperatorItem + 8, "minecraft:debug_stick", "调试棒", "stick", CreativeOperator, 1},
	{FirstOperatorItem + 9, "minecraft:light", "光源方块", "light_15", CreativeOperator, 64},
	{FirstOperatorItem + 10, "minecraft:knowledge_book", "知识之书", "knowledge_book", CreativeOperator, 1},
	{FirstOperatorItem + 11, "minecraft:petrified_oak_slab", "石化橡木台阶", "stone", CreativeOperator, 64},
	{ItemEnderChest, "minecraft:ender_chest", "末影箱", "ender_chest", CreativeFunctional, 64},
	{FirstCopperChestItem + 0, "minecraft:copper_chest", "铜箱子", "copper_chest", CreativeFunctional, 64},
	{FirstCopperChestItem + 1, "minecraft:waxed_copper_chest", "涂蜡铜箱子", "waxed_copper_chest", CreativeFunctional, 64},
	{FirstCopperChestItem + 2, "minecraft:exposed_copper_chest", "斑驳铜箱子", "exposed_copper_chest", CreativeFunctional, 64},
	{FirstCopperChestItem + 3, "minecraft:waxed_exposed_copper_chest", "涂蜡斑驳铜箱子", "waxed_exposed_copper_chest", CreativeFunctional, 64},
	{FirstCopperChestItem + 4, "minecraft:weathered_copper_chest", "风化铜箱子", "weathered_copper_chest", CreativeFunctional, 64},
	{FirstCopperChestItem + 5, "minecraft:waxed_weathered_copper_chest", "涂蜡风化铜箱子", "waxed_weathered_copper_chest", CreativeFunctional, 64},
	{FirstCopperChestItem + 6, "minecraft:oxidized_copper_chest", "氧化铜箱子", "oxidized_copper_chest", CreativeFunctional, 64},
	{FirstCopperChestItem + 7, "minecraft:waxed_oxidized_copper_chest", "涂蜡氧化铜箱子", "waxed_oxidized_copper_chest", CreativeFunctional, 64},
	{ItemSkeletonSkull, "minecraft:skeleton_skull", "骷髅头颅", "skeleton_skull", CreativeDecoration, 64},
	{ItemWitherSkeletonSkull, "minecraft:wither_skeleton_skull", "凋灵骷髅头颅", "wither_skeleton_skull", CreativeDecoration, 64},
	{ItemPlayerHead, "minecraft:player_head", "玩家头颅", "player_head", CreativeDecoration, 64},
	{ItemZombieHead, "minecraft:zombie_head", "僵尸头颅", "zombie_head", CreativeDecoration, 64},
	{ItemCreeperHead, "minecraft:creeper_head", "苦力怕头颅", "creeper_head", CreativeDecoration, 64},
	{ItemPiglinHead, "minecraft:piglin_head", "猪灵头颅", "piglin_head", CreativeDecoration, 64},
	{ItemDragonHead, "minecraft:dragon_head", "末影龙头颅", "dragon_head", CreativeDecoration, 64},
	{FirstCopperGolemStatueItem + 0, "minecraft:copper_golem_statue", "铜傀儡雕像", "copper_golem_statue", CreativeFunctional, 64},
	{FirstCopperGolemStatueItem + 1, "minecraft:exposed_copper_golem_statue", "斑驳铜傀儡雕像", "exposed_copper_golem_statue", CreativeFunctional, 64},
	{FirstCopperGolemStatueItem + 2, "minecraft:weathered_copper_golem_statue", "风化铜傀儡雕像", "weathered_copper_golem_statue", CreativeFunctional, 64},
	{FirstCopperGolemStatueItem + 3, "minecraft:oxidized_copper_golem_statue", "氧化铜傀儡雕像", "oxidized_copper_golem_statue", CreativeFunctional, 64},
	{FirstCopperGolemStatueItem + 4, "minecraft:waxed_copper_golem_statue", "涂蜡铜傀儡雕像", "waxed_copper_golem_statue", CreativeFunctional, 64},
	{FirstCopperGolemStatueItem + 5, "minecraft:waxed_exposed_copper_golem_statue", "涂蜡斑驳铜傀儡雕像", "waxed_exposed_copper_golem_statue", CreativeFunctional, 64},
	{FirstCopperGolemStatueItem + 6, "minecraft:waxed_weathered_copper_golem_statue", "涂蜡风化铜傀儡雕像", "waxed_weathered_copper_golem_statue", CreativeFunctional, 64},
	{FirstCopperGolemStatueItem + 7, "minecraft:waxed_oxidized_copper_golem_statue", "涂蜡氧化铜傀儡雕像", "waxed_oxidized_copper_golem_statue", CreativeFunctional, 64},
	{FirstColoredBannerItem + 0, "minecraft:white_banner", "白色旗帜", "white_banner", CreativeDecoration, 16},
	{FirstColoredBannerItem + 1, "minecraft:orange_banner", "橙色旗帜", "orange_banner", CreativeDecoration, 16},
	{FirstColoredBannerItem + 2, "minecraft:magenta_banner", "品红色旗帜", "magenta_banner", CreativeDecoration, 16},
	{FirstColoredBannerItem + 3, "minecraft:light_blue_banner", "淡蓝色旗帜", "light_blue_banner", CreativeDecoration, 16},
	{FirstColoredBannerItem + 4, "minecraft:yellow_banner", "黄色旗帜", "yellow_banner", CreativeDecoration, 16},
	{FirstColoredBannerItem + 5, "minecraft:lime_banner", "黄绿色旗帜", "lime_banner", CreativeDecoration, 16},
	{FirstColoredBannerItem + 6, "minecraft:pink_banner", "粉红色旗帜", "pink_banner", CreativeDecoration, 16},
	{FirstColoredBannerItem + 7, "minecraft:gray_banner", "灰色旗帜", "gray_banner", CreativeDecoration, 16},
	{FirstColoredBannerItem + 8, "minecraft:light_gray_banner", "浅灰色旗帜", "light_gray_banner", CreativeDecoration, 16},
	{FirstColoredBannerItem + 9, "minecraft:cyan_banner", "青色旗帜", "cyan_banner", CreativeDecoration, 16},
	{FirstColoredBannerItem + 10, "minecraft:purple_banner", "紫色旗帜", "purple_banner", CreativeDecoration, 16},
	{FirstColoredBannerItem + 11, "minecraft:blue_banner", "蓝色旗帜", "blue_banner", CreativeDecoration, 16},
	{FirstColoredBannerItem + 12, "minecraft:brown_banner", "棕色旗帜", "brown_banner", CreativeDecoration, 16},
	{FirstColoredBannerItem + 13, "minecraft:green_banner", "绿色旗帜", "green_banner", CreativeDecoration, 16},
	{FirstColoredBannerItem + 14, "minecraft:red_banner", "红色旗帜", "red_banner", CreativeDecoration, 16},
	{FirstColoredBannerItem + 15, "minecraft:black_banner", "黑色旗帜", "black_banner", CreativeDecoration, 16},
	{FirstSignItem + 0, "minecraft:oak_sign", "橡木告示牌", "oak_sign", CreativeFunctional, 16},
	{FirstSignItem + 1, "minecraft:oak_hanging_sign", "橡木悬挂式告示牌", "oak_hanging_sign", CreativeFunctional, 16},
	{FirstSignItem + 2, "minecraft:spruce_sign", "云杉木告示牌", "spruce_sign", CreativeFunctional, 16},
	{FirstSignItem + 3, "minecraft:spruce_hanging_sign", "云杉木悬挂式告示牌", "spruce_hanging_sign", CreativeFunctional, 16},
	{FirstSignItem + 4, "minecraft:birch_sign", "白桦木告示牌", "birch_sign", CreativeFunctional, 16},
	{FirstSignItem + 5, "minecraft:birch_hanging_sign", "白桦木悬挂式告示牌", "birch_hanging_sign", CreativeFunctional, 16},
	{FirstSignItem + 6, "minecraft:jungle_sign", "丛林木告示牌", "jungle_sign", CreativeFunctional, 16},
	{FirstSignItem + 7, "minecraft:jungle_hanging_sign", "丛林木悬挂式告示牌", "jungle_hanging_sign", CreativeFunctional, 16},
	{FirstSignItem + 8, "minecraft:acacia_sign", "金合欢木告示牌", "acacia_sign", CreativeFunctional, 16},
	{FirstSignItem + 9, "minecraft:acacia_hanging_sign", "金合欢木悬挂式告示牌", "acacia_hanging_sign", CreativeFunctional, 16},
	{FirstSignItem + 10, "minecraft:dark_oak_sign", "深色橡木告示牌", "dark_oak_sign", CreativeFunctional, 16},
	{FirstSignItem + 11, "minecraft:dark_oak_hanging_sign", "深色橡木悬挂式告示牌", "dark_oak_hanging_sign", CreativeFunctional, 16},
	{FirstSignItem + 12, "minecraft:mangrove_sign", "红树木告示牌", "mangrove_sign", CreativeFunctional, 16},
	{FirstSignItem + 13, "minecraft:mangrove_hanging_sign", "红树木悬挂式告示牌", "mangrove_hanging_sign", CreativeFunctional, 16},
	{FirstSignItem + 14, "minecraft:cherry_sign", "樱花木告示牌", "cherry_sign", CreativeFunctional, 16},
	{FirstSignItem + 15, "minecraft:cherry_hanging_sign", "樱花木悬挂式告示牌", "cherry_hanging_sign", CreativeFunctional, 16},
	{FirstSignItem + 16, "minecraft:pale_oak_sign", "苍白橡木告示牌", "pale_oak_sign", CreativeFunctional, 16},
	{FirstSignItem + 17, "minecraft:pale_oak_hanging_sign", "苍白橡木悬挂式告示牌", "pale_oak_hanging_sign", CreativeFunctional, 16},
	{FirstSignItem + 18, "minecraft:poplar_sign", "杨木告示牌", "poplar_sign", CreativeFunctional, 16},
	{FirstSignItem + 19, "minecraft:poplar_hanging_sign", "杨木悬挂式告示牌", "poplar_hanging_sign", CreativeFunctional, 16},
	{FirstSignItem + 20, "minecraft:bamboo_sign", "竹告示牌", "bamboo_sign", CreativeFunctional, 16},
	{FirstSignItem + 21, "minecraft:bamboo_hanging_sign", "竹悬挂式告示牌", "bamboo_hanging_sign", CreativeFunctional, 16},
	{FirstSignItem + 22, "minecraft:crimson_sign", "绯红菌柄告示牌", "crimson_sign", CreativeFunctional, 16},
	{FirstSignItem + 23, "minecraft:crimson_hanging_sign", "绯红菌柄悬挂式告示牌", "crimson_hanging_sign", CreativeFunctional, 16},
	{FirstSignItem + 24, "minecraft:warped_sign", "诡异菌柄告示牌", "warped_sign", CreativeFunctional, 16},
	{FirstSignItem + 25, "minecraft:warped_hanging_sign", "诡异菌柄悬挂式告示牌", "warped_hanging_sign", CreativeFunctional, 16},
	{ItemRedstoneTorch, "minecraft:redstone_torch", "红石火把", "redstone_torch", CreativeRedstone, 64},
	{ItemBamboo, "minecraft:bamboo", "竹子", "bamboo", CreativeNatural, 64},
	{ItemFrame, "minecraft:item_frame", "物品展示框", "item_frame", CreativeFunctional, 64},
	{ItemGlowItemFrame, "minecraft:glow_item_frame", "荧光物品展示框", "glow_item_frame", CreativeFunctional, 64},
	{ItemPainting, "minecraft:painting", "画", "painting", CreativeFunctional, 64},
	{ItemArmorStand, "minecraft:armor_stand", "盔甲架", "armor_stand", CreativeFunctional, 16},
	{ItemPumpkinSeeds, "minecraft:pumpkin_seeds", "南瓜种子", "pumpkin_seeds", CreativeNatural, 64},
	{ItemMelonSeeds, "minecraft:melon_seeds", "西瓜种子", "melon_seeds", CreativeNatural, 64},
	{ItemTorchflowerSeeds, "minecraft:torchflower_seeds", "火把花种子", "torchflower_seeds", CreativeNatural, 64},
	{ItemPitcherPod, "minecraft:pitcher_pod", "瓶子草荚", "pitcher_pod", CreativeNatural, 64},
	{ItemCocoaBeans, "minecraft:cocoa_beans", "可可豆", "cocoa_beans", CreativeNatural, 64},
	{ItemAmethystShard, "minecraft:amethyst_shard", "紫水晶碎片", "amethyst_shard", CreativeMaterials, 64},
	{ItemBlazePowder, "minecraft:blaze_powder", "烈焰粉", "blaze_powder", CreativeMaterials, 64},
	{ItemBlazeRod, "minecraft:blaze_rod", "烈焰棒", "blaze_rod", CreativeMaterials, 64},
	{ItemCopperNugget, "minecraft:copper_nugget", "铜粒", "copper_nugget", CreativeMaterials, 64},
	{ItemModernBowl, "minecraft:bowl", "碗", "bowl", CreativeMaterials, 64},
	{ItemCharcoal, "minecraft:charcoal", "木炭", "charcoal", CreativeMaterials, 64},
	{ItemGhastTear, "minecraft:ghast_tear", "恶魂之泪", "ghast_tear", CreativeMaterials, 64},
	{ItemEchoShard, "minecraft:echo_shard", "回响碎片", "echo_shard", CreativeMaterials, 64},
	{ItemNautilusShell, "minecraft:nautilus_shell", "鹦鹉螺壳", "nautilus_shell", CreativeMaterials, 64},
	{ItemDiscFragment5, "minecraft:disc_fragment_5", "唱片残片", "disc_fragment_5", CreativeMaterials, 64},
	{ItemDragonBreath, "minecraft:dragon_breath", "龙息", "dragon_breath", CreativeMaterials, 64},
	{ItemFermentedSpiderEye, "minecraft:fermented_spider_eye", "发酵蜘蛛眼", "fermented_spider_eye", CreativeMaterials, 64},
	{ItemGlassBottle, "minecraft:glass_bottle", "玻璃瓶", "glass_bottle", CreativeMaterials, 64},
	{ItemHoneycomb, "minecraft:honeycomb", "蜂脾", "honeycomb", CreativeMaterials, 64},
	{ItemRabbitHide, "minecraft:rabbit_hide", "兔子皮", "rabbit_hide", CreativeMaterials, 64},
	{ItemIronNugget, "minecraft:iron_nugget", "\u94c1\u7c92", "iron_nugget", CreativeMaterials, 64},
	{16101, "minecraft:brown_egg", "\u68d5\u8272\u9e21\u86cb", "brown_egg", CreativeMaterials, 16},
	{16102, "minecraft:blue_egg", "\u84dd\u8272\u9e21\u86cb", "blue_egg", CreativeMaterials, 16},
	{ItemResinClump, "minecraft:resin_clump", "\u6811\u8102\u56e2", "resin_clump", CreativeMaterials, 64},
	{16104, "minecraft:ink_sac", "\u58a8\u56ca", "ink_sac", CreativeMaterials, 64},
	{16105, "minecraft:glow_ink_sac", "\u8367\u5149\u58a8\u56ca", "glow_ink_sac", CreativeMaterials, 64},
	{16106, "minecraft:turtle_scute", "\u6d77\u9f9f\u9cde\u7532", "turtle_scute", CreativeMaterials, 64},
	{16107, "minecraft:armadillo_scute", "\u72b0\u72f3\u9cde\u7532", "armadillo_scute", CreativeMaterials, 64},
	{ItemSlimeBall, "minecraft:slime_ball", "\u9ecf\u6db2\u7403", "slime_ball", CreativeMaterials, 64},
	{16109, "minecraft:prismarine_shard", "\u6d77\u6676\u788e\u7247", "prismarine_shard", CreativeMaterials, 64},
	{16110, "minecraft:prismarine_crystals", "\u6d77\u6676\u7802\u7c92", "prismarine_crystals", CreativeMaterials, 64},
	{16111, "minecraft:heart_of_the_sea", "\u6d77\u6d0b\u4e4b\u5fc3", "heart_of_the_sea", CreativeMaterials, 64},
	{16112, "minecraft:fire_charge", "\u706b\u7130\u5f39", "fire_charge", CreativeMaterials, 64},
	{ItemBreezeRod, "minecraft:breeze_rod", "\u65cb\u98ce\u68d2", "breeze_rod", CreativeMaterials, 64},
	{16114, "minecraft:nether_star", "\u4e0b\u754c\u4e4b\u661f", "nether_star", CreativeMaterials, 64},
	{16115, "minecraft:shulker_shell", "\u6f5c\u5f71\u58f3", "shulker_shell", CreativeMaterials, 64},
	{16116, "minecraft:popped_chorus_fruit", "\u7206\u88c2\u7d2b\u9882\u679c", "popped_chorus_fruit", CreativeMaterials, 64},
	{ItemNetherBrick, "minecraft:nether_brick", "\u4e0b\u754c\u7816", "nether_brick", CreativeMaterials, 64},
	{ItemResinBrick, "minecraft:resin_brick", "\u6811\u8102\u7816", "resin_brick", CreativeMaterials, 64},
	{ItemPaper, "minecraft:paper", "\u7eb8", "paper", CreativeMaterials, 64},
	{16120, "minecraft:firework_star", "\u70df\u706b\u4e4b\u661f", "firework_star", CreativeMaterials, 64},
	{ItemNetherWart, "minecraft:nether_wart", "\u4e0b\u754c\u75a3", "nether_wart", CreativeMaterials, 64},
	{ItemGlowstoneDust, "minecraft:glowstone_dust", "\u8367\u77f3\u7c89", "glowstone_dust", CreativeMaterials, 64},
	{ItemSugar, "minecraft:sugar", "\u7cd6", "sugar", CreativeMaterials, 64},
	{ItemRabbitFoot, "minecraft:rabbit_foot", "\u5154\u5b50\u811a", "rabbit_foot", CreativeMaterials, 64},
	{ItemGlisteringMelon, "minecraft:glistering_melon_slice", "\u95ea\u70c1\u7684\u897f\u74dc\u7247", "glistering_melon_slice", CreativeMaterials, 64},
	{ItemMagmaCream, "minecraft:magma_cream", "\u5ca9\u6d46\u818f", "magma_cream", CreativeMaterials, 64},
	{ItemTurtleHelmet, "minecraft:turtle_helmet", "\u6d77\u9f9f\u58f3", "turtle_helmet", CreativeMaterials, 1},
	{16128, "minecraft:phantom_membrane", "\u5e7b\u7ffc\u819c", "phantom_membrane", CreativeMaterials, 64},
	{16129, "minecraft:field_masoned_banner_pattern", "\u7816\u7eb9\u65d7\u5e1c\u56fe\u6848", "field_masoned_banner_pattern", CreativeMaterials, 1},
	{16130, "minecraft:bordure_indented_banner_pattern", "\u6ce2\u7eb9\u8fb9\u65d7\u5e1c\u56fe\u6848", "bordure_indented_banner_pattern", CreativeMaterials, 1},
	{16131, "minecraft:flower_banner_pattern", "\u65d7\u5e1c\u56fe\u6848", "flower_banner_pattern", CreativeMaterials, 1},
	{16132, "minecraft:creeper_banner_pattern", "\u65d7\u5e1c\u56fe\u6848", "creeper_banner_pattern", CreativeMaterials, 1},
	{16133, "minecraft:skull_banner_pattern", "\u65d7\u5e1c\u56fe\u6848", "skull_banner_pattern", CreativeMaterials, 1},
	{16134, "minecraft:mojang_banner_pattern", "\u65d7\u5e1c\u56fe\u6848", "mojang_banner_pattern", CreativeMaterials, 1},
	{16135, "minecraft:globe_banner_pattern", "\u65d7\u5e1c\u56fe\u6848", "globe_banner_pattern", CreativeMaterials, 1},
	{16136, "minecraft:piglin_banner_pattern", "\u65d7\u5e1c\u56fe\u6848", "piglin_banner_pattern", CreativeMaterials, 1},
	{16137, "minecraft:flow_banner_pattern", "\u65d7\u5e1c\u56fe\u6848", "flow_banner_pattern", CreativeMaterials, 1},
	{16138, "minecraft:guster_banner_pattern", "\u65d7\u5e1c\u56fe\u6848", "guster_banner_pattern", CreativeMaterials, 1},
	{16139, "minecraft:angler_pottery_sherd", "\u5782\u9493\u7eb9\u6837\u9676\u7247", "angler_pottery_sherd", CreativeMaterials, 64},
	{16140, "minecraft:archer_pottery_sherd", "\u5f13\u7bad\u7eb9\u6837\u9676\u7247", "archer_pottery_sherd", CreativeMaterials, 64},
	{16141, "minecraft:arms_up_pottery_sherd", "\u4e3e\u81c2\u7eb9\u6837\u9676\u7247", "arms_up_pottery_sherd", CreativeMaterials, 64},
	{16142, "minecraft:blade_pottery_sherd", "\u5229\u5203\u7eb9\u6837\u9676\u7247", "blade_pottery_sherd", CreativeMaterials, 64},
	{16143, "minecraft:brewer_pottery_sherd", "\u4f73\u917f\u7eb9\u6837\u9676\u7247", "brewer_pottery_sherd", CreativeMaterials, 64},
	{16144, "minecraft:burn_pottery_sherd", "\u70c8\u7130\u7eb9\u6837\u9676\u7247", "burn_pottery_sherd", CreativeMaterials, 64},
	{16145, "minecraft:danger_pottery_sherd", "\u5371\u673a\u7eb9\u6837\u9676\u7247", "danger_pottery_sherd", CreativeMaterials, 64},
	{16146, "minecraft:explorer_pottery_sherd", "\u63a2\u9669\u7eb9\u6837\u9676\u7247", "explorer_pottery_sherd", CreativeMaterials, 64},
	{16147, "minecraft:flow_pottery_sherd", "\u6da1\u6d41\u7eb9\u6837\u9676\u7247", "flow_pottery_sherd", CreativeMaterials, 64},
	{16148, "minecraft:friend_pottery_sherd", "\u631a\u53cb\u7eb9\u6837\u9676\u7247", "friend_pottery_sherd", CreativeMaterials, 64},
	{16149, "minecraft:guster_pottery_sherd", "\u65cb\u98ce\u7eb9\u6837\u9676\u7247", "guster_pottery_sherd", CreativeMaterials, 64},
	{16150, "minecraft:heart_pottery_sherd", "\u7231\u5fc3\u7eb9\u6837\u9676\u7247", "heart_pottery_sherd", CreativeMaterials, 64},
	{16151, "minecraft:heartbreak_pottery_sherd", "\u5fc3\u788e\u7eb9\u6837\u9676\u7247", "heartbreak_pottery_sherd", CreativeMaterials, 64},
	{16152, "minecraft:howl_pottery_sherd", "\u72fc\u568e\u7eb9\u6837\u9676\u7247", "howl_pottery_sherd", CreativeMaterials, 64},
	{16153, "minecraft:miner_pottery_sherd", "\u91c7\u77ff\u7eb9\u6837\u9676\u7247", "miner_pottery_sherd", CreativeMaterials, 64},
	{16154, "minecraft:mourner_pottery_sherd", "\u60b2\u6078\u7eb9\u6837\u9676\u7247", "mourner_pottery_sherd", CreativeMaterials, 64},
	{16155, "minecraft:plenty_pottery_sherd", "\u5bcc\u9976\u7eb9\u6837\u9676\u7247", "plenty_pottery_sherd", CreativeMaterials, 64},
	{16156, "minecraft:prize_pottery_sherd", "\u73cd\u5b9d\u7eb9\u6837\u9676\u7247", "prize_pottery_sherd", CreativeMaterials, 64},
	{16157, "minecraft:scrape_pottery_sherd", "\u522e\u524a\u7eb9\u6837\u9676\u7247", "scrape_pottery_sherd", CreativeMaterials, 64},
	{16158, "minecraft:sheaf_pottery_sherd", "\u9ea6\u6346\u7eb9\u6837\u9676\u7247", "sheaf_pottery_sherd", CreativeMaterials, 64},
	{16159, "minecraft:shelter_pottery_sherd", "\u6811\u836b\u7eb9\u6837\u9676\u7247", "shelter_pottery_sherd", CreativeMaterials, 64},
	{16160, "minecraft:skull_pottery_sherd", "\u5934\u9885\u7eb9\u6837\u9676\u7247", "skull_pottery_sherd", CreativeMaterials, 64},
	{16161, "minecraft:snort_pottery_sherd", "\u55c5\u63a2\u7eb9\u6837\u9676\u7247", "snort_pottery_sherd", CreativeMaterials, 64},
	{16162, "minecraft:netherite_upgrade_smithing_template", "\u953b\u9020\u6a21\u677f", "netherite_upgrade_smithing_template", CreativeMaterials, 64},
	{16163, "minecraft:sentry_armor_trim_smithing_template", "\u953b\u9020\u6a21\u677f", "sentry_armor_trim_smithing_template", CreativeMaterials, 64},
	{16164, "minecraft:vex_armor_trim_smithing_template", "\u953b\u9020\u6a21\u677f", "vex_armor_trim_smithing_template", CreativeMaterials, 64},
	{16165, "minecraft:wild_armor_trim_smithing_template", "\u953b\u9020\u6a21\u677f", "wild_armor_trim_smithing_template", CreativeMaterials, 64},
	{16166, "minecraft:coast_armor_trim_smithing_template", "\u953b\u9020\u6a21\u677f", "coast_armor_trim_smithing_template", CreativeMaterials, 64},
	{16167, "minecraft:dune_armor_trim_smithing_template", "\u953b\u9020\u6a21\u677f", "dune_armor_trim_smithing_template", CreativeMaterials, 64},
	{16168, "minecraft:wayfinder_armor_trim_smithing_template", "\u953b\u9020\u6a21\u677f", "wayfinder_armor_trim_smithing_template", CreativeMaterials, 64},
	{16169, "minecraft:raiser_armor_trim_smithing_template", "\u953b\u9020\u6a21\u677f", "raiser_armor_trim_smithing_template", CreativeMaterials, 64},
	{16170, "minecraft:shaper_armor_trim_smithing_template", "\u953b\u9020\u6a21\u677f", "shaper_armor_trim_smithing_template", CreativeMaterials, 64},
	{16171, "minecraft:host_armor_trim_smithing_template", "\u953b\u9020\u6a21\u677f", "host_armor_trim_smithing_template", CreativeMaterials, 64},
	{16172, "minecraft:ward_armor_trim_smithing_template", "\u953b\u9020\u6a21\u677f", "ward_armor_trim_smithing_template", CreativeMaterials, 64},
	{16173, "minecraft:silence_armor_trim_smithing_template", "\u953b\u9020\u6a21\u677f", "silence_armor_trim_smithing_template", CreativeMaterials, 64},
	{16174, "minecraft:tide_armor_trim_smithing_template", "\u953b\u9020\u6a21\u677f", "tide_armor_trim_smithing_template", CreativeMaterials, 64},
	{16175, "minecraft:snout_armor_trim_smithing_template", "\u953b\u9020\u6a21\u677f", "snout_armor_trim_smithing_template", CreativeMaterials, 64},
	{16176, "minecraft:rib_armor_trim_smithing_template", "\u953b\u9020\u6a21\u677f", "rib_armor_trim_smithing_template", CreativeMaterials, 64},
	{16177, "minecraft:eye_armor_trim_smithing_template", "\u953b\u9020\u6a21\u677f", "eye_armor_trim_smithing_template", CreativeMaterials, 64},
	{16178, "minecraft:spire_armor_trim_smithing_template", "\u953b\u9020\u6a21\u677f", "spire_armor_trim_smithing_template", CreativeMaterials, 64},
	{16179, "minecraft:flow_armor_trim_smithing_template", "\u953b\u9020\u6a21\u677f", "flow_armor_trim_smithing_template", CreativeMaterials, 64},
	{16180, "minecraft:bolt_armor_trim_smithing_template", "\u953b\u9020\u6a21\u677f", "bolt_armor_trim_smithing_template", CreativeMaterials, 64},
	{16181, "minecraft:experience_bottle", "\u9644\u9b54\u4e4b\u74f6", "experience_bottle", CreativeMaterials, 64},
	{16182, "minecraft:trial_key", "\u8bd5\u70bc\u94a5\u5319", "trial_key", CreativeMaterials, 64},
	{16183, "minecraft:ominous_trial_key", "\u4e0d\u7965\u8bd5\u70bc\u94a5\u5319", "ominous_trial_key", CreativeMaterials, 64},
	{ItemOminousBottle, "minecraft:ominous_bottle", "\u4e0d\u7965\u4e4b\u74f6", "ominous_bottle", CreativeMaterials, 64},
	{ItemHeavyCore, "minecraft:heavy_core", "\u91cd\u578b\u6838\u5fc3", "heavy_core", CreativeMaterials, 64},
	{ItemMace, "minecraft:mace", "\u91cd\u9524", "mace", CreativeCombat, 1},
	{ItemWoodenSpear, "minecraft:wooden_spear", "\u6728\u77db", "wooden_spear", CreativeCombat, 1},
	{ItemStoneSpear, "minecraft:stone_spear", "\u77f3\u77db", "stone_spear", CreativeCombat, 1},
	{ItemCopperSpear, "minecraft:copper_spear", "\u94dc\u77db", "copper_spear", CreativeCombat, 1},
	{ItemIronSpear, "minecraft:iron_spear", "\u94c1\u77db", "iron_spear", CreativeCombat, 1},
	{ItemGoldenSpear, "minecraft:golden_spear", "\u91d1\u77db", "golden_spear", CreativeCombat, 1},
	{ItemDiamondSpear, "minecraft:diamond_spear", "\u94bb\u77db", "diamond_spear", CreativeCombat, 1},
	{ItemNetheriteSpear, "minecraft:netherite_spear", "\u4e0b\u754c\u5408\u91d1\u77db", "netherite_spear", CreativeCombat, 1},
	{ItemSpyglass, "minecraft:spyglass", "\u671b\u8fdc\u955c", "spyglass", CreativeTools, 1},
	{ItemTrident, "minecraft:trident", "\u4e09\u53c9\u621f", "trident", CreativeCombat, 1},
	{ItemLeatherHorseArmor, "minecraft:leather_horse_armor", "\u76ae\u9769\u9a6c\u94e0", "leather_horse_armor", CreativeCombat, 1},
	{ItemCopperHorseArmor, "minecraft:copper_horse_armor", "\u94dc\u9a6c\u94e0", "copper_horse_armor", CreativeCombat, 1},
	{ItemIronHorseArmor, "minecraft:iron_horse_armor", "\u94c1\u9a6c\u94e0", "iron_horse_armor", CreativeCombat, 1},
	{ItemGoldenHorseArmor, "minecraft:golden_horse_armor", "\u91d1\u9a6c\u94e0", "golden_horse_armor", CreativeCombat, 1},
	{ItemDiamondHorseArmor, "minecraft:diamond_horse_armor", "\u94bb\u77f3\u9a6c\u94e0", "diamond_horse_armor", CreativeCombat, 1},
	{ItemNetheriteHorseArmor, "minecraft:netherite_horse_armor", "\u4e0b\u754c\u5408\u91d1\u9a6c\u94e0", "netherite_horse_armor", CreativeCombat, 1},
	{ItemWolfArmor, "minecraft:wolf_armor", "\u72fc\u94e0\u7532", "wolf_armor", CreativeCombat, 1},
	{ItemCopperNautilusArmor, "minecraft:copper_nautilus_armor", "\u94dc\u9e66\u9e49\u87ba\u76d4\u7532", "copper_nautilus_armor", CreativeCombat, 1},
	{ItemIronNautilusArmor, "minecraft:iron_nautilus_armor", "\u94c1\u9e66\u9e49\u87ba\u76d4\u7532", "iron_nautilus_armor", CreativeCombat, 1},
	{ItemGoldenNautilusArmor, "minecraft:golden_nautilus_armor", "\u91d1\u9e66\u9e49\u87ba\u76d4\u7532", "golden_nautilus_armor", CreativeCombat, 1},
	{ItemDiamondNautilusArmor, "minecraft:diamond_nautilus_armor", "\u94bb\u77f3\u9e66\u9e49\u87ba\u76d4\u7532", "diamond_nautilus_armor", CreativeCombat, 1},
	{ItemNetheriteNautilusArmor, "minecraft:netherite_nautilus_armor", "\u4e0b\u754c\u5408\u91d1\u9e66\u9e49\u87ba\u76d4\u7532", "netherite_nautilus_armor", CreativeCombat, 1},
	{ItemTotemOfUndying, "minecraft:totem_of_undying", "\u4e0d\u6b7b\u56fe\u817e", "totem_of_undying", CreativeCombat, 1},
	{ItemShield, "minecraft:shield", "\u76fe\u724c", "shield", CreativeCombat, 1},
	{ItemEndCrystal, "minecraft:end_crystal", "\u672b\u5f71\u6c34\u6676", "end_crystal", CreativeCombat, 64},
	{ItemWindCharge, "minecraft:wind_charge", "\u98ce\u5f39", "wind_charge", CreativeCombat, 64},
	{ItemIceBall, "minecraft:ice_ball", "\u51b0\u7403", "ice_ball", CreativeCombat, 16},
	{ItemCrossbow, "minecraft:crossbow", "\u5f29", "crossbow_standby", CreativeCombat, 1},
	{ItemSpectralArrow, "minecraft:spectral_arrow", "\u5149\u7075\u7bad", "spectral_arrow", CreativeCombat, 64},
	{ItemTippedArrow, "minecraft:tipped_arrow", "\u836f\u7bad", "tipped_arrow_base", CreativeCombat, 64},
	{ItemTrialSpawner, "minecraft:trial_spawner", "\u8bd5\u70bc\u751f\u6210\u5668", "trial_spawner_side_inactive", CreativeSpawnEggs, 64},
	{ItemCreakingHeart, "minecraft:creaking_heart", "\u751f\u6210\u6a21\u62df\u4f53\u7684\u6a61\u6811\u4e4b\u5fc3", "creaking_heart", CreativeSpawnEggs, 64},
	{ItemMusicDisc13, "minecraft:music_disc_13", "音乐唱片 - 13", "music_disc_13", CreativeTools, 1},
	{ItemMusicDiscCat, "minecraft:music_disc_cat", "音乐唱片 - 猫", "music_disc_cat", CreativeTools, 1},
	{ItemMusicDiscBlocks, "minecraft:music_disc_blocks", "音乐唱片 - 块", "music_disc_blocks", CreativeTools, 1},
	{ItemMusicDiscChirp, "minecraft:music_disc_chirp", "音乐唱片 - 鸣", "music_disc_chirp", CreativeTools, 1},
	{ItemMusicDiscFar, "minecraft:music_disc_far", "音乐唱片 - 远方", "music_disc_far", CreativeTools, 1},
	{ItemMusicDiscMall, "minecraft:music_disc_mall", "音乐唱片 - 商场", "music_disc_mall", CreativeTools, 1},
	{ItemMusicDiscMellohi, "minecraft:music_disc_mellohi", "音乐唱片 - 梅洛希", "music_disc_mellohi", CreativeTools, 1},
	{ItemMusicDiscStal, "minecraft:music_disc_stal", "音乐唱片 - 斯塔尔", "music_disc_stal", CreativeTools, 1},
	{ItemMusicDiscStrad, "minecraft:music_disc_strad", "音乐唱片 - 斯特拉德", "music_disc_strad", CreativeTools, 1},
	{ItemMusicDiscWard, "minecraft:music_disc_ward", "音乐唱片 - 等候", "music_disc_ward", CreativeTools, 1},
	{ItemMusicDisc11, "minecraft:music_disc_11", "音乐唱片 - 11", "music_disc_11", CreativeTools, 1},
	{ItemMusicDiscCreatorMusicBox, "minecraft:music_disc_creator_music_box", "音乐唱片 - 创作者音乐盒", "music_disc_creator_music_box", CreativeTools, 1},
	{ItemMusicDiscWait, "minecraft:music_disc_wait", "音乐唱片 - 等待", "music_disc_wait", CreativeTools, 1},
	{ItemMusicDiscCreator, "minecraft:music_disc_creator", "音乐唱片 - 创作者", "music_disc_creator", CreativeTools, 1},
	{ItemMusicDiscPrecipice, "minecraft:music_disc_precipice", "音乐唱片 - 悬崖", "music_disc_precipice", CreativeTools, 1},
	{ItemMusicDiscOtherside, "minecraft:music_disc_otherside", "音乐唱片 - 彼岸", "music_disc_otherside", CreativeTools, 1},
	{ItemMusicDiscRelic, "minecraft:music_disc_relic", "音乐唱片 - 遗物", "music_disc_relic", CreativeTools, 1},
	{ItemMusicDisc5, "minecraft:music_disc_5", "音乐唱片 - 5", "music_disc_5", CreativeTools, 1},
	{ItemMusicDiscPigstep, "minecraft:music_disc_pigstep", "音乐唱片 - 猪灵舞", "music_disc_pigstep", CreativeTools, 1},
	{ItemMusicDiscTears, "minecraft:music_disc_tears", "音乐唱片 - 泪", "music_disc_tears", CreativeTools, 1},
	{ItemMusicDiscLavaChicken, "minecraft:music_disc_lava_chicken", "音乐唱片 - 熔岩鸡", "music_disc_lava_chicken", CreativeTools, 1},
	{ItemMusicDiscBounce, "minecraft:music_disc_bounce", "音乐唱片 - 弹跳", "music_disc_bounce", CreativeTools, 1},
	{ItemMusicDiscFlurry, "minecraft:music_disc_flurry", "音乐唱片 - 飘雪", "music_disc_flurry", CreativeTools, 1},
	{ItemCodBucket, "minecraft:cod_bucket", "鳕鱼桶", "cod_bucket", CreativeTools, 1},
	{ItemSalmonBucket, "minecraft:salmon_bucket", "鲑鱼桶", "salmon_bucket", CreativeTools, 1},
	{ItemTropicalFishBucket, "minecraft:tropical_fish_bucket", "热带鱼桶", "tropical_fish_bucket", CreativeTools, 1},
	{ItemPufferfishBucket, "minecraft:pufferfish_bucket", "河豚桶", "pufferfish_bucket", CreativeTools, 1},
	{ItemAxolotlBucket, "minecraft:axolotl_bucket", "美西螈桶", "axolotl_bucket", CreativeTools, 1},
	{ItemTadpoleBucket, "minecraft:tadpole_bucket", "蝌蚪桶", "tadpole_bucket", CreativeTools, 1},
	{ItemSulfurCubeBucket, "minecraft:sulfur_cube_bucket", "硫磺方块桶", "sulfur_cube_bucket", CreativeTools, 1},
	{ItemPowderSnowBucket, "minecraft:powder_snow_bucket", "细雪桶", "powder_snow_bucket", CreativeTools, 1},
	{ItemWaterPotion, "minecraft:potion", "水瓶", "potion", CreativeFood, 1},
	{ItemSplashPotion, "minecraft:splash_potion", "喷溅型水瓶", "splash_potion", CreativeFood, 1},
	{ItemLingeringPotion, "minecraft:lingering_potion", "滞留型水瓶", "lingering_potion", CreativeFood, 1},
	{ItemBrush, "minecraft:brush", "刷子", "brush", CreativeTools, 1},
	{ItemNameTag, "minecraft:name_tag", "命名牌", "name_tag", CreativeTools, 64},
	{ItemLead, "minecraft:lead", "拴绳", "lead", CreativeTools, 64},
	{ItemBundle, "minecraft:bundle", "收纳袋", "bundle", CreativeTools, 1},
	{ItemRecoveryCompass, "minecraft:recovery_compass", "追溯指针", "recovery_compass_00", CreativeTools, 64},
	{ItemClock, "minecraft:clock", "时钟", "clock_00", CreativeTools, 64},
	{ItemMap, "minecraft:map", "地图", "map", CreativeTools, 64},
	{ItemWritableBook, "minecraft:writable_book", "书与笔", "writable_book", CreativeTools, 1},
	{ItemWrittenBook, "minecraft:written_book", "成书", "written_book", CreativeTools, 1},
	{ItemEnchantedBook, "minecraft:enchanted_book", "附魔书", "enchanted_book", CreativeTools, 1},
	{ItemElytra, "minecraft:elytra", "鞘翅", "elytra", CreativeTools, 1},
	{ItemSaddle, "minecraft:saddle", "鞍", "saddle", CreativeTools, 1},
	{ItemHarness, "minecraft:harness", "挽具", "white_harness", CreativeTools, 1},
	{ItemCarrotOnAStick, "minecraft:carrot_on_a_stick", "胡萝卜钓竿", "carrot_on_a_stick", CreativeTools, 1},
	{ItemWarpedFungusOnAStick, "minecraft:warped_fungus_on_a_stick", "诡异菌钓竿", "warped_fungus_on_a_stick", CreativeTools, 1},
	{ItemOakChestBoat, "minecraft:oak_chest_boat", "橡木运输船", "oak_chest_boat", CreativeTools, 1},
	{ItemSpruceBoat, "minecraft:spruce_boat", "云杉木船", "spruce_boat", CreativeTools, 1},
	{ItemSpruceChestBoat, "minecraft:spruce_chest_boat", "云杉木运输船", "spruce_chest_boat", CreativeTools, 1},
	{ItemBirchBoat, "minecraft:birch_boat", "白桦木船", "birch_boat", CreativeTools, 1},
	{ItemBirchChestBoat, "minecraft:birch_chest_boat", "白桦木运输船", "birch_chest_boat", CreativeTools, 1},
	{ItemJungleBoat, "minecraft:jungle_boat", "丛林木船", "jungle_boat", CreativeTools, 1},
	{ItemJungleChestBoat, "minecraft:jungle_chest_boat", "丛林木运输船", "jungle_chest_boat", CreativeTools, 1},
	{ItemAcaciaBoat, "minecraft:acacia_boat", "金合欢木船", "acacia_boat", CreativeTools, 1},
	{ItemAcaciaChestBoat, "minecraft:acacia_chest_boat", "金合欢木运输船", "acacia_chest_boat", CreativeTools, 1},
	{ItemDarkOakBoat, "minecraft:dark_oak_boat", "深色橡木船", "dark_oak_boat", CreativeTools, 1},
	{ItemDarkOakChestBoat, "minecraft:dark_oak_chest_boat", "深色橡木运输船", "dark_oak_chest_boat", CreativeTools, 1},
	{ItemMangroveBoat, "minecraft:mangrove_boat", "红树木船", "mangrove_boat", CreativeTools, 1},
	{ItemMangroveChestBoat, "minecraft:mangrove_chest_boat", "红树木运输船", "mangrove_chest_boat", CreativeTools, 1},
	{ItemCherryBoat, "minecraft:cherry_boat", "樱花木船", "cherry_boat", CreativeTools, 1},
	{ItemCherryChestBoat, "minecraft:cherry_chest_boat", "樱花木运输船", "cherry_chest_boat", CreativeTools, 1},
	{ItemPaleOakBoat, "minecraft:pale_oak_boat", "苍白橡木船", "pale_oak_boat", CreativeTools, 1},
	{ItemPaleOakChestBoat, "minecraft:pale_oak_chest_boat", "苍白橡木运输船", "pale_oak_chest_boat", CreativeTools, 1},
	{ItemPoplarBoat, "minecraft:poplar_boat", "杨木船", "poplar_boat", CreativeTools, 1},
	{ItemPoplarChestBoat, "minecraft:poplar_chest_boat", "杨木运输船", "poplar_chest_boat", CreativeTools, 1},
	{ItemBambooRaft, "minecraft:bamboo_raft", "竹筏", "bamboo_raft", CreativeTools, 1},
	{ItemBambooChestRaft, "minecraft:bamboo_chest_raft", "竹制运输筏", "bamboo_chest_raft", CreativeTools, 1},
	{ItemRail, "minecraft:rail", "铁轨", "rail", CreativeTools, 64},
	{ItemPoweredRail, "minecraft:powered_rail", "充能铁轨", "powered_rail", CreativeTools, 64},
	{ItemDetectorRail, "minecraft:detector_rail", "探测铁轨", "detector_rail", CreativeTools, 64},
	{ItemActivatorRail, "minecraft:activator_rail", "激活铁轨", "activator_rail", CreativeTools, 64},
	{ItemHopperMinecart, "minecraft:hopper_minecart", "漏斗矿车", "hopper_minecart", CreativeTools, 1},
	{ItemTNTMinecart, "minecraft:tnt_minecart", "TNT矿车", "tnt_minecart", CreativeTools, 1},
	{ItemGoatHorn, "minecraft:goat_horn", "山羊角", "goat_horn", CreativeTools, 1},
	{ItemWhiteBundle, "minecraft:white_bundle", "白色收纳袋", "white_bundle", CreativeTools, 1},
	{ItemOrangeBundle, "minecraft:orange_bundle", "橙色收纳袋", "orange_bundle", CreativeTools, 1},
	{ItemMagentaBundle, "minecraft:magenta_bundle", "品红色收纳袋", "magenta_bundle", CreativeTools, 1},
	{ItemLightBlueBundle, "minecraft:light_blue_bundle", "淡蓝色收纳袋", "light_blue_bundle", CreativeTools, 1},
	{ItemYellowBundle, "minecraft:yellow_bundle", "黄色收纳袋", "yellow_bundle", CreativeTools, 1},
	{ItemLimeBundle, "minecraft:lime_bundle", "黄绿色收纳袋", "lime_bundle", CreativeTools, 1},
	{ItemPinkBundle, "minecraft:pink_bundle", "粉色收纳袋", "pink_bundle", CreativeTools, 1},
	{ItemGrayBundle, "minecraft:gray_bundle", "灰色收纳袋", "gray_bundle", CreativeTools, 1},
	{ItemLightGrayBundle, "minecraft:light_gray_bundle", "淡灰色收纳袋", "light_gray_bundle", CreativeTools, 1},
	{ItemCyanBundle, "minecraft:cyan_bundle", "青色收纳袋", "cyan_bundle", CreativeTools, 1},
	{ItemPurpleBundle, "minecraft:purple_bundle", "紫色收纳袋", "purple_bundle", CreativeTools, 1},
	{ItemBlueBundle, "minecraft:blue_bundle", "蓝色收纳袋", "blue_bundle", CreativeTools, 1},
	{ItemBrownBundle, "minecraft:brown_bundle", "棕色收纳袋", "brown_bundle", CreativeTools, 1},
	{ItemGreenBundle, "minecraft:green_bundle", "绿色收纳袋", "green_bundle", CreativeTools, 1},
	{ItemRedBundle, "minecraft:red_bundle", "红色收纳袋", "red_bundle", CreativeTools, 1},
	{ItemBlackBundle, "minecraft:black_bundle", "黑色收纳袋", "black_bundle", CreativeTools, 1},
	{ItemStrawBed, "minecraft:straw_bed", "\u7a3b\u8349\u5e8a", "straw_bed_particle", CreativeFunctional, 1},
	{ItemWhiteDye, "minecraft:white_dye", "\u767d\u8272\u67d3\u6599", "white_dye", CreativeMaterials, 64},
	{ItemOrangeDye, "minecraft:orange_dye", "\u6a59\u8272\u67d3\u6599", "orange_dye", CreativeMaterials, 64},
	{ItemMagentaDye, "minecraft:magenta_dye", "\u54c1\u7ea2\u8272\u67d3\u6599", "magenta_dye", CreativeMaterials, 64},
	{ItemLightBlueDye, "minecraft:light_blue_dye", "\u6de1\u84dd\u8272\u67d3\u6599", "light_blue_dye", CreativeMaterials, 64},
	{ItemYellowDye, "minecraft:yellow_dye", "\u9ec4\u8272\u67d3\u6599", "yellow_dye", CreativeMaterials, 64},
	{ItemLimeDye, "minecraft:lime_dye", "\u9ec5\u7eff\u8272\u67d3\u6599", "lime_dye", CreativeMaterials, 64},
	{ItemPinkDye, "minecraft:pink_dye", "\u7c89\u7ea2\u8272\u67d3\u6599", "pink_dye", CreativeMaterials, 64},
	{ItemGrayDye, "minecraft:gray_dye", "\u7070\u8272\u67d3\u6599", "gray_dye", CreativeMaterials, 64},
	{ItemLightGrayDye, "minecraft:light_gray_dye", "\u6de1\u7070\u8272\u67d3\u6599", "light_gray_dye", CreativeMaterials, 64},
	{ItemCyanDye, "minecraft:cyan_dye", "\u9752\u8272\u67d3\u6599", "cyan_dye", CreativeMaterials, 64},
	{ItemPurpleDye, "minecraft:purple_dye", "\u7d2b\u8272\u67d3\u6599", "purple_dye", CreativeMaterials, 64},
	{ItemBlueDye, "minecraft:blue_dye", "\u84dd\u8272\u67d3\u6599", "blue_dye", CreativeMaterials, 64},
	{ItemBrownDye, "minecraft:brown_dye", "\u68d5\u8272\u67d3\u6599", "brown_dye", CreativeMaterials, 64},
	{ItemGreenDye, "minecraft:green_dye", "\u7eff\u8272\u67d3\u6599", "green_dye", CreativeMaterials, 64},
	{ItemRedDye, "minecraft:red_dye", "\u7ea2\u8272\u67d3\u6599", "red_dye", CreativeMaterials, 64},
	{ItemBlackDye, "minecraft:black_dye", "\u9ed1\u8272\u67d3\u6599", "black_dye", CreativeMaterials, 64},
}

var modernCreativeItemByID = func() map[int32]ModernCreativeItemDefinition {
	items := make(map[int32]ModernCreativeItemDefinition, len(modernCreativeItemDefinitions))
	for _, item := range modernCreativeItemDefinitions {
		items[item.RuntimeID] = item
	}
	return items
}()

var modernCreativeItemByName = func() map[string]ModernCreativeItemDefinition {
	items := make(map[string]ModernCreativeItemDefinition, len(modernCreativeItemDefinitions))
	for _, item := range modernCreativeItemDefinitions {
		items[item.Name] = item
	}
	return items
}()

func ModernCreativeItemByID(id int32) (ModernCreativeItemDefinition, bool) {
	item, ok := modernCreativeItemByID[id]
	return item, ok
}

func ModernCreativeItemByName(name string) (ModernCreativeItemDefinition, bool) {
	item, ok := modernCreativeItemByName[name]
	return item, ok
}

func ModernCreativeItemDefinitions() []ModernCreativeItemDefinition {
	return append([]ModernCreativeItemDefinition(nil), modernCreativeItemDefinitions[:]...)
}

func ColoredBannerColorIndex(itemID int32) (int, bool) {
	if itemID < FirstColoredBannerItem || itemID >= FirstColoredBannerItem+16 {
		return 0, false
	}
	return int(itemID - FirstColoredBannerItem), true
}
