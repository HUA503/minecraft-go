package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

type composterRuntimeKey struct {
	Dimension int
	Position  world.BlockPos
}

// UseComposter applies a compostable held item, collects ready bone meal, or
// starts the maturation timer. The returned state is the state after use;
// used is true when the interaction consumed an item or collected output.
func (e *Engine) UseComposter(playerID int32, pos world.BlockPos) (state int32, used bool) {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return 0, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil {
		return 0, false
	}
	state = e.getBlockLocked(pos.X, pos.Y, pos.Z)
	level, ok := inventory.ComposterStateProperties(state)
	if !ok {
		return state, false
	}
	key := composterRuntimeKey{Dimension: e.CurrentDimension, Position: pos}
	if level == 8 {
		e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.ComposterBlockState(0))
		delete(e.composterReadyAt, key)
		e.giveItemOrDropLocked(playerID, inventory.ItemBoneMeal, 1, pos)
		return inventory.ComposterBlockState(0), true
	}
	if level == 7 {
		if _, scheduled := e.composterReadyAt[key]; !scheduled {
			e.composterReadyAt[key] = e.TickCount + 20
		}
		return state, false
	}

	selected := player.Inventory.GetSelectedItem()
	chance := inventory.ComposterItemChancePercent(selected.ItemID)
	if chance == 0 || selected.Count < 1 {
		return state, false
	}
	if player.GameMode != 1 {
		slot := player.Inventory.SelectedHotbar
		if slot < 0 || slot >= len(player.Inventory.Slots) || player.Inventory.RemoveItem(slot, 1) != nil {
			return state, false
		}
	}
	accepted := level == 0 || int(e.nextRandomTickValueLocked()%100) < chance
	if !accepted {
		return state, true
	}
	level++
	state = inventory.ComposterBlockState(level)
	e.setBlockLocked(pos.X, pos.Y, pos.Z, state)
	if level == 7 {
		e.composterReadyAt[key] = e.TickCount + 20
	}
	return state, true
}

func (e *Engine) tickCompostersLocked() {
	if e.composterReadyAt == nil {
		e.composterReadyAt = make(map[composterRuntimeKey]int64)
	}
	for key, readyTick := range e.composterReadyAt {
		if key.Dimension != e.CurrentDimension {
			continue
		}
		level, ok := inventory.ComposterStateProperties(e.getBlockLocked(key.Position.X, key.Position.Y, key.Position.Z))
		if !ok || level != 7 {
			delete(e.composterReadyAt, key)
			continue
		}
		if e.TickCount >= readyTick {
			e.setBlockLocked(key.Position.X, key.Position.Y, key.Position.Z, inventory.ComposterBlockState(8))
			delete(e.composterReadyAt, key)
		}
	}
}
