package main

import (
	"reflect"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func (c *Client) updateCartographyResult() {
	if c == nil {
		return
	}
	c.cartographyResult = inventory.ItemStack{}
	c.cartographyOperation = inventory.CartographyNoOperation
	for mapSlot := range c.cartographyInputs {
		materialSlot := 1 - mapSlot
		result, operation, ok := inventory.CartographyResult(c.cartographyInputs[mapSlot], c.cartographyInputs[materialSlot])
		if ok {
			mapID, hasMapID := inventory.FilledMapID(c.cartographyInputs[mapSlot])
			if !hasMapID {
				mapID, hasMapID = inventory.FilledMapID(c.cartographyInputs[materialSlot])
			}
			if !hasMapID || c.engine == nil {
				return
			}
			data, exists, err := c.engine.MapSnapshot(mapID)
			if err != nil || !exists || operation == inventory.CartographyScaleMap && data.Scale >= 4 {
				return
			}
			c.cartographyResult = result
			c.cartographyOperation = operation
			return
		}
	}
}

func (c *Client) clickCartographyInput(index, button int) {
	if c == nil || index < 0 || index >= len(c.cartographyInputs) {
		return
	}
	slot := &c.cartographyInputs[index]
	switch {
	case c.cursorItem.IsEmpty():
		c.cursorItem, *slot = *slot, inventory.ItemStack{}
	case slot.IsEmpty():
		placed := c.cursorItem
		placed.Count = 1
		*slot = placed
		c.cursorItem.Count--
		if c.cursorItem.Count <= 0 {
			c.cursorItem = inventory.ItemStack{}
		}
	case stacksMatchForGrindstone(c.cursorItem, *slot):
	default:
		if button == 1 || button == 2 {
			c.cursorItem, *slot = *slot, c.cursorItem
		}
	}
	c.updateCartographyResult()
}

func (c *Client) takeCartographyOutput() {
	if c == nil || c.cartographyResult.IsEmpty() || c.engine == nil {
		return
	}
	if c.cartographyOperation == inventory.CartographyScaleMap && !c.cursorItem.IsEmpty() {
		return
	}
	if !c.cursorItem.IsEmpty() && (c.cursorItem.ItemID != c.cartographyResult.ItemID || c.cursorItem.Damage != c.cartographyResult.Damage || !reflect.DeepEqual(c.cursorItem.Components, c.cartographyResult.Components) || c.cursorItem.Count+c.cartographyResult.Count > inventory.GetMaxStackSize(c.cartographyResult.ItemID)) {
		return
	}
	result := c.cartographyResult
	if c.cartographyOperation == inventory.CartographyScaleMap {
		mapID, ok := inventory.FilledMapID(c.cartographyInputs[0])
		if !ok {
			mapID, ok = inventory.FilledMapID(c.cartographyInputs[1])
		}
		if !ok {
			return
		}
		scaled, err := c.engine.ScaleMap(mapID)
		if err != nil {
			return
		}
		result, ok = inventory.FilledMapStack(scaled.ID)
		if !ok {
			return
		}
	}
	if c.cursorItem.IsEmpty() {
		c.cursorItem = result
	} else {
		c.cursorItem.Count += result.Count
	}
	for i := range c.cartographyInputs {
		c.cartographyInputs[i] = inventory.ItemStack{}
	}
	c.updateCartographyResult()
}
