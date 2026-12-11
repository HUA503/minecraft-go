package sim

import (
	"sort"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func hopperOutputPos(pos world.BlockPos, facing int) world.BlockPos {
	switch facing {
	case inventory.HopperFacingNorth:
		pos.Z--
	case inventory.HopperFacingSouth:
		pos.Z++
	case inventory.HopperFacingWest:
		pos.X--
	case inventory.HopperFacingEast:
		pos.X++
	default:
		pos.Y--
	}
	return pos
}

func (e *Engine) tickHoppersLocked() {
	keys := make([]HopperKey, 0, len(e.hoppers))
	for key := range e.hoppers {
		if key.Dimension == e.CurrentDimension {
			keys = append(keys, key)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].Position.X != keys[j].Position.X {
			return keys[i].Position.X < keys[j].Position.X
		}
		if keys[i].Position.Y != keys[j].Position.Y {
			return keys[i].Position.Y < keys[j].Position.Y
		}
		return keys[i].Position.Z < keys[j].Position.Z
	})
	for _, key := range keys {
		hopper := e.hoppers[key]
		if hopper == nil {
			continue
		}
		state := e.getBlockLocked(key.Position.X, key.Position.Y, key.Position.Z)
		facing, enabled, ok := inventory.HopperStateProperties(state)
		if !ok && state == inventory.ItemHopper {
			facing, enabled, ok = inventory.HopperFacingDown, true, true
		}
		if !ok {
			delete(e.hoppers, key)
			continue
		}
		if !enabled {
			continue
		}
		if hopper.TransferCooldown > 0 {
			hopper.TransferCooldown--
			if hopper.TransferCooldown > 0 {
				continue
			}
		}
		if e.transferHopperOutputLocked(key, hopper, facing) || e.pullComposterOutputLocked(key, hopper) || e.pickupItemIntoHopperLocked(key, hopper) {
			hopper.TransferCooldown = 8
			e.markChunkDirtyLocked(key.Dimension, key.Position)
		}
	}
}

func (e *Engine) transferHopperOutputLocked(key HopperKey, hopper *inventory.HopperBlockEntity, facing int) bool {
	targetPos := hopperOutputPos(key.Position, facing)
	targetState := e.getBlockLocked(targetPos.X, targetPos.Y, targetPos.Z)
	if _, targetEnabled, ok := inventory.HopperStateProperties(targetState); ok {
		if !targetEnabled {
			return false
		}
		destination := e.hoppers[HopperKey{Dimension: key.Dimension, Position: targetPos}]
		if destination == nil {
			destination = inventory.NewHopperBlockEntity()
			e.hoppers[HopperKey{Dimension: key.Dimension, Position: targetPos}] = destination
		}
		for slot := range hopper.Slots {
			stack := hopper.Slots[slot]
			if stack.IsEmpty() || !destination.InsertOne(stack) {
				continue
			}
			hopper.TakeOne(slot)
			destination.TransferCooldown = 8
			e.markChunkDirtyLocked(key.Dimension, targetPos)
			return true
		}
		return false
	}
	if facing != inventory.HopperFacingDown {
		return false
	}
	level, isComposter := inventory.ComposterStateProperties(targetState)
	if !isComposter || level >= 7 {
		return false
	}
	for slot := range hopper.Slots {
		stack := hopper.Slots[slot]
		if stack.IsEmpty() {
			continue
		}
		chance := inventory.ComposterItemChancePercent(stack.ItemID)
		if chance <= 0 {
			return false
		}
		hopper.TakeOne(slot)
		accepted := level == 0 || int(e.nextRandomTickValueLocked()%100) < chance
		if accepted {
			level++
			e.setBlockLocked(targetPos.X, targetPos.Y, targetPos.Z, inventory.ComposterBlockState(level))
			if level == 7 {
				composterKey := composterRuntimeKey{Dimension: key.Dimension, Position: targetPos}
				if e.composterReadyAt == nil {
					e.composterReadyAt = make(map[composterRuntimeKey]int64)
				}
				e.composterReadyAt[composterKey] = e.TickCount + 20
				e.syncComposterTicksToChunkLocked(key.Dimension, targetPos.ToChunkPos())
			}
		}
		return true
	}
	return false
}

func (e *Engine) pullComposterOutputLocked(key HopperKey, hopper *inventory.HopperBlockEntity) bool {
	above := key.Position
	above.Y++
	state := e.getBlockLocked(above.X, above.Y, above.Z)
	level, ok := inventory.ComposterStateProperties(state)
	if !ok || level != 8 {
		return false
	}
	if !hopper.InsertOne(inventory.ItemStack{ItemID: inventory.ItemBoneMeal, Count: 1}) {
		return false
	}
	e.setBlockLocked(above.X, above.Y, above.Z, inventory.ComposterBlockState(0))
	delete(e.composterReadyAt, composterRuntimeKey{Dimension: key.Dimension, Position: above})
	e.syncComposterTicksToChunkLocked(key.Dimension, above.ToChunkPos())
	return true
}

func (e *Engine) pickupItemIntoHopperLocked(key HopperKey, hopper *inventory.HopperBlockEntity) bool {
	pos := key.Position
	itemIDs := make([]int32, 0, len(e.ItemDrops))
	for id, drop := range e.ItemDrops {
		if drop != nil && drop.Dimension == key.Dimension && mathAbs(drop.Position.X-(float64(pos.X)+0.5)) <= 0.3 &&
			mathAbs(drop.Position.Y-(float64(pos.Y)+1.0)) <= 0.35 && mathAbs(drop.Position.Z-(float64(pos.Z)+0.5)) <= 0.3 {
			itemIDs = append(itemIDs, id)
		}
	}
	sort.Slice(itemIDs, func(i, j int) bool { return itemIDs[i] < itemIDs[j] })
	for _, id := range itemIDs {
		drop := e.ItemDrops[id]
		if drop == nil {
			continue
		}
		pickedAny := false
		for range drop.Count {
			stack := inventory.ItemStack{
				ItemID: drop.ItemID, Count: 1, Damage: drop.Damage,
				BundleContents: drop.BundleContents, BundleContentCount: drop.BundleContentCount,
			}
			if !hopper.InsertOne(stack) {
				break
			}
			drop.Count--
			pickedAny = true
			if drop.Count == 0 {
				delete(e.ItemDrops, id)
				break
			}
		}
		if pickedAny {
			e.markItemDropChunkDirtyLocked(drop.Dimension, drop.Position)
			return true
		}
	}
	return false
}

func mathAbs(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
}
