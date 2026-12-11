package sim

import (
	"math"
	"reflect"
	"sort"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

const (
	itemDropMergeHorizontalReach = 0.75
	itemDropMergeVerticalReach   = 0.25
	itemDropNeverPickupDelay     = 32767.0 / 20.0
)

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
		for dx := int64(-1); dx <= 1 && drop.Count > 0 && drop.Count < maxStack; dx++ {
			for dy := int64(-1); dy <= 1 && drop.Count > 0 && drop.Count < maxStack; dy++ {
				for dz := int64(-1); dz <= 1 && drop.Count > 0 && drop.Count < maxStack; dz++ {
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
						receiver, donor := target, drop
						donorID := id
						if drop.Count >= target.Count {
							receiver, donor = drop, target
							donorID = targetID
						}
						receiverPosition, donorPosition := receiver.Position, donor.Position
						receiver.Count += donor.Count
						receiver.Age = math.Min(receiver.Age, donor.Age)
						receiver.PickupDelay = math.Max(receiver.PickupDelay, donor.PickupDelay)
						e.markItemDropChunkDirtyLocked(receiver.Dimension, receiverPosition)
						e.markItemDropChunkDirtyLocked(donor.Dimension, donorPosition)
						e.markItemDropChunkDirtyLocked(receiver.Dimension, receiver.Position)
						delete(e.ItemDrops, donorID)
						if donorID == id {
							break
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
		x:         int64(math.Floor(drop.Position.X / itemDropMergeHorizontalReach)),
		y:         int64(math.Floor(drop.Position.Y / itemDropMergeVerticalReach)),
		z:         int64(math.Floor(drop.Position.Z / itemDropMergeHorizontalReach)),
		itemID:    drop.ItemID,
		damage:    drop.Damage,
	}
}

func itemDropsCanMerge(a, b *ItemDrop) bool {
	return a != nil && b != nil && a.Dimension == b.Dimension && a.ItemID == b.ItemID && a.Damage == b.Damage &&
		reflect.DeepEqual(a.Components, b.Components) &&
		a.BundleContentCount == 0 && b.BundleContentCount == 0 && a.Age < 300 && b.Age < 300 &&
		a.PickupDelay != itemDropNeverPickupDelay && b.PickupDelay != itemDropNeverPickupDelay &&
		a.Count+b.Count <= inventory.GetMaxStackSize(a.ItemID)
}

func itemDropsAreClose(a, b *ItemDrop) bool {
	dx := a.Position.X - b.Position.X
	dy := a.Position.Y - b.Position.Y
	dz := a.Position.Z - b.Position.Z
	return math.Abs(dx) < itemDropMergeHorizontalReach && math.Abs(dz) < itemDropMergeHorizontalReach && math.Abs(dy) < itemDropMergeVerticalReach
}
