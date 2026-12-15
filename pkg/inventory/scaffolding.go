package inventory

import "strconv"

const (
	ItemScaffolding       int32 = 17500
	ScaffoldingStateBase  int32 = 61100
	ScaffoldingStateCount       = 32
)

// ScaffoldingState packs the vanilla distance, bottom and waterlogged
// properties into a project-local runtime state.
func ScaffoldingState(distance int, bottom, waterlogged bool) int32 {
	if distance < 0 || distance > 7 {
		return 0
	}
	offset := distance * 4
	if bottom {
		offset += 2
	}
	if waterlogged {
		offset++
	}
	return ScaffoldingStateBase + int32(offset)
}

func ScaffoldingStateProperties(state int32) (distance int, bottom, waterlogged, ok bool) {
	if state < ScaffoldingStateBase || state >= ScaffoldingStateBase+ScaffoldingStateCount {
		return 0, false, false, false
	}
	offset := int(state - ScaffoldingStateBase)
	return offset / 4, offset&2 != 0, offset&1 != 0, true
}

func IsScaffolding(state int32) bool {
	_, _, _, ok := ScaffoldingStateProperties(state)
	return state == ItemScaffolding || ok
}

func ScaffoldingStateNBT(state int32) (map[string]string, bool) {
	distance, bottom, waterlogged, ok := ScaffoldingStateProperties(state)
	if !ok {
		return nil, false
	}
	return map[string]string{
		"distance":    strconv.Itoa(distance),
		"bottom":      strconv.FormatBool(bottom),
		"waterlogged": strconv.FormatBool(waterlogged),
	}, true
}

// ScaffoldingCollisionBoxes models the walkable deck. The open frame is
// rendered separately so players can move through its sides as in vanilla.
func ScaffoldingCollisionBoxes() []BlockBox {
	return []BlockBox{{MinY: 14.0 / 16, MaxX: 1, MaxY: 1, MaxZ: 1}}
}

// ScaffoldingModelBoxes returns the open wooden frame used by the section mesh.
func ScaffoldingModelBoxes() []BlockBox {
	const w = float32(2.0 / 16)
	boxes := []BlockBox{
		{MaxX: w, MaxY: 1, MaxZ: w},
		{MinX: 1 - w, MaxX: 1, MaxY: 1, MaxZ: w},
		{MaxX: w, MaxY: 1, MinZ: 1 - w, MaxZ: 1},
		{MinX: 1 - w, MaxX: 1, MaxY: 1, MinZ: 1 - w, MaxZ: 1},
		{MinY: 0.5 - w/2, MaxX: 1, MaxY: 0.5 + w/2, MaxZ: w},
		{MinY: 0.5 - w/2, MaxX: 1, MaxY: 0.5 + w/2, MinZ: 1 - w, MaxZ: 1},
		{MinX: 0, MinY: 0.5 - w/2, MinZ: 0, MaxX: w, MaxY: 0.5 + w/2, MaxZ: 1},
		{MinX: 1 - w, MinY: 0.5 - w/2, MinZ: 0, MaxX: 1, MaxY: 0.5 + w/2, MaxZ: 1},
		{MinY: 14.0 / 16, MaxX: 1, MaxY: 1, MaxZ: 1},
	}
	return boxes
}
