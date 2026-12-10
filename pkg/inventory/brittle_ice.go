package inventory

// BrittleIceStateBase reserves the four crack stages used by the 26.4 block.
// The runtime IDs are local to this project; Java stores the age property.
const (
	ItemBrittleIce        int32 = 16613
	BrittleIceStateBase   int32 = 58900
	BrittleIceTextureBase int32 = 59000
	BrittleIceMaxAge            = 3
)

func BrittleIceBlockState(age int) int32 {
	if age < 0 || age > BrittleIceMaxAge {
		return 0
	}
	return BrittleIceStateBase + int32(age)
}

func BrittleIceStateProperties(state int32) (age int, ok bool) {
	if state == ItemBrittleIce {
		return 0, true
	}
	offset := state - BrittleIceStateBase
	if offset < 0 || offset > BrittleIceMaxAge {
		return 0, false
	}
	return int(offset), true
}

func IsBrittleIce(state int32) bool {
	_, ok := BrittleIceStateProperties(state)
	return ok
}
