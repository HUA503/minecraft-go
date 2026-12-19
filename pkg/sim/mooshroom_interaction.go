package sim

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

// UseMooshroomInFront milks a mooshroom with a bowl or shears it into a cow.
// It reports entity targeting independently so the client does not place a
// block behind a mooshroom when an interaction item is unavailable.
func (e *Engine) UseMooshroomInFront(playerID int32, origin, look Vec3, reach float64) (targeted, used bool) {
	if e == nil || !validPlayerKinematics(origin, 0, 0) || !finiteVec3(look) || math.IsNaN(reach) || math.IsInf(reach, 0) || reach <= 0 {
		return false, false
	}
	look = look.Normalize()
	if look.Length() == 0 {
		return false, false
	}
	e.mobMu.Lock()
	defer e.mobMu.Unlock()
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || !player.IsAlive || player.Inventory == nil || player.GameMode == 3 {
		return false, false
	}
	var closest *MobEntity
	closestDistance := reach
	for _, mob := range e.Mobs {
		if !validMobState(mob) || mob.Dimension != e.CurrentDimension {
			continue
		}
		toMob := mob.Position.Add(Vec3{Y: mobTargetHeightForMob(mob)}).Sub(origin)
		forward := toMob.X*look.X + toMob.Y*look.Y + toMob.Z*look.Z
		if forward < 0 || forward > closestDistance {
			continue
		}
		if toMob.Sub(look.Scale(forward)).Length() > mobTargetRadiusForMob(mob) {
			continue
		}
		closest, closestDistance = mob, forward
	}
	if closest == nil || closest.Type != MobMooshroom {
		return closest != nil, false
	}
	selected := player.Inventory.SelectedHotbar
	if selected < 0 || selected >= 9 || selected >= len(player.Inventory.Slots) {
		return true, false
	}
	stack := &player.Inventory.Slots[selected]
	switch stack.ItemID {
	case inventory.ItemShears:
		if stack.Count <= 0 || player.GameMode != 1 && e.spawnItemDropLocked(inventory.ItemRedMushroom, 5, closest.Position.Add(Vec3{Y: 0.7}), Vec3{Y: 0.1}, 0.3) == nil {
			return true, false
		}
		closest.Type = MobCow
		e.markMobChunkDirtyLocked(closest.Dimension, closest.Position)
		if player.GameMode != 1 {
			inventory.ApplyToolWear(stack)
		}
		select {
		case e.Events <- WorldEvent{Type: "mooshroom_sheared", PlayerID: playerID, Position: closest.Position}:
		default:
		}
		return true, true
	case inventory.ItemModernBowl:
		if stack.Count <= 0 {
			return true, false
		}
		if player.GameMode != 1 && stack.Count == 1 {
			*stack = inventory.ItemStack{ItemID: inventory.ItemMushroomStew, Count: 1}
		} else {
			if player.GameMode != 1 {
				stack.Count--
			}
			if player.Inventory.AddItem(inventory.ItemMushroomStew, 1) > 0 {
				e.spawnItemDropLocked(inventory.ItemMushroomStew, 1, closest.Position.Add(Vec3{Y: 0.7}), Vec3{Y: 0.1}, 0.3)
			}
		}
		select {
		case e.Events <- WorldEvent{Type: "mooshroom_milked", PlayerID: playerID, Position: closest.Position}:
		default:
		}
		return true, true
	default:
		return true, false
	}
}
