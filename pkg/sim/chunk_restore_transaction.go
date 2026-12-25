package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// chunkRestoreRuntimeSnapshot keeps only the affected chunk's runtime records,
// so a failed multi-entity restore can roll back without cloning world maps.
type chunkRestoreRuntimeSnapshot struct {
	dimension      int
	position       world.ChunkPos
	furnaces       map[FurnaceKey]*inventory.FurnaceBlockEntity
	hoppers        map[HopperKey]*inventory.HopperBlockEntity
	crafters       map[CrafterKey]*inventory.CrafterBlockEntity
	chests         map[ChestKey]*inventory.ChestBlockEntity
	campfires      map[FurnaceKey]*inventory.CampfireBlockEntity
	itemFrames     map[ItemFrameKey]ItemFrameEntity
	itemDrops      map[int32]*ItemDrop
	mobs           map[int32]*MobEntity
	composterTicks map[composterRuntimeKey]int64
	vaultTicks     map[VaultKey]struct{}
	nextItemDropID int32
	nextMobID      int32
}

// snapshotChunkRestoreStateLocked requires Engine.mu and Engine.mobMu to be held.
func snapshotChunkRestoreStateLocked(e *Engine, dimension int, position world.ChunkPos) chunkRestoreRuntimeSnapshot {
	snapshot := chunkRestoreRuntimeSnapshot{
		dimension: dimension, position: position,
		furnaces:       make(map[FurnaceKey]*inventory.FurnaceBlockEntity),
		hoppers:        make(map[HopperKey]*inventory.HopperBlockEntity),
		crafters:       make(map[CrafterKey]*inventory.CrafterBlockEntity),
		chests:         make(map[ChestKey]*inventory.ChestBlockEntity),
		campfires:      make(map[FurnaceKey]*inventory.CampfireBlockEntity),
		itemFrames:     make(map[ItemFrameKey]ItemFrameEntity),
		itemDrops:      make(map[int32]*ItemDrop),
		mobs:           make(map[int32]*MobEntity),
		composterTicks: make(map[composterRuntimeKey]int64),
		vaultTicks:     make(map[VaultKey]struct{}),
		nextItemDropID: e.nextItemDropID,
		nextMobID:      e.nextMobID,
	}
	for key, value := range e.furnaces {
		if key.Dimension == dimension && key.Position.ToChunkPos() == position {
			snapshot.furnaces[key] = value
		}
	}
	for key, value := range e.hoppers {
		if key.Dimension == dimension && key.Position.ToChunkPos() == position {
			snapshot.hoppers[key] = value
		}
	}
	for key, value := range e.crafters {
		if key.Dimension == dimension && key.Position.ToChunkPos() == position {
			snapshot.crafters[key] = value
		}
	}
	for key, value := range e.chests {
		if key.Dimension == dimension && key.Position.ToChunkPos() == position {
			snapshot.chests[key] = value
		}
	}
	for key, value := range e.campfires {
		if key.Dimension == dimension && key.Position.ToChunkPos() == position {
			snapshot.campfires[key] = value
		}
	}
	for key, value := range e.itemFrames {
		if key.Dimension == dimension && key.Position.ToChunkPos() == position {
			snapshot.itemFrames[key] = value
		}
	}
	for id, value := range e.ItemDrops {
		if value != nil && value.Dimension == dimension && itemDropBlockPos(value.Position).ToChunkPos() == position {
			snapshot.itemDrops[id] = value
		}
	}
	for id, value := range e.Mobs {
		if value != nil && value.Dimension == dimension && mobBlockPos(value.Position).ToChunkPos() == position {
			snapshot.mobs[id] = value
		}
	}
	for key, value := range e.composterReadyAt {
		if key.Dimension == dimension && key.Position.ToChunkPos() == position {
			snapshot.composterTicks[key] = value
		}
	}
	for key := range e.vaultStateTicks {
		if key.Dimension == dimension && key.Position.ToChunkPos() == position {
			snapshot.vaultTicks[key] = struct{}{}
		}
	}
	return snapshot
}

// rollbackLocked requires Engine.mu and Engine.mobMu to be held.
func (s chunkRestoreRuntimeSnapshot) rollbackLocked(e *Engine) {
	for key := range e.furnaces {
		if key.Dimension == s.dimension && key.Position.ToChunkPos() == s.position {
			delete(e.furnaces, key)
		}
	}
	for key, value := range s.furnaces {
		e.furnaces[key] = value
	}
	for key := range e.hoppers {
		if key.Dimension == s.dimension && key.Position.ToChunkPos() == s.position {
			delete(e.hoppers, key)
		}
	}
	for key, value := range s.hoppers {
		e.hoppers[key] = value
	}
	for key := range e.crafters {
		if key.Dimension == s.dimension && key.Position.ToChunkPos() == s.position {
			delete(e.crafters, key)
		}
	}
	for key, value := range s.crafters {
		e.crafters[key] = value
	}
	for key := range e.chests {
		if key.Dimension == s.dimension && key.Position.ToChunkPos() == s.position {
			delete(e.chests, key)
		}
	}
	for key, value := range s.chests {
		e.chests[key] = value
	}
	for key := range e.campfires {
		if key.Dimension == s.dimension && key.Position.ToChunkPos() == s.position {
			delete(e.campfires, key)
		}
	}
	for key, value := range s.campfires {
		e.campfires[key] = value
	}
	for key := range e.itemFrames {
		if key.Dimension == s.dimension && key.Position.ToChunkPos() == s.position {
			delete(e.itemFrames, key)
		}
	}
	for key, value := range s.itemFrames {
		e.itemFrames[key] = value
	}
	for id, value := range e.ItemDrops {
		if value != nil && value.Dimension == s.dimension && itemDropBlockPos(value.Position).ToChunkPos() == s.position {
			delete(e.ItemDrops, id)
		}
	}
	for id, value := range s.itemDrops {
		e.ItemDrops[id] = value
	}
	for id, value := range e.Mobs {
		if value != nil && value.Dimension == s.dimension && mobBlockPos(value.Position).ToChunkPos() == s.position {
			delete(e.Mobs, id)
		}
	}
	for id, value := range s.mobs {
		e.Mobs[id] = value
	}
	for key := range e.composterReadyAt {
		if key.Dimension == s.dimension && key.Position.ToChunkPos() == s.position {
			delete(e.composterReadyAt, key)
		}
	}
	for key, value := range s.composterTicks {
		e.composterReadyAt[key] = value
	}
	if e.vaultStateTicks == nil {
		e.vaultStateTicks = make(map[VaultKey]struct{})
	}
	for key := range e.vaultStateTicks {
		if key.Dimension == s.dimension && key.Position.ToChunkPos() == s.position {
			delete(e.vaultStateTicks, key)
		}
	}
	for key := range s.vaultTicks {
		e.vaultStateTicks[key] = struct{}{}
	}
	e.nextItemDropID = s.nextItemDropID
	e.nextMobID = s.nextMobID
}
