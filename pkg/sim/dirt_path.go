package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// UseShovelOnDirtPath flattens supported soil if the selected shovel has room
// to work above it. The shovel takes durability only after the block changes.
func (e *Engine) UseShovelOnDirtPath(playerID int32, pos world.BlockPos) bool {
	if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y >= world.MaxWorldY {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || !player.IsAlive || player.Inventory == nil || e.World[pos.ToChunkPos()] == nil || e.World[(world.BlockPos{X: pos.X, Y: pos.Y + 1, Z: pos.Z}).ToChunkPos()] == nil {
		return false
	}
	slotIndex := player.Inventory.SelectedHotbar
	if slotIndex < 0 || slotIndex >= len(player.Inventory.Slots) {
		return false
	}
	selected := &player.Inventory.Slots[slotIndex]
	tool, ok := inventory.GetToolProperties(selected.ItemID)
	if !ok || tool.Type != inventory.ToolShovel || selected.IsEmpty() {
		return false
	}
	if !inventory.IsDirtPathSoil(e.getBlockLocked(pos.X, pos.Y, pos.Z)) ||
		!inventory.IsReplaceableBlock(e.getBlockLocked(pos.X, pos.Y+1, pos.Z)) {
		return false
	}
	e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.ItemDirtPath)
	if e.getBlockLocked(pos.X, pos.Y, pos.Z) != inventory.ItemDirtPath {
		return false
	}
	if player.GameMode != 1 {
		inventory.ApplyToolWear(selected)
	}
	return true
}

// revertUnsupportedDirtPath changes the path to dirt when its supporting block
// is removed, matching the vanilla block's support update without dropping a
// second block item.
func (e *Engine) revertUnsupportedDirtPath(support world.BlockPos) {
	if support.Y >= world.MaxWorldY {
		return
	}
	path := world.BlockPos{X: support.X, Y: support.Y + 1, Z: support.Z}
	if e.GetBlock(path.X, path.Y, path.Z) == inventory.ItemDirtPath && !IsSolidBlock(e.GetBlock(support.X, support.Y, support.Z)) {
		e.SetBlock(path.X, path.Y, path.Z, inventory.ItemDirt)
	}
}
