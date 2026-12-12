package inventory

const (
	ItemLightningRod             int32 = 16530
	LightningRodStateBase        int32 = 60100
	LightningRodPoweredTextureID int32 = 60000
)

// LightningRodBlockState encodes the rod's facing, powered, and waterlogged
// state. The item itself is the unpowered, upward-facing, dry placement state.
func LightningRodBlockState(facing int, powered, waterlogged bool) (int32, bool) {
	if facing < 0 || facing > 5 {
		return 0, false
	}
	if facing == 1 && !powered && !waterlogged {
		return ItemLightningRod, true
	}
	state := LightningRodStateBase + int32(facing*4)
	if powered {
		state += 2
	}
	if waterlogged {
		state++
	}
	return state, true
}

func LightningRodStateProperties(state int32) (facing int, powered, waterlogged bool, ok bool) {
	if state == ItemLightningRod {
		return 1, false, false, true
	}
	offset := state - LightningRodStateBase
	if offset < 0 || offset >= 24 {
		return 0, false, false, false
	}
	return int(offset / 4), offset%4 >= 2, offset%2 != 0, true
}

func LightningRodPlacementState(itemID, faceX, faceY, faceZ int32) (int32, bool) {
	if itemID != ItemLightningRod {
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
	return LightningRodBlockState(facing, false, false)
}

// LightningRodModelBoxes approximates the vanilla rod's narrow shaft and
// widened mounting foot. Both components rotate to match the blockstate.
func LightningRodModelBoxes(state int32) ([]BlockBox, bool) {
	facing, _, _, ok := LightningRodStateProperties(state)
	if !ok {
		return nil, false
	}
	const shaftMin, shaftMax = float32(6.0 / 16), float32(10.0 / 16)
	const footMin, footMax = float32(4.0 / 16), float32(12.0 / 16)
	switch facing {
	case 0:
		return []BlockBox{{MinX: shaftMin, MinY: 0, MinZ: shaftMin, MaxX: shaftMax, MaxY: 12.0 / 16, MaxZ: shaftMax}, {MinX: footMin, MinY: 12.0 / 16, MinZ: footMin, MaxX: footMax, MaxY: 1, MaxZ: footMax}}, true
	case 1:
		return []BlockBox{{MinX: shaftMin, MinY: 4.0 / 16, MinZ: shaftMin, MaxX: shaftMax, MaxY: 1, MaxZ: shaftMax}, {MinX: footMin, MinY: 0, MinZ: footMin, MaxX: footMax, MaxY: 4.0 / 16, MaxZ: footMax}}, true
	case 2:
		return []BlockBox{{MinX: shaftMin, MinY: shaftMin, MinZ: 0, MaxX: shaftMax, MaxY: shaftMax, MaxZ: 12.0 / 16}, {MinX: footMin, MinY: footMin, MinZ: 12.0 / 16, MaxX: footMax, MaxY: footMax, MaxZ: 1}}, true
	case 3:
		return []BlockBox{{MinX: shaftMin, MinY: shaftMin, MinZ: 4.0 / 16, MaxX: shaftMax, MaxY: shaftMax, MaxZ: 1}, {MinX: footMin, MinY: footMin, MinZ: 0, MaxX: footMax, MaxY: footMax, MaxZ: 4.0 / 16}}, true
	case 4:
		return []BlockBox{{MinX: 0, MinY: shaftMin, MinZ: shaftMin, MaxX: 12.0 / 16, MaxY: shaftMax, MaxZ: shaftMax}, {MinX: 12.0 / 16, MinY: footMin, MinZ: footMin, MaxX: 1, MaxY: footMax, MaxZ: footMax}}, true
	default:
		return []BlockBox{{MinX: 4.0 / 16, MinY: shaftMin, MinZ: shaftMin, MaxX: 1, MaxY: shaftMax, MaxZ: shaftMax}, {MinX: 0, MinY: footMin, MinZ: footMin, MaxX: 4.0 / 16, MaxY: footMax, MaxZ: footMax}}, true
	}
}
