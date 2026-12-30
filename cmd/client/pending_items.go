package main

import (
	"fmt"
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// Reserve signed slots -128 through -114 for temporary items in local saves.
// Output previews still belong to the inputs and must never be saved twice.
const firstPendingSlot = -128
const pendingSlotCount = 1 + len(Client{}.craftGrid) + len(Client{}.loomInputs) + len(Client{}.grindstoneInputs) + len(Client{}.cartographyInputs)

func (c *Client) pendingItems() []inventory.ItemStack {
	var items []inventory.ItemStack
	for _, group := range [][]inventory.ItemStack{c.craftGrid[:], c.loomInputs[:], c.grindstoneInputs[:], c.cartographyInputs[:], {c.cursorItem}} {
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
	clear(c.cartographyInputs[:])
	c.cursorItem = inventory.ItemStack{}
	c.craftResult = inventory.ItemStack{}
	c.loomResult = inventory.ItemStack{}
	c.grindstoneResult = inventory.ItemStack{}
	c.cartographyResult = inventory.ItemStack{}
	c.cartographyOperation = inventory.CartographyNoOperation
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

func (c *Client) restorePlayerItems(saved []world.SavedItemStack) error {
	// Fill fixed slots before returning temporary stacks, regardless of file order.
	restoreSavedInventory(c.player.Inventory, saved)
	for _, it := range saved {
		if it.Slot >= firstPendingSlot && it.Slot < firstPendingSlot+pendingSlotCount {
			stack := inventory.ItemStack{ItemID: it.ItemID, Count: it.Count, Damage: it.Damage, Components: it.Components, BundleContents: it.BundleContents, BundleContentCount: it.BundleContentCount}
			stack.Count = c.player.Inventory.AddItemStack(stack)
			if stack.Count == 0 {
				continue
			}
			if err := c.restoreOverflowDrop(stack); err != nil {
				return fmt.Errorf("recover temporary slot %d: %w", it.Slot, err)
			}
		}
	}
	return nil
}

// Ordinary streaming begins after player restoration. Load the destination
// first so spawning the drop marks its chunk dirty even on an immediate quit.
func (c *Client) restoreOverflowDrop(stack inventory.ItemStack) error {
	pos := c.player.Position.Add(sim.Vec3{Y: 1})
	pos.Y = min(float64(world.MaxEntityY), pos.Y)
	cp := world.BlockPos{X: int32(math.Floor(pos.X)), Z: int32(math.Floor(pos.Z))}.ToChunkPos()
	dim := c.engine.GetDimension()
	chunk, err := c.engine.GetChunkInDimensionWithError(dim, cp)
	if err != nil {
		return fmt.Errorf("load overflow chunk %v: %w", cp, err)
	}
	if chunk == nil {
		// Local saves currently resume in the overworld.
		if dim != 0 || c.genOverworld == nil {
			return fmt.Errorf("no generator for overflow chunk %v", cp)
		}
		generated := generateChunkSafely(c.genOverworld, cp)
		if generated == nil {
			return fmt.Errorf("generate overflow chunk %v", cp)
		}
		c.engine.LoadGeneratedChunkInDimension(dim, cp, generated)
		if !c.engine.IsChunkLoadedInDimension(dim, cp) {
			return fmt.Errorf("install overflow chunk %v", cp)
		}
	}
	if c.engine.SpawnItemDropStack(stack, pos, sim.Vec3{}, 0) == nil {
		return fmt.Errorf("invalid overflow item %d", stack.ItemID)
	}
	return nil
}
