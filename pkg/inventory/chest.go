package inventory

import "reflect"

// ChestBlockEntity stores container slots. Ordinary chests use all 27 slots;
// chiseled bookshelves use the first six, one book per slot.
// Double-chest pairing is handled by the simulation/container layer.
type ChestBlockEntity struct {
	Slots              [27]ItemStack
	LastInteractedSlot int
	LecternPage        int32
}

func NewChestBlockEntity() *ChestBlockEntity {
	return &ChestBlockEntity{LastInteractedSlot: -1}
}

// InsertOne inserts one valid item into a compatible stack or the first empty slot.
func (c *ChestBlockEntity) InsertOne(stack ItemStack) bool {
	if c == nil || stack.IsEmpty() || stack.Count <= 0 || stack.Damage < 0 || stack.Damage > 32767 {
		return false
	}
	maxStack := GetMaxStackSize(stack.ItemID)
	if stack.ItemID <= ItemAir || maxStack <= 0 {
		return false
	}
	if IsBundleItem(stack.ItemID) {
		if stack.Count != 1 || !ValidateBundleContents(stack.ItemID, stack.Count, stack.BundleContents, stack.BundleContentCount) {
			return false
		}
	} else if stack.BundleContentCount != 0 || stack.BundleContents != ([BundleCapacity]BundleContentStack{}) {
		return false
	}
	for i := range c.Slots {
		slot := &c.Slots[i]
		if slot.ItemID == stack.ItemID && slot.Damage == stack.Damage && reflect.DeepEqual(slot.Components, stack.Components) &&
			slot.Count > 0 && slot.Count < maxStack {
			slot.Count++
			return true
		}
	}
	for i := range c.Slots {
		if c.Slots[i].IsEmpty() {
			c.Slots[i] = stack
			c.Slots[i].Count = 1
			return true
		}
	}
	return false
}

// QuickMoveToChest moves as much of stack as the chest can accept.
func (c *ChestBlockEntity) QuickMoveToChest(stack *ItemStack) int {
	if c == nil || stack == nil || stack.IsEmpty() || stack.Count <= 0 {
		return 0
	}
	initial := stack.Count
	for stack.Count > 0 && c.InsertOne(*stack) {
		stack.Count--
	}
	if stack.Count == 0 {
		*stack = ItemStack{}
	}
	return initial - stack.Count
}

// QuickMoveToPlayer transfers one chest slot while retaining any overflow.
func (c *ChestBlockEntity) QuickMoveToPlayer(slot int, inv *PlayerInventory) int {
	if c == nil || inv == nil || slot < 0 || slot >= len(c.Slots) || c.Slots[slot].IsEmpty() {
		return 0
	}
	stack := c.Slots[slot]
	remaining := inv.AddItemStack(stack)
	moved := stack.Count - remaining
	if remaining == 0 {
		c.Slots[slot] = ItemStack{}
	} else {
		c.Slots[slot].Count = remaining
	}
	return moved
}

// TakeOne removes and returns one item from a chest slot.
func (c *ChestBlockEntity) TakeOne(slot int) ItemStack {
	if c == nil || slot < 0 || slot >= len(c.Slots) || c.Slots[slot].IsEmpty() {
		return ItemStack{}
	}
	item := c.Slots[slot]
	item.Count = 1
	c.Slots[slot].Count--
	if c.Slots[slot].Count == 0 {
		c.Slots[slot] = ItemStack{}
	}
	return item
}
