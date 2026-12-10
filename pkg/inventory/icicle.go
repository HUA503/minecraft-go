package inventory

// IcicleStateBase reserves twenty project-local states for the two vertical
// directions, five segment thicknesses, and the attached model variant.
const (
	IcicleStateBase int32 = 57700
	ItemIcicle      int32 = 16609
)

// IcicleBlockState constructs a vertical icicle segment. down is true for a
// ceiling-hanging segment; attached marks the segment rooted at solid support.
func IcicleBlockState(down bool, thickness PointedDripstoneThickness, attached bool) int32 {
	if thickness > DripstoneBase {
		return 0
	}
	direction := int32(0)
	if down {
		direction = 1
	}
	rooted := int32(0)
	if attached {
		rooted = 1
	}
	return IcicleStateBase + direction*10 + int32(thickness)*2 + rooted
}

func IcicleStateProperties(state int32) (down bool, thickness PointedDripstoneThickness, attached bool, ok bool) {
	offset := state - IcicleStateBase
	if offset < 0 || offset >= 20 {
		return false, 0, false, false
	}
	return offset/10 == 1, PointedDripstoneThickness((offset % 10) / 2), offset%2 == 1, true
}

func IsIcicle(state int32) bool {
	_, _, _, ok := IcicleStateProperties(state)
	return ok
}

func IcicleSegmentTexture(state int32) string {
	_, thickness, _, ok := IcicleStateProperties(state)
	if !ok {
		return "icicle"
	}
	segment := [...]string{"tip", "tip_merge", "frustum", "middle", "base"}[thickness]
	return "icicle_" + segment
}

func IcicleModelBox(state int32) (BlockBox, bool) {
	_, thickness, _, ok := IcicleStateProperties(state)
	if !ok {
		return BlockBox{}, false
	}
	width := [...]float32{6, 3, 8, 6, 10}[thickness] / 16
	min, max := (1-width)/2, (1+width)/2
	return BlockBox{MinX: min, MinY: 0, MinZ: min, MaxX: max, MaxY: 1, MaxZ: max}, true
}
