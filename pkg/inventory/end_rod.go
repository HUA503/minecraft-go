package inventory

const EndRodStateBase int32 = 56300

// EndRodBlockState stores the direction the rod points. Facing values follow
// the Java direction order: down, up, north, south, west, east.
func EndRodBlockState(facing int) (int32, bool) {
	if facing < 0 || facing > 5 {
		return 0, false
	}
	if facing == 1 {
		return ItemEndRod, true
	}
	return EndRodStateBase + int32(facing), true
}

func EndRodStateProperties(state int32) (facing int, ok bool) {
	if state == ItemEndRod {
		return 1, true
	}
	if state < EndRodStateBase || state > EndRodStateBase+5 {
		return 0, false
	}
	return int(state - EndRodStateBase), true
}

func EndRodPlacementState(itemID, faceX, faceY, faceZ int32) (int32, bool) {
	if itemID != ItemEndRod {
		return 0, false
	}
	facing := 1
	switch {
	case faceY < 0:
		facing = 0
	case faceY > 0:
		facing = 1
	case faceZ < 0:
		facing = 2
	case faceZ > 0:
		facing = 3
	case faceX < 0:
		facing = 4
	case faceX > 0:
		facing = 5
	default:
		return 0, false
	}
	return EndRodBlockState(facing)
}

// EndRodModelBoxes gives the shaft and wider cap separate selectable boxes.
func EndRodModelBoxes(state int32) ([]BlockBox, bool) {
	facing, ok := EndRodStateProperties(state)
	if !ok {
		return nil, false
	}
	const narrowMin, narrowMax = float32(6.0 / 16), float32(10.0 / 16)
	const capMin, capMax = float32(5.0 / 16), float32(11.0 / 16)
	switch facing {
	case 0:
		return []BlockBox{{MinX: narrowMin, MinY: 4.0 / 16, MinZ: narrowMin, MaxX: narrowMax, MaxY: 1, MaxZ: narrowMax}, {MinX: capMin, MinY: 0, MinZ: capMin, MaxX: capMax, MaxY: 4.0 / 16, MaxZ: capMax}}, true
	case 1:
		return []BlockBox{{MinX: narrowMin, MinY: 0, MinZ: narrowMin, MaxX: narrowMax, MaxY: 12.0 / 16, MaxZ: narrowMax}, {MinX: capMin, MinY: 12.0 / 16, MinZ: capMin, MaxX: capMax, MaxY: 1, MaxZ: capMax}}, true
	case 2:
		return []BlockBox{{MinX: narrowMin, MinY: narrowMin, MinZ: 4.0 / 16, MaxX: narrowMax, MaxY: narrowMax, MaxZ: 1}, {MinX: capMin, MinY: capMin, MinZ: 0, MaxX: capMax, MaxY: capMax, MaxZ: 4.0 / 16}}, true
	case 3:
		return []BlockBox{{MinX: narrowMin, MinY: narrowMin, MinZ: 0, MaxX: narrowMax, MaxY: narrowMax, MaxZ: 12.0 / 16}, {MinX: capMin, MinY: capMin, MinZ: 12.0 / 16, MaxX: capMax, MaxY: capMax, MaxZ: 1}}, true
	case 4:
		return []BlockBox{{MinX: 4.0 / 16, MinY: narrowMin, MinZ: narrowMin, MaxX: 1, MaxY: narrowMax, MaxZ: narrowMax}, {MinX: 0, MinY: capMin, MinZ: capMin, MaxX: 4.0 / 16, MaxY: capMax, MaxZ: capMax}}, true
	default:
		return []BlockBox{{MinX: 0, MinY: narrowMin, MinZ: narrowMin, MaxX: 12.0 / 16, MaxY: narrowMax, MaxZ: narrowMax}, {MinX: 12.0 / 16, MinY: capMin, MinZ: capMin, MaxX: 1, MaxY: capMax, MaxZ: capMax}}, true
	}
}
