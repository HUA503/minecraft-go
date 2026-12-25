package sim

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// randomTickCopperChestLocked applies the Java copper pre-oxidation rule to
// copper chests. Nearby chests are counted within Manhattan distance four.
// Chest contents are stored independently from block state, so changing the
// oxidation stage leaves the inventory intact.
func (e *Engine) randomTickCopperChestLocked(pos world.BlockPos, state int32) bool {
	itemID, facing, chestType, open, waterlogged, ok := inventory.CopperChestStateProperties(state)
	if !ok {
		return false
	}
	stage, waxed, _ := inventory.CopperChestItemProperties(itemID)
	if waxed || stage >= 3 || e.nextRandomTickValueLocked()%1125 >= 64 {
		return false
	}

	higher, same := 0, 0
	for dx := int32(-4); dx <= 4; dx++ {
		for dy := int32(-4); dy <= 4; dy++ {
			remaining := int32(4) - absInt32(dx) - absInt32(dy)
			if remaining < 0 {
				continue
			}
			for dz := -remaining; dz <= remaining; dz++ {
				if dx == 0 && dy == 0 && dz == 0 {
					continue
				}
				neighbor := world.BlockPos{X: pos.X + dx, Y: pos.Y + dy, Z: pos.Z + dz}
				if neighbor.Y < world.MinWorldY || neighbor.Y > world.MaxWorldY || e.World[neighbor.ToChunkPos()] == nil {
					continue
				}
				neighborState := e.getBlockLocked(neighbor.X, neighbor.Y, neighbor.Z)
				neighborItem, _, _, _, _, valid := inventory.CopperChestStateProperties(neighborState)
				if !valid {
					continue
				}
				neighborStage, neighborWaxed, _ := inventory.CopperChestItemProperties(neighborItem)
				if neighborWaxed {
					continue
				}
				if neighborStage < stage {
					return false
				}
				if neighborStage == stage {
					same++
				} else {
					higher++
				}
			}
		}
	}

	modifier := 1.0
	if stage == 0 {
		modifier = 0.75
	}
	chance := modifier * math.Pow(float64(higher+1)/float64(higher+same+1), 2)
	roll := float64(e.nextRandomTickValueLocked()%1_000_000) / 1_000_000
	if roll >= chance {
		return false
	}

	nextItem := inventory.CopperChestItem(stage+1, false)
	e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.CopperChestBlockState(nextItem, facing, chestType, open, waterlogged))
	return true
}
