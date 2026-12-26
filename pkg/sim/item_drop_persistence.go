package sim

import (
	"fmt"
	"math"
	"sort"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// EncodeItemDropSnapshot returns the complete vanilla-style NBT entity payload.
func EncodeItemDropSnapshot(drop ItemDrop) ([]byte, error) {
	root, err := itemDropEntityNBT(&drop)
	if err != nil {
		return nil, err
	}
	return nbt.Marshal("", root)
}

// DecodeItemDropSnapshot validates a complete item entity payload.
func DecodeItemDropSnapshot(data []byte) (ItemDrop, error) {
	_, root, err := nbt.Unmarshal(data)
	if err != nil {
		return ItemDrop{}, err
	}
	drop, isItem, err := parseItemDropEntity(root, 0)
	if err != nil {
		return ItemDrop{}, err
	}
	if !isItem || drop == nil {
		return ItemDrop{}, fmt.Errorf("NBT payload is not an item drop")
	}
	return *drop, nil
}

func itemDropEntityNBT(drop *ItemDrop) (*nbt.CompoundTag, error) {
	if !validItemDropState(drop) || drop.ID <= 0 || drop.Age > 32767.0/20.0 {
		return nil, fmt.Errorf("invalid item drop state: %+v", drop)
	}
	name, ok := inventory.ItemRegistryName(drop.ItemID)
	if !ok {
		return nil, fmt.Errorf("item drop runtime ID %d has no registry name", drop.ItemID)
	}
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: "minecraft:item"})
	entity.Put("Pos", floatList(drop.Position.X, drop.Position.Y, drop.Position.Z))
	entity.Put("Motion", floatList(drop.Velocity.X, drop.Velocity.Y, drop.Velocity.Z))
	entity.Put("Rotation", &nbt.ListTag{ElementType: nbt.TagFloat, Elements: []nbt.Tag{&nbt.FloatTag{}, &nbt.FloatTag{}}})
	entity.Put("Age", &nbt.ShortTag{Value: int16(math.Round(drop.Age * 20))})
	entity.Put("PickupDelay", &nbt.ShortTag{Value: int16(math.Max(0, math.Min(32767, math.Round(drop.PickupDelay*20))))})
	entity.Put("MinecraftGoDropID", &nbt.IntTag{Value: drop.ID})
	item := nbt.NewCompound()
	item.Put("id", &nbt.StringTag{Value: name})
	item.Put("count", &nbt.IntTag{Value: int32(drop.Count)})
	components := cloneNBTCompound(drop.Components)
	if components == nil && drop.Damage > 0 {
		components = nbt.NewCompound()
	}
	if components != nil {
		if drop.Damage > 0 {
			components.Put("minecraft:damage", &nbt.IntTag{Value: int32(drop.Damage)})
		} else {
			delete(components.Value, "minecraft:damage")
		}
	}
	if drop.BundleContentCount > 0 {
		contents, err := bundleContentsToNBT(drop.BundleContents, drop.BundleContentCount)
		if err != nil {
			return nil, fmt.Errorf("invalid item drop bundle contents: %w", err)
		}
		if components == nil {
			components = nbt.NewCompound()
		}
		components.Put("minecraft:bundle_contents", contents)
	}
	if components != nil && len(components.Value) > 0 {
		item.Put("components", components)
	}
	item.Put("MinecraftGoRuntimeItemId", &nbt.IntTag{Value: drop.ItemID})
	entity.Put("Item", item)
	return entity, nil
}

func parseItemDropEntity(entity *nbt.CompoundTag, dimension int) (*ItemDrop, bool, error) {
	id, _ := entity.Get("id").(*nbt.StringTag)
	if id == nil || id.Value != "minecraft:item" {
		return nil, false, nil
	}
	position, ok := readEntityVec3(entity, "Pos")
	if !ok {
		return nil, true, fmt.Errorf("malformed item entity position")
	}
	velocity, ok := readEntityVec3(entity, "Motion")
	if !ok {
		velocity = Vec3{}
	}
	item, ok := entity.Get("Item").(*nbt.CompoundTag)
	if !ok || item == nil {
		return nil, true, fmt.Errorf("malformed item entity stack")
	}
	name, nameOK := item.Get("id").(*nbt.StringTag)
	count, countOK := readFurnaceInt(item, "count")
	if !countOK {
		count, countOK = readFurnaceInt(item, "Count")
	}
	if !nameOK || !countOK || count <= 0 || count > math.MaxInt32 {
		return nil, true, fmt.Errorf("malformed item entity stack identity or count")
	}
	itemID, exists := inventory.ItemIDByRegistryName(name.Value)
	if runtimeID, hasRuntimeID := item.Get("MinecraftGoRuntimeItemId").(*nbt.IntTag); hasRuntimeID {
		runtimeName, runtimeExists := inventory.ItemRegistryName(runtimeID.Value)
		if !runtimeExists || runtimeName != name.Value {
			return nil, true, fmt.Errorf("item entity runtime ID does not match registry name")
		}
		itemID, exists = runtimeID.Value, true
	}
	if !exists {
		return nil, true, fmt.Errorf("unsupported item entity item %q", name.Value)
	}
	damage := int32(0)
	components, componentsOK := item.Get("components").(*nbt.CompoundTag)
	if item.Get("components") != nil && !componentsOK {
		return nil, true, fmt.Errorf("malformed item entity components")
	}
	if components != nil && components.Get("minecraft:damage") != nil {
		value, ok := readFurnaceInt(components, "minecraft:damage")
		if !ok || value < 0 || value > 32767 {
			return nil, true, fmt.Errorf("invalid item entity damage component")
		}
		damage = value
	}
	drop := &ItemDrop{Dimension: dimension, ItemID: itemID, Count: int(count), Damage: int(damage), Position: position, Velocity: velocity}
	if components != nil {
		drop.Components = cloneNBTCompound(components)
		delete(drop.Components.Value, "minecraft:damage")
		delete(drop.Components.Value, "minecraft:bundle_contents")
		if len(drop.Components.Value) == 0 {
			drop.Components = nil
		}
	}
	if rawAge, ok := readFurnaceInt(entity, "Age"); ok {
		drop.Age = math.Max(0, float64(rawAge)/20)
	}
	if rawDelay, ok := readFurnaceInt(entity, "PickupDelay"); ok {
		drop.PickupDelay = float64(rawDelay) / 20
	}
	canonicalBundleContents := false
	if components != nil {
		if rawBundle := components.Get("minecraft:bundle_contents"); rawBundle != nil {
			if !inventory.IsBundleItem(itemID) {
				return nil, true, fmt.Errorf("bundle contents on a non-bundle item entity")
			}
			contents, contentCount, err := bundleContentsFromNBT(rawBundle)
			if err != nil {
				return nil, true, fmt.Errorf("malformed bundle contents in item entity: %w", err)
			}
			drop.BundleContents, drop.BundleContentCount = contents, contentCount
			canonicalBundleContents = true
		}
	}
	if rawContents := item.Get("MinecraftGoBundleItems"); rawContents != nil && !canonicalBundleContents {
		if !inventory.IsBundleItem(itemID) {
			return nil, true, fmt.Errorf("bundle contents on a non-bundle item entity")
		}
		contents, ok := rawContents.(*nbt.ListTag)
		if !ok || contents.ElementType != nbt.TagCompound || len(contents.Elements) > inventory.BundleCapacity {
			return nil, true, fmt.Errorf("malformed bundle contents in item entity")
		}
		for index, raw := range contents.Elements {
			entry, ok := raw.(*nbt.CompoundTag)
			if !ok || entry == nil {
				return nil, true, fmt.Errorf("malformed bundle entry %d in item entity", index)
			}
			entryID, idOK := readFurnaceInt(entry, "id")
			entryCount, entryCountOK := readFurnaceInt(entry, "Count")
			if !idOK || !entryCountOK || entryCount <= 0 || entryCount > 255 {
				return nil, true, fmt.Errorf("invalid bundle entry %d in item entity", index)
			}
			if _, exists := inventory.ItemRegistryName(entryID); !exists {
				return nil, true, fmt.Errorf("unsupported item ID %d in item entity bundle", entryID)
			}
			entryDamage := int32(0)
			if rawDamage := entry.Get("Damage"); rawDamage != nil {
				value, ok := rawDamage.(*nbt.ShortTag)
				if !ok || value.Value < 0 {
					return nil, true, fmt.Errorf("invalid bundle damage at entry %d", index)
				}
				entryDamage = int32(value.Value)
			}
			drop.BundleContents[index] = inventory.BundleContentStack{ItemID: entryID, Count: uint8(entryCount), Damage: uint16(entryDamage)}
		}
		drop.BundleContentCount = uint8(len(contents.Elements))
	}
	if rawRuntimeID, ok := entity.Get("MinecraftGoDropID").(*nbt.IntTag); ok {
		if rawRuntimeID.Value <= 0 {
			return nil, true, fmt.Errorf("invalid item entity runtime ID")
		}
		drop.ID = rawRuntimeID.Value
	}
	if !validItemDropState(drop) {
		return nil, true, fmt.Errorf("invalid item entity state")
	}
	return drop, true, nil
}

func readEntityVec3(entity *nbt.CompoundTag, key string) (Vec3, bool) {
	list, ok := entity.Get(key).(*nbt.ListTag)
	if !ok || list.ElementType != nbt.TagDouble || len(list.Elements) != 3 {
		return Vec3{}, false
	}
	values := [3]float64{}
	for i, raw := range list.Elements {
		value, ok := raw.(*nbt.DoubleTag)
		if !ok || value == nil || math.IsNaN(value.Value) || math.IsInf(value.Value, 0) {
			return Vec3{}, false
		}
		values[i] = value.Value
	}
	return Vec3{X: values[0], Y: values[1], Z: values[2]}, true
}

func floatList(x, y, z float64) *nbt.ListTag {
	return &nbt.ListTag{ElementType: nbt.TagDouble, Elements: []nbt.Tag{
		&nbt.DoubleTag{Value: x}, &nbt.DoubleTag{Value: y}, &nbt.DoubleTag{Value: z},
	}}
}

func itemDropBlockPos(position Vec3) world.BlockPos {
	return world.BlockPos{X: int32(math.Floor(position.X)), Y: int32(math.Floor(position.Y)), Z: int32(math.Floor(position.Z))}
}

func (e *Engine) markItemDropChunkDirtyLocked(dimension int, position Vec3) {
	if !validPlayerKinematics(position, 0, 0) || dimension < 0 || dimension >= len(e.DimensionWorlds) {
		return
	}
	block := itemDropBlockPos(position)
	if chunk := e.DimensionWorlds[dimension][block.ToChunkPos()]; chunk != nil {
		chunk.IsDirty = true
		chunk.Revision++
	}
}

func (e *Engine) syncItemDropEntitiesLocked(dimension int, chunk *world.Chunk) error {
	if chunk == nil {
		return nil
	}
	entities, err := chunk.Entities()
	if err != nil {
		return err
	}
	drops := make([]*ItemDrop, 0)
	for _, drop := range e.ItemDrops {
		if drop != nil && validItemDropState(drop) && drop.Dimension == dimension && itemDropBlockPos(drop.Position).ToChunkPos() == chunk.Pos {
			drops = append(drops, drop)
		}
	}
	sort.Slice(drops, func(i, j int) bool {
		if drops[i].ID != drops[j].ID {
			return drops[i].ID < drops[j].ID
		}
		return drops[i].ItemID < drops[j].ItemID
	})
	merged := make([]*nbt.CompoundTag, 0, len(entities)+len(drops))
	for _, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if id == nil || id.Value != "minecraft:item" {
			merged = append(merged, entity)
		}
	}
	for _, drop := range drops {
		entity, err := itemDropEntityNBT(drop)
		if err != nil {
			return err
		}
		merged = append(merged, entity)
	}
	return chunk.SetEntities(merged)
}

func (e *Engine) restoreItemDropsFromChunkLocked(dimension int, chunk *world.Chunk) error {
	if chunk == nil {
		return nil
	}
	entities, err := chunk.Entities()
	if err != nil {
		return err
	}
	restored := make([]*ItemDrop, 0)
	seenIDs := make(map[int32]struct{})
	reservedIDs := make(map[int32]struct{})
	nextID := e.nextItemDropID
	for _, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if id == nil || id.Value != "minecraft:item" {
			continue
		}
		if runtimeID, ok := entity.Get("MinecraftGoDropID").(*nbt.IntTag); ok && runtimeID.Value > 0 {
			reservedIDs[runtimeID.Value] = struct{}{}
		}
	}
	allocateID := func() (int32, bool) {
		for nextID > 0 {
			_, reserved := reservedIDs[nextID]
			if !reserved && e.ItemDrops[nextID] == nil {
				if _, exists := seenIDs[nextID]; !exists {
					id := nextID
					nextID++
					return id, true
				}
			}
			nextID++
		}
		return 0, false
	}
	for _, entity := range entities {
		drop, isItem, err := parseItemDropEntity(entity, dimension)
		if err != nil {
			return fmt.Errorf("invalid item entity in chunk %v: %w", chunk.Pos, err)
		}
		if !isItem {
			continue
		}
		block := itemDropBlockPos(drop.Position)
		if block.ToChunkPos() != chunk.Pos {
			return fmt.Errorf("item entity position %v is outside chunk %v", drop.Position, chunk.Pos)
		}
		if drop.ID == 0 {
			allocated, ok := allocateID()
			if !ok {
				return fmt.Errorf("item entity runtime ID space exhausted")
			}
			drop.ID = allocated
		} else {
			if e.ItemDrops[drop.ID] != nil {
				return fmt.Errorf("duplicate item entity runtime ID %d", drop.ID)
			}
			if _, exists := seenIDs[drop.ID]; exists {
				return fmt.Errorf("duplicate item entity runtime ID %d", drop.ID)
			}
			if drop.ID >= nextID {
				if drop.ID == math.MaxInt32 {
					return fmt.Errorf("item entity runtime ID space exhausted")
				}
				nextID = drop.ID + 1
			}
		}
		seenIDs[drop.ID] = struct{}{}
		restored = append(restored, drop)
	}
	for _, drop := range restored {
		e.ItemDrops[drop.ID] = drop
	}
	e.nextItemDropID = nextID
	return nil
}
