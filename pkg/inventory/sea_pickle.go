package inventory

const (
	ItemSeaPickle      int32 = 16516
	SeaPickleStateBase int32 = 56000
)

// SeaPickleBlockState encodes the pickle count and waterlogged property. The
// single, dry state keeps the item runtime ID for compatibility with ordinary
// block placement; all other states use project-local IDs.
func SeaPickleBlockState(count int, waterlogged bool) int32 {
	if count < 1 || count > 4 {
		return ItemSeaPickle
	}
	if count == 1 && !waterlogged {
		return ItemSeaPickle
	}
	state := SeaPickleStateBase + int32((count-1)*2)
	if waterlogged {
		state++
	}
	return state
}

// SeaPickleStateProperties returns the pickle count and whether this state
// occupies water.
func SeaPickleStateProperties(state int32) (count int, waterlogged bool, ok bool) {
	if state == ItemSeaPickle {
		return 1, false, true
	}
	offset := state - SeaPickleStateBase
	if offset < 0 || offset >= 8 {
		return 0, false, false
	}
	return int(offset/2) + 1, offset%2 == 1, true
}

func IsSeaPickleBlock(state int32) bool {
	_, _, ok := SeaPickleStateProperties(state)
	return ok
}

// SeaPickleModelBoxes gives each pickle body a small, selectable model and a
// shared low plate. It is also used by the software mesh builder.
func SeaPickleModelBoxes(count int) []BlockBox {
	if count < 1 || count > 4 {
		count = 1
	}
	boxes := []BlockBox{{MinX: 4.0 / 16, MinY: 0, MinZ: 4.0 / 16, MaxX: 12.0 / 16, MaxY: 2.0 / 16, MaxZ: 12.0 / 16}}
	positions := [4][2]int{}
	switch count {
	case 1:
		positions[0] = [2]int{7, 7}
	case 2:
		positions[0], positions[1] = [2]int{5, 5}, [2]int{9, 9}
	case 3:
		positions[0], positions[1], positions[2] = [2]int{5, 5}, [2]int{9, 5}, [2]int{7, 9}
	case 4:
		positions = [4][2]int{{5, 5}, {9, 5}, {5, 9}, {9, 9}}
	}
	for i := 0; i < count; i++ {
		x, z := positions[i][0], positions[i][1]
		boxes = append(boxes, BlockBox{
			MinX: float32(x) / 16, MinY: 2.0 / 16, MinZ: float32(z) / 16,
			MaxX: float32(x+2) / 16, MaxY: 8.0 / 16, MaxZ: float32(z+2) / 16,
		})
	}
	return boxes
}
