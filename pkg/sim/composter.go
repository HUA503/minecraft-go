package sim

import (
	"fmt"
	"log"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

const composterTickNBTKey = "MinecraftGoComposterTicks"
const maxComposterTicksPerChunk = world.ChunkHeight * world.ChunkWidth * world.ChunkWidth

type composterRuntimeKey struct {
	Dimension int
	Position  world.BlockPos
}

// UseComposter applies a compostable held item, collects ready bone meal, or
// starts the maturation timer. The returned state is the state after use;
// used is true when the interaction consumed an item or collected output.
func (e *Engine) UseComposter(playerID int32, pos world.BlockPos) (state int32, used bool) {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return 0, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil {
		return 0, false
	}
	state = e.getBlockLocked(pos.X, pos.Y, pos.Z)
	level, ok := inventory.ComposterStateProperties(state)
	if !ok {
		return state, false
	}
	key := composterRuntimeKey{Dimension: e.CurrentDimension, Position: pos}
	if level == 8 {
		e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.ComposterBlockState(0))
		delete(e.composterReadyAt, key)
		e.syncComposterTicksToChunkLocked(key.Dimension, pos.ToChunkPos())
		e.giveItemOrDropLocked(playerID, inventory.ItemBoneMeal, 1, pos)
		return inventory.ComposterBlockState(0), true
	}
	if level == 7 {
		if _, scheduled := e.composterReadyAt[key]; !scheduled {
			if e.composterReadyAt == nil {
				e.composterReadyAt = make(map[composterRuntimeKey]int64)
			}
			e.composterReadyAt[key] = e.TickCount + 20
			e.syncComposterTicksToChunkLocked(key.Dimension, pos.ToChunkPos())
		}
		return state, false
	}

	selected := player.Inventory.GetSelectedItem()
	chance := inventory.ComposterItemChancePercent(selected.ItemID)
	if chance == 0 || selected.Count < 1 {
		return state, false
	}
	if player.GameMode != 1 {
		slot := player.Inventory.SelectedHotbar
		if slot < 0 || slot >= len(player.Inventory.Slots) || player.Inventory.RemoveItem(slot, 1) != nil {
			return state, false
		}
	}
	accepted := level == 0 || int(e.nextRandomTickValueLocked()%100) < chance
	if !accepted {
		return state, true
	}
	level++
	state = inventory.ComposterBlockState(level)
	e.setBlockLocked(pos.X, pos.Y, pos.Z, state)
	if level == 7 {
		if e.composterReadyAt == nil {
			e.composterReadyAt = make(map[composterRuntimeKey]int64)
		}
		e.composterReadyAt[key] = e.TickCount + 20
		e.syncComposterTicksToChunkLocked(key.Dimension, pos.ToChunkPos())
	}
	return state, true
}

func (e *Engine) syncComposterTicksToChunkLocked(dim int, cp world.ChunkPos) {
	if dim < 0 || dim >= len(e.DimensionWorlds) {
		return
	}
	chunk := e.DimensionWorlds[dim][cp]
	if chunk == nil {
		return
	}
	e.writeComposterTicksToChunkLocked(dim, cp, chunk)
}

func (e *Engine) writeComposterTicksToChunkLocked(dim int, cp world.ChunkPos, chunk *world.Chunk) {
	if chunk == nil {
		return
	}
	entries := make([]nbt.Tag, 0)
	for key, due := range e.composterReadyAt {
		if key.Dimension != dim || key.Position.ToChunkPos() != cp {
			continue
		}
		entry := nbt.NewCompound()
		entry.Put("x", &nbt.IntTag{Value: key.Position.X})
		entry.Put("y", &nbt.IntTag{Value: key.Position.Y})
		entry.Put("z", &nbt.IntTag{Value: key.Position.Z})
		entry.Put("due", &nbt.LongTag{Value: due})
		entries = append(entries, entry)
	}
	if len(entries) > maxComposterTicksPerChunk {
		log.Printf("[World] Cannot persist %d composter ticks for oversized chunk %v", len(entries), cp)
		return
	}
	var tag nbt.Tag
	if len(entries) > 0 {
		tag = &nbt.ListTag{ElementType: nbt.TagCompound, Elements: entries}
	}
	if err := chunk.SetExtraNBT(composterTickNBTKey, tag); err != nil {
		log.Printf("[World] Cannot persist composter ticks for chunk %v: %v", cp, err)
		return
	}
}

func (e *Engine) restoreComposterTicksFromChunkLocked(dim int, chunk *world.Chunk) error {
	if chunk == nil || dim < 0 || dim >= len(e.DimensionWorlds) {
		return nil
	}
	tag, exists, err := chunk.ExtraNBT(composterTickNBTKey)
	if err != nil {
		return fmt.Errorf("read composter tick data: %w", err)
	}
	restored := make(map[composterRuntimeKey]int64)
	stale := false
	if exists {
		list, ok := tag.(*nbt.ListTag)
		if !ok || list.ElementType != nbt.TagCompound || len(list.Elements) > maxComposterTicksPerChunk {
			return fmt.Errorf("invalid composter tick data in chunk %v", chunk.Pos)
		}
		seen := make(map[world.BlockPos]struct{}, len(list.Elements))
		for index, element := range list.Elements {
			entry, ok := element.(*nbt.CompoundTag)
			if !ok || entry == nil {
				return fmt.Errorf("invalid composter tick entry %d in chunk %v", index, chunk.Pos)
			}
			x, xOK := entry.Get("x").(*nbt.IntTag)
			y, yOK := entry.Get("y").(*nbt.IntTag)
			z, zOK := entry.Get("z").(*nbt.IntTag)
			due, dueOK := entry.Get("due").(*nbt.LongTag)
			if !xOK || x == nil || !yOK || y == nil || !zOK || z == nil || !dueOK || due == nil || due.Value < 0 {
				return fmt.Errorf("invalid composter tick entry %d fields in chunk %v", index, chunk.Pos)
			}
			pos := world.BlockPos{X: x.Value, Y: y.Value, Z: z.Value}
			if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.ToChunkPos() != chunk.Pos {
				return fmt.Errorf("composter tick entry %d is outside chunk %v", index, chunk.Pos)
			}
			if _, duplicate := seen[pos]; duplicate {
				return fmt.Errorf("duplicate composter tick at %v", pos)
			}
			seen[pos] = struct{}{}
			level, isComposter := inventory.ComposterStateProperties(chunk.GetBlock(pos.X, pos.Y, pos.Z))
			if !isComposter || level != 7 {
				stale = true
				continue
			}
			key := composterRuntimeKey{Dimension: dim, Position: pos}
			restored[key] = due.Value
		}
	}

	// Chunks imported from vanilla saves or predating this project field may
	// contain level-7 composters with no project timer. Schedule only sections
	// whose palette can contain the ready-for-maturation state.
	readyState := inventory.ComposterBlockState(7)
	for sectionIndex, section := range chunk.Sections {
		if section == nil || section.BlockStates == nil {
			continue
		}
		paletteHasReady := false
		for _, state := range section.BlockStates.Data {
			if state == readyState {
				paletteHasReady = true
				break
			}
		}
		if !paletteHasReady {
			continue
		}
		for localY := 0; localY < world.ChunkWidth; localY++ {
			for localZ := 0; localZ < world.ChunkWidth; localZ++ {
				for localX := 0; localX < world.ChunkWidth; localX++ {
					if section.GetBlock(localX, localY, localZ) != readyState {
						continue
					}
					pos := world.BlockPos{
						X: chunk.Pos.X*world.ChunkWidth + int32(localX),
						Y: world.MinWorldY + int32(sectionIndex*world.ChunkWidth+localY),
						Z: chunk.Pos.Z*world.ChunkWidth + int32(localZ),
					}
					if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
						continue
					}
					key := composterRuntimeKey{Dimension: dim, Position: pos}
					if _, scheduled := restored[key]; scheduled {
						continue
					}
					if due, alreadyScheduled := e.composterReadyAt[key]; alreadyScheduled {
						restored[key] = due
					} else {
						restored[key] = e.TickCount + 20
					}
					stale = true
				}
			}
		}
	}
	for key, due := range restored {
		e.composterReadyAt[key] = due
	}
	if stale {
		e.writeComposterTicksToChunkLocked(dim, chunk.Pos, chunk)
	}
	return nil
}

func (e *Engine) tickCompostersLocked() {
	if e.composterReadyAt == nil {
		e.composterReadyAt = make(map[composterRuntimeKey]int64)
	}
	changedChunks := make(map[world.ChunkPos]struct{})
	for key, readyTick := range e.composterReadyAt {
		if key.Dimension != e.CurrentDimension {
			continue
		}
		cp := key.Position.ToChunkPos()
		chunk := e.DimensionWorlds[key.Dimension][cp]
		if chunk == nil {
			// Unloaded chunks keep their persisted due tick until they are loaded.
			continue
		}
		level, ok := inventory.ComposterStateProperties(chunk.GetBlock(key.Position.X, key.Position.Y, key.Position.Z))
		if !ok || level != 7 {
			delete(e.composterReadyAt, key)
			changedChunks[cp] = struct{}{}
			continue
		}
		if e.TickCount >= readyTick {
			e.setBlockLocked(key.Position.X, key.Position.Y, key.Position.Z, inventory.ComposterBlockState(8))
			delete(e.composterReadyAt, key)
			changedChunks[cp] = struct{}{}
		}
	}
	for cp := range changedChunks {
		e.syncComposterTicksToChunkLocked(e.CurrentDimension, cp)
	}
}
