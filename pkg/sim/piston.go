package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

var pistonFacingOffsets = [...]world.BlockPos{
	{Y: -1}, {Y: 1}, {Z: -1}, {Z: 1}, {X: -1}, {X: 1},
}

func pistonPosition(pos world.BlockPos, facing inventory.PistonFacing, distance int32) world.BlockPos {
	offset := pistonFacingOffsets[facing]
	return world.BlockPos{X: pos.X + offset.X*distance, Y: pos.Y + offset.Y*distance, Z: pos.Z + offset.Z*distance}
}

func (e *Engine) indexPistonStateLocked(dimension int, pos world.BlockPos, state int32) {
	if dimension < 0 || dimension >= len(e.pistonBlocks) {
		return
	}
	if e.pistonBlocks[dimension] == nil {
		e.pistonBlocks[dimension] = make(map[world.BlockPos]struct{})
	}
	if _, _, _, ok := inventory.PistonStatePropertiesExtended(state); ok {
		e.pistonBlocks[dimension][pos] = struct{}{}
	} else {
		delete(e.pistonBlocks[dimension], pos)
	}
}

func (e *Engine) pistonPoweredLocked(pos world.BlockPos) bool {
	for _, offset := range pistonFacingOffsets {
		sourcePos := world.BlockPos{X: pos.X + offset.X, Y: pos.Y + offset.Y, Z: pos.Z + offset.Z}
		state := e.getBlockLocked(sourcePos.X, sourcePos.Y, sourcePos.Z)
		if power, _, wire := inventory.RedstoneWireStateProperties(state); wire && power > 0 {
			return true
		}
		if e.redstonePowerToLocked(state, sourcePos, pos) > 0 {
			return true
		}
	}
	return false
}

func pistonBlockMovable(state int32) bool {
	if state == inventory.ItemAir || !IsSolidBlock(state) {
		return inventory.IsReplaceableBlock(state) && state != inventory.ItemAir
	}
	if _, _, _, ok := inventory.PistonStatePropertiesExtended(state); ok {
		return false
	}
	if _, _, _, ok := inventory.PistonHeadStateProperties(state); ok {
		return false
	}
	if inventory.IsContainerBlock(state) || inventory.IsShulkerBoxBlock(state) {
		return false
	}
	itemID := inventory.BlockItemForState(state)
	if inventory.IsWoodSignBlock(state) || inventory.IsColoredBannerBlock(state) ||
		inventory.IsFurnaceBlock(state) || inventory.IsCampfireState(state) || state == inventory.ItemCampfire || state == inventory.ItemSoulCampfire ||
		itemID == inventory.ItemJukebox || itemID == inventory.ItemBeeNest || itemID == inventory.ItemBeehive {
		// These implemented blocks carry block-entity data that this actuator
		// path cannot move safely yet. Vanilla's piston can move some of them.
		return false
	}
	switch itemID {
	case 7, 49, 119, 120, 137, 209, 210, 211, 255:
		return false
	}
	return true
}

func (e *Engine) extendPistonLocked(pos world.BlockPos, itemID int32, facing inventory.PistonFacing) bool {
	front := pistonPosition(pos, facing, 1)
	blocks := make([]int32, 0, 12)
	for distance := int32(0); ; distance++ {
		at := pistonPosition(front, facing, distance)
		if !world.ValidBlockCoordinates(at.X, at.Y, at.Z) || e.World[at.ToChunkPos()] == nil {
			return false
		}
		state := e.getBlockLocked(at.X, at.Y, at.Z)
		if state == inventory.ItemAir || inventory.IsReplaceableBlock(state) {
			break
		}
		if len(blocks) == 12 || !pistonBlockMovable(state) {
			return false
		}
		blocks = append(blocks, state)
	}
	for index := len(blocks) - 1; index >= 0; index-- {
		at := pistonPosition(front, facing, int32(index+1))
		e.setBlockLocked(at.X, at.Y, at.Z, blocks[index])
	}
	e.setBlockLocked(front.X, front.Y, front.Z, inventory.PistonHeadBlockState(facing, itemID == inventory.ItemStickyPiston, false))
	e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.PistonBlockStateExtended(itemID, facing, true))
	return true
}

func (e *Engine) retractPistonLocked(pos world.BlockPos, itemID int32, facing inventory.PistonFacing) {
	front := pistonPosition(pos, facing, 1)
	if !world.ValidBlockCoordinates(front.X, front.Y, front.Z) || e.World[front.ToChunkPos()] == nil {
		return
	}
	pullFrom := pistonPosition(pos, facing, 2)
	if itemID == inventory.ItemStickyPiston && (!world.ValidBlockCoordinates(pullFrom.X, pullFrom.Y, pullFrom.Z) || e.World[pullFrom.ToChunkPos()] == nil) {
		return
	}
	e.setBlockLocked(front.X, front.Y, front.Z, inventory.ItemAir)
	if itemID == inventory.ItemStickyPiston {
		state := e.getBlockLocked(pullFrom.X, pullFrom.Y, pullFrom.Z)
		if state != inventory.ItemAir && pistonBlockMovable(state) {
			e.setBlockLocked(front.X, front.Y, front.Z, state)
			e.setBlockLocked(pullFrom.X, pullFrom.Y, pullFrom.Z, inventory.ItemAir)
		}
	}
	e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.PistonBlockStateExtended(itemID, facing, false))
}

func (e *Engine) tickPistonsLocked() {
	dimension := e.CurrentDimension
	if dimension < 0 || dimension >= len(e.pistonBlocks) || len(e.pistonBlocks[dimension]) == 0 {
		return
	}
	for pos := range e.pistonBlocks[dimension] {
		state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
		itemID, facing, extended, ok := inventory.PistonStatePropertiesExtended(state)
		if !ok {
			delete(e.pistonBlocks[dimension], pos)
			continue
		}
		powered := e.pistonPoweredLocked(pos)
		if powered && !extended {
			e.extendPistonLocked(pos, itemID, facing)
		} else if !powered && extended {
			e.retractPistonLocked(pos, itemID, facing)
		}
	}
}
