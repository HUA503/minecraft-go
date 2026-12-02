package inventory

const GlowLichenStateBase int32 = 56400

const (
	LichenFaceDown uint8 = 1 << iota
	LichenFaceUp
	LichenFaceNorth
	LichenFaceSouth
	LichenFaceWest
	LichenFaceEast
)

func GlowLichenBlockState(faces uint8, waterlogged bool) int32 {
	if faces == 0 || faces&^uint8(0x3f) != 0 {
		return 0
	}
	state := GlowLichenStateBase + int32(faces)*2
	if waterlogged {
		state++
	}
	return state
}

func GlowLichenStateProperties(state int32) (faces uint8, waterlogged, ok bool) {
	offset := state - GlowLichenStateBase
	if offset < 2 || offset >= 128 {
		return 0, false, false
	}
	return uint8(offset / 2), offset%2 == 1, true
}

func IsGlowLichenItem(itemID int32) bool { return itemID == ItemGlowLichen }

func IsGlowLichenBlock(state int32) bool {
	_, _, ok := GlowLichenStateProperties(state)
	return ok
}

// GlowLichenPlacementFace maps the struck solid's outward face to the lichen
// face attached to that solid from the adjacent target cell.
func GlowLichenPlacementFace(faceX, faceY, faceZ int32) (uint8, bool) {
	switch {
	case faceY > 0:
		return LichenFaceUp, true
	case faceY < 0:
		return LichenFaceDown, true
	case faceZ > 0:
		return LichenFaceNorth, true
	case faceZ < 0:
		return LichenFaceSouth, true
	case faceX > 0:
		return LichenFaceWest, true
	case faceX < 0:
		return LichenFaceEast, true
	default:
		return 0, false
	}
}

func GlowLichenModelBoxes(state int32) ([]BlockBox, bool) {
	faces, _, ok := GlowLichenStateProperties(state)
	if !ok {
		return nil, false
	}
	const edge = float32(1.0 / 16)
	boxes := make([]BlockBox, 0, 6)
	if faces&LichenFaceUp != 0 {
		boxes = append(boxes, BlockBox{MinX: 0, MinY: 0, MinZ: 0, MaxX: 1, MaxY: edge, MaxZ: 1})
	}
	if faces&LichenFaceDown != 0 {
		boxes = append(boxes, BlockBox{MinX: 0, MinY: 1 - edge, MinZ: 0, MaxX: 1, MaxY: 1, MaxZ: 1})
	}
	if faces&LichenFaceNorth != 0 {
		boxes = append(boxes, BlockBox{MinX: 0, MinY: 0, MinZ: 0, MaxX: 1, MaxY: 1, MaxZ: edge})
	}
	if faces&LichenFaceSouth != 0 {
		boxes = append(boxes, BlockBox{MinX: 0, MinY: 0, MinZ: 1 - edge, MaxX: 1, MaxY: 1, MaxZ: 1})
	}
	if faces&LichenFaceWest != 0 {
		boxes = append(boxes, BlockBox{MinX: 0, MinY: 0, MinZ: 0, MaxX: edge, MaxY: 1, MaxZ: 1})
	}
	if faces&LichenFaceEast != 0 {
		boxes = append(boxes, BlockBox{MinX: 1 - edge, MinY: 0, MinZ: 0, MaxX: 1, MaxY: 1, MaxZ: 1})
	}
	return boxes, true
}
