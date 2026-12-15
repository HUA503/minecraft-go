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
	pending := []world.BlockPos{support}
	visited := map[world.BlockPos]bool{support: true}
	drops := make([]unsupportedSignDrop, 0, 6)
	for len(pending) > 0 {
		current := pending[0]
		pending = pending[1:]
		positions := [...]world.BlockPos{
			{X: current.X, Y: current.Y + 1, Z: current.Z},
			{X: current.X, Y: current.Y - 1, Z: current.Z},
			{X: current.X, Y: current.Y, Z: current.Z - 1},
			{X: current.X, Y: current.Y, Z: current.Z + 1},
			{X: current.X - 1, Y: current.Y, Z: current.Z},
			{X: current.X + 1, Y: current.Y, Z: current.Z},
		}
		for _, pos := range positions {
			state := e.GetBlock(pos.X, pos.Y, pos.Z)
			if itemID, _, facing, wall, ok := inventory.ColoredBannerStateProperties(state); ok {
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
				if attached == current && e.SetBlockChecked(pos.X, pos.Y, pos.Z, 0) {
					drops = append(drops, unsupportedSignDrop{position: pos, itemID: itemID})
				}
				continue
			}
			if itemID, _, _, waterlogged, ok := inventory.HangingSignStateProperties(state); ok {
				attached := world.BlockPos{X: pos.X, Y: pos.Y + 1, Z: pos.Z}
				if attached == current {
					removed := int32(0)
					if waterlogged {
						removed = inventory.FluidBlockState(false, 0)
					}
					if e.SetBlockChecked(pos.X, pos.Y, pos.Z, removed) {
						drops = append(drops, unsupportedSignDrop{position: pos, itemID: itemID})
						if !visited[pos] {
							visited[pos] = true
							pending = append(pending, pos)
						}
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
			if attached != current {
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
	}
	return drops
}
