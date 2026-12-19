package sim

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

// ShearMobInFront shears the adult sheep intersected by the player's view ray.
// It returns targeted separately so entity interaction takes precedence over
// placing a block behind the sheep.
func (e *Engine) ShearMobInFront(playerID int32, origin, look Vec3, reach float64) (mobType MobType, targeted, sheared bool) {
	if e == nil || !validPlayerKinematics(origin, 0, 0) || !finiteVec3(look) || math.IsNaN(reach) || math.IsInf(reach, 0) || reach <= 0 {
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
	if closest.Type != MobSheep {
		return mobType, true, false
	}
	if player.GameMode == 3 || closest.IsBaby || closest.Sheared {
		return mobType, true, false
	}
	slotIndex := player.Inventory.SelectedHotbar
	if slotIndex < 0 || slotIndex >= 9 || slotIndex >= len(player.Inventory.Slots) {
		return mobType, true, false
	}
	stack := &player.Inventory.Slots[slotIndex]
	if stack.ItemID != inventory.ItemShears || stack.Count <= 0 {
		return mobType, true, false
	}
	seed := e.nextRandomTickValueLocked()
	count := int(seed%3) + 1
	if e.spawnItemDropLocked(35, count, closest.Position.Add(Vec3{Y: 0.7}), Vec3{Y: 0.1}, 0.3) == nil {
		return mobType, true, false
	}
	closest.Sheared = true
	if player.GameMode != 1 {
		inventory.ApplyToolWear(stack)
	}
	e.markMobChunkDirtyLocked(closest.Dimension, closest.Position)
	select {
	case e.Events <- WorldEvent{Type: "mob_sheared", PlayerID: playerID, Position: closest.Position}:
	default:
	}
	return mobType, true, true
}
