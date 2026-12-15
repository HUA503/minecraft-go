package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// SetTrappedChestViewer records a player's open/close state and refreshes nearby
// redstone immediately. A paired trapped chest exposes the same viewer count
// from both halves.
func (e *Engine) SetTrappedChestViewer(pos world.BlockPos, playerID int32, open bool) bool {
	if e == nil || playerID < 0 || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.CurrentDimension < 0 || e.CurrentDimension >= len(e.DimensionWorlds) {
		return false
	}
	state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	if inventory.BlockItemForState(state) != inventory.ItemTrappedChest {
		return false
	}
	positions := []world.BlockPos{pos}
	if partner, ok := pairedChestInChunks(e.DimensionWorlds[e.CurrentDimension], pos); ok {
		positions = append(positions, partner)
	}
	for _, chestPos := range positions {
		key := ChestKey{Dimension: e.CurrentDimension, Position: chestPos}
		viewers := e.chestViewers[key]
		if open {
			if viewers == nil {
				viewers = make(map[int32]struct{})
				e.chestViewers[key] = viewers
			}
			viewers[playerID] = struct{}{}
		} else {
			delete(viewers, playerID)
			if len(viewers) == 0 {
				delete(e.chestViewers, key)
			}
		}
	}
	e.tickRedstoneWiresLocked()
	for _, chestPos := range positions {
		e.refreshRedstoneLampsAroundLocked(chestPos)
		e.refreshRedstoneBellsAroundLocked(chestPos)
		e.refreshCopperBulbsAroundLocked(chestPos)
	}
	return true
}
