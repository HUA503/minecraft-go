package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// UseCopperBlock applies wax, axe scraping, or statue pose cycling from the
// selected item and updates inventory in the same critical section.
func (e *Engine) UseCopperBlock(playerID int32, pos world.BlockPos) bool {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil {
		return false
	}
	slotIndex := player.Inventory.SelectedHotbar
	if slotIndex < 0 || slotIndex >= len(player.Inventory.Slots) {
		return false
	}
	selected := &player.Inventory.Slots[slotIndex]
	state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	var next int32
	var changed bool
	if inventory.IsCopperChestBlock(state) {
		switch {
		case selected.ItemID == inventory.ItemHoneycomb:
			next, changed = inventory.CopperChestWax(state)
		case isAxe(selected.ItemID):
			next, changed = inventory.CopperChestAxe(state)
		}
	} else if inventory.IsCopperGolemStatueBlock(state) {
		switch {
		case selected.ItemID == inventory.ItemHoneycomb:
			next, changed = inventory.CopperGolemStatueWax(state)
		case isAxe(selected.ItemID):
			next, changed = inventory.CopperGolemStatueAxe(state)
		default:
			next, changed = inventory.CopperGolemStatueCyclePose(state)
		}
	}
	if !changed || next == 0 {
		return false
	}
	e.setBlockLocked(pos.X, pos.Y, pos.Z, next)
	if player.GameMode != 1 {
		if selected.ItemID == inventory.ItemHoneycomb {
			selected.Count--
			if selected.Count <= 0 {
				*selected = inventory.ItemStack{ItemID: inventory.ItemAir}
			}
		} else if isAxe(selected.ItemID) {
			inventory.ApplyToolWear(selected)
		}
	}
	return true
}

func isAxe(itemID int32) bool {
	tool, ok := inventory.GetToolProperties(itemID)
	return ok && tool.Type == inventory.ToolAxe
}
