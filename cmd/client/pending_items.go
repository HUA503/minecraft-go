package main

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// Reserve signed slots -128 through -114 for temporary items in local saves.
// Output previews still belong to the inputs and must never be saved twice.
const firstPendingSlot = -128
const pendingSlotCount = 1 + len(Client{}.craftGrid) + len(Client{}.loomInputs) + len(Client{}.grindstoneInputs)

func (c *Client) pendingItems() []inventory.ItemStack {
	var items []inventory.ItemStack
	for _, group := range [][]inventory.ItemStack{c.craftGrid[:], c.loomInputs[:], c.grindstoneInputs[:], {c.cursorItem}} {
		for _, stack := range group {
			if !stack.IsEmpty() {
				items = append(items, stack)
			}
		}
	}
	return items
}

func (c *Client) clearPendingItems() {
	clear(c.craftGrid[:])
	clear(c.loomInputs[:])
	clear(c.grindstoneInputs[:])
	c.cursorItem = inventory.ItemStack{}
	c.craftResult = inventory.ItemStack{}
	c.loomResult = inventory.ItemStack{}
	c.grindstoneResult = inventory.ItemStack{}
	c.loomPatternIndex = 0
}

func (c *Client) returnPendingStack(stack inventory.ItemStack) {
	if c.player == nil {
		return
	}
	stack.Count = c.player.Inventory.AddItemStack(stack)
	if stack.Count > 0 && c.engine != nil {
		c.engine.SpawnItemDropStack(stack, c.player.Position.Add(sim.Vec3{Y: 1}), sim.Vec3{}, 0)
	}
}

func (c *Client) inventoryForSave() []world.SavedItemStack {
	saved := savedInventoryStacks(c.player.Inventory)
	for i, stack := range c.pendingItems() {
		saved = append(saved, world.SavedItemStack{Slot: firstPendingSlot + i, ItemID: stack.ItemID, Count: stack.Count, Damage: stack.Damage, Components: stack.Components, BundleContents: stack.BundleContents, BundleContentCount: stack.BundleContentCount})
	}
	return saved
}

func (c *Client) restorePlayerItems(saved []world.SavedItemStack) {
	// Fill fixed slots before returning temporary stacks, regardless of file order.
	restoreSavedInventory(c.player.Inventory, saved)
	for _, it := range saved {
		if it.Slot >= firstPendingSlot && it.Slot < firstPendingSlot+pendingSlotCount {
			c.returnPendingStack(inventory.ItemStack{ItemID: it.ItemID, Count: it.Count, Damage: it.Damage, Components: it.Components, BundleContents: it.BundleContents, BundleContentCount: it.BundleContentCount})
		}
	}
}
