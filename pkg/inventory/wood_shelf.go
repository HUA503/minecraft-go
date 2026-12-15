package inventory

import "math"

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

const (
	WoodShelfStateBase     int32 = 54860
	woodShelfStatesPerWood       = 4
	woodShelfPoweredOffset       = int32((LastWoodShelfItem - FirstWoodShelfItem + 1) * woodShelfStatesPerWood)
)

const (
	WoodShelfFacingNorth = iota
	WoodShelfFacingEast
	WoodShelfFacingSouth
	WoodShelfFacingWest
)

// WoodShelfPlacementState encodes the block's horizontal front. Shelves face
// the player, like the vanilla placement rule.
func WoodShelfPlacementState(itemID int32, yaw float64) int32 {
	if !IsWoodShelfItem(itemID) {
		return 0
	}
	angle := math.Mod(yaw, 360)
	if angle < 0 {
		angle += 360
	}
	yawQuarter := int(math.Floor((angle+45)/90)) % 4
	facing := (4 - yawQuarter) % 4
	return WoodShelfBlockState(itemID, facing, false)
}

func WoodShelfBlockState(itemID int32, facing int, powered bool) int32 {
	if !IsWoodShelfItem(itemID) || facing < WoodShelfFacingNorth || facing > WoodShelfFacingWest {
		return 0
	}
	offset := (itemID-FirstWoodShelfItem)*woodShelfStatesPerWood + int32(facing)
	if powered {
		offset += woodShelfPoweredOffset
	}
	return WoodShelfStateBase + offset
}

func WoodShelfStateProperties(state int32) (itemID int32, facing int, powered bool, ok bool) {
	offset := state - WoodShelfStateBase
	if offset < 0 || offset >= 2*woodShelfPoweredOffset {
		return 0, 0, false, false
	}
	if offset >= woodShelfPoweredOffset {
		offset -= woodShelfPoweredOffset
		powered = true
	}
	return FirstWoodShelfItem + offset/woodShelfStatesPerWood, int(offset % woodShelfStatesPerWood), powered, true
}

// WoodShelfFrontFace returns the outward-facing hit side for a shelf state.
func WoodShelfFrontFace(state int32) (faceX, faceZ int32, ok bool) {
	_, facing, _, ok := WoodShelfStateProperties(state)
	if !ok {
		return 0, 0, false
	}
	switch facing {
	case WoodShelfFacingNorth:
		return 0, -1, true
	case WoodShelfFacingEast:
		return 1, 0, true
	case WoodShelfFacingSouth:
		return 0, 1, true
	default:
		return -1, 0, true
	}
}

// WoodShelfModelBoxes follows the 26.3 vanilla shelf body: a 3-pixel back,
// plus 2-pixel top and bottom boards that protrude 2 pixels from the back.
func WoodShelfModelBoxes(state int32) ([]BlockBox, bool) {
	if !IsWoodShelfItem(BlockItemForState(state)) {
		return nil, false
	}
	boxes := []BlockBox{
		{MinX: 0, MinY: 0, MinZ: 13.0 / 16, MaxX: 1, MaxY: 1, MaxZ: 1},
		{MinX: 0, MinY: 0, MinZ: 11.0 / 16, MaxX: 1, MaxY: 4.0 / 16, MaxZ: 13.0 / 16},
		{MinX: 0, MinY: 12.0 / 16, MinZ: 11.0 / 16, MaxX: 1, MaxY: 1, MaxZ: 13.0 / 16},
	}
	_, facing, _, _ := WoodShelfStateProperties(state)
	for i := range boxes {
		boxes[i] = rotateShelfBox(boxes[i], facing)
	}
	return boxes, true
}

func rotateShelfBox(box BlockBox, facing int) BlockBox {
	for turn := 0; turn < facing; turn++ {
		// Rotate north-facing model coordinates clockwise around the block
		// center so the shelf's front follows north -> east -> south -> west.
		box = BlockBox{MinX: 1 - box.MaxZ, MinY: box.MinY, MinZ: box.MinX, MaxX: 1 - box.MinZ, MaxY: box.MaxY, MaxZ: box.MaxX}
	}
	return box
}

func IsWoodShelfItem(itemID int32) bool {
	return itemID >= FirstWoodShelfItem && itemID <= LastWoodShelfItem
}

func IsWoodShelfBlock(blockID int32) bool {
	return IsWoodShelfItem(BlockItemForState(blockID))
}
