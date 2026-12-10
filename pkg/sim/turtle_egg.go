package sim

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

// trampleTurtleEggsUnderPlayerLocked applies the standing-on-egg rule during a
// simulation tick. The caller owns Engine.mu. A cluster loses one egg at a
// time; the final egg is removed without dropping an item.
func (e *Engine) trampleTurtleEggsUnderPlayerLocked(player *PlayerEntity, denominator uint64) (trampled, attempted bool) {
	if player == nil || !player.IsAlive || !player.OnGround || player.Sneaking || player.GameMode == 3 {
		return false, false
	}
	return e.trampleTurtleEggsAtLocked(player.Position, 0.3, denominator)
}

func (e *Engine) trampleTurtleEggsAt(position Vec3, radius float64, denominator uint64) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	trampled, _ := e.trampleTurtleEggsAtLocked(position, radius, denominator)
	return trampled
}

func (e *Engine) trampleTurtleEggsAtLocked(position Vec3, radius float64, denominator uint64) (trampled, attempted bool) {
	if denominator == 0 {
		return false, false
	}
	feetY := position.Y
	minX := int32(math.Floor(position.X - radius))
	maxX := int32(math.Floor(position.X + radius - 1e-6))
	minZ := int32(math.Floor(position.Z - radius))
	maxZ := int32(math.Floor(position.Z + radius - 1e-6))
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
						position.X+radius <= float64(x)+float64(box.MinX) || position.X-radius >= float64(x)+float64(box.MaxX) ||
						position.Z+radius <= float64(z)+float64(box.MinZ) || position.Z-radius >= float64(z)+float64(box.MaxZ) {
						continue
					}
					if e.nextRandomTickValueLocked()%denominator != 0 {
						return false, true
					}
					newState := int32(inventory.ItemAir)
					if eggs > 1 {
						newState = inventory.TurtleEggBlockState(eggs-1, hatch)
					}
					e.setBlockLocked(x, y, z, newState)
					return e.getBlockLocked(x, y, z) == newState, true
				}
			}
		}
	}
	return false, false
}
