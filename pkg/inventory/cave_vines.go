package inventory

// Cave vines have separate tip and plant states, each with a berries property.
// These are local simulation IDs rather than Java global state IDs.
const CaveVinesStateBase int32 = 59500

const (
	CaveVinesHeadNoBerries int32 = CaveVinesStateBase + iota
	CaveVinesHeadBerries
	CaveVinesPlantNoBerries
	CaveVinesPlantBerries
)

const (
	CaveVinesTextureHead int32 = 54162 + iota
	CaveVinesTextureHeadLit
	CaveVinesTexturePlant
	CaveVinesTexturePlantLit
)

func CaveVinesState(head, berries bool) int32 {
	offset := 2
	if head {
		offset = 0
	}
	if berries {
		offset++
	}
	return CaveVinesStateBase + int32(offset)
}

func CaveVinesStateProperties(state int32) (head, berries, ok bool) {
	offset := state - CaveVinesStateBase
	if offset < 0 || offset > 3 {
		return false, false, false
	}
	return offset < 2, offset%2 == 1, true
}

func IsCaveVines(state int32) bool {
	_, _, ok := CaveVinesStateProperties(state)
	return ok
}
