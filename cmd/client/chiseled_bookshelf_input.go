package main

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/protocol"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/sound"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func chiseledBookshelfSlotAtHit(pos world.BlockPos, face world.BlockPos, hit sim.Vec3, facing int) (int, bool) {
	front := [...]world.BlockPos{{Z: -1}, {X: 1}, {Z: 1}, {X: -1}}
	if facing < 0 || facing >= len(front) || face != front[facing] {
		return 0, false
	}
	var columnPosition float64
	switch facing {
	case 0:
		columnPosition = 1 - (hit.X - float64(pos.X))
	case 1:
		columnPosition = 1 - (hit.Z - float64(pos.Z))
	case 2:
		columnPosition = hit.X - float64(pos.X)
	case 3:
		columnPosition = hit.Z - float64(pos.Z)
	}
	column := int(columnPosition * 3)
	if column < 0 {
		column = 0
	} else if column > 2 {
		column = 2
	}
	row := 0
	if hit.Y-float64(pos.Y) <= 0.5 {
		row = 1
	}
	return row*3 + column, true
}

func (c *Client) useChiseledBookshelf() bool {
	if c == nil || !c.isLocal || c.engine == nil || c.player == nil || c.player.Inventory == nil || !c.hasTarget {
		return false
	}
	state := c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)
	facing, _, ok := inventory.ChiseledBookshelfStateProperties(state)
	if !ok {
		return false
	}
	slot, ok := chiseledBookshelfSlotAtHit(c.targetedPos, c.targetedFace, c.targetedHitPos, facing)
	if !ok {
		return false
	}
	wasOccupied := !c.engine.ChestSnapshot(c.targetedPos).Slots[slot].IsEmpty()
	if !c.engine.UseChiseledBookshelfSlot(c.player.ID, c.targetedPos, slot) {
		c.placeCooldown = 0.15
		return true
	}
	state = c.engine.GetBlock(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)
	c.RebuildAffectedMeshes(c.targetedPos)
	if c.conn != nil {
		_ = c.sendPacket(&protocol.BlockUpdatePacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, BlockID: state})
	}
	if wasOccupied {
		sound.PlayHardwareFeedback("minecraft:block.chiseled_bookshelf.take_book")
	} else {
		sound.PlayHardwareFeedback("minecraft:block.chiseled_bookshelf.insert")
	}
	c.placeCooldown = 0.3
	c.isSwinging = true
	c.swingProgress = 0
	return true
}
