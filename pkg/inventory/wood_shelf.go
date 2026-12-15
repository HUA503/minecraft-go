package inventory

type woodShelfDefinition struct {
	itemID     int32
	wood       string
	display    string
	ingredient string
}

var woodShelfDefinitions = [...]woodShelfDefinition{
	{FirstWoodShelfItem + 0, "oak", "橡木", "minecraft:stripped_oak_log"},
	{FirstWoodShelfItem + 1, "spruce", "云杉木", "minecraft:stripped_spruce_log"},
	{FirstWoodShelfItem + 2, "birch", "白桦木", "minecraft:stripped_birch_log"},
	{FirstWoodShelfItem + 3, "jungle", "丛林木", "minecraft:stripped_jungle_log"},
	{FirstWoodShelfItem + 4, "acacia", "金合欢木", "minecraft:stripped_acacia_log"},
	{FirstWoodShelfItem + 5, "dark_oak", "深色橡木", "minecraft:stripped_dark_oak_log"},
	{FirstWoodShelfItem + 6, "mangrove", "红树木", "minecraft:stripped_mangrove_log"},
	{FirstWoodShelfItem + 7, "cherry", "樱花木", "minecraft:stripped_cherry_log"},
	{FirstWoodShelfItem + 8, "pale_oak", "苍白橡木", "minecraft:stripped_pale_oak_log"},
	{FirstWoodShelfItem + 9, "poplar", "杨木", "minecraft:stripped_poplar_log"},
	{FirstWoodShelfItem + 10, "bamboo", "竹", "minecraft:stripped_bamboo_block"},
	{FirstWoodShelfItem + 11, "crimson", "绯红菌柄", "minecraft:stripped_crimson_stem"},
	{FirstWoodShelfItem + 12, "warped", "诡异菌柄", "minecraft:stripped_warped_stem"},
}

func woodShelfBlockDefinitions() []ExtendedBlockDefinition {
	definitions := make([]ExtendedBlockDefinition, 0, len(woodShelfDefinitions))
	for _, shelf := range woodShelfDefinitions {
		name := "minecraft:" + shelf.wood + "_shelf"
		texture := shelf.wood + "_shelf"
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: shelf.itemID, Name: name,
			TextureTop: texture, TextureBottom: texture, TextureSide: texture, TextureItem: texture,
			Category: CreativeFunctional, Hardness: 2.0, HarvestTool: ToolAxe,
			DropRuntimeID: shelf.itemID,
		})
		extendedBlockDisplayNames[name] = shelf.display + "搁架"
	}
	return definitions
}

// WoodShelfItemDefinitions lists the 26.3 shelf items in creative-tab order.
func WoodShelfItemDefinitions() []int32 {
	items := make([]int32, len(woodShelfDefinitions))
	for index, shelf := range woodShelfDefinitions {
		items[index] = shelf.itemID
	}
	return items
}

const WoodShelfSlotCount = 3

func IsWoodShelfItem(itemID int32) bool {
	return itemID >= FirstWoodShelfItem && itemID <= LastWoodShelfItem
}

func IsWoodShelfBlock(blockID int32) bool {
	return IsWoodShelfItem(BlockItemForState(blockID))
}
