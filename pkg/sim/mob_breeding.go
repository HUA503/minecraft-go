package sim

import (
	"math"
	"sort"

	"github.com/HUA503/minecraft-go/pkg/inventory"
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
		center := mob.Position.Add(Vec3{Y: mobTargetHeight(mob.Type)})
		toMob := center.Sub(origin)
		forward := toMob.X*look.X + toMob.Y*look.Y + toMob.Z*look.Z
		if forward < 0 || forward > closestDistance {
			continue
		}
		perpendicular := toMob.Sub(look.Scale(forward))
		if perpendicular.Length() > mobTargetRadius(mob.Type) {
			continue
		}
		closest, closestDistance = mob, forward
	}
	if closest == nil {
		return 0, false, false
	}
	mobType = closest.Type
	if player.GameMode == 3 || !mobCanAge(closest.Type) || closest.IsBaby || closest.LoveTicks > 0 || closest.BreedingCooldown > 0 {
		return mobType, true, false
	}
	slotIndex := player.Inventory.SelectedHotbar
	if slotIndex < 0 || slotIndex >= len(player.Inventory.Slots) {
		return mobType, true, false
	}
	stack := &player.Inventory.Slots[slotIndex]
	if stack.Count <= 0 || !animalBreedingFood(closest.Type, stack.ItemID) {
		return mobType, true, false
	}
	if player.GameMode != 1 {
		stack.Count--
		if stack.Count == 0 {
			*stack = inventory.ItemStack{}
		}
	}
	closest.LoveTicks = animalLoveDurationTicks
	closest.LovePlayerID = playerID
	e.markMobChunkDirtyLocked(closest.Dimension, closest.Position)
	return mobType, true, true
}

func animalBreedingFood(mobType MobType, itemID int32) bool {
	switch mobType {
	case MobCow, MobSheep:
		return itemID == inventory.ItemWheat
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

func mobTargetHeight(mobType MobType) float64 {
	_, height := mobMovementDimensions(mobType)
	return height * 0.55
}

func mobTargetRadius(mobType MobType) float64 {
	radius, _ := mobMovementDimensions(mobType)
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
			baby := e.spawnMobLocked(first.Type, babyPosition)
			if baby == nil {
				continue
			}
			baby.IsBaby = true
			baby.AgeTicks = -24000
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

func readyToBreed(mob *MobEntity, dimension int) bool {
	return validMobState(mob) && mob.Dimension == dimension && mobCanAge(mob.Type) && !mob.IsBaby &&
		mob.LoveTicks > 0 && mob.BreedingCooldown == 0
}
