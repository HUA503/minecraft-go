package inventory

const SculkVeinStateBase int32 = 57300

// Sculk vein uses the same six face flags as glow lichen but has independent
// runtime state IDs and registry identity.
func SculkVeinBlockState(faces uint8, waterlogged bool) int32 {
	if faces == 0 || faces&^uint8(0x3f) != 0 {
		return 0
	}
	state := SculkVeinStateBase + int32(faces)*2
	if waterlogged {
		state++
	}
	return state
}

func SculkVeinStateProperties(state int32) (faces uint8, waterlogged, ok bool) {
	offset := state - SculkVeinStateBase
	if offset < 2 || offset >= 128 {
		return 0, false, false
	}
	return uint8(offset / 2), offset%2 == 1, true
}

func IsSculkVeinBlock(state int32) bool {
	_, _, ok := SculkVeinStateProperties(state)
	return ok
}

func SculkVeinPlacementFace(faceX, faceY, faceZ int32) (uint8, bool) {
	return GlowLichenPlacementFace(faceX, faceY, faceZ)
}

func SculkVeinModelBoxes(state int32) ([]BlockBox, bool) {
	faces, _, ok := SculkVeinStateProperties(state)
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
