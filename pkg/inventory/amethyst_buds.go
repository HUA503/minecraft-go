package inventory

// AmethystBudStateBase reserves 48 local states: four bud sizes, six facings,
// and the waterlogged property. These IDs are project-local, not Mojang IDs.
const AmethystBudStateBase int32 = 57100

const (
	ItemSmallAmethystBud  int32 = 16541
	ItemMediumAmethystBud int32 = 16542
	ItemLargeAmethystBud  int32 = 16543
	ItemAmethystCluster   int32 = 16544
)

type AmethystBudFacing uint8

const (
	AmethystBudDown AmethystBudFacing = iota
	AmethystBudUp
	AmethystBudNorth
	AmethystBudSouth
	AmethystBudWest
	AmethystBudEast
)

var amethystBudItems = [...]int32{
	ItemSmallAmethystBud, ItemMediumAmethystBud, ItemLargeAmethystBud, ItemAmethystCluster,
}

func IsAmethystBudItem(itemID int32) bool {
	for _, candidate := range amethystBudItems {
		if itemID == candidate {
			return true
		}
	}
	return false
}

func AmethystBudBlockState(itemID int32, facing AmethystBudFacing, waterlogged bool) int32 {
	if facing > AmethystBudEast {
		return 0
	}
	for size, candidate := range amethystBudItems {
		if candidate == itemID {
			wet := int32(0)
			if waterlogged {
				wet = 1
			}
			return AmethystBudStateBase + int32(size*12) + int32(facing)*2 + wet
		}
	}
	return 0
}

func AmethystBudStateProperties(state int32) (itemID int32, facing AmethystBudFacing, waterlogged bool, ok bool) {
	offset := state - AmethystBudStateBase
	if offset < 0 || offset >= int32(len(amethystBudItems)*12) {
		return 0, 0, false, false
	}
	size := offset / 12
	properties := offset % 12
	return amethystBudItems[size], AmethystBudFacing(properties / 2), properties%2 == 1, true
}

func AmethystBudPlacementState(itemID int32, faceX, faceY, faceZ int32, waterlogged bool) (int32, bool) {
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
	state := AmethystBudBlockState(itemID, facing, waterlogged)
	return state, state != 0
}

func AmethystBudModelBox(state int32) (BlockBox, bool) {
	itemID, facing, _, ok := AmethystBudStateProperties(state)
	if !ok {
		return BlockBox{}, false
	}
	size := 0
	for index, candidate := range amethystBudItems {
		if candidate == itemID {
			size = index
			break
		}
	}
	width := [...]float32{4, 5, 7, 9}[size] / 16
	depth := [...]float32{4, 5, 6, 7}[size] / 16
	min, max := (1-width)/2, (1+width)/2
	box := BlockBox{MinX: min, MinZ: min, MaxX: max, MaxZ: max}
	switch facing {
	case AmethystBudDown:
		box.MinY, box.MaxY = 1-depth, 1
	case AmethystBudUp:
		box.MinY, box.MaxY = 0, depth
	case AmethystBudNorth:
		box.MinY, box.MaxY = min, max
		box.MinZ, box.MaxZ = 1-depth, 1
	case AmethystBudSouth:
		box.MinY, box.MaxY = min, max
		box.MinZ, box.MaxZ = 0, depth
	case AmethystBudWest:
		box.MinY, box.MaxY = min, max
		box.MinX, box.MaxX = 1-depth, 1
	case AmethystBudEast:
		box.MinY, box.MaxY = min, max
		box.MinX, box.MaxX = 0, depth
	}
	return box, true
}
