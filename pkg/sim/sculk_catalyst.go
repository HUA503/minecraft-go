package sim

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// MobKilledNearSculkCatalyst reports whether a mob death location is within
// eight blocks of a loaded sculk catalyst. It is the location predicate used
// by the advancement criterion and does not require the catalyst to bloom.
func (e *Engine) MobKilledNearSculkCatalyst(position Vec3) bool {
	if e == nil || !finiteVec3(position) {
		return false
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	center := world.BlockPos{
		X: int32(math.Floor(position.X)),
		Y: int32(math.Floor(position.Y)),
		Z: int32(math.Floor(position.Z)),
	}
	for dy := int32(-8); dy <= 8; dy++ {
		for dz := int32(-8); dz <= 8; dz++ {
			for dx := int32(-8); dx <= 8; dx++ {
				candidate := world.BlockPos{X: center.X + dx, Y: center.Y + dy, Z: center.Z + dz}
				if !world.ValidBlockCoordinates(candidate.X, candidate.Y, candidate.Z) ||
					e.getBlockLocked(candidate.X, candidate.Y, candidate.Z) != inventory.ItemSculkCatalyst {
					continue
				}
				dxWorld := position.X - (float64(candidate.X) + 0.5)
				dyWorld := position.Y - (float64(candidate.Y) + 0.5)
				dzWorld := position.Z - (float64(candidate.Z) + 0.5)
				if dxWorld*dxWorld+dyWorld*dyWorld+dzWorld*dzWorld <= 64 {
					return true
				}
			}
		}
	}
	return false
}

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
	var catalystPos world.BlockPos
	nearest := false
	for dy := int32(-8); dy <= 8; dy++ {
		for dz := int32(-8); dz <= 8; dz++ {
			for dx := int32(-8); dx <= 8; dx++ {
				candidate := world.BlockPos{X: deathBlock.X + dx, Y: deathBlock.Y + dy, Z: deathBlock.Z + dz}
				if !world.ValidBlockCoordinates(candidate.X, candidate.Y, candidate.Z) {
					continue
				}
				if e.getBlockLocked(candidate.X, candidate.Y, candidate.Z) != inventory.ItemSculkCatalyst {
					continue
				}
				cx, cy, cz := float64(candidate.X)+0.5, float64(candidate.Y)+0.5, float64(candidate.Z)+0.5
				dxWorld, dyWorld, dzWorld := mob.Position.X-cx, mob.Position.Y-cy, mob.Position.Z-cz
				distance := dxWorld*dxWorld + dyWorld*dyWorld + dzWorld*dzWorld
				if distance <= nearestDistance {
					nearestDistance = distance
					catalystPos = candidate
					nearest = true
				}
			}
		}
	}
	if !nearest {
		return
	}

	e.spreadSculkChargesLocked(support, catalystPos, deathBlock, charges)
}

// spreadSculkChargesLocked converts up to one supported surface block per
// charge, following connected sculk. This keeps the amount of growth tied to
// the entity's normal experience reward. Vanilla's delayed cursor movement,
// vein facings and decay are still not modeled.
func (e *Engine) spreadSculkChargesLocked(start, catalyst, bloomOrigin world.BlockPos, charges int) {
	if charges <= 0 {
		return
	}
	queue := []world.BlockPos{start}
	visited := make(map[world.BlockPos]struct{}, charges*8)
	spent := 0
	directions := [...]world.BlockPos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {Z: 1}, {Z: -1}}
	for len(queue) > 0 && spent < charges && len(visited) < 4096 {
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
			spent++
			spent += e.tryGrowSculkDeviceLocked(pos, catalyst, bloomOrigin, charges-spent)
		} else {
			spent += e.tryGrowSculkDeviceLocked(pos, catalyst, bloomOrigin, charges-spent)
		}
		for _, direction := range directions {
			next := world.BlockPos{X: pos.X + direction.X, Y: pos.Y + direction.Y, Z: pos.Z + direction.Z}
			if _, ok := visited[next]; !ok {
				queue = append(queue, next)
			}
		}
	}
}

// tryGrowSculkDeviceLocked models the charge cost and placement constraints
// for catalyst construction. A successful construction consumes ten charges;
// vanilla's delayed charge cursors and its per-discharge random walk remain
// outside this synchronous surface-growth approximation.
func (e *Engine) tryGrowSculkDeviceLocked(pos, catalyst, bloomOrigin world.BlockPos, available int) int {
	if available < 10 || e.getBlockLocked(pos.X, pos.Y, pos.Z) != inventory.ItemSculk ||
		pos.Y >= world.MaxWorldY || e.getBlockLocked(pos.X, pos.Y+1, pos.Z) != 0 {
		return 0
	}
	dx, dy, dz := int64(pos.X-catalyst.X), int64(pos.Y-catalyst.Y), int64(pos.Z-catalyst.Z)
	if dx*dx+dy*dy+dz*dz <= 16 || sculkDeviceDensityLocked(e, bloomOrigin) >= 2 {
		return 0
	}
	// Construction is attempted for 10% of eligible discharges. Of those,
	// 90% grow a sensor and 10% a shrieker (9%/1% overall).
	if e.nextRandomTickValueLocked()%10 != 0 {
		return 0
	}
	device := inventory.ItemSculkSensor
	if e.nextRandomTickValueLocked()%10 == 0 {
		device = inventory.SculkShriekerBlockState(false)
	}
	e.setBlockLocked(pos.X, pos.Y+1, pos.Z, device)
	return 10
}

func sculkDeviceDensityLocked(e *Engine, origin world.BlockPos) int {
	count := 0
	for dy := int32(0); dy <= 2; dy++ {
		for dz := int32(-4); dz <= 4; dz++ {
			for dx := int32(-4); dx <= 4; dx++ {
				state := e.getBlockLocked(origin.X+dx, origin.Y+dy, origin.Z+dz)
				if state == inventory.ItemSculkSensor || state == inventory.ItemCalibratedSculkSensor || inventory.IsSculkShriekerState(state) {
					count++
				}
			}
		}
	}
	return count
}

func (e *Engine) mobExperienceRewardLocked(mob *MobEntity) int {
	if mob == nil {
		return 0
	}
	switch mob.Type {
	case MobZombie, MobHusk, MobZombieVillager, MobFrostbite, MobSkeleton, MobStray, MobCreeper, MobEnderman, MobSpider, MobCaveSpider, MobSilverfish, MobSlime:
		return 5
	case MobCow, MobPig, MobSheep, MobChicken, MobRabbit, MobTurtle:
		return 1 + int(e.nextRandomTickValueLocked()%3)
	default: // Bats and entities without a vanilla experience reward.
		return 0
	}
}

var sculkReplaceableRegistryNames = map[string]struct{}{
	"minecraft:stone": {}, "minecraft:granite": {}, "minecraft:diorite": {},
	"minecraft:andesite": {}, "minecraft:tuff": {}, "minecraft:deepslate": {},
	"minecraft:dirt": {}, "minecraft:coarse_dirt": {}, "minecraft:rooted_dirt": {},
	"minecraft:mud": {}, "minecraft:muddy_mangrove_roots": {},
	"minecraft:moss_block": {}, "minecraft:pale_moss_block": {},
	"minecraft:grass_block": {}, "minecraft:podzol": {}, "minecraft:mycelium": {},
	"minecraft:terracotta": {}, "minecraft:white_terracotta": {}, "minecraft:orange_terracotta": {},
	"minecraft:magenta_terracotta": {}, "minecraft:light_blue_terracotta": {}, "minecraft:yellow_terracotta": {},
	"minecraft:lime_terracotta": {}, "minecraft:pink_terracotta": {}, "minecraft:gray_terracotta": {},
	"minecraft:light_gray_terracotta": {}, "minecraft:cyan_terracotta": {}, "minecraft:purple_terracotta": {},
	"minecraft:blue_terracotta": {}, "minecraft:brown_terracotta": {}, "minecraft:green_terracotta": {},
	"minecraft:red_terracotta": {}, "minecraft:black_terracotta": {},
	"minecraft:crimson_nylium": {}, "minecraft:warped_nylium": {},
	"minecraft:netherrack": {}, "minecraft:basalt": {}, "minecraft:blackstone": {},
	"minecraft:sand": {}, "minecraft:red_sand": {}, "minecraft:gravel": {},
	"minecraft:soul_sand": {}, "minecraft:soul_soil": {}, "minecraft:calcite": {},
	"minecraft:smooth_basalt": {}, "minecraft:clay": {}, "minecraft:dripstone_block": {},
	"minecraft:end_stone": {}, "minecraft:red_sandstone": {}, "minecraft:sandstone": {},
	"minecraft:sulfur": {}, "minecraft:cinnabar": {},
}

func sculkReplaceableBlock(blockID int32) bool {
	name, ok := inventory.ItemRegistryName(blockID)
	if !ok {
		return false
	}
	_, ok = sculkReplaceableRegistryNames[name]
	return ok
}
