package sim

import (
	"fmt"
	"strings"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

const jukeboxBlockEntityID = "minecraft:jukebox"

// jukeboxRecord finds the record stored in a jukebox block entity. It accepts
// both modern lower-case item stack fields and the legacy Count field.
func jukeboxRecord(entities []*nbt.CompoundTag, pos world.BlockPos) (int, int32, bool, error) {
	for index, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if id == nil || id.Value != jukeboxBlockEntityID {
			continue
		}
		x, xOK := entity.Get("x").(*nbt.IntTag)
		y, yOK := entity.Get("y").(*nbt.IntTag)
		z, zOK := entity.Get("z").(*nbt.IntTag)
		if !xOK || !yOK || !zOK || x.Value != pos.X || y.Value != pos.Y || z.Value != pos.Z {
			continue
		}
		raw := entity.Get("RecordItem")
		if raw == nil {
			return index, inventory.ItemAir, false, nil
		}
		record, ok := raw.(*nbt.CompoundTag)
		if !ok {
			return index, inventory.ItemAir, false, fmt.Errorf("invalid RecordItem in jukebox at %v", pos)
		}
		name, ok := record.Get("id").(*nbt.StringTag)
		if !ok || name.Value == "" {
			return index, inventory.ItemAir, false, fmt.Errorf("invalid record ID in jukebox at %v", pos)
		}
		itemID, ok := inventory.ItemIDByRegistryName(name.Value)
		if !ok || !isMusicDisc(itemID) {
			return index, inventory.ItemAir, false, fmt.Errorf("unsupported jukebox record %q at %v", name.Value, pos)
		}
		count := 0
		switch countTag := record.Get("count").(type) {
		case *nbt.IntTag:
			count = int(countTag.Value)
		case *nbt.ByteTag:
			count = int(countTag.Value)
		case *nbt.ShortTag:
			count = int(countTag.Value)
		default:
			return index, inventory.ItemAir, false, fmt.Errorf("invalid record count in jukebox at %v", pos)
		}
		if count != 1 {
			return index, inventory.ItemAir, false, fmt.Errorf("jukebox at %v contains record count %d, want 1", pos, count)
		}
		return index, itemID, true, nil
	}
	return -1, inventory.ItemAir, false, nil
}

func isMusicDisc(itemID int32) bool {
	definition, ok := inventory.ModernCreativeItemByID(itemID)
	return ok && strings.HasPrefix(definition.Name, "minecraft:music_disc_")
}

// musicDiscComparatorOutput returns the Java Edition comparator strength for
// each vanilla music disc. These values are defined by each jukebox-song data
// entry, not by the disc's item ID.
func musicDiscComparatorOutput(itemID int32) int {
	switch itemID {
	case inventory.ItemMusicDisc13:
		return 1
	case inventory.ItemMusicDiscCat:
		return 2
	case inventory.ItemMusicDiscBlocks:
		return 3
	case inventory.ItemMusicDiscChirp:
		return 4
	case inventory.ItemMusicDiscFar:
		return 5
	case inventory.ItemMusicDiscMall:
		return 6
	case inventory.ItemMusicDiscMellohi, inventory.ItemMusicDiscFlurry:
		return 7
	case inventory.ItemMusicDiscBounce, inventory.ItemMusicDiscStal:
		return 8
	case inventory.ItemMusicDiscLavaChicken, inventory.ItemMusicDiscStrad:
		return 9
	case inventory.ItemMusicDiscTears, inventory.ItemMusicDiscWard:
		return 10
	case inventory.ItemMusicDisc11, inventory.ItemMusicDiscCreatorMusicBox:
		return 11
	case inventory.ItemMusicDiscWait, inventory.ItemMusicDiscCreator:
		return 12
	case inventory.ItemMusicDiscPigstep, inventory.ItemMusicDiscPrecipice:
		return 13
	case inventory.ItemMusicDiscOtherside, inventory.ItemMusicDiscRelic:
		return 14
	case inventory.ItemMusicDisc5:
		return 15
	default:
		return 0
	}
}

func (e *Engine) jukeboxComparatorOutputLocked(pos world.BlockPos) int {
	if e.CurrentDimension < 0 || e.CurrentDimension >= len(e.DimensionWorlds) {
		return 0
	}
	chunk := e.DimensionWorlds[e.CurrentDimension][pos.ToChunkPos()]
	if chunk == nil {
		return 0
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return 0
	}
	_, itemID, hasRecord, err := jukeboxRecord(entities, pos)
	if err != nil || !hasRecord {
		return 0
	}
	return musicDiscComparatorOutput(itemID)
}

func jukeboxBlockEntity(pos world.BlockPos, recordID int32) (*nbt.CompoundTag, error) {
	name, ok := inventory.ItemRegistryName(recordID)
	if !ok || !isMusicDisc(recordID) {
		return nil, fmt.Errorf("item %d is not a registered music disc", recordID)
	}
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: jukeboxBlockEntityID})
	entity.Put("x", &nbt.IntTag{Value: pos.X})
	entity.Put("y", &nbt.IntTag{Value: pos.Y})
	entity.Put("z", &nbt.IntTag{Value: pos.Z})
	record := nbt.NewCompound()
	record.Put("id", &nbt.StringTag{Value: name})
	record.Put("count", &nbt.IntTag{Value: 1})
	entity.Put("RecordItem", record)
	return entity, nil
}

// JukeboxBlockEntitySnapshot returns the persisted NBT state for a loaded jukebox.
func (e *Engine) JukeboxBlockEntitySnapshot(pos world.BlockPos) (*nbt.CompoundTag, error) {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return nil, fmt.Errorf("invalid jukebox position %v", pos)
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.CurrentDimension < 0 || e.CurrentDimension >= len(e.DimensionWorlds) {
		return nil, fmt.Errorf("invalid current dimension %d", e.CurrentDimension)
	}
	if e.getBlockLocked(pos.X, pos.Y, pos.Z) != inventory.ItemJukebox {
		return nil, fmt.Errorf("no jukebox at %v", pos)
	}
	chunk := e.DimensionWorlds[e.CurrentDimension][pos.ToChunkPos()]
	if chunk == nil {
		return nil, fmt.Errorf("jukebox chunk at %v is not loaded", pos)
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return nil, fmt.Errorf("read jukebox block entities at %v: %w", pos, err)
	}
	index, _, _, err := jukeboxRecord(entities, pos)
	if err != nil {
		return nil, err
	}
	if index >= 0 {
		return cloneNBTCompound(entities[index]), nil
	}
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: jukeboxBlockEntityID})
	entity.Put("x", &nbt.IntTag{Value: pos.X})
	entity.Put("y", &nbt.IntTag{Value: pos.Y})
	entity.Put("z", &nbt.IntTag{Value: pos.Z})
	return entity, nil
}

// ApplyJukeboxBlockEntitySnapshot validates and replaces one loaded jukebox state.
func (e *Engine) ApplyJukeboxBlockEntitySnapshot(pos world.BlockPos, snapshot *nbt.CompoundTag) error {
	if e == nil || snapshot == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return fmt.Errorf("invalid jukebox snapshot or position")
	}
	id, _ := snapshot.Get("id").(*nbt.StringTag)
	x, xOK := snapshot.Get("x").(*nbt.IntTag)
	y, yOK := snapshot.Get("y").(*nbt.IntTag)
	z, zOK := snapshot.Get("z").(*nbt.IntTag)
	if id == nil || id.Value != jukeboxBlockEntityID || !xOK || !yOK || !zOK || x.Value != pos.X || y.Value != pos.Y || z.Value != pos.Z {
		return fmt.Errorf("jukebox snapshot identity does not match %v", pos)
	}
	if _, _, _, err := jukeboxRecord([]*nbt.CompoundTag{snapshot}, pos); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.CurrentDimension < 0 || e.CurrentDimension >= len(e.DimensionWorlds) || e.getBlockLocked(pos.X, pos.Y, pos.Z) != inventory.ItemJukebox {
		return fmt.Errorf("no loaded jukebox at %v", pos)
	}
	chunk := e.DimensionWorlds[e.CurrentDimension][pos.ToChunkPos()]
	if chunk == nil {
		return fmt.Errorf("jukebox chunk at %v is not loaded", pos)
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return fmt.Errorf("read jukebox block entities at %v: %w", pos, err)
	}
	index, _, _, err := jukeboxRecord(entities, pos)
	if err != nil {
		return err
	}
	copy := cloneNBTCompound(snapshot)
	if index >= 0 {
		entities[index] = copy
	} else {
		entities = append(entities, copy)
	}
	if err := chunk.SetBlockEntities(entities); err != nil {
		return fmt.Errorf("apply jukebox state at %v: %w", pos, err)
	}
	return nil
}

// UseJukebox inserts the selected music disc into an empty jukebox or ejects
// the playing record as an item drop. The block entity is stored in the chunk's
// standard block_entities list, so existing chunk save/load paths persist it.
// handled is false when the target is not a usable jukebox or has no applicable
// action (for example, an empty jukebox with a non-disc selected).
func (e *Engine) UseJukebox(playerID int32, pos world.BlockPos) (handled bool, err error) {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return false, nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.CurrentDimension < 0 || e.CurrentDimension >= len(e.DimensionWorlds) || e.getBlockLocked(pos.X, pos.Y, pos.Z) != inventory.ItemJukebox {
		return false, nil
	}
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil || !player.IsAlive || player.GameMode == 3 {
		return false, nil
	}
	chunks := e.DimensionWorlds[e.CurrentDimension]
	chunk := chunks[pos.ToChunkPos()]
	if chunk == nil {
		return false, nil
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return false, fmt.Errorf("read jukebox block entities at %v: %w", pos, err)
	}
	entityIndex, recordID, hasRecord, err := jukeboxRecord(entities, pos)
	if err != nil {
		return false, err
	}
	if hasRecord {
		delete(entities[entityIndex].Value, "RecordItem")
		if err := chunk.SetBlockEntities(entities); err != nil {
			return false, fmt.Errorf("remove jukebox record at %v: %w", pos, err)
		}
		drop := e.spawnItemDropLocked(recordID, 1,
			Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 0.5, Z: float64(pos.Z) + 0.5},
			Vec3{Y: 0.1}, 0.3)
		if drop == nil {
			return false, fmt.Errorf("could not create item drop for jukebox record at %v", pos)
		}
		return true, nil
	}
	selectedSlot := player.Inventory.SelectedHotbar
	selected := player.Inventory.GetSelectedItem()
	if selectedSlot < 0 || selectedSlot >= len(player.Inventory.Slots) || selected.IsEmpty() || selected.Count <= 0 || selected.Count > inventory.GetMaxStackSize(selected.ItemID) || !isMusicDisc(selected.ItemID) {
		return false, nil
	}
	entity, err := jukeboxBlockEntity(pos, selected.ItemID)
	if err != nil {
		return false, err
	}
	updatedEntities := append([]*nbt.CompoundTag(nil), entities...)
	if entityIndex >= 0 {
		// Keep any vanilla jukebox block-entity fields that this build does not
		// currently interpret, such as playback bookkeeping.
		updatedEntities[entityIndex].Put("RecordItem", entity.Get("RecordItem"))
	} else {
		updatedEntities = append(updatedEntities, entity)
	}
	updatedInventory := *player.Inventory
	if player.GameMode != 1 {
		if err := updatedInventory.RemoveItem(selectedSlot, 1); err != nil {
			return false, nil
		}
	}
	if err := chunk.SetBlockEntities(updatedEntities); err != nil {
		return false, fmt.Errorf("store jukebox record at %v: %w", pos, err)
	}
	*player.Inventory = updatedInventory
	return true, nil
}
