package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// UseFlowerPot plants a supported item in an empty pot, or removes the plant
// from a populated pot. It returns the resulting block state and whether use
// changed the world or inventory.
func (e *Engine) UseFlowerPot(playerID int32, pos world.BlockPos) (int32, bool) {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return 0, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil {
		return e.getBlockLocked(pos.X, pos.Y, pos.Z), false
	}
	state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	if item, ok := inventory.PottedPlantItem(state); ok {
		e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.ItemFlowerPot)
		e.giveItemOrDropLocked(playerID, item, 1, pos)
		return inventory.ItemFlowerPot, true
	}
	if state != inventory.ItemFlowerPot {
		return state, false
	}
	selected := player.Inventory.GetSelectedItem()
	pottedState, ok := inventory.PottedPlantBlockState(selected.ItemID)
	if !ok || selected.Count < 1 {
		return state, false
	}
	if player.GameMode != 1 {
		slot := player.Inventory.SelectedHotbar
		if slot < 0 || slot >= len(player.Inventory.Slots) || player.Inventory.RemoveItem(slot, 1) != nil {
			return state, false
		}
	}
	e.setBlockLocked(pos.X, pos.Y, pos.Z, pottedState)
	return pottedState, true
}

func (e *Engine) breakFlowerPot(playerID int32, pos world.BlockPos, state int32) bool {
	plant, populated := inventory.PottedPlantItem(state)
	if state != inventory.ItemFlowerPot && !populated {
		return false
	}
	if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, 0) {
		return false
	}
	e.mu.Lock()
	e.giveItemOrDropLocked(playerID, inventory.ItemFlowerPot, 1, pos)
	if populated {
		e.giveItemOrDropLocked(playerID, plant, 1, pos)
	}
	e.mu.Unlock()
	return true
}
