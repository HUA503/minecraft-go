package inventory

// PointedDripstoneStateBase is a project-local block-state range. The 20
// states encode vertical direction, segment thickness, and waterlogging.
const PointedDripstoneStateBase int32 = 56800

type PointedDripstoneThickness uint8

const (
	DripstoneTip PointedDripstoneThickness = iota
	DripstoneTipMerge
	DripstoneFrustum
	DripstoneMiddle
	DripstoneBase
)

// PointedDripstoneBlockState constructs one of the supported pointed-dripstone
// states. Direction is true for a ceiling-hanging (downward) column.
func PointedDripstoneBlockState(down bool, thickness PointedDripstoneThickness, waterlogged bool) int32 {
	if thickness > DripstoneBase {
		return 0
	}
	direction := int32(0)
	if down {
		direction = 1
	}
	wet := int32(0)
	if waterlogged {
		wet = 1
	}
	return PointedDripstoneStateBase + direction*10 + int32(thickness)*2 + wet
}

func PointedDripstoneStateProperties(state int32) (down bool, thickness PointedDripstoneThickness, waterlogged bool, ok bool) {
	offset := state - PointedDripstoneStateBase
	if offset < 0 || offset >= 20 {
		return false, 0, false, false
	}
	return offset/10 == 1, PointedDripstoneThickness((offset % 10) / 2), offset%2 == 1, true
}

func IsPointedDripstone(state int32) bool {
	_, _, _, ok := PointedDripstoneStateProperties(state)
	return ok
}

func PointedDripstoneSegmentTexture(state int32) string {
	down, thickness, _, ok := PointedDripstoneStateProperties(state)
	if !ok {
		return "pointed_dripstone"
	}
	direction := "up"
	if down {
		direction = "down"
	}
	segment := [...]string{"tip", "tip_merge", "frustum", "middle", "base"}[thickness]
	return "pointed_dripstone_" + direction + "_" + segment
}

func PointedDripstoneModelBox(state int32) (BlockBox, bool) {
	down, thickness, _, ok := PointedDripstoneStateProperties(state)
	if !ok {
		return BlockBox{}, false
	}
	// These are conservative collision/model bounds for each tapered segment.
	// The mesh renderer currently uses box geometry; vanilla's tapered model
	// geometry is tracked separately as a remaining rendering-parity gap.
	width := [...]float32{2, 4, 6, 8, 10}[thickness] / 16
	min, max := (1-width)/2, (1+width)/2
	box := BlockBox{MinX: min, MinY: 0, MinZ: min, MaxX: max, MaxY: 1, MaxZ: max}
	if thickness == DripstoneTip {
		if down {
			box.MinY = 0
			box.MaxY = 12.0 / 16
		} else {
			box.MinY = 4.0 / 16
			box.MaxY = 1
		}
	}
	return box, true
}
