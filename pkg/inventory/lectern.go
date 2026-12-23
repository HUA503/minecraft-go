package inventory

import "math"

const LecternStateBase int32 = 67700

const (
	LecternFacingNorth = iota
	LecternFacingEast
	LecternFacingSouth
	LecternFacingWest
)

func LecternBlockState(facing int) int32 {
	if facing < LecternFacingNorth || facing > LecternFacingWest {
		return 0
	}
	return LecternStateBase + int32(facing)
}

func LecternStateProperties(state int32) (int, bool) {
	offset := state - LecternStateBase
	if offset < 0 || offset > LecternFacingWest {
		return 0, false
	}
	return int(offset), true
}

// IsLecternBlock reports either the lectern item ID or one of its placed states.
func IsLecternBlock(state int32) bool {
	if state == ItemLectern {
		return true
	}
	_, ok := LecternStateProperties(state)
	return ok
}

// LecternPlacementState makes the lectern front face toward the placer.
func LecternPlacementState(yaw float64) int32 {
	angle := math.Mod(yaw, 360)
	if angle < 0 {
		angle += 360
	}
	quarter := int(math.Floor((angle+45)/90)) % 4
	return LecternBlockState((4 - quarter) % 4)
}
