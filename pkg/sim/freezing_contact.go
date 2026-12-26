package sim

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func powderSnowBootMovementReader(position, delta Vec3, sneaking bool, getBlock func(int32, int32, int32) int32) func(int32, int32, int32) int32 {
	if getBlock == nil {
		return nil
	}
	return func(x, y, z int32) int32 {
		blockID := getBlock(x, y, z)
		if blockID != inventory.ItemPowderSnow {
			return blockID
		}
		standingOnTop := position.Y >= float64(y+1)-1e-3 && delta.Y <= 0 && !sneaking
		if standingOnTop {
			return inventory.ItemStone
		}
		return inventory.ItemAir
	}
}

// entityTouchesLava checks fluid blocks intersecting an entity's standing
// collision volume. The position is the entity's feet position and width is
// its full horizontal width.
func entityTouchesLava(position Vec3, width, height float64, getBlock func(int32, int32, int32) int32) bool {
	if getBlock == nil || width <= 0 || height <= 0 {
		return false
	}
	halfWidth := width * 0.5
	minX, minY, minZ := position.X-halfWidth, position.Y, position.Z-halfWidth
	maxX, maxY, maxZ := position.X+halfWidth, position.Y+height, position.Z+halfWidth
	for y := int32(math.Floor(minY)); y < int32(math.Ceil(maxY)); y++ {
		for z := int32(math.Floor(minZ)); z < int32(math.Ceil(maxZ)); z++ {
			for x := int32(math.Floor(minX)); x < int32(math.Ceil(maxX)); x++ {
				if lava, _, ok := inventory.FluidStateProperties(getBlock(x, y, z)); ok && lava {
					return true
				}
			}
		}
	}
	return false
}

func entityTouchesPowderSnow(position Vec3, width, height float64, getBlock func(int32, int32, int32) int32) bool {
	if getBlock == nil || width <= 0 || height <= 0 {
		return false
	}
	halfWidth := width * 0.5
	minX, minY, minZ := position.X-halfWidth, position.Y, position.Z-halfWidth
	maxX, maxY, maxZ := position.X+halfWidth, position.Y+height, position.Z+halfWidth
	for y := int32(math.Floor(minY)); y < int32(math.Ceil(maxY)); y++ {
		for z := int32(math.Floor(minZ)); z < int32(math.Ceil(maxZ)); z++ {
			for x := int32(math.Floor(minX)); x < int32(math.Ceil(maxX)); x++ {
				if getBlock(x, y, z) == inventory.ItemPowderSnow {
					return true
				}
			}
		}
	}
	return false
}
