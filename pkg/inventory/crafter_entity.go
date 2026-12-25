package inventory

import (
	"reflect"

	"github.com/HUA503/minecraft-go/pkg/nbt"
)

// CrafterBlockEntity stores the nine crafting grid slots owned by one crafter.
// Redstone edge tracking is held by the block state, so it survives a chunk
// unload and does not replay a pulse merely because a chunk was restored.
type CrafterBlockEntity struct {
	Slots         [9]ItemStack
	DisabledSlots uint16
}

// InsertOne moves one item into the first compatible or empty slot.
func (c *CrafterBlockEntity) InsertOne(stack ItemStack) bool {
	if c == nil || stack.IsEmpty() || stack.ItemID <= ItemAir || stack.Count <= 0 || stack.Damage < 0 || stack.Damage > 32767 {
		return false
	}
	if IsBundleItem(stack.ItemID) {
		if stack.Count != 1 || !ValidateBundleContents(stack.ItemID, stack.Count, stack.BundleContents, stack.BundleContentCount) {
			return false
		}
	} else if stack.BundleContentCount != 0 || stack.BundleContents != ([BundleCapacity]BundleContentStack{}) {
		return false
	}
	maxStack := GetMaxStackSize(stack.ItemID)
	for i := range c.Slots {
		slot := &c.Slots[i]
		if !c.IsSlotDisabled(i) && slot.ItemID == stack.ItemID && slot.Damage == stack.Damage && slot.Count > 0 && slot.Count < maxStack && equalItemComponents(slot.Components, stack.Components) {
			slot.Count++
			return true
		}
	}
	for i := range c.Slots {
		if !c.IsSlotDisabled(i) && c.Slots[i].IsEmpty() {
			c.Slots[i] = stack
			c.Slots[i].Count = 1
			return true
		}
	}
	return false
}

// InsertAt inserts one item into a specific enabled slot.
func (c *CrafterBlockEntity) InsertAt(slot int, stack ItemStack) bool {
	if c == nil || slot < 0 || slot >= len(c.Slots) || c.IsSlotDisabled(slot) || stack.IsEmpty() || stack.ItemID <= ItemAir || stack.Count <= 0 || stack.Damage < 0 || stack.Damage > 32767 {
		return false
	}
	if IsBundleItem(stack.ItemID) {
		if stack.Count != 1 || !ValidateBundleContents(stack.ItemID, stack.Count, stack.BundleContents, stack.BundleContentCount) {
			return false
		}
	} else if stack.BundleContentCount != 0 || stack.BundleContents != ([BundleCapacity]BundleContentStack{}) {
		return false
	}
	current := &c.Slots[slot]
	if current.IsEmpty() {
		*current = stack
		current.Count = 1
		return true
	}
	if current.ItemID != stack.ItemID || current.Damage != stack.Damage || !equalItemComponents(current.Components, stack.Components) || current.Count >= GetMaxStackSize(stack.ItemID) {
		return false
	}
	current.Count++
	return true
}

func (c *CrafterBlockEntity) IsSlotDisabled(slot int) bool {
	return c != nil && slot >= 0 && slot < len(c.Slots) && c.DisabledSlots&(1<<uint(slot)) != 0
}

// SetSlotDisabled toggles the vanilla disabled-slot bit. An occupied slot
// cannot be disabled; callers must remove its item first.
func (c *CrafterBlockEntity) SetSlotDisabled(slot int, disabled bool) bool {
	if c == nil || slot < 0 || slot >= len(c.Slots) || disabled && !c.Slots[slot].IsEmpty() {
		return false
	}
	if disabled {
		c.DisabledSlots |= 1 << uint(slot)
	} else {
		c.DisabledSlots &^= 1 << uint(slot)
	}
	return true
}

// TakeOne removes one item from a slot.
func (c *CrafterBlockEntity) TakeOne(slot int) ItemStack {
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

// CraftOne finds a recipe, consumes one item from every occupied grid slot,
// and returns the output plus any per-slot container remainders.
func (c *CrafterBlockEntity) CraftOne(manager *CraftingManager) (ItemStack, []ItemStack, bool) {
	if c == nil || manager == nil || c.DisabledSlots&^uint16((1<<9)-1) != 0 {
		return ItemStack{}, nil, false
	}
	for slot, stack := range c.Slots {
		if c.IsSlotDisabled(slot) && !stack.IsEmpty() {
			return ItemStack{}, nil, false
		}
	}
	output, remainderIDs, ok := manager.MatchCraftingStacksWithRemainders(c.Slots[:], 3)
	if !ok || output.IsEmpty() {
		return ItemStack{}, nil, false
	}
	remainders := make([]ItemStack, 0, len(c.Slots))
	for slot, stack := range c.Slots {
		if stack.IsEmpty() || c.IsSlotDisabled(slot) {
			continue
		}
		c.Slots[slot].Count--
		if c.Slots[slot].Count == 0 {
			c.Slots[slot] = ItemStack{}
		}
		if slot < len(remainderIDs) && remainderIDs[slot] != ItemAir {
			remainders = append(remainders, ItemStack{ItemID: remainderIDs[slot], Count: 1})
		}
	}
	return output, remainders, true
}

func equalItemComponents(a, b *nbt.CompoundTag) bool {
	return reflect.DeepEqual(a, b)
}
