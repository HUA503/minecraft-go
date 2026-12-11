package sim

import (
	"fmt"
	"sort"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func isHopperEntityID(id string) bool { return id == "minecraft:hopper" }

func hopperEntityMatchesBlock(blockID int32) bool {
	return blockID == inventory.ItemHopper || inventory.IsHopperState(blockID)
}

func savedHopperBlockEntity(pos world.BlockPos, hopper *inventory.HopperBlockEntity) (*nbt.CompoundTag, error) {
	if hopper == nil || hopper.TransferCooldown < 0 || hopper.TransferCooldown > 1_000_000 {
		return nil, fmt.Errorf("invalid hopper state at %v", pos)
	}
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: "minecraft:hopper"})
	entity.Put("x", &nbt.IntTag{Value: pos.X})
	entity.Put("y", &nbt.IntTag{Value: pos.Y})
	entity.Put("z", &nbt.IntTag{Value: pos.Z})
	entity.Put("TransferCooldown", &nbt.IntTag{Value: int32(hopper.TransferCooldown)})
	items := &nbt.ListTag{ElementType: nbt.TagCompound}
	runtimeIDs := make([]int32, len(hopper.Slots))
	damages := make([]int32, len(hopper.Slots))
	for slot, stack := range hopper.Slots {
		if stack.IsEmpty() {
			if stack != (inventory.ItemStack{}) {
				return nil, fmt.Errorf("invalid empty hopper slot %d at %v", slot, pos)
			}
			continue
		}
		if stack.ItemID <= inventory.ItemAir || stack.Count <= 0 || stack.Count > inventory.GetMaxStackSize(stack.ItemID) ||
			stack.Damage < 0 || stack.Damage > 32767 || inventory.IsBundleItem(stack.ItemID) ||
			stack.BundleContentCount != 0 || stack.BundleContents != ([inventory.BundleCapacity]inventory.BundleContentStack{}) {
			return nil, fmt.Errorf("invalid hopper item stack in slot %d at %v", slot, pos)
		}
		name, ok := inventory.ItemRegistryName(stack.ItemID)
		if !ok {
			return nil, fmt.Errorf("hopper item runtime ID %d has no Java registry name", stack.ItemID)
		}
		item := nbt.NewCompound()
		item.Put("Slot", &nbt.ByteTag{Value: int8(slot)})
		item.Put("id", &nbt.StringTag{Value: name})
		item.Put("count", &nbt.IntTag{Value: int32(stack.Count)})
		if stack.Damage > 0 {
			components := nbt.NewCompound()
			components.Put("minecraft:damage", &nbt.IntTag{Value: int32(stack.Damage)})
			item.Put("components", components)
		}
		items.Elements = append(items.Elements, item)
		runtimeIDs[slot] = stack.ItemID
		damages[slot] = int32(stack.Damage)
	}
	entity.Put("Items", items)
	entity.Put("MinecraftGoRuntimeItemIds", &nbt.IntArrayTag{Value: runtimeIDs})
	entity.Put("MinecraftGoItemDamage", &nbt.IntArrayTag{Value: damages})
	return entity, nil
}

func (e *Engine) syncHopperBlockEntitiesLocked(dimension int, chunk *world.Chunk) error {
	if chunk == nil {
		return nil
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return err
	}
	tracked := make(map[world.BlockPos]*inventory.HopperBlockEntity)
	for key, hopper := range e.hoppers {
		if key.Dimension == dimension && key.Position.ToChunkPos() == chunk.Pos {
			if !hopperEntityMatchesBlock(chunk.GetBlock(key.Position.X, key.Position.Y, key.Position.Z)) {
				continue
			}
			tracked[key.Position] = hopper
		}
	}
	merged := make([]*nbt.CompoundTag, 0, len(entities)+len(tracked))
	for _, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if id == nil || !isHopperEntityID(id.Value) {
			merged = append(merged, entity)
			continue
		}
		x, _ := entity.Get("x").(*nbt.IntTag)
		y, _ := entity.Get("y").(*nbt.IntTag)
		z, _ := entity.Get("z").(*nbt.IntTag)
		if x == nil || y == nil || z == nil {
			return fmt.Errorf("malformed hopper position in chunk %v", chunk.Pos)
		}
		pos := world.BlockPos{X: x.Value, Y: y.Value, Z: z.Value}
		if _, replacing := tracked[pos]; replacing {
			continue
		}
		if hopperEntityMatchesBlock(chunk.GetBlock(pos.X, pos.Y, pos.Z)) {
			merged = append(merged, entity)
		}
	}
	positions := make([]world.BlockPos, 0, len(tracked))
	for pos := range tracked {
		positions = append(positions, pos)
	}
	sort.Slice(positions, func(i, j int) bool {
		if positions[i].X != positions[j].X {
			return positions[i].X < positions[j].X
		}
		if positions[i].Y != positions[j].Y {
			return positions[i].Y < positions[j].Y
		}
		return positions[i].Z < positions[j].Z
	})
	for _, pos := range positions {
		entity, err := savedHopperBlockEntity(pos, tracked[pos])
		if err != nil {
			return err
		}
		merged = append(merged, entity)
	}
	return chunk.SetBlockEntities(merged)
}

func (e *Engine) restoreHoppersFromChunkLocked(dimension int, chunk *world.Chunk) error {
	entities, err := chunk.BlockEntities()
	if err != nil {
		return err
	}
	if e.hoppers == nil {
		e.hoppers = make(map[HopperKey]*inventory.HopperBlockEntity)
	}
	for _, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if id == nil || !isHopperEntityID(id.Value) {
			continue
		}
		x, xOK := entity.Get("x").(*nbt.IntTag)
		y, yOK := entity.Get("y").(*nbt.IntTag)
		z, zOK := entity.Get("z").(*nbt.IntTag)
		if !xOK || !yOK || !zOK {
			return fmt.Errorf("malformed hopper position in chunk %v", chunk.Pos)
		}
		pos := world.BlockPos{X: x.Value, Y: y.Value, Z: z.Value}
		if pos.ToChunkPos() != chunk.Pos || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
			return fmt.Errorf("invalid hopper position %v in chunk %v", pos, chunk.Pos)
		}
		blockID := chunk.GetBlock(pos.X, pos.Y, pos.Z)
		if !hopperEntityMatchesBlock(blockID) {
			continue
		}
		items, ok := entity.Get("Items").(*nbt.ListTag)
		if !ok || (len(items.Elements) > 0 && items.ElementType != nbt.TagCompound) {
			return fmt.Errorf("invalid hopper Items list at %v", pos)
		}
		runtimeIDs := [5]int32{}
		runtimeExtension := false
		if raw := entity.Get("MinecraftGoRuntimeItemIds"); raw != nil {
			extension, ok := raw.(*nbt.IntArrayTag)
			if !ok || len(extension.Value) != len(runtimeIDs) {
				return fmt.Errorf("invalid hopper runtime item ID extension at %v", pos)
			}
			copy(runtimeIDs[:], extension.Value)
			runtimeExtension = true
		}
		var hopper inventory.HopperBlockEntity
		seenSlots := [5]bool{}
		canonicalDamages := [5]int32{}
		for _, rawItem := range items.Elements {
			item, ok := rawItem.(*nbt.CompoundTag)
			if !ok {
				return fmt.Errorf("invalid hopper item entry at %v", pos)
			}
			slotTag, ok := item.Get("Slot").(*nbt.ByteTag)
			if !ok || slotTag.Value < 0 || slotTag.Value >= int8(len(hopper.Slots)) || seenSlots[slotTag.Value] {
				return fmt.Errorf("invalid or duplicate hopper item slot at %v", pos)
			}
			slot := int(slotTag.Value)
			seenSlots[slot] = true
			name, ok := item.Get("id").(*nbt.StringTag)
			if !ok {
				return fmt.Errorf("invalid hopper item registry ID at %v slot %d", pos, slot)
			}
			canonicalID, found := inventory.ItemIDByRegistryName(name.Value)
			if !found {
				return fmt.Errorf("unsupported hopper item %q at %v", name.Value, pos)
			}
			if runtimeExtension {
				canonicalName, known := inventory.ItemRegistryName(runtimeIDs[slot])
				if !known || canonicalName != name.Value {
					return fmt.Errorf("hopper runtime item ID does not match %q at %v slot %d", name.Value, pos, slot)
				}
			} else {
				runtimeIDs[slot] = canonicalID
			}
			count, ok := readFurnaceInt(item, "count")
			if !ok {
				count, ok = readFurnaceInt(item, "Count")
			}
			if !ok || runtimeIDs[slot] <= inventory.ItemAir || int(count) <= 0 || int(count) > inventory.GetMaxStackSize(runtimeIDs[slot]) {
				return fmt.Errorf("invalid hopper stack count or ID at %v slot %d", pos, slot)
			}
			damage := int32(0)
			if rawComponents := item.Get("components"); rawComponents != nil {
				components, ok := rawComponents.(*nbt.CompoundTag)
				if !ok {
					return fmt.Errorf("invalid hopper item components at %v slot %d", pos, slot)
				}
				if rawDamage := components.Get("minecraft:damage"); rawDamage != nil {
					value, ok := readFurnaceInt(components, "minecraft:damage")
					if !ok || value < 0 || value > 32767 {
						return fmt.Errorf("invalid hopper item damage component at %v slot %d", pos, slot)
					}
					damage = value
				}
			}
			if inventory.IsBundleItem(runtimeIDs[slot]) {
				return fmt.Errorf("bundle contents are unsupported in hopper inventories at %v slot %d", pos, slot)
			}
			canonicalDamages[slot] = damage
			hopper.Slots[slot] = inventory.ItemStack{ItemID: runtimeIDs[slot], Count: int(count), Damage: int(damage)}
		}
		for slot, runtimeID := range runtimeIDs {
			if runtimeID == 0 && seenSlots[slot] || runtimeID != 0 && !seenSlots[slot] {
				return fmt.Errorf("hopper runtime item ID extension mismatches Items at %v slot %d", pos, slot)
			}
		}
		if raw := entity.Get("MinecraftGoItemDamage"); raw != nil {
			extension, ok := raw.(*nbt.IntArrayTag)
			if !ok || len(extension.Value) != len(hopper.Slots) {
				return fmt.Errorf("invalid hopper item damage extension at %v", pos)
			}
			for slot, damage := range extension.Value {
				if damage < 0 || damage > 32767 || (runtimeIDs[slot] == 0 && damage != 0) || (runtimeIDs[slot] != 0 && damage != canonicalDamages[slot]) {
					return fmt.Errorf("invalid hopper item damage at %v slot %d", pos, slot)
				}
			}
		}
		if rawCooldown := entity.Get("TransferCooldown"); rawCooldown != nil {
			cooldown, ok := readFurnaceInt(entity, "TransferCooldown")
			if !ok {
				return fmt.Errorf("invalid hopper transfer cooldown at %v", pos)
			}
			if cooldown < 0 || cooldown > 1_000_000 {
				return fmt.Errorf("invalid hopper transfer cooldown at %v", pos)
			}
			hopper.TransferCooldown = int(cooldown)
		}
		e.hoppers[HopperKey{Dimension: dimension, Position: pos}] = &hopper
	}
	return nil
}

func (e *Engine) HopperSnapshot(pos world.BlockPos) inventory.HopperBlockEntity {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if hopper := e.hoppers[HopperKey{Dimension: e.CurrentDimension, Position: pos}]; hopper != nil {
		return *hopper
	}
	return inventory.HopperBlockEntity{}
}

func (e *Engine) UpdateHopper(pos world.BlockPos, update func(inventory.HopperBlockEntity) inventory.HopperBlockEntity) bool {
	if e == nil || update == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if !hopperEntityMatchesBlock(e.getBlockLocked(pos.X, pos.Y, pos.Z)) {
		return false
	}
	if e.hoppers == nil {
		e.hoppers = make(map[HopperKey]*inventory.HopperBlockEntity)
	}
	key := HopperKey{Dimension: e.CurrentDimension, Position: pos}
	current := inventory.HopperBlockEntity{}
	if existing := e.hoppers[key]; existing != nil {
		current = *existing
	}
	updated := update(current)
	if updated.TransferCooldown < 0 || updated.TransferCooldown > 1_000_000 {
		return false
	}
	for _, stack := range updated.Slots {
		if stack.IsEmpty() {
			if stack != (inventory.ItemStack{}) {
				return false
			}
			continue
		}
		if stack.ItemID <= inventory.ItemAir || stack.Count <= 0 || stack.Count > inventory.GetMaxStackSize(stack.ItemID) || stack.Damage < 0 || stack.Damage > 32767 ||
			inventory.IsBundleItem(stack.ItemID) || stack.BundleContentCount != 0 || stack.BundleContents != ([inventory.BundleCapacity]inventory.BundleContentStack{}) {
			return false
		}
	}
	e.hoppers[key] = &updated
	e.markChunkDirtyLocked(key.Dimension, pos)
	return true
}
