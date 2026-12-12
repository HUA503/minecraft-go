package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

type unsupportedSignDrop struct {
	position world.BlockPos
	itemID   int32
}

func (e *Engine) removeUnsupportedSigns(support world.BlockPos) []unsupportedSignDrop {
	positions := [...]world.BlockPos{
		{X: support.X, Y: support.Y + 1, Z: support.Z},
		{X: support.X, Y: support.Y - 1, Z: support.Z},
		{X: support.X, Y: support.Y, Z: support.Z - 1},
		{X: support.X, Y: support.Y, Z: support.Z + 1},
		{X: support.X - 1, Y: support.Y, Z: support.Z},
		{X: support.X + 1, Y: support.Y, Z: support.Z},
	}
	drops := make([]unsupportedSignDrop, 0, len(positions))
	for _, pos := range positions {
		state := e.GetBlock(pos.X, pos.Y, pos.Z)
		if itemID, _, _, waterlogged, ok := inventory.HangingSignStateProperties(state); ok {
			attached := world.BlockPos{X: pos.X, Y: pos.Y + 1, Z: pos.Z}
			if attached == support {
				removed := int32(0)
				if waterlogged {
					removed = inventory.FluidBlockState(false, 0)
				}
				if e.SetBlockChecked(pos.X, pos.Y, pos.Z, removed) {
					drops = append(drops, unsupportedSignDrop{position: pos, itemID: itemID})
				}
			}
			continue
		}
		itemID, _, facing, wall, waterlogged, ok := inventory.SignStateProperties(state)
		if !ok {
			continue
		}
		attached := world.BlockPos{X: pos.X, Y: pos.Y - 1, Z: pos.Z}
		if wall {
			attached.Y = pos.Y
			switch facing {
			case inventory.SignFacingNorth:
				attached.Z++
			case inventory.SignFacingSouth:
				attached.Z--
			case inventory.SignFacingWest:
				attached.X++
			case inventory.SignFacingEast:
				attached.X--
			}
		}
		if attached != support {
			continue
		}
		removed := int32(0)
		if waterlogged {
			removed = inventory.FluidBlockState(false, 0)
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, removed) {
			continue
		}
		drops = append(drops, unsupportedSignDrop{position: pos, itemID: itemID})
	}
	return drops
}
