package inventory

import "strconv"

const (
	ItemRepeater               int32 = 356
	RedstoneRepeaterStateBase  int32 = 73_000
	RedstoneRepeaterTextureOff int32 = 74_100
	RedstoneRepeaterTextureOn  int32 = 74_101
)

// RepeaterBlockState encodes facing (north, east, south, west), delay (1..4),
// lock state, and output power state.
func RepeaterBlockState(facing, delay int, locked, powered bool) int32 {
	if facing < 0 || facing > 3 || delay < 1 || delay > 4 {
		return 0
	}
	state := RedstoneRepeaterStateBase + int32((((facing*4+(delay-1))*2+boolInt(locked))*2)+boolInt(powered))
	return state
}

func RepeaterStateProperties(state int32) (facing, delay int, locked, powered, ok bool) {
	offset := state - RedstoneRepeaterStateBase
	if offset < 0 || offset >= 64 {
		return 0, 0, false, false, false
	}
	powered = offset%2 != 0
	offset /= 2
	locked = offset%2 != 0
	offset /= 2
	delay = int(offset%4) + 1
	facing = int(offset / 4)
	return facing, delay, locked, powered, true
}

func IsRepeaterBlock(state int32) bool {
	if state == ItemRepeater {
		return true
	}
	_, _, _, _, ok := RepeaterStateProperties(state)
	return ok
}

func RepeaterPlacementState(yaw float64) int32 {
	return RepeaterBlockState(circuitOutputFacing(yaw), 1, false, false)
}

func RepeaterSupportOffset(state int32) (x, y, z int32, ok bool) {
	if _, _, _, _, ok = RepeaterStateProperties(state); !ok {
		return 0, 0, 0, false
	}
	return 0, -1, 0, true
}

func RepeaterModelBoxes(state int32) ([]BlockBox, bool) {
	facing, delay, _, _, ok := RepeaterStateProperties(state)
	if !ok && state == ItemRepeater {
		facing, delay, ok = 0, 1, true
	}
	if !ok {
		return nil, false
	}
	boxes := []BlockBox{{MinX: 0, MinY: 0, MinZ: 0, MaxX: 1, MaxY: .125, MaxZ: 1}}
	positions := [4]float32{.25, .375, .5, .625}
	for index, along := range [...]float32{.3, positions[delay-1]} {
		box := BlockBox{MinX: .375, MinY: .125, MinZ: along - .0625, MaxX: .625, MaxY: .375, MaxZ: along + .0625}
		if facing%2 == 1 {
			box.MinX, box.MaxX = along-.0625, along+.0625
			box.MinZ, box.MaxZ = .375, .625
		}
		if index == 0 {
			box.MinY, box.MaxY = .125, .25
		}
		boxes = append(boxes, box)
	}
	return boxes, true
}

func RepeaterStateNBT(state int32) (map[string]string, bool) {
	facing, delay, locked, powered, ok := RepeaterStateProperties(state)
	if !ok {
		return nil, false
	}
	return map[string]string{
		"facing": [...]string{"north", "east", "south", "west"}[facing],
		"delay":  strconv.Itoa(delay), "locked": strconv.FormatBool(locked), "powered": strconv.FormatBool(powered),
	}, true
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
