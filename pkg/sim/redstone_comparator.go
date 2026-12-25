package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func (e *Engine) indexRedstoneComparatorStateLocked(dimension int, pos world.BlockPos, oldState, newState int32) {
	if dimension < 0 || dimension >= len(e.redstoneComparators) || oldState == newState {
		return
	}
	if !inventory.IsComparatorBlock(oldState) && !inventory.IsComparatorBlock(newState) {
		return
	}
	delete(e.comparatorTicks, redstoneRepeaterKey{dimension: dimension, position: pos})
	if _, _, _, _, ok := inventory.ComparatorStateProperties(newState); !ok {
		delete(e.redstoneComparators[dimension], pos)
		return
	}
	if e.redstoneComparators[dimension] == nil {
		e.redstoneComparators[dimension] = make(map[world.BlockPos]struct{})
	}
	e.redstoneComparators[dimension][pos] = struct{}{}
}

// Count capacity even when one half of a paired container has no entity yet.
// Traverse the live slot slices under the engine lock without copying bundles.
func comparatorContainerSignal(capacity int, groups ...[]inventory.ItemStack) int {
	fullness := 0.0
	for _, slots := range groups {
		for i := range slots {
			stack := &slots[i]
			if stack.ItemID <= inventory.ItemAir || stack.Count <= 0 {
				continue
			}
			limit := inventory.GetMaxStackSize(stack.ItemID)
			if limit <= 0 {
				limit = 64
			}
			fullness += min(float64(stack.Count)/float64(limit), 1)
		}
	}
	if capacity <= 0 || fullness == 0 {
		return 0
	}
	return 1 + int(14*fullness/float64(capacity))
}

func (e *Engine) comparatorInputPowerLocked(pos, toward world.BlockPos, rear bool) int {
	state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	if _, pose, _, _, isCopperGolemStatue := inventory.CopperGolemStatueStateProperties(state); isCopperGolemStatue && rear {
		return int(pose) + 1
	}
	if _, lit, _, isCopperBulb := inventory.CopperBulbStateProperties(state); isCopperBulb && rear && lit {
		return 15
	}
	if power, _, ok := inventory.RedstoneWireStateProperties(state); ok {
		return power
	}
	if !rear {
		if inventory.IsRepeaterBlock(state) || inventory.IsComparatorBlock(state) || state == 152 {
			return e.redstonePowerToLocked(state, pos, toward)
		}
		return 0
	}
	if level, ok := inventory.ComposterStateProperties(state); ok {
		return level
	}
	if bites, ok := inventory.CakeStateProperties(state); ok {
		return 14 - 2*bites
	}
	if state == inventory.ItemJukebox {
		return e.jukeboxComparatorOutputLocked(pos)
	}
	switch {
	case inventory.IsFurnaceBlock(state):
		if f := e.furnaces[FurnaceKey{Dimension: e.CurrentDimension, Position: pos}]; f != nil {
			return comparatorContainerSignal(3, []inventory.ItemStack{f.InputSlot, f.FuelSlot, f.OutputSlot})
		}
	case hopperEntityMatchesBlock(state):
		if hopper := e.hoppers[HopperKey{Dimension: e.CurrentDimension, Position: pos}]; hopper != nil {
			return comparatorContainerSignal(len(hopper.Slots), hopper.Slots[:])
		}
	case crafterEntityMatchesBlock(state):
		if crafter := e.crafters[CrafterKey{Dimension: e.CurrentDimension, Position: pos}]; crafter != nil {
			return comparatorContainerSignal(len(crafter.Slots), crafter.Slots[:])
		}
	case inventory.IsWoodShelfBlock(state):
		frontX, frontZ, ok := inventory.WoodShelfFrontFace(state)
		if !ok || toward.X-pos.X != -frontX || toward.Z-pos.Z != -frontZ {
			return 0
		}
		shelf := e.chests[ChestKey{Dimension: e.CurrentDimension, Position: pos}]
		if shelf == nil {
			return 0
		}
		strength := 0
		for slot := 0; slot < inventory.WoodShelfSlotCount; slot++ {
			if !shelf.Slots[slot].IsEmpty() {
				strength |= 1 << slot
			}
		}
		return strength
	case inventory.IsContainerBlock(state):
		if inventory.IsChiseledBookshelfBlock(state) {
			if shelf := e.chests[ChestKey{Dimension: e.CurrentDimension, Position: pos}]; shelf != nil &&
				shelf.LastInteractedSlot >= 0 && shelf.LastInteractedSlot < inventory.ChiseledBookshelfSlotCount {
				return shelf.LastInteractedSlot + 1
			}
			return 0
		}
		var first, second []inventory.ItemStack
		if chest := e.chests[ChestKey{Dimension: e.CurrentDimension, Position: pos}]; chest != nil {
			first = chest.Slots[:]
		}
		capacity := len(inventory.ChestBlockEntity{}.Slots)
		if partner, paired := pairedChestInChunks(e.World, pos); paired {
			capacity *= 2
			if chest := e.chests[ChestKey{Dimension: e.CurrentDimension, Position: partner}]; chest != nil {
				second = chest.Slots[:]
			}
		}
		return comparatorContainerSignal(capacity, first, second)
	}
	return e.redstonePowerToLocked(state, pos, toward)
}

func (e *Engine) comparatorOutputLocked(pos world.BlockPos, facing int, subtract bool) int {
	direction := redstoneWireDirections[facing]
	rear := world.BlockPos{X: pos.X - direction.X, Y: pos.Y, Z: pos.Z - direction.Z}
	input := e.comparatorInputPowerLocked(rear, pos, true)
	side := 0
	for _, sideFacing := range [...]int{(facing + 1) % 4, (facing + 3) % 4} {
		offset := redstoneWireDirections[sideFacing]
		sidePos := world.BlockPos{X: pos.X + offset.X, Y: pos.Y, Z: pos.Z + offset.Z}
		side = max(side, e.comparatorInputPowerLocked(sidePos, pos, false))
	}
	if subtract {
		return max(input-side, 0)
	}
	if input >= side {
		return input
	}
	return 0
}

func (e *Engine) tickRedstoneComparatorsLocked() {
	dimension := e.CurrentDimension
	if dimension < 0 || dimension >= len(e.redstoneComparators) || len(e.redstoneComparators[dimension]) == 0 {
		return
	}
	if e.comparatorTicks == nil {
		e.comparatorTicks = make(map[redstoneRepeaterKey]int64)
	}
	// Sample the entire network before applying due signals. Otherwise the
	// delay of a chain depends on the random iteration order of a Go map.
	type change struct {
		pos   world.BlockPos
		state int32
	}
	var changes []change
	for pos := range e.redstoneComparators[dimension] {
		key := redstoneRepeaterKey{dimension: dimension, position: pos}
		state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
		facing, subtract, powered, output, ok := inventory.ComparatorStateProperties(state)
		if !ok {
			delete(e.redstoneComparators[dimension], pos)
			delete(e.comparatorTicks, key)
			continue
		}
		desired := e.comparatorOutputLocked(pos, facing, subtract)
		if desired == output && powered == (desired > 0) {
			delete(e.comparatorTicks, key)
			continue
		}
		if due, pending := e.comparatorTicks[key]; !pending {
			e.comparatorTicks[key] = e.TickCount + 2
		} else if e.TickCount >= due {
			changes = append(changes, change{pos, inventory.ComparatorBlockState(facing, subtract, desired > 0, desired)})
		}
	}
	for _, change := range changes {
		e.setBlockLocked(change.pos.X, change.pos.Y, change.pos.Z, change.state)
	}
}

func (e *Engine) CycleComparatorMode(pos world.BlockPos) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	facing, subtract, powered, output, ok := inventory.ComparatorStateProperties(state)
	if !ok {
		return false
	}
	e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.ComparatorBlockState(facing, !subtract, powered, output))
	return true
}
