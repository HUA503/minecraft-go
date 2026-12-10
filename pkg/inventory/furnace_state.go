package inventory

import "math"

// FurnaceStateBase reserves local runtime IDs for facing/lit states of furnace
// blocks. The IDs are project-local and are translated through the block-state
// NBT codec before a chunk is written.
const (
	FurnaceStateBase      int32 = 59700
	furnaceStatesPerBlock       = 8
)

var furnaceBlockItems = [...]int32{ItemFurnace, ItemSmoker, ItemBlastFurnace}

// FurnaceBlockState returns a furnace block state. Facing is north/east/south/
// west = 0/1/2/3.
func FurnaceBlockState(itemID int32, facing int, lit bool) int32 {
	if itemID == ItemFurnace+1 { // Legacy lit furnace runtime ID.
		itemID = ItemFurnace
		lit = true
	}
	itemIndex := -1
	for index, candidate := range furnaceBlockItems {
		if candidate == itemID {
			itemIndex = index
			break
		}
	}
	if itemIndex < 0 || facing < 0 || facing > 3 {
		return 0
	}
	offset := int32(itemIndex*furnaceStatesPerBlock + facing*2)
	if lit {
		offset++
	}
	return FurnaceStateBase + offset
}

// FurnaceStateProperties decodes local furnace states and the legacy furnace
// IDs that predate facing/lit state preservation.
func FurnaceStateProperties(state int32) (itemID int32, facing int, lit bool, ok bool) {
	switch state {
	case ItemFurnace:
		return ItemFurnace, 0, false, true
	case ItemFurnace + 1:
		return ItemFurnace, 0, true, true
	case ItemSmoker, ItemBlastFurnace:
		return state, 0, false, true
	}
	offset := state - FurnaceStateBase
	if offset < 0 || offset >= int32(len(furnaceBlockItems)*furnaceStatesPerBlock) {
		return 0, 0, false, false
	}
	itemID = furnaceBlockItems[offset/furnaceStatesPerBlock]
	properties := int(offset % furnaceStatesPerBlock)
	return itemID, properties / 2, properties%2 == 1, true
}

// FurnacePlacementState faces the furnace toward the player, as in Java.
func FurnacePlacementState(itemID int32, yaw float64) (int32, bool) {
	if !IsFurnaceItem(itemID) {
		return 0, false
	}
	normalized := math.Mod(yaw, 360)
	if normalized < 0 {
		normalized += 360
	}
	yawQuarter := int(math.Floor((normalized+45)/90)) % 4
	facing := (4 - yawQuarter) % 4
	return FurnaceBlockState(itemID, facing, false), true
}

// FurnaceStateWithLit changes the lit property without changing block type or
// facing. It also upgrades legacy furnace IDs to explicit local states.
func FurnaceStateWithLit(state int32, lit bool) (int32, bool) {
	itemID, facing, _, ok := FurnaceStateProperties(state)
	if !ok {
		return 0, false
	}
	return FurnaceBlockState(itemID, facing, lit), true
}

func IsFurnaceItem(itemID int32) bool {
	return itemID == ItemFurnace || itemID == ItemSmoker || itemID == ItemBlastFurnace
}
