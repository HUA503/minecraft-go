package sim

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// ItemFrameEntity is the locally simulated state of a vanilla hanging item
// frame. Facing uses Java's hanging-entity order: south, west, north, east, up,
// down. Position is the block cell occupied by the frame entity.
type ItemFrameEntity struct {
	Position world.BlockPos
	Facing   uint8
	Glow     bool
	Rotation uint8
	Item     inventory.ItemStack
}

var itemFrameFacingOffsets = [...]world.BlockPos{
	{Z: 1}, {X: -1}, {Z: -1}, {X: 1}, {Y: 1}, {Y: -1},
}

// ItemFrameFacingFromNormal maps a unit face normal to Java's hanging-entity
// facing index.
func ItemFrameFacingFromNormal(x, y, z int32) (uint8, bool) {
	for facing, offset := range itemFrameFacingOffsets {
		if x == offset.X && y == offset.Y && z == offset.Z {
			return uint8(facing), true
		}
	}
	return 0, false
}

func itemFrameKey(dimension int, frame ItemFrameEntity) ItemFrameKey {
	return ItemFrameKey{Dimension: dimension, Position: frame.Position, Facing: frame.Facing}
}

// PlaceItemFrame attaches a normal or glow frame to a sturdy neighboring block.
// The entity is stored in the chunk containing its occupied cell, even when the
// backing block is across a chunk boundary.
func (e *Engine) PlaceItemFrame(playerID int32, position world.BlockPos, facing uint8) bool {
	if e == nil || facing >= uint8(len(itemFrameFacingOffsets)) || !world.ValidBlockCoordinates(position.X, position.Y, position.Z) {
		return false
	}
	dimension := e.GetDimension()
	frameChunk, err := e.GetChunkInDimensionWithError(dimension, position.ToChunkPos())
	if err != nil || frameChunk == nil {
		return false
	}
	supportOffset := itemFrameFacingOffsets[facing]
	support := world.BlockPos{X: position.X - supportOffset.X, Y: position.Y - supportOffset.Y, Z: position.Z - supportOffset.Z}
	if !world.ValidBlockCoordinates(support.X, support.Y, support.Z) {
		return false
	}
	if _, err := e.GetChunkInDimensionWithError(dimension, support.ToChunkPos()); err != nil {
		return false
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	if e.CurrentDimension != dimension || dimension < 0 || dimension >= len(e.DimensionWorlds) {
		return false
	}
	chunks := e.DimensionWorlds[dimension]
	frameChunk = chunks[position.ToChunkPos()]
	supportChunk := chunks[support.ToChunkPos()]
	if frameChunk == nil || supportChunk == nil || !IsSolidBlock(supportChunk.GetBlock(support.X, support.Y, support.Z)) ||
		!inventory.IsReplaceableBlock(frameChunk.GetBlock(position.X, position.Y, position.Z)) {
		return false
	}
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil {
		return false
	}
	selected := player.Inventory.GetSelectedItem()
	if selected.Count <= 0 || (selected.ItemID != inventory.ItemFrame && selected.ItemID != inventory.ItemGlowItemFrame) {
		return false
	}
	frame := ItemFrameEntity{Position: position, Facing: facing, Glow: selected.ItemID == inventory.ItemGlowItemFrame}
	key := itemFrameKey(dimension, frame)
	if e.itemFrames == nil {
		e.itemFrames = make(map[ItemFrameKey]ItemFrameEntity)
	}
	if _, exists := e.itemFrames[key]; exists {
		return false
	}
	e.itemFrames[key] = frame
	frameChunk.IsDirty = true
	frameChunk.Revision++
	if player.GameMode != 1 {
		_ = player.Inventory.RemoveItem(player.Inventory.SelectedHotbar, 1)
	}
	return true
}

// GetItemFrames returns detached frame values in stable position order.
func (e *Engine) GetItemFrames() []ItemFrameEntity {
	if e == nil {
		return nil
	}
	dimension := e.GetDimension()
	e.mu.RLock()
	frames := make([]ItemFrameEntity, 0)
	for key, frame := range e.itemFrames {
		if key.Dimension == dimension {
			frames = append(frames, frame)
		}
	}
	e.mu.RUnlock()
	sort.Slice(frames, func(i, j int) bool {
		if frames[i].Position.X != frames[j].Position.X {
			return frames[i].Position.X < frames[j].Position.X
		}
		if frames[i].Position.Y != frames[j].Position.Y {
			return frames[i].Position.Y < frames[j].Position.Y
		}
		if frames[i].Position.Z != frames[j].Position.Z {
			return frames[i].Position.Z < frames[j].Position.Z
		}
		return frames[i].Facing < frames[j].Facing
	})
	return frames
}

// SetItemFrameItem displays one item in the frame and returns a value copy on
// reads. Frames hold one displayed item regardless of the source stack size.
func (e *Engine) SetItemFrameItem(position world.BlockPos, facing uint8, stack inventory.ItemStack) bool {
	if e == nil || facing >= uint8(len(itemFrameFacingOffsets)) || stack.Count <= 0 || stack.ItemID <= 0 || stack.Damage < 0 {
		return false
	}
	if _, ok := inventory.ItemRegistryName(stack.ItemID); !ok {
		return false
	}
	dimension := e.GetDimension()
	e.mu.Lock()
	defer e.mu.Unlock()
	key := ItemFrameKey{Dimension: dimension, Position: position, Facing: facing}
	frame, exists := e.itemFrames[key]
	if !exists {
		return false
	}
	stack.Count = 1
	frame.Item = stack
	e.itemFrames[key] = frame
	if chunks := e.DimensionWorlds[dimension]; chunks != nil {
		if chunk := chunks[position.ToChunkPos()]; chunk != nil {
			chunk.IsDirty = true
			chunk.Revision++
		}
	}
	return true
}

func itemFrameEntityNBT(frame ItemFrameEntity) (*nbt.CompoundTag, error) {
	if frame.Facing >= uint8(len(itemFrameFacingOffsets)) || frame.Rotation > 7 || !world.ValidBlockCoordinates(frame.Position.X, frame.Position.Y, frame.Position.Z) {
		return nil, errors.New("invalid item frame state")
	}
	name := "minecraft:item_frame"
	if frame.Glow {
		name = "minecraft:glow_item_frame"
	}
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: name})
	entity.Put("Pos", &nbt.ListTag{ElementType: nbt.TagDouble, Elements: []nbt.Tag{
		&nbt.DoubleTag{Value: float64(frame.Position.X) + 0.5},
		&nbt.DoubleTag{Value: float64(frame.Position.Y) + 0.5},
		&nbt.DoubleTag{Value: float64(frame.Position.Z) + 0.5},
	}})
	entity.Put("TileX", &nbt.IntTag{Value: frame.Position.X - itemFrameFacingOffsets[frame.Facing].X})
	entity.Put("TileY", &nbt.IntTag{Value: frame.Position.Y - itemFrameFacingOffsets[frame.Facing].Y})
	entity.Put("TileZ", &nbt.IntTag{Value: frame.Position.Z - itemFrameFacingOffsets[frame.Facing].Z})
	entity.Put("Facing", &nbt.ByteTag{Value: int8(frame.Facing)})
	entity.Put("ItemRotation", &nbt.ByteTag{Value: int8(frame.Rotation)})
	if !frame.Item.IsEmpty() {
		itemName, ok := inventory.ItemRegistryName(frame.Item.ItemID)
		if !ok || frame.Item.Count != 1 || frame.Item.Damage < 0 {
			return nil, fmt.Errorf("invalid displayed item stack %+v", frame.Item)
		}
		item := nbt.NewCompound()
		item.Put("id", &nbt.StringTag{Value: itemName})
		item.Put("count", &nbt.IntTag{Value: 1})
		if frame.Item.Damage > 0 {
			components := nbt.NewCompound()
			components.Put("minecraft:damage", &nbt.IntTag{Value: int32(frame.Item.Damage)})
			item.Put("components", components)
		}
		item.Put("MinecraftGoRuntimeItemId", &nbt.IntTag{Value: frame.Item.ItemID})
		entity.Put("Item", item)
	}
	return entity, nil
}

func parseItemFrameEntity(entity *nbt.CompoundTag) (ItemFrameEntity, bool, error) {
	id, _ := entity.Get("id").(*nbt.StringTag)
	if id == nil || (id.Value != "minecraft:item_frame" && id.Value != "minecraft:glow_item_frame") {
		return ItemFrameEntity{}, false, nil
	}
	position, _ := entity.Get("Pos").(*nbt.ListTag)
	facing, facingOK := entity.Get("Facing").(*nbt.ByteTag)
	rotation, rotationOK := entity.Get("ItemRotation").(*nbt.ByteTag)
	if position == nil || len(position.Elements) != 3 || !facingOK || !rotationOK ||
		facing.Value < 0 || facing.Value >= int8(len(itemFrameFacingOffsets)) || rotation.Value < 0 || rotation.Value > 7 {
		return ItemFrameEntity{}, true, errors.New("malformed item frame identity or orientation")
	}
	coordinates := [3]int32{}
	for index, raw := range position.Elements {
		double, ok := raw.(*nbt.DoubleTag)
		if !ok || double == nil || math.IsNaN(double.Value) || math.IsInf(double.Value, 0) {
			return ItemFrameEntity{}, true, errors.New("malformed item frame position")
		}
		blockCoordinate := math.Floor(double.Value)
		if blockCoordinate < -world.WorldBorderLimit || blockCoordinate > world.WorldBorderLimit ||
			(index == 1 && (blockCoordinate < world.MinWorldY || blockCoordinate > world.MaxWorldY)) {
			return ItemFrameEntity{}, true, errors.New("item frame position is outside supported world bounds")
		}
		coordinates[index] = int32(blockCoordinate)
	}
	frame := ItemFrameEntity{
		Position: world.BlockPos{X: coordinates[0], Y: coordinates[1], Z: coordinates[2]},
		Facing:   uint8(facing.Value), Rotation: uint8(rotation.Value), Glow: id.Value == "minecraft:glow_item_frame",
	}
	if itemTag := entity.Get("Item"); itemTag != nil {
		item, ok := itemTag.(*nbt.CompoundTag)
		if !ok {
			return ItemFrameEntity{}, true, errors.New("malformed displayed item")
		}
		name, ok := item.Get("id").(*nbt.StringTag)
		count, countOK := readFurnaceInt(item, "count")
		if !countOK {
			count, countOK = readFurnaceInt(item, "Count")
		}
		if !ok || !countOK || count != 1 {
			return ItemFrameEntity{}, true, errors.New("malformed displayed item identity or count")
		}
		itemID, exists := inventory.ItemIDByRegistryName(name.Value)
		if rawID, valid := item.Get("MinecraftGoRuntimeItemId").(*nbt.IntTag); valid {
			runtimeName, runtimeIDExists := inventory.ItemRegistryName(rawID.Value)
			if !runtimeIDExists || runtimeName != name.Value {
				return ItemFrameEntity{}, true, errors.New("displayed item runtime ID does not match registry name")
			}
			itemID, exists = rawID.Value, true
		}
		if !exists || itemID <= 0 {
			return ItemFrameEntity{}, true, fmt.Errorf("unsupported displayed item %q", name.Value)
		}
		damage := int32(0)
		if components, ok := item.Get("components").(*nbt.CompoundTag); ok {
			if rawDamage, ok := readFurnaceInt(components, "minecraft:damage"); ok {
				damage = rawDamage
			}
		}
		if damage < 0 {
			return ItemFrameEntity{}, true, errors.New("negative displayed item damage")
		}
		frame.Item = inventory.ItemStack{ItemID: itemID, Count: 1, Damage: int(damage)}
	}
	return frame, true, nil
}

func (e *Engine) syncItemFrameEntitiesLocked(dimension int, chunk *world.Chunk) error {
	if chunk == nil {
		return nil
	}
	entities, err := chunk.Entities()
	if err != nil {
		return err
	}
	frames := make([]ItemFrameEntity, 0)
	for key, frame := range e.itemFrames {
		if key.Dimension == dimension && frame.Position.ToChunkPos() == chunk.Pos {
			frames = append(frames, frame)
		}
	}
	merged := make([]*nbt.CompoundTag, 0, len(entities)+len(frames))
	for _, entity := range entities {
		_, isFrame, err := parseItemFrameEntity(entity)
		if err != nil {
			return fmt.Errorf("invalid item frame in chunk %v: %w", chunk.Pos, err)
		}
		if !isFrame {
			merged = append(merged, entity)
		}
	}
	sort.Slice(frames, func(i, j int) bool {
		if frames[i].Position.X != frames[j].Position.X {
			return frames[i].Position.X < frames[j].Position.X
		}
		if frames[i].Position.Y != frames[j].Position.Y {
			return frames[i].Position.Y < frames[j].Position.Y
		}
		if frames[i].Position.Z != frames[j].Position.Z {
			return frames[i].Position.Z < frames[j].Position.Z
		}
		return frames[i].Facing < frames[j].Facing
	})
	for _, frame := range frames {
		entity, err := itemFrameEntityNBT(frame)
		if err != nil {
			return err
		}
		merged = append(merged, entity)
	}
	return chunk.SetEntities(merged)
}

func (e *Engine) restoreItemFramesFromChunkLocked(dimension int, chunk *world.Chunk) error {
	if chunk == nil {
		return nil
	}
	entities, err := chunk.Entities()
	if err != nil {
		return err
	}
	if e.itemFrames == nil {
		e.itemFrames = make(map[ItemFrameKey]ItemFrameEntity)
	}
	restored := make(map[ItemFrameKey]ItemFrameEntity)
	for _, entity := range entities {
		frame, isFrame, err := parseItemFrameEntity(entity)
		if err != nil {
			return fmt.Errorf("invalid item frame in chunk %v: %w", chunk.Pos, err)
		}
		if !isFrame {
			continue
		}
		if frame.Position.ToChunkPos() != chunk.Pos {
			return fmt.Errorf("item frame position %v is outside chunk %v", frame.Position, chunk.Pos)
		}
		key := itemFrameKey(dimension, frame)
		_, alreadyLoaded := e.itemFrames[key]
		_, duplicateInChunk := restored[key]
		if alreadyLoaded || duplicateInChunk {
			return fmt.Errorf("duplicate item frame at %v facing %d", frame.Position, frame.Facing)
		}
		restored[key] = frame
	}
	for key, frame := range restored {
		e.itemFrames[key] = frame
	}
	return nil
}
