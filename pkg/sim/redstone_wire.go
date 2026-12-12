package sim

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

var redstoneWireDirections = [...]world.BlockPos{
	{X: 0, Z: -1}, {X: 1}, {X: 0, Z: 1}, {X: -1},
}

type redstoneRepeaterKey struct {
	dimension int
	position  world.BlockPos
}

type redstoneRepeaterPending struct {
	powered bool
	dueTick int64
}

func (e *Engine) indexRedstoneWiresChunkLocked(dimension int, chunk *world.Chunk) {
	if dimension < 0 || dimension >= len(e.redstoneWires) || chunk == nil {
		return
	}
	if e.redstoneWires[dimension] == nil {
		e.redstoneWires[dimension] = make(map[world.BlockPos]struct{})
	}
	if e.redstoneRepeaters[dimension] == nil {
		e.redstoneRepeaters[dimension] = make(map[world.BlockPos]struct{})
	}
	if e.redstoneTargets[dimension] == nil {
		e.redstoneTargets[dimension] = make(map[world.BlockPos]struct{})
	}
	for pos := range e.redstoneWires[dimension] {
		if pos.ToChunkPos() == chunk.Pos {
			delete(e.redstoneWires[dimension], pos)
		}
	}
	for pos := range e.redstoneRepeaters[dimension] {
		if pos.ToChunkPos() == chunk.Pos {
			delete(e.redstoneRepeaters[dimension], pos)
		}
	}
	for pos := range e.redstoneTargets[dimension] {
		if pos.ToChunkPos() == chunk.Pos {
			delete(e.redstoneTargets[dimension], pos)
			delete(e.redstoneTargetTicks, redstoneRepeaterKey{dimension: dimension, position: pos})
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
					if inventory.IsRepeaterBlock(chunk.GetBlock(x, y, z)) && chunk.GetBlock(x, y, z) != inventory.ItemRepeater {
						e.redstoneRepeaters[dimension][world.BlockPos{X: x, Y: y, Z: z}] = struct{}{}
					}
					if inventory.IsTargetBlock(chunk.GetBlock(x, y, z)) {
						pos := world.BlockPos{X: x, Y: y, Z: z}
						e.redstoneTargets[dimension][pos] = struct{}{}
						if power, ok := inventory.TargetStatePower(chunk.GetBlock(x, y, z)); ok && power > 0 {
							e.redstoneTargetTicks[redstoneRepeaterKey{dimension: dimension, position: pos}] = e.TickCount + 1
						}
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

func (e *Engine) indexRedstoneRepeaterStateLocked(dimension int, pos world.BlockPos, oldState, newState int32) {
	if dimension < 0 || dimension >= len(e.redstoneRepeaters) || oldState == newState {
		return
	}
	if e.redstoneRepeaters[dimension] == nil {
		e.redstoneRepeaters[dimension] = make(map[world.BlockPos]struct{})
	}
	key := redstoneRepeaterKey{dimension: dimension, position: pos}
	if _, _, _, _, ok := inventory.RepeaterStateProperties(newState); ok {
		e.redstoneRepeaters[dimension][pos] = struct{}{}
		return
	}
	delete(e.redstoneRepeaters[dimension], pos)
	delete(e.redstoneRepeaterTicks, key)
}

func (e *Engine) indexRedstoneTargetStateLocked(dimension int, pos world.BlockPos, oldState, newState int32) {
	if dimension < 0 || dimension >= len(e.redstoneTargets) || oldState == newState {
		return
	}
	if e.redstoneTargets[dimension] == nil {
		e.redstoneTargets[dimension] = make(map[world.BlockPos]struct{})
	}
	key := redstoneRepeaterKey{dimension: dimension, position: pos}
	if inventory.IsTargetBlock(newState) {
		e.redstoneTargets[dimension][pos] = struct{}{}
		return
	}
	delete(e.redstoneTargets[dimension], pos)
	delete(e.redstoneTargetTicks, key)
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
	if inventory.IsLeverBlock(state) || inventory.IsButtonBlock(state) || inventory.IsPressurePlateBlock(state) || inventory.IsRepeaterBlock(state) || inventory.IsTargetBlock(state) {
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
	if power, ok := inventory.TargetStatePower(state); ok {
		return power
	}
	if _, _, _, powered, ok := inventory.RepeaterStateProperties(state); ok && powered {
		return 15
	}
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

func redstonePowerTo(state int32, source, target world.BlockPos) int {
	if facing, _, _, powered, ok := inventory.RepeaterStateProperties(state); ok {
		if !powered {
			return 0
		}
		direction := redstoneWireDirections[facing]
		if target == (world.BlockPos{X: source.X + direction.X, Y: source.Y, Z: source.Z + direction.Z}) {
			return 15
		}
		return 0
	}
	return redstoneSourcePower(state)
}

func (e *Engine) tickRedstoneRepeatersLocked() {
	dimension := e.CurrentDimension
	if dimension < 0 || dimension >= len(e.redstoneRepeaters) {
		return
	}
	if e.redstoneRepeaterTicks == nil {
		e.redstoneRepeaterTicks = make(map[redstoneRepeaterKey]redstoneRepeaterPending)
	}
	for pos := range e.redstoneRepeaters[dimension] {
		state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
		facing, delay, _, powered, ok := inventory.RepeaterStateProperties(state)
		if !ok {
			delete(e.redstoneRepeaters[dimension], pos)
			continue
		}
		key := redstoneRepeaterKey{dimension: dimension, position: pos}
		direction := redstoneWireDirections[facing]
		rear := world.BlockPos{X: pos.X - direction.X, Y: pos.Y, Z: pos.Z - direction.Z}
		input := redstonePowerTo(e.getBlockLocked(rear.X, rear.Y, rear.Z), rear, pos)
		if wirePower, _, isWire := inventory.RedstoneWireStateProperties(e.getBlockLocked(rear.X, rear.Y, rear.Z)); isWire && wirePower > input {
			input = wirePower
		}
		locked := false
		for _, sideIndex := range [...]int{(facing + 1) % 4, (facing + 3) % 4} {
			side := redstoneWireDirections[sideIndex]
			neighbor := e.getBlockLocked(pos.X+side.X, pos.Y, pos.Z+side.Z)
			if _, _, _, sidePowered, isRepeater := inventory.RepeaterStateProperties(neighbor); isRepeater && sidePowered {
				locked = true
				break
			}
		}
		if storedFacing, storedDelay, oldLocked, storedPower, _ := inventory.RepeaterStateProperties(state); oldLocked != locked {
			e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.RepeaterBlockState(storedFacing, storedDelay, locked, storedPower))
		}
		pending, hasPending := e.redstoneRepeaterTicks[key]
		if locked {
			delete(e.redstoneRepeaterTicks, key)
			continue
		}
		desired := input > 0
		if hasPending && pending.powered != desired {
			delete(e.redstoneRepeaterTicks, key)
			hasPending = false
		}
		if !hasPending && desired != powered {
			e.redstoneRepeaterTicks[key] = redstoneRepeaterPending{powered: desired, dueTick: e.TickCount + int64(delay*2)}
			continue
		}
		if hasPending && e.TickCount >= pending.dueTick {
			facing, delay, locked, _, _ := inventory.RepeaterStateProperties(e.getBlockLocked(pos.X, pos.Y, pos.Z))
			e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.RepeaterBlockState(facing, delay, locked, pending.powered))
			delete(e.redstoneRepeaterTicks, key)
		}
	}
}

func targetHitPower(hit RaycastResult) int {
	// Accuracy is measured on the two dimensions of the struck face. The
	// center yields 15 and the outer edge yields 1.
	dx := math.Abs(hit.HitPos.X - (float64(hit.BlockX) + .5))
	dy := math.Abs(hit.HitPos.Y - (float64(hit.BlockY) + .5))
	dz := math.Abs(hit.HitPos.Z - (float64(hit.BlockZ) + .5))
	switch {
	case hit.FaceX != 0:
		dx = 0
	case hit.FaceY != 0:
		dy = 0
	case hit.FaceZ != 0:
		dz = 0
	}
	accuracy := math.Max(dx, math.Max(dy, dz))
	power := 15 - int(math.Round(accuracy*28))
	if power < 1 {
		return 1
	}
	if power > 15 {
		return 15
	}
	return power
}

func (e *Engine) hitTargetBlockLocked(hit RaycastResult, durationTicks int64) bool {
	pos := world.BlockPos{X: hit.BlockX, Y: hit.BlockY, Z: hit.BlockZ}
	if !inventory.IsTargetBlock(e.getBlockLocked(pos.X, pos.Y, pos.Z)) {
		return false
	}
	if durationTicks < 1 {
		durationTicks = 1
	}
	e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.TargetBlockState(targetHitPower(hit)))
	e.redstoneTargetTicks[redstoneRepeaterKey{dimension: e.CurrentDimension, position: pos}] = e.TickCount + durationTicks
	e.refreshRedstoneLampsAroundTargetLocked(pos)
	return true
}

func (e *Engine) tickRedstoneTargetsLocked() {
	dimension := e.CurrentDimension
	if dimension < 0 || dimension >= len(e.redstoneTargets) {
		return
	}
	for pos := range e.redstoneTargets[dimension] {
		state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
		if !inventory.IsTargetBlock(state) {
			delete(e.redstoneTargets[dimension], pos)
			delete(e.redstoneTargetTicks, redstoneRepeaterKey{dimension: dimension, position: pos})
			continue
		}
		key := redstoneRepeaterKey{dimension: dimension, position: pos}
		due, pending := e.redstoneTargetTicks[key]
		if !pending || e.TickCount < due {
			continue
		}
		if power, ok := inventory.TargetStatePower(state); ok && power > 0 {
			e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.TargetBlockState(0))
		}
		delete(e.redstoneTargetTicks, key)
		e.refreshRedstoneLampsAroundTargetLocked(pos)
	}
}

func (e *Engine) refreshRedstoneLampsAroundTargetLocked(target world.BlockPos) {
	for _, offset := range [...]world.BlockPos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {Z: 1}, {Z: -1}} {
		lamp := world.BlockPos{X: target.X + offset.X, Y: target.Y + offset.Y, Z: target.Z + offset.Z}
		state := e.getBlockLocked(lamp.X, lamp.Y, lamp.Z)
		if state == 123 || state == 124 {
			e.refreshRedstoneLampLocked(lamp)
		}
	}
}

// CycleRepeaterDelay advances a repeater through its four vanilla delay settings.
func (e *Engine) CycleRepeaterDelay(pos world.BlockPos) bool {
	state := e.GetBlock(pos.X, pos.Y, pos.Z)
	facing, delay, locked, powered, ok := inventory.RepeaterStateProperties(state)
	if !ok {
		return false
	}
	return e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.RepeaterBlockState(facing, delay%4+1, locked, powered))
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
		e.updateRedstoneLampsLocked()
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
			sourcePos := world.BlockPos{X: pos.X + offset.X, Y: pos.Y + offset.Y, Z: pos.Z + offset.Z}
			sourceState := e.getBlockLocked(sourcePos.X, sourcePos.Y, sourcePos.Z)
			// Target blocks feed components, but deliberately do not energize dust.
			if inventory.IsTargetBlock(sourceState) {
				continue
			}
			if redstonePowerTo(sourceState, sourcePos, pos) > 0 {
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
	dimension := e.CurrentDimension
	if dimension < 0 || dimension >= len(e.redstoneWires) {
		return
	}
	lamps := make(map[world.BlockPos]struct{})
	for pos := range e.redstoneWires[dimension] {
		for _, offset := range [...]world.BlockPos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {Z: 1}, {Z: -1}} {
			lamp := world.BlockPos{X: pos.X + offset.X, Y: pos.Y + offset.Y, Z: pos.Z + offset.Z}
			state := e.getBlockLocked(lamp.X, lamp.Y, lamp.Z)
			if state == 123 || state == 124 {
				lamps[lamp] = struct{}{}
			}
		}
	}
	for pos := range e.redstoneRepeaters[dimension] {
		for _, offset := range [...]world.BlockPos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {Z: 1}, {Z: -1}} {
			lamp := world.BlockPos{X: pos.X + offset.X, Y: pos.Y + offset.Y, Z: pos.Z + offset.Z}
			state := e.getBlockLocked(lamp.X, lamp.Y, lamp.Z)
			if state == 123 || state == 124 {
				lamps[lamp] = struct{}{}
			}
		}
	}
	for pos := range e.redstoneTargets[dimension] {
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

func (e *Engine) refreshRedstoneLampsAroundRepeaterLocked(repeater world.BlockPos) {
	for _, offset := range [...]world.BlockPos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {Z: 1}, {Z: -1}} {
		lamp := world.BlockPos{X: repeater.X + offset.X, Y: repeater.Y + offset.Y, Z: repeater.Z + offset.Z}
		state := e.getBlockLocked(lamp.X, lamp.Y, lamp.Z)
		if state == 123 || state == 124 {
			e.refreshRedstoneLampLocked(lamp)
		}
	}
}

func (e *Engine) refreshRedstoneLampLocked(lamp world.BlockPos) {
	powered := false
	for _, offset := range [...]world.BlockPos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {Z: 1}, {Z: -1}} {
		sourcePos := world.BlockPos{X: lamp.X + offset.X, Y: lamp.Y + offset.Y, Z: lamp.Z + offset.Z}
		neighbor := e.getBlockLocked(sourcePos.X, sourcePos.Y, sourcePos.Z)
		if power, _, ok := inventory.RedstoneWireStateProperties(neighbor); ok && power > 0 {
			powered = true
			break
		}
		if redstonePowerTo(neighbor, sourcePos, lamp) > 0 {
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

func (e *Engine) removeUnsupportedRepeaters(support world.BlockPos) {
	pos := world.BlockPos{X: support.X, Y: support.Y + 1, Z: support.Z}
	if !inventory.IsRepeaterBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) || e.GetBlock(pos.X, pos.Y, pos.Z) == inventory.ItemRepeater {
		return
	}
	if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemAir) {
		return
	}
	e.mu.Lock()
	e.spawnItemDropLocked(inventory.ItemRepeater, 1, Vec3{X: float64(pos.X) + .5, Y: float64(pos.Y) + .5, Z: float64(pos.Z) + .5}, Vec3{Y: .18}, .2)
	e.mu.Unlock()
}
