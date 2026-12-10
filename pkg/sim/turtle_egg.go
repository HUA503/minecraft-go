package sim

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

// trampleTurtleEggsUnderPlayerLocked applies the standing-on-egg rule during a
// simulation tick. The caller owns Engine.mu. A cluster loses one egg at a
// time; the final egg is removed without dropping an item.
func (e *Engine) trampleTurtleEggsUnderPlayerLocked(player *PlayerEntity, denominator uint64) bool {
	if player == nil || !player.IsAlive || !player.OnGround || player.Sneaking || player.GameMode == 3 {
		return false
	}
	if denominator == 0 {
		return false
	}
	feetY := player.Position.Y
	playerBox := NewPlayerAABB(player.Position)
	minX := int32(math.Floor(playerBox.Min.X))
	maxX := int32(math.Floor(playerBox.Max.X - 1e-6))
	minZ := int32(math.Floor(playerBox.Min.Z))
	maxZ := int32(math.Floor(playerBox.Max.Z - 1e-6))
	baseY := int32(math.Floor(feetY))
	for y := baseY - 1; y <= baseY; y++ {
		for z := minZ; z <= maxZ; z++ {
			for x := minX; x <= maxX; x++ {
				eggs, hatch, ok := inventory.TurtleEggStateProperties(e.getBlockLocked(x, y, z))
				if !ok {
					continue
				}
				for _, box := range inventory.TurtleEggModelBoxes(eggs) {
					top := float64(y) + float64(box.MaxY)
					if math.Abs(feetY-top) > 1e-4 ||
						playerBox.Max.X <= float64(x)+float64(box.MinX) || playerBox.Min.X >= float64(x)+float64(box.MaxX) ||
						playerBox.Max.Z <= float64(z)+float64(box.MinZ) || playerBox.Min.Z >= float64(z)+float64(box.MaxZ) {
						continue
					}
					if e.nextRandomTickValueLocked()%denominator != 0 {
						return false
					}
					newState := int32(inventory.ItemAir)
					if eggs > 1 {
						newState = inventory.TurtleEggBlockState(eggs-1, hatch)
					}
					e.setBlockLocked(x, y, z, newState)
					return e.getBlockLocked(x, y, z) == newState
				}
			}
		}
	}
	return false
}
