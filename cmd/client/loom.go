package main

import (
	"reflect"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/sim"
)

func (c *Client) updateLoomResult() {
	options := inventory.LoomPatternOptions(c.loomInputs[2].ItemID)
	if len(options) == 0 {
		c.loomResult = inventory.ItemStack{}
		c.loomPatternIndex = 0
		return
	}
	if c.loomPatternIndex < 0 || c.loomPatternIndex >= len(options) {
		c.loomPatternIndex = 0
	}
	result, ok := inventory.LoomApplyPattern(c.loomInputs[0], c.loomInputs[1].ItemID, c.loomInputs[2].ItemID, options[c.loomPatternIndex])
	if !ok {
		c.loomResult = inventory.ItemStack{}
		return
	}
	c.loomResult = result
}

func (c *Client) moveLoomPattern(step int) {
	options := inventory.LoomPatternOptions(c.loomInputs[2].ItemID)
	if len(options) == 0 {
		c.loomPatternIndex = 0
		c.loomResult = inventory.ItemStack{}
		return
	}
	c.loomPatternIndex = (c.loomPatternIndex + step + len(options)) % len(options)
	c.updateLoomResult()
}

func (c *Client) clickLoomInput(index, button int) {
	if index < 0 || index >= len(c.loomInputs) {
		return
	}
	slot := &c.loomInputs[index]
	accepted := func(itemID int32) bool {
		switch index {
		case 0:
			return inventory.IsColoredBannerItem(itemID)
		case 1:
			return inventory.IsLoomDyeItem(itemID)
		case 2:
			return inventory.IsLoomBannerPatternItem(itemID)
		default:
			return false
		}
	}
	if c.cursorItem.IsEmpty() || accepted(c.cursorItem.ItemID) {
		if button == 1 {
			handleSlotLeftClick(&c.cursorItem, slot)
		} else {
			handleSlotRightClick(&c.cursorItem, slot)
		}
	}
	c.updateLoomResult()
}

func (c *Client) takeLoomOutput() {
	if c.loomResult.IsEmpty() || !c.cursorItem.IsEmpty() &&
		(c.cursorItem.ItemID != c.loomResult.ItemID || c.cursorItem.Damage != c.loomResult.Damage || !reflect.DeepEqual(c.cursorItem.Components, c.loomResult.Components)) {
		return
	}
	if !c.cursorItem.IsEmpty() && c.cursorItem.Count+c.loomResult.Count > inventory.GetMaxStackSize(c.loomResult.ItemID) {
		return
	}
	if c.cursorItem.IsEmpty() {
		c.cursorItem = c.loomResult
	} else {
		c.cursorItem.Count += c.loomResult.Count
	}
	c.recordObtainedItem(c.loomResult.ItemID)
	for _, index := range []int{0, 1} {
		if c.loomInputs[index].Count > 1 {
			c.loomInputs[index].Count--
		} else {
			c.loomInputs[index] = inventory.ItemStack{}
		}
	}
	c.updateLoomResult()
}

func (c *Client) closeLoomInputs() {
	for i := range c.loomInputs {
		stack := c.loomInputs[i]
		if stack.IsEmpty() {
			continue
		}
		remaining := stack.Count
		if c.player != nil && c.player.Inventory != nil {
			remaining = c.player.Inventory.AddItemStack(stack)
		}
		if remaining > 0 && c.engine != nil && c.player != nil {
			stack.Count = remaining
			c.engine.SpawnItemDropStack(stack, c.player.Position.Add(sim.Vec3{X: 0, Y: 1, Z: 0}), sim.Vec3{}, 0)
		}
		c.loomInputs[i] = inventory.ItemStack{}
	}
	c.loomResult = inventory.ItemStack{}
	c.loomPatternIndex = 0
}
