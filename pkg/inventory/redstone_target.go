package inventory

import "strconv"

const (
	ItemTarget                int32 = 416
	RedstoneTargetStateBase   int32 = 76_000
	RedstoneTargetTextureTop  int32 = 76_100
	RedstoneTargetTextureSide int32 = 76_101
)

// TargetBlockState stores the comparator-style signal strength produced by a
// target block that has been struck by a projectile.
func TargetBlockState(power int) int32 {
	if power < 0 || power > 15 {
		return 0
	}
	return RedstoneTargetStateBase + int32(power)
}

func TargetStatePower(state int32) (int, bool) {
	power := state - RedstoneTargetStateBase
	if power < 0 || power > 15 {
		return 0, false
	}
	return int(power), true
}

func IsTargetBlock(state int32) bool {
	if state == ItemTarget {
		return true
	}
	_, ok := TargetStatePower(state)
	return ok
}

func TargetBlockStateNBT(state int32) (map[string]string, bool) {
	if state == ItemTarget {
		return map[string]string{"power": "0"}, true
	}
	power, ok := TargetStatePower(state)
	if !ok {
		return nil, false
	}
	return map[string]string{"power": strconv.Itoa(power)}, true
}
