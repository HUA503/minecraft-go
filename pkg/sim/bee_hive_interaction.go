package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// HarvestBeeHive collects honey from a full bee nest or beehive. It reports
// targeted separately so an empty hand or an unripe hive does not place a
// held block against the hive. A lit campfire below the hive prevents nearby
// bees from becoming angry, matching the basic vanilla smoke safeguard.
func (e *Engine) HarvestBeeHive(playerID int32, pos world.BlockPos) (targeted, harvested bool) {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return false, false
	}
	dimension := e.GetDimension()
	chunkPos := pos.ToChunkPos()
	chunk, err := e.GetChunkInDimensionWithError(dimension, chunkPos)
	if err != nil || chunk == nil {
		return false, false
	}
	e.mobMu.Lock()
	defer e.mobMu.Unlock()
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.CurrentDimension != dimension || e.World[chunkPos] != chunk {
		return false, false
	}
	blockID := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	itemID, facing, honey, ok := inventory.BeeHiveStateProperties(blockID)
	if !ok {
		return false, false
	}
	player := e.Players[playerID]
	if player == nil || !player.IsAlive || player.Inventory == nil || player.GameMode == 3 {
		return true, false
	}
	selected := player.Inventory.SelectedHotbar
	if selected < 0 || selected >= 9 || selected >= len(player.Inventory.Slots) {
		return true, false
	}
	tool := &player.Inventory.Slots[selected]
	if honey < 5 || tool.Count <= 0 || tool.ItemID != inventory.ItemShears && tool.ItemID != inventory.ItemGlassBottle {
		return true, false
	}
	harvestToolID := tool.ItemID
	if harvestToolID == inventory.ItemGlassBottle && player.GameMode != 1 && tool.Count == 1 {
		*tool = inventory.ItemStack{ItemID: inventory.ItemHoneyBottle, Count: 1}
	} else {
		if harvestToolID == inventory.ItemShears {
			e.giveItemOrDropLocked(playerID, inventory.ItemHoneycomb, 3, pos)
			if player.GameMode != 1 {
				inventory.ApplyToolWear(tool)
			}
		} else {
			if player.GameMode != 1 {
				tool.Count--
			}
			e.giveItemOrDropLocked(playerID, inventory.ItemHoneyBottle, 1, pos)
		}
	}
	e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.BeeHiveBlockState(itemID, facing, 0))
	smoke := e.beeHiveHasCampfireSmokeLocked(pos)
	if !smoke {
		for _, bee := range e.Mobs {
			if validMobState(bee) && bee.Dimension == dimension && bee.Type == MobBee && bee.Position.DistanceTo(Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 0.5, Z: float64(pos.Z) + 0.5}) <= 8 {
				bee.BeeAngry = true
				e.markMobChunkDirtyLocked(bee.Dimension, bee.Position)
			}
		}
	}
	eventType := "bee_hive_harvested"
	if harvestToolID == inventory.ItemGlassBottle {
		if smoke {
			eventType = "bee_honey_bottled_safely"
		} else {
			eventType = "bee_honey_bottled"
		}
	}
	select {
	case e.Events <- WorldEvent{Type: eventType, PlayerID: playerID, Position: Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 0.5, Z: float64(pos.Z) + 0.5}}:
	default:
	}
	return true, true
}

func (e *Engine) beeHiveHasCampfireSmokeLocked(pos world.BlockPos) bool {
	for y := pos.Y - 1; y >= pos.Y-5 && y > world.MinWorldY; y-- {
		state := e.getBlockLocked(pos.X, y, pos.Z)
		if _, _, lit, _, waterlogged, ok := inventory.CampfireStateProperties(state); ok {
			return lit && !waterlogged
		}
		if state != inventory.ItemAir && !inventory.IsReplaceableBlock(state) {
			return false
		}
	}
	return false
}
