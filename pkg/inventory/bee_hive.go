package inventory

const (
	ItemBeeNest      int32 = 16611
	ItemBeehive      int32 = 16612
	BeeNestStateBase int32 = 58800
	BeehiveStateBase int32 = 58824
)

// BeeHiveBlockState returns the state for either a natural bee nest or a
// crafted beehive. Facing is north/east/south/west = 0/1/2/3.
func BeeHiveBlockState(itemID int32, facing, honeyLevel int) int32 {
	base := int32(0)
	switch itemID {
	case ItemBeeNest:
		base = BeeNestStateBase
	case ItemBeehive:
		base = BeehiveStateBase
	default:
		return 0
	}
	if facing < 0 || facing > 3 || honeyLevel < 0 || honeyLevel > 5 {
		return 0
	}
	return base + int32(facing*6+honeyLevel)
}

func BeeHiveStateProperties(state int32) (itemID int32, facing, honeyLevel int, ok bool) {
	offset := state - BeeNestStateBase
	if offset < 0 || offset >= 48 {
		return 0, 0, 0, false
	}
	if offset >= 24 {
		itemID, offset = ItemBeehive, offset-24
	} else {
		itemID = ItemBeeNest
	}
	return itemID, int(offset / 6), int(offset % 6), true
}
