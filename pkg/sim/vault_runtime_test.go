package sim

import (
	"reflect"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func setupVaultUseTest(t *testing.T, ominous bool) (*Engine, *world.Chunk, *PlayerEntity, world.BlockPos) {
	t.Helper()
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	state := inventory.VaultBlockState(inventory.VaultFacingEast, ominous, inventory.VaultStateInactive)
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
		t.Fatal("failed to place vault")
	}
	var uuid [16]byte
	for i := range uuid {
		uuid[i] = byte(i + 1)
	}
	player := engine.AddPlayer("vault-test", uuid, Vec3{X: 8.5, Y: 64.5, Z: 8.5})
	return engine, chunk, player, pos
}

func TestUseVaultConsumesMatchingKeyAndRecordsPlayerOnce(t *testing.T) {
	engine, chunk, player, pos := setupVaultUseTest(t, false)
	key, ok := inventory.ItemIDByRegistryName("minecraft:trial_key")
	if !ok {
		t.Fatal("trial key is not in the item registry")
	}
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: key, Count: 2}

	if handled, err := engine.UseVault(player.ID, pos); !handled || err != nil {
		t.Fatalf("UseVault handled=%t err=%v, want successful use", handled, err)
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: key, Count: 1}) {
		t.Fatalf("key after use = %+v, want one remaining key", got)
	}
	if len(engine.GetItemDrops()) != 0 {
		t.Fatal("vault ejected items before the unlocking delay elapsed")
	}
	if _, _, state, ok := inventory.VaultStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z)); !ok || state != inventory.VaultStateUnlocking {
		t.Fatalf("vault state after use = %d, valid=%t; want unlocking", state, ok)
	}

	entities, err := chunk.BlockEntities()
	if err != nil {
		t.Fatal(err)
	}
	index, err := findVaultBlockEntity(entities, pos)
	if err != nil || index < 0 {
		t.Fatalf("vault entity missing after claim: index=%d err=%v", index, err)
	}
	claimed, err := vaultRewardedPlayers(entities[index])
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := claimed[player.UUID]; !ok || len(claimed) != 1 {
		t.Fatalf("saved rewarded player set = %v, want only player UUID", claimed)
	}
	queued, err := vaultEjectQueue(entities[index])
	if err != nil || len(queued) == 0 {
		t.Fatalf("saved reward queue=%v err=%v; want pending reward stacks", queued, err)
	}
	if resumeAt, ok := vaultStateResumeTick(entities[index]); !ok || resumeAt != 14 {
		t.Fatalf("saved unlock deadline=%d valid=%t; want tick 14", resumeAt, ok)
	}

	dropsBefore := len(engine.GetItemDrops())
	if handled, err := engine.UseVault(player.ID, pos); handled || err != nil {
		t.Fatalf("repeat claim handled=%t err=%v, want rejected without error", handled, err)
	}
	if len(engine.GetItemDrops()) != dropsBefore || player.Inventory.Slots[0].Count != 1 {
		t.Fatal("repeat claim duplicated rewards or consumed another key")
	}
	var otherUUID [16]byte
	otherUUID[15] = 1
	other := engine.AddPlayer("other-player", otherUUID, player.Position)
	other.Inventory.Slots[0] = inventory.ItemStack{ItemID: key, Count: 1}
	if handled, err := engine.UseVault(other.ID, pos); handled || err != nil {
		t.Fatalf("second player used vault during unlocking: handled=%t err=%v", handled, err)
	}
	if other.Inventory.Slots[0].Count != 1 {
		t.Fatal("vault consumed a second player's key while already unlocking")
	}
	engine.RemovePlayer(other.ID)
	engine.RemovePlayer(player.ID)
	rejoined := engine.AddPlayer("vault-test", player.UUID, player.Position)
	rejoined.Inventory.Slots[0] = inventory.ItemStack{ItemID: key, Count: 1}
	if handled, err := engine.UseVault(rejoined.ID, pos); handled || err != nil {
		t.Fatalf("rejoined same UUID claim handled=%t err=%v, want rejected", handled, err)
	}
	engine.RemovePlayer(rejoined.ID)

	for i := 0; i < 13; i++ {
		engine.Tick()
	}
	if _, _, state, ok := inventory.VaultStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z)); !ok || state != inventory.VaultStateUnlocking || len(engine.GetItemDrops()) != 0 {
		t.Fatalf("vault before tick 14: state=%d valid=%t drops=%d", state, ok, len(engine.GetItemDrops()))
	}
	engine.Tick()
	if _, _, state, ok := inventory.VaultStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z)); !ok || state != inventory.VaultStateEjecting || len(engine.GetItemDrops()) != 0 {
		t.Fatalf("vault at tick 14: state=%d valid=%t drops=%d", state, ok, len(engine.GetItemDrops()))
	}
	engine.Tick()
	if drops := len(engine.GetItemDrops()); drops != 1 {
		t.Fatalf("vault at tick 15 ejected %d stacks, want exactly one", drops)
	}
	for ejected := 1; ejected < len(queued); ejected++ {
		for tick := 0; tick < 19; tick++ {
			engine.Tick()
		}
		if drops := len(engine.GetItemDrops()); drops != ejected {
			t.Fatalf("vault ejected early: after %d stacks expected %d, got %d", ejected, ejected, drops)
		}
		engine.Tick()
		if drops := len(engine.GetItemDrops()); drops != ejected+1 {
			t.Fatalf("vault at scheduled ejection %d produced %d stacks, want %d", ejected+1, drops, ejected+1)
		}
	}
	for tick := 0; tick < 19; tick++ {
		engine.Tick()
	}
	if _, _, state, ok := inventory.VaultStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z)); !ok || state != inventory.VaultStateEjecting {
		t.Fatalf("vault reset before final cooldown: state=%d valid=%t", state, ok)
	}
	engine.Tick()
	if _, _, state, ok := inventory.VaultStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z)); !ok || state != inventory.VaultStateInactive {
		t.Fatalf("vault after final cooldown: state=%d valid=%t; want inactive", state, ok)
	}
}

func TestVaultEjectionQueueResumesAfterChunkReload(t *testing.T) {
	engine, chunk, player, pos := setupVaultUseTest(t, false)
	key, _ := inventory.ItemIDByRegistryName("minecraft:trial_key")
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: key, Count: 1}
	if handled, err := engine.UseVault(player.ID, pos); !handled || err != nil {
		t.Fatalf("UseVault handled=%t err=%v", handled, err)
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		t.Fatal(err)
	}
	index, err := findVaultBlockEntity(entities, pos)
	if err != nil || index < 0 {
		t.Fatalf("vault entity before simulated restart: index=%d err=%v", index, err)
	}
	queued, err := vaultEjectQueue(entities[index])
	if err != nil || len(queued) == 0 {
		t.Fatalf("saved queue before restart=%v err=%v", queued, err)
	}

	loadedChunk := world.NewChunk(chunk.Pos)
	loadedChunk.SetBlock(pos.X, pos.Y, pos.Z, engine.GetBlock(pos.X, pos.Y, pos.Z))
	if err := loadedChunk.SetBlockEntities(entities); err != nil {
		t.Fatal(err)
	}
	restarted := NewEngine()
	restarted.LoadGeneratedChunk(loadedChunk.Pos, loadedChunk)
	restarted.TickCount = 13
	restarted.Tick()
	if _, _, state, ok := inventory.VaultStateProperties(restarted.GetBlock(pos.X, pos.Y, pos.Z)); !ok || state != inventory.VaultStateEjecting || len(restarted.GetItemDrops()) != 0 {
		t.Fatalf("reloaded vault at unlock deadline: state=%d valid=%t drops=%d", state, ok, len(restarted.GetItemDrops()))
	}
	restarted.Tick()
	if drops := len(restarted.GetItemDrops()); drops != 1 {
		t.Fatalf("reloaded vault at first ejection tick produced %d drops, want one", drops)
	}
	reloadedEntities, err := loadedChunk.BlockEntities()
	if err != nil {
		t.Fatal(err)
	}
	reloadedIndex, err := findVaultBlockEntity(reloadedEntities, pos)
	if err != nil || reloadedIndex < 0 {
		t.Fatalf("vault entity after resumed ejection: index=%d err=%v", reloadedIndex, err)
	}
	remaining, err := vaultEjectQueue(reloadedEntities[reloadedIndex])
	if err != nil || len(remaining) != len(queued)-1 {
		t.Fatalf("queue after resumed ejection=%v err=%v; want %d stacks", remaining, err, len(queued)-1)
	}
}

func TestUseVaultRejectsWrongKeyWithoutMutation(t *testing.T) {
	engine, _, player, pos := setupVaultUseTest(t, true)
	trialKey, _ := inventory.ItemIDByRegistryName("minecraft:trial_key")
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: trialKey, Count: 3}

	if handled, err := engine.UseVault(player.ID, pos); handled || err != nil {
		t.Fatalf("normal key on ominous vault handled=%t err=%v, want rejected", handled, err)
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: trialKey, Count: 3}) || len(engine.GetItemDrops()) != 0 {
		t.Fatalf("wrong key changed player or world: stack=%+v drops=%d", got, len(engine.GetItemDrops()))
	}

	omKey, ok := inventory.ItemIDByRegistryName("minecraft:ominous_trial_key")
	if !ok {
		t.Fatal("ominous trial key is not in the item registry")
	}
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: omKey, Count: 1}
	if handled, err := engine.UseVault(player.ID, pos); !handled || err != nil {
		t.Fatalf("ominous key on ominous vault handled=%t err=%v, want success", handled, err)
	}
}

func TestUseVaultRejectsMalformedClaimStateWithoutConsumingKey(t *testing.T) {
	engine, chunk, player, pos := setupVaultUseTest(t, false)
	key, _ := inventory.ItemIDByRegistryName("minecraft:trial_key")
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: key, Count: 1}
	entity := newVaultBlockEntity(pos)
	entity.Put("rewarded_players", &nbt.StringTag{Value: "malformed"})
	if err := chunk.SetBlockEntities([]*nbt.CompoundTag{entity}); err != nil {
		t.Fatal(err)
	}
	if handled, err := engine.UseVault(player.ID, pos); handled || err == nil {
		t.Fatalf("malformed claim state handled=%t err=%v, want a safe error", handled, err)
	}
	if player.Inventory.Slots[0].Count != 1 || len(engine.GetItemDrops()) != 0 {
		t.Fatal("malformed claim state consumed a key or created drops")
	}
}

func TestUseVaultFailsClosedWhenEjectionQueueIsPending(t *testing.T) {
	engine, chunk, player, pos := setupVaultUseTest(t, false)
	key, _ := inventory.ItemIDByRegistryName("minecraft:trial_key")
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: key, Count: 1}
	entity := newVaultBlockEntity(pos)
	entity.Put("items_to_eject", &nbt.ListTag{ElementType: nbt.TagCompound, Elements: []nbt.Tag{nbt.NewCompound()}})
	if err := chunk.SetBlockEntities([]*nbt.CompoundTag{entity}); err != nil {
		t.Fatal(err)
	}
	if handled, err := engine.UseVault(player.ID, pos); handled || err == nil {
		t.Fatalf("vault with pending ejection handled=%t err=%v, want fail-closed error", handled, err)
	}
	if player.Inventory.Slots[0].Count != 1 || len(engine.GetItemDrops()) != 0 {
		t.Fatal("pending ejection queue caused key consumption or duplicate rewards")
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		t.Fatal(err)
	}
	index, err := findVaultBlockEntity(entities, pos)
	if err != nil || index < 0 || len(entities[index].Get("items_to_eject").(*nbt.ListTag).Elements) != 1 {
		t.Fatalf("pending ejection queue was mutated: index=%d err=%v", index, err)
	}
}

func TestVaultUUIDNBTRoundTrip(t *testing.T) {
	want := [16]byte{0x80, 1, 2, 3, 0xff, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 0xfe}
	got, ok := uuidFromNBT(uuidNBT(want))
	if !ok || got != want {
		t.Fatalf("uuid round trip = %x, valid=%t; want %x", got, ok, want)
	}
}

func TestVaultOminousRewardTablesUseTheirOwnSupportedEntries(t *testing.T) {
	wantCommon := []vaultRewardEntry{
		{name: "minecraft:emerald", weight: 5, min: 4, max: 10},
		{name: "minecraft:wind_charge", weight: 4, min: 8, max: 12},
		{name: "minecraft:tipped_arrow", weight: 3, min: 4, max: 12, potion: "minecraft:strong_slowness"},
		{name: "minecraft:ominous_bottle", weight: 1, min: 1, max: 1, amplifierMin: 2, amplifierMax: 4},
		{name: "minecraft:diamond", weight: 2, min: 2, max: 3},
	}
	wantUnique := []vaultRewardEntry{
		{name: "minecraft:enchanted_golden_apple", weight: 3, min: 1, max: 1},
		{name: "minecraft:flow_armor_trim_smithing_template", weight: 3, min: 1, max: 1},
		{name: "minecraft:flow_banner_pattern", weight: 2, min: 1, max: 1},
		{name: "minecraft:music_disc_creator", weight: 1, min: 1, max: 1},
		{name: "minecraft:heavy_core", weight: 1, min: 1, max: 1},
	}
	wantRare := []vaultRewardEntry{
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
	if !reflect.DeepEqual(vaultOminousCommonRewardEntries[:], wantCommon) {
		t.Fatalf("ominous common entries = %+v, want %+v", vaultOminousCommonRewardEntries, wantCommon)
	}
	if !reflect.DeepEqual(vaultOminousRareRewardEntries[:], wantRare) {
		t.Fatalf("ominous rare entries = %+v, want %+v", vaultOminousRareRewardEntries, wantRare)
	}
	if !reflect.DeepEqual(vaultOminousUniqueRewardEntries[:], wantUnique) {
		t.Fatalf("ominous unique entries = %+v, want %+v", vaultOminousUniqueRewardEntries, wantUnique)
	}
	if total := rewardTableWeight(vaultOminousCommonRewardEntries[:]); total != 15 {
		t.Fatalf("ominous common table weight = %d, want 15", total)
	}
	if total := rewardTableWeight(vaultOminousRareRewardEntries[:]); total != 29 {
		t.Fatalf("ominous rare table weight = %d, want 29", total)
	}
	if total := rewardTableWeight(vaultCommonRewardEntries[:]); total != 25 {
		t.Fatalf("common table weight = %d, want 25", total)
	}
	if total := rewardTableWeight(vaultRareRewardEntries[:]); total != 23 {
		t.Fatalf("rare table weight = %d, want 23", total)
	}
	for _, entry := range append(append([]vaultRewardEntry{}, wantCommon...), wantUnique...) {
		if _, ok := inventory.ItemIDByRegistryName(entry.name); !ok {
			t.Errorf("supported ominous reward %q is not in the local item registry", entry.name)
		}
	}
}

func TestVaultOminousBottleRewardPreservesAmplifier(t *testing.T) {
	itemID, ok := inventory.ItemIDByRegistryName("minecraft:ominous_bottle")
	if !ok || itemID != inventory.ItemOminousBottle {
		t.Fatalf("ominous bottle registry ID = %d, ok=%t", itemID, ok)
	}
	engine := NewEngine()
	for _, entry := range []vaultRewardEntry{vaultCommonRewardEntries[6], vaultOminousCommonRewardEntries[3]} {
		for i := 0; i < 100; i++ {
			stack, ok := engine.chooseVaultRewardLocked([]vaultRewardEntry{entry})
			if !ok || stack.ItemID != itemID || stack.Count != 1 {
				t.Fatalf("ominous bottle reward = %+v ok=%t", stack, ok)
			}
			component, ok := stack.Components.Get("minecraft:ominous_bottle_amplifier").(*nbt.IntTag)
			if !ok || int(component.Value) < entry.amplifierMin || int(component.Value) > entry.amplifierMax {
				t.Fatalf("ominous bottle amplifier = %v, ok=%t, entry=%+v", stack.Components.Get("minecraft:ominous_bottle_amplifier"), ok, entry)
			}
			entity := newVaultBlockEntity(world.BlockPos{X: int32(i), Y: 70, Z: -7})
			if err := setVaultEjectQueue(entity, []inventory.ItemStack{stack}); err != nil {
				t.Fatal(err)
			}
			got, err := vaultEjectQueue(entity)
			if err != nil || len(got) != 1 || !reflect.DeepEqual(got[0], stack) {
				t.Fatalf("ominous bottle queue round trip = %+v err=%v", got, err)
			}
		}
	}
}

func TestVaultExplicitBookPoolsMatchVanillaEnchantLists(t *testing.T) {
	wantGear := []vaultRewardEntry{
		{name: "minecraft:bow", weight: 3, min: 1, max: 1, enchantMin: 5, enchantMax: 15},
		{name: "minecraft:crossbow", weight: 2, min: 1, max: 1, enchantMin: 5, enchantMax: 20},
		{name: "minecraft:iron_axe", weight: 2, min: 1, max: 1, enchantMin: 0, enchantMax: 10},
		{name: "minecraft:iron_chestplate", weight: 2, min: 1, max: 1, enchantMin: 0, enchantMax: 10},
		{name: "minecraft:diamond_chestplate", weight: 1, min: 1, max: 1, enchantMin: 5, enchantMax: 15},
		{name: "minecraft:diamond_axe", weight: 1, min: 1, max: 1, enchantMin: 5, enchantMax: 15},
	}
	if got := []vaultRewardEntry{vaultRareRewardEntries[2], vaultRareRewardEntries[3], vaultRareRewardEntries[4], vaultRareRewardEntries[5], vaultRareRewardEntries[9], vaultRareRewardEntries[10]}; !reflect.DeepEqual(got, wantGear) {
		t.Fatalf("normal gear pools = %+v; want %+v", got, wantGear)
	}
	wantNormal := []vaultRewardEntry{
		{name: "minecraft:enchanted_book", weight: 2, min: 1, max: 1, bookOptions: []string{"minecraft:sharpness", "minecraft:bane_of_arthropods", "minecraft:efficiency", "minecraft:fortune", "minecraft:silk_touch", "minecraft:feather_falling"}},
		{name: "minecraft:enchanted_book", weight: 2, min: 1, max: 1, bookOptions: []string{"minecraft:riptide", "minecraft:loyalty", "minecraft:channeling", "minecraft:impaling", "minecraft:mending"}},
	}
	if got := []vaultRewardEntry{vaultRareRewardEntries[7], vaultRareRewardEntries[8]}; !reflect.DeepEqual(got, wantNormal) {
		t.Fatalf("normal book pools = %+v; want %+v", got, wantNormal)
	}
	engine := NewEngine()
	for _, entry := range append(append([]vaultRewardEntry{}, wantNormal...), vaultOminousRareRewardEntries[6:9]...) {
		for tries := 0; tries < 100; tries++ {
			stack, ok := engine.chooseVaultRewardLocked([]vaultRewardEntry{entry})
			if !ok || stack.ItemID != inventory.ItemEnchantedBook || stack.Count != 1 || !validVaultStoredEnchantments(stack.Components.Get("minecraft:stored_enchantments")) {
				t.Fatalf("book reward from %+v = %+v ok=%t", entry, stack, ok)
			}
		}
	}
}

func rewardTableWeight(entries []vaultRewardEntry) uint64 {
	var total uint64
	for _, entry := range entries {
		total += entry.weight
	}
	return total
}

func TestVaultEjectionQueuePreservesTippedArrowPotionComponent(t *testing.T) {
	components := nbt.NewCompound()
	contents := nbt.NewCompound()
	contents.Put("potion", &nbt.StringTag{Value: "minecraft:strong_slowness"})
	components.Put("minecraft:potion_contents", contents)
	want := inventory.ItemStack{ItemID: inventory.ItemTippedArrow, Count: 7, Components: components}
	entity := newVaultBlockEntity(world.BlockPos{X: 4, Y: 70, Z: -2})
	if err := setVaultEjectQueue(entity, []inventory.ItemStack{want}); err != nil {
		t.Fatal(err)
	}
	got, err := vaultEjectQueue(entity)
	if err != nil || len(got) != 1 || !reflect.DeepEqual(got[0], want) {
		t.Fatalf("tipped-arrow queue round trip = %+v err=%v; want %+v", got, err, want)
	}
}

func TestVaultEjectionQueuePreservesShieldDamageComponent(t *testing.T) {
	components := nbt.NewCompound()
	components.Put("minecraft:damage", &nbt.IntTag{Value: 241})
	want := inventory.ItemStack{ItemID: inventory.ItemShield, Count: 1, Damage: 241, Components: components}
	entity := newVaultBlockEntity(world.BlockPos{X: 4, Y: 70, Z: -2})
	if err := setVaultEjectQueue(entity, []inventory.ItemStack{want}); err != nil {
		t.Fatal(err)
	}
	got, err := vaultEjectQueue(entity)
	if err != nil || len(got) != 1 || !reflect.DeepEqual(got[0], want) {
		t.Fatalf("shield queue round trip = %+v err=%v; want %+v", got, err, want)
	}
}

func TestVaultEjectionQueuePreservesEnchantedBookComponent(t *testing.T) {
	components := nbt.NewCompound()
	levels := nbt.NewCompound()
	levels.Put("minecraft:wind_burst", &nbt.IntTag{Value: 1})
	stored := nbt.NewCompound()
	stored.Put("levels", levels)
	components.Put("minecraft:stored_enchantments", stored)
	want := inventory.ItemStack{ItemID: inventory.ItemEnchantedBook, Count: 1, Components: components}
	entity := newVaultBlockEntity(world.BlockPos{X: 4, Y: 70, Z: -2})
	if err := setVaultEjectQueue(entity, []inventory.ItemStack{want}); err != nil {
		t.Fatal(err)
	}
	got, err := vaultEjectQueue(entity)
	if err != nil || len(got) != 1 || !reflect.DeepEqual(got[0], want) {
		t.Fatalf("enchanted-book queue round trip = %+v err=%v; want %+v", got, err, want)
	}
}

func TestVaultRareShieldRewardUsesVanillaDamageRange(t *testing.T) {
	var shield *vaultRewardEntry
	for i := range vaultRareRewardEntries {
		if vaultRareRewardEntries[i].name == "minecraft:shield" {
			shield = &vaultRareRewardEntries[i]
			break
		}
	}
	if shield == nil || shield.weight != 3 || shield.damageMin != 168 || shield.damageMax != 336 {
		t.Fatalf("rare shield entry = %+v; want weight 3 and damage range 168..336", shield)
	}
	engine := NewEngine()
	for tries := 0; tries < 10000; tries++ {
		stack, ok := engine.chooseVaultRewardLocked([]vaultRewardEntry{*shield})
		if !ok || stack.ItemID != inventory.ItemShield || stack.Count != 1 || stack.Damage < 168 || stack.Damage > 336 {
			t.Fatalf("shield reward = %+v ok=%t; expected damage 168..336", stack, ok)
		}
	}
}

func TestVaultRewardEntriesResolveToSupportedItems(t *testing.T) {
	engine := NewEngine()
	groups := [][]vaultRewardEntry{
		vaultCommonRewardEntries[:], vaultRareRewardEntries[:], vaultUniqueRewardEntries[:],
		vaultOminousCommonRewardEntries[:], vaultOminousRareRewardEntries[:], vaultOminousUniqueRewardEntries[:],
	}
	for _, entries := range groups {
		for _, entry := range entries {
			if entry.name == "" {
				t.Fatal("reward table still contains an unresolved item")
			}
			if _, ok := inventory.ItemIDByRegistryName(entry.name); !ok {
				t.Errorf("reward item %q is not registered", entry.name)
				continue
			}
			stack, ok := engine.chooseVaultRewardLocked([]vaultRewardEntry{entry})
			if !ok || stack.Count < entry.min || stack.Count > entry.max {
				t.Errorf("reward %+v produced stack %+v, ok=%t", entry, stack, ok)
			}
		}
	}
}
func TestVaultBlockEntitySnapshotAppliesToLoadedVault(t *testing.T) {
	source, _, player, pos := setupVaultUseTest(t, false)
	key, ok := inventory.ItemIDByRegistryName("minecraft:trial_key")
	if !ok {
		t.Fatal("trial key is not registered")
	}
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: key, Count: 1}
	if handled, err := source.UseVault(player.ID, pos); !handled || err != nil {
		t.Fatalf("UseVault handled=%t err=%v", handled, err)
	}
	snapshot, ok := source.VaultBlockEntitySnapshot(pos)
	if !ok || snapshot == nil {
		t.Fatal("vault snapshot unavailable after use")
	}
	target := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	target.LoadGeneratedChunk(chunk.Pos, chunk)
	state := inventory.VaultBlockState(inventory.VaultFacingEast, false, inventory.VaultStateUnlocking)
	if !target.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
		t.Fatal("could not create target vault block")
	}
	priorClaim := [16]byte{0xaa, 0xbb}
	priorEntity := newVaultBlockEntity(pos)
	setVaultRewardedPlayers(priorEntity, map[[16]byte]struct{}{priorClaim: {}})
	if err := chunk.SetBlockEntities([]*nbt.CompoundTag{priorEntity}); err != nil {
		t.Fatal(err)
	}
	if err := target.ApplyVaultBlockEntitySnapshot(pos, snapshot); err != nil {
		t.Fatalf("apply snapshot: %v", err)
	}
	got, ok := target.VaultBlockEntitySnapshot(pos)
	if !ok || !reflect.DeepEqual(got, snapshot) {
		t.Fatalf("applied vault snapshot = %+v, want %+v", got, snapshot)
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		t.Fatal(err)
	}
	index, err := findVaultBlockEntity(entities, pos)
	if err != nil || index < 0 {
		t.Fatalf("applied entity missing: index=%d err=%v", index, err)
	}
	if _, err := vaultEjectQueue(entities[index]); err != nil {
		t.Fatalf("applied queue is invalid: %v", err)
	}
	claims, err := vaultRewardedPlayers(entities[index])
	if err != nil || len(claims) != 2 {
		t.Fatalf("claims after sync = %d, err=%v; want both prior and synced UUID", len(claims), err)
	}
	if _, ok := claims[priorClaim]; !ok {
		t.Fatal("snapshot replaced an existing rewarded player")
	}
	if _, ok := claims[player.UUID]; !ok {
		t.Fatal("synced claim was not applied")
	}
	if err := target.ApplyVaultBlockEntitySnapshot(pos, got); err != nil {
		t.Fatalf("idempotent duplicate snapshot was rejected: %v", err)
	}

	wrongPos := world.BlockPos{X: pos.X + 1, Y: pos.Y, Z: pos.Z}
	if err := target.ApplyVaultBlockEntitySnapshot(wrongPos, snapshot); err == nil {
		t.Fatal("accepted a snapshot whose NBT position differs from packet position")
	}
}
