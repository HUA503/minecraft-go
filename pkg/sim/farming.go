package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// TillFarmland turns grass or dirt into farmland when the player uses a hoe.
// Water in the nearby 9x9 area determines the initial moisture state.
func (e *Engine) TillFarmland(playerID int32, pos world.BlockPos) bool {
	if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil || e.CurrentDimension != 0 || e.World[pos.ToChunkPos()] == nil {
		return false
	}
	selected := player.Inventory.GetSelectedItem()
	if props, ok := inventory.GetToolProperties(selected.ItemID); !ok || props.Type != inventory.ToolHoe {
		return false
	}
	soil := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	if soil != inventory.ItemGrass && soil != inventory.ItemDirt {
		return false
	}
	e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.FarmlandBlockState(e.farmlandMoistureLocked(pos)))
	if player.GameMode != 1 {
		slot := player.Inventory.SelectedHotbar
		if slot >= 0 && slot < len(player.Inventory.Slots) {
			inventory.ApplyToolWear(&player.Inventory.Slots[slot])
		}
	}
	return e.getBlockLocked(pos.X, pos.Y, pos.Z) != soil
}

// PlantWheat plants one seed on loaded farmland and consumes it outside
// Creative mode. The soil position is the block the player targeted.
func (e *Engine) PlantWheat(playerID int32, soilPos world.BlockPos) bool {
	plantPos := world.BlockPos{X: soilPos.X, Y: soilPos.Y + 1, Z: soilPos.Z}
	if !world.ValidBlockCoordinates(soilPos.X, soilPos.Y, soilPos.Z) || !world.ValidBlockCoordinates(plantPos.X, plantPos.Y, plantPos.Z) {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil || e.CurrentDimension != 0 ||
		e.World[soilPos.ToChunkPos()] == nil || e.World[plantPos.ToChunkPos()] == nil ||
		!inventory.IsFarmland(e.getBlockLocked(soilPos.X, soilPos.Y, soilPos.Z)) ||
		!inventory.IsReplaceableBlock(e.getBlockLocked(plantPos.X, plantPos.Y, plantPos.Z)) {
		return false
	}
	slotIndex := player.Inventory.SelectedHotbar
	if slotIndex < 0 || slotIndex >= len(player.Inventory.Slots) {
		return false
	}
	selected := &player.Inventory.Slots[slotIndex]
	if selected.ItemID != inventory.ItemWheatSeeds || selected.Count < 1 {
		return false
	}
	e.setBlockLocked(plantPos.X, plantPos.Y, plantPos.Z, inventory.WheatCropBlockState(0))
	if player.GameMode != 1 {
		selected.Count--
		if selected.Count == 0 {
			*selected = inventory.ItemStack{}
		}
	}
	return e.getBlockLocked(plantPos.X, plantPos.Y, plantPos.Z) == inventory.WheatCropBlockState(0)
}

func (e *Engine) farmlandMoistureLocked(pos world.BlockPos) int {
	for dy := int32(0); dy <= 1; dy++ {
		for dx := int32(-4); dx <= 4; dx++ {
			for dz := int32(-4); dz <= 4; dz++ {
				block := e.getBlockLocked(pos.X+dx, pos.Y+dy, pos.Z+dz)
				if block == 8 || block == 9 {
					return 7
				}
			}
		}
	}
	return 0
}

func (e *Engine) randomTickFarmlandLocked(pos world.BlockPos, state int32) {
	moisture, ok := inventory.FarmlandMoisture(state)
	if !ok {
		return
	}
	next := moisture
	if hydration := e.farmlandMoistureLocked(pos); hydration > 0 {
		next = 7
	} else if next > 0 {
		next--
	}
	if next != moisture {
		e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.FarmlandBlockState(next))
	}
}

func (e *Engine) randomTickWheatLocked(pos world.BlockPos, state int32) {
	age, ok := inventory.WheatCropAge(state)
	if !ok || age >= 7 {
		return
	}
	soil := e.getBlockLocked(pos.X, pos.Y-1, pos.Z)
	moisture, farmland := inventory.FarmlandMoisture(soil)
	if !farmland {
		return
	}
	// Crops advance only on occasional random ticks; hydrated farmland grows
	// roughly three times as often as dry farmland in this simplified model.
	chance := uint64(18)
	if moisture > 0 || e.farmlandMoistureLocked(world.BlockPos{X: pos.X, Y: pos.Y - 1, Z: pos.Z}) > 0 {
		chance = 6
	}
	if e.nextRandomTickValueLocked()%chance == 0 {
		e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.WheatCropBlockState(age+1))
	}
}
