package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

var redstoneWireDirections = [...]world.BlockPos{
	{X: 0, Z: -1}, {X: 1}, {X: 0, Z: 1}, {X: -1},
}

func (e *Engine) indexRedstoneWiresChunkLocked(dimension int, chunk *world.Chunk) {
	if dimension < 0 || dimension >= len(e.redstoneWires) || chunk == nil {
		return
	}
	if e.redstoneWires[dimension] == nil {
		e.redstoneWires[dimension] = make(map[world.BlockPos]struct{})
	}
	for pos := range e.redstoneWires[dimension] {
		if pos.ToChunkPos() == chunk.Pos {
			delete(e.redstoneWires[dimension], pos)
		}
	}
	for _, section := range chunk.Sections {
		if section == nil || section.NonAirCount == 0 {
			continue
		}
		baseY := int32((section.YIndex + world.MinSectionY) * 16)
		for localY := int32(0); localY < 16; localY++ {
			for localZ := int32(0); localZ < 16; localZ++ {
				for localX := int32(0); localX < 16; localX++ {
					x, y, z := chunk.Pos.X*16+localX, baseY+localY, chunk.Pos.Z*16+localZ
					if _, _, ok := inventory.RedstoneWireStateProperties(chunk.GetBlock(x, y, z)); ok {
						e.redstoneWires[dimension][world.BlockPos{X: x, Y: y, Z: z}] = struct{}{}
					}
				}
			}
		}
	}
	if dimension == e.CurrentDimension {
		positions := make([]world.BlockPos, 0)
		for pos := range e.redstoneWires[dimension] {
			chunkPos := pos.ToChunkPos()
			dx, dz := chunkPos.X-chunk.Pos.X, chunkPos.Z-chunk.Pos.Z
			if dx >= -1 && dx <= 1 && dz >= -1 && dz <= 1 {
				positions = append(positions, pos)
			}
		}
		for _, pos := range positions {
			e.refreshRedstoneWireConnectionsLocked(pos)
		}
	}
}

func (e *Engine) indexRedstoneWireStateLocked(dimension int, pos world.BlockPos, oldState, newState int32) {
	if dimension < 0 || dimension >= len(e.redstoneWires) || oldState == newState {
		return
	}
	if e.redstoneWires[dimension] == nil {
		e.redstoneWires[dimension] = make(map[world.BlockPos]struct{})
	}
	if inventory.IsRedstoneWire(newState) && newState != inventory.ItemRedstoneDust {
		e.redstoneWires[dimension][pos] = struct{}{}
	} else {
		delete(e.redstoneWires[dimension], pos)
	}
}

func (e *Engine) refreshRedstoneWireConnectionsLocked(changed world.BlockPos) {
	positions := [5]world.BlockPos{changed}
	for index, direction := range redstoneWireDirections {
		positions[index+1] = world.BlockPos{X: changed.X + direction.X, Y: changed.Y, Z: changed.Z + direction.Z}
	}
	for _, pos := range positions {
		state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
		power, _, ok := inventory.RedstoneWireStateProperties(state)
		if !ok {
			continue
		}
		connections := [4]int{}
		for index, direction := range redstoneWireDirections {
			neighbor := e.getBlockLocked(pos.X+direction.X, pos.Y, pos.Z+direction.Z)
			if inventory.IsRedstoneWire(neighbor) || redstoneConnectsTo(neighbor) {
				connections[index] = inventory.RedstoneWireConnectionSide
				continue
			}
			if IsSolidBlock(neighbor) && inventory.IsRedstoneWire(e.getBlockLocked(pos.X+direction.X, pos.Y+1, pos.Z+direction.Z)) {
				connections[index] = inventory.RedstoneWireConnectionUp
				continue
			}
			if !IsSolidBlock(neighbor) && inventory.IsRedstoneWire(e.getBlockLocked(pos.X+direction.X, pos.Y-1, pos.Z+direction.Z)) {
				connections[index] = inventory.RedstoneWireConnectionSide
			}
		}
		next := inventory.RedstoneWireBlockState(power, connections)
		if next != state {
			e.setBlockLocked(pos.X, pos.Y, pos.Z, next)
		}
	}
}

func redstoneConnectsTo(state int32) bool {
	if inventory.IsLeverBlock(state) || inventory.IsButtonBlock(state) || inventory.IsPressurePlateBlock(state) {
		return true
	}
	switch state {
	case 50, 75, 76, 123, 124, 152, 331:
		return true
	default:
		return false
	}
}

func redstoneSourcePower(state int32) int {
	if _, _, powered, ok := inventory.LeverStateProperties(state); ok && powered {
		return 15
	}
	if _, _, powered, ok := inventory.ButtonStateProperties(state); ok && powered {
		return 15
	}
	if item, powered, ok := inventory.PressurePlateStateProperties(state); ok && powered {
		if inventory.IsWeightedPressurePlate(item) {
			return inventory.PressurePlateSignalStrength(state)
		}
		return 15
	}
	switch state {
	case 76, 152:
		return 15
	default:
		return 0
	}
}

func (e *Engine) redstoneWireNeighborsLocked(pos world.BlockPos) []world.BlockPos {
	neighbors := make([]world.BlockPos, 0, 4)
	for _, direction := range redstoneWireDirections {
		x, z := pos.X+direction.X, pos.Z+direction.Z
		sameLevel := world.BlockPos{X: x, Y: pos.Y, Z: z}
		if inventory.IsRedstoneWire(e.getBlockLocked(sameLevel.X, sameLevel.Y, sameLevel.Z)) {
			neighbors = append(neighbors, sameLevel)
			continue
		}
		adjacent := e.getBlockLocked(x, pos.Y, z)
		above := world.BlockPos{X: x, Y: pos.Y + 1, Z: z}
		if IsSolidBlock(adjacent) && inventory.IsRedstoneWire(e.getBlockLocked(above.X, above.Y, above.Z)) {
			neighbors = append(neighbors, above)
			continue
		}
		below := world.BlockPos{X: x, Y: pos.Y - 1, Z: z}
		if !IsSolidBlock(adjacent) && inventory.IsRedstoneWire(e.getBlockLocked(below.X, below.Y, below.Z)) {
			neighbors = append(neighbors, below)
		}
	}
	return neighbors
}

func (e *Engine) tickRedstoneWiresLocked() {
	dimension := e.CurrentDimension
	if dimension < 0 || dimension >= len(e.redstoneWires) || len(e.redstoneWires[dimension]) == 0 {
		return
	}
	powers := make(map[world.BlockPos]int, len(e.redstoneWires[dimension]))
	type queuedWire struct {
		pos   world.BlockPos
		power int
	}
	queue := make([]queuedWire, 0, len(e.redstoneWires[dimension]))
	for pos := range e.redstoneWires[dimension] {
		if !inventory.IsRedstoneWire(e.getBlockLocked(pos.X, pos.Y, pos.Z)) {
			delete(e.redstoneWires[dimension], pos)
			continue
		}
		powered := false
		for _, offset := range [...]world.BlockPos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {Z: 1}, {Z: -1}} {
			if redstoneSourcePower(e.getBlockLocked(pos.X+offset.X, pos.Y+offset.Y, pos.Z+offset.Z)) > 0 {
				powered = true
				break
			}
		}
		if powered {
			powers[pos] = 15
			queue = append(queue, queuedWire{pos: pos, power: 15})
		}
	}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if current.power <= 1 {
			continue
		}
		for _, next := range e.redstoneWireNeighborsLocked(current.pos) {
			power := current.power - 1
			if power > powers[next] {
				powers[next] = power
				queue = append(queue, queuedWire{pos: next, power: power})
			}
		}
	}
	for pos := range e.redstoneWires[dimension] {
		state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
		_, connections, ok := inventory.RedstoneWireStateProperties(state)
		if !ok {
			continue
		}
		next := inventory.RedstoneWireBlockState(powers[pos], connections)
		if next != state {
			e.setBlockLocked(pos.X, pos.Y, pos.Z, next)
		}
	}
	e.updateRedstoneLampsLocked()
}

func (e *Engine) updateRedstoneLampsLocked() {
	lamps := make(map[world.BlockPos]struct{})
	for pos := range e.redstoneWires[e.CurrentDimension] {
		for _, offset := range [...]world.BlockPos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {Z: 1}, {Z: -1}} {
			lamp := world.BlockPos{X: pos.X + offset.X, Y: pos.Y + offset.Y, Z: pos.Z + offset.Z}
			state := e.getBlockLocked(lamp.X, lamp.Y, lamp.Z)
			if state == 123 || state == 124 {
				lamps[lamp] = struct{}{}
			}
		}
	}
	for lamp := range lamps {
		e.refreshRedstoneLampLocked(lamp)
	}
}

func (e *Engine) refreshRedstoneLampsAroundWireLocked(wire world.BlockPos) {
	for _, offset := range [...]world.BlockPos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {Z: 1}, {Z: -1}} {
		lamp := world.BlockPos{X: wire.X + offset.X, Y: wire.Y + offset.Y, Z: wire.Z + offset.Z}
		state := e.getBlockLocked(lamp.X, lamp.Y, lamp.Z)
		if state == 123 || state == 124 {
			e.refreshRedstoneLampLocked(lamp)
		}
	}
}

func (e *Engine) refreshRedstoneLampLocked(lamp world.BlockPos) {
	powered := false
	for _, offset := range [...]world.BlockPos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {Z: 1}, {Z: -1}} {
		neighbor := e.getBlockLocked(lamp.X+offset.X, lamp.Y+offset.Y, lamp.Z+offset.Z)
		if power, _, ok := inventory.RedstoneWireStateProperties(neighbor); ok && power > 0 {
			powered = true
			break
		}
	}
	state := e.getBlockLocked(lamp.X, lamp.Y, lamp.Z)
	if powered && state == 123 {
		e.setBlockLocked(lamp.X, lamp.Y, lamp.Z, 124)
	} else if !powered && state == 124 {
		e.setBlockLocked(lamp.X, lamp.Y, lamp.Z, 123)
	}
}

func (e *Engine) removeUnsupportedRedstoneWire(support world.BlockPos) {
	pos := world.BlockPos{X: support.X, Y: support.Y + 1, Z: support.Z}
	if _, _, ok := inventory.RedstoneWireStateProperties(e.GetBlock(pos.X, pos.Y, pos.Z)); !ok {
		return
	}
	if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemAir) {
		return
	}
	e.mu.Lock()
	e.spawnItemDropLocked(inventory.ItemRedstoneDust, 1, Vec3{X: float64(pos.X) + .5, Y: float64(pos.Y) + .5, Z: float64(pos.Z) + .5}, Vec3{Y: .18}, .2)
	e.mu.Unlock()
}
