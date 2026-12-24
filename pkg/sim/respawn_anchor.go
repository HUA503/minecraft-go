package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// ChargeRespawnAnchor consumes a glowstone block and advances the anchor by
// one charge. Creative players charge it without consuming their selected item.
func (e *Engine) ChargeRespawnAnchor(playerID int32, pos world.BlockPos) (int32, bool) {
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
	charges, ok := inventory.RespawnAnchorStateProperties(state)
	if !ok || charges >= inventory.RespawnAnchorMaxCharge {
		return state, false
	}
	hotbar := player.Inventory.SelectedHotbar
	if hotbar < 0 || hotbar >= len(player.Inventory.Slots) {
		return state, false
	}
	selected := &player.Inventory.Slots[hotbar]
	if selected.ItemID != inventory.ItemGlowstoneBlock || selected.Count <= 0 {
		return state, false
	}
	next := inventory.RespawnAnchorBlockState(charges + 1)
	if next == 0 {
		return state, false
	}
	e.setBlockLocked(pos.X, pos.Y, pos.Z, next)
	if player.GameMode != 1 {
		selected.Count--
		if selected.Count == 0 {
			*selected = inventory.ItemStack{ItemID: inventory.ItemAir}
		}
	}
	return next, true
}
