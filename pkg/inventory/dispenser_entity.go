package inventory

// DispenserBlockEntity stores the nine item slots owned by one dispenser.
// Orientation and trigger state live in the block state; this value only
// contains inventory data.
type DispenserBlockEntity struct {
	Slots [9]ItemStack
}

// NewDispenserBlockEntity returns an empty dispenser inventory.
func NewDispenserBlockEntity() *DispenserBlockEntity {
	return &DispenserBlockEntity{}
}

// Snapshot returns a detached value copy, including nested item components.
func (d *DispenserBlockEntity) Snapshot() DispenserBlockEntity {
	if d == nil {
		return DispenserBlockEntity{}
	}
	copy := *d
	for index := range copy.Slots {
		copy.Slots[index] = cloneDispenserItemStack(copy.Slots[index])
	}
	return copy
}

// SetSlot replaces one slot. Empty slots must use the canonical zero stack;
// non-empty stacks are validated and detached from the caller.
func (d *DispenserBlockEntity) SetSlot(slot int, stack ItemStack) bool {
	if d == nil || slot < 0 || slot >= len(d.Slots) {
		return false
	}
	if stack.IsEmpty() {
		if stack != (ItemStack{}) {
			return false
		}
		d.Slots[slot] = ItemStack{}
		return true
	}
	if !validDispenserStack(stack) {
		return false
	}
	d.Slots[slot] = cloneDispenserItemStack(stack)
	return true
}

// TakeOne removes and returns one item from a slot. Invalid or empty slots
// return an empty stack.
func (d *DispenserBlockEntity) TakeOne(slot int) ItemStack {
	if d == nil || slot < 0 || slot >= len(d.Slots) || d.Slots[slot].IsEmpty() {
		return ItemStack{}
	}
	item := cloneDispenserItemStack(d.Slots[slot])
	item.Count = 1
	d.Slots[slot].Count--
	if d.Slots[slot].Count == 0 {
		d.Slots[slot] = ItemStack{}
	}
	return item
}

// insertOne moves one item into a compatible stack or the first empty slot.
func (d *DispenserBlockEntity) insertOne(stack ItemStack) bool {
	if d == nil || !validDispenserStack(stack) {
		return false
	}
	if IsBundleItem(stack.ItemID) {
		for index := range d.Slots {
			if d.Slots[index].IsEmpty() {
				d.Slots[index] = cloneDispenserItemStack(stack)
				d.Slots[index].Count = 1
				return true
			}
		}
		return false
	}
	maxStack := GetMaxStackSize(stack.ItemID)
	for index := range d.Slots {
		slot := &d.Slots[index]
		if slot.ItemID == stack.ItemID && slot.Damage == stack.Damage && equalItemComponents(slot.Components, stack.Components) && slot.Count > 0 && slot.Count < maxStack {
			slot.Count++
			return true
		}
	}
	for index := range d.Slots {
		if d.Slots[index].IsEmpty() {
			d.Slots[index] = cloneDispenserItemStack(stack)
			d.Slots[index].Count = 1
			return true
		}
	}
	return false
}

// QuickMoveFrom inserts as much of stack as fits, updates stack to its
// remaining contents, and returns the number of moved items.
func (d *DispenserBlockEntity) QuickMoveFrom(stack *ItemStack) int {
	if d == nil || stack == nil || !validDispenserStack(*stack) {
		return 0
	}
	initial := stack.Count
	for stack.Count > 0 && d.insertOne(*stack) {
		stack.Count--
	}
	if stack.Count == 0 {
		*stack = ItemStack{}
	}
	return initial - stack.Count
}

// QuickMoveToPlayer transfers as much of one dispenser slot as the player
// inventory can accept and retains any remainder in the dispenser.
func (d *DispenserBlockEntity) QuickMoveToPlayer(slot int, inv *PlayerInventory) int {
	if d == nil || inv == nil || slot < 0 || slot >= len(d.Slots) || !validDispenserStack(d.Slots[slot]) {
		return 0
	}
	stack := cloneDispenserItemStack(d.Slots[slot])
	remaining := inv.AddItemStack(stack)
	moved := stack.Count - remaining
	if remaining == 0 {
		d.Slots[slot] = ItemStack{}
	} else {
		d.Slots[slot].Count = remaining
	}
	return moved
}

func validDispenserStack(stack ItemStack) bool {
	if stack.IsEmpty() || stack.ItemID <= ItemAir || stack.Count <= 0 || stack.Count > GetMaxStackSize(stack.ItemID) || stack.Damage < 0 || stack.Damage > 32767 {
		return false
	}
	if IsBundleItem(stack.ItemID) {
		return stack.Count == 1 && ValidateBundleContents(stack.ItemID, stack.Count, stack.BundleContents, stack.BundleContentCount)
	}
	return stack.BundleContentCount == 0 && stack.BundleContents == ([BundleCapacity]BundleContentStack{})
}

func cloneDispenserItemStack(stack ItemStack) ItemStack {
	if stack.Components != nil {
		stack.Components = cloneComponentRoot(stack.Components)
	}
	for index := range stack.BundleContents {
		if stack.BundleContents[index].Components != nil {
			stack.BundleContents[index].Components = cloneComponentRoot(stack.BundleContents[index].Components)
		}
	}
	return stack
}
