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
	Painting bool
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

func validItemFrameStack(stack inventory.ItemStack) bool {
	if stack.ItemID <= inventory.ItemAir || stack.Damage < 0 {
		return false
	}
	if _, ok := inventory.ItemRegistryName(stack.ItemID); !ok {
		return false
	}
	if inventory.IsBundleItem(stack.ItemID) {
		return inventory.ValidateBundleContents(stack.ItemID, 1, stack.BundleContents, stack.BundleContentCount)
	}
	return stack.BundleContentCount == 0 && stack.BundleContents == ([inventory.BundleCapacity]inventory.BundleContentStack{})
}

// PlaceItemFrame attaches a normal or glow frame to a sturdy neighboring block.
// The entity is stored in the chunk containing its occupied cell, even when the
// backing block is across a chunk boundary.
func (e *Engine) PlaceItemFrame(playerID int32, position world.BlockPos, facing uint8) bool {
	return e.placeHangingDisplay(playerID, position, facing, false)
}

// PlacePainting attaches the project's single represented painting variant to
// a wall. The renderer currently uses the catalog sprite as artwork; variants
// and Java painting motive selection are not modeled yet.
func (e *Engine) PlacePainting(playerID int32, position world.BlockPos, facing uint8) bool {
	if facing >= 4 {
		return false
	}
	return e.placeHangingDisplay(playerID, position, facing, true)
}

func (e *Engine) placeHangingDisplay(playerID int32, position world.BlockPos, facing uint8, painting bool) bool {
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
	validItem := selected.ItemID == inventory.ItemFrame || selected.ItemID == inventory.ItemGlowItemFrame
	if painting {
		validItem = selected.ItemID == inventory.ItemPainting
	}
	if selected.Count <= 0 || !validItem {
		return false
	}
	frame := ItemFrameEntity{Position: position, Facing: facing, Glow: !painting && selected.ItemID == inventory.ItemGlowItemFrame, Painting: painting}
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
	if e == nil || facing >= uint8(len(itemFrameFacingOffsets)) || !world.ValidBlockCoordinates(position.X, position.Y, position.Z) || stack.Count <= 0 || stack.Count > inventory.GetMaxStackSize(stack.ItemID) || !validItemFrameStack(stack) {
		return false
	}
	dimension := e.GetDimension()
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.CurrentDimension != dimension {
		return false
	}
	key := ItemFrameKey{Dimension: dimension, Position: position, Facing: facing}
	frame, exists := e.itemFrames[key]
	if !exists || frame.Painting {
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

// PutSelectedItemInFrame consumes one selected item in survival mode and
// stores it in an empty frame. The displayed stack always has a count of one.
func (e *Engine) PutSelectedItemInFrame(playerID int32, position world.BlockPos, facing uint8) bool {
	if e == nil || facing >= uint8(len(itemFrameFacingOffsets)) {
		return false
	}
	dimension := e.GetDimension()
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.CurrentDimension != dimension || dimension < 0 || dimension >= len(e.DimensionWorlds) {
		return false
	}
	key := ItemFrameKey{Dimension: dimension, Position: position, Facing: facing}
	frame, exists := e.itemFrames[key]
	player := e.Players[playerID]
	if !exists || frame.Painting || !frame.Item.IsEmpty() || player == nil || player.Inventory == nil {
		return false
	}
	slot := player.Inventory.SelectedHotbar
	if slot < 0 || slot >= len(player.Inventory.Slots) {
		return false
	}
	selected := player.Inventory.Slots[slot]
	if selected.IsEmpty() || selected.Count <= 0 || selected.Count > inventory.GetMaxStackSize(selected.ItemID) || !validItemFrameStack(selected) {
		return false
	}
	if player.GameMode != 1 {
		if err := player.Inventory.RemoveItem(slot, 1); err != nil {
			return false
		}
	}
	selected.Count = 1
	frame.Item = selected
	e.itemFrames[key] = frame
	e.markItemFrameChunkDirtyLocked(dimension, position)
	return true
}

// RotateItemFrame advances a displayed icon by one eighth-turn.
func (e *Engine) RotateItemFrame(position world.BlockPos, facing uint8) bool {
	if e == nil || facing >= uint8(len(itemFrameFacingOffsets)) {
		return false
	}
	dimension := e.GetDimension()
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.CurrentDimension != dimension {
		return false
	}
	key := ItemFrameKey{Dimension: dimension, Position: position, Facing: facing}
	frame, exists := e.itemFrames[key]
	if !exists || frame.Painting || frame.Item.IsEmpty() {
		return false
	}
	frame.Rotation = (frame.Rotation + 1) % 8
	e.itemFrames[key] = frame
	e.markItemFrameChunkDirtyLocked(dimension, position)
	return true
}

// BreakItemFrame removes a frame. Survival players receive floating frame and
// displayed-item drops; creative players remove it without drops.
func (e *Engine) BreakItemFrame(playerID int32, position world.BlockPos, facing uint8) bool {
	if e == nil || facing >= uint8(len(itemFrameFacingOffsets)) {
		return false
	}
	dimension := e.GetDimension()
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.CurrentDimension != dimension {
		return false
	}
	key := ItemFrameKey{Dimension: dimension, Position: position, Facing: facing}
	frame, exists := e.itemFrames[key]
	player := e.Players[playerID]
	if !exists || player == nil {
		return false
	}
	delete(e.itemFrames, key)
	e.markItemFrameChunkDirtyLocked(dimension, position)
	if player.GameMode == 1 {
		return true
	}
	center := Vec3{X: float64(position.X) + .5, Y: float64(position.Y) + .5, Z: float64(position.Z) + .5}
	frameID := inventory.ItemFrame
	if frame.Painting {
		frameID = inventory.ItemPainting
	} else if frame.Glow {
		frameID = inventory.ItemGlowItemFrame
	}
	e.spawnItemDropLocked(frameID, 1, center, Vec3{Y: .15}, .2)
	if !frame.Item.IsEmpty() {
		e.spawnItemDropStackLocked(frame.Item, center, Vec3{Y: .15}, .2)
	}
	return true
}

// markItemFrameChunkDirtyLocked records entity changes in the frame's chunk.
// The caller must hold Engine.mu.
func (e *Engine) markItemFrameChunkDirtyLocked(dimension int, position world.BlockPos) {
	if dimension < 0 || dimension >= len(e.DimensionWorlds) {
		return
	}
	if chunk := e.DimensionWorlds[dimension][position.ToChunkPos()]; chunk != nil {
		chunk.IsDirty = true
		chunk.Revision++
	}
}

func itemFrameEntityNBT(frame ItemFrameEntity) (*nbt.CompoundTag, error) {
	if frame.Facing >= uint8(len(itemFrameFacingOffsets)) || frame.Rotation > 7 || !world.ValidBlockCoordinates(frame.Position.X, frame.Position.Y, frame.Position.Z) {
		return nil, errors.New("invalid item frame state")
	}
	name := "minecraft:item_frame"
	if frame.Painting {
		if frame.Facing >= 4 || frame.Glow || !frame.Item.IsEmpty() {
			return nil, errors.New("invalid painting state")
		}
		name = "minecraft:painting"
	} else if frame.Glow {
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
	if frame.Painting {
		entity.Put("variant", &nbt.StringTag{Value: "minecraft:kebab"})
	}
	if !frame.Item.IsEmpty() {
		itemName, ok := inventory.ItemRegistryName(frame.Item.ItemID)
		if !ok || frame.Item.Count != 1 || !validItemFrameStack(frame.Item) {
			return nil, fmt.Errorf("invalid displayed item stack %+v", frame.Item)
		}
		item := nbt.NewCompound()
		item.Put("id", &nbt.StringTag{Value: itemName})
		item.Put("count", &nbt.IntTag{Value: 1})
		components := cloneNBTCompound(frame.Item.Components)
		if components == nil && frame.Item.Damage > 0 {
			components = nbt.NewCompound()
		}
		if components != nil {
			if frame.Item.Damage > 0 {
				components.Put("minecraft:damage", &nbt.IntTag{Value: int32(frame.Item.Damage)})
			} else {
				delete(components.Value, "minecraft:damage")
			}
		}
		if frame.Item.BundleContentCount > 0 {
			contents, err := bundleContentsToNBT(frame.Item.BundleContents, frame.Item.BundleContentCount)
			if err != nil {
				return nil, fmt.Errorf("invalid displayed bundle contents: %w", err)
			}
			if components == nil {
				components = nbt.NewCompound()
			}
			components.Put("minecraft:bundle_contents", contents)
		}
		if components != nil && len(components.Value) > 0 {
			item.Put("components", components)
		}
		item.Put("MinecraftGoRuntimeItemId", &nbt.IntTag{Value: frame.Item.ItemID})
		entity.Put("Item", item)
	}
	return entity, nil
}

func parseItemFrameEntity(entity *nbt.CompoundTag) (ItemFrameEntity, bool, error) {
	id, _ := entity.Get("id").(*nbt.StringTag)
	if id == nil || (id.Value != "minecraft:item_frame" && id.Value != "minecraft:glow_item_frame" && id.Value != "minecraft:painting") {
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
	isPainting := id.Value == "minecraft:painting"
	frame := ItemFrameEntity{
		Position: world.BlockPos{X: coordinates[0], Y: coordinates[1], Z: coordinates[2]},
		Facing:   uint8(facing.Value), Rotation: uint8(rotation.Value), Glow: id.Value == "minecraft:glow_item_frame", Painting: isPainting,
	}
	if isPainting {
		variant, ok := entity.Get("variant").(*nbt.StringTag)
		if !ok || variant.Value != "minecraft:kebab" || frame.Facing >= 4 {
			return ItemFrameEntity{}, true, errors.New("unsupported painting variant or orientation")
		}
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
		components, componentsOK := item.Get("components").(*nbt.CompoundTag)
		if item.Get("components") != nil && !componentsOK {
			return ItemFrameEntity{}, true, errors.New("malformed displayed item components")
		}
		if components != nil && components.Get("minecraft:damage") != nil {
			value, ok := readFurnaceInt(components, "minecraft:damage")
			if !ok || value < 0 || value > 32767 {
				return ItemFrameEntity{}, true, errors.New("invalid displayed item damage component")
			}
			damage = value
		}
		var stackComponents *nbt.CompoundTag
		if components != nil {
			stackComponents = cloneNBTCompound(components)
			delete(stackComponents.Value, "minecraft:damage")
			delete(stackComponents.Value, "minecraft:bundle_contents")
			if len(stackComponents.Value) == 0 {
				stackComponents = nil
			}
		}
		stack := inventory.ItemStack{ItemID: itemID, Count: 1, Damage: int(damage), Components: stackComponents}
		canonicalBundleContents := false
		if components != nil {
			if rawBundle := components.Get("minecraft:bundle_contents"); rawBundle != nil {
				if !inventory.IsBundleItem(itemID) {
					return ItemFrameEntity{}, true, errors.New("bundle contents on a non-bundle displayed item")
				}
				contents, contentCount, err := bundleContentsFromNBT(rawBundle)
				if err != nil {
					return ItemFrameEntity{}, true, fmt.Errorf("malformed displayed bundle contents: %w", err)
				}
				stack.BundleContents, stack.BundleContentCount = contents, contentCount
				canonicalBundleContents = true
			}
		}
		if rawContents := item.Get("MinecraftGoBundleItems"); rawContents != nil && !canonicalBundleContents {
			if !inventory.IsBundleItem(itemID) {
				return ItemFrameEntity{}, true, errors.New("bundle contents on a non-bundle displayed item")
			}
			contents, ok := rawContents.(*nbt.ListTag)
			if !ok || contents.ElementType != nbt.TagCompound || len(contents.Elements) > inventory.BundleCapacity {
				return ItemFrameEntity{}, true, errors.New("malformed displayed bundle contents")
			}
			for index, rawEntry := range contents.Elements {
				entry, ok := rawEntry.(*nbt.CompoundTag)
				if !ok || entry == nil {
					return ItemFrameEntity{}, true, fmt.Errorf("malformed displayed bundle entry %d", index)
				}
				entryID, idOK := readFurnaceInt(entry, "id")
				entryCount, countOK := readFurnaceInt(entry, "Count")
				if !idOK || !countOK || entryCount <= 0 || entryCount > 255 {
					return ItemFrameEntity{}, true, fmt.Errorf("invalid displayed bundle entry %d", index)
				}
				if _, exists := inventory.ItemRegistryName(entryID); !exists {
					return ItemFrameEntity{}, true, fmt.Errorf("unsupported item ID %d in displayed bundle", entryID)
				}
				entryDamage := int32(0)
				if rawDamage := entry.Get("Damage"); rawDamage != nil {
					value, ok := rawDamage.(*nbt.ShortTag)
					if !ok || value.Value < 0 {
						return ItemFrameEntity{}, true, fmt.Errorf("invalid displayed bundle damage at entry %d", index)
					}
					entryDamage = int32(value.Value)
				}
				stack.BundleContents[index] = inventory.BundleContentStack{ItemID: entryID, Count: uint8(entryCount), Damage: uint16(entryDamage)}
			}
			stack.BundleContentCount = uint8(len(contents.Elements))
			if !inventory.ValidateBundleContents(itemID, 1, stack.BundleContents, stack.BundleContentCount) {
				return ItemFrameEntity{}, true, errors.New("invalid displayed bundle contents")
			}
		}
		frame.Item = stack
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
