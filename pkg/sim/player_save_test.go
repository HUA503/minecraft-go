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
