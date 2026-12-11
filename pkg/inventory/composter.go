package inventory

import "strconv"

// ComposterStateBase is a project-local state range. It deliberately does not
// overlap any vanilla item runtime ID or the other encoded block-state ranges.
const ComposterStateBase int32 = 60000

// ComposterBlockState encodes vanilla's 0..8 compost level.
func ComposterBlockState(level int) int32 {
	if level < 0 || level > 8 {
		return 0
	}
	return ComposterStateBase + int32(level)
}

func ComposterStateProperties(state int32) (int, bool) {
	level := state - ComposterStateBase
	if level < 0 || level > 8 {
		return 0, false
	}
	return int(level), true
}

func IsComposterState(state int32) bool {
	_, ok := ComposterStateProperties(state)
	return ok
}

func composterBlockDefinition() ExtendedBlockDefinition {
	name := "minecraft:composter"
	extendedBlockDisplayNames[name] = "堆肥桶"
	return ExtendedBlockDefinition{
		RuntimeID: ItemComposter, Name: name,
		TextureTop: "composter_top", TextureBottom: "composter_bottom",
		TextureSide: "composter_side", TextureItem: "composter_side",
		Category: CreativeFunctional, Hardness: 0.6, HarvestTool: ToolAxe,
		DropRuntimeID: ItemComposter,
	}
}

// ComposterItemChancePercent returns the vanilla composting chance tier for
// the supported item registry entries; zero means the item is not compostable.
func ComposterItemChancePercent(itemID int32) int {
	name, ok := ItemRegistryName(itemID)
	if !ok {
		return 0
	}
	switch name {
	case "minecraft:wheat_seeds", "minecraft:beetroot_seeds", "minecraft:pumpkin_seeds", "minecraft:melon_seeds",
		"minecraft:torchflower_seeds", "minecraft:red_shrub", "minecraft:cactus_flower", "minecraft:dried_kelp",
		"minecraft:firefly_bush", "minecraft:glow_berries", "minecraft:hanging_roots", "minecraft:kelp",
		"minecraft:leaf_litter", "minecraft:mangrove_propagule", "minecraft:mangrove_roots", "minecraft:moss_carpet",
		"minecraft:pale_moss_carpet", "minecraft:pale_hanging_moss", "minecraft:pitcher_pod", "minecraft:seagrass",
		"minecraft:short_grass", "minecraft:short_dry_grass", "minecraft:tall_dry_grass", "minecraft:small_dripleaf",
		"minecraft:sweet_berries", "minecraft:wildflowers":
		return 30
	case "minecraft:cactus", "minecraft:dried_kelp_block", "minecraft:flowering_azalea_leaves", "minecraft:glow_lichen",
		"minecraft:melon_slice", "minecraft:nether_sprouts", "minecraft:sugar_cane", "minecraft:tall_grass",
		"minecraft:twisting_vines", "minecraft:vine", "minecraft:weeping_vines":
		return 50
	case "minecraft:allium", "minecraft:apple", "minecraft:azalea", "minecraft:azure_bluet", "minecraft:beetroot",
		"minecraft:big_dripleaf", "minecraft:blue_orchid", "minecraft:brown_mushroom", "minecraft:carrot",
		"minecraft:carved_pumpkin", "minecraft:closed_eyeblossom", "minecraft:cocoa_beans", "minecraft:cornflower",
		"minecraft:crimson_fungus", "minecraft:crimson_roots", "minecraft:dandelion", "minecraft:fern", "minecraft:large_fern",
		"minecraft:lilac", "minecraft:lily_of_the_valley", "minecraft:lily_pad", "minecraft:melon", "minecraft:moss_block",
		"minecraft:mushroom_stem", "minecraft:nether_wart", "minecraft:open_eyeblossom", "minecraft:orange_tulip",
		"minecraft:oxeye_daisy", "minecraft:pale_moss_block", "minecraft:peony", "minecraft:pink_tulip", "minecraft:poppy",
		"minecraft:potato", "minecraft:pumpkin", "minecraft:red_mushroom", "minecraft:red_tulip", "minecraft:rose_bush",
		"minecraft:sea_pickle", "minecraft:shelf_mushroom", "minecraft:shroomlight", "minecraft:spore_blossom",
		"minecraft:straw_bed", "minecraft:sunflower", "minecraft:warped_fungus", "minecraft:warped_roots", "minecraft:wheat",
		"minecraft:white_tulip", "minecraft:wither_rose":
		return 65
	case "minecraft:baked_potato", "minecraft:bread", "minecraft:brown_mushroom_block", "minecraft:cookie",
		"minecraft:flowering_azalea", "minecraft:hay_block", "minecraft:nether_wart_block", "minecraft:pitcher_plant",
		"minecraft:red_mushroom_block", "minecraft:torchflower", "minecraft:warped_wart_block":
		return 85
	case "minecraft:cake", "minecraft:pumpkin_pie":
		return 100
	}
	// Tree leaves and saplings all share the 30% vanilla compost tier.
	if len(name) > len("minecraft:_leaves") && name[len(name)-len("_leaves"):] == "_leaves" {
		return 30
	}
	if len(name) > len("minecraft:_sapling") && name[len(name)-len("_sapling"):] == "_sapling" {
		return 30
	}
	return 0
}

// ComposterModelBoxes gives the open wooden shell used by both collision and
// the mesh builder. The center remains open for compost visibility.
func ComposterModelBoxes() []BlockBox {
	const t = float32(2.0 / 16)
	return []BlockBox{
		{MinX: t, MinY: 0, MinZ: t, MaxX: 1 - t, MaxY: t, MaxZ: 1 - t},
		{MinX: 0, MinY: t, MinZ: 0, MaxX: t, MaxY: 1, MaxZ: 1},
		{MinX: 1 - t, MinY: t, MinZ: 0, MaxX: 1, MaxY: 1, MaxZ: 1},
		{MinX: t, MinY: t, MinZ: 0, MaxX: 1 - t, MaxY: 1, MaxZ: t},
		{MinX: t, MinY: t, MinZ: 1 - t, MaxX: 1 - t, MaxY: 1, MaxZ: 1},
	}
}

func ComposterTopTexture(level int) string {
	switch {
	case level >= 7:
		return "composter_ready"
	case level > 0:
		return "composter_compost"
	default:
		return "composter_top"
	}
}

// ParseComposterLevel validates a serialized block-state level.
func ParseComposterLevel(value string) (int, bool) {
	level, err := strconv.Atoi(value)
	return level, err == nil && level >= 0 && level <= 8
}
