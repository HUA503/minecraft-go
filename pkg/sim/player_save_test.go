package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestPlayerSaveSnapshotRestoresInventoryAndState(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("save-roundtrip", [16]byte{9}, Vec3{X: 8.5, Y: 65, Z: -2.5})
	player.Yaw, player.Pitch = 90, -10
	player.Health, player.Air = 13.5, 275
	player.Hunger, player.Saturation = 16, 6
	player.Level, player.ExpTotal, player.ExperienceTotal = 12, 7, 340
	player.GameMode = 1
	player.FreezingTicks, player.FreezingDamageTicks = 42, 8
	player.ActiveEffects[0] = world.PlayerStatusEffect{ID: "minecraft:speed", DurationTicks: 240, Amplifier: 1}
	player.EffectCount = 1
	player.Inventory.SelectedHotbar = 5
	player.Inventory.Slots[5] = inventory.ItemStack{ItemID: inventory.ItemDiamondPickaxe, Count: 1, Damage: 12}
	player.Inventory.Slots[15] = inventory.ItemStack{ItemID: inventory.ItemTorch, Count: 32}
	player.Inventory.Offhand = inventory.ItemStack{ItemID: inventory.ItemShield, Count: 1, Damage: 4}
	player.Inventory.Armor[0] = inventory.ItemStack{ItemID: inventory.ItemDiamondBoots, Count: 1}
	customName := nbt.NewCompound()
	customName.Put("text", &nbt.StringTag{Value: "snapshot pick"})
	components := nbt.NewCompound()
	components.Put("minecraft:custom_name", customName)
	player.Inventory.Slots[5].Components = components

	saved, ok, err := engine.SnapshotPlayerSaveData(player.ID)
	if err != nil || !ok {
		t.Fatalf("snapshot player: ok=%v err=%v", ok, err)
	}
	player.Inventory.Slots[5].Components.Get("minecraft:custom_name").(*nbt.CompoundTag).Put("text", &nbt.StringTag{Value: "live changed"})
	if got := saved.Inventory[0].Components.Get("minecraft:custom_name").(*nbt.CompoundTag).GetString("text"); got != "snapshot pick" {
		t.Fatalf("snapshot item component changed with live inventory: %q", got)
	}

	reloaded := NewEngine()
	restoredPlayer := reloaded.AddPlayer("save-roundtrip", player.UUID, Vec3{X: 8, Y: 65, Z: 8})
	if err := reloaded.RestorePlayerSaveData(restoredPlayer.ID, saved); err != nil {
		t.Fatalf("restore player: %v", err)
	}
	if restoredPlayer.Position != (Vec3{X: 8.5, Y: 65, Z: -2.5}) || restoredPlayer.Yaw != 90 || restoredPlayer.Pitch != -10 {
		t.Fatalf("restored transform=%+v yaw=%v pitch=%v", restoredPlayer.Position, restoredPlayer.Yaw, restoredPlayer.Pitch)
	}
	if restoredPlayer.Health != 13.5 || restoredPlayer.Air != 275 || restoredPlayer.Hunger != 16 || restoredPlayer.Saturation != 6 ||
		restoredPlayer.Level != 12 || restoredPlayer.ExpTotal != 7 || restoredPlayer.ExperienceTotal != 340 || restoredPlayer.GameMode != 1 {
		t.Fatalf("restored player state=%+v", restoredPlayer)
	}
	if restoredPlayer.Inventory.SelectedHotbar != 5 || restoredPlayer.Inventory.Slots[5].ItemID != inventory.ItemDiamondPickaxe ||
		restoredPlayer.Inventory.Slots[15].Count != 32 || restoredPlayer.Inventory.Offhand.ItemID != inventory.ItemShield ||
		restoredPlayer.Inventory.Armor[0].ItemID != inventory.ItemDiamondBoots {
		t.Fatalf("restored inventory=%+v", restoredPlayer.Inventory)
	}
	if restoredPlayer.EffectCount != 1 || restoredPlayer.ActiveEffects[0].ID != "minecraft:speed" || restoredPlayer.FreezingTicks != 42 {
		t.Fatalf("restored effects/freezing state: effects=%+v freezing=%d", restoredPlayer.ActiveEffects[:restoredPlayer.EffectCount], restoredPlayer.FreezingTicks)
	}
}

func TestRestorePlayerSaveDataRejectsDuplicateSlotsAndInvalidHotbar(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("invalid-save", [16]byte{}, Vec3{X: 0, Y: 64, Z: 0})
	for _, saved := range []*world.PlayerSaveData{
		{Health: 20, Hunger: 20, Saturation: 5, Inventory: []world.SavedItemStack{
			{Slot: 0, ItemID: inventory.ItemStone, Count: 1},
			{Slot: 0, ItemID: inventory.ItemDirt, Count: 1},
		}},
		{Health: 20, Hunger: 20, Saturation: 5, SelectedHotbar: 9},
	} {
		if err := engine.RestorePlayerSaveData(player.ID, saved); err == nil {
			t.Fatalf("invalid player save data was accepted: %+v", saved)
		}
	}
}

func TestInitializePlayerStarterInventory(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("starter", [16]byte{}, Vec3{X: 8, Y: 65, Z: 8})
	if !engine.InitializePlayerStarterInventory(player.ID) {
		t.Fatal("starter inventory initialization failed")
	}
	snapshot, ok, err := engine.SnapshotPlayerSaveData(player.ID)
	if err != nil || !ok {
		t.Fatalf("snapshot player: ok=%v err=%v", ok, err)
	}
	if snapshot.SelectedHotbar != 1 || len(snapshot.Inventory) != 9 {
		t.Fatalf("starter snapshot has selected=%d and %d stacks, want selected=1 and 9 stacks", snapshot.SelectedHotbar, len(snapshot.Inventory))
	}
	if snapshot.Inventory[1].ItemID != inventory.ItemOakPlanks || snapshot.Inventory[1].Count != 64 {
		t.Fatalf("starter slot 1 = %+v, want 64 oak planks", snapshot.Inventory[1])
	}
}

func TestApplyPlayerInventorySnapshotOnlyReplacesInventory(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("inventory-snapshot", [16]byte{29}, Vec3{X: 12.5, Y: 70, Z: -4.5})
	player.Health, player.GameMode = 7.5, 1
	saved := &world.PlayerSaveData{
		X: -300, Y: 22, Z: 99, Health: 20, Hunger: 20, Saturation: 5, GameMode: 0,
		SelectedHotbar: 6,
		Inventory: []world.SavedItemStack{
			{Slot: 2, ItemID: inventory.ItemStone, Count: 12},
			{Slot: -106, ItemID: inventory.ItemShield, Count: 1},
			{Slot: -107, ItemID: inventory.ItemApple, Count: 3},
		},
		Armor: []world.SavedItemStack{{Slot: 3, ItemID: inventory.ItemDiamondHelmet, Count: 1}},
	}
	cursor, err := engine.ApplyPlayerInventorySnapshot(player.ID, saved)
	if err != nil {
		t.Fatalf("apply inventory snapshot: %v", err)
	}
	if cursor != (inventory.ItemStack{ItemID: inventory.ItemApple, Count: 3}) {
		t.Fatalf("cursor = %+v, want apple x3", cursor)
	}
	if player.Position != (Vec3{X: 12.5, Y: 70, Z: -4.5}) || player.Health != 7.5 || player.GameMode != 1 {
		t.Fatalf("inventory snapshot changed unrelated player state: position=%+v health=%v mode=%d", player.Position, player.Health, player.GameMode)
	}
	if player.Inventory.SelectedHotbar != 6 || player.Inventory.Slots[2] != (inventory.ItemStack{ItemID: inventory.ItemStone, Count: 12}) ||
		player.Inventory.Offhand.ItemID != inventory.ItemShield || player.Inventory.Armor[3].ItemID != inventory.ItemDiamondHelmet {
		t.Fatalf("applied inventory = %+v", player.Inventory)
	}
}

func TestApplyPlayerInventorySnapshotRejectsInvalidAndDuplicateSlots(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("invalid-inventory-snapshot", [16]byte{}, Vec3{X: 1, Y: 64, Z: 1})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 4}
	for _, saved := range []*world.PlayerSaveData{
		{Inventory: []world.SavedItemStack{{Slot: 41, ItemID: inventory.ItemStone, Count: 1}}},
		{Inventory: []world.SavedItemStack{{Slot: -107, ItemID: inventory.ItemStone, Count: 1}, {Slot: -107, ItemID: inventory.ItemDirt, Count: 1}}},
		{Armor: []world.SavedItemStack{{Slot: 0, ItemID: inventory.ItemDiamondHelmet, Count: 1}}},
		{Armor: []world.SavedItemStack{{Slot: 3, ItemID: inventory.ItemDiamondHelmet, Count: 1}, {Slot: 3, ItemID: inventory.ItemIronHelmet, Count: 1}}},
	} {
		if _, err := engine.ApplyPlayerInventorySnapshot(player.ID, saved); err == nil {
			t.Errorf("invalid inventory snapshot accepted: %+v", saved)
		}
		if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 4}) {
			t.Fatalf("rejected snapshot mutated inventory: %+v", got)
		}
	}
}

func TestApplyPlayerInventoryClickAndShiftTransfer(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("inventory-click", [16]byte{}, Vec3{X: 1, Y: 64, Z: 1})
	player.Inventory.Slots[9] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 60}
	player.Inventory.Slots[10] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 12}
	player.Inventory.Slots[11] = inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 5}
	var cursor inventory.ItemStack
	if !engine.ApplyPlayerInventoryClick(player.ID, &cursor, 9, 1, false) || cursor != (inventory.ItemStack{ItemID: inventory.ItemStone, Count: 60}) || !player.Inventory.Slots[9].IsEmpty() {
		t.Fatalf("left click take: cursor=%+v slot9=%+v", cursor, player.Inventory.Slots[9])
	}
	cursor = inventory.ItemStack{}
	if !engine.ApplyPlayerInventoryClick(player.ID, &cursor, 10, 2, false) || cursor.Count != 6 || player.Inventory.Slots[10].Count != 6 {
		t.Fatalf("right click split: cursor=%+v slot10=%+v", cursor, player.Inventory.Slots[10])
	}
	cursor = inventory.ItemStack{}
	if !engine.ApplyPlayerInventoryClick(player.ID, &cursor, 11, 1, true) || !player.Inventory.Slots[11].IsEmpty() || player.Inventory.Slots[0] != (inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 5}) {
		t.Fatalf("shift main to hotbar: slot0=%+v slot11=%+v", player.Inventory.Slots[0], player.Inventory.Slots[11])
	}
	player.Inventory.Slots[12] = inventory.ItemStack{ItemID: inventory.ItemDiamondHelmet, Count: 1}
	if !engine.ApplyPlayerInventoryClick(player.ID, &cursor, 12, 1, true) || player.Inventory.Armor[3].ItemID != inventory.ItemDiamondHelmet || !player.Inventory.Slots[12].IsEmpty() {
		t.Fatalf("shift equip helmet: armor=%+v slot12=%+v", player.Inventory.Armor[3], player.Inventory.Slots[12])
	}
	player.GameMode = 1
	cursor = inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1}
	if !engine.ApplyPlayerInventoryClick(player.ID, &cursor, 8, 1, false) || player.Inventory.Slots[8] != (inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1}) || !cursor.IsEmpty() {
		t.Fatalf("creative catalog stack to hotbar: slot8=%+v cursor=%+v", player.Inventory.Slots[8], cursor)
	}
	cursor = inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 64}
	if !engine.ApplyPlayerInventoryClick(player.ID, &cursor, 9, 2, false) || player.Inventory.Slots[9] != (inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 1}) || cursor.Count != 63 {
		t.Fatalf("creative right click placement: slot9=%+v cursor=%+v", player.Inventory.Slots[9], cursor)
	}
	before := player.Inventory.Slots[9]
	if engine.ApplyPlayerInventoryClick(player.ID, &cursor, 9, 1, true) || player.Inventory.Slots[9] != before {
		t.Fatal("creative shift-click was accepted outside the supported protocol scope")
	}
}
