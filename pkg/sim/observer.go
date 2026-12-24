package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// notifyObserversOfBlockChangeLocked starts a short observer pulse if the
// changed block is directly behind a loaded observer.
func (e *Engine) notifyObserversOfBlockChangeLocked(changed world.BlockPos) {
	dimension := e.CurrentDimension
	if dimension < 0 || dimension >= len(e.observerPoweredUntil) {
		return
	}
	for facing, offset := range pistonFacingOffsets {
		observerPos := world.BlockPos{X: changed.X - offset.X, Y: changed.Y - offset.Y, Z: changed.Z - offset.Z}
		if e.World[observerPos.ToChunkPos()] == nil {
			continue
		}
		state := e.getBlockLocked(observerPos.X, observerPos.Y, observerPos.Z)
		observerFacing, _, ok := inventory.ObserverStateProperties(state)
		if !ok || observerFacing != inventory.ObserverFacing(facing) {
			continue
		}
		e.observerActivationAt[dimension][observerPos] = e.TickCount + 1
	}
}

func (e *Engine) tickObserversLocked() {
	dimension := e.CurrentDimension
	if dimension < 0 || dimension >= len(e.observerPoweredUntil) {
		return
	}
	for pos, activationTick := range e.observerActivationAt[dimension] {
		if e.World[pos.ToChunkPos()] == nil {
			delete(e.observerActivationAt[dimension], pos)
			continue
		}
		if e.TickCount < activationTick {
			continue
		}
		state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
		facing, powered, ok := inventory.ObserverStateProperties(state)
		if ok && !powered {
			e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.ObserverBlockState(facing, true))
			e.observerPoweredUntil[dimension][pos] = e.TickCount + 2
		}
		delete(e.observerActivationAt[dimension], pos)
	}
	for pos, releaseTick := range e.observerPoweredUntil[dimension] {
		if e.World[pos.ToChunkPos()] == nil {
			delete(e.observerPoweredUntil[dimension], pos)
			continue
		}
		if e.TickCount < releaseTick {
			continue
		}
		state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
		facing, powered, ok := inventory.ObserverStateProperties(state)
		if ok && powered {
			e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.ObserverBlockState(facing, false))
		}
		delete(e.observerPoweredUntil[dimension], pos)
	}
}
