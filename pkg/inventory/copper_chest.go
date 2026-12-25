package inventory

import "math"

const (
	FirstCopperChestItem   int32 = 19721
	LastCopperChestItem    int32 = FirstCopperChestItem + 7
	CopperChestStateBase   int32 = 69500
	CopperChestFacingNorth       = 0
	CopperChestFacingEast        = 1
	CopperChestFacingSouth       = 2
	CopperChestFacingWest        = 3
	CopperChestTypeSingle        = 0
	CopperChestTypeLeft          = 1
	CopperChestTypeRight         = 2
)

var copperChestOxidationNames = [...]string{"copper", "exposed_copper", "weathered_copper", "oxidized_copper"}

func CopperChestItem(oxidation int, waxed bool) int32 {
	if oxidation < 0 || oxidation >= len(copperChestOxidationNames) {
		return 0
	}
	index := oxidation * 2
	if waxed {
		index++
	}
	return FirstCopperChestItem + int32(index)
}

func CopperChestItemProperties(itemID int32) (oxidation int, waxed bool, ok bool) {
	if itemID < FirstCopperChestItem || itemID > LastCopperChestItem {
		return 0, false, false
	}
	index := int(itemID - FirstCopperChestItem)
	return index / 2, index%2 != 0, true
}

func IsCopperChestItem(itemID int32) bool {
	_, _, ok := CopperChestItemProperties(itemID)
	return ok
}

func IsCopperChestBlock(blockID int32) bool {
	return IsCopperChestItem(BlockItemForState(blockID))
}

func CopperChestWax(state int32) (int32, bool) {
	itemID, facing, chestType, open, waterlogged, ok := CopperChestStateProperties(state)
	if !ok {
		return 0, false
	}
	oxidation, waxed, _ := CopperChestItemProperties(itemID)
	if waxed {
		return state, false
	}
	return CopperChestBlockState(CopperChestItem(oxidation, true), facing, chestType, open, waterlogged), true
}

func CopperChestAxe(state int32) (int32, bool) {
	itemID, facing, chestType, open, waterlogged, ok := CopperChestStateProperties(state)
	if !ok {
		return 0, false
	}
	oxidation, waxed, _ := CopperChestItemProperties(itemID)
	if waxed {
		return CopperChestBlockState(CopperChestItem(oxidation, false), facing, chestType, open, waterlogged), true
	}
	if oxidation == 0 {
		return state, false
	}
	return CopperChestBlockState(CopperChestItem(oxidation-1, false), facing, chestType, open, waterlogged), true
}

// CopperChestBlockState stores oxidation, waxing, chest half, facing, open and
// waterlogged properties. The item ID represents the north-facing dry single
// closed state for its oxidation/wax combination.
func CopperChestBlockState(itemID int32, facing, chestType int, open, waterlogged bool) int32 {
	oxidation, waxed, ok := CopperChestItemProperties(itemID)
	if !ok || facing < CopperChestFacingNorth || facing > CopperChestFacingWest || chestType < CopperChestTypeSingle || chestType > CopperChestTypeRight {
		return 0
	}
	if facing == CopperChestFacingNorth && chestType == CopperChestTypeSingle && !open && !waterlogged {
		return itemID
	}
	index := oxidation * 96
	if waxed {
		index += 48
	}
	index += chestType*16 + facing*4
	if open {
		index += 2
	}
	if waterlogged {
		index++
	}
	return CopperChestStateBase + int32(index)
}

func CopperChestStateProperties(state int32) (itemID int32, facing, chestType int, open, waterlogged, ok bool) {
	if IsCopperChestItem(state) {
		return state, CopperChestFacingNorth, CopperChestTypeSingle, false, false, true
	}
	index := state - CopperChestStateBase
	if index < 0 || index >= 4*96 {
		return 0, 0, 0, false, false, false
	}
	oxidation := int(index / 96)
	index %= 96
	waxed := index >= 48
	if waxed {
		index -= 48
	}
	chestType = int(index / 16)
	index %= 16
	facing = int(index / 4)
	open = index&2 != 0
	waterlogged = index&1 != 0
	itemID = CopperChestItem(oxidation, waxed)
	return itemID, facing, chestType, open, waterlogged, true
}

func CopperChestPlacementState(itemID int32, yaw float64, waterlogged bool) int32 {
	if math.IsNaN(yaw) || math.IsInf(yaw, 0) {
		return 0
	}
	facing := (int(math.Floor(yaw*4/360+0.5)) + 2) & 3
	return CopperChestBlockState(itemID, facing, CopperChestTypeSingle, false, waterlogged)
}

func copperChestDefinitions() []ExtendedBlockDefinition {
	definitions := make([]ExtendedBlockDefinition, 0, 8)
	for oxidation, prefix := range copperChestOxidationNames {
		for _, waxed := range []bool{false, true} {
			itemID := CopperChestItem(oxidation, waxed)
			name := "minecraft:" + prefix + "_chest"
			display := [...]string{"铜", "斑驳铜", "风化铜", "氧化铜"}[oxidation] + "箱子"
			if waxed {
				name = "minecraft:waxed_" + prefix + "_chest"
				display = "涂蜡" + display
			}
			definition := ExtendedBlockDefinition{
				RuntimeID: itemID, Name: name,
				TextureTop: "chest", TextureBottom: "chest", TextureSide: "chest", TextureItem: "chest",
				Category: CreativeFunctional, Hardness: 2.5, HarvestTool: ToolAxe, DropRuntimeID: itemID,
			}
			extendedBlockByID[itemID] = definition
			extendedBlockByName[name] = definition
			extendedBlockDisplayNames[name] = display
			definitions = append(definitions, definition)
		}
	}
	return definitions
}

func copperChestStateDefinition(state int32) (ExtendedBlockDefinition, bool) {
	itemID, facing, chestType, open, wet, ok := CopperChestStateProperties(state)
	if !ok {
		return ExtendedBlockDefinition{}, false
	}
	definition, exists := extendedBlockByID[itemID]
	if !exists {
		return ExtendedBlockDefinition{}, false
	}
	definition.RuntimeID = state
	// State attributes live in the blockstate codec; keep metadata available to
	// existing texture and creative helpers through the corresponding item ID.
	_ = facing
	_ = chestType
	_ = open
	_ = wet
	return definition, true
}

func init() {
	copperChestDefinitions()
}
