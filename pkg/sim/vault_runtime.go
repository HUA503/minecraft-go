package sim

import (
	"encoding/binary"
	"fmt"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

const vaultBlockEntityID = "minecraft:vault"

type vaultRewardEntry struct {
	name   string
	weight uint64
	min    int
	max    int
}

// The supported common entries are from the vanilla Trial Chamber reward
// table. Entries needing item components (poison tipped arrows and amplified
// ominous bottles) are left out until the local item-component model can keep
// their exact data.
var supportedVaultCommonRewards = [...]vaultRewardEntry{
	{"minecraft:arrow", 4, 2, 8},
	{"minecraft:emerald", 4, 2, 4},
	{"minecraft:wind_charge", 3, 1, 3},
	{"minecraft:iron_ingot", 3, 1, 4},
	{"minecraft:honey_bottle", 3, 1, 2},
	{"minecraft:diamond", 1, 1, 2},
}

var supportedVaultUniqueRewards = [...]vaultRewardEntry{
	{"minecraft:golden_apple", 4, 1, 1},
	{"minecraft:bolt_armor_trim_smithing_template", 3, 1, 1},
	{"minecraft:guster_banner_pattern", 2, 1, 1},
	{"minecraft:music_disc_precipice", 2, 1, 1},
	{"minecraft:trident", 1, 1, 1},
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

func validateVaultEjectQueue(entity *nbt.CompoundTag) error {
	raw := entity.Get("items_to_eject")
	if raw == nil {
		return nil
	}
	list, ok := raw.(*nbt.ListTag)
	if !ok || list.ElementType != nbt.TagCompound {
		return fmt.Errorf("invalid vault items_to_eject list")
	}
	if len(list.Elements) != 0 {
		return fmt.Errorf("vault has %d pending ejection items", len(list.Elements))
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

func (e *Engine) chooseVaultRewardLocked(unique bool) (inventory.ItemStack, bool) {
	entries := supportedVaultCommonRewards[:]
	if unique {
		entries = supportedVaultUniqueRewards[:]
	}
	var total uint64
	for _, entry := range entries {
		if _, ok := inventory.ItemIDByRegistryName(entry.name); ok {
			total += entry.weight
		}
	}
	if total == 0 {
		return inventory.ItemStack{}, false
	}
	roll := e.nextRandomTickValueLocked() % total
	for _, entry := range entries {
		itemID, ok := inventory.ItemIDByRegistryName(entry.name)
		if !ok {
			continue
		}
		if roll < entry.weight {
			count := entry.min
			if entry.max > entry.min {
				count += int(e.nextRandomTickValueLocked() % uint64(entry.max-entry.min+1))
			}
			return inventory.ItemStack{ItemID: itemID, Count: count}, true
		}
		roll -= entry.weight
	}
	return inventory.ItemStack{}, false
}

func (e *Engine) vaultRewardsLocked(ominous bool) []inventory.ItemStack {
	// The local runtime currently models the common pool and unique reward
	// chance. Rare enchanted entries and ominous-specific tables are omitted
	// until their data components can be represented without losing NBT.
	count := 1 + int(e.nextRandomTickValueLocked()%3)
	rewards := make([]inventory.ItemStack, 0, count+1)
	for i := 0; i < count; i++ {
		if reward, ok := e.chooseVaultRewardLocked(false); ok {
			rewards = append(rewards, reward)
		}
	}
	roll := e.nextRandomTickValueLocked() % 4
	if !ominous && roll == 0 || ominous && roll < 3 {
		if reward, ok := e.chooseVaultRewardLocked(true); ok {
			rewards = append(rewards, reward)
		}
	}
	return rewards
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
	if err := validateVaultEjectQueue(entity); err != nil {
		return false, fmt.Errorf("read vault ejection queue at %v: %w", pos, err)
	}
	rewards := e.vaultRewardsLocked(ominous)
	if len(rewards) == 0 {
		return false, fmt.Errorf("vault at %v has no supported rewards", pos)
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
	queued := &nbt.ListTag{ElementType: nbt.TagCompound, Elements: make([]nbt.Tag, 0, len(rewards))}
	for _, reward := range rewards {
		name, ok := inventory.ItemRegistryName(reward.ItemID)
		if !ok {
			return false, fmt.Errorf("vault reward item %d has no registry name", reward.ItemID)
		}
		item := nbt.NewCompound()
		item.Put("id", &nbt.StringTag{Value: name})
		item.Put("count", &nbt.IntTag{Value: int32(reward.Count)})
		queued.Elements = append(queued.Elements, item)
	}
	entity.Put("items_to_eject", queued)
	updatedEntities := append([]*nbt.CompoundTag(nil), entities...)
	if index >= 0 {
		updatedEntities[index] = entity
	} else {
		updatedEntities = append(updatedEntities, entity)
	}
	if err := chunk.SetBlockEntities(updatedEntities); err != nil {
		return false, fmt.Errorf("save vault reward queue at %v: %w", pos, err)
	}
	if player.GameMode != 1 {
		if err := player.Inventory.RemoveItem(selectedSlot, 1); err != nil {
			return false, fmt.Errorf("consume vault key at %v: %w", pos, err)
		}
	}
	e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.VaultBlockState(facing, ominous, inventory.VaultStateEjecting))
	for _, reward := range rewards {
		if e.spawnItemDropStackLocked(reward, spawn, velocity, .2) == nil {
			return false, fmt.Errorf("failed to eject vault reward at %v", pos)
		}
	}
	delete(entity.Value, "items_to_eject")
	if err := chunk.SetBlockEntities(updatedEntities); err != nil {
		return false, fmt.Errorf("clear completed vault reward queue at %v: %w", pos, err)
	}
	return true, nil
}
