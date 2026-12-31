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
	if color, exists := dyedMapColorForName(name); exists {
		return color, true
	}
	if color, exists := terrainMapColors[name]; exists {
		return color, true
	}
	if strings.HasSuffix(name, "_banner") {
		return 13, true
	}
	return 0, false
}

var mapDyeColorIDs = map[string]byte{
	"white": 8, "orange": 15, "magenta": 16, "light_blue": 17,
	"yellow": 18, "lime": 19, "pink": 20, "gray": 21,
	"light_gray": 22, "cyan": 23, "purple": 24, "blue": 25,
	"brown": 26, "green": 27, "red": 28, "black": 29,
}

var mapTerracottaColorIDs = map[string]byte{
	"white": 36, "orange": 37, "magenta": 38, "light_blue": 39,
	"yellow": 40, "lime": 41, "pink": 42, "gray": 43,
	"light_gray": 44, "cyan": 45, "purple": 46, "blue": 47,
	"brown": 48, "green": 49, "red": 50, "black": 51,
}

func dyedMapColorForName(name string) (byte, bool) {
	for dye, color := range mapDyeColorIDs {
		for _, suffix := range []string{
			"_wool", "_carpet", "_shulker_box", "_bed", "_stained_glass",
			"_glazed_terracotta", "_concrete", "_concrete_powder", "_candle",
		} {
			if name == dye+suffix {
				return color, true
			}
		}
	}
	for dye, color := range mapTerracottaColorIDs {
		if name == dye+"_terracotta" {
			return color, true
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
	"pale_oak_log": 11, "poplar_log": 34,
	"oak_planks": 13, "spruce_planks": 13, "birch_planks": 2, "jungle_planks": 13,
	"acacia_planks": 15, "dark_oak_planks": 13, "mangrove_planks": 13,
	"pale_oak_planks": 14, "poplar_planks": 22,
	"oak_leaves": 7, "spruce_leaves": 7, "birch_leaves": 7, "jungle_leaves": 7,
	"acacia_leaves": 7, "dark_oak_leaves": 7, "mangrove_leaves": 7,
	"cherry_leaves": 20, "pale_oak_leaves": 6, "poplar_leaves": 18,
	"orange_poplar_leaves": 15, "yellow_poplar_leaves": 18, "red_poplar_leaves": 28,
	"snow": 8, "snow_block": 8, "powder_snow": 8,
	"ice": 5, "packed_ice": 5, "blue_ice": 5, "frosted_ice": 5,
	"packed_ice_bricks": 5, "chiseled_packed_ice": 5, "ice_crystal": 5, "icicle": 5, "brittle_ice": 5,
	"netherrack": 35, "nether_bricks": 35, "soul_sand": 34, "soul_soil": 34,
	"quartz_block": 14, "smooth_quartz": 14, "end_stone": 2,
	"cherry_planks": 36, "calcite": 36, "polished_calcite": 36, "polished_calcite_bricks": 36,
	"snow_bricks": 8,
	"clay":        9, "mud": 10, "packed_mud": 34, "terracotta": 34,
	"bricks": 42, "moss_block": 7, "mossy_cobblestone": 7,
	"prismarine": 23, "prismarine_bricks": 23, "dark_prismarine": 25,
	"hay_block": 18, "pumpkin": 18, "melon": 19, "cactus": 7,
	"glowstone": 2, "sea_lantern": 23, "obsidian": 29,
}
