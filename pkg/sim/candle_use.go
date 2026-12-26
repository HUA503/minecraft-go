package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// UseCandle applies the supported main hand candle interactions and their
// inventory side effects under one simulation lock.
func (e *Engine) UseCandle(playerID int32, pos world.BlockPos) (changed, lit bool) {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return false, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil {
		return false, false
	}
	itemID, count, currentLit, ok := inventory.CandleStateProperties(e.getBlockLocked(pos.X, pos.Y, pos.Z))
	if !ok {
		return false, false
	}
	slotIndex := player.Inventory.SelectedHotbar
	if slotIndex < 0 || slotIndex >= len(player.Inventory.Slots) {
		return false, currentLit
	}
	selected := &player.Inventory.Slots[slotIndex]
	if selected.ItemID == inventory.ItemFlintAndSteel && !currentLit {
		e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.CandleBlockState(itemID, count, true))
		if player.GameMode != 1 {
			inventory.ApplyToolWear(selected)
		}
		return true, true
	}
	if selected.IsEmpty() && currentLit {
		e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.CandleBlockState(itemID, count, false))
		return true, false
	}
	return false, currentLit
}
