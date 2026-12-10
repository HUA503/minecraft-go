package sim

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// sculkCatalystBloomLocked handles the first block conversion of a sculk
// bloom. Its caller holds Engine.mu (and, for combat kills, Engine.mobMu).
func (e *Engine) sculkCatalystBloomLocked(mob *MobEntity) {
	if mob == nil || mob.Dimension != e.CurrentDimension || !finiteVec3(mob.Position) {
		return
	}
	charges := e.mobExperienceRewardLocked(mob)
	if charges == 0 {
		return
	}

	deathBlock := world.BlockPos{
		X: int32(math.Floor(mob.Position.X)),
		Y: int32(math.Floor(mob.Position.Y)),
		Z: int32(math.Floor(mob.Position.Z)),
	}
	support := world.BlockPos{X: deathBlock.X, Y: deathBlock.Y - 1, Z: deathBlock.Z}
	if !world.ValidBlockCoordinates(support.X, support.Y, support.Z) {
		return
	}
	supportState := e.getBlockLocked(support.X, support.Y, support.Z)
	if !IsSolidBlock(supportState) || !sculkReplaceableBlock(supportState) {
		return
	}

	nearestDistance := 8.0 * 8.0
	nearest := false
	for dy := int32(-8); dy <= 8; dy++ {
		for dz := int32(-8); dz <= 8; dz++ {
			for dx := int32(-8); dx <= 8; dx++ {
				catalystPos := world.BlockPos{X: deathBlock.X + dx, Y: deathBlock.Y + dy, Z: deathBlock.Z + dz}
				if !world.ValidBlockCoordinates(catalystPos.X, catalystPos.Y, catalystPos.Z) {
					continue
				}
				if e.getBlockLocked(catalystPos.X, catalystPos.Y, catalystPos.Z) != inventory.ItemSculkCatalyst {
					continue
				}
				cx, cy, cz := float64(catalystPos.X)+0.5, float64(catalystPos.Y)+0.5, float64(catalystPos.Z)+0.5
				dxWorld, dyWorld, dzWorld := mob.Position.X-cx, mob.Position.Y-cy, mob.Position.Z-cz
				distance := dxWorld*dxWorld + dyWorld*dyWorld + dzWorld*dzWorld
				if distance <= nearestDistance {
					nearestDistance = distance
					nearest = true
				}
			}
		}
	}
	if !nearest {
		return
	}

	e.spreadSculkChargesLocked(support, charges)
}

// spreadSculkChargesLocked converts up to one supported surface block per
// charge, following connected sculk. This keeps the amount of growth tied to
// the entity's normal experience reward. Vanilla's delayed cursor movement,
// vein facings and decay are still not modeled.
func (e *Engine) spreadSculkChargesLocked(start world.BlockPos, charges int) {
	if charges <= 0 {
		return
	}
	queue := []world.BlockPos{start}
	visited := make(map[world.BlockPos]struct{}, charges*8)
	converted := 0
	directions := [...]world.BlockPos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {Z: 1}, {Z: -1}}
	for len(queue) > 0 && converted < charges && len(visited) < 4096 {
		pos := queue[0]
		queue = queue[1:]
		if _, ok := visited[pos]; ok {
			continue
		}
		visited[pos] = struct{}{}
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
			continue
		}
		blockID := e.getBlockLocked(pos.X, pos.Y, pos.Z)
		if blockID != inventory.ItemSculk && blockID != inventory.ItemSculkVein {
			if !IsSolidBlock(blockID) || !sculkReplaceableBlock(blockID) {
				continue
			}
			e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.ItemSculk)
			converted++
		}
		for _, direction := range directions {
			next := world.BlockPos{X: pos.X + direction.X, Y: pos.Y + direction.Y, Z: pos.Z + direction.Z}
			if _, ok := visited[next]; !ok {
				queue = append(queue, next)
			}
		}
	}
}

func (e *Engine) mobExperienceRewardLocked(mob *MobEntity) int {
	if mob == nil {
		return 0
	}
	switch mob.Type {
	case MobZombie, MobSkeleton, MobCreeper, MobEnderman, MobSpider:
		return 5
	case MobCow, MobPig, MobSheep, MobChicken, MobRabbit, MobTurtle:
		return 1 + int(e.nextRandomTickValueLocked()%3)
	default: // Bats and entities without a vanilla experience reward.
		return 0
	}
}

func sculkReplaceableBlock(blockID int32) bool {
	switch blockID {
	case inventory.ItemStone, inventory.ItemGrass, inventory.ItemDirt,
		12, 13, 24, 82, 87, 88, 121: // sand, gravel, sandstone, clay, netherrack, soul sand, end stone
		return true
	default:
		return false
	}
}
