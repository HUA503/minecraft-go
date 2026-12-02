package inventory

// Fluid block IDs 8-11 are retained for source and level-one legacy states.
// Higher levels use project-local runtime IDs so the exact Java fluid level
// survives chunk palettes without colliding with item or modeled-block IDs.
const (
	WaterFluidStateBase int32 = 55000
	LavaFluidStateBase  int32 = 55016
)

// FluidBlockState maps a vanilla fluid level (0-15) to a local block state.
func FluidBlockState(lava bool, level int) int32 {
	if level < 0 || level > 15 {
		return 0
	}
	if lava {
		if level == 0 {
			return 10
		}
		if level == 1 {
			return 11
		}
		return LavaFluidStateBase + int32(level)
	}
	if level == 0 {
		return 8
	}
	if level == 1 {
		return 9
	}
	return WaterFluidStateBase + int32(level)
}

// FluidStateProperties returns whether a state is lava and its vanilla level.
func FluidStateProperties(state int32) (lava bool, level int, ok bool) {
	switch state {
	case 8:
		return false, 0, true
	case 9:
		return false, 1, true
	case 10:
		return true, 0, true
	case 11:
		return true, 1, true
	}
	if state >= WaterFluidStateBase+2 && state <= WaterFluidStateBase+15 {
		return false, int(state - WaterFluidStateBase), true
	}
	if state >= LavaFluidStateBase+2 && state <= LavaFluidStateBase+15 {
		return true, int(state - LavaFluidStateBase), true
	}
	return false, 0, false
}

func IsWaterBlock(state int32) bool {
	lava, _, ok := FluidStateProperties(state)
	return ok && !lava
}

func IsLavaBlock(state int32) bool {
	lava, _, ok := FluidStateProperties(state)
	return ok && lava
}
