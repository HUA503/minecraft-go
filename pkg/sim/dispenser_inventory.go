package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func (e *Engine) DispenserSnapshot(pos world.BlockPos) inventory.DispenserBlockEntity {
	chest := e.ChestSnapshot(pos)
	var dispenser inventory.DispenserBlockEntity
	copy(dispenser.Slots[:], chest.Slots[:len(dispenser.Slots)])
	for slot := range dispenser.Slots {
		dispenser.Slots[slot].Components = cloneNBTCompound(dispenser.Slots[slot].Components)
	}
	return dispenser
}

func validDispenserInventory(dispenser inventory.DispenserBlockEntity) bool {
	for _, stack := range dispenser.Slots {
		if stack.IsEmpty() {
			if stack != (inventory.ItemStack{}) {
				return false
			}
			continue
		}
		if stack.ItemID <= inventory.ItemAir || stack.Count <= 0 || stack.Count > inventory.GetMaxStackSize(stack.ItemID) || stack.Damage < 0 || stack.Damage > 32767 {
			return false
		}
		if inventory.IsBundleItem(stack.ItemID) {
			if !inventory.ValidateBundleContents(stack.ItemID, stack.Count, stack.BundleContents, stack.BundleContentCount) {
				return false
			}
		} else if stack.BundleContentCount != 0 || stack.BundleContents != ([inventory.BundleCapacity]inventory.BundleContentStack{}) {
			return false
		}
	}
	return true
}

func (e *Engine) UpdateDispenser(pos world.BlockPos, update func(inventory.DispenserBlockEntity) inventory.DispenserBlockEntity) bool {
	if e == nil || update == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if !inventory.IsDispenserBlock(e.getBlockLocked(pos.X, pos.Y, pos.Z)) {
		return false
	}
	key := ChestKey{Dimension: e.CurrentDimension, Position: pos}
	var current inventory.DispenserBlockEntity
	if chest := e.chests[key]; chest != nil {
		copy(current.Slots[:], chest.Slots[:len(current.Slots)])
		for slot := range current.Slots {
			current.Slots[slot].Components = cloneNBTCompound(current.Slots[slot].Components)
		}
	}
	updated := update(current)
	if !validDispenserInventory(updated) {
		return false
	}
	if e.chests == nil {
		e.chests = make(map[ChestKey]*inventory.ChestBlockEntity)
	}
	chest := &inventory.ChestBlockEntity{LastInteractedSlot: -1}
	copy(chest.Slots[:], updated.Slots[:])
	e.chests[key] = chest
	e.markChunkDirtyLocked(key.Dimension, pos)
	return true
}
