package inventory

import "reflect"

// Hopper uses five vanilla output directions and the redstone-enabled bit.
// This project-local range does not overlap the other encoded block states.
const (
	HopperStateBase int32 = 60200
)

const (
	HopperFacingDown = iota
	HopperFacingNorth
	HopperFacingSouth
	HopperFacingWest
	HopperFacingEast
)

func HopperBlockState(facing int, enabled bool) int32 {
	if facing < HopperFacingDown || facing > HopperFacingEast {
		return 0
	}
	state := HopperStateBase + int32(facing*2)
	if !enabled {
		state++
	}
	return state
}

func HopperStateProperties(state int32) (facing int, enabled bool, ok bool) {
	offset := state - HopperStateBase
	if offset < 0 || offset >= 10 {
		return 0, false, false
	}
	return int(offset / 2), offset%2 == 0, true
}

func IsHopperState(state int32) bool {
	_, _, ok := HopperStateProperties(state)
	return ok
}

// HopperPlacementState points a newly placed hopper along the face normal.
// A top-face click keeps vanilla's default downward output.
func HopperPlacementState(faceX, faceY, faceZ int32) int32 {
	facing := HopperFacingDown
	switch {
	case faceX < 0:
		facing = HopperFacingEast
	case faceX > 0:
		facing = HopperFacingWest
	case faceZ < 0:
		facing = HopperFacingSouth
	case faceZ > 0:
		facing = HopperFacingNorth
	}
	return HopperBlockState(facing, true)
}

func hopperFacingName(facing int) string {
	return [...]string{"down", "north", "south", "west", "east"}[facing]
}

func parseHopperFacing(value string) (int, bool) {
	for facing := HopperFacingDown; facing <= HopperFacingEast; facing++ {
		if value == hopperFacingName(facing) {
			return facing, true
		}
	}
	return 0, false
}

// HopperModelBoxes approximate the visible basin, throat, and output spout.
// The shape is used for both rendering and player collision.
func HopperModelBoxes(facing int) []BlockBox {
	const wall = float32(2.0 / 16)
	// Hollow the basin collision by using four rim walls and a thin floor.
	boxes := []BlockBox{
		{MinX: wall, MinY: 10.0 / 16, MinZ: wall, MaxX: 1 - wall, MaxY: 11.0 / 16, MaxZ: 1 - wall},
		{MinX: 0, MinY: 11.0 / 16, MinZ: 0, MaxX: wall, MaxY: 1, MaxZ: 1},
		{MinX: 1 - wall, MinY: 11.0 / 16, MinZ: 0, MaxX: 1, MaxY: 1, MaxZ: 1},
		{MinX: wall, MinY: 11.0 / 16, MinZ: 0, MaxX: 1 - wall, MaxY: 1, MaxZ: wall},
		{MinX: wall, MinY: 11.0 / 16, MinZ: 1 - wall, MaxX: 1 - wall, MaxY: 1, MaxZ: 1},
		{MinX: 6.0 / 16, MinY: 0, MinZ: 6.0 / 16, MaxX: 10.0 / 16, MaxY: 10.0 / 16, MaxZ: 10.0 / 16},
	}
	const spout = float32(6.0 / 16)
	switch facing {
	case HopperFacingNorth:
		boxes = append(boxes, BlockBox{MinX: 6.0 / 16, MinY: 2.0 / 16, MinZ: 0, MaxX: 10.0 / 16, MaxY: 6.0 / 16, MaxZ: spout})
	case HopperFacingSouth:
		boxes = append(boxes, BlockBox{MinX: 6.0 / 16, MinY: 2.0 / 16, MinZ: 1 - spout, MaxX: 10.0 / 16, MaxY: 6.0 / 16, MaxZ: 1})
	case HopperFacingWest:
		boxes = append(boxes, BlockBox{MinX: 0, MinY: 2.0 / 16, MinZ: 6.0 / 16, MaxX: spout, MaxY: 6.0 / 16, MaxZ: 10.0 / 16})
	case HopperFacingEast:
		boxes = append(boxes, BlockBox{MinX: 1 - spout, MinY: 2.0 / 16, MinZ: 6.0 / 16, MaxX: 1, MaxY: 6.0 / 16, MaxZ: 10.0 / 16})
	}
	return boxes
}

// HopperBlockEntity contains the five vanilla hopper slots and transfer delay.
type HopperBlockEntity struct {
	Slots            [5]ItemStack
	TransferCooldown int
}

func NewHopperBlockEntity() *HopperBlockEntity { return &HopperBlockEntity{} }

// InsertOne merges one item into a compatible slot, or places it in an empty slot.
func (h *HopperBlockEntity) InsertOne(stack ItemStack) bool {
	if h == nil || stack.IsEmpty() || stack.Damage < 0 {
		return false
	}
	if IsBundleItem(stack.ItemID) {
		if !ValidateBundleContents(stack.ItemID, stack.Count, stack.BundleContents, stack.BundleContentCount) {
			return false
		}
		for i := range h.Slots {
			if h.Slots[i].IsEmpty() {
				h.Slots[i] = stack
				return true
			}
		}
		return false
	}
	if stack.BundleContentCount != 0 || stack.BundleContents != ([BundleCapacity]BundleContentStack{}) {
		return false
	}
	maxStack := GetMaxStackSize(stack.ItemID)
	for i := range h.Slots {
		slot := &h.Slots[i]
		if slot.ItemID == stack.ItemID && slot.Damage == stack.Damage && reflect.DeepEqual(slot.Components, stack.Components) && slot.Count > 0 && slot.Count < maxStack {
			slot.Count++
			return true
		}
	}
	for i := range h.Slots {
		if h.Slots[i].IsEmpty() {
			h.Slots[i] = stack
			h.Slots[i].Count = 1
			return true
		}
	}
	return false
}

// QuickMoveToHopper transfers as much of stack as the hopper can accept and
// leaves any remainder in stack. Valid bundles are moved as single items.
func (h *HopperBlockEntity) QuickMoveToHopper(stack *ItemStack) int {
	if h == nil || stack == nil || stack.IsEmpty() || stack.Count < 0 {
		return 0
	}
	initial := stack.Count
	for stack.Count > 0 && h.InsertOne(*stack) {
		stack.Count--
	}
	if stack.Count == 0 {
		*stack = ItemStack{}
	}
	return initial - stack.Count
}

// QuickMoveToPlayer transfers a hopper slot into the player's inventory and
// preserves the uninserted remainder in the hopper when the inventory is full.
func (h *HopperBlockEntity) QuickMoveToPlayer(slot int, inv *PlayerInventory) int {
	if h == nil || inv == nil || slot < 0 || slot >= len(h.Slots) || h.Slots[slot].IsEmpty() {
		return 0
	}
	stack := h.Slots[slot]
	remaining := inv.AddItemStack(stack)
	moved := stack.Count - remaining
	if remaining == 0 {
		h.Slots[slot] = ItemStack{}
	} else {
		h.Slots[slot].Count = remaining
	}
	return moved
}

// TakeOne extracts one item from a hopper slot and returns an empty stack for invalid/empty slots.
func (h *HopperBlockEntity) TakeOne(slot int) ItemStack {
	if h == nil || slot < 0 || slot >= len(h.Slots) || h.Slots[slot].IsEmpty() {
		return ItemStack{}
	}
	item := h.Slots[slot]
	item.Count = 1
	h.Slots[slot].Count--
	if h.Slots[slot].Count == 0 {
		h.Slots[slot] = ItemStack{}
	}
	return item
}
