package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// UseCauldronBucket fills or empties a cauldron using the selected bucket.
func (e *Engine) UseCauldronBucket(playerID int32, pos world.BlockPos) (int32, bool) {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return 0, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil {
		return 0, false
	}
	state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	if state != inventory.ItemCauldron && !inventory.IsCauldronBlockState(state) {
		return state, false
	}
	kind, level, filled := inventory.CauldronStateProperties(state)
	if !filled {
		kind, level = -1, 0
	}
	hotbar := player.Inventory.SelectedHotbar
	if hotbar < 0 || hotbar >= len(player.Inventory.Slots) {
		return state, false
	}
	selected := &player.Inventory.Slots[hotbar]
	next, replacement := int32(0), int32(0)
	consumeOneItemFromStack := false
	var stackTransferResult inventory.PlayerInventory
	switch selected.ItemID {
	case inventory.ItemWaterBucket:
		if filled {
			return state, false
		}
		next, replacement = inventory.CauldronBlockState(inventory.CauldronWater, 3), inventory.ItemBucket
	case inventory.ItemLavaBucket:
		if filled {
			return state, false
		}
		next, replacement = inventory.CauldronBlockState(inventory.CauldronLava, 0), inventory.ItemBucket
	case inventory.ItemPowderSnowBucket:
		if filled {
			return state, false
		}
		next, replacement = inventory.CauldronBlockState(inventory.CauldronPowderSnow, 3), inventory.ItemBucket
	case inventory.ItemBucket:
		if !filled || (kind != inventory.CauldronLava && level != 3) {
			return state, false
		}
		switch kind {
		case inventory.CauldronWater:
			next, replacement = inventory.ItemCauldron, inventory.ItemWaterBucket
		case inventory.CauldronPowderSnow:
			next, replacement = inventory.ItemCauldron, inventory.ItemPowderSnowBucket
		case inventory.CauldronLava:
			next, replacement = inventory.ItemCauldron, inventory.ItemLavaBucket
		default:
			return state, false
		}
		if player.GameMode != 1 && selected.Count > 1 {
			trial := *player.Inventory
			trial.Slots[hotbar].Count--
			if remaining := trial.AddItemStack(inventory.ItemStack{ItemID: replacement, Count: 1}); remaining != 0 {
				return state, false
			}
			stackTransferResult = trial
			consumeOneItemFromStack = true
		}
	case inventory.ItemGlassBottle:
		if kind != inventory.CauldronWater || !filled || level < 1 {
			return state, false
		}
		if level == 1 {
			next = inventory.ItemCauldron
		} else {
			next = inventory.CauldronBlockState(inventory.CauldronWater, level-1)
		}
		replacement = inventory.ItemWaterPotion
		if player.GameMode != 1 && selected.Count > 1 {
			trial := *player.Inventory
			trial.Slots[hotbar].Count--
			if remaining := trial.AddItemStack(inventory.WaterPotionStack()); remaining != 0 {
				return state, false
			}
			stackTransferResult = trial
			consumeOneItemFromStack = true
		}
	case inventory.ItemWaterPotion:
		if !inventory.IsWaterPotion(*selected) || !filled || kind != inventory.CauldronWater || level >= 3 {
			return state, false
		}
		next, replacement = inventory.CauldronBlockState(inventory.CauldronWater, level+1), inventory.ItemGlassBottle
	default:
		return state, false
	}
	if next == 0 {
		return state, false
	}
	e.setBlockLocked(pos.X, pos.Y, pos.Z, next)
	if player.GameMode != 1 {
		if consumeOneItemFromStack {
			*player.Inventory = stackTransferResult
		} else if selected.ItemID == inventory.ItemGlassBottle {
			*selected = inventory.WaterPotionStack()
		} else {
			*selected = inventory.ItemStack{ItemID: replacement, Count: 1}
		}
	}
	return next, true
}
