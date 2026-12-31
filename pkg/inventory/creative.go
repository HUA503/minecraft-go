package inventory

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// ItemEgg is the legacy runtime ID used for the throwable egg item.
const ItemEgg int32 = 344

// CreativeCategory groups the catalog shown by the creative inventory.
type CreativeCategory int

const (
	CreativeAll CreativeCategory = iota
	CreativeBlocks
	CreativeDecoration
	CreativeNatural
	CreativeFunctional
	CreativeRedstone
	CreativeTools
	CreativeCombat
	CreativeFood
	CreativeMaterials
	CreativeSpawnEggs
	CreativeHotbar
	CreativeInventory
	CreativeOperator
)

// CreativeHotbarPresets stores nine named player hotbars, each containing nine slots.
type CreativeHotbarPresets [9][9]ItemStack

// CreativeItem describes an item offered by the local creative inventory.
type CreativeItem struct {
	ID       int32
	Name     string
	Category CreativeCategory
}

var (
	creativeCatalogsOnce sync.Once
	creativeCatalogs     map[CreativeCategory][]CreativeItem
	creativeSearchMu     sync.RWMutex
	creativeSearchKey    struct {
		category CreativeCategory
		query    string
	}
	creativeSearchItems []CreativeItem
)

func initializeCreativeCatalogs() {
	creativeCatalogs = make(map[CreativeCategory][]CreativeItem, CreativeOperator+1)
	for category := CreativeAll; category <= CreativeOperator; category++ {
		creativeCatalogs[category] = buildCreativeCatalog(category)
	}
}

// CreativeCatalogView returns the stable, cached catalog for rendering and
// read-only lookups. Callers must not modify the returned slice or its items.
func CreativeCatalogView(category CreativeCategory) []CreativeItem {
	if category < CreativeAll || category > CreativeOperator {
		return nil
	}
	creativeCatalogsOnce.Do(initializeCreativeCatalogs)
	return creativeCatalogs[category]
}

// CreativeCatalog returns an independent copy of the currently implemented
// creative items in stable, vanilla-like order.
func CreativeCatalog(category CreativeCategory) []CreativeItem {
	return append([]CreativeItem(nil), CreativeCatalogView(category)...)
}

// buildCreativeCatalog constructs one category in the stable, vanilla-like
// order. The catalog only includes entries with local content definitions.
func buildCreativeCatalog(category CreativeCategory) []CreativeItem {
	if category == CreativeHotbar || category == CreativeInventory {
		return nil
	}
	items := make([]CreativeItem, 0, len(creativeCatalog)+len(extendedBlockDefinitions)+len(spawnEggDefinitions))
	items = append(items, creativeCatalog...)
	itemIDs := make(map[int32]struct{}, len(creativeCatalog)+len(extendedBlockDefinitions)+len(spawnEggDefinitions))
	for _, item := range creativeCatalog {
		itemIDs[item.ID] = struct{}{}
	}
	for _, definition := range extendedBlockDefinitions {
		if _, exists := itemIDs[definition.RuntimeID]; exists {
			continue
		}
		items = append(items, CreativeItem{ID: definition.RuntimeID, Name: extendedBlockDisplayNames[definition.Name], Category: definition.Category})
		itemIDs[definition.RuntimeID] = struct{}{}
	}
	for _, definition := range spawnEggDefinitions {
		if _, exists := itemIDs[definition.RuntimeID]; exists {
			continue
		}
		items = append(items, CreativeItem{ID: definition.RuntimeID, Name: definition.DisplayName, Category: CreativeSpawnEggs})
		itemIDs[definition.RuntimeID] = struct{}{}
	}
	for _, definition := range java263FoodItems {
		if _, exists := itemIDs[definition.RuntimeID]; exists {
			continue
		}
		items = append(items, CreativeItem{ID: definition.RuntimeID, Name: definition.DisplayName, Category: CreativeFood})
		itemIDs[definition.RuntimeID] = struct{}{}
	}
	for _, definition := range modernCreativeItemDefinitions {
		// Operator-only entries live in their gated tab and must not leak into
		// the ordinary Search Items catalog when the option is disabled.
		if category == CreativeAll && definition.Category == CreativeOperator {
			continue
		}
		if _, exists := itemIDs[definition.RuntimeID]; exists {
			continue
		}
		items = append(items, CreativeItem{ID: definition.RuntimeID, Name: definition.Display, Category: definition.Category})
		itemIDs[definition.RuntimeID] = struct{}{}
	}
	items = dedupeCreativeItemsByRegistryName(items)
	if category != CreativeAll {
		filtered := make([]CreativeItem, 0, len(items))
		included := make(map[int32]struct{}, len(items))
		for _, item := range items {
			if item.Category == category {
				filtered = append(filtered, item)
				included[item.ID] = struct{}{}
			}
		}
		// Vanilla tabs can contain the same item in more than one category
		// (for example, food is also listed among ingredients). Keep the
		// canonical catalog unique for search, but reproduce each tab's own
		// direct item references here.
		byRegistryName := make(map[string]CreativeItem, len(items))
		for _, item := range items {
			byRegistryName[creativeItemRegistryName(item.ID)] = item
		}
		for _, registryName := range vanillaCreativeTabOrder[category] {
			if variants := creativeFamilyVariantRegistryNames(registryName); len(variants) > 0 {
				for _, variant := range variants {
					item, ok := byRegistryName[variant]
					if !ok {
						continue
					}
					if _, alreadyIncluded := included[item.ID]; alreadyIncluded {
						continue
					}
					item.Category = category
					filtered = append(filtered, item)
					included[item.ID] = struct{}{}
				}
				continue
			}
			item, ok := byRegistryName[registryName]
			if !ok {
				continue
			}
			if _, alreadyIncluded := included[item.ID]; alreadyIncluded {
				continue
			}
			item.Category = category
			filtered = append(filtered, item)
			included[item.ID] = struct{}{}
		}
		items = filtered
	}
	if category == CreativeAll || category == CreativeFood {
		items = append(items, creativePotionItems()...)
	}
	sortCreativeItemsByVanillaOrder(items, category == CreativeAll)
	return items
}

// CreativeStackFromItem returns the stack created from one creative catalog
// entry. Component-bearing templates are deep-copied so editing a player copy
// cannot mutate the shared cached catalog entry.
func CreativeStackFromItem(item CreativeItem, button int) ItemStack {
	template := creativeStackTemplate(item.ID)
	if template.IsEmpty() {
		return CreativeItemStack(item.ID, button)
	}
	_, isPotionVariant := creativePotionVariantByID(item.ID)
	if item.ID <= 0 || button < 1 || button > 3 || (!isPotionVariant && template.ItemID != item.ID) {
		return ItemStack{}
	}
	stack := template
	stack.Count = GetMaxStackSize(stack.ItemID)
	if isPotionVariant {
		stack.Count = 1
	}
	if button == 2 {
		stack.Count = 1
	}
	stack.Components = cloneComponentRoot(template.Components)
	return stack
}

// CreativeStackDisplayName returns a stack-aware localized item name, including
// the potion effect carried by potion_contents.
func CreativeStackDisplayName(stack ItemStack) string {
	if potion := PotionType(stack); potion != "" {
		for _, variant := range creativePotionVariants {
			if variant.itemID == stack.ItemID && variant.potion == potion {
				return variant.name
			}
		}
		if potion == "minecraft:water" {
			return "水瓶"
		}
	}
	return CreativeItemDisplayName(stack.ItemID)
}

func creativeStackTemplate(itemID int32) ItemStack {
	if variant, ok := creativePotionVariantByID(itemID); ok {
		return PotionStack(variant.itemID, variant.potion)
	}
	if IsPotionItem(itemID) {
		return PotionStack(itemID, "minecraft:water")
	}
	return ItemStack{}
}

// creativeFamilyVariantRegistryNames expands Java creative-tab selectors into
// the concrete registry entries that the game inserts for dynamic item families.
func creativeFamilyVariantRegistryNames(selector string) []string {
	if selector == "minecraft:copper_golem_statue" {
		variants := make([]string, 0, len(copperGolemStatueDefinitions))
		for _, definition := range copperGolemStatueDefinitions {
			variants = append(variants, definition.Name)
		}
		return variants
	}
	if selector == "minecraft:copper_chest" {
		variants := make([]string, 0, 8)
		for _, prefix := range copperChestOxidationNames {
			variants = append(variants, "minecraft:"+prefix+"_chest", "minecraft:waxed_"+prefix+"_chest")
		}
		return variants
	}
	suffix, ok := map[string]string{
		"minecraft:wool":              "_wool",
		"minecraft:wool_stairs":       "_wool_stairs",
		"minecraft:carpet":            "_carpet",
		"minecraft:dyed_terracotta":   "_terracotta",
		"minecraft:concrete":          "_concrete",
		"minecraft:concrete_stairs":   "_concrete_stairs",
		"minecraft:concrete_powder":   "_concrete_powder",
		"minecraft:glazed_terracotta": "_glazed_terracotta",
		"minecraft:dyed_shulker_box":  "_shulker_box",
		"minecraft:banner":            "_banner",
	}[selector]
	if !ok {
		return nil
	}
	variants := make([]string, 0, len(cushionColors))
	for _, color := range cushionColors {
		variants = append(variants, "minecraft:"+color.name+suffix)
	}
	return variants
}

func dedupeCreativeItemsByRegistryName(items []CreativeItem) []CreativeItem {
	unique := make([]CreativeItem, 0, len(items))
	indexByName := make(map[string]int, len(items))
	for _, item := range items {
		name := creativeItemRegistryName(item.ID)
		if index, exists := indexByName[name]; exists {
			if creativeItemDefinitionPriority(item.ID) > creativeItemDefinitionPriority(unique[index].ID) {
				unique[index] = item
			}
			continue
		}
		indexByName[name] = len(unique)
		unique = append(unique, item)
	}
	return unique
}

func creativeItemDefinitionPriority(itemID int32) int {
	if _, ok := ExtendedBlockByID(itemID); ok {
		return 4
	}
	if _, ok := ModernCreativeItemByID(itemID); ok {
		return 3
	}
	if _, ok := FoodItemByID(itemID); ok {
		return 3
	}
	if _, ok := SpawnEggByID(itemID); ok {
		return 3
	}
	if itemID == ItemBoneMeal {
		return 3
	}
	return 1
}

func sortCreativeItemsByVanillaOrder(items []CreativeItem, groupByCategory bool) {
	if len(items) < 2 {
		return
	}
	originalOrder := make(map[int32]int, len(items))
	for i, item := range items {
		originalOrder[item.ID] = i
	}
	categoryOrder := map[CreativeCategory]int{
		CreativeBlocks: 0, CreativeDecoration: 1, CreativeNatural: 2, CreativeFunctional: 3,
		CreativeRedstone: 4, CreativeTools: 5, CreativeCombat: 6, CreativeFood: 7,
		CreativeMaterials: 8, CreativeSpawnEggs: 9, CreativeOperator: 10,
	}
	itemRank := func(item CreativeItem) int {
		rank := vanillaCreativeTabRanks[item.Category]
		registryName := creativeItemRegistryName(item.ID)
		if position, ok := rank[registryName]; ok {
			return position
		}
		if strings.HasSuffix(registryName, "_concrete_powder") {
			if powderGroupRank, ok := rank["minecraft:concrete_powder"]; ok {
				colorName := strings.TrimSuffix(strings.TrimPrefix(registryName, "minecraft:"), "_concrete_powder")
				for colorIndex, color := range cushionColors {
					if color.name == colorName {
						return powderGroupRank + colorIndex
					}
				}
			}
		}
		return len(rank)*16 + originalOrder[item.ID]*16
	}
	sort.SliceStable(items, func(i, j int) bool {
		itemI, itemJ := items[i], items[j]
		if groupByCategory && itemI.Category != itemJ.Category {
			return categoryOrder[itemI.Category] < categoryOrder[itemJ.Category]
		}
		return itemRank(itemI) < itemRank(itemJ)
	})
}

// SearchCreativeCatalogView returns a cached, read-only view of items matching
// the localized name or registry name. It is intended for per-frame UI use.
func SearchCreativeCatalogView(category CreativeCategory, query string) []CreativeItem {
	items := CreativeCatalogView(category)
	rawQuery := strings.ToLower(strings.TrimSpace(query))
	query = normalizeCreativeSearch(query)
	if query == "" {
		return items
	}
	key := struct {
		category CreativeCategory
		query    string
	}{category: category, query: rawQuery}
	creativeSearchMu.RLock()
	if key == creativeSearchKey {
		cached := creativeSearchItems
		creativeSearchMu.RUnlock()
		return cached
	}
	creativeSearchMu.RUnlock()

	var result []CreativeItem
	if strings.Contains(rawQuery, ":") {
		exact := make([]CreativeItem, 0, 1)
		for _, item := range items {
			registryName := creativeItemRegistryName(item.ID)
			if normalizeCreativeSearch(registryName) == query || strings.HasPrefix(registryName, rawQuery+"[") {
				exact = append(exact, item)
			}
		}
		if len(exact) != 0 {
			result = exact
		}
	}
	if result == nil {
		filtered := make([]CreativeItem, 0, len(items))
		for _, item := range items {
			if strings.Contains(normalizeCreativeSearch(item.Name), query) || strings.Contains(normalizeCreativeSearch(creativeItemRegistryName(item.ID)), query) {
				filtered = append(filtered, item)
			}
		}
		result = filtered
	}
	creativeSearchMu.Lock()
	creativeSearchKey, creativeSearchItems = key, result
	creativeSearchMu.Unlock()
	return result
}

// SearchCreativeCatalog returns an independent copy of the matching items.
func SearchCreativeCatalog(category CreativeCategory, query string) []CreativeItem {
	return append([]CreativeItem(nil), SearchCreativeCatalogView(category, query)...)
}

// CreativeItemDisplayName returns the localized catalog label for an item.
// Items outside the implemented creative catalog still receive a stable ID label.
var (
	creativeDisplayNamesOnce   sync.Once
	creativeDisplayNamesByID   map[int32]string
	creativeDisplayNamesByName map[string]string
)

func initializeCreativeDisplayNames() {
	creativeDisplayNamesByID = make(map[int32]string, len(creativeCatalog)+len(extendedBlockDefinitions)+len(spawnEggDefinitions))
	creativeDisplayNamesByName = make(map[string]string, len(creativeDisplayNamesByID))
	for _, item := range CreativeCatalogView(CreativeAll) {
		creativeDisplayNamesByID[item.ID] = item.Name
		creativeDisplayNamesByName[creativeItemRegistryName(item.ID)] = item.Name
	}
	for _, item := range CreativeCatalogView(CreativeOperator) {
		creativeDisplayNamesByID[item.ID] = item.Name
		creativeDisplayNamesByName[creativeItemRegistryName(item.ID)] = item.Name
	}
}

func CreativeItemDisplayName(itemID int32) string {
	creativeDisplayNamesOnce.Do(initializeCreativeDisplayNames)
	if name, ok := creativeDisplayNamesByID[itemID]; ok {
		return name
	}
	if name, ok := creativeDisplayNamesByName[creativeItemRegistryName(itemID)]; ok {
		return name
	}
	return fmt.Sprintf("物品 #%d", itemID)
}

func normalizeCreativeSearch(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.TrimPrefix(value, "minecraft:")
	return strings.ReplaceAll(value, "_", " ")
}

func creativeItemRegistryName(itemID int32) string {
	if variant, ok := creativePotionVariantByID(itemID); ok {
		definition, _ := ModernCreativeItemByID(variant.itemID)
		return definition.Name + "[minecraft:potion_contents={potion:\"" + variant.potion + "\"}]"
	}
	if item, ok := ModernCreativeItemByID(itemID); ok {
		return item.Name
	}
	if item, ok := FoodItemByID(itemID); ok {
		return item.Name
	}
	if block, ok := ExtendedBlockByID(itemID); ok {
		return block.Name
	}
	if egg, ok := SpawnEggByID(itemID); ok {
		return "minecraft:" + egg.EntityName + "_spawn_egg"
	}
	if itemID == ItemBoneMeal {
		return "minecraft:bone_meal"
	}
	if name, ok := legacyCreativeRegistryNames[itemID]; ok {
		return "minecraft:" + name
	}
	switch itemID {
	case ItemCopperHelmet:
		return "minecraft:copper_helmet"
	case ItemCopperChestplate:
		return "minecraft:copper_chestplate"
	case ItemCopperLeggings:
		return "minecraft:copper_leggings"
	case ItemCopperBoots:
		return "minecraft:copper_boots"
	case ItemCopperSword:
		return "minecraft:copper_sword"
	case ItemCopperShovel:
		return "minecraft:copper_shovel"
	case ItemCopperPickaxe:
		return "minecraft:copper_pickaxe"
	case ItemCopperAxe:
		return "minecraft:copper_axe"
	case ItemCopperHoe:
		return "minecraft:copper_hoe"
	case ItemRawCopper:
		return "minecraft:raw_copper"
	case ItemRawIron:
		return "minecraft:raw_iron"
	case ItemRawGold:
		return "minecraft:raw_gold"
	case ItemEmerald:
		return "minecraft:emerald"
	case ItemLapisLazuli:
		return "minecraft:lapis_lazuli"
	case ItemCopperIngot:
		return "minecraft:copper_ingot"
	case ItemNetheriteScrap:
		return "minecraft:netherite_scrap"
	case ItemNetheriteIngot:
		return "minecraft:netherite_ingot"
	case ItemNetheriteHelmet:
		return "minecraft:netherite_helmet"
	case ItemNetheriteChestplate:
		return "minecraft:netherite_chestplate"
	case ItemNetheriteLeggings:
		return "minecraft:netherite_leggings"
	case ItemNetheriteBoots:
		return "minecraft:netherite_boots"
	case ItemNetheriteSword:
		return "minecraft:netherite_sword"
	case ItemNetheriteAxe:
		return "minecraft:netherite_axe"
	case ItemNetheritePickaxe:
		return "minecraft:netherite_pickaxe"
	case ItemNetheriteShovel:
		return "minecraft:netherite_shovel"
	case ItemNetheriteHoe:
		return "minecraft:netherite_hoe"
	}
	return ""
}

// ItemRegistryName returns the namespaced Java registry identifier for a
// runtime item ID when the item is represented in the local catalog.
func ItemRegistryName(itemID int32) (string, bool) {
	if variant, ok := creativePotionVariantByID(itemID); ok {
		definition, exists := ModernCreativeItemByID(variant.itemID)
		return definition.Name, exists
	}
	name := creativeItemRegistryName(itemID)
	if name == "" || strings.HasPrefix(name, "物品 #") {
		return "", false
	}
	return name, true
}

// ItemIDByRegistryName resolves a namespaced Java item identifier to the
// corresponding local runtime ID.
func ItemIDByRegistryName(name string) (int32, bool) {
	for _, item := range CreativeCatalogView(CreativeAll) {
		if creativeItemRegistryName(item.ID) == name {
			return item.ID, true
		}
	}
	return 0, false
}

// legacyCreativeRegistryNames bridges the project's pre-registry numeric item
// IDs to modern vanilla names for creative search. These IDs remain internal
// runtime IDs; this map does not claim protocol or save-format compatibility.
var legacyCreativeRegistryNames = map[int32]string{
	1: "stone", 2: "grass_block", 3: "dirt", 4: "cobblestone", 5: "oak_planks", 6: "oak_sapling", 7: "bedrock", 30: "cobweb", 60: "farmland",
	69: "lever", 70: "stone_pressure_plate", 72: "oak_pressure_plate", 77: "stone_button", 143: "oak_button", 356: "repeater",
	12: "sand", 13: "gravel", 14: "gold_ore", 15: "iron_ore",
	16: "coal_ore", 17: "oak_log", 18: "oak_leaves", 19: "sponge", 20: "glass", 21: "birch_leaves", 22: "spruce_log",
	23: "spruce_leaves", 24: "sandstone", 25: "note_block", 31: "short_grass", 32: "dead_bush", 33: "fern",
	35: "white_wool", 37: "dandelion", 38: "poppy", 41: "gold_block", 42: "iron_block",
	44: "stone_slab", 45: "bricks", 46: "tnt", 47: "bookshelf", 48: "mossy_cobblestone", 49: "obsidian", 50: "torch",
	52: "spawner", 54: "chest", 56: "diamond_ore", 57: "diamond_block", 58: "crafting_table", 61: "furnace", ItemTripwireHook: "tripwire_hook", ItemTrappedChest: "trapped_chest",
	65: "ladder", 73: "redstone_ore", 74: "lapis_ore", 79: "ice", 80: "snow_block", 81: "cactus", 82: "clay",
	83: "sugar_cane", 84: "jukebox", 86: "pumpkin", 87: "netherrack", 88: "soul_sand", 89: "glowstone",
	91: "jack_o_lantern", 98: "stone_bricks", 103: "melon", 111: "lily_pad", 112: "nether_bricks",
	120: "end_portal_frame", 121: "end_stone", 122: "dragon_egg", 124: "redstone_lamp", 126: "oak_slab", 129: "emerald_ore", 133: "emerald_block", 138: "beacon", 150: "deepslate",
	152: "redstone_block", 153: "dropper", 154: "hopper", 155: "quartz_block", 159: "white_terracotta",
	165: "slime_block", 168: "prismarine", 169: "sea_lantern", 170: "hay_block", 172: "terracotta", 173: "coal_block",
	174: "packed_ice", 179: "red_sandstone", 256: "iron_shovel", 257: "iron_pickaxe", 258: "iron_axe", 259: "flint_and_steel",
	260: "apple", 261: "bow", 262: "arrow", 263: "coal", 264: "diamond", 265: "iron_ingot", 266: "gold_ingot",
	267: "iron_sword", 268: "wooden_sword", 269: "wooden_shovel", 270: "wooden_pickaxe", 271: "wooden_axe", 272: "stone_sword",
	273: "stone_shovel", 274: "stone_pickaxe", 275: "stone_axe", 276: "diamond_sword", 277: "diamond_shovel", 278: "diamond_pickaxe",
	279: "diamond_axe", 280: "stick", 281: "bowl", 282: "mushroom_stew", 283: "golden_sword", 284: "golden_shovel",
	285: "golden_pickaxe", 286: "golden_axe", 287: "string", 288: "feather", 289: "gunpowder", 290: "wooden_hoe",
	291: "stone_hoe", 292: "iron_hoe", 293: "diamond_hoe", 294: "golden_hoe", 295: "wheat_seeds", 296: "wheat",
	297: "bread", 298: "leather_helmet", 299: "leather_chestplate", 300: "leather_leggings", 301: "leather_boots",
	302: "chainmail_helmet", 303: "chainmail_chestplate", 304: "chainmail_leggings", 305: "chainmail_boots", 306: "iron_helmet",
	307: "iron_chestplate", 308: "iron_leggings", 309: "iron_boots", 310: "diamond_helmet", 311: "diamond_chestplate",
	312: "diamond_leggings", 313: "diamond_boots", 314: "golden_helmet", 315: "golden_chestplate", 316: "golden_leggings",
	317: "golden_boots", 318: "flint", 319: "porkchop", 320: "cooked_porkchop", 322: "golden_apple", 324: "oak_door",
	325: "bucket", 326: "water_bucket", 327: "lava_bucket", 328: "minecart", 330: "iron_door", 331: "redstone",
	332: "snowball", 333: "oak_boat", 334: "leather", 336: "brick", 337: "clay_ball", 340: "book", 342: "chest_minecart",
	343: "furnace_minecart", 344: "egg", 345: "compass", 346: "fishing_rod", 351: "bone_meal", 352: "bone",
	359: "shears", 360: "melon_slice", 363: "beef", 364: "cooked_beef", 365: "chicken", 366: "cooked_chicken",
	367: "rotten_flesh", 368: "ender_pearl", 371: "gold_nugget", 375: "spider_eye", 381: "ender_eye", 383: "slime_spawn_egg",
	ItemComparator: "comparator", 406: "quartz", ItemTarget: "target", 423: "mutton", 424: "cooked_mutton", ItemBeetrootSeeds: "beetroot_seeds",
}

var creativeCatalog = []CreativeItem{
	{1, "石头", CreativeBlocks}, {2, "草方块", CreativeBlocks}, {3, "泥土", CreativeBlocks}, {4, "圆石", CreativeBlocks}, {ItemCobweb, "蜘蛛网", CreativeNatural}, {60, "耕地", CreativeNatural},
	{ItemStonePressurePlate, "石质压力板", CreativeRedstone}, {ItemOakPressurePlate, "橡木压力板", CreativeRedstone},
	{ItemStoneButton, "石质按钮", CreativeRedstone}, {ItemOakButton, "橡木按钮", CreativeRedstone},
	{ItemLever, "拉杆", CreativeRedstone},
	{ItemRepeater, "红石中继器", CreativeRedstone},
	{ItemComparator, "红石比较器", CreativeRedstone},
	{ItemTarget, "标靶", CreativeRedstone},
	{5, "橡木木板", CreativeBlocks}, {6, "橡木树苗", CreativeNatural}, {7, "基岩", CreativeBlocks},
	{12, "沙子", CreativeBlocks}, {13, "沙砾", CreativeBlocks}, {14, "金矿石", CreativeBlocks}, {15, "铁矿石", CreativeBlocks},
	{16, "煤矿石", CreativeBlocks}, {17, "橡木原木", CreativeBlocks}, {18, "橡木树叶", CreativeNatural}, {19, "海绵", CreativeBlocks}, {20, "玻璃", CreativeDecoration},
	{21, "白桦树叶", CreativeNatural}, {22, "云杉原木", CreativeBlocks}, {23, "云杉树叶", CreativeNatural}, {24, "砂岩", CreativeBlocks}, {31, "高草", CreativeNatural},
	{25, "音符盒", CreativeRedstone}, {35, "白色羊毛", CreativeBlocks},
	{32, "枯萎灌木", CreativeNatural}, {33, "蕨", CreativeNatural}, {37, "蒲公英", CreativeNatural}, {38, "虞美人", CreativeNatural},
	{41, "金块", CreativeBlocks}, {42, "铁块", CreativeBlocks}, {44, "石台阶", CreativeBlocks}, {45, "砖块", CreativeBlocks}, {46, "TNT", CreativeRedstone},
	{47, "书架", CreativeBlocks}, {48, "苔石", CreativeBlocks}, {49, "黑曜石", CreativeBlocks}, {50, "火把", CreativeRedstone}, {52, "刷怪笼", CreativeBlocks},
	{54, "箱子", CreativeBlocks}, {ItemTrappedChest, "陷阱箱", CreativeRedstone}, {ItemTripwireHook, "绊线钩", CreativeRedstone}, {56, "钻石矿石", CreativeBlocks}, {57, "钻石块", CreativeBlocks}, {58, "工作台", CreativeBlocks},
	{61, "熔炉", CreativeRedstone}, {65, "梯子", CreativeFunctional}, {73, "红石矿石", CreativeRedstone}, {74, "青金石矿石", CreativeBlocks},
	{81, "仙人掌", CreativeNatural}, {83, "甘蔗", CreativeNatural}, {84, "唱片机", CreativeFunctional}, {86, "南瓜", CreativeNatural}, {87, "下界岩", CreativeBlocks},
	{79, "冰", CreativeNatural}, {80, "雪块", CreativeNatural}, {82, "黏土块", CreativeBlocks}, {88, "灵魂沙", CreativeNatural}, {89, "荧石", CreativeBlocks}, {98, "石砖", CreativeBlocks}, {103, "西瓜", CreativeNatural},
	{91, "南瓜灯", CreativeFunctional}, {111, "睡莲", CreativeNatural}, {112, "下界砖块", CreativeBlocks}, {120, "末地传送门框架", CreativeFunctional}, {121, "末地石", CreativeBlocks},
	{122, "龙蛋", CreativeFunctional}, {124, "红石灯", CreativeRedstone}, {126, "橡木台阶", CreativeBlocks}, {129, "绿宝石矿石", CreativeBlocks}, {133, "绿宝石块", CreativeBlocks}, {138, "信标", CreativeFunctional},
	{150, "深板岩", CreativeBlocks}, {152, "红石块", CreativeRedstone}, {153, "投掷器", CreativeBlocks}, {154, "漏斗", CreativeBlocks},
	{155, "石英块", CreativeBlocks}, {159, "白色陶瓦", CreativeDecoration}, {165, "黏液块", CreativeBlocks}, {168, "海晶石", CreativeBlocks}, {169, "海晶灯", CreativeFunctional}, {170, "干草块", CreativeBlocks}, {172, "陶瓦", CreativeDecoration}, {173, "煤炭块", CreativeBlocks}, {174, "浮冰", CreativeNatural}, {179, "红砂岩", CreativeBlocks},

	{268, "木剑", CreativeCombat}, {272, "石剑", CreativeCombat}, {ItemCopperSword, "铜剑", CreativeCombat}, {267, "铁剑", CreativeCombat}, {283, "金剑", CreativeCombat}, {276, "钻石剑", CreativeCombat}, {ItemNetheriteSword, "下界合金剑", CreativeCombat},
	{269, "木锹", CreativeTools}, {270, "木镐", CreativeTools}, {271, "木斧", CreativeTools}, {ItemWoodenHoe, "木锄", CreativeTools},
	{273, "石锹", CreativeTools}, {274, "石镐", CreativeTools}, {275, "石斧", CreativeTools}, {ItemStoneHoe, "石锄", CreativeTools},
	{ItemCopperShovel, "铜锹", CreativeTools}, {ItemCopperPickaxe, "铜镐", CreativeTools}, {ItemCopperAxe, "铜斧", CreativeTools}, {ItemCopperHoe, "铜锄", CreativeTools},
	{256, "铁锹", CreativeTools}, {257, "铁镐", CreativeTools}, {258, "铁斧", CreativeTools}, {ItemIronHoe, "铁锄", CreativeTools},
	{284, "金锹", CreativeTools}, {285, "金镐", CreativeTools}, {286, "金斧", CreativeTools}, {ItemGoldenHoe, "金锄", CreativeTools},
	{277, "钻石锹", CreativeTools}, {278, "钻石镐", CreativeTools}, {279, "钻石斧", CreativeTools}, {ItemDiamondHoe, "钻石锄", CreativeTools},
	{ItemNetheriteShovel, "下界合金锹", CreativeTools}, {ItemNetheritePickaxe, "下界合金镐", CreativeTools}, {ItemNetheriteAxe, "下界合金斧", CreativeTools}, {ItemNetheriteHoe, "下界合金锄", CreativeTools},
	{261, "弓", CreativeCombat}, {259, "打火石", CreativeTools}, {359, "剪刀", CreativeTools},
	{298, "皮革帽子", CreativeCombat}, {299, "皮革外套", CreativeCombat}, {300, "皮革裤子", CreativeCombat}, {301, "皮革靴子", CreativeCombat},
	{306, "铁头盔", CreativeCombat}, {307, "铁胸甲", CreativeCombat}, {308, "铁护腿", CreativeCombat}, {309, "铁靴子", CreativeCombat},
	{310, "钻石头盔", CreativeCombat}, {311, "钻石胸甲", CreativeCombat}, {312, "钻石护腿", CreativeCombat}, {313, "钻石靴子", CreativeCombat},
	{302, "锁链头盔", CreativeCombat}, {303, "锁链胸甲", CreativeCombat}, {304, "锁链护腿", CreativeCombat}, {305, "锁链靴子", CreativeCombat},
	{314, "金头盔", CreativeCombat}, {315, "金胸甲", CreativeCombat}, {316, "金护腿", CreativeCombat}, {317, "金靴子", CreativeCombat},
	{ItemCopperHelmet, "铜头盔", CreativeCombat}, {ItemCopperChestplate, "铜胸甲", CreativeCombat}, {ItemCopperLeggings, "铜护腿", CreativeCombat}, {ItemCopperBoots, "铜靴子", CreativeCombat},
	{ItemNetheriteHelmet, "下界合金头盔", CreativeCombat}, {ItemNetheriteChestplate, "下界合金胸甲", CreativeCombat}, {ItemNetheriteLeggings, "下界合金护腿", CreativeCombat}, {ItemNetheriteBoots, "下界合金靴子", CreativeCombat},
	{ItemRawCopper, "粗铜", CreativeMaterials}, {ItemRawIron, "粗铁", CreativeMaterials}, {ItemRawGold, "粗金", CreativeMaterials}, {ItemEmerald, "绿宝石", CreativeMaterials}, {ItemLapisLazuli, "青金石", CreativeMaterials}, {ItemCopperIngot, "铜锭", CreativeMaterials}, {ItemNetheriteScrap, "下界合金碎片", CreativeMaterials}, {ItemNetheriteIngot, "下界合金锭", CreativeMaterials},

	{262, "箭", CreativeMaterials}, {263, "煤炭", CreativeMaterials}, {264, "钻石", CreativeMaterials}, {265, "铁锭", CreativeMaterials}, {266, "金锭", CreativeMaterials},
	{280, "木棍", CreativeMaterials}, {331, "红石粉", CreativeRedstone}, {352, "骨头", CreativeMaterials}, {351, "骨粉", CreativeMaterials}, {288, "羽毛", CreativeMaterials},
	{289, "火药", CreativeMaterials}, {287, "线", CreativeMaterials}, {334, "皮革", CreativeMaterials}, {318, "燧石", CreativeMaterials}, {295, "小麦种子", CreativeMaterials}, {ItemBeetrootSeeds, "甜菜种子", CreativeMaterials}, {296, "小麦", CreativeMaterials},
	{322, "金苹果", CreativeFood}, {325, "铁桶", CreativeTools}, {326, "水桶", CreativeTools}, {327, "熔岩桶", CreativeTools}, {346, "钓鱼竿", CreativeTools},
	{332, "雪球", CreativeTools}, {344, "鸡蛋", CreativeTools}, {368, "末影珍珠", CreativeTools}, {324, "橡木门", CreativeBlocks},
	{330, "铁门", CreativeFunctional}, {336, "砖", CreativeMaterials}, {337, "黏土球", CreativeMaterials}, {340, "书", CreativeTools}, {345, "指南针", CreativeTools}, {371, "金粒", CreativeMaterials}, {375, "蜘蛛眼", CreativeFood}, {381, "末影之眼", CreativeTools}, {406, "下界石英", CreativeMaterials},
	{328, "矿车", CreativeFunctional}, {333, "橡木船", CreativeFunctional}, {342, "运输矿车", CreativeFunctional}, {343, "熔炉矿车", CreativeFunctional},

	{260, "苹果", CreativeFood}, {297, "面包", CreativeFood}, {319, "生猪排", CreativeFood}, {320, "熟猪排", CreativeFood},
	{363, "生牛肉", CreativeFood}, {364, "牛排", CreativeFood}, {367, "腐肉", CreativeFood}, {365, "生鸡肉", CreativeFood},
	{366, "熟鸡肉", CreativeFood}, {423, "生羊肉", CreativeFood}, {424, "熟羊肉", CreativeFood}, {360, "西瓜片", CreativeFood},
}
