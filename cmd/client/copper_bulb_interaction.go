package main

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func (c *Client) scrapeCopperBulbAt(pos world.BlockPos) bool {
	if c == nil || !c.isLocal || c.engine == nil || c.player == nil || c.player.Inventory == nil {
		return false
	}
	slot := &c.player.Inventory.Slots[c.player.Inventory.SelectedHotbar]
	properties, ok := inventory.GetToolProperties(slot.ItemID)
	if !ok || properties.Type != inventory.ToolAxe {
		return false
	}
	state := c.engine.GetBlockIfLoaded(pos.X, pos.Y, pos.Z)
	nextState, changed := inventory.CopperBulbAxe(state)
	if !changed || !c.engine.SetBlockChecked(pos.X, pos.Y, pos.Z, nextState) {
		return false
	}
	if !c.isCreative {
		inventory.ApplyToolWear(slot)
	}
	c.UnlockAdvancement("minecraft:adventure/lighten_up", "铜光焕发")
	return true
}
