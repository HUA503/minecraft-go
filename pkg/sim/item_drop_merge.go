package sim

import (
	"math"
	"sort"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

const itemDropMergeRadius = 0.5

type itemDropMergeCell struct {
	dimension int
	x, y, z   int64
	itemID    int32
	damage    int
}

// mergeNearbyItemDropsLocked combines compatible drops in the loaded active
// dimension. Tick calls this while holding Engine.mu, after physics and pickup.
func (e *Engine) mergeNearbyItemDropsLocked() {
	if len(e.ItemDrops) < 2 || e.CurrentDimension < 0 || e.CurrentDimension >= len(e.DimensionWorlds) {
		return
	}

	ids := make([]int32, 0, len(e.ItemDrops))
	for id := range e.ItemDrops {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	nearby := make(map[itemDropMergeCell][]int32, len(ids))
	loaded := e.DimensionWorlds[e.CurrentDimension]

	for _, id := range ids {
		drop := e.ItemDrops[id]
		if !validItemDropState(drop) || drop.Dimension != e.CurrentDimension || drop.BundleContentCount != 0 {
			continue
		}
		chunkPos := itemDropBlockPos(drop.Position).ToChunkPos()
		if _, unloading := e.unloadingChunks[chunkRuntimeKey{Dimension: drop.Dimension, Position: chunkPos}]; unloading {
			continue
		}
		if len(loaded) > 0 && loaded[chunkPos] == nil {
			continue
		}

		cell := dropMergeCell(drop)
		maxStack := inventory.GetMaxStackSize(drop.ItemID)
		for dx := int64(-1); dx <= 1 && drop.Count < maxStack; dx++ {
			for dy := int64(-1); dy <= 1 && drop.Count < maxStack; dy++ {
				for dz := int64(-1); dz <= 1 && drop.Count < maxStack; dz++ {
					key := itemDropMergeCell{
						dimension: cell.dimension,
						x:         cell.x + dx,
						y:         cell.y + dy,
						z:         cell.z + dz,
						itemID:    cell.itemID,
						damage:    cell.damage,
					}
					for _, targetID := range nearby[key] {
						target := e.ItemDrops[targetID]
						if target == nil || target.Count >= inventory.GetMaxStackSize(target.ItemID) || !itemDropsCanMerge(target, drop) || !itemDropsAreClose(target, drop) {
							continue
						}
						space := inventory.GetMaxStackSize(target.ItemID) - target.Count
						moved := min(space, drop.Count)
						if moved <= 0 {
							continue
						}
						previousTargetPosition := target.Position
						previousDropPosition := drop.Position
						target.Count += moved
						drop.Count -= moved
						target.Age = math.Min(target.Age, drop.Age)
						target.PickupDelay = math.Min(target.PickupDelay, drop.PickupDelay)
						e.markItemDropChunkDirtyLocked(target.Dimension, previousTargetPosition)
						e.markItemDropChunkDirtyLocked(drop.Dimension, previousDropPosition)
						e.markItemDropChunkDirtyLocked(target.Dimension, target.Position)
						if drop.Count == 0 {
							delete(e.ItemDrops, id)
						}
					}
				}
			}
		}
		if drop.Count > 0 && drop.Count < maxStack {
			nearby[cell] = append(nearby[cell], id)
		}
	}
}

func dropMergeCell(drop *ItemDrop) itemDropMergeCell {
	return itemDropMergeCell{
		dimension: drop.Dimension,
		x:         int64(math.Floor(drop.Position.X / itemDropMergeRadius)),
		y:         int64(math.Floor(drop.Position.Y / itemDropMergeRadius)),
		z:         int64(math.Floor(drop.Position.Z / itemDropMergeRadius)),
		itemID:    drop.ItemID,
		damage:    drop.Damage,
	}
}

func itemDropsCanMerge(a, b *ItemDrop) bool {
	return a != nil && b != nil && a.Dimension == b.Dimension && a.ItemID == b.ItemID && a.Damage == b.Damage &&
		a.BundleContentCount == 0 && b.BundleContentCount == 0
}

func itemDropsAreClose(a, b *ItemDrop) bool {
	dx := a.Position.X - b.Position.X
	dy := a.Position.Y - b.Position.Y
	dz := a.Position.Z - b.Position.Z
	return dx*dx+dy*dy+dz*dz <= itemDropMergeRadius*itemDropMergeRadius
}
