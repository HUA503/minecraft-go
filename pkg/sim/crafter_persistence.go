package sim

import (
	"fmt"
	"sort"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func crafterEntityMatchesBlock(blockID int32) bool {
	if blockID == inventory.ItemCrafter {
		return true
	}
	_, _, ok := inventory.CrafterStateProperties(blockID)
	return ok
}

func savedCrafterBlockEntity(pos world.BlockPos, crafter *inventory.CrafterBlockEntity) (*nbt.CompoundTag, error) {
	if crafter == nil || crafter.DisabledSlots&^uint16((1<<9)-1) != 0 {
		return nil, fmt.Errorf("invalid crafter state at %v", pos)
	}
	chest := inventory.ChestBlockEntity{LastInteractedSlot: -1}
	for slot, stack := range crafter.Slots {
		if crafter.IsSlotDisabled(slot) && !stack.IsEmpty() {
			return nil, fmt.Errorf("disabled crafter slot %d is occupied at %v", slot, pos)
		}
		chest.Slots[slot] = stack
	}
	entity, err := savedChestBlockEntity(pos, inventory.ItemCrafter, &chest)
	if err != nil {
		return nil, err
	}
	entity.Put("disabled_slots", &nbt.IntTag{Value: int32(crafter.DisabledSlots)})
	return entity, nil
}

func (e *Engine) syncCrafterBlockEntitiesLocked(dimension int, chunk *world.Chunk) error {
	if chunk == nil {
		return nil
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return err
	}
	tracked := make(map[world.BlockPos]*inventory.CrafterBlockEntity)
	for key, crafter := range e.crafters {
		if key.Dimension == dimension && key.Position.ToChunkPos() == chunk.Pos && crafterEntityMatchesBlock(chunk.GetBlock(key.Position.X, key.Position.Y, key.Position.Z)) {
			tracked[key.Position] = crafter
		}
	}
	merged := make([]*nbt.CompoundTag, 0, len(entities)+len(tracked))
	for _, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if id == nil || id.Value != "minecraft:crafter" {
			merged = append(merged, entity)
			continue
		}
		x, _ := entity.Get("x").(*nbt.IntTag)
		y, _ := entity.Get("y").(*nbt.IntTag)
		z, _ := entity.Get("z").(*nbt.IntTag)
		if x == nil || y == nil || z == nil {
			return fmt.Errorf("malformed crafter position in chunk %v", chunk.Pos)
		}
		pos := world.BlockPos{X: x.Value, Y: y.Value, Z: z.Value}
		if _, replacing := tracked[pos]; replacing {
			continue
		}
		if crafterEntityMatchesBlock(chunk.GetBlock(pos.X, pos.Y, pos.Z)) {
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
		entity, err := savedCrafterBlockEntity(pos, tracked[pos])
		if err != nil {
			return err
		}
		merged = append(merged, entity)
	}
	return chunk.SetBlockEntities(merged)
}

func (e *Engine) restoreCraftersFromChunkLocked(dimension int, chunk *world.Chunk) error {
	if chunk == nil {
		return nil
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return err
	}
	if e.crafters == nil {
		e.crafters = make(map[CrafterKey]*inventory.CrafterBlockEntity)
	}
	seen := make(map[world.BlockPos]struct{})
	for _, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if id == nil || id.Value != "minecraft:crafter" {
			continue
		}
		x, xOK := entity.Get("x").(*nbt.IntTag)
		y, yOK := entity.Get("y").(*nbt.IntTag)
		z, zOK := entity.Get("z").(*nbt.IntTag)
		if !xOK || x == nil || !yOK || y == nil || !zOK || z == nil {
			return fmt.Errorf("malformed crafter position in chunk %v", chunk.Pos)
		}
		pos := world.BlockPos{X: x.Value, Y: y.Value, Z: z.Value}
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.ToChunkPos() != chunk.Pos {
			return fmt.Errorf("invalid crafter position %v in chunk %v", pos, chunk.Pos)
		}
		if _, exists := seen[pos]; exists {
			return fmt.Errorf("duplicate crafter block entity at %v", pos)
		}
		seen[pos] = struct{}{}
		if !crafterEntityMatchesBlock(chunk.GetBlock(pos.X, pos.Y, pos.Z)) {
			continue
		}
		chest, err := chestItemsFromBlockEntity(entity, pos)
		if err != nil {
			return fmt.Errorf("invalid crafter items at %v: %w", pos, err)
		}
		for slot := 9; slot < len(chest.Slots); slot++ {
			if !chest.Slots[slot].IsEmpty() {
				return fmt.Errorf("crafter item in invalid slot %d at %v", slot, pos)
			}
		}
		disabled := uint16(0)
		if raw := entity.Get("disabled_slots"); raw != nil {
			value, ok := readFurnaceInt(entity, "disabled_slots")
			if !ok || value < 0 || value >= 1<<9 {
				return fmt.Errorf("invalid crafter disabled-slot mask at %v", pos)
			}
			disabled = uint16(value)
		}
		crafter := &inventory.CrafterBlockEntity{DisabledSlots: disabled}
		copy(crafter.Slots[:], chest.Slots[:len(crafter.Slots)])
		for slot, stack := range crafter.Slots {
			if crafter.IsSlotDisabled(slot) && !stack.IsEmpty() {
				return fmt.Errorf("disabled crafter slot %d is occupied at %v", slot, pos)
			}
		}
		e.crafters[CrafterKey{Dimension: dimension, Position: pos}] = crafter
	}
	// Modified-block state is the local format's sparse index for placed blocks.
	// Initialize empty block entities for old saves that lack a Crafter NBT entry.
	for local, state := range chunk.ModifiedBlocks {
		_, _, stateCrafter := inventory.CrafterStateProperties(state)
		if !stateCrafter && state != inventory.ItemCrafter {
			continue
		}
		pos := world.BlockPos{X: local.X, Y: local.Y, Z: local.Z}
		key := CrafterKey{Dimension: dimension, Position: pos}
		if e.crafters[key] == nil && crafterEntityMatchesBlock(chunk.GetBlock(pos.X, pos.Y, pos.Z)) {
			e.crafters[key] = &inventory.CrafterBlockEntity{}
		}
	}
	return nil
}

func (e *Engine) CrafterSnapshot(pos world.BlockPos) inventory.CrafterBlockEntity {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if crafter := e.crafters[CrafterKey{Dimension: e.CurrentDimension, Position: pos}]; crafter != nil {
		return *crafter
	}
	return inventory.CrafterBlockEntity{}
}

func validCrafterInventory(crafter inventory.CrafterBlockEntity) bool {
	if crafter.DisabledSlots&^uint16((1<<9)-1) != 0 {
		return false
	}
	for slot, stack := range crafter.Slots {
		if stack.IsEmpty() {
			if stack != (inventory.ItemStack{}) {
				return false
			}
			continue
		}
		if crafter.IsSlotDisabled(slot) || stack.ItemID <= inventory.ItemAir || stack.Count <= 0 || stack.Count > inventory.GetMaxStackSize(stack.ItemID) || stack.Damage < 0 || stack.Damage > 32767 {
			return false
		}
		if inventory.IsBundleItem(stack.ItemID) {
			if !inventory.ValidateBundleContents(stack.ItemID, stack.Count, stack.BundleContents, stack.BundleContentCount) {
				return false
			}
		} else if stack.BundleContentCount != 0 || stack.BundleContents != ([inventory.BundleCapacity]inventory.BundleContentStack{}) {
			return false
		}
	}
	return true
}

func (e *Engine) UpdateCrafter(pos world.BlockPos, update func(inventory.CrafterBlockEntity) inventory.CrafterBlockEntity) bool {
	if e == nil || update == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if !crafterEntityMatchesBlock(e.getBlockLocked(pos.X, pos.Y, pos.Z)) {
		return false
	}
	if e.crafters == nil {
		e.crafters = make(map[CrafterKey]*inventory.CrafterBlockEntity)
	}
	key := CrafterKey{Dimension: e.CurrentDimension, Position: pos}
	current := inventory.CrafterBlockEntity{}
	if existing := e.crafters[key]; existing != nil {
		current = *existing
	}
	updated := update(current)
	if !validCrafterInventory(updated) {
		return false
	}
	e.crafters[key] = &updated
	e.markChunkDirtyLocked(key.Dimension, pos)
	return true
}

func (e *Engine) onCrafterBlockStateChangeLocked(dimension int, pos world.BlockPos, oldState, newState int32) {
	oldCrafter := crafterEntityMatchesBlock(oldState)
	newCrafter := crafterEntityMatchesBlock(newState)
	key := CrafterKey{Dimension: dimension, Position: pos}
	if oldCrafter && !newCrafter {
		if crafter := e.crafters[key]; crafter != nil {
			center := Vec3{X: float64(pos.X) + .5, Y: float64(pos.Y) + .5, Z: float64(pos.Z) + .5}
			for _, stack := range crafter.Slots {
				if !stack.IsEmpty() {
					e.spawnItemDropStackLocked(stack, center, Vec3{Y: .1}, .2)
				}
			}
			delete(e.crafters, key)
		}
	}
	if newCrafter {
		if e.crafters == nil {
			e.crafters = make(map[CrafterKey]*inventory.CrafterBlockEntity)
		}
		if e.crafters[key] == nil {
			e.crafters[key] = &inventory.CrafterBlockEntity{}
		}
	}
}
