package sim

import (
	"sort"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
	worldfluid "github.com/HUA503/minecraft-go/pkg/world/fluid"
)

const maxFluidTicksPerStep = 512

func (e *Engine) fluidTickDelay(dim int, lava bool) int64 {
	if !lava {
		return 5
	}
	if dim == 1 {
		return 10
	}
	return 30
}

func (e *Engine) scheduleFluidTickLocked(dim int, pos world.BlockPos) {
	if dim < 0 || dim >= len(e.fluidTicks) {
		return
	}
	lava, _, isFluid := inventory.FluidStateProperties(e.blockAtDimensionLocked(dim, pos))
	if !isFluid {
		delete(e.fluidTicks[dim], pos)
		return
	}
	due := e.TickCount + e.fluidTickDelay(dim, lava)
	if current, exists := e.fluidTicks[dim][pos]; !exists || due < current {
		e.fluidTicks[dim][pos] = due
	}
}

func (e *Engine) blockAtDimensionLocked(dim int, pos world.BlockPos) int32 {
	if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || dim < 0 || dim >= len(e.DimensionWorlds) {
		return 0
	}
	chunk := e.DimensionWorlds[dim][pos.ToChunkPos()]
	if chunk == nil {
		return 0
	}
	return chunk.GetBlock(pos.X, pos.Y, pos.Z)
}

func (e *Engine) scheduleFluidAtAndAroundLocked(dim int, pos world.BlockPos) {
	e.scheduleFluidTickLocked(dim, pos)
	for _, offset := range [6][3]int32{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}} {
		e.scheduleFluidTickLocked(dim, world.BlockPos{X: pos.X + offset[0], Y: pos.Y + offset[1], Z: pos.Z + offset[2]})
	}
}

// scheduleFluidChunkLocked restores transient fluid tick state after a chunk
// load. The caller must hold Engine.mu.
func (e *Engine) scheduleFluidChunkLocked(dim int, chunk *world.Chunk) {
	if dim < 0 || dim >= len(e.fluidTicks) || chunk == nil {
		return
	}
	for sectionIndex, section := range chunk.Sections {
		if section == nil || section.BlockStates == nil {
			continue
		}
		data := section.BlockStates.Data
		if capacity := section.BlockStates.Capacity; len(data) > capacity {
			data = data[:capacity]
		}
		baseY := int32((world.MinSectionY + sectionIndex) * 16)
		for index, state := range data {
			if _, _, ok := inventory.FluidStateProperties(state); !ok {
				continue
			}
			pos := world.BlockPos{
				X: chunk.Pos.X*world.ChunkWidth + int32(index&15),
				Y: baseY + int32(index>>8),
				Z: chunk.Pos.Z*world.ChunkWidth + int32((index>>4)&15),
			}
			e.scheduleFluidTickLocked(dim, pos)
		}
	}
}

func (e *Engine) tickFluidBlocksLocked() {
	dim := e.CurrentDimension
	if dim < 0 || dim >= len(e.fluidTicks) || len(e.fluidTicks[dim]) == 0 {
		return
	}
	type dueFluid struct {
		pos world.BlockPos
		due int64
	}
	due := make([]dueFluid, 0, len(e.fluidTicks[dim]))
	for pos, tick := range e.fluidTicks[dim] {
		if tick <= e.TickCount {
			due = append(due, dueFluid{pos: pos, due: tick})
		}
	}
	sort.Slice(due, func(i, j int) bool {
		if due[i].due != due[j].due {
			return due[i].due < due[j].due
		}
		if due[i].pos.Y != due[j].pos.Y {
			return due[i].pos.Y < due[j].pos.Y
		}
		if due[i].pos.Z != due[j].pos.Z {
			return due[i].pos.Z < due[j].pos.Z
		}
		return due[i].pos.X < due[j].pos.X
	})
	if len(due) > maxFluidTicksPerStep {
		due = due[:maxFluidTicksPerStep]
	}
	simulator := worldfluid.NewSimulator(
		func(x, y, z int32) int32 { return e.blockAtDimensionLocked(dim, world.BlockPos{X: x, Y: y, Z: z}) },
		func(x, y, z int32, state int32) {
			pos := world.BlockPos{X: x, Y: y, Z: z}
			if !world.ValidBlockCoordinates(x, y, z) || e.DimensionWorlds[dim][pos.ToChunkPos()] == nil {
				return
			}
			if dim == e.CurrentDimension {
				e.setBlockLocked(x, y, z, state)
				return
			}
			chunk := e.DimensionWorlds[dim][pos.ToChunkPos()]
			chunk.SetBlock(x, y, z, state)
			e.scheduleFluidAtAndAroundLocked(dim, pos)
			select {
			case e.Events <- WorldEvent{Type: "block_update", BlockPos: pos, BlockID: state}:
			default:
			}
		},
		blockHasFullTopSupport,
	)
	for _, tick := range due {
		if e.fluidTicks[dim][tick.pos] != tick.due {
			continue
		}
		delete(e.fluidTicks[dim], tick.pos)
		state := e.blockAtDimensionLocked(dim, tick.pos)
		lava, _, ok := inventory.FluidStateProperties(state)
		if !ok {
			continue
		}
		fluid := worldfluid.FluidWater
		if lava {
			fluid = worldfluid.FluidLava
		} else if simulator.CheckInfiniteWaterSource(tick.pos.X, tick.pos.Y, tick.pos.Z) {
			// The simulator writes through setBlockLocked, which reschedules this
			// source and its neighbors after the state changes.
			continue
		}
		simulator.SpreadStep(tick.pos.X, tick.pos.Y, tick.pos.Z, fluid)
		if e.blockAtDimensionLocked(dim, tick.pos) == state {
			e.scheduleFluidTickLocked(dim, tick.pos)
		}
	}
}

func blockHasFullTopSupport(blockID int32) bool {
	if !IsSolidBlock(blockID) {
		return false
	}
	boxes, hasShape := inventory.BlockCollisionBoxesAt(blockID, 0, 0, 0, nil)
	if !hasShape {
		return true
	}
	for _, box := range boxes {
		if box.MinX <= 0 && box.MaxX >= 1 && box.MinZ <= 0 && box.MaxZ >= 1 && box.MaxY >= 1 {
			return true
		}
	}
	return false
}
