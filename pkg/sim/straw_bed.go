package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func (e *Engine) placeBed(playerID int32, footPos world.BlockPos, footState int32) bool {
	itemID, _, isHead, validBed := inventory.BedStateProperties(footState)
	if !validBed || isHead {
		return false
	}
	dx, dz, headState, ok := inventory.BedOtherHalf(footState)
	if !ok {
		return false
	}
	headPos := world.BlockPos{X: footPos.X + dx, Y: footPos.Y, Z: footPos.Z + dz}
	if !world.ValidBlockCoordinates(footPos.X, footPos.Y, footPos.Z) ||
		!world.ValidBlockCoordinates(headPos.X, headPos.Y, headPos.Z) || footPos.Y <= world.MinWorldY {
		return false
	}
	if !inventory.IsReplaceableBlock(e.GetBlock(footPos.X, footPos.Y, footPos.Z)) ||
		!inventory.IsReplaceableBlock(e.GetBlock(headPos.X, headPos.Y, headPos.Z)) ||
		!IsSolidBlock(e.GetBlock(footPos.X, footPos.Y-1, footPos.Z)) ||
		!IsSolidBlock(e.GetBlock(headPos.X, headPos.Y-1, headPos.Z)) {
		return false
	}
	if e.placementIntersectsPlayer(doorPosState{pos: footPos, state: footState}) ||
		e.placementIntersectsPlayer(doorPosState{pos: headPos, state: headState}) {
		return false
	}
	if !e.SetBlockChecked(footPos.X, footPos.Y, footPos.Z, footState) {
		return false
	}
	if !e.SetBlockChecked(headPos.X, headPos.Y, headPos.Z, headState) {
		_ = e.SetBlockChecked(footPos.X, footPos.Y, footPos.Z, 0)
		return false
	}
	e.consumePlacedBlockItem(playerID, itemID)
	return true
}

func (e *Engine) removeBedOtherHalf(pos world.BlockPos, state int32) {
	dx, dz, pairedState, ok := inventory.BedOtherHalf(state)
	if !ok {
		return
	}
	other := world.BlockPos{X: pos.X + dx, Y: pos.Y, Z: pos.Z + dz}
	if e.GetBlock(other.X, other.Y, other.Z) == pairedState {
		_ = e.SetBlockChecked(other.X, other.Y, other.Z, 0)
	}
}

func (e *Engine) removeUnsupportedBedAbove(supportPos world.BlockPos) int32 {
	if supportPos.Y >= world.MaxWorldY {
		return 0
	}
	bedPos := world.BlockPos{X: supportPos.X, Y: supportPos.Y + 1, Z: supportPos.Z}
	state := e.GetBlock(bedPos.X, bedPos.Y, bedPos.Z)
	itemID, _, _, isBed := inventory.BedStateProperties(state)
	if !isBed || IsSolidBlock(e.GetBlock(supportPos.X, supportPos.Y, supportPos.Z)) {
		return 0
	}
	dx, dz, pairedState, ok := inventory.BedOtherHalf(state)
	if !ok {
		return 0
	}
	other := world.BlockPos{X: bedPos.X + dx, Y: bedPos.Y, Z: bedPos.Z + dz}
	if e.GetBlock(other.X, other.Y, other.Z) == pairedState {
		_ = e.SetBlockChecked(other.X, other.Y, other.Z, 0)
	}
	if e.SetBlockChecked(bedPos.X, bedPos.Y, bedPos.Z, 0) {
		return itemID
	}
	return 0
}

// UseStrawBed reports whether sleep succeeded and whether the one-use bed was destroyed.
// Straw beds do not set a respawn point; attempts outside the Overworld destroy the bed.
func (e *Engine) UseStrawBed(playerID int32, pos world.BlockPos) (slept, destroyed bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || !player.IsAlive {
		return false, false
	}
	state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	if _, _, _, ok := inventory.StrawBedStateProperties(state); !ok {
		return false, false
	}
	removeBed := func() {
		e.setBlockLocked(pos.X, pos.Y, pos.Z, 0)
		dx, dz, pairedState, ok := inventory.StrawBedOtherHalf(state)
		if !ok {
			return
		}
		other := world.BlockPos{X: pos.X + dx, Y: pos.Y, Z: pos.Z + dz}
		if e.getBlockLocked(other.X, other.Y, other.Z) == pairedState {
			e.setBlockLocked(other.X, other.Y, other.Z, 0)
		}
	}
	if e.CurrentDimension != 0 {
		removeBed()
		return false, true
	}
	if e.WorldTime < 12542 || e.WorldTime > 23459 {
		return false, false
	}
	removeBed()
	e.WorldTime = 0
	return true, true
}

// UseBed applies the survival bed rules: it establishes a respawn point and
// skips the night in the Overworld, while beds explode in other dimensions.
func (e *Engine) UseBed(playerID int32, pos world.BlockPos) (slept, exploded bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || !player.IsAlive {
		return false, false
	}
	state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	if itemID, _, _, ok := inventory.BedStateProperties(state); !ok || !inventory.IsColoredBedItem(itemID) {
		return false, false
	}
	removeBed := func() {
		e.setBlockLocked(pos.X, pos.Y, pos.Z, 0)
		dx, dz, pairedState, ok := inventory.BedOtherHalf(state)
		if !ok {
			return
		}
		other := world.BlockPos{X: pos.X + dx, Y: pos.Y, Z: pos.Z + dz}
		if e.getBlockLocked(other.X, other.Y, other.Z) == pairedState {
			e.setBlockLocked(other.X, other.Y, other.Z, 0)
		}
	}
	if e.CurrentDimension != 0 {
		removeBed()
		cx, cy, cz := pos.X, pos.Y, pos.Z
		for dx := int32(-2); dx <= 2; dx++ {
			for dy := int32(-1); dy <= 2; dy++ {
				for dz := int32(-2); dz <= 2; dz++ {
					if dx*dx+dy*dy+dz*dz <= 5 {
						if block := e.getBlockLocked(cx+dx, cy+dy, cz+dz); block != 0 && block != 7 {
							e.setBlockLocked(cx+dx, cy+dy, cz+dz, 0)
						}
					}
				}
			}
		}
		e.applyPlayerDamageLocked(player, 20, "bed_explosion")
		return false, true
	}
	if e.WorldTime < 12542 || e.WorldTime > 23459 {
		return false, false
	}
	spawnCandidates := [...]world.BlockPos{
		{X: pos.X + 1, Y: pos.Y, Z: pos.Z}, {X: pos.X - 1, Y: pos.Y, Z: pos.Z},
		{X: pos.X, Y: pos.Y, Z: pos.Z + 1}, {X: pos.X, Y: pos.Y, Z: pos.Z - 1},
	}
	foundSpawn := false
	for _, candidate := range spawnCandidates {
		if !world.ValidBlockCoordinates(candidate.X, candidate.Y+1, candidate.Z) ||
			!IsSolidBlock(e.getBlockLocked(candidate.X, candidate.Y-1, candidate.Z)) ||
			IsSolidBlock(e.getBlockLocked(candidate.X, candidate.Y, candidate.Z)) ||
			IsSolidBlock(e.getBlockLocked(candidate.X, candidate.Y+1, candidate.Z)) {
			continue
		}
		player.SpawnPos = Vec3{X: float64(candidate.X) + 0.5, Y: float64(candidate.Y), Z: float64(candidate.Z) + 0.5}
		foundSpawn = true
		break
	}
	if !foundSpawn {
		player.SpawnPos = Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 9.0/16, Z: float64(pos.Z) + 0.5}
	}
	e.WorldTime = 0
	return true, false
}
