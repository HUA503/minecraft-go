package inventory

// NetherVineStateBase reserves four local states: head and plant segments for
// each of the two Nether vine families. The local IDs are not Java state IDs.
const NetherVineStateBase int32 = 57000

const (
	WeepingVineHead int32 = NetherVineStateBase + iota
	WeepingVinePlant
	TwistingVineHead
	TwistingVinePlant
)

func NetherVineItem(state int32) (itemID int32, head bool, ok bool) {
	switch state {
	case WeepingVineHead:
		return ItemWeepingVines, true, true
	case WeepingVinePlant:
		return ItemWeepingVines, false, true
	case TwistingVineHead:
		return ItemTwistingVines, true, true
	case TwistingVinePlant:
		return ItemTwistingVines, false, true
	default:
		return 0, false, false
	}
}

func NetherVineState(itemID int32, head bool) int32 {
	switch itemID {
	case ItemWeepingVines:
		if head {
			return WeepingVineHead
		}
		return WeepingVinePlant
	case ItemTwistingVines:
		if head {
			return TwistingVineHead
		}
		return TwistingVinePlant
	default:
		return 0
	}
}

func IsNetherVine(state int32) bool {
	_, _, ok := NetherVineItem(state)
	return ok
}

func IsClimbableBlock(state int32) bool {
	return state == 65 || IsScaffolding(state) || IsVineBlock(state) || IsNetherVine(state) || IsCaveVines(state)
}

func IsNetherVineItem(itemID int32) bool {
	return itemID == ItemWeepingVines || itemID == ItemTwistingVines
}
