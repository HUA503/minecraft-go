package main

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// clickCrafterSlot applies the vanilla container click rules to one crafter
// input. Clicking an empty slot with an empty cursor toggles its disabled bit.
func (c *Client) clickCrafterSlot(pos world.BlockPos, slot, button int) bool {
	if c == nil || c.engine == nil || c.player == nil || c.player.Inventory == nil || slot < 0 || slot >= 9 || button != 1 && button != 2 {
		return false
	}
	cursorBefore := c.cursorItem
	committed := c.engine.UpdateCrafter(pos, func(crafter inventory.CrafterBlockEntity) inventory.CrafterBlockEntity {
		if c.cursorItem.IsEmpty() && crafter.Slots[slot].IsEmpty() {
			crafter.SetSlotDisabled(slot, !crafter.IsSlotDisabled(slot))
			return crafter
		}
		if crafter.IsSlotDisabled(slot) {
			return crafter
		}
		if button == 2 {
			handleSlotRightClick(&c.cursorItem, &crafter.Slots[slot])
		} else {
			handleSlotLeftClick(&c.cursorItem, &crafter.Slots[slot])
		}
		return crafter
	})
	if !committed {
		c.cursorItem = cursorBefore
	}
	return committed
}

// quickMoveCrafterSlot moves a full input stack to the player or distributes a
// player stack over enabled crafter inputs, matching container shift-click use.
func (c *Client) quickMoveCrafterSlot(pos world.BlockPos, hitType render.GUISlotType, slot int) bool {
	if c == nil || c.engine == nil || c.player == nil || c.player.Inventory == nil {
		return false
	}
	if hitType == render.SlotCrafterItem {
		if slot < 0 || slot >= 9 {
			return false
		}
		inventoryBefore := *c.player.Inventory
		committed := c.engine.UpdateCrafter(pos, func(crafter inventory.CrafterBlockEntity) inventory.CrafterBlockEntity {
			container := inventory.ChestBlockEntity{LastInteractedSlot: -1}
			copy(container.Slots[:9], crafter.Slots[:])
			container.QuickMoveToPlayer(slot, c.player.Inventory)
			copy(crafter.Slots[:], container.Slots[:9])
			return crafter
		})
		if !committed {
			*c.player.Inventory = inventoryBefore
		}
		return committed
	}
	if hitType != render.SlotInventory || slot < 0 || slot >= len(c.player.Inventory.Slots) {
		return false
	}
	inventoryBefore := *c.player.Inventory
	committed := c.engine.UpdateCrafter(pos, func(crafter inventory.CrafterBlockEntity) inventory.CrafterBlockEntity {
		remaining := c.player.Inventory.Slots[slot]
		if remaining.IsEmpty() {
			return crafter
		}
		originalCount := remaining.Count
		for remaining.Count > 0 {
			inserted := false
			for input := range crafter.Slots {
				if crafter.IsSlotDisabled(input) {
					continue
				}
				if crafter.InsertAt(input, remaining) {
					remaining.Count--
					inserted = true
					break
				}
			}
			if !inserted {
				break
			}
		}
		moved := originalCount - remaining.Count
		if moved > 0 {
			if remaining.Count == 0 {
				c.player.Inventory.Slots[slot] = inventory.ItemStack{}
			} else {
				c.player.Inventory.Slots[slot].Count = remaining.Count
			}
		}
		return crafter
	})
	if !committed {
		*c.player.Inventory = inventoryBefore
	}
	return committed
}
