package inventory

const (
	ItemTurtleEgg        int32 = 16602
	TurtleEggStateBase   int32 = 57200
	TurtleEggTextureBase int32 = 57300
)

// TurtleEggBlockState packs Java's eggs (1..4) and hatch (0..2) block
// properties into project-local runtime IDs. The default state keeps the item
// ID so ordinary placement and existing item handling remain simple.
func TurtleEggBlockState(eggs, hatch int) int32 {
	if eggs < 1 || eggs > 4 || hatch < 0 || hatch > 2 {
		return ItemTurtleEgg
	}
	if eggs == 1 && hatch == 0 {
		return ItemTurtleEgg
	}
	return TurtleEggStateBase + int32((eggs-1)*3+hatch)
}

// TurtleEggStateProperties decodes a turtle egg block state.
func TurtleEggStateProperties(state int32) (eggs, hatch int, ok bool) {
	if state == ItemTurtleEgg {
		return 1, 0, true
	}
	offset := state - TurtleEggStateBase
	if offset < 0 || offset >= 12 {
		return 0, 0, false
	}
	return int(offset/3) + 1, int(offset % 3), true
}

func IsTurtleEggBlock(state int32) bool {
	_, _, ok := TurtleEggStateProperties(state)
	return ok
}

// TurtleEggModelBoxes returns a low plate and compact egg outlines. These
// boxes are shared by selection, collision, and the current cuboid mesh path.
func TurtleEggModelBoxes(eggs int) []BlockBox {
	if eggs < 1 || eggs > 4 {
		eggs = 1
	}
	positions := [4][2]int{{6, 6}, {10, 6}, {6, 10}, {10, 10}}
	if eggs == 1 {
		positions[0] = [2]int{7, 7}
	}
	boxes := make([]BlockBox, 0, eggs)
	for i := 0; i < eggs; i++ {
		x, z := positions[i][0], positions[i][1]
		boxes = append(boxes, BlockBox{
			MinX: float32(x) / 16, MinY: 0, MinZ: float32(z) / 16,
			MaxX: float32(x+3) / 16, MaxY: 7.0 / 16, MaxZ: float32(z+3) / 16,
		})
	}
	return boxes
}
