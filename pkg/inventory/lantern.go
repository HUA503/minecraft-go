package inventory

const (
	LanternStateBase int32 = 56200
)

func IsLanternItem(itemID int32) bool {
	return itemID >= ItemLantern && itemID <= ItemCopperLantern
}

// LanternBlockState represents the placement orientation and waterlogged
// property for the three lantern families in the local runtime.
func LanternBlockState(itemID int32, hanging, waterlogged bool) int32 {
	index := itemID - ItemLantern
	if index < 0 || index > ItemCopperLantern-ItemLantern {
		return itemID
	}
	if !hanging && !waterlogged {
		return itemID
	}
	flags := 0
	if hanging {
		flags |= 1
	}
	if waterlogged {
		flags |= 2
	}
	return LanternStateBase + index*4 + int32(flags)
}

// LanternStateProperties resolves both default item IDs and placed states.
func LanternStateProperties(state int32) (itemID int32, hanging, waterlogged, ok bool) {
	if state >= ItemLantern && state <= ItemCopperLantern {
		return state, false, false, true
	}
	offset := state - LanternStateBase
	if offset < 0 || offset >= (ItemCopperLantern-ItemLantern+1)*4 {
		return 0, false, false, false
	}
	index, flags := offset/4, offset%4
	return ItemLantern + index, flags&1 != 0, flags&2 != 0, true
}

// LanternModelBoxes is a compact block-local lantern silhouette. The boxes
// are shared by selection/collision and mesh generation.
func LanternModelBoxes(hanging bool) []BlockBox {
	if hanging {
		return []BlockBox{
			{MinX: 7.0 / 16, MinY: 14.0 / 16, MinZ: 7.0 / 16, MaxX: 9.0 / 16, MaxY: 1, MaxZ: 9.0 / 16},
			{MinX: 4.0 / 16, MinY: 11.0 / 16, MinZ: 4.0 / 16, MaxX: 12.0 / 16, MaxY: 14.0 / 16, MaxZ: 12.0 / 16},
			{MinX: 5.0 / 16, MinY: 5.0 / 16, MinZ: 5.0 / 16, MaxX: 11.0 / 16, MaxY: 11.0 / 16, MaxZ: 11.0 / 16},
			{MinX: 4.0 / 16, MinY: 4.0 / 16, MinZ: 4.0 / 16, MaxX: 12.0 / 16, MaxY: 5.0 / 16, MaxZ: 12.0 / 16},
		}
	}
	return []BlockBox{
		{MinX: 4.0 / 16, MinY: 3.0 / 16, MinZ: 4.0 / 16, MaxX: 12.0 / 16, MaxY: 4.0 / 16, MaxZ: 12.0 / 16},
		{MinX: 5.0 / 16, MinY: 4.0 / 16, MinZ: 5.0 / 16, MaxX: 11.0 / 16, MaxY: 10.0 / 16, MaxZ: 11.0 / 16},
		{MinX: 4.0 / 16, MinY: 10.0 / 16, MinZ: 4.0 / 16, MaxX: 12.0 / 16, MaxY: 13.0 / 16, MaxZ: 12.0 / 16},
	}
}
