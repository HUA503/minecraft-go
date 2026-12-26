package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// UsePowderSnowBucket uses a powder snow bucket on the clicked block face or
// collects a powder snow block with an empty bucket. The clicked position is
// the block being targeted, and face must be one cardinal block offset.
func (e *Engine) UsePowderSnowBucket(playerID int32, clicked, face world.BlockPos) (world.BlockPos, bool) {
	if e == nil || !world.ValidBlockCoordinates(clicked.X, clicked.Y, clicked.Z) {
		return world.BlockPos{}, false
	}
	if absInt32(face.X)+absInt32(face.Y)+absInt32(face.Z) != 1 {
		return world.BlockPos{}, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil {
		return world.BlockPos{}, false
	}
	slot := player.Inventory.SelectedHotbar
	if slot < 0 || slot >= len(player.Inventory.Slots) {
		return world.BlockPos{}, false
	}
	selected := &player.Inventory.Slots[slot]
	if selected.Count <= 0 {
		return world.BlockPos{}, false
	}
	if selected.ItemID == inventory.ItemPowderSnowBucket {
		target := world.BlockPos{X: clicked.X + face.X, Y: clicked.Y + face.Y, Z: clicked.Z + face.Z}
		if !world.ValidBlockCoordinates(target.X, target.Y, target.Z) || e.World[target.ToChunkPos()] == nil ||
			!inventory.IsReplaceableBlock(e.getBlockLocked(target.X, target.Y, target.Z)) {
			return world.BlockPos{}, false
		}
		e.setBlockLocked(target.X, target.Y, target.Z, inventory.ItemPowderSnow)
		if e.getBlockLocked(target.X, target.Y, target.Z) != inventory.ItemPowderSnow {
			return world.BlockPos{}, false
		}
		if player.GameMode != 1 {
			*selected = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}
		}
		return target, true
	}
	if selected.ItemID != inventory.ItemBucket || e.World[clicked.ToChunkPos()] == nil ||
		e.getBlockLocked(clicked.X, clicked.Y, clicked.Z) != inventory.ItemPowderSnow {
		return world.BlockPos{}, false
	}
	if player.GameMode != 1 && selected.Count > 1 {
		trial := *player.Inventory
		trial.Slots[slot].Count--
		if remaining := trial.AddItemStack(inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1}); remaining != 0 {
			return world.BlockPos{}, false
		}
		e.setBlockLocked(clicked.X, clicked.Y, clicked.Z, inventory.ItemAir)
		if e.getBlockLocked(clicked.X, clicked.Y, clicked.Z) != inventory.ItemAir {
			return world.BlockPos{}, false
		}
		*player.Inventory = trial
	} else {
		e.setBlockLocked(clicked.X, clicked.Y, clicked.Z, inventory.ItemAir)
		if e.getBlockLocked(clicked.X, clicked.Y, clicked.Z) != inventory.ItemAir {
			return world.BlockPos{}, false
		}
		if player.GameMode != 1 {
			*selected = inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1}
		}
	}
	return clicked, true
}
