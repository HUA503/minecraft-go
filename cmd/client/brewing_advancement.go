package main

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// clickBrewingBottleSlot follows Java's bottle-slot controls: left click
// transfers/swaps the whole stack, while right click inserts one bottle.
func (c *Client) clickBrewingBottleSlot(pos world.BlockPos, slot, button int) bool {
	if c == nil || c.engine == nil || slot < 0 || slot >= 3 || (button != 0 && button != 1) {
		return false
	}

	changed := false
	tookBottle := false
	takenPotion := inventory.ItemStack{}
	c.engine.UpdateBrewingStand(pos, func(stand inventory.BrewingStandBlockEntity) inventory.BrewingStandBlockEntity {
		before := stand.BottleSlots[slot]
		if button == 0 {
			if c.cursorItem.IsEmpty() {
				handleSlotRightClick(&c.cursorItem, &stand.BottleSlots[slot])
				changed = before != stand.BottleSlots[slot]
				tookBottle = !before.IsEmpty() && changed
				if tookBottle {
					takenPotion = before
				}
				return stand
			}
			oneBottle := c.cursorItem
			oneBottle.Count = 1
			if !stand.InsertBottle(slot, oneBottle) {
				return stand
			}
			c.cursorItem.Count--
			if c.cursorItem.Count <= 0 {
				c.cursorItem = inventory.ItemStack{}
			}
			changed = true
			return stand
		}

		handleSlotLeftClick(&c.cursorItem, &stand.BottleSlots[slot])
		changed = before != stand.BottleSlots[slot]
		tookBottle = !before.IsEmpty() && changed
		if tookBottle {
			takenPotion = before
		}
		return stand
	})

	if tookBottle && inventory.PotionType(takenPotion) != "minecraft:water" {
		c.UnlockAdvancement("minecraft:nether/brew_potion", "本地酿造")
	}
	return changed
}
