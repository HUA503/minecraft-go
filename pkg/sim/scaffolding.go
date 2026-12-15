package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

type unsupportedScaffolding struct {
	pos  world.BlockPos
	item int32
}

// updateScaffoldingNetwork recalculates distance/bottom after a neighboring
// block changes. It mirrors the directed support rules: sturdy floor blocks
// seed distance zero, horizontal scaffolding adds one, and an upper block
// inherits distance from scaffolding directly below it.
func (e *Engine) updateScaffoldingNetwork(changed world.BlockPos) []unsupportedScaffolding {
	seeds := []world.BlockPos{
		{X: changed.X, Y: changed.Y - 1, Z: changed.Z},
		{X: changed.X, Y: changed.Y + 1, Z: changed.Z},
		{X: changed.X + 1, Y: changed.Y, Z: changed.Z},
		{X: changed.X - 1, Y: changed.Y, Z: changed.Z},
		{X: changed.X, Y: changed.Y, Z: changed.Z + 1},
		{X: changed.X, Y: changed.Y, Z: changed.Z - 1},
	}
	positions := make([]world.BlockPos, 0, len(seeds))
	queued := make(map[world.BlockPos]struct{}, len(seeds))
	for _, seed := range seeds {
		if !world.ValidBlockCoordinates(seed.X, seed.Y, seed.Z) || !inventory.IsScaffolding(e.GetBlock(seed.X, seed.Y, seed.Z)) {
			continue
		}
		if _, exists := queued[seed]; !exists {
			queued[seed] = struct{}{}
			positions = append(positions, seed)
		}
	}
	for index := 0; index < len(positions); index++ {
		pos := positions[index]
		neighbors := [...]world.BlockPos{
			{X: pos.X, Y: pos.Y + 1, Z: pos.Z},
			{X: pos.X + 1, Y: pos.Y, Z: pos.Z},
			{X: pos.X - 1, Y: pos.Y, Z: pos.Z},
			{X: pos.X, Y: pos.Y, Z: pos.Z + 1},
			{X: pos.X, Y: pos.Y, Z: pos.Z - 1},
		}
		for _, next := range neighbors {
			if !world.ValidBlockCoordinates(next.X, next.Y, next.Z) || !inventory.IsScaffolding(e.GetBlock(next.X, next.Y, next.Z)) {
				continue
			}
			if _, exists := queued[next]; !exists {
				queued[next] = struct{}{}
				positions = append(positions, next)
			}
		}
	}
	if len(positions) == 0 {
		return nil
	}

	const unreachable = 8
	distance := make(map[world.BlockPos]int, len(positions))
	queue := make([]world.BlockPos, 0, len(positions))
	for _, pos := range positions {
		below := e.GetBlock(pos.X, pos.Y-1, pos.Z)
		if !inventory.IsScaffolding(below) && IsSolidBlock(below) {
			distance[pos] = 0
			queue = append(queue, pos)
		} else {
			distance[pos] = unreachable
		}
	}
	// Relax from actual supports only. Distances are monotonic and bounded by
	// seven, so each block enters the queue only when a shorter path is found.
	for head := 0; head < len(queue); head++ {
		pos := queue[head]
		d := distance[pos]
		if d > 6 {
			continue
		}
		for _, edge := range []struct {
			dx, dy, dz int32
			cost       int
		}{{1, 0, 0, 1}, {-1, 0, 0, 1}, {0, 0, 1, 1}, {0, 0, -1, 1}, {0, 1, 0, 0}} {
			next := world.BlockPos{X: pos.X + edge.dx, Y: pos.Y + edge.dy, Z: pos.Z + edge.dz}
			if _, exists := queued[next]; !exists {
				continue
			}
			candidate := d + edge.cost
			if candidate < distance[next] {
				distance[next] = candidate
				queue = append(queue, next)
			}
		}
	}

	drops := make([]unsupportedScaffolding, 0)
	for _, pos := range positions {
		state := e.GetBlock(pos.X, pos.Y, pos.Z)
		if !inventory.IsScaffolding(state) {
			continue
		}
		d, bottom, waterlogged, valid := inventory.ScaffoldingStateProperties(state)
		if !valid {
			d, bottom, waterlogged = 0, true, false
		}
		nextDistance := distance[pos]
		if nextDistance > 6 {
			replacement := int32(inventory.ItemAir)
			if waterlogged {
				replacement = inventory.FluidBlockState(false, 0)
			}
			if e.SetBlockChecked(pos.X, pos.Y, pos.Z, replacement) {
				drops = append(drops, unsupportedScaffolding{pos: pos, item: inventory.ItemScaffolding})
			}
			continue
		}
		newBottom := !inventory.IsScaffolding(e.GetBlock(pos.X, pos.Y-1, pos.Z))
		if d != nextDistance || bottom != newBottom {
			_ = e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ScaffoldingState(nextDistance, newBottom, waterlogged))
		}
	}
	return drops
}

func (e *Engine) giveScaffoldingDrops(playerID int32, drops []unsupportedScaffolding, collect bool) {
	for _, drop := range drops {
		e.mu.Lock()
		if collect {
			e.giveItemOrDropLocked(playerID, drop.item, 1, drop.pos)
		} else {
			e.spawnItemDropLocked(drop.item, 1,
				Vec3{X: float64(drop.pos.X) + 0.5, Y: float64(drop.pos.Y) + 0.5, Z: float64(drop.pos.Z) + 0.5}, Vec3{Y: 0.18}, 0.2)
		}
		e.mu.Unlock()
	}
}
