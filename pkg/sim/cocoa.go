package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

var cocoaFacingOffsets = [...]world.BlockPos{
	{Z: -1}, // north
	{X: 1},  // east
	{Z: 1},  // south
	{X: -1}, // west
}

// UseCocoaBeansOnLog places a young cocoa pod on the clicked horizontal face
// of a jungle log/wood block and consumes one bean outside Creative mode.
func (e *Engine) UseCocoaBeansOnLog(playerID int32, logPos world.BlockPos, face world.BlockPos) (world.BlockPos, bool) {
	facing := -1
	for index, offset := range cocoaFacingOffsets {
		if face == offset {
			facing = index
			break
		}
	}
	if facing < 0 {
		return world.BlockPos{}, false
	}
	podPos := world.BlockPos{X: logPos.X + face.X, Y: logPos.Y + face.Y, Z: logPos.Z + face.Z}
	if !world.ValidBlockCoordinates(podPos.X, podPos.Y, podPos.Z) {
		return world.BlockPos{}, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil || e.World[logPos.ToChunkPos()] == nil || e.World[podPos.ToChunkPos()] == nil ||
		!inventory.IsCocoaSupportBlock(e.getBlockLocked(logPos.X, logPos.Y, logPos.Z)) ||
		!inventory.IsReplaceableBlock(e.getBlockLocked(podPos.X, podPos.Y, podPos.Z)) {
		return world.BlockPos{}, false
	}
	slotIndex := player.Inventory.SelectedHotbar
	if slotIndex < 0 || slotIndex >= len(player.Inventory.Slots) {
		return world.BlockPos{}, false
	}
	slot := &player.Inventory.Slots[slotIndex]
	if slot.ItemID != inventory.ItemCocoaBeans || slot.Count < 1 {
		return world.BlockPos{}, false
	}
	state := inventory.CocoaPodBlockState(facing, 0)
	e.setBlockLocked(podPos.X, podPos.Y, podPos.Z, state)
	if player.GameMode != 1 {
		slot.Count--
		if slot.Count == 0 {
			*slot = inventory.ItemStack{}
		}
	}
	return podPos, e.getBlockLocked(podPos.X, podPos.Y, podPos.Z) == state
}

// UseBoneMealOnCocoaPod advances a supported pod by one age and only consumes
// bone meal when the pod can grow.
func (e *Engine) UseBoneMealOnCocoaPod(playerID int32, pos world.BlockPos) (int32, bool) {
	if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return 0, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil || e.World[pos.ToChunkPos()] == nil {
		return 0, false
	}
	facing, age, ok := inventory.CocoaPodStateProperties(e.getBlockLocked(pos.X, pos.Y, pos.Z))
	if !ok || age >= 2 {
		return 0, false
	}
	offset := cocoaFacingOffsets[facing]
	if !inventory.IsCocoaSupportBlock(e.getBlockLocked(pos.X-offset.X, pos.Y-offset.Y, pos.Z-offset.Z)) {
		return 0, false
	}
	slotIndex := player.Inventory.SelectedHotbar
	if slotIndex < 0 || slotIndex >= len(player.Inventory.Slots) {
		return 0, false
	}
	slot := &player.Inventory.Slots[slotIndex]
	if slot.ItemID != inventory.ItemBoneMeal || slot.Count < 1 {
		return 0, false
	}
	state := inventory.CocoaPodBlockState(facing, age+1)
	e.setBlockLocked(pos.X, pos.Y, pos.Z, state)
	if player.GameMode != 1 {
		slot.Count--
		if slot.Count == 0 {
			*slot = inventory.ItemStack{}
		}
	}
	return state, true
}

func (e *Engine) randomTickCocoaPodLocked(pos world.BlockPos, state int32) bool {
	facing, age, ok := inventory.CocoaPodStateProperties(state)
	if !ok {
		return false
	}
	offset := cocoaFacingOffsets[facing]
	support := e.getBlockLocked(pos.X-offset.X, pos.Y-offset.Y, pos.Z-offset.Z)
	if !inventory.IsCocoaSupportBlock(support) {
		e.setBlockLocked(pos.X, pos.Y, pos.Z, 0)
		count := 1
		if age == 2 {
			count = 3
		}
		e.spawnItemDropLocked(inventory.ItemCocoaBeans, count, Vec3{X: float64(pos.X) + .5, Y: float64(pos.Y) + .5, Z: float64(pos.Z) + .5}, Vec3{Y: .18}, .2)
		return false
	}
	if age < 2 && e.nextRandomTickValueLocked()%5 == 0 {
		e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.CocoaPodBlockState(facing, age+1))
		return true
	}
	return false
}

func (e *Engine) cocoaPodDropCount(age int) int {
	if age < 2 {
		return 1
	}
	return 3
}

func (e *Engine) breakCocoaPod(playerID int32, pos world.BlockPos, state int32, collect bool) (int32, bool) {
	if !inventory.IsCocoaPod(state) || !e.SetBlockChecked(pos.X, pos.Y, pos.Z, 0) {
		return 0, false
	}
	_, age, _ := inventory.CocoaPodStateProperties(state)
	count := e.cocoaPodDropCount(age)
	if collect {
		e.mu.Lock()
		if player := e.Players[playerID]; player != nil && player.Inventory != nil {
			if remaining := player.Inventory.AddItem(inventory.ItemCocoaBeans, count); remaining > 0 {
				e.spawnItemDropLocked(inventory.ItemCocoaBeans, remaining, Vec3{X: float64(pos.X) + .5, Y: float64(pos.Y) + .5, Z: float64(pos.Z) + .5}, Vec3{Y: .18}, .2)
			}
		}
		e.mu.Unlock()
	} else {
		e.SpawnItemDropWithDelay(inventory.ItemCocoaBeans, count, Vec3{X: float64(pos.X) + .5, Y: float64(pos.Y) + .5, Z: float64(pos.Z) + .5}, Vec3{Y: .18}, .2)
	}
	return inventory.ItemCocoaBeans, true
}

func (e *Engine) removeUnsupportedCocoaPods(playerID int32, support world.BlockPos, collect bool) {
	for facing, outward := range cocoaFacingOffsets {
		podPos := world.BlockPos{X: support.X + outward.X, Y: support.Y + outward.Y, Z: support.Z + outward.Z}
		if !world.ValidBlockCoordinates(podPos.X, podPos.Y, podPos.Z) {
			continue
		}
		state := e.GetBlock(podPos.X, podPos.Y, podPos.Z)
		podFacing, _, ok := inventory.CocoaPodStateProperties(state)
		if ok && podFacing == facing {
			_, _ = e.breakCocoaPod(playerID, podPos, state, collect)
		}
	}
}
