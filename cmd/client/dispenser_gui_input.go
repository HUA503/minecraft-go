package main

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func (c *Client) clickDispenserSlot(pos world.BlockPos, slot, button int) bool {
	if c == nil || c.engine == nil || c.player == nil || c.player.Inventory == nil || slot < 0 || slot >= 9 || button != 1 && button != 2 {
		return false
	}
	cursorBefore := c.cursorItem
	committed := c.engine.UpdateDispenser(pos, func(dispenser inventory.DispenserBlockEntity) inventory.DispenserBlockEntity {
		if button == 2 {
			handleSlotRightClick(&c.cursorItem, &dispenser.Slots[slot])
		} else {
			handleSlotLeftClick(&c.cursorItem, &dispenser.Slots[slot])
		}
		return dispenser
	})
	if !committed {
		c.cursorItem = cursorBefore
	}
	return committed
}

func (c *Client) quickMoveDispenserSlot(pos world.BlockPos, hitType render.GUISlotType, slot int) bool {
	if c == nil || c.engine == nil || c.player == nil || c.player.Inventory == nil {
		return false
	}
	inventoryBefore := *c.player.Inventory
	if hitType == render.SlotCrafterItem {
		if slot < 0 || slot >= 9 {
			return false
		}
		committed := c.engine.UpdateDispenser(pos, func(dispenser inventory.DispenserBlockEntity) inventory.DispenserBlockEntity {
			stack := dispenser.Slots[slot]
			if stack.IsEmpty() {
				return dispenser
			}
			remaining := c.player.Inventory.AddItemStack(stack)
			if remaining == 0 {
				dispenser.Slots[slot] = inventory.ItemStack{}
			} else {
				dispenser.Slots[slot].Count = remaining
			}
			return dispenser
		})
		if !committed {
			*c.player.Inventory = inventoryBefore
		}
		return committed
	}
	if hitType != render.SlotInventory || slot < 0 || slot >= len(c.player.Inventory.Slots) {
		return false
	}
	committed := c.engine.UpdateDispenser(pos, func(dispenser inventory.DispenserBlockEntity) inventory.DispenserBlockEntity {
		stack := c.player.Inventory.Slots[slot]
		dispenser.QuickMoveFrom(&stack)
		c.player.Inventory.Slots[slot] = stack
		return dispenser
	})
	if !committed {
		*c.player.Inventory = inventoryBefore
	}
	return committed
}
