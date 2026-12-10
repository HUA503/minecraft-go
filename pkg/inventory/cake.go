package inventory

// CakeBlockStateBase is a project-local range for the seven vanilla cake bite
// states. A full cake has zero bites; six bites leaves the final slice.
const CakeBlockStateBase int32 = 56100

// CakeBlockState encodes the number of slices already eaten. Invalid bite
// counts return zero (air), so callers must validate input before storing it.
func CakeBlockState(bites int) int32 {
	if bites < 0 || bites > 6 {
		return 0
	}
	return CakeBlockStateBase + int32(bites)
}

// CakeStateProperties decodes a cake block state.
func CakeStateProperties(state int32) (bites int, ok bool) {
	if state < CakeBlockStateBase || state > CakeBlockStateBase+6 {
		return 0, false
	}
	return int(state - CakeBlockStateBase), true
}

// CakeModelBox returns the bite-dependent vanilla outline and collision shape.
func CakeModelBox(bites int) (BlockBox, bool) {
	if bites < 0 || bites > 6 {
		return BlockBox{}, false
	}
	return BlockBox{
		MinX: float32(1+2*bites) / 16,
		MinZ: 1.0 / 16,
		MaxX: 15.0 / 16,
		MaxY: 7.0 / 8,
		MaxZ: 15.0 / 16,
	}, true
}
