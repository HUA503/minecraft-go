package sim

import (
	"fmt"
	"sort"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

const maxLecternBookPages = 100

func containerBlockEntityID(blockID int32) string {
	if inventory.IsDispenserBlock(blockID) {
		return "minecraft:dispenser"
	}
	if inventory.IsShulkerBoxBlock(blockID) {
		return "minecraft:shulker_box"
	}
	switch inventory.BlockItemForState(blockID) {
	case inventory.ItemChest:
		return "minecraft:chest"
	case inventory.ItemTrappedChest:
		return "minecraft:trapped_chest"
	case inventory.ItemBarrel:
		return "minecraft:barrel"
	case inventory.ItemChiseledBookshelf:
		return "minecraft:chiseled_bookshelf"
	case inventory.ItemLectern:
		return "minecraft:lectern"
	case inventory.ItemCrafter:
		return "minecraft:crafter"
	case inventory.ItemDispenser:
		return "minecraft:dispenser"
	default:
		if inventory.IsCopperChestItem(inventory.BlockItemForState(blockID)) {
			return "minecraft:copper_chest"
		}
		if inventory.IsWoodShelfItem(inventory.BlockItemForState(blockID)) {
			return "minecraft:shelf"
		}
		return ""
	}
}

func savedChestBlockEntity(pos world.BlockPos, blockID int32, chest *inventory.ChestBlockEntity) (*nbt.CompoundTag, error) {
	if chest == nil {
		return nil, fmt.Errorf("nil chest at %v", pos)
	}
	entityID := containerBlockEntityID(blockID)
	if entityID == "" {
		return nil, fmt.Errorf("unsupported container block %d at %v", blockID, pos)
	}
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: entityID})
	entity.Put("x", &nbt.IntTag{Value: pos.X})
	entity.Put("y", &nbt.IntTag{Value: pos.Y})
	entity.Put("z", &nbt.IntTag{Value: pos.Z})
	if inventory.IsDispenserBlock(blockID) {
		for slot := 9; slot < len(chest.Slots); slot++ {
			if !chest.Slots[slot].IsEmpty() {
				return nil, fmt.Errorf("dispenser item in invalid slot %d at %v", slot, pos)
			}
		}
	}
	if inventory.IsChiseledBookshelfBlock(blockID) {
		if chest.LastInteractedSlot < -1 || chest.LastInteractedSlot >= inventory.ChiseledBookshelfSlotCount {
			return nil, fmt.Errorf("invalid chiseled bookshelf last interacted slot %d at %v", chest.LastInteractedSlot, pos)
		}
		for slot := inventory.ChiseledBookshelfSlotCount; slot < len(chest.Slots); slot++ {
			if !chest.Slots[slot].IsEmpty() {
				return nil, fmt.Errorf("chiseled bookshelf item in invalid slot %d at %v", slot, pos)
			}
		}
		for slot := 0; slot < inventory.ChiseledBookshelfSlotCount; slot++ {
			if !chest.Slots[slot].IsEmpty() && (chest.Slots[slot].Count != 1 || !isBookshelfBook(chest.Slots[slot].ItemID)) {
				return nil, fmt.Errorf("invalid item in chiseled bookshelf slot %d at %v", slot, pos)
			}
		}
		entity.Put("last_interacted_slot", &nbt.IntTag{Value: int32(chest.LastInteractedSlot)})
	}
	if inventory.IsWoodShelfBlock(blockID) {
		for slot := inventory.WoodShelfSlotCount; slot < len(chest.Slots); slot++ {
			if !chest.Slots[slot].IsEmpty() {
				return nil, fmt.Errorf("wood shelf item in invalid slot %d at %v", slot, pos)
			}
		}
	}
	if inventory.IsLecternBlock(blockID) {
		for slot := 1; slot < len(chest.Slots); slot++ {
			if !chest.Slots[slot].IsEmpty() {
				return nil, fmt.Errorf("lectern item in invalid slot %d at %v", slot, pos)
			}
		}
		if book := chest.Slots[0]; !book.IsEmpty() && (book.Count != 1 || !isBookshelfBook(book.ItemID)) {
			return nil, fmt.Errorf("invalid lectern book in slot 0 at %v", pos)
		}
	}
	items := &nbt.ListTag{ElementType: nbt.TagCompound}
	runtimeIDs := make([]int32, len(chest.Slots))
	damages := make([]int32, len(chest.Slots))
	for slot, stack := range chest.Slots {
		if stack.IsEmpty() {
			if stack != (inventory.ItemStack{}) {
				return nil, fmt.Errorf("invalid empty chest slot %d at %v", slot, pos)
			}
			continue
		}
		if stack.ItemID <= inventory.ItemAir || stack.Count <= 0 || stack.Count > inventory.GetMaxStackSize(stack.ItemID) || stack.Damage < 0 || stack.Damage > 32767 {
			return nil, fmt.Errorf("invalid chest item stack in slot %d at %v", slot, pos)
		}
		if inventory.IsBundleItem(stack.ItemID) {
			if !inventory.ValidateBundleContents(stack.ItemID, stack.Count, stack.BundleContents, stack.BundleContentCount) {
				return nil, fmt.Errorf("invalid chest bundle in slot %d at %v", slot, pos)
			}
		} else if stack.BundleContentCount != 0 || stack.BundleContents != ([inventory.BundleCapacity]inventory.BundleContentStack{}) {
			return nil, fmt.Errorf("non-bundle chest item has bundle contents in slot %d at %v", slot, pos)
		}
		name, ok := inventory.ItemRegistryName(stack.ItemID)
		if !ok {
			return nil, fmt.Errorf("chest item runtime ID %d has no Java registry name", stack.ItemID)
		}
		item := nbt.NewCompound()
		item.Put("Slot", &nbt.ByteTag{Value: int8(slot)})
		item.Put("id", &nbt.StringTag{Value: name})
		item.Put("count", &nbt.IntTag{Value: int32(stack.Count)})
		components := cloneNBTCompound(stack.Components)
		if components == nil && stack.Damage > 0 {
			components = nbt.NewCompound()
		}
		if components != nil {
			if stack.Damage > 0 {
				components.Put("minecraft:damage", &nbt.IntTag{Value: int32(stack.Damage)})
			} else {
				delete(components.Value, "minecraft:damage")
			}
		}
		if inventory.IsBundleItem(stack.ItemID) && stack.BundleContentCount > 0 {
			contents, err := bundleContentsToNBT(stack.BundleContents, stack.BundleContentCount)
			if err != nil {
				return nil, fmt.Errorf("invalid chest bundle in slot %d at %v: %w", slot, pos, err)
			}
			if components == nil {
				components = nbt.NewCompound()
			}
			components.Put("minecraft:bundle_contents", contents)
		}
		if components != nil && len(components.Value) > 0 {
			item.Put("components", components)
		}
		items.Elements = append(items.Elements, item)
		runtimeIDs[slot] = stack.ItemID
		damages[slot] = int32(stack.Damage)
	}
	entity.Put("Items", items)
	if inventory.IsLecternBlock(blockID) {
		if chest.LecternPage < 0 {
			return nil, fmt.Errorf("invalid lectern page %d at %v", chest.LecternPage, pos)
		}
		entity.Put("Page", &nbt.IntTag{Value: chest.LecternPage})
		if len(items.Elements) == 1 {
			book := cloneNBTCompound(items.Elements[0].(*nbt.CompoundTag))
			delete(book.Value, "Slot")
			entity.Put("Book", book)
		}
	}
	entity.Put("MinecraftGoRuntimeItemIds", &nbt.IntArrayTag{Value: runtimeIDs})
	entity.Put("MinecraftGoItemDamage", &nbt.IntArrayTag{Value: damages})
	return entity, nil
}

func chestItemsFromBlockEntity(entity *nbt.CompoundTag, pos world.BlockPos) (inventory.ChestBlockEntity, error) {
	chest := inventory.ChestBlockEntity{LastInteractedSlot: -1}
	items, ok := entity.Get("Items").(*nbt.ListTag)
	if !ok {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if id != nil && id.Value == "minecraft:lectern" {
			items = &nbt.ListTag{ElementType: nbt.TagCompound}
			if book, valid := entity.Get("Book").(*nbt.CompoundTag); valid && book != nil {
				entry := cloneNBTCompound(book)
				entry.Put("Slot", &nbt.ByteTag{Value: 0})
				items.Elements = append(items.Elements, entry)
			}
			ok = true
		}
	}
	if !ok || (len(items.Elements) > 0 && items.ElementType != nbt.TagCompound) {
		return chest, fmt.Errorf("invalid chest Items list at %v", pos)
	}
	if id, _ := entity.Get("id").(*nbt.StringTag); id != nil && id.Value == "minecraft:lectern" {
		if rawPage := entity.Get("Page"); rawPage != nil {
			page, valid := rawPage.(*nbt.IntTag)
			if !valid || page.Value < 0 {
				return chest, fmt.Errorf("invalid lectern page at %v", pos)
			}
			chest.LecternPage = page.Value
		}
	}
	runtimeIDs := [27]int32{}
	runtimeExtension := false
	if raw := entity.Get("MinecraftGoRuntimeItemIds"); raw != nil {
		extension, ok := raw.(*nbt.IntArrayTag)
		if !ok || len(extension.Value) != len(runtimeIDs) {
			return chest, fmt.Errorf("invalid chest runtime item ID extension at %v", pos)
		}
		copy(runtimeIDs[:], extension.Value)
		runtimeExtension = true
	}
	seenSlots := [27]bool{}
	canonicalDamages := [27]int32{}
	for _, rawItem := range items.Elements {
		item, ok := rawItem.(*nbt.CompoundTag)
		if !ok || item == nil {
			return chest, fmt.Errorf("invalid chest item entry at %v", pos)
		}
		slotTag, ok := item.Get("Slot").(*nbt.ByteTag)
		if !ok || slotTag.Value < 0 || slotTag.Value >= int8(len(chest.Slots)) || seenSlots[slotTag.Value] {
			return chest, fmt.Errorf("invalid or duplicate chest item slot at %v", pos)
		}
		slot := int(slotTag.Value)
		seenSlots[slot] = true
		name, ok := item.Get("id").(*nbt.StringTag)
		if !ok {
			return chest, fmt.Errorf("invalid chest item registry ID at %v slot %d", pos, slot)
		}
		canonicalID, found := inventory.ItemIDByRegistryName(name.Value)
		if !found {
			return chest, fmt.Errorf("unsupported chest item %q at %v", name.Value, pos)
		}
		if runtimeExtension {
			canonicalName, known := inventory.ItemRegistryName(runtimeIDs[slot])
			if !known || canonicalName != name.Value {
				return chest, fmt.Errorf("chest runtime item ID does not match %q at %v slot %d", name.Value, pos, slot)
			}
		} else {
			runtimeIDs[slot] = canonicalID
		}
		count, ok := readFurnaceInt(item, "count")
		if !ok {
			count, ok = readFurnaceInt(item, "Count")
		}
		if !ok || runtimeIDs[slot] <= inventory.ItemAir || count <= 0 || int(count) > inventory.GetMaxStackSize(runtimeIDs[slot]) {
			return chest, fmt.Errorf("invalid chest stack count or ID at %v slot %d", pos, slot)
		}
		damage := int32(0)
		var components *nbt.CompoundTag
		if raw := item.Get("components"); raw != nil {
			var valid bool
			components, valid = raw.(*nbt.CompoundTag)
			if !valid || components == nil {
				return chest, fmt.Errorf("invalid chest item components at %v slot %d", pos, slot)
			}
			if components.Get("minecraft:damage") != nil {
				value, valid := readFurnaceInt(components, "minecraft:damage")
				if !valid || value < 0 || value > 32767 {
					return chest, fmt.Errorf("invalid chest item damage at %v slot %d", pos, slot)
				}
				damage = value
			}
		}
		var bundleContents [inventory.BundleCapacity]inventory.BundleContentStack
		var bundleContentCount uint8
		itemComponents := cloneNBTCompound(components)
		if components != nil && components.Get("minecraft:bundle_contents") != nil {
			if !inventory.IsBundleItem(runtimeIDs[slot]) {
				return chest, fmt.Errorf("bundle contents on non-bundle chest item at %v slot %d", pos, slot)
			}
			var err error
			bundleContents, bundleContentCount, err = bundleContentsFromNBT(components.Get("minecraft:bundle_contents"))
			if err != nil {
				return chest, fmt.Errorf("invalid chest bundle at %v slot %d: %w", pos, slot, err)
			}
		}
		if itemComponents != nil {
			delete(itemComponents.Value, "minecraft:damage")
			delete(itemComponents.Value, "minecraft:bundle_contents")
			if len(itemComponents.Value) == 0 {
				itemComponents = nil
			}
		}
		if inventory.IsBundleItem(runtimeIDs[slot]) {
			if count != 1 || !inventory.ValidateBundleContents(runtimeIDs[slot], int(count), bundleContents, bundleContentCount) {
				return chest, fmt.Errorf("invalid chest bundle at %v slot %d", pos, slot)
			}
		} else if bundleContentCount != 0 {
			return chest, fmt.Errorf("bundle contents on non-bundle chest item at %v slot %d", pos, slot)
		}
		canonicalDamages[slot] = damage
		chest.Slots[slot] = inventory.ItemStack{ItemID: runtimeIDs[slot], Count: int(count), Damage: int(damage), Components: itemComponents, BundleContents: bundleContents, BundleContentCount: bundleContentCount}
	}
	for slot, runtimeID := range runtimeIDs {
		if runtimeID == 0 && seenSlots[slot] || runtimeID != 0 && !seenSlots[slot] {
			return chest, fmt.Errorf("chest runtime item ID extension mismatches Items at %v slot %d", pos, slot)
		}
	}
	if raw := entity.Get("MinecraftGoItemDamage"); raw != nil {
		extension, ok := raw.(*nbt.IntArrayTag)
		if !ok || len(extension.Value) != len(chest.Slots) {
			return chest, fmt.Errorf("invalid chest item damage extension at %v", pos)
		}
		for slot, damage := range extension.Value {
			if damage < 0 || damage > 32767 || runtimeIDs[slot] == 0 && damage != 0 || runtimeIDs[slot] != 0 && damage != canonicalDamages[slot] {
				return chest, fmt.Errorf("invalid chest item damage at %v slot %d", pos, slot)
			}
		}
	}
	return chest, nil
}

func (e *Engine) syncChestBlockEntitiesLocked(dimension int, chunk *world.Chunk) error {
	if chunk == nil {
		return nil
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return err
	}
	tracked := make(map[world.BlockPos]*inventory.ChestBlockEntity)
	for key, chest := range e.chests {
		if key.Dimension == dimension && key.Position.ToChunkPos() == chunk.Pos && inventory.IsContainerBlock(chunk.GetBlock(key.Position.X, key.Position.Y, key.Position.Z)) {
			tracked[key.Position] = chest
		}
	}
	merged := make([]*nbt.CompoundTag, 0, len(entities)+len(tracked))
	for _, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if id == nil || (id.Value != "minecraft:chest" && id.Value != "minecraft:trapped_chest" && id.Value != "minecraft:copper_chest" && id.Value != "minecraft:barrel" && id.Value != "minecraft:dispenser" &&
			id.Value != "minecraft:shulker_box" && id.Value != "minecraft:chiseled_bookshelf" && id.Value != "minecraft:shelf" && id.Value != "minecraft:lectern") {
			merged = append(merged, entity)
			continue
		}
		x, _ := entity.Get("x").(*nbt.IntTag)
		y, _ := entity.Get("y").(*nbt.IntTag)
		z, _ := entity.Get("z").(*nbt.IntTag)
		if x == nil || y == nil || z == nil {
			return fmt.Errorf("malformed chest position in chunk %v", chunk.Pos)
		}
		pos := world.BlockPos{X: x.Value, Y: y.Value, Z: z.Value}
		if _, replacing := tracked[pos]; replacing {
			continue
		}
		// Preserve untracked chest block entities and unknown metadata here. A
		// real chest removal deletes its entry at the time of the block change.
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
		entity, err := savedChestBlockEntity(pos, chunk.GetBlock(pos.X, pos.Y, pos.Z), tracked[pos])
		if err != nil {
			return err
		}
		merged = append(merged, entity)
	}
	return chunk.SetBlockEntities(merged)
}

func (e *Engine) restoreChestsFromChunkLocked(dimension int, chunk *world.Chunk) error {
	if chunk == nil {
		return nil
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return err
	}
	restored := make(map[ChestKey]*inventory.ChestBlockEntity)
	for _, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if id == nil || (id.Value != "minecraft:chest" && id.Value != "minecraft:trapped_chest" && id.Value != "minecraft:copper_chest" && id.Value != "minecraft:barrel" && id.Value != "minecraft:dispenser" &&
			id.Value != "minecraft:shulker_box" && id.Value != "minecraft:chiseled_bookshelf" && id.Value != "minecraft:shelf" && id.Value != "minecraft:lectern") {
			continue
		}
		x, xOK := entity.Get("x").(*nbt.IntTag)
		y, yOK := entity.Get("y").(*nbt.IntTag)
		z, zOK := entity.Get("z").(*nbt.IntTag)
		if !xOK || x == nil || !yOK || y == nil || !zOK || z == nil {
			return fmt.Errorf("malformed chest position in chunk %v", chunk.Pos)
		}
		pos := world.BlockPos{X: x.Value, Y: y.Value, Z: z.Value}
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.ToChunkPos() != chunk.Pos {
			return fmt.Errorf("invalid chest position %v in chunk %v", pos, chunk.Pos)
		}
		blockID := chunk.GetBlock(pos.X, pos.Y, pos.Z)
		if containerBlockEntityID(blockID) != id.Value {
			continue
		}
		chest, err := chestItemsFromBlockEntity(entity, pos)
		if err != nil {
			return err
		}
		if id.Value == "minecraft:dispenser" {
			for slot := 9; slot < len(chest.Slots); slot++ {
				if !chest.Slots[slot].IsEmpty() {
					return fmt.Errorf("dispenser has item outside slots 0-8 at %v", pos)
				}
			}
		}
		if id.Value == "minecraft:chiseled_bookshelf" {
			if lastSlot := entity.Get("last_interacted_slot"); lastSlot != nil {
				last, ok := lastSlot.(*nbt.IntTag)
				if !ok || last.Value < -1 || last.Value >= inventory.ChiseledBookshelfSlotCount {
					return fmt.Errorf("invalid chiseled bookshelf last interacted slot at %v", pos)
				}
				chest.LastInteractedSlot = int(last.Value)
			}
			for slot := inventory.ChiseledBookshelfSlotCount; slot < len(chest.Slots); slot++ {
				if !chest.Slots[slot].IsEmpty() {
					return fmt.Errorf("chiseled bookshelf has item outside slots 0-5 at %v", pos)
				}
			}
			for slot := 0; slot < inventory.ChiseledBookshelfSlotCount; slot++ {
				if !chest.Slots[slot].IsEmpty() && (chest.Slots[slot].Count != 1 || !isBookshelfBook(chest.Slots[slot].ItemID)) {
					return fmt.Errorf("invalid item in chiseled bookshelf slot %d at %v", slot, pos)
				}
			}
		}
		if id.Value == "minecraft:shelf" {
			for slot := inventory.WoodShelfSlotCount; slot < len(chest.Slots); slot++ {
				if !chest.Slots[slot].IsEmpty() {
					return fmt.Errorf("wood shelf has item outside slots 0-2 at %v", pos)
				}
			}
		}
		if id.Value == "minecraft:lectern" {
			for slot := 1; slot < len(chest.Slots); slot++ {
				if !chest.Slots[slot].IsEmpty() {
					return fmt.Errorf("lectern has item outside slot 0 at %v", pos)
				}
			}
			if book := chest.Slots[0]; !book.IsEmpty() && (book.Count != 1 || !isBookshelfBook(book.ItemID)) {
				return fmt.Errorf("invalid lectern book in slot 0 at %v", pos)
			}
		}
		key := ChestKey{Dimension: dimension, Position: pos}
		if _, duplicate := restored[key]; duplicate {
			return fmt.Errorf("duplicate chest block entity at %v", pos)
		}
		restored[key] = &chest
	}
	if e.chests == nil {
		e.chests = make(map[ChestKey]*inventory.ChestBlockEntity)
	}
	for key, chest := range restored {
		e.chests[key] = chest
	}
	// Empty dispensers may be present in older/local saves without a block-
	// entity entry. Index their nine-slot container so redstone can activate it.
	for local, state := range chunk.ModifiedBlocks {
		if !inventory.IsDispenserBlock(state) {
			continue
		}
		pos := world.BlockPos{X: local.X, Y: local.Y, Z: local.Z}
		key := ChestKey{Dimension: dimension, Position: pos}
		if e.chests[key] == nil && containerBlockEntityID(chunk.GetBlock(pos.X, pos.Y, pos.Z)) == "minecraft:dispenser" {
			e.chests[key] = inventory.NewChestBlockEntity()
		}
	}
	return nil
}

// UseWoodShelfSlot swaps the selected hotbar stack with one shelf slot.
// Creative interaction replaces the shelf slot with the selected stack while
// leaving the player's inventory untouched, matching Java 26.3 behavior.
func (e *Engine) UseWoodShelfSlot(playerID int32, pos world.BlockPos, slot int) bool {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || slot < 0 || slot >= inventory.WoodShelfSlotCount {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	blockState := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	if !inventory.IsWoodShelfBlock(blockState) {
		return false
	}
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil || player.GameMode == 3 || !player.IsAlive {
		return false
	}
	key := ChestKey{Dimension: e.CurrentDimension, Position: pos}
	if e.chests == nil {
		e.chests = make(map[ChestKey]*inventory.ChestBlockEntity)
	}
	shelf := e.chests[key]
	if shelf == nil {
		shelf = inventory.NewChestBlockEntity()
	}
	updatedShelf := *shelf
	updatedInventory := *player.Inventory
	selected := updatedInventory.SelectedHotbar
	if selected < 0 || selected >= 9 {
		return false
	}
	if _, _, powered, ok := inventory.WoodShelfStateProperties(blockState); ok && powered {
		group := e.poweredWoodShelfGroupLocked(pos, blockState)
		if len(group) == 0 || len(group)*inventory.WoodShelfSlotCount > 9 {
			return false
		}
		groupShelves := make([]*inventory.ChestBlockEntity, len(group))
		for shelfIndex, shelfPos := range group {
			groupKey := ChestKey{Dimension: e.CurrentDimension, Position: shelfPos}
			current := e.chests[groupKey]
			if current == nil {
				current = inventory.NewChestBlockEntity()
			}
			copy := *current
			for index := inventory.WoodShelfSlotCount; index < len(copy.Slots); index++ {
				if !copy.Slots[index].IsEmpty() {
					return false
				}
			}
			groupShelves[shelfIndex] = &copy
		}
		firstHotbar := 9 - len(group)*inventory.WoodShelfSlotCount
		// Slots are traversed from visual left to right. Validate the complete
		// transfer before mutating any inventory or block entity.
		for shelfIndex, shelf := range groupShelves {
			for shelfSlot := 0; shelfSlot < inventory.WoodShelfSlotCount; shelfSlot++ {
				hotbarSlot := firstHotbar + shelfIndex*inventory.WoodShelfSlotCount + shelfSlot
				if !validShelfInteractionStack(shelf.Slots[shelfSlot]) || !validShelfInteractionStack(updatedInventory.Slots[hotbarSlot]) {
					return false
				}
			}
		}
		for shelfIndex, shelf := range groupShelves {
			for shelfSlot := 0; shelfSlot < inventory.WoodShelfSlotCount; shelfSlot++ {
				hotbarSlot := firstHotbar + shelfIndex*inventory.WoodShelfSlotCount + shelfSlot
				shelf.Slots[shelfSlot], updatedInventory.Slots[hotbarSlot] = cloneShelfStack(updatedInventory.Slots[hotbarSlot]), cloneShelfStack(shelf.Slots[shelfSlot])
			}
			e.chests[ChestKey{Dimension: e.CurrentDimension, Position: group[shelfIndex]}] = shelf
			e.markChunkDirtyLocked(e.CurrentDimension, group[shelfIndex])
		}
		*player.Inventory = updatedInventory
		return true
	}
	playerStack := updatedInventory.Slots[selected]
	if !validShelfInteractionStack(playerStack) {
		return false
	}
	if player.GameMode == 1 {
		updatedShelf.Slots[slot] = cloneShelfStack(playerStack)
	} else {
		updatedShelf.Slots[slot], updatedInventory.Slots[selected] = cloneShelfStack(playerStack), cloneShelfStack(updatedShelf.Slots[slot])
	}
	for index := inventory.WoodShelfSlotCount; index < len(updatedShelf.Slots); index++ {
		if !updatedShelf.Slots[index].IsEmpty() {
			return false
		}
	}
	e.chests[key] = &updatedShelf
	*player.Inventory = updatedInventory
	e.markChunkDirtyLocked(key.Dimension, pos)
	return true
}

// poweredWoodShelfGroupLocked returns up to three adjacent powered shelves
// with matching wood and facing, ordered from the player's visual left to
// right when looking at their front faces.
func (e *Engine) poweredWoodShelfGroupLocked(pos world.BlockPos, state int32) []world.BlockPos {
	itemID, facing, powered, ok := inventory.WoodShelfStateProperties(state)
	if !ok || !powered {
		return nil
	}
	axisX, step := false, int32(1)
	switch facing {
	case inventory.WoodShelfFacingNorth:
		axisX, step = true, -1
	case inventory.WoodShelfFacingSouth:
		axisX, step = true, 1
	case inventory.WoodShelfFacingEast:
		step = -1
	case inventory.WoodShelfFacingWest:
		step = 1
	default:
		return nil
	}
	coordinate := func(p world.BlockPos) int32 {
		if axisX {
			return p.X
		}
		return p.Z
	}
	base := coordinate(pos)
	positions := []world.BlockPos{pos}
	for _, direction := range []int32{-1, 1} {
		for distance := int32(1); len(positions) < 3; distance++ {
			candidate := pos
			if axisX {
				candidate.X += step * direction * distance
			} else {
				candidate.Z += step * direction * distance
			}
			neighbor := e.getBlockLocked(candidate.X, candidate.Y, candidate.Z)
			neighborItem, neighborFacing, neighborPowered, neighborOK := inventory.WoodShelfStateProperties(neighbor)
			if !neighborOK || !neighborPowered || neighborItem != itemID || neighborFacing != facing {
				break
			}
			positions = append(positions, candidate)
		}
	}
	sort.Slice(positions, func(i, j int) bool {
		return (coordinate(positions[i])-base)*step < (coordinate(positions[j])-base)*step
	})
	return positions
}

func validShelfInteractionStack(stack inventory.ItemStack) bool {
	if stack.IsEmpty() {
		return stack == (inventory.ItemStack{})
	}
	return stack.ItemID > inventory.ItemAir && stack.Count > 0 && stack.Count <= inventory.GetMaxStackSize(stack.ItemID)
}

func cloneShelfStack(stack inventory.ItemStack) inventory.ItemStack {
	stack.Components = cloneNBTCompound(stack.Components)
	return stack
}

func (e *Engine) ChestSnapshot(pos world.BlockPos) inventory.ChestBlockEntity {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if chest := e.chests[ChestKey{Dimension: e.CurrentDimension, Position: pos}]; chest != nil {
		snapshot := *chest
		for slot := range snapshot.Slots {
			snapshot.Slots[slot].Components = cloneNBTCompound(snapshot.Slots[slot].Components)
		}
		return snapshot
	}
	return inventory.ChestBlockEntity{LastInteractedSlot: -1}
}

// ChestBlockEntitySnapshot returns the validated NBT representation used by
// world saves for one loaded container.
func (e *Engine) ChestBlockEntitySnapshot(pos world.BlockPos) (*nbt.CompoundTag, error) {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return nil, fmt.Errorf("invalid container position %v", pos)
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.CurrentDimension < 0 || e.CurrentDimension >= len(e.DimensionWorlds) {
		return nil, fmt.Errorf("invalid current dimension %d", e.CurrentDimension)
	}
	chunk := e.DimensionWorlds[e.CurrentDimension][pos.ToChunkPos()]
	if chunk == nil {
		return nil, fmt.Errorf("container chunk at %v is not loaded", pos)
	}
	state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	if !inventory.IsContainerBlock(state) {
		return nil, fmt.Errorf("no container at %v", pos)
	}
	chest := e.chests[ChestKey{Dimension: e.CurrentDimension, Position: pos}]
	if chest == nil {
		chest = inventory.NewChestBlockEntity()
	}
	return savedChestBlockEntity(pos, state, chest)
}

// ApplyChestBlockEntitySnapshot validates a network snapshot before replacing
// one loaded container's inventory. Callers must validate authorization.
func (e *Engine) ApplyChestBlockEntitySnapshot(pos world.BlockPos, snapshot *nbt.CompoundTag) error {
	if e == nil || snapshot == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return fmt.Errorf("invalid container snapshot or position")
	}
	state := e.GetBlock(pos.X, pos.Y, pos.Z)
	if !inventory.IsContainerBlock(state) {
		return fmt.Errorf("no container at %v", pos)
	}
	id, _ := snapshot.Get("id").(*nbt.StringTag)
	x, xOK := snapshot.Get("x").(*nbt.IntTag)
	y, yOK := snapshot.Get("y").(*nbt.IntTag)
	z, zOK := snapshot.Get("z").(*nbt.IntTag)
	if id == nil || id.Value != containerBlockEntityID(state) || !xOK || !yOK || !zOK ||
		x.Value != pos.X || y.Value != pos.Y || z.Value != pos.Z {
		return fmt.Errorf("container snapshot identity does not match %v", pos)
	}
	chest, err := chestItemsFromBlockEntity(snapshot, pos)
	if err != nil {
		return err
	}
	if inventory.IsChiseledBookshelfBlock(state) {
		lastTag := snapshot.Get("last_interacted_slot")
		last, ok := lastTag.(*nbt.IntTag)
		if !ok || last.Value < -1 || last.Value >= inventory.ChiseledBookshelfSlotCount {
			return fmt.Errorf("invalid chiseled bookshelf last interacted slot at %v", pos)
		}
		chest.LastInteractedSlot = int(last.Value)
	}
	if !e.UpdateChest(pos, func(inventory.ChestBlockEntity) inventory.ChestBlockEntity { return chest }) {
		return fmt.Errorf("could not apply container snapshot at %v", pos)
	}
	return nil
}

// WoodShelfDisplay is a detached snapshot used by the client to render the
// item sprites stored in the shelf's three slots.
type WoodShelfDisplay struct {
	Position world.BlockPos
	BlockID  int32
	Items    [inventory.WoodShelfSlotCount]int32
}

// GetWoodShelfDisplays returns shelf block entities in stable position order.
func (e *Engine) GetWoodShelfDisplays() []WoodShelfDisplay {
	if e == nil {
		return nil
	}
	e.mu.RLock()
	dimension := e.CurrentDimension
	displays := make([]WoodShelfDisplay, 0)
	for key, chest := range e.chests {
		if key.Dimension != dimension || chest == nil {
			continue
		}
		blockID := e.getBlockLocked(key.Position.X, key.Position.Y, key.Position.Z)
		if !inventory.IsWoodShelfBlock(blockID) {
			continue
		}
		display := WoodShelfDisplay{Position: key.Position, BlockID: blockID}
		hasContents := false
		for slot := range display.Items {
			if !chest.Slots[slot].IsEmpty() {
				display.Items[slot] = chest.Slots[slot].ItemID
				hasContents = true
			}
		}
		if !hasContents {
			continue
		}
		displays = append(displays, display)
	}
	e.mu.RUnlock()
	sort.Slice(displays, func(i, j int) bool {
		a, b := displays[i].Position, displays[j].Position
		if a.X != b.X {
			return a.X < b.X
		}
		if a.Y != b.Y {
			return a.Y < b.Y
		}
		return a.Z < b.Z
	})
	return displays
}

func isBookshelfBook(itemID int32) bool {
	return itemID == inventory.ItemBook || itemID == inventory.ItemWritableBook ||
		itemID == inventory.ItemWrittenBook || itemID == inventory.ItemEnchantedBook
}

// UseChiseledBookshelfSlot inserts one book into an empty slot or removes the
// book in an occupied slot. The player inventory and block entity are updated
// together under the engine lock so a failed retrieval cannot lose an item.
func (e *Engine) UseChiseledBookshelfSlot(playerID int32, pos world.BlockPos, slot int) bool {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || slot < 0 || slot >= inventory.ChiseledBookshelfSlotCount {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	if !inventory.IsChiseledBookshelfBlock(state) || state == inventory.ItemChiseledBookshelf {
		return false
	}
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil || player.GameMode == 3 || !player.IsAlive {
		return false
	}
	key := ChestKey{Dimension: e.CurrentDimension, Position: pos}
	if e.chests == nil {
		e.chests = make(map[ChestKey]*inventory.ChestBlockEntity)
	}
	shelf := e.chests[key]
	if shelf == nil {
		shelf = inventory.NewChestBlockEntity()
	}
	updated := *shelf
	updatedInventory := *player.Inventory
	if !updated.Slots[slot].IsEmpty() {
		book := updated.Slots[slot]
		if updatedInventory.AddItemStack(book) != 0 {
			return false
		}
		updated.Slots[slot] = inventory.ItemStack{}
	} else {
		selectedSlot := updatedInventory.SelectedHotbar
		selected := updatedInventory.GetSelectedItem()
		if !isBookshelfBook(selected.ItemID) || selected.Count <= 0 {
			return false
		}
		book := selected
		book.Count = 1
		updated.Slots[slot] = book
		if player.GameMode != 1 && updatedInventory.RemoveItem(selectedSlot, 1) != nil {
			return false
		}
	}
	updated.LastInteractedSlot = slot
	e.chests[key] = &updated
	*player.Inventory = updatedInventory
	facing, _, ok := inventory.ChiseledBookshelfStateProperties(state)
	if !ok {
		return false
	}
	var occupied uint8
	for i := 0; i < inventory.ChiseledBookshelfSlotCount; i++ {
		if !updated.Slots[i].IsEmpty() {
			occupied |= 1 << i
		}
	}
	e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.ChiseledBookshelfBlockState(facing, occupied))
	e.markChunkDirtyLocked(e.CurrentDimension, pos)
	return true
}

// UseLecternBook inserts one selected book into an empty lectern. Inventory
// and block entity changes are committed together while holding the engine lock.
func (e *Engine) UseLecternBook(playerID int32, pos world.BlockPos) bool {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if !inventory.IsLecternBlock(e.getBlockLocked(pos.X, pos.Y, pos.Z)) {
		return false
	}
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil || player.GameMode == 3 || !player.IsAlive {
		return false
	}
	key := ChestKey{Dimension: e.CurrentDimension, Position: pos}
	current := e.chests[key]
	updated := inventory.ChestBlockEntity{LastInteractedSlot: -1}
	if current != nil {
		updated = *current
	}
	if !updated.Slots[0].IsEmpty() {
		return false
	}
	updatedInventory := *player.Inventory
	selectedSlot := updatedInventory.SelectedHotbar
	selected := updatedInventory.GetSelectedItem()
	if !isBookshelfBook(selected.ItemID) || selected.Count <= 0 {
		return false
	}
	book := selected
	book.Count = 1
	updated.Slots[0] = book
	if player.GameMode != 1 && updatedInventory.RemoveItem(selectedSlot, 1) != nil {
		return false
	}
	if e.chests == nil {
		e.chests = make(map[ChestKey]*inventory.ChestBlockEntity)
	}
	e.chests[key] = &updated
	*player.Inventory = updatedInventory
	e.markChunkDirtyLocked(key.Dimension, pos)
	return true
}

// SetLecternPage saves the currently displayed page for a populated lectern.
func (e *Engine) SetLecternPage(pos world.BlockPos, page int) bool {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || page < 0 || page >= maxLecternBookPages {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if !inventory.IsLecternBlock(e.getBlockLocked(pos.X, pos.Y, pos.Z)) {
		return false
	}
	key := ChestKey{Dimension: e.CurrentDimension, Position: pos}
	chest := e.chests[key]
	if chest == nil || chest.Slots[0].IsEmpty() {
		return false
	}
	if chest.LecternPage == int32(page) {
		return true
	}
	updated := *chest
	updated.LecternPage = int32(page)
	e.chests[key] = &updated
	e.markChunkDirtyLocked(key.Dimension, pos)
	return true
}

// ChestPartner returns one adjacent, already-loaded ordinary chest. It avoids
// triggering chunk I/O from an interaction or rendering callback.
func (e *Engine) ChestPartner(pos world.BlockPos) (world.BlockPos, bool) {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return world.BlockPos{}, false
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.CurrentDimension < 0 || e.CurrentDimension >= len(e.DimensionWorlds) {
		return world.BlockPos{}, false
	}
	worldChunks := e.DimensionWorlds[e.CurrentDimension]
	return pairedChestInChunks(worldChunks, pos)
}

func pairedChestInChunks(worldChunks map[world.ChunkPos]*world.Chunk, pos world.BlockPos) (world.BlockPos, bool) {
	if worldChunks == nil {
		return world.BlockPos{}, false
	}
	partner, ok := chestPartnerInChunks(worldChunks, pos)
	if !ok {
		return world.BlockPos{}, false
	}
	// A chest can belong to only one pair. Require the candidate to choose
	// this chest too, so a three-chest row or T does not expose overlapping
	// double-chest menus depending on which block the player opened.
	if reciprocal, ok := chestPartnerInChunks(worldChunks, partner); !ok || reciprocal != pos {
		return world.BlockPos{}, false
	}
	return partner, true
}

func chestPartnerInChunks(worldChunks map[world.ChunkPos]*world.Chunk, pos world.BlockPos) (world.BlockPos, bool) {
	chunk := worldChunks[pos.ToChunkPos()]
	if chunk == nil {
		return world.BlockPos{}, false
	}
	blockState := chunk.GetBlock(pos.X, pos.Y, pos.Z)
	itemID := inventory.BlockItemForState(blockState)
	if !inventory.IsChestOrBarrelBlock(blockState) || itemID == inventory.ItemBarrel {
		return world.BlockPos{}, false
	}
	// Java pairs only one chest along one horizontal axis. Prefer X so a
	// malformed three-chest arrangement still resolves consistently.
	for _, offset := range [][2]int32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		candidate := world.BlockPos{X: pos.X + offset[0], Y: pos.Y, Z: pos.Z + offset[1]}
		if !world.ValidBlockCoordinates(candidate.X, candidate.Y, candidate.Z) {
			continue
		}
		neighbor := worldChunks[candidate.ToChunkPos()]
		if neighbor != nil && chestStatesCanPair(itemID, blockState, neighbor.GetBlock(candidate.X, candidate.Y, candidate.Z)) {
			return candidate, true
		}
	}
	return world.BlockPos{}, false
}

func chestStatesCanPair(itemID, first, second int32) bool {
	secondItemID := inventory.BlockItemForState(second)
	if inventory.IsCopperChestItem(itemID) && inventory.IsCopperChestItem(secondItemID) {
		facingA, typeA, waterA, okA := copperChestPairProperties(first)
		facingB, typeB, waterB, okB := copperChestPairProperties(second)
		if !okA || !okB || facingA != facingB || waterA != waterB {
			return false
		}
		return typeA == inventory.CopperChestTypeSingle && typeB == inventory.CopperChestTypeSingle ||
			typeA == inventory.CopperChestTypeLeft && typeB == inventory.CopperChestTypeRight ||
			typeA == inventory.CopperChestTypeRight && typeB == inventory.CopperChestTypeLeft
	}
	if secondItemID != itemID {
		return false
	}
	if itemID != inventory.ItemTrappedChest {
		return first == second
	}
	facingA, typeA, waterA, okA := inventory.TrappedChestStateProperties(first)
	facingB, typeB, waterB, okB := inventory.TrappedChestStateProperties(second)
	if !okA || !okB || facingA != facingB || waterA != waterB {
		return false
	}
	return typeA == inventory.TrappedChestTypeSingle && typeB == inventory.TrappedChestTypeSingle ||
		typeA == inventory.TrappedChestTypeLeft && typeB == inventory.TrappedChestTypeRight ||
		typeA == inventory.TrappedChestTypeRight && typeB == inventory.TrappedChestTypeLeft
}

func copperChestPairProperties(state int32) (facing, chestType int, waterlogged bool, ok bool) {
	_, facing, chestType, _, waterlogged, ok = inventory.CopperChestStateProperties(state)
	return
}

func (e *Engine) UpdateChest(pos world.BlockPos, update func(inventory.ChestBlockEntity) inventory.ChestBlockEntity) bool {
	if e == nil || update == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if !inventory.IsContainerBlock(e.getBlockLocked(pos.X, pos.Y, pos.Z)) {
		return false
	}
	if e.chests == nil {
		e.chests = make(map[ChestKey]*inventory.ChestBlockEntity)
	}
	key := ChestKey{Dimension: e.CurrentDimension, Position: pos}
	current := inventory.ChestBlockEntity{LastInteractedSlot: -1}
	if existing := e.chests[key]; existing != nil {
		current = *existing
	}
	updated := update(current)
	blockState := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	if inventory.IsChiseledBookshelfBlock(blockState) {
		if updated.LastInteractedSlot < -1 || updated.LastInteractedSlot >= inventory.ChiseledBookshelfSlotCount {
			return false
		}
		for slot := inventory.ChiseledBookshelfSlotCount; slot < len(updated.Slots); slot++ {
			if !updated.Slots[slot].IsEmpty() {
				return false
			}
		}
		for slot := 0; slot < inventory.ChiseledBookshelfSlotCount; slot++ {
			if !updated.Slots[slot].IsEmpty() && (updated.Slots[slot].Count != 1 || !isBookshelfBook(updated.Slots[slot].ItemID)) {
				return false
			}
		}
	}
	if inventory.IsWoodShelfBlock(blockState) {
		if updated.LastInteractedSlot < -1 || updated.LastInteractedSlot >= inventory.WoodShelfSlotCount {
			return false
		}
		for slot := inventory.WoodShelfSlotCount; slot < len(updated.Slots); slot++ {
			if !updated.Slots[slot].IsEmpty() {
				return false
			}
		}
	}
	if inventory.IsLecternBlock(blockState) {
		if updated.LecternPage < 0 || !updated.Slots[0].IsEmpty() && (updated.Slots[0].Count != 1 || !isBookshelfBook(updated.Slots[0].ItemID)) {
			return false
		}
		for slot := 1; slot < len(updated.Slots); slot++ {
			if !updated.Slots[slot].IsEmpty() {
				return false
			}
		}
	}
	if inventory.IsDispenserBlock(blockState) {
		for slot := 9; slot < len(updated.Slots); slot++ {
			if !updated.Slots[slot].IsEmpty() {
				return false
			}
		}
	}
	for slot, stack := range updated.Slots {
		if stack.IsEmpty() {
			if stack != (inventory.ItemStack{}) {
				return false
			}
			continue
		}
		if stack.ItemID <= inventory.ItemAir || stack.Count <= 0 || stack.Count > inventory.GetMaxStackSize(stack.ItemID) || stack.Damage < 0 || stack.Damage > 32767 {
			return false
		}
		if inventory.IsBundleItem(stack.ItemID) {
			if !inventory.ValidateBundleContents(stack.ItemID, stack.Count, stack.BundleContents, stack.BundleContentCount) {
				return false
			}
		} else if stack.BundleContentCount != 0 || stack.BundleContents != ([inventory.BundleCapacity]inventory.BundleContentStack{}) {
			return false
		}
		_ = slot
	}
	e.chests[key] = &updated
	if inventory.IsChiseledBookshelfBlock(blockState) {
		facing, _, _ := inventory.ChiseledBookshelfStateProperties(blockState)
		var occupied uint8
		for slot := 0; slot < inventory.ChiseledBookshelfSlotCount; slot++ {
			if !updated.Slots[slot].IsEmpty() {
				occupied |= 1 << slot
			}
		}
		e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.ChiseledBookshelfBlockState(facing, occupied))
	}
	e.markChunkDirtyLocked(key.Dimension, pos)
	return true
}

// dropChestContentsLocked spills a chest's inventory and removes its runtime entry.
// The caller must hold Engine.mu.
func (e *Engine) dropChestContentsLocked(dimension int, pos world.BlockPos) {
	key := ChestKey{Dimension: dimension, Position: pos}
	if chest := e.chests[key]; chest != nil {
		center := Vec3{X: float64(pos.X) + .5, Y: float64(pos.Y) + .5, Z: float64(pos.Z) + .5}
		for _, stack := range chest.Slots {
			if !stack.IsEmpty() {
				e.spawnItemDropStackLocked(stack, center, Vec3{Y: .1}, .2)
			}
		}
		delete(e.chests, key)
	}
	delete(e.chestViewers, key)
	if dimension < 0 || dimension >= len(e.DimensionWorlds) {
		return
	}
	chunk := e.DimensionWorlds[dimension][pos.ToChunkPos()]
	if chunk == nil {
		return
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return
	}
	filtered := make([]*nbt.CompoundTag, 0, len(entities))
	removed := false
	for _, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		x, _ := entity.Get("x").(*nbt.IntTag)
		y, _ := entity.Get("y").(*nbt.IntTag)
		z, _ := entity.Get("z").(*nbt.IntTag)
		if id != nil && (id.Value == "minecraft:chest" || id.Value == "minecraft:trapped_chest" || id.Value == "minecraft:copper_chest" || id.Value == "minecraft:barrel" || id.Value == "minecraft:shulker_box" || id.Value == "minecraft:chiseled_bookshelf" || id.Value == "minecraft:lectern") && x != nil && y != nil && z != nil &&
			x.Value == pos.X && y.Value == pos.Y && z.Value == pos.Z {
			removed = true
			continue
		}
		filtered = append(filtered, entity)
	}
	if removed {
		_ = chunk.SetBlockEntities(filtered)
	}
}
