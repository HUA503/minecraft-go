package sim

import (
	"fmt"
	"sort"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func saveCampfireBlockEntity(pos world.BlockPos, campfire *inventory.CampfireBlockEntity) (*nbt.CompoundTag, error) {
	if campfire == nil {
		return nil, fmt.Errorf("nil campfire at %v", pos)
	}
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: "minecraft:campfire"})
	entity.Put("x", &nbt.IntTag{Value: pos.X})
	entity.Put("y", &nbt.IntTag{Value: pos.Y})
	entity.Put("z", &nbt.IntTag{Value: pos.Z})
	items := &nbt.ListTag{ElementType: nbt.TagCompound}
	progress := make([]int32, len(campfire.Slots))
	totals := make([]int32, len(campfire.Slots))
	for index, slot := range campfire.Slots {
		if slot.Input.IsEmpty() {
			if slot.Input != (inventory.ItemStack{}) || slot.Progress != 0 {
				return nil, fmt.Errorf("invalid empty campfire slot %d at %v", index, pos)
			}
			continue
		}
		if slot.Input.Count != 1 || !inventory.IsCampfireFood(slot.Input.ItemID) || slot.Input.Damage < 0 || slot.Input.Damage > 32767 || slot.Progress < 0 || slot.Progress >= inventory.CampfireCookTime {
			return nil, fmt.Errorf("invalid campfire slot %d at %v", index, pos)
		}
		name, ok := inventory.ItemRegistryName(slot.Input.ItemID)
		if !ok {
			return nil, fmt.Errorf("campfire item %d has no registry name", slot.Input.ItemID)
		}
		item := nbt.NewCompound()
		item.Put("Slot", &nbt.ByteTag{Value: int8(index)})
		item.Put("id", &nbt.StringTag{Value: name})
		item.Put("count", &nbt.IntTag{Value: 1})
		if slot.Input.Damage > 0 {
			components := nbt.NewCompound()
			components.Put("minecraft:damage", &nbt.IntTag{Value: int32(slot.Input.Damage)})
			item.Put("components", components)
		}
		items.Elements = append(items.Elements, item)
		progress[index] = int32(slot.Progress)
		totals[index] = inventory.CampfireCookTime
	}
	entity.Put("Items", items)
	entity.Put("CookingTimes", &nbt.IntArrayTag{Value: progress})
	entity.Put("CookingTotalTimes", &nbt.IntArrayTag{Value: totals})
	return entity, nil
}

func (e *Engine) syncCampfireBlockEntitiesLocked(dimension int, chunk *world.Chunk) error {
	if chunk == nil {
		return nil
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return err
	}
	tracked := make(map[world.BlockPos]*inventory.CampfireBlockEntity)
	for key, campfire := range e.campfires {
		if key.Dimension == dimension && key.Position.ToChunkPos() == chunk.Pos && campfire != nil && inventory.IsCampfireState(chunk.GetBlock(key.Position.X, key.Position.Y, key.Position.Z)) {
			tracked[key.Position] = campfire
		}
	}
	merged := make([]*nbt.CompoundTag, 0, len(entities)+len(tracked))
	for _, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if id == nil || id.Value != "minecraft:campfire" {
			merged = append(merged, entity)
			continue
		}
		x, xOK := entity.Get("x").(*nbt.IntTag)
		y, yOK := entity.Get("y").(*nbt.IntTag)
		z, zOK := entity.Get("z").(*nbt.IntTag)
		if !xOK || !yOK || !zOK {
			return fmt.Errorf("malformed campfire position in chunk %v", chunk.Pos)
		}
		pos := world.BlockPos{X: x.Value, Y: y.Value, Z: z.Value}
		if _, replacing := tracked[pos]; replacing {
			continue
		}
		if !inventory.IsCampfireState(chunk.GetBlock(pos.X, pos.Y, pos.Z)) {
			continue
		}
		merged = append(merged, entity)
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
		entity, err := saveCampfireBlockEntity(pos, tracked[pos])
		if err != nil {
			return err
		}
		merged = append(merged, entity)
	}
	return chunk.SetBlockEntities(merged)
}

func (e *Engine) restoreCampfiresFromChunkLocked(dimension int, chunk *world.Chunk) error {
	if chunk == nil {
		return nil
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return err
	}
	if e.campfires == nil {
		e.campfires = make(map[FurnaceKey]*inventory.CampfireBlockEntity)
	}
	for _, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if id == nil || id.Value != "minecraft:campfire" {
			continue
		}
		x, xOK := entity.Get("x").(*nbt.IntTag)
		y, yOK := entity.Get("y").(*nbt.IntTag)
		z, zOK := entity.Get("z").(*nbt.IntTag)
		if !xOK || !yOK || !zOK {
			return fmt.Errorf("malformed campfire position in chunk %v", chunk.Pos)
		}
		pos := world.BlockPos{X: x.Value, Y: y.Value, Z: z.Value}
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.ToChunkPos() != chunk.Pos {
			return fmt.Errorf("invalid campfire position %v in chunk %v", pos, chunk.Pos)
		}
		if !inventory.IsCampfireState(chunk.GetBlock(pos.X, pos.Y, pos.Z)) {
			continue
		}
		items, ok := entity.Get("Items").(*nbt.ListTag)
		if !ok || (len(items.Elements) > 0 && items.ElementType != nbt.TagCompound) {
			return fmt.Errorf("invalid campfire Items at %v", pos)
		}
		readArray := func(key string) ([]int32, error) {
			raw := entity.Get(key)
			if raw == nil {
				return make([]int32, 4), nil
			}
			arr, ok := raw.(*nbt.IntArrayTag)
			if !ok || len(arr.Value) != 4 {
				return nil, fmt.Errorf("invalid campfire %s at %v", key, pos)
			}
			return arr.Value, nil
		}
		progress, err := readArray("CookingTimes")
		if err != nil {
			return err
		}
		totals, err := readArray("CookingTotalTimes")
		if err != nil {
			return err
		}
		var campfire inventory.CampfireBlockEntity
		seen := [4]bool{}
		for _, raw := range items.Elements {
			item, ok := raw.(*nbt.CompoundTag)
			if !ok {
				return fmt.Errorf("invalid campfire item at %v", pos)
			}
			slotTag, ok := item.Get("Slot").(*nbt.ByteTag)
			if !ok || slotTag.Value < 0 || slotTag.Value >= 4 || seen[slotTag.Value] {
				return fmt.Errorf("invalid campfire slot at %v", pos)
			}
			index := int(slotTag.Value)
			seen[index] = true
			name, ok := item.Get("id").(*nbt.StringTag)
			if !ok {
				return fmt.Errorf("invalid campfire item ID at %v slot %d", pos, index)
			}
			itemID, ok := inventory.ItemIDByRegistryName(name.Value)
			if !ok || !inventory.IsCampfireFood(itemID) {
				return fmt.Errorf("unsupported campfire food %q at %v", name.Value, pos)
			}
			count, ok := readFurnaceInt(item, "count")
			if !ok {
				count, ok = readFurnaceInt(item, "Count")
			}
			if !ok || count != 1 {
				return fmt.Errorf("invalid campfire item count at %v slot %d", pos, index)
			}
			if progress[index] < 0 || progress[index] >= inventory.CampfireCookTime || totals[index] != 0 && totals[index] != inventory.CampfireCookTime {
				return fmt.Errorf("invalid campfire timer at %v slot %d", pos, index)
			}
			campfire.Slots[index] = inventory.CampfireCookingSlot{Input: inventory.ItemStack{ItemID: itemID, Count: 1}, Progress: int(progress[index])}
		}
		for index := range campfire.Slots {
			if !seen[index] && (progress[index] != 0 || totals[index] != 0) {
				return fmt.Errorf("campfire timer on empty slot at %v slot %d", pos, index)
			}
		}
		e.campfires[FurnaceKey{Dimension: dimension, Position: pos}] = &campfire
	}
	return nil
}
