package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

var crafterCraftingManager = inventory.NewCraftingManager()

func (e *Engine) crafterPoweredLocked(pos world.BlockPos) bool {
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

// tickCraftersLocked fires one craft on the rising edge represented by the
// Java triggered block-state property. Holding power cannot repeatedly craft.
func (e *Engine) tickCraftersLocked() {
	dimension := e.CurrentDimension
	if dimension < 0 || dimension >= len(e.DimensionWorlds) {
		return
	}
	for key, crafter := range e.crafters {
		if key.Dimension != dimension || e.World[key.Position.ToChunkPos()] == nil {
			continue
		}
		state := e.getBlockLocked(key.Position.X, key.Position.Y, key.Position.Z)
		facing, triggered, ok := inventory.CrafterStateProperties(state)
		if !ok {
			delete(e.crafters, key)
			continue
		}
		powered := e.crafterPoweredLocked(key.Position)
		if powered && !triggered {
			e.setBlockLocked(key.Position.X, key.Position.Y, key.Position.Z, inventory.CrafterBlockState(facing, true))
			e.craftCrafterLocked(key.Position, facing, crafter)
		} else if !powered && triggered {
			e.setBlockLocked(key.Position.X, key.Position.Y, key.Position.Z, inventory.CrafterBlockState(facing, false))
		}
	}
}

func (e *Engine) craftCrafterLocked(pos world.BlockPos, facing inventory.CrafterFacing, crafter *inventory.CrafterBlockEntity) {
	if crafter == nil {
		return
	}
	output, remainders, ok := crafter.CraftOne(crafterCraftingManager)
	if !ok {
		return
	}
	offset := pistonFacingOffsets[facing]
	spawn := Vec3{
		X: float64(pos.X+offset.X) + .5,
		Y: float64(pos.Y+offset.Y) + .5,
		Z: float64(pos.Z+offset.Z) + .5,
	}
	velocity := Vec3{X: float64(offset.X) * .2, Y: float64(offset.Y)*.2 + .1, Z: float64(offset.Z) * .2}
	e.spawnItemDropStackLocked(output, spawn, velocity, .2)
	for _, remainder := range remainders {
		e.spawnItemDropStackLocked(remainder, spawn, velocity, .2)
	}
}
