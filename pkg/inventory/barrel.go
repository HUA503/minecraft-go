package inventory

// BarrelFacing follows the six direction values stored in Java's barrel
// facing property.
type BarrelFacing int

const (
	BarrelFacingDown BarrelFacing = iota
	BarrelFacingUp
	BarrelFacingNorth
	BarrelFacingSouth
	BarrelFacingWest
	BarrelFacingEast
)

// BarrelBlockState encodes facing and lid state in the project-local runtime
// ID range. ItemBarrel remains the vanilla default state: facing up, closed.
func BarrelBlockState(facing BarrelFacing, open bool, waterlogged ...bool) int32 {
	if facing < BarrelFacingDown || facing > BarrelFacingEast {
		return 0
	}
	index := int(facing) * 2
	if open {
		index++
	}
	state := ItemBarrel + int32(index)
	if index == 2 {
		state = ItemBarrel
	}
	if index < 2 {
		state = ItemBarrel + 1 + int32(index)
	}
	if len(waterlogged) > 0 && waterlogged[0] {
		state += 12
	}
	return state
}

// BarrelWaterloggedStateProperties includes the fluid bit while retaining the
// older three-value decoder for callers that only care about facing and lid.
func BarrelWaterloggedStateProperties(state int32) (BarrelFacing, bool, bool, bool) {
	waterlogged := state >= ItemBarrel+12 && state < ItemBarrel+24
	if waterlogged {
		state -= 12
	}
	facing, open, ok := BarrelStateProperties(state)
	return facing, open, waterlogged, ok
}

// BarrelStateProperties decodes a runtime barrel state.
func BarrelStateProperties(state int32) (BarrelFacing, bool, bool) {
	if state >= ItemBarrel+12 && state < ItemBarrel+24 {
		state -= 12
	}
	for facing := BarrelFacingDown; facing <= BarrelFacingEast; facing++ {
		for _, open := range []bool{false, true} {
			if BarrelBlockState(facing, open) == state {
				return facing, open, true
			}
		}
	}
	return 0, false, false
}

// BarrelPlacementState points a horizontally placed barrel toward the clicked
// face. Top or bottom placement faces the player, matching other directional
// storage blocks.
func BarrelPlacementState(faceX, faceY, faceZ int32, yaw float64) int32 {
	if faceY != 0 {
		if faceX != 0 || faceZ != 0 {
			return 0
		}
		furnaceState, ok := FurnacePlacementState(ItemFurnace, yaw)
		if !ok {
			return 0
		}
		_, facing, _, ok := FurnaceStateProperties(furnaceState)
		if !ok {
			return 0
		}
		barrelFacing := [...]BarrelFacing{
			BarrelFacingNorth, BarrelFacingEast, BarrelFacingSouth, BarrelFacingWest,
		}[facing]
		return BarrelBlockState(barrelFacing, false)
	}
	switch {
	case faceX < 0:
		return BarrelBlockState(BarrelFacingWest, false)
	case faceX > 0:
		return BarrelBlockState(BarrelFacingEast, false)
	case faceZ < 0:
		return BarrelBlockState(BarrelFacingNorth, false)
	case faceZ > 0:
		return BarrelBlockState(BarrelFacingSouth, false)
	default:
		return 0
	}
}
