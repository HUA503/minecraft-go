package inventory

// BellFacing is the horizontal direction the bell faces: north/east/south/west.
type BellFacing uint8

const (
	BellFacingNorth BellFacing = iota
	BellFacingEast
	BellFacingSouth
	BellFacingWest
)

// BellAttachment describes the support arrangement of a placed bell.
type BellAttachment uint8

const (
	BellAttachmentFloor BellAttachment = iota
	BellAttachmentCeiling
	BellAttachmentSingleWall
	BellAttachmentDoubleWall
)

const bellStateCount int32 = 4 * 4 * 2

// BellBlockState encodes the vanilla facing, attachment and powered properties
// in project-local IDs. ItemBell is the north-facing, floor-mounted default.
func BellBlockState(facing BellFacing, attachment BellAttachment, powered bool) int32 {
	if facing > BellFacingWest || attachment > BellAttachmentDoubleWall {
		return 0
	}
	state := ItemBell + int32(attachment)*8 + int32(facing)*2
	if powered {
		state++
	}
	return state
}

// BellStateProperties decodes a local bell state.
func BellStateProperties(state int32) (BellFacing, BellAttachment, bool, bool) {
	offset := state - ItemBell
	if offset < 0 || offset >= bellStateCount {
		return 0, 0, false, false
	}
	return BellFacing((offset / 2) % 4), BellAttachment(offset / 8), offset%2 != 0, true
}

// BellPlacementState chooses a floor, ceiling or single-wall attachment from
// the clicked face. Floor and ceiling bells face the player; wall bells face
// outward from the supporting wall.
func BellPlacementState(faceX, faceY, faceZ int32, yaw float64) int32 {
	if faceY > 0 {
		facing := bellFacingFromYaw(yaw)
		return BellBlockState(facing, BellAttachmentFloor, false)
	}
	if faceY < 0 {
		facing := bellFacingFromYaw(yaw)
		return BellBlockState(facing, BellAttachmentCeiling, false)
	}
	switch {
	case faceX < 0:
		return BellBlockState(BellFacingEast, BellAttachmentSingleWall, false)
	case faceX > 0:
		return BellBlockState(BellFacingWest, BellAttachmentSingleWall, false)
	case faceZ < 0:
		return BellBlockState(BellFacingSouth, BellAttachmentSingleWall, false)
	case faceZ > 0:
		return BellBlockState(BellFacingNorth, BellAttachmentSingleWall, false)
	default:
		return 0
	}
}

// BellSupportOffset returns the direction from a bell to the block that
// carries it. Wall-mounted bell facings point toward the support block.
func BellSupportOffset(state int32) (int32, int32, int32, bool) {
	facing, attachment, _, ok := BellStateProperties(state)
	if !ok {
		return 0, 0, 0, false
	}
	switch attachment {
	case BellAttachmentFloor:
		return 0, -1, 0, true
	case BellAttachmentCeiling:
		return 0, 1, 0, true
	case BellAttachmentSingleWall, BellAttachmentDoubleWall:
		switch facing {
		case BellFacingNorth:
			return 0, 0, -1, true
		case BellFacingEast:
			return 1, 0, 0, true
		case BellFacingSouth:
			return 0, 0, 1, true
		case BellFacingWest:
			return -1, 0, 0, true
		}
	}
	return 0, 0, 0, false
}

func bellFacingFromYaw(yaw float64) BellFacing {
	state, ok := FurnacePlacementState(ItemFurnace, yaw)
	if !ok {
		return BellFacingNorth
	}
	_, facing, _, ok := FurnaceStateProperties(state)
	if !ok {
		return BellFacingNorth
	}
	return BellFacing(facing)
}

// BellModelBoxes returns a compact collision/model approximation for all
// supported attachment states. The renderer uses the same boxes to keep the
// visible bell within its interaction shape.
func BellModelBoxes(state int32) ([]BlockBox, bool) {
	facing, attachment, _, ok := BellStateProperties(state)
	if !ok {
		return nil, false
	}
	const (
		bodyMin = float32(4.0 / 16)
		bodyMax = float32(12.0 / 16)
	)
	boxes := []BlockBox{{MinX: bodyMin, MinY: 4.0 / 16, MinZ: bodyMin, MaxX: bodyMax, MaxY: 12.0 / 16, MaxZ: bodyMax}}
	switch attachment {
	case BellAttachmentFloor:
		boxes = append(boxes, BlockBox{MinX: 2.0 / 16, MinY: 12.0 / 16, MinZ: 2.0 / 16, MaxX: 14.0 / 16, MaxY: 1, MaxZ: 14.0 / 16})
	case BellAttachmentCeiling:
		boxes = append(boxes, BlockBox{MinX: 2.0 / 16, MinY: 0, MinZ: 2.0 / 16, MaxX: 14.0 / 16, MaxY: 4.0 / 16, MaxZ: 14.0 / 16})
	case BellAttachmentSingleWall, BellAttachmentDoubleWall:
		bracket := BlockBox{MinX: 5.0 / 16, MinY: 12.0 / 16, MinZ: 5.0 / 16, MaxX: 11.0 / 16, MaxY: 1, MaxZ: 11.0 / 16}
		switch facing {
		case BellFacingNorth:
			bracket.MinZ, bracket.MaxZ = 0, 4.0/16
		case BellFacingEast:
			bracket.MinX, bracket.MaxX = 12.0/16, 1
		case BellFacingSouth:
			bracket.MinZ, bracket.MaxZ = 12.0/16, 1
		case BellFacingWest:
			bracket.MinX, bracket.MaxX = 0, 4.0/16
		}
		boxes = append(boxes, bracket)
	}
	return boxes, true
}
