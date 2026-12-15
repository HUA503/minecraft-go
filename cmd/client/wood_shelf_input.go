package main

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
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

func woodShelfDisplayTransform(pos world.BlockPos, state int32, slot int) (x, y, z, yaw float64, ok bool) {
	if slot < 0 || slot >= inventory.WoodShelfSlotCount {
		return 0, 0, 0, 0, false
	}
	frontX, frontZ, ok := inventory.WoodShelfFrontFace(state)
	if !ok {
		return 0, 0, 0, 0, false
	}
	fraction := (float64(slot) + .5) / inventory.WoodShelfSlotCount
	x, y, z = float64(pos.X)+.5, float64(pos.Y)+.5, float64(pos.Z)+.5
	if frontZ != 0 {
		if frontZ < 0 {
			x = float64(pos.X) + 1 - fraction
		} else {
			x = float64(pos.X) + fraction
		}
	} else if frontX > 0 {
		z = float64(pos.Z) + 1 - fraction
	} else {
		z = float64(pos.Z) + fraction
	}
	// The vanilla body sits at z=13..16 in model space; its display face is
	// 5/16 block behind the cell center before rotating to the shelf facing.
	x -= float64(frontX) * 5.0 / 16
	z -= float64(frontZ) * 5.0 / 16
	yaw = math.Atan2(float64(frontX), float64(frontZ)) * 180 / math.Pi
	return x, y, z, yaw, true
}

func (c *Client) drawWoodShelfDisplay(shelf sim.WoodShelfDisplay) {
	if c == nil || c.engine == nil || c.camera == nil || c.framebuf == nil {
		return
	}
	center := sim.Vec3{X: float64(shelf.Position.X) + .5, Y: float64(shelf.Position.Y) + .5, Z: float64(shelf.Position.Z) + .5}
	if math.Hypot(math.Hypot(c.camera.X-center.X, c.camera.Y-center.Y), c.camera.Z-center.Z) > 48 {
		return
	}
	for slot, itemID := range shelf.Items {
		if itemID <= inventory.ItemAir {
			continue
		}
		x, y, z, yaw, ok := woodShelfDisplayTransform(shelf.Position, shelf.BlockID, slot)
		if !ok {
			continue
		}
		if image, ok := render.GetOfficialItemImage(itemID); ok {
			c.renderItemFrameSprite(x, y, z, .13, .22, yaw, 0, 0, image)
		}
	}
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
