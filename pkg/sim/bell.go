package sim

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// RingBell triggers the audible bell event when a player is close enough to
// use a bell. The event is consumed by clients for sound and future animation.
func (e *Engine) RingBell(playerID int32, pos world.BlockPos) bool {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return false
	}
	if _, _, _, ok := inventory.BellStateProperties(e.GetBlockIfLoaded(pos.X, pos.Y, pos.Z)); !ok {
		return false
	}
	e.mu.RLock()
	player := e.Players[playerID]
	if player == nil {
		e.mu.RUnlock()
		return false
	}
	playerPosition := player.Position
	e.mu.RUnlock()
	dx, dy, dz := playerPosition.X-(float64(pos.X)+.5), playerPosition.Y-(float64(pos.Y)+.5), playerPosition.Z-(float64(pos.Z)+.5)
	distanceSquared := dx*dx + dy*dy + dz*dz
	if math.IsNaN(distanceSquared) || math.IsInf(distanceSquared, 0) || distanceSquared > 25 {
		return false
	}
	if !e.queueBellRingEvent(playerID, pos) {
		return false
	}
	return true
}

func (e *Engine) queueBellRingEvent(playerID int32, pos world.BlockPos) bool {
	select {
	case e.Events <- WorldEvent{Type: "bell_ring", PlayerID: playerID, BlockPos: pos}:
		return true
	default:
		return false
	}
}

func (e *Engine) refreshRedstoneBellsAroundLocked(changed world.BlockPos) {
	for _, offset := range [...]world.BlockPos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {Z: 1}, {Z: -1}} {
		pos := world.BlockPos{X: changed.X + offset.X, Y: changed.Y + offset.Y, Z: changed.Z + offset.Z}
		if _, _, _, ok := inventory.BellStateProperties(e.getBlockLocked(pos.X, pos.Y, pos.Z)); ok {
			e.refreshRedstoneBellLocked(pos)
		}
	}
}

func (e *Engine) refreshRedstoneBellLocked(pos world.BlockPos) {
	state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	facing, attachment, wasPowered, ok := inventory.BellStateProperties(state)
	if !ok {
		return
	}
	powered := false
	for _, offset := range [...]world.BlockPos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {Z: 1}, {Z: -1}} {
		sourcePos := world.BlockPos{X: pos.X + offset.X, Y: pos.Y + offset.Y, Z: pos.Z + offset.Z}
		source := e.getBlockLocked(sourcePos.X, sourcePos.Y, sourcePos.Z)
		if wirePower, _, isWire := inventory.RedstoneWireStateProperties(source); isWire && wirePower > 0 || e.redstonePowerToLocked(source, sourcePos, pos) > 0 {
			powered = true
			break
		}
	}
	if powered == wasPowered {
		return
	}
	e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.BellBlockState(facing, attachment, powered))
	if powered {
		e.queueBellRingEvent(-1, pos)
	}
}

// removeUnsupportedBells removes wall, floor and ceiling bells carried by a
// block that was just mined. Tool mining creates a world drop; creative-style
// breaking gives the bell directly to the player when possible.
func (e *Engine) removeUnsupportedBells(support world.BlockPos, playerID int32, giveToPlayer bool) {
	for dx := int32(-1); dx <= 1; dx++ {
		for dy := int32(-1); dy <= 1; dy++ {
			for dz := int32(-1); dz <= 1; dz++ {
				if absInt32(dx)+absInt32(dy)+absInt32(dz) != 1 {
					continue
				}
				pos := world.BlockPos{X: support.X + dx, Y: support.Y + dy, Z: support.Z + dz}
				state := e.GetBlock(pos.X, pos.Y, pos.Z)
				sx, sy, sz, ok := inventory.BellSupportOffset(state)
				if !ok || pos.X+sx != support.X || pos.Y+sy != support.Y || pos.Z+sz != support.Z {
					continue
				}
				if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemAir) {
					continue
				}
				e.mu.Lock()
				if giveToPlayer {
					e.giveItemOrDropLocked(playerID, inventory.ItemBell, 1, pos)
				} else {
					e.spawnItemDropLocked(inventory.ItemBell, 1, Vec3{X: float64(pos.X) + .5, Y: float64(pos.Y) + .5, Z: float64(pos.Z) + .5}, Vec3{Y: .18}, .2)
				}
				e.mu.Unlock()
			}
		}
	}
}
