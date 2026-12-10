package sim

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func (e *Engine) tiltBigDripleafUnderEntityLocked(position, previous Vec3, radius float64) {
	if !validPlayerKinematics(position, 0, 0) || !validPlayerKinematics(previous, 0, 0) || math.IsNaN(radius) || math.IsInf(radius, 0) || radius <= 0 || radius > 4 {
		return
	}
	feetBlockY := int32(math.Floor(position.Y))
	for blockY := feetBlockY - 1; blockY <= feetBlockY; blockY++ {
		if position.Y < float64(blockY)+0.85 || position.Y > float64(blockY)+1.35 {
			continue
		}
		for blockZ := int32(math.Floor(position.Z - radius)); blockZ <= int32(math.Floor(position.Z+radius-1e-6)); blockZ++ {
			for blockX := int32(math.Floor(position.X - radius)); blockX <= int32(math.Floor(position.X+radius-1e-6)); blockX++ {
				if entityOverlapsBigDripleafTop(previous, radius, blockX, blockY, blockZ) {
					continue
				}
				state := e.getBlockLocked(blockX, blockY, blockZ)
				facing, tilt, waterlogged, ok := inventory.BigDripleafHeadStateProperties(state)
				if !ok || tilt != inventory.BigDripleafTiltNone {
					continue
				}
				pos := world.BlockPos{X: blockX, Y: blockY, Z: blockZ}
				e.setBlockLocked(blockX, blockY, blockZ, inventory.BigDripleafHeadBlockState(facing, inventory.BigDripleafTiltUnstable, waterlogged))
				if e.bigDripleafTiltAt == nil {
					e.bigDripleafTiltAt = make(map[bigDripleafRuntimeKey]int64)
				}
				e.bigDripleafTiltAt[bigDripleafRuntimeKey{Dimension: e.CurrentDimension, Position: pos}] = e.TickCount + 10
				return
			}
		}
	}
}

func entityOverlapsBigDripleafTop(position Vec3, radius float64, blockX, blockY, blockZ int32) bool {
	return position.Y >= float64(blockY)+0.85 && position.Y <= float64(blockY)+1.35 &&
		position.X+radius > float64(blockX) && position.X-radius < float64(blockX+1) &&
		position.Z+radius > float64(blockZ) && position.Z-radius < float64(blockZ+1)
}

func (e *Engine) tiltBigDripleafForEntityMove(previous, position Vec3, radius float64) {
	e.mu.Lock()
	e.tiltBigDripleafUnderEntityLocked(position, previous, radius)
	e.mu.Unlock()
}

func (e *Engine) tickBigDripleafTiltsLocked() {
	for key, nextTick := range e.bigDripleafTiltAt {
		if key.Dimension != e.CurrentDimension || e.World[key.Position.ToChunkPos()] == nil {
			continue
		}
		if e.TickCount < nextTick {
			continue
		}
		pos := key.Position
		facing, tilt, waterlogged, ok := inventory.BigDripleafHeadStateProperties(e.getBlockLocked(pos.X, pos.Y, pos.Z))
		if !ok {
			delete(e.bigDripleafTiltAt, key)
			continue
		}
		switch tilt {
		case inventory.BigDripleafTiltUnstable:
			e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.BigDripleafHeadBlockState(facing, inventory.BigDripleafTiltPartial, waterlogged))
			e.bigDripleafTiltAt[key] = e.TickCount + 10
		case inventory.BigDripleafTiltPartial:
			e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.BigDripleafHeadBlockState(facing, inventory.BigDripleafTiltFull, waterlogged))
			e.bigDripleafTiltAt[key] = e.TickCount + 10
		case inventory.BigDripleafTiltFull:
			e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.BigDripleafHeadBlockState(facing, inventory.BigDripleafTiltNone, waterlogged))
			delete(e.bigDripleafTiltAt, key)
		default:
			delete(e.bigDripleafTiltAt, key)
		}
	}
}

func (e *Engine) clearBigDripleafTiltSchedule(pos world.BlockPos) {
	e.mu.Lock()
	delete(e.bigDripleafTiltAt, bigDripleafRuntimeKey{Dimension: e.CurrentDimension, Position: pos})
	e.mu.Unlock()
}

func (e *Engine) scheduleBigDripleafTiltChunkLocked(dimension int, chunk *world.Chunk) {
	if chunk == nil || dimension < 0 || dimension >= len(e.DimensionWorlds) {
		return
	}
	if e.bigDripleafTiltAt == nil {
		e.bigDripleafTiltAt = make(map[bigDripleafRuntimeKey]int64)
	}
	for sectionIndex, section := range chunk.Sections {
		if section == nil || section.NonAirCount == 0 || section.BlockStates == nil {
			continue
		}
		sectionY := int32(sectionIndex + world.MinSectionY)
		for blockIndex, state := range section.BlockStates.Data {
			_, tilt, _, ok := inventory.BigDripleafHeadStateProperties(state)
			if !ok || tilt == inventory.BigDripleafTiltNone {
				continue
			}
			pos := world.BlockPos{
				X: chunk.Pos.X*16 + int32(blockIndex&15),
				Y: sectionY*16 + int32((blockIndex>>8)&15),
				Z: chunk.Pos.Z*16 + int32((blockIndex>>4)&15),
			}
			key := bigDripleafRuntimeKey{Dimension: dimension, Position: pos}
			if _, exists := e.bigDripleafTiltAt[key]; !exists {
				e.bigDripleafTiltAt[key] = e.TickCount + 10
			}
		}
	}
}

// UseBoneMealOnDripleaf grows a small dripleaf into a 2–5 block tall big
// dripleaf, or grows an existing big dripleaf by one stem block.
func (e *Engine) UseBoneMealOnDripleaf(playerID int32, pos world.BlockPos) ([]world.BlockPos, bool) {
	if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return nil, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil || e.CurrentDimension != 0 || e.World[pos.ToChunkPos()] == nil {
		return nil, false
	}
	slot := player.Inventory.SelectedHotbar
	if slot < 0 || slot >= len(player.Inventory.Slots) {
		return nil, false
	}
	selected := &player.Inventory.Slots[slot]
	if selected.ItemID != inventory.ItemBoneMeal || (player.GameMode != 1 && selected.Count < 1) {
		return nil, false
	}
	state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	if _, _, _, _, small := inventory.SmallDripleafStateProperties(state); small {
		return e.growSmallDripleafLocked(player, selected, pos, state)
	}
	if _, _, _, head := inventory.BigDripleafHeadStateProperties(state); head {
		return e.growBigDripleafLocked(player, selected, pos, state)
	}
	return nil, false
}

func (e *Engine) growSmallDripleafLocked(player *PlayerEntity, selected *inventory.ItemStack, target world.BlockPos, raw int32) ([]world.BlockPos, bool) {
	_, facing, upper, _, ok := inventory.SmallDripleafStateProperties(raw)
	if !ok {
		return nil, false
	}
	lower := target
	if upper {
		lower.Y--
	}
	if lower.Y <= world.MinWorldY || lower.Y+1 > world.MaxWorldY || e.World[lower.ToChunkPos()] == nil {
		return nil, false
	}
	_, lowerFacing, lowerUpper, lowerWet, lowerOK := inventory.SmallDripleafStateProperties(e.getBlockLocked(lower.X, lower.Y, lower.Z))
	_, upperFacing, upperHalf, _, upperOK := inventory.SmallDripleafStateProperties(e.getBlockLocked(lower.X, lower.Y+1, lower.Z))
	if !lowerOK || !upperOK || lowerUpper || !upperHalf || lowerFacing != facing || upperFacing != facing ||
		!inventory.SmallDripleafCanStay(e.getBlockLocked(lower.X, lower.Y-1, lower.Z), lowerWet) {
		return nil, false
	}
	height := 2 + int(e.nextRandomTickValueLocked()%4)
	maxHeight := int(world.MaxWorldY - lower.Y + 1)
	if height > maxHeight {
		height = maxHeight
	}
	for height > 0 {
		fits := true
		for dy := int32(0); dy < int32(height); dy++ {
			block := e.getBlockLocked(lower.X, lower.Y+dy, lower.Z)
			if dy < 2 && inventory.IsSmallDripleaf(block) {
				continue
			}
			if !inventory.IsReplaceableBlock(block) {
				fits = false
				break
			}
		}
		if fits {
			break
		}
		height--
	}
	if height < 2 {
		return nil, false
	}
	changed := make([]world.BlockPos, 0, height+2)
	for dy := int32(0); dy < int32(height); dy++ {
		blockPos := world.BlockPos{X: lower.X, Y: lower.Y + dy, Z: lower.Z}
		old := e.getBlockLocked(blockPos.X, blockPos.Y, blockPos.Z)
		waterlogged := inventory.IsWaterBlock(old)
		if _, _, _, plantWaterlogged, plantState := inventory.SmallDripleafStateProperties(old); plantState {
			waterlogged = plantWaterlogged
		}
		if dy == 0 || dy < int32(height)-1 {
			e.setBlockLocked(blockPos.X, blockPos.Y, blockPos.Z, inventory.BigDripleafStemBlockState(facing, waterlogged))
		} else {
			e.setBlockLocked(blockPos.X, blockPos.Y, blockPos.Z, inventory.BigDripleafHeadBlockState(facing, inventory.BigDripleafTiltNone, waterlogged))
		}
		changed = append(changed, blockPos)
	}
	if player.GameMode != 1 {
		consumeBoneMeal(selected)
	}
	return changed, true
}

func (e *Engine) growBigDripleafLocked(player *PlayerEntity, selected *inventory.ItemStack, head world.BlockPos, state int32) ([]world.BlockPos, bool) {
	facing, tilt, waterlogged, ok := inventory.BigDripleafHeadStateProperties(state)
	if !ok || tilt != inventory.BigDripleafTiltNone || head.Y >= world.MaxWorldY {
		return nil, false
	}
	above := world.BlockPos{X: head.X, Y: head.Y + 1, Z: head.Z}
	if !world.ValidBlockCoordinates(above.X, above.Y, above.Z) || e.World[above.ToChunkPos()] == nil {
		return nil, false
	}
	replaced := e.getBlockLocked(above.X, above.Y, above.Z)
	if !inventory.IsReplaceableBlock(replaced) {
		return nil, false
	}
	stemState := inventory.BigDripleafStemBlockState(facing, waterlogged)
	headState := inventory.BigDripleafHeadBlockState(facing, inventory.BigDripleafTiltNone, inventory.IsWaterBlock(replaced))
	e.setBlockLocked(head.X, head.Y, head.Z, stemState)
	e.setBlockLocked(above.X, above.Y, above.Z, headState)
	if player.GameMode != 1 {
		consumeBoneMeal(selected)
	}
	return []world.BlockPos{head, above}, true
}

func consumeBoneMeal(selected *inventory.ItemStack) {
	selected.Count--
	if selected.Count <= 0 {
		*selected = inventory.ItemStack{}
	}
}
