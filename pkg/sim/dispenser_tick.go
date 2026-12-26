package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func (e *Engine) dispenserPoweredLocked(pos world.BlockPos) bool {
	for _, offset := range pistonFacingOffsets {
		source := world.BlockPos{X: pos.X + offset.X, Y: pos.Y + offset.Y, Z: pos.Z + offset.Z}
		state := e.getBlockLocked(source.X, source.Y, source.Z)
		if wirePower, _, isWire := inventory.RedstoneWireStateProperties(state); isWire && wirePower > 0 {
			return true
		}
		if e.redstonePowerToLocked(state, source, pos) > 0 {
			return true
		}
	}
	return false
}

// tickDispensersLocked dispenses once on a powered rising edge. The base item
// ejection path applies to ordinary items; projectile, bucket, spawn-egg and
// block-placement behaviors are tracked as separate parity work.
func (e *Engine) tickDispensersLocked() {
	dimension := e.CurrentDimension
	if dimension < 0 || dimension >= len(e.DimensionWorlds) {
		return
	}
	for key, container := range e.chests {
		if key.Dimension != dimension || e.World[key.Position.ToChunkPos()] == nil || container == nil {
			continue
		}
		state := e.getBlockLocked(key.Position.X, key.Position.Y, key.Position.Z)
		facing, triggered, ok := inventory.DispenserStateProperties(state)
		if !ok {
			continue
		}
		powered := e.dispenserPoweredLocked(key.Position)
		if !powered && triggered {
			e.setBlockLocked(key.Position.X, key.Position.Y, key.Position.Z, inventory.DispenserBlockState(facing, false))
			continue
		}
		if !powered || triggered {
			continue
		}
		e.setBlockLocked(key.Position.X, key.Position.Y, key.Position.Z, inventory.DispenserBlockState(facing, true))
		selectedSlot := -1
		nonEmpty := 0
		for slot := 0; slot < 9 && slot < len(container.Slots); slot++ {
			if !container.Slots[slot].IsEmpty() {
				nonEmpty++
				if e.nextRandomTickValueLocked()%uint64(nonEmpty) == 0 {
					selectedSlot = slot
				}
			}
		}
		if selectedSlot < 0 {
			continue
		}
		stack := container.Slots[selectedSlot]
		stack.Count = 1
		offset := pistonFacingOffsets[facing]
		output := Vec3{
			X: float64(key.Position.X+offset.X) + .5,
			Y: float64(key.Position.Y+offset.Y) + .5,
			Z: float64(key.Position.Z+offset.Z) + .5,
		}
		velocity := Vec3{X: float64(offset.X) * .2, Y: float64(offset.Y)*.2 + .1, Z: float64(offset.Z) * .2}
		spawned := false
		if stack.ItemID == inventory.ItemWindCharge {
			windVelocity := Vec3{X: float64(offset.X) * 1.1, Y: float64(offset.Y)*1.1 + .15, Z: float64(offset.Z) * 1.1}
			spawned = e.spawnWindChargeProjectileLocked(0, output, windVelocity) != nil
		} else {
			spawned = e.spawnItemDropStackLocked(stack, output, velocity, .1) != nil
		}
		if spawned {
			container.Slots[selectedSlot].Count--
			if container.Slots[selectedSlot].Count <= 0 {
				container.Slots[selectedSlot] = inventory.ItemStack{}
			}
			e.markChunkDirtyLocked(key.Dimension, key.Position)
		}
	}
}
