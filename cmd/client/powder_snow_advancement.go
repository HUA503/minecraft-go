package main

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

// recordPowderSnowBootsAdvancement mirrors the vanilla location criterion: the
// local player must be grounded on powder snow while wearing leather boots.
func (c *Client) recordPowderSnowBootsAdvancement() {
	if c == nil || !c.isLocal || c.engine == nil || c.player == nil || c.player.Inventory == nil || !c.player.OnGround {
		return
	}
	boots := c.player.Inventory.Armor[0]
	if boots.ItemID != inventory.ItemLeatherBoots || boots.Count < 1 {
		return
	}
	feet := c.player.Position
	x, y, z := int32(math.Floor(feet.X)), int32(math.Floor(feet.Y))-1, int32(math.Floor(feet.Z))
	if c.engine.GetBlock(x, y, z) != inventory.ItemPowderSnow {
		return
	}
	c.UnlockAdvancement("minecraft:adventure/root", "冒险")
	c.UnlockAdvancement("minecraft:adventure/walk_on_powder_snow_with_leather_boots", "轻功雪上飘")
}
