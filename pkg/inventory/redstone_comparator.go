package inventory

import (
	"math"
	"strconv"
)

const (
	ItemComparator               int32 = 404
	RedstoneComparatorStateBase  int32 = 78_000
	RedstoneComparatorTextureOff int32 = 78_300
	RedstoneComparatorTextureOn  int32 = 78_301
)

// ComparatorBlockState stores facing, compare/subtract mode, powered state,
// and the 0..15 analog output level.
func ComparatorBlockState(facing int, subtract, powered bool, output int) int32 {
	if facing < 0 || facing > 3 || output < 0 || output > 15 {
		return 0
	}
	offset := (((facing*2+boolInt(subtract))*2+boolInt(powered))*16 + output)
	return RedstoneComparatorStateBase + int32(offset)
}

func ComparatorStateProperties(state int32) (facing int, subtract, powered bool, output int, ok bool) {
	offset := state - RedstoneComparatorStateBase
	if offset < 0 || offset >= 4*2*2*16 {
		return 0, false, false, 0, false
	}
	output = int(offset % 16)
	offset /= 16
	powered = offset%2 != 0
	offset /= 2
	subtract = offset%2 != 0
	facing = int(offset / 2)
	return facing, subtract, powered, output, true
}

func IsComparatorBlock(state int32) bool {
	if state == ItemComparator {
		return true
	}
	_, _, _, _, ok := ComparatorStateProperties(state)
	return ok
}

func ComparatorPlacementState(yaw float64) int32 {
	return ComparatorBlockState(circuitOutputFacing(yaw), false, false, 0)
}

// The camera looks along +Z at yaw 0 and +X at yaw 90. Circuit states
// use the outgoing direction as the index into north, east, south, west.
func circuitOutputFacing(yaw float64) int {
	return (2 - int(math.Floor(math.Mod(yaw, 360)/90+.5))) & 3
}

func ComparatorStateNBT(state int32) (map[string]string, bool) {
	facing, subtract, powered, _, ok := ComparatorStateProperties(state)
	if !ok && state == ItemComparator {
		facing, ok = 0, true
	}
	if !ok {
		return nil, false
	}
	return map[string]string{
		"facing":  [...]string{"north", "east", "south", "west"}[facing],
		"mode":    [...]string{"compare", "subtract"}[boolInt(subtract)],
		"powered": strconv.FormatBool(powered),
	}, true
}

func ComparatorModelBoxes(state int32) ([]BlockBox, bool) {
	facing, subtract, _, _, ok := ComparatorStateProperties(state)
	if !ok && state == ItemComparator {
		facing, ok = 0, true
	}
	if !ok {
		return nil, false
	}
	frontHeight := float32(.1875)
	if subtract {
		frontHeight = .3125
	}
	boxes := []BlockBox{
		{MaxX: 1, MaxY: .125, MaxZ: 1},
		{MinX: .25, MinY: .125, MinZ: .625, MaxX: .375, MaxY: .375, MaxZ: .75},
		{MinX: .625, MinY: .125, MinZ: .625, MaxX: .75, MaxY: .375, MaxZ: .75},
		{MinX: .4375, MinY: .125, MinZ: .1875, MaxX: .5625, MaxY: frontHeight, MaxZ: .3125},
	}
	for i := 1; i < len(boxes); i++ {
		b := &boxes[i]
		for turn := 0; turn < facing; turn++ {
			b.MinX, b.MinZ, b.MaxX, b.MaxZ = 1-b.MaxZ, b.MinX, 1-b.MinZ, b.MaxX
		}
	}
	return boxes, true
}
