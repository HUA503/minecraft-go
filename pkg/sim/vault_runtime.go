package sim

import (
	"encoding/binary"
	"fmt"
	"reflect"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

const vaultBlockEntityID = "minecraft:vault"

type vaultRewardEntry struct {
	name         string
	weight       uint64
	min          int
	max          int
	damageMin    int
	damageMax    int
	potion       string
	bookOptions  []string
	bookEnchant  string
	bookLevel    int
	enchantMin   int
	enchantMax   int
	amplifierMin int
	amplifierMax int
}

// Reward entries keep vanilla table weights and attach supported item components.
// Unknown item IDs or components are skipped rather than silently altered.
var vaultCommonRewardEntries = [...]vaultRewardEntry{
	{name: "minecraft:arrow", weight: 4, min: 2, max: 8},
	{name: "minecraft:tipped_arrow", weight: 4, min: 2, max: 8, potion: "minecraft:poison"},
	{name: "minecraft:emerald", weight: 4, min: 2, max: 4},
	{name: "minecraft:wind_charge", weight: 3, min: 1, max: 3},
	{name: "minecraft:iron_ingot", weight: 3, min: 1, max: 4},
	{name: "minecraft:honey_bottle", weight: 3, min: 1, max: 2},
	{name: "minecraft:ominous_bottle", weight: 2, min: 1, max: 1, amplifierMin: 0, amplifierMax: 1},
	{name: "minecraft:wind_charge", weight: 1, min: 4, max: 12},
	{name: "minecraft:diamond", weight: 1, min: 1, max: 1},
}

var vaultRareRewardEntries = [...]vaultRewardEntry{
	{name: "minecraft:emerald", weight: 3, min: 2, max: 4},
	{name: "minecraft:shield", weight: 3, min: 1, max: 1, damageMin: 168, damageMax: 336}, // set_damage 0.5..1.0 of 336 durability
	{name: "minecraft:bow", weight: 3, min: 1, max: 1, enchantMin: 5, enchantMax: 15},
	{name: "minecraft:crossbow", weight: 2, min: 1, max: 1, enchantMin: 5, enchantMax: 20},
	{name: "minecraft:iron_axe", weight: 2, min: 1, max: 1, enchantMin: 0, enchantMax: 10},
	{name: "minecraft:iron_chestplate", weight: 2, min: 1, max: 1, enchantMin: 0, enchantMax: 10},
	{name: "minecraft:golden_carrot", weight: 2, min: 1, max: 2},
	{name: "minecraft:enchanted_book", weight: 2, min: 1, max: 1, bookOptions: []string{"minecraft:sharpness", "minecraft:bane_of_arthropods", "minecraft:efficiency", "minecraft:fortune", "minecraft:silk_touch", "minecraft:feather_falling"}},
	{name: "minecraft:enchanted_book", weight: 2, min: 1, max: 1, bookOptions: []string{"minecraft:riptide", "minecraft:loyalty", "minecraft:channeling", "minecraft:impaling", "minecraft:mending"}},
	{name: "minecraft:diamond_chestplate", weight: 1, min: 1, max: 1, enchantMin: 5, enchantMax: 15},
	{name: "minecraft:diamond_axe", weight: 1, min: 1, max: 1, enchantMin: 5, enchantMax: 15},
}

var vaultOminousCommonRewardEntries = [...]vaultRewardEntry{
	{name: "minecraft:emerald", weight: 5, min: 4, max: 10},
	{name: "minecraft:wind_charge", weight: 4, min: 8, max: 12},
	{name: "minecraft:tipped_arrow", weight: 3, min: 4, max: 12, potion: "minecraft:strong_slowness"},
	{name: "minecraft:ominous_bottle", weight: 1, min: 1, max: 1, amplifierMin: 2, amplifierMax: 4},
	{name: "minecraft:diamond", weight: 2, min: 2, max: 3},
}

var vaultOminousRareRewardEntries = [...]vaultRewardEntry{
	{name: "minecraft:emerald_block", weight: 5, min: 1, max: 1},
	{name: "minecraft:iron_block", weight: 4, min: 1, max: 1},
	{name: "minecraft:crossbow", weight: 4, min: 1, max: 1, enchantMin: 5, enchantMax: 20},
	{name: "minecraft:golden_apple", weight: 3, min: 1, max: 1},
	{name: "minecraft:diamond_axe", weight: 3, min: 1, max: 1, enchantMin: 10, enchantMax: 20},
	{name: "minecraft:diamond_chestplate", weight: 3, min: 1, max: 1, enchantMin: 10, enchantMax: 20},
	{name: "minecraft:enchanted_book", weight: 2, min: 1, max: 1, bookOptions: []string{"minecraft:knockback", "minecraft:punch", "minecraft:smite", "minecraft:looting", "minecraft:multishot"}},
	{name: "minecraft:enchanted_book", weight: 2, min: 1, max: 1, bookOptions: []string{"minecraft:breach", "minecraft:density"}},
	{name: "minecraft:enchanted_book", weight: 2, min: 1, max: 1, bookEnchant: "minecraft:wind_burst", bookLevel: 1},
	{name: "minecraft:diamond_block", weight: 1, min: 1, max: 1},
}

var vaultUniqueRewardEntries = [...]vaultRewardEntry{
	{name: "minecraft:golden_apple", weight: 4, min: 1, max: 1},
	{name: "minecraft:bolt_armor_trim_smithing_template", weight: 3, min: 1, max: 1},
	{name: "minecraft:guster_banner_pattern", weight: 2, min: 1, max: 1},
	{name: "minecraft:music_disc_precipice", weight: 2, min: 1, max: 1},
	{name: "minecraft:trident", weight: 1, min: 1, max: 1},
}

var vaultOminousUniqueRewardEntries = [...]vaultRewardEntry{
	{name: "minecraft:enchanted_golden_apple", weight: 3, min: 1, max: 1},
	{name: "minecraft:flow_armor_trim_smithing_template", weight: 3, min: 1, max: 1},
	{name: "minecraft:flow_banner_pattern", weight: 2, min: 1, max: 1},
	{name: "minecraft:music_disc_creator", weight: 1, min: 1, max: 1},
	{name: "minecraft:heavy_core", weight: 1, min: 1, max: 1},
}

func uuidNBT(uuid [16]byte) *nbt.IntArrayTag {
	return &nbt.IntArrayTag{Value: []int32{
		int32(binary.BigEndian.Uint32(uuid[0:4])),
		int32(binary.BigEndian.Uint32(uuid[4:8])),
		int32(binary.BigEndian.Uint32(uuid[8:12])),
		int32(binary.BigEndian.Uint32(uuid[12:16])),
	}}
}

func uuidFromNBT(tag *nbt.IntArrayTag) ([16]byte, bool) {
	var uuid [16]byte
	if tag == nil || len(tag.Value) != 4 {
		return uuid, false
	}
	for i, value := range tag.Value {
		binary.BigEndian.PutUint32(uuid[i*4:i*4+4], uint32(value))
	}
	return uuid, true
}

func findVaultBlockEntity(entities []*nbt.CompoundTag, pos world.BlockPos) (int, error) {
	found := -1
	for i, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if id == nil || id.Value != vaultBlockEntityID {
			continue
		}
		x, xOK := entity.Get("x").(*nbt.IntTag)
		y, yOK := entity.Get("y").(*nbt.IntTag)
		z, zOK := entity.Get("z").(*nbt.IntTag)
		if !xOK || !yOK || !zOK {
			return -1, fmt.Errorf("malformed vault block entity position")
		}
		if x.Value == pos.X && y.Value == pos.Y && z.Value == pos.Z {
			if found >= 0 {
				return -1, fmt.Errorf("duplicate vault block entity at %v", pos)
			}
			found = i
		}
	}
	return found, nil
}

func newVaultBlockEntity(pos world.BlockPos) *nbt.CompoundTag {
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: vaultBlockEntityID})
	entity.Put("x", &nbt.IntTag{Value: pos.X})
	entity.Put("y", &nbt.IntTag{Value: pos.Y})
	entity.Put("z", &nbt.IntTag{Value: pos.Z})
	entity.Put("rewarded_players", &nbt.ListTag{ElementType: nbt.TagIntArray})
	return entity
}

func vaultRewardedPlayers(entity *nbt.CompoundTag) (map[[16]byte]struct{}, error) {
	claimed := make(map[[16]byte]struct{})
	raw := entity.Get("rewarded_players")
	if raw == nil {
		return claimed, nil
	}
	list, ok := raw.(*nbt.ListTag)
	if !ok || list.ElementType != nbt.TagIntArray {
		return nil, fmt.Errorf("invalid vault rewarded_players list")
	}
	for _, value := range list.Elements {
		array, ok := value.(*nbt.IntArrayTag)
		if !ok {
			return nil, fmt.Errorf("invalid UUID tag in vault rewarded_players list")
		}
		uuid, valid := uuidFromNBT(array)
		if !valid {
			return nil, fmt.Errorf("invalid UUID in vault rewarded_players list")
		}
		claimed[uuid] = struct{}{}
	}
	return claimed, nil
}

func vaultEjectQueue(entity *nbt.CompoundTag) ([]inventory.ItemStack, error) {
	raw := entity.Get("items_to_eject")
	if raw == nil {
		return nil, nil
	}
	list, ok := raw.(*nbt.ListTag)
	if !ok || list.ElementType != nbt.TagCompound {
		return nil, fmt.Errorf("invalid vault items_to_eject list")
	}
	queued := make([]inventory.ItemStack, 0, len(list.Elements))
	for i, rawItem := range list.Elements {
		item, ok := rawItem.(*nbt.CompoundTag)
		if !ok {
			return nil, fmt.Errorf("invalid vault ejection item %d", i)
		}
		nameTag, ok := item.Get("id").(*nbt.StringTag)
		if !ok || nameTag.Value == "" {
			return nil, fmt.Errorf("invalid vault ejection item ID at index %d", i)
		}
		itemID, ok := inventory.ItemIDByRegistryName(nameTag.Value)
		if !ok {
			return nil, fmt.Errorf("unsupported vault ejection item %q", nameTag.Value)
		}
		countTag, ok := item.Get("count").(*nbt.IntTag)
		if !ok || countTag.Value <= 0 || int(countTag.Value) > inventory.GetMaxStackSize(itemID) {
			return nil, fmt.Errorf("invalid vault ejection count at index %d", i)
		}
		stack := inventory.ItemStack{ItemID: itemID, Count: int(countTag.Value)}
		if rawComponents := item.Get("components"); rawComponents != nil {
			components, ok := rawComponents.(*nbt.CompoundTag)
			if !ok || components == nil || len(components.Value) != 1 {
				return nil, fmt.Errorf("unsupported vault ejection item components at index %d", i)
			}
			if itemID == inventory.ItemTippedArrow {
				contents, ok := components.Get("minecraft:potion_contents").(*nbt.CompoundTag)
				if !ok || contents == nil {
					return nil, fmt.Errorf("invalid tipped-arrow potion component at index %d", i)
				}
				potion, potionOK := contents.Get("potion").(*nbt.StringTag)
				if !potionOK || potion.Value != "minecraft:poison" && potion.Value != "minecraft:strong_slowness" {
					return nil, fmt.Errorf("invalid tipped-arrow potion component at index %d", i)
				}
			} else if itemID == inventory.ItemShield {
				damage, ok := components.Get("minecraft:damage").(*nbt.IntTag)
				if !ok || damage.Value < 0 || damage.Value > 336 {
					return nil, fmt.Errorf("invalid shield damage component at index %d", i)
				}
				stack.Damage = int(damage.Value)
			} else if itemID == inventory.ItemEnchantedBook {
				if !validVaultStoredEnchantments(components.Get("minecraft:stored_enchantments")) {
					return nil, fmt.Errorf("invalid enchanted-book component at index %d", i)
				}
			} else if itemID == inventory.ItemOminousBottle {
				amplifier, ok := components.Get("minecraft:ominous_bottle_amplifier").(*nbt.IntTag)
				if !ok || amplifier.Value < 0 || amplifier.Value > 4 {
					return nil, fmt.Errorf("invalid ominous bottle component at index %d", i)
				}
			} else if !validVaultGearEnchantments(itemID, components.Get("minecraft:enchantments")) {
				return nil, fmt.Errorf("invalid enchanted-gear component at index %d", i)
			} else {
				// Keep validated vanilla enchantment components on supported gear.
			}
			stack.Components = cloneNBTCompound(components)
		}
		queued = append(queued, stack)
	}
	return queued, nil
}

var vaultBookEnchantMaxLevel = map[string]int32{
	"minecraft:sharpness": 5, "minecraft:bane_of_arthropods": 5, "minecraft:efficiency": 5,
	"minecraft:fortune": 3, "minecraft:silk_touch": 1, "minecraft:feather_falling": 4,
	"minecraft:riptide": 3, "minecraft:loyalty": 3, "minecraft:channeling": 1,
	"minecraft:impaling": 5, "minecraft:mending": 1, "minecraft:knockback": 2,
	"minecraft:punch": 2, "minecraft:smite": 5, "minecraft:looting": 3,
	"minecraft:multishot": 1, "minecraft:breach": 4, "minecraft:density": 5,
	"minecraft:wind_burst": 3,
}

func validVaultStoredEnchantments(raw nbt.Tag) bool {
	component, ok := raw.(*nbt.CompoundTag)
	if !ok || len(component.Value) != 1 {
		return false
	}
	levels, ok := component.Get("levels").(*nbt.CompoundTag)
	if !ok || len(levels.Value) != 1 {
		return false
	}
	for name, rawLevel := range levels.Value {
		maxLevel, supported := vaultBookEnchantMaxLevel[name]
		level, valid := rawLevel.(*nbt.IntTag)
		return supported && valid && level.Value > 0 && level.Value <= maxLevel
	}
	return false
}

func validVaultGearEnchantments(itemID int32, raw nbt.Tag) bool {
	component, ok := raw.(*nbt.CompoundTag)
	if !ok || len(component.Value) != 1 {
		return false
	}
	levels, ok := component.Get("levels").(*nbt.CompoundTag)
	if !ok || len(levels.Value) == 0 || len(levels.Value) > len(vaultLootEnchantDefinitions) {
		return false
	}
	seenExclusive := make(map[string]struct{}, len(levels.Value))
	for name, rawLevel := range levels.Value {
		var definition *vaultLootEnchantDefinition
		for i := range vaultLootEnchantDefinitions {
			if vaultLootEnchantDefinitions[i].name == name && vaultHasItemID(vaultLootEnchantDefinitions[i].itemIDs, itemID) {
				definition = &vaultLootEnchantDefinitions[i]
				break
			}
		}
		level, valid := rawLevel.(*nbt.IntTag)
		if definition == nil || !valid || level.Value < 1 || int(level.Value) > definition.maxLevel {
			return false
		}
		if definition.exclusiveSet != "" {
			if _, duplicate := seenExclusive[definition.exclusiveSet]; duplicate {
				return false
			}
			seenExclusive[definition.exclusiveSet] = struct{}{}
		}
	}
	return true
}

func setVaultEjectQueue(entity *nbt.CompoundTag, items []inventory.ItemStack) error {
	list := &nbt.ListTag{ElementType: nbt.TagCompound, Elements: make([]nbt.Tag, 0, len(items))}
	for _, stack := range items {
		name, ok := inventory.ItemRegistryName(stack.ItemID)
		if !ok || stack.Count <= 0 || stack.Count > inventory.GetMaxStackSize(stack.ItemID) {
			return fmt.Errorf("invalid vault ejection stack %+v", stack)
		}
		if stack.Damage < 0 || stack.Damage > 336 || stack.Damage > 0 && stack.ItemID != inventory.ItemShield {
			return fmt.Errorf("unsupported vault ejection damage for stack %+v", stack)
		}
		item := nbt.NewCompound()
		item.Put("id", &nbt.StringTag{Value: name})
		item.Put("count", &nbt.IntTag{Value: int32(stack.Count)})
		if stack.Components != nil || stack.Damage > 0 {
			components := cloneNBTCompound(stack.Components)
			if components == nil {
				components = nbt.NewCompound()
			}
			if stack.Damage > 0 {
				components.Put("minecraft:damage", &nbt.IntTag{Value: int32(stack.Damage)})
			}
			item.Put("components", components)
		}
		list.Elements = append(list.Elements, item)
	}
	entity.Put("items_to_eject", list)
	return nil
}

func vaultStateResumeTick(entity *nbt.CompoundTag) (int64, bool) {
	tag, ok := entity.Get("state_updating_resumes_at").(*nbt.LongTag)
	if !ok || tag.Value < 0 {
		return 0, false
	}
	return tag.Value, true
}

func setVaultStateResumeTick(entity *nbt.CompoundTag, tick int64) {
	if tick < 0 {
		tick = 0
	}
	entity.Put("state_updating_resumes_at", &nbt.LongTag{Value: tick})
}

// VaultBlockEntitySnapshot returns a detached block-entity copy for bounded
// project-local multiplayer replication.
func (e *Engine) VaultBlockEntitySnapshot(pos world.BlockPos) (*nbt.CompoundTag, bool) {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return nil, false
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.CurrentDimension < 0 || e.CurrentDimension >= len(e.DimensionWorlds) {
		return nil, false
	}
	chunk := e.DimensionWorlds[e.CurrentDimension][pos.ToChunkPos()]
	if chunk == nil || !inventory.IsVaultBlock(chunk.GetBlock(pos.X, pos.Y, pos.Z)) {
		return nil, false
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return nil, false
	}
	index, err := findVaultBlockEntity(entities, pos)
	if err != nil || index < 0 {
		return nil, false
	}
	return cloneNBTCompound(entities[index]), true
}

// ApplyVaultBlockEntitySnapshot replaces one loaded vault's persisted runtime
// data after checking its identity and every field consumed by the simulator.
// Callers still need to validate network reach and authorization.
func (e *Engine) ApplyVaultBlockEntitySnapshot(pos world.BlockPos, snapshot *nbt.CompoundTag) error {
	if e == nil || snapshot == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return fmt.Errorf("invalid vault snapshot or position")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.CurrentDimension < 0 || e.CurrentDimension >= len(e.DimensionWorlds) {
		return fmt.Errorf("invalid current dimension %d", e.CurrentDimension)
	}
	if !inventory.IsVaultBlock(e.getBlockLocked(pos.X, pos.Y, pos.Z)) {
		return fmt.Errorf("no vault at %v", pos)
	}
	id, _ := snapshot.Get("id").(*nbt.StringTag)
	x, xOK := snapshot.Get("x").(*nbt.IntTag)
	y, yOK := snapshot.Get("y").(*nbt.IntTag)
	z, zOK := snapshot.Get("z").(*nbt.IntTag)
	if id == nil || id.Value != vaultBlockEntityID || !xOK || !yOK || !zOK ||
		x.Value != pos.X || y.Value != pos.Y || z.Value != pos.Z {
		return fmt.Errorf("vault snapshot identity does not match %v", pos)
	}
	claimed, err := vaultRewardedPlayers(snapshot)
	if err != nil {
		return fmt.Errorf("invalid vault claim data at %v: %w", pos, err)
	}
	if len(claimed) > 4096 {
		return fmt.Errorf("vault claim data at %v exceeds player limit", pos)
	}
	queue, err := vaultEjectQueue(snapshot)
	if err != nil {
		return fmt.Errorf("invalid vault reward queue at %v: %w", pos, err)
	}
	if len(queue) > 32 {
		return fmt.Errorf("vault reward queue at %v exceeds stack limit", pos)
	}
	_, _, state, ok := inventory.VaultStateProperties(e.getBlockLocked(pos.X, pos.Y, pos.Z))
	if !ok {
		return fmt.Errorf("invalid vault block state at %v", pos)
	}
	resumeAt, hasResumeAt := vaultStateResumeTick(snapshot)
	if state == inventory.VaultStateUnlocking || state == inventory.VaultStateEjecting {
		if !hasResumeAt {
			return fmt.Errorf("invalid vault update deadline at %v", pos)
		}
	} else if hasResumeAt && resumeAt != 0 || len(queue) > 0 {
		return fmt.Errorf("idle vault at %v has pending runtime data", pos)
	}
	chunk := e.DimensionWorlds[e.CurrentDimension][pos.ToChunkPos()]
	if chunk == nil {
		return fmt.Errorf("vault chunk at %v is not loaded", pos)
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return fmt.Errorf("read vault block entities at %v: %w", pos, err)
	}
	index, err := findVaultBlockEntity(entities, pos)
	if err != nil {
		return err
	}
	if index >= 0 {
		if reflect.DeepEqual(entities[index], snapshot) {
			return nil
		}
		currentQueue, queueErr := vaultEjectQueue(entities[index])
		if queueErr != nil {
			return fmt.Errorf("invalid existing vault queue at %v: %w", pos, queueErr)
		}
		if len(currentQueue) > 0 && !reflect.DeepEqual(currentQueue, queue) {
			return fmt.Errorf("vault at %v already has a pending reward queue", pos)
		}
		currentClaims, claimsErr := vaultRewardedPlayers(entities[index])
		if claimsErr != nil {
			return fmt.Errorf("invalid existing vault claims at %v: %w", pos, claimsErr)
		}
		for uuid := range currentClaims {
			claimed[uuid] = struct{}{}
		}
		if len(claimed) > 4096 {
			return fmt.Errorf("vault claim data at %v exceeds player limit", pos)
		}
		setVaultRewardedPlayers(snapshot, claimed)
	}
	copy := cloneNBTCompound(snapshot)
	if copy == nil {
		return fmt.Errorf("could not clone vault snapshot at %v", pos)
	}
	// Tick counters are process-local, so preserve the animation's remaining
	// phase with a short local deadline instead of copying another engine's tick.
	if state == inventory.VaultStateUnlocking {
		setVaultStateResumeTick(copy, e.TickCount+14)
	} else if state == inventory.VaultStateEjecting {
		setVaultStateResumeTick(copy, e.TickCount+1)
	}
	if index >= 0 {
		entities[index] = copy
	} else {
		entities = append(entities, copy)
	}
	if err := chunk.SetBlockEntities(entities); err != nil {
		return fmt.Errorf("save vault snapshot at %v: %w", pos, err)
	}
	if e.vaultStateTicks == nil {
		e.vaultStateTicks = make(map[VaultKey]struct{})
	}
	key := VaultKey{Dimension: e.CurrentDimension, Position: pos}
	if state == inventory.VaultStateUnlocking || state == inventory.VaultStateEjecting || len(queue) > 0 {
		e.vaultStateTicks[key] = struct{}{}
	} else {
		delete(e.vaultStateTicks, key)
	}
	return nil
}

// restoreVaultStateTicksFromChunkLocked indexes only vaults that have a
// persisted state deadline or unfinished reward queue. Callers hold Engine.mu.
func (e *Engine) restoreVaultStateTicksFromChunkLocked(dimension int, chunk *world.Chunk) error {
	if chunk == nil || dimension < 0 || dimension >= len(e.DimensionWorlds) {
		return nil
	}
	if e.vaultStateTicks == nil {
		e.vaultStateTicks = make(map[VaultKey]struct{})
	}
	for key := range e.vaultStateTicks {
		if key.Dimension == dimension && key.Position.ToChunkPos() == chunk.Pos {
			delete(e.vaultStateTicks, key)
		}
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return fmt.Errorf("read vault block entities for chunk %v: %w", chunk.Pos, err)
	}
	for index, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if id == nil || id.Value != vaultBlockEntityID {
			continue
		}
		x, xOK := entity.Get("x").(*nbt.IntTag)
		y, yOK := entity.Get("y").(*nbt.IntTag)
		z, zOK := entity.Get("z").(*nbt.IntTag)
		if !xOK || x == nil || !yOK || y == nil || !zOK || z == nil {
			return fmt.Errorf("invalid vault position in block entity %d at chunk %v", index, chunk.Pos)
		}
		pos := world.BlockPos{X: x.Value, Y: y.Value, Z: z.Value}
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.ToChunkPos() != chunk.Pos {
			return fmt.Errorf("vault block entity %d is outside chunk %v", index, chunk.Pos)
		}
		if !inventory.IsVaultBlock(chunk.GetBlock(pos.X, pos.Y, pos.Z)) {
			continue
		}
		queue, err := vaultEjectQueue(entity)
		if err != nil {
			return fmt.Errorf("invalid vault ejection queue at %v: %w", pos, err)
		}
		_, _, state, ok := inventory.VaultStateProperties(chunk.GetBlock(pos.X, pos.Y, pos.Z))
		if !ok {
			continue
		}
		if state == inventory.VaultStateUnlocking || state == inventory.VaultStateEjecting || len(queue) > 0 {
			e.vaultStateTicks[VaultKey{Dimension: dimension, Position: pos}] = struct{}{}
		}
	}
	return nil
}

func setVaultRewardedPlayers(entity *nbt.CompoundTag, claimed map[[16]byte]struct{}) {
	list := &nbt.ListTag{ElementType: nbt.TagIntArray, Elements: make([]nbt.Tag, 0, len(claimed))}
	for uuid := range claimed {
		list.Elements = append(list.Elements, uuidNBT(uuid))
	}
	entity.Put("rewarded_players", list)
}

func (e *Engine) chooseVaultRewardLocked(entries []vaultRewardEntry) (inventory.ItemStack, bool) {
	var total uint64
	for _, entry := range entries {
		total += entry.weight
	}
	if total == 0 {
		return inventory.ItemStack{}, false
	}
	roll := e.nextRandomTickValueLocked() % total
	for _, entry := range entries {
		if roll < entry.weight {
			itemID, ok := inventory.ItemIDByRegistryName(entry.name)
			if !ok {
				return inventory.ItemStack{}, false
			}
			count := entry.min
			if entry.max > entry.min {
				count += int(e.nextRandomTickValueLocked() % uint64(entry.max-entry.min+1))
			}
			stack := inventory.ItemStack{ItemID: itemID, Count: count}
			if entry.damageMax > entry.damageMin {
				stack.Damage = entry.damageMin + int(e.nextRandomTickValueLocked()%uint64(entry.damageMax-entry.damageMin+1))
			} else if entry.damageMin > 0 {
				stack.Damage = entry.damageMin
			}
			if entry.potion != "" {
				components := nbt.NewCompound()
				contents := nbt.NewCompound()
				contents.Put("potion", &nbt.StringTag{Value: entry.potion})
				components.Put("minecraft:potion_contents", contents)
				stack.Components = components
			}
			if entry.bookEnchant != "" || len(entry.bookOptions) > 0 {
				if itemID != inventory.ItemEnchantedBook {
					return inventory.ItemStack{}, false
				}
				enchantment := entry.bookEnchant
				level := entry.bookLevel
				if len(entry.bookOptions) > 0 {
					enchantment = entry.bookOptions[e.nextRandomTickValueLocked()%uint64(len(entry.bookOptions))]
					maxLevel := vaultBookEnchantMaxLevel[enchantment]
					level = 1 + int(e.nextRandomTickValueLocked()%uint64(maxLevel))
				}
				maxLevel := vaultBookEnchantMaxLevel[enchantment]
				if level < 1 || int32(level) > maxLevel {
					return inventory.ItemStack{}, false
				}
				components := nbt.NewCompound()
				levels := nbt.NewCompound()
				levels.Put(enchantment, &nbt.IntTag{Value: int32(level)})
				stored := nbt.NewCompound()
				stored.Put("levels", levels)
				components.Put("minecraft:stored_enchantments", stored)
				stack.Components = components
			}
			if entry.enchantMax > 0 {
				level := entry.enchantMin + int(e.nextRandomTickValueLocked()%uint64(entry.enchantMax-entry.enchantMin+1))
				enchantments := generateLootEnchantments(itemID, level, e.nextRandomTickValueLocked)
				if len(enchantments) > 0 {
					components := nbt.NewCompound()
					levels := nbt.NewCompound()
					for name, enchantmentLevel := range enchantments {
						levels.Put(name, &nbt.IntTag{Value: enchantmentLevel})
					}
					value := nbt.NewCompound()
					value.Put("levels", levels)
					components.Put("minecraft:enchantments", value)
					stack.Components = components
				}
			}
			if entry.amplifierMax > entry.amplifierMin {
				components := nbt.NewCompound()
				components.Put("minecraft:ominous_bottle_amplifier", &nbt.IntTag{Value: int32(entry.amplifierMin + int(e.nextRandomTickValueLocked()%uint64(entry.amplifierMax-entry.amplifierMin+1)))})
				stack.Components = components
			}
			return stack, true
		}
		roll -= entry.weight
	}
	return inventory.ItemStack{}, false
}

func (e *Engine) vaultRewardsLocked(ominous bool) []inventory.ItemStack {
	// Rare enchanted entries and component-bearing rewards are omitted until
	// their exact item components can be represented and rendered. Retry an
	// all-unsupported roll so an incomplete component implementation never
	// consumes a key while producing an empty reward queue.
	for attempt := 0; attempt < 32; attempt++ {
		if rewards := e.rollVaultRewardsAttemptLocked(ominous); len(rewards) > 0 {
			return rewards
		}
	}
	return nil
}

func (e *Engine) rollVaultRewardsAttemptLocked(ominous bool) []inventory.ItemStack {
	common := vaultCommonRewardEntries[:]
	rare := vaultRareRewardEntries[:]
	unique := vaultUniqueRewardEntries[:]
	uniqueChance := uint64(1)
	if ominous {
		common = vaultOminousCommonRewardEntries[:]
		rare = vaultOminousRareRewardEntries[:]
		unique = vaultOminousUniqueRewardEntries[:]
		uniqueChance = 3
	}
	rewards := make([]inventory.ItemStack, 0, 5)
	baseTable := common
	if e.nextRandomTickValueLocked()%10 < 8 {
		baseTable = rare
	}
	if reward, ok := e.chooseVaultRewardLocked(baseTable); ok {
		rewards = append(rewards, reward)
	}
	count := 1 + int(e.nextRandomTickValueLocked()%3)
	for i := 0; i < count; i++ {
		if reward, ok := e.chooseVaultRewardLocked(common); ok {
			rewards = append(rewards, reward)
		}
	}
	roll := e.nextRandomTickValueLocked() % 4
	if roll < uniqueChance {
		if reward, ok := e.chooseVaultRewardLocked(unique); ok {
			rewards = append(rewards, reward)
		}
	}
	return rewards
}

// tickVaultsLocked advances persisted vault states and emits one queued stack
// at a time. All data lives in the chunk block entity so unloading a chunk or
// restarting the world preserves both the phase deadline and remaining loot.
func (e *Engine) tickVaultsLocked() {
	if e.CurrentDimension < 0 || e.CurrentDimension >= len(e.DimensionWorlds) {
		return
	}
	chunks := e.DimensionWorlds[e.CurrentDimension]
	for key := range e.vaultStateTicks {
		if key.Dimension != e.CurrentDimension {
			continue
		}
		chunk := chunks[key.Position.ToChunkPos()]
		if chunk == nil {
			delete(e.vaultStateTicks, key)
			continue
		}
		entities, err := chunk.BlockEntities()
		if err != nil {
			continue
		}
		index, err := findVaultBlockEntity(entities, key.Position)
		if err != nil || index < 0 {
			delete(e.vaultStateTicks, key)
			continue
		}
		entity := entities[index]
		stateID := chunk.GetBlock(key.Position.X, key.Position.Y, key.Position.Z)
		facing, ominous, state, ok := inventory.VaultStateProperties(stateID)
		if !ok {
			delete(e.vaultStateTicks, key)
			continue
		}
		resumeAt, hasDeadline := vaultStateResumeTick(entity)
		if !hasDeadline || e.TickCount < resumeAt {
			continue
		}
		changed := false
		switch state {
		case inventory.VaultStateUnlocking:
			e.setBlockLocked(key.Position.X, key.Position.Y, key.Position.Z, inventory.VaultBlockState(facing, ominous, inventory.VaultStateEjecting))
			setVaultStateResumeTick(entity, e.TickCount+1)
			changed = true
		case inventory.VaultStateEjecting:
			queued, queueErr := vaultEjectQueue(entity)
			if queueErr != nil {
				continue
			}
			if len(queued) > 0 {
				spawnOffset := vaultFacingOffset(facing)
				spawn := Vec3{X: float64(key.Position.X+spawnOffset.X) + .5, Y: float64(key.Position.Y+spawnOffset.Y) + .5, Z: float64(key.Position.Z+spawnOffset.Z) + .5}
				velocity := Vec3{X: float64(spawnOffset.X) * .2, Y: .15, Z: float64(spawnOffset.Z) * .2}
				reward := queued[0]
				if !validItemDropInput(reward.ItemID, reward.Count, spawn, velocity, .2) || e.spawnItemDropStackLocked(reward, spawn, velocity, .2) == nil {
					continue
				}
				queued = queued[1:]
				if len(queued) == 0 {
					delete(entity.Value, "items_to_eject")
				} else if setVaultEjectQueue(entity, queued) != nil {
					continue
				}
				setVaultStateResumeTick(entity, e.TickCount+20)
				changed = true
			} else {
				e.setBlockLocked(key.Position.X, key.Position.Y, key.Position.Z, inventory.VaultBlockState(facing, ominous, inventory.VaultStateInactive))
				setVaultStateResumeTick(entity, 0)
				changed = true
				delete(e.vaultStateTicks, key)
			}
		}
		if changed {
			_ = chunk.SetBlockEntities(entities)
		}
	}
}

func vaultFacingOffset(facing inventory.VaultFacing) world.BlockPos {
	switch facing {
	case inventory.VaultFacingNorth:
		return world.BlockPos{Z: -1}
	case inventory.VaultFacingEast:
		return world.BlockPos{X: 1}
	case inventory.VaultFacingSouth:
		return world.BlockPos{Z: 1}
	case inventory.VaultFacingWest:
		return world.BlockPos{X: -1}
	default:
		return world.BlockPos{}
	}
}

// UseVault tries to unlock a trial-chamber Vault with the player's selected
// matching key. It returns false without mutation for an invalid player, key,
// block or a player already recorded in the vault's rewarded_players list.
func (e *Engine) UseVault(playerID int32, pos world.BlockPos) (handled bool, err error) {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return false, nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.CurrentDimension < 0 || e.CurrentDimension >= len(e.DimensionWorlds) {
		return false, nil
	}
	state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	facing, ominous, _, ok := inventory.VaultStateProperties(state)
	if !ok {
		return false, nil
	}
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil || !player.IsAlive || player.GameMode == 3 {
		return false, nil
	}
	key, keyOK := inventory.ItemIDByRegistryName("minecraft:trial_key")
	if ominous {
		key, keyOK = inventory.ItemIDByRegistryName("minecraft:ominous_trial_key")
	}
	selectedSlot := player.Inventory.SelectedHotbar
	selected := player.Inventory.GetSelectedItem()
	if !keyOK || selectedSlot < 0 || selectedSlot >= len(player.Inventory.Slots) || selected.ItemID != key || selected.Count <= 0 {
		return false, nil
	}
	chunk := e.DimensionWorlds[e.CurrentDimension][pos.ToChunkPos()]
	if chunk == nil {
		return false, nil
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return false, fmt.Errorf("read vault block entities at %v: %w", pos, err)
	}
	index, err := findVaultBlockEntity(entities, pos)
	if err != nil {
		return false, err
	}
	entity := newVaultBlockEntity(pos)
	if index >= 0 {
		entity = entities[index]
	}
	claimed, err := vaultRewardedPlayers(entity)
	if err != nil {
		return false, fmt.Errorf("read vault claim state at %v: %w", pos, err)
	}
	if _, alreadyClaimed := claimed[player.UUID]; alreadyClaimed {
		return false, nil
	}
	if _, _, currentVaultState, stateOK := inventory.VaultStateProperties(state); !stateOK || currentVaultState != inventory.VaultStateInactive && currentVaultState != inventory.VaultStateActive {
		return false, nil
	}
	if queued, queueErr := vaultEjectQueue(entity); queueErr != nil {
		return false, fmt.Errorf("read vault ejection queue at %v: %w", pos, queueErr)
	} else if len(queued) > 0 {
		return false, fmt.Errorf("vault at %v already has a pending ejection queue", pos)
	}
	rewards := e.vaultRewardsLocked(ominous)
	if len(rewards) == 0 {
		return false, fmt.Errorf("vault at %v could not generate a supported reward", pos)
	}
	spawnOffset := vaultFacingOffset(facing)
	spawn := Vec3{X: float64(pos.X+spawnOffset.X) + .5, Y: float64(pos.Y+spawnOffset.Y) + .5, Z: float64(pos.Z+spawnOffset.Z) + .5}
	velocity := Vec3{X: float64(spawnOffset.X) * .2, Y: .15, Z: float64(spawnOffset.Z) * .2}
	for _, reward := range rewards {
		if reward.ItemID <= inventory.ItemAir || reward.Count <= 0 || reward.Count > inventory.GetMaxStackSize(reward.ItemID) || !validItemDropInput(reward.ItemID, reward.Count, spawn, velocity, .2) {
			return false, fmt.Errorf("invalid generated vault reward stack %+v", reward)
		}
	}
	claimed[player.UUID] = struct{}{}
	setVaultRewardedPlayers(entity, claimed)
	if err := setVaultEjectQueue(entity, rewards); err != nil {
		return false, fmt.Errorf("build vault ejection queue at %v: %w", pos, err)
	}
	setVaultStateResumeTick(entity, e.TickCount+14)
	updatedInventory := *player.Inventory
	if player.GameMode != 1 {
		if err := updatedInventory.RemoveItem(selectedSlot, 1); err != nil {
			return false, fmt.Errorf("consume vault key at %v: %w", pos, err)
		}
	}
	updatedEntities := append([]*nbt.CompoundTag(nil), entities...)
	if index >= 0 {
		updatedEntities[index] = entity
	} else {
		updatedEntities = append(updatedEntities, entity)
	}
	if err := chunk.SetBlockEntities(updatedEntities); err != nil {
		return false, fmt.Errorf("save vault reward queue at %v: %w", pos, err)
	}
	*player.Inventory = updatedInventory
	e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.VaultBlockState(facing, ominous, inventory.VaultStateUnlocking))
	if e.vaultStateTicks == nil {
		e.vaultStateTicks = make(map[VaultKey]struct{})
	}
	e.vaultStateTicks[VaultKey{Dimension: e.CurrentDimension, Position: pos}] = struct{}{}
	return true, nil
}
