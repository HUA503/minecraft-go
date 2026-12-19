package sim

import (
	"math"
	"sort"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

const (
	animalLoveDurationTicks  = 600
	animalBreedCooldownTicks = 6000
	animalBreedRangeSquared  = 9.0
)

// FeedMobInFront feeds the ageable mob intersected by the player's view ray.
// It reports whether a mob was targeted separately from whether feeding worked
// so the client can give entity interaction priority over block placement.
func (e *Engine) FeedMobInFront(playerID int32, origin, look Vec3, reach float64) (mobType MobType, targeted, fed bool) {
	if e == nil || !validPlayerKinematics(origin, 0, 0) || !finiteVec3(look) ||
		math.IsNaN(reach) || math.IsInf(reach, 0) || reach <= 0 {
		return 0, false, false
	}
	look = look.Normalize()
	if look.Length() == 0 {
		return 0, false, false
	}

	e.mobMu.Lock()
	defer e.mobMu.Unlock()
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || !player.IsAlive || player.Inventory == nil {
		return 0, false, false
	}
	var closest *MobEntity
	closestDistance := reach
	for _, mob := range e.Mobs {
		if !validMobState(mob) || mob.Dimension != e.CurrentDimension {
			continue
		}
		center := mob.Position.Add(Vec3{Y: mobTargetHeightForMob(mob)})
		toMob := center.Sub(origin)
		forward := toMob.X*look.X + toMob.Y*look.Y + toMob.Z*look.Z
		if forward < 0 || forward > closestDistance {
			continue
		}
		perpendicular := toMob.Sub(look.Scale(forward))
		if perpendicular.Length() > mobTargetRadiusForMob(mob) {
			continue
		}
		closest, closestDistance = mob, forward
	}
	if closest == nil {
		return 0, false, false
	}
	mobType = closest.Type
	if player.GameMode == 3 || !mobCanAge(closest.Type) {
		return mobType, true, false
	}
	slotIndex := player.Inventory.SelectedHotbar
	if slotIndex < 0 || slotIndex >= 9 || slotIndex >= len(player.Inventory.Slots) {
		return mobType, true, false
	}
	stack := &player.Inventory.Slots[slotIndex]
	if stack.Count <= 0 || !animalBreedingFood(closest.Type, stack.ItemID) {
		return mobType, true, false
	}
	wasBaby := closest.IsBaby
	if wasBaby {
		if closest.AgeLocked || closest.AgeTicks >= 0 {
			return mobType, true, false
		}
		ageReduction := -closest.AgeTicks / 10
		if ageReduction < 1 {
			ageReduction = 1
		}
		closest.AgeTicks += ageReduction
		if closest.AgeTicks >= 0 {
			closest.AgeTicks = 0
			closest.IsBaby = false
		}
	} else {
		if closest.LoveTicks > 0 || closest.BreedingCooldown > 0 {
			return mobType, true, false
		}
		closest.LoveTicks = animalLoveDurationTicks
		closest.LovePlayerID = playerID
	}
	if player.GameMode != 1 {
		stack.Count--
		if stack.Count == 0 {
			*stack = inventory.ItemStack{}
		}
	}
	e.markMobChunkDirtyLocked(closest.Dimension, closest.Position)
	eventType := "animal_fed"
	if wasBaby {
		eventType = "animal_grown"
	}
	select {
	case e.Events <- WorldEvent{Type: eventType, PlayerID: playerID, Position: closest.Position}:
	default:
	}
	return mobType, true, true
}

func animalBreedingFood(mobType MobType, itemID int32) bool {
	switch mobType {
	case MobCow, MobMooshroom, MobSheep:
		return itemID == inventory.ItemWheat
	case MobBee:
		return isBeeBreedingFlower(itemID)
	case MobPig:
		return itemID == inventory.ItemCarrot || itemID == inventory.ItemPotato || itemID == inventory.ItemBeetroot
	case MobChicken:
		switch itemID {
		case inventory.ItemWheatSeeds, inventory.ItemMelonSeeds, inventory.ItemPumpkinSeeds,
			inventory.ItemBeetrootSeeds, inventory.ItemTorchflowerSeeds, inventory.ItemPitcherPod:
			return true
		}
	case MobRabbit:
		return itemID == inventory.ItemCarrot || itemID == inventory.ItemGoldenCarrot || itemID == inventory.ItemDandelion
	case MobTurtle:
		return itemID == inventory.ItemSeagrass
	}
	return false
}

func isBeeBreedingFlower(itemID int32) bool {
	return itemID >= inventory.FirstSmallFlower && itemID <= inventory.LastSmallFlower ||
		itemID == inventory.ItemDandelion || itemID == inventory.ItemPoppy || itemID == inventory.ItemWitherRose ||
		itemID == inventory.ItemTorchflower || itemID == inventory.ItemClosedEyeblossom || itemID == inventory.ItemOpenEyeblossom ||
		itemID == inventory.ItemPinkPetals || itemID == inventory.ItemWildflowers || itemID == inventory.ItemCactusFlower ||
		itemID >= inventory.FirstTallFlower && itemID <= inventory.LastTallFlower
}

func passiveFoodTarget(mob *MobEntity, players []PlayerEntity) *Vec3 {
	if mob == nil || mob.LoveTicks > 0 {
		return nil
	}
	var nearest *PlayerEntity
	nearestDistanceSquared := 8.0 * 8.0
	for i := range players {
		player := &players[i]
		if !player.IsAlive || player.GameMode == 3 || player.Inventory == nil {
			continue
		}
		selected := player.Inventory.GetSelectedItem()
		if selected.IsEmpty() || !animalBreedingFood(mob.Type, selected.ItemID) {
			continue
		}
		dx, dz := player.Position.X-mob.Position.X, player.Position.Z-mob.Position.Z
		distanceSquared := dx*dx + dz*dz
		if distanceSquared > nearestDistanceSquared {
			continue
		}
		if nearest == nil || distanceSquared < nearestDistanceSquared || player.ID < nearest.ID {
			nearest, nearestDistanceSquared = player, distanceSquared
		}
	}
	if nearest == nil {
		return nil
	}
	target := nearest.Position
	return &target
}

func mobTargetHeight(mobType MobType) float64 {
	_, height := mobMovementDimensions(mobType)
	return height * 0.55
}

func mobTargetRadius(mobType MobType) float64 {
	radius, _ := mobMovementDimensions(mobType)
	return radius + 0.3
}

func mobTargetHeightForMob(mob *MobEntity) float64 {
	_, height := mobMovementDimensionsForMob(mob)
	return height * 0.55
}

func mobTargetRadiusForMob(mob *MobEntity) float64 {
	radius, _ := mobMovementDimensionsForMob(mob)
	return radius + 0.3
}

// tryBreedAnimalsLocked creates one baby per nearby compatible pair in love.
// The caller holds both mobMu and Engine.mu.
func (e *Engine) tryBreedAnimalsLocked() {
	ids := make([]int, 0, len(e.Mobs))
	for id := range e.Mobs {
		ids = append(ids, int(id))
	}
	sort.Ints(ids)
	paired := make(map[int32]struct{})
	for i, rawID := range ids {
		firstID := int32(rawID)
		if _, alreadyPaired := paired[firstID]; alreadyPaired {
			continue
		}
		first := e.Mobs[firstID]
		if !readyToBreed(first, e.CurrentDimension) {
			continue
		}
		for _, rawOtherID := range ids[i+1:] {
			secondID := int32(rawOtherID)
			if _, alreadyPaired := paired[secondID]; alreadyPaired {
				continue
			}
			second := e.Mobs[secondID]
			if !readyToBreed(second, e.CurrentDimension) || first.Type != second.Type {
				continue
			}
			dx := first.Position.X - second.Position.X
			dy := first.Position.Y - second.Position.Y
			dz := first.Position.Z - second.Position.Z
			if dx*dx+dy*dy+dz*dz > animalBreedRangeSquared {
				continue
			}
			babyPosition := Vec3{
				X: (first.Position.X + second.Position.X) / 2,
				Y: math.Max(first.Position.Y, second.Position.Y),
				Z: (first.Position.Z + second.Position.Z) / 2,
			}
			if first.Type == MobTurtle {
				eggPos, ok := e.findTurtleEggSiteLocked(babyPosition)
				if !ok {
					continue
				}
				eggCount := int(e.nextRandomTickValueLocked()%4) + 1
				oldEggs, _, existingEgg := inventory.TurtleEggStateProperties(e.getBlockLocked(eggPos.X, eggPos.Y, eggPos.Z))
				if existingEgg {
					eggCount += oldEggs
				}
				if eggCount > 4 {
					eggCount = 4
				}
				e.setBlockLocked(eggPos.X, eggPos.Y, eggPos.Z, inventory.TurtleEggBlockState(eggCount, 0))
				if !inventory.IsTurtleEggBlock(e.getBlockLocked(eggPos.X, eggPos.Y, eggPos.Z)) {
					continue
				}
				e.markChunkDirtyLocked(first.Dimension, eggPos)
				babyPosition = Vec3{X: float64(eggPos.X) + 0.5, Y: float64(eggPos.Y), Z: float64(eggPos.Z) + 0.5}
			} else {
				baby := e.spawnMobLocked(first.Type, babyPosition)
				if baby == nil {
					continue
				}
				baby.IsBaby = true
				baby.AgeTicks = -24000
			}
			owner := first.LovePlayerID
			if owner == 0 {
				owner = second.LovePlayerID
			}
			first.LoveTicks, first.LovePlayerID = 0, 0
			second.LoveTicks, second.LovePlayerID = 0, 0
			first.BreedingCooldown = animalBreedCooldownTicks
			second.BreedingCooldown = animalBreedCooldownTicks
			e.markMobChunkDirtyLocked(first.Dimension, first.Position)
			e.markMobChunkDirtyLocked(second.Dimension, second.Position)
			paired[firstID] = struct{}{}
			paired[secondID] = struct{}{}
			select {
			case e.Events <- WorldEvent{Type: "animal_bred", PlayerID: owner, Position: babyPosition}:
			default:
			}
			break
		}
	}
}

func (e *Engine) findTurtleEggSiteLocked(center Vec3) (world.BlockPos, bool) {
	baseX, baseY, baseZ := int32(math.Floor(center.X)), int32(math.Floor(center.Y)), int32(math.Floor(center.Z))
	bestDistance := int(^uint(0) >> 1)
	var best world.BlockPos
	found := false
	for y := baseY - 2; y <= baseY+1; y++ {
		for z := baseZ - 8; z <= baseZ+8; z++ {
			for x := baseX - 8; x <= baseX+8; x++ {
				ground := e.getBlockLocked(x, y, z)
				name, ok := inventory.ItemRegistryName(inventory.BlockItemForState(ground))
				if !ok || (name != "minecraft:sand" && name != "minecraft:red_sand" && name != "minecraft:suspicious_sand") {
					continue
				}
				eggPos := world.BlockPos{X: x, Y: y + 1, Z: z}
				eggs, _, existingEgg := inventory.TurtleEggStateProperties(e.getBlockLocked(eggPos.X, eggPos.Y, eggPos.Z))
				if !existingEgg && e.getBlockLocked(eggPos.X, eggPos.Y, eggPos.Z) != inventory.ItemAir {
					continue
				}
				if existingEgg && eggs >= 4 {
					continue
				}
				dx, dz := x-baseX, z-baseZ
				distance := int(dx*dx + dz*dz)
				if distance < bestDistance {
					best, bestDistance, found = eggPos, distance, true
				}
			}
		}
	}
	return best, found
}

func readyToBreed(mob *MobEntity, dimension int) bool {
	return validMobState(mob) && mob.Dimension == dimension && mobCanAge(mob.Type) && !mob.IsBaby &&
		mob.LoveTicks > 0 && mob.BreedingCooldown == 0
}

// mobBreedingTargets deterministically pairs amorous animals before AI ticks,
// giving each parent a stable target snapshot without reading Engine.Mobs from
// worker or rendering code.
func mobBreedingTargets(mobs []*MobEntity) map[int32]*Vec3 {
	ordered := append([]*MobEntity(nil), mobs...)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i] == nil {
			return false
		}
		if ordered[j] == nil {
			return true
		}
		return ordered[i].ID < ordered[j].ID
	})
	targets := make(map[int32]*Vec3)
	paired := make(map[int32]struct{})
	for i, first := range ordered {
		if first == nil || !readyToBreed(first, first.Dimension) {
			continue
		}
		if _, used := paired[first.ID]; used {
			continue
		}
		var nearest *MobEntity
		nearestDistanceSquared := math.Inf(1)
		for _, second := range ordered[i+1:] {
			if second == nil || first.Type != second.Type || !readyToBreed(second, first.Dimension) {
				continue
			}
			if _, used := paired[second.ID]; used {
				continue
			}
			dx := second.Position.X - first.Position.X
			dy := second.Position.Y - first.Position.Y
			dz := second.Position.Z - first.Position.Z
			distanceSquared := dx*dx + dy*dy + dz*dz
			if distanceSquared > 16*16 || distanceSquared >= nearestDistanceSquared {
				continue
			}
			nearest, nearestDistanceSquared = second, distanceSquared
		}
		if nearest == nil {
			continue
		}
		paired[first.ID], paired[nearest.ID] = struct{}{}, struct{}{}
		if nearestDistanceSquared > animalBreedRangeSquared {
			firstTarget, secondTarget := nearest.Position, first.Position
			targets[first.ID], targets[nearest.ID] = &firstTarget, &secondTarget
		}
	}
	return targets
}
