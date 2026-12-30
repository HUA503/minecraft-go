package inventory

import "strings"

// MapColorBaseID returns the vanilla base map-palette ID for common terrain
// blocks. Zero means that the block is transparent on a map.
func MapColorBaseID(blockID int32) byte {
	if IsWaterBlock(blockID) {
		return 12
	}
	if IsLavaBlock(blockID) {
		return 4
	}
	if IsCrop(blockID) || IsDecorativePlantBlock(blockID) {
		return 7
	}
	if blockID == ItemGrass || blockID == ItemSlimeBlock {
		return 1
	}
	if IsFarmland(blockID) || blockID == ItemDirt {
		return 10
	}
	if base, ok := mapColorForName(blockID); ok {
		return base
	}
	return 0
}

func mapColorForName(blockID int32) (byte, bool) {
	name, ok := ItemRegistryName(BlockItemForState(blockID))
	if !ok {
		if definition, extended := ExtendedBlockByID(blockID); extended {
			name, ok = definition.Name, true
		}
	}
	if !ok {
		return 0, false
	}
	if strings.HasPrefix(name, "minecraft:") {
		name = strings.TrimPrefix(name, "minecraft:")
	}
	if color, exists := terrainMapColors[name]; exists {
		return color, true
	}
	for _, family := range []struct {
		suffix string
		base   byte
	}{
		{"_wool", 3}, {"_concrete", 3}, {"_concrete_powder", 3},
		{"_glazed_terracotta", 3}, {"_shulker_box", 3}, {"_bed", 3},
	} {
		if strings.HasSuffix(name, family.suffix) {
			return family.base, true
		}
	}
	return 0, false
}

var terrainMapColors = map[string]byte{
	"sand": 2, "sandstone": 2, "smooth_sandstone": 2, "cut_sandstone": 2,
	"red_sand": 37, "red_sandstone": 37,
	"stone": 11, "cobblestone": 11, "deepslate": 11, "cobbled_deepslate": 11,
	"andesite": 11, "diorite": 11, "granite": 11, "tuff": 11, "bedrock": 11,
	"gravel": 11, "coal_ore": 11, "iron_ore": 11, "copper_ore": 11,
	"gold_ore": 11, "redstone_ore": 11, "lapis_ore": 11, "diamond_ore": 11,
	"emerald_ore": 11, "nether_quartz_ore": 11, "ancient_debris": 11,
	"oak_log": 13, "spruce_log": 13, "birch_log": 2, "jungle_log": 13,
	"acacia_log": 15, "dark_oak_log": 13, "mangrove_log": 13, "cherry_log": 20,
	"pale_oak_log": 22, "poplar_log": 22,
	"oak_planks": 13, "spruce_planks": 13, "birch_planks": 2, "jungle_planks": 13,
	"acacia_planks": 15, "dark_oak_planks": 13, "mangrove_planks": 13,
	"cherry_planks": 20, "pale_oak_planks": 22, "poplar_planks": 22,
	"oak_leaves": 7, "spruce_leaves": 7, "birch_leaves": 7, "jungle_leaves": 7,
	"acacia_leaves": 7, "dark_oak_leaves": 7, "mangrove_leaves": 7,
	"cherry_leaves": 20, "pale_oak_leaves": 7, "poplar_leaves": 18,
	"snow": 8, "snow_block": 8, "powder_snow": 8,
	"ice": 5, "packed_ice": 5, "blue_ice": 5, "frosted_ice": 5,
	"netherrack": 35, "nether_bricks": 35, "soul_sand": 34, "soul_soil": 34,
	"quartz_block": 14, "smooth_quartz": 14, "end_stone": 2,
	"clay": 9, "mud": 10, "packed_mud": 34, "terracotta": 34,
	"bricks": 42, "moss_block": 7, "mossy_cobblestone": 7,
	"prismarine": 23, "prismarine_bricks": 23, "dark_prismarine": 25,
	"hay_block": 18, "pumpkin": 18, "melon": 19, "cactus": 7,
	"glowstone": 2, "sea_lantern": 23, "obsidian": 29,
}
