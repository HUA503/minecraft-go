package inventory

// IceCrystalStateBase reserves six local states, one for each mounting face.
// These IDs are project-local and are not Java global block-state IDs.
const (
	ItemIceCrystal      int32 = 16608
	IceCrystalStateBase int32 = 57600
)

func IceCrystalBlockState(facing AmethystBudFacing) int32 {
	if facing > AmethystBudEast {
		return 0
	}
	return IceCrystalStateBase + int32(facing)
}

func IceCrystalStateProperties(state int32) (AmethystBudFacing, bool) {
	offset := state - IceCrystalStateBase
	if offset < 0 || offset > int32(AmethystBudEast) {
		return 0, false
	}
	return AmethystBudFacing(offset), true
}

func IceCrystalPlacementState(faceX, faceY, faceZ int32) (int32, bool) {
	var facing AmethystBudFacing
	switch {
	case faceX == 0 && faceY == -1 && faceZ == 0:
		facing = AmethystBudDown
	case faceX == 0 && faceY == 1 && faceZ == 0:
		facing = AmethystBudUp
	case faceX == 0 && faceY == 0 && faceZ == -1:
		facing = AmethystBudNorth
	case faceX == 0 && faceY == 0 && faceZ == 1:
		facing = AmethystBudSouth
	case faceX == -1 && faceY == 0 && faceZ == 0:
		facing = AmethystBudWest
	case faceX == 1 && faceY == 0 && faceZ == 0:
		facing = AmethystBudEast
	default:
		return 0, false
	}
	return IceCrystalBlockState(facing), true
}

func IceCrystalModelBox(state int32) (BlockBox, bool) {
	if _, ok := IceCrystalStateProperties(state); !ok {
		return BlockBox{}, false
	}
	// The vanilla model is a pair of crossed, cutout planes. This centered box
	// provides a compact interaction/collision bound for the rendered planes.
	return BlockBox{MinX: .125, MinY: .125, MinZ: .125, MaxX: .875, MaxY: .875, MaxZ: .875}, true
}
