package inventory

import "strconv"

const sculkShriekerCanSummonState int32 = 57500

// SculkShriekerBlockState represents the Java can_summon state. Generated
// catalyst shriekers pass false; the plain item ID is also the false default.
func SculkShriekerBlockState(canSummon bool) int32 {
	if !canSummon {
		return ItemSculkShrieker
	}
	return sculkShriekerCanSummonState
}

func SculkShriekerStateProperties(state int32) (canSummon, ok bool) {
	switch state {
	case ItemSculkShrieker:
		return false, true
	case sculkShriekerCanSummonState:
		return true, true
	default:
		return false, false
	}
}

func IsSculkShriekerState(state int32) bool {
	_, ok := SculkShriekerStateProperties(state)
	return ok
}

func parseSculkShriekerCanSummon(value string) (bool, bool) {
	parsed, err := strconv.ParseBool(value)
	return parsed, err == nil
}
