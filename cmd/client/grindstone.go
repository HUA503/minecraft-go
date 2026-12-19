package main

import (
	"math/rand"
	"reflect"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/sim"
)

func (c *Client) updateGrindstoneResult() {
	result, ok := inventory.GrindstoneResult(c.grindstoneInputs[0], c.grindstoneInputs[1])
	if !ok {
		c.grindstoneResult = inventory.ItemStack{}
		return
	}
	c.grindstoneResult = result
}

func (c *Client) clickGrindstoneInput(index, button int) {
	if index < 0 || index >= len(c.grindstoneInputs) {
		return
	}
	slot := &c.grindstoneInputs[index]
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
		// Input slots hold one item, so matching stacks cannot merge further.
	default:
		if button == 1 || button == 2 {
			c.cursorItem, *slot = *slot, c.cursorItem
		}
	}
	c.updateGrindstoneResult()
}

func stacksMatchForGrindstone(a, b inventory.ItemStack) bool {
	return a.ItemID == b.ItemID && a.Damage == b.Damage && reflect.DeepEqual(a.Components, b.Components)
}

func (c *Client) takeGrindstoneOutput() {
	if c.grindstoneResult.IsEmpty() || !c.cursorItem.IsEmpty() &&
		(c.cursorItem.ItemID != c.grindstoneResult.ItemID || c.cursorItem.Damage != c.grindstoneResult.Damage || !reflect.DeepEqual(c.cursorItem.Components, c.grindstoneResult.Components)) {
		return
	}
	if !c.cursorItem.IsEmpty() && c.cursorItem.Count+c.grindstoneResult.Count > inventory.GetMaxStackSize(c.grindstoneResult.ItemID) {
		return
	}
	if c.cursorItem.IsEmpty() {
		c.cursorItem = c.grindstoneResult
	} else {
		c.cursorItem.Count += c.grindstoneResult.Count
	}
	if c.player != nil {
		maxXP := inventory.GrindstoneExperience(c.grindstoneInputs[0], c.grindstoneInputs[1])
		if maxXP > 0 {
			minXP, maxXP := inventory.GrindstoneExperienceRange(maxXP)
			c.player.AddExp(minXP + rand.Intn(maxXP-minXP+1))
		}
	}
	c.recordObtainedItem(c.grindstoneResult.ItemID)
	for i := range c.grindstoneInputs {
		if c.grindstoneInputs[i].IsEmpty() {
			continue
		}
		c.grindstoneInputs[i] = inventory.ItemStack{}
	}
	c.updateGrindstoneResult()
}

func (c *Client) closeGrindstoneInputs() {
	for i := range c.grindstoneInputs {
		stack := c.grindstoneInputs[i]
		if stack.IsEmpty() {
			continue
		}
		remaining := stack.Count
		if c.player != nil && c.player.Inventory != nil {
			remaining = c.player.Inventory.AddItemStack(stack)
		}
		if remaining > 0 && c.engine != nil && c.player != nil {
			stack.Count = remaining
			c.engine.SpawnItemDropStack(stack, c.player.Position.Add(sim.Vec3{Y: 1}), sim.Vec3{}, 0)
		}
		c.grindstoneInputs[i] = inventory.ItemStack{}
	}
	c.grindstoneResult = inventory.ItemStack{}
}
