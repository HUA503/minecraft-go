package main

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/sound"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func woodShelfSlotAtHit(pos, face world.BlockPos, hit sim.Vec3, state int32) (int, bool) {
	frontX, frontZ, ok := inventory.WoodShelfFrontFace(state)
	if !ok || face != (world.BlockPos{X: frontX, Z: frontZ}) {
		return 0, false
	}
	var columnPosition float64
	switch face {
	case world.BlockPos{Z: -1}:
		columnPosition = 1 - (hit.X - float64(pos.X))
	case world.BlockPos{X: 1}:
		columnPosition = 1 - (hit.Z - float64(pos.Z))
	case world.BlockPos{Z: 1}:
		columnPosition = hit.X - float64(pos.X)
	case world.BlockPos{X: -1}:
		columnPosition = hit.Z - float64(pos.Z)
	default:
		return 0, false
	}
	if columnPosition < 0 || columnPosition > 1 {
		return 0, false
	}
	slot := int(columnPosition * inventory.WoodShelfSlotCount)
	if slot == inventory.WoodShelfSlotCount {
		slot--
	}
	return slot, true
}

func (c *Client) useWoodShelf() bool {
	if c == nil || !c.isLocal || c.engine == nil || c.player == nil || c.player.Inventory == nil || !c.hasTarget {
		return false
	}
	state := c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)
	slot, ok := woodShelfSlotAtHit(c.targetedPos, c.targetedFace, c.targetedHitPos, state)
	if !ok {
		return false
	}
	wasOccupied := !c.engine.ChestSnapshot(c.targetedPos).Slots[slot].IsEmpty()
	if !c.engine.UseWoodShelfSlot(c.player.ID, c.targetedPos, slot) {
		c.placeCooldown = 0.15
		return true
	}
	c.RebuildAffectedMeshes(c.targetedPos)
	if wasOccupied {
		sound.PlayHardwareFeedback("minecraft:block.shelf.take_item")
	} else {
		sound.PlayHardwareFeedback("minecraft:block.shelf.place_item")
	}
	c.placeCooldown = 0.3
	c.isSwinging = true
	c.swingProgress = 0
	return true
}
