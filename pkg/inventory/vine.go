package inventory

const VineStateBase int32 = 56700

const (
	VineFaceNorth uint8 = 1 << iota
	VineFaceSouth
	VineFaceWest
	VineFaceEast
	VineFaceUp
)

func VineBlockState(faces uint8) int32 {
	if faces == 0 || faces&^uint8(0x1f) != 0 {
		return 0
	}
	return VineStateBase + int32(faces)
}

func VineStateProperties(state int32) (faces uint8, ok bool) {
	offset := state - VineStateBase
	if offset < 1 || offset > 0x1f {
		return 0, false
	}
	return uint8(offset), true
}

func IsVineItem(itemID int32) bool { return itemID == ItemVines }

func IsVineBlock(state int32) bool {
	_, ok := VineStateProperties(state)
	return ok
}

func IsClimbableBlock(state int32) bool { return state == 65 || IsVineBlock(state) }

// VinePlacementFace describes the supporting face adjacent to the target cell.
func VinePlacementFace(faceX, faceY, faceZ int32) (uint8, bool) {
	switch {
	case faceY < 0:
		return VineFaceUp, true
	case faceZ > 0:
		return VineFaceNorth, true
	case faceZ < 0:
		return VineFaceSouth, true
	case faceX > 0:
		return VineFaceWest, true
	case faceX < 0:
		return VineFaceEast, true
	default:
		return 0, false
	}
}

func VineModelBoxes(state int32) ([]BlockBox, bool) {
	faces, ok := VineStateProperties(state)
	if !ok {
		return nil, false
	}
	const edge = float32(1.0 / 16)
	boxes := make([]BlockBox, 0, 5)
	if faces&VineFaceNorth != 0 {
		boxes = append(boxes, BlockBox{MinX: 0, MinY: 0, MinZ: 0, MaxX: 1, MaxY: 1, MaxZ: edge})
	}
	if faces&VineFaceSouth != 0 {
		boxes = append(boxes, BlockBox{MinX: 0, MinY: 0, MinZ: 1 - edge, MaxX: 1, MaxY: 1, MaxZ: 1})
	}
	if faces&VineFaceWest != 0 {
		boxes = append(boxes, BlockBox{MinX: 0, MinY: 0, MinZ: 0, MaxX: edge, MaxY: 1, MaxZ: 1})
	}
	if faces&VineFaceEast != 0 {
		boxes = append(boxes, BlockBox{MinX: 1 - edge, MinY: 0, MinZ: 0, MaxX: 1, MaxY: 1, MaxZ: 1})
	}
	if faces&VineFaceUp != 0 {
		boxes = append(boxes, BlockBox{MinX: 0, MinY: 1 - edge, MinZ: 0, MaxX: 1, MaxY: 1, MaxZ: 1})
	}
	return boxes, true
}
