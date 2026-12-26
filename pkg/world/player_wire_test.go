package world

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestPlayerSaveDataWireRoundTrip(t *testing.T) {
	want := &PlayerSaveData{
		X: 12.5, Y: 71, Z: -8.25, Yaw: 35, Pitch: -12,
		Health: 18, Air: 295, Hunger: 17, Saturation: 8,
		ExperienceLevel: 4, ExperiencePoints: 7, ExperienceTotal: 31,
		SelectedHotbar: 6, GameMode: 1,
		Inventory: []SavedItemStack{
			{Slot: 6, ItemID: inventory.ItemOakPlanks, Count: 32},
			{Slot: PlayerOffhandInventorySlot, ItemID: inventory.ItemShield, Count: 1},
		},
		Armor: []SavedItemStack{{Slot: 0, ItemID: inventory.ItemIronBoots, Count: 1}},
	}
	encoded, err := EncodePlayerSaveData(want)
	if err != nil {
		t.Fatalf("encode player data: %v", err)
	}
	got, err := DecodePlayerSaveData(encoded)
	if err != nil {
		t.Fatalf("decode player data: %v", err)
	}
	if got.X != want.X || got.Y != want.Y || got.Z != want.Z || got.Yaw != want.Yaw || got.Pitch != want.Pitch ||
		got.Health != want.Health || got.Hunger != want.Hunger || got.SelectedHotbar != want.SelectedHotbar || got.GameMode != want.GameMode {
		t.Fatalf("player fields changed across wire round trip: got %+v want %+v", got, want)
	}
	if len(got.Inventory) != len(want.Inventory) || len(got.Armor) != len(want.Armor) {
		t.Fatalf("inventory lengths changed: inventory %d/%d armor %d/%d", len(got.Inventory), len(want.Inventory), len(got.Armor), len(want.Armor))
	}
	for i, stack := range want.Inventory {
		if got.Inventory[i].Slot != stack.Slot || got.Inventory[i].ItemID != stack.ItemID || got.Inventory[i].Count != stack.Count {
			t.Fatalf("inventory stack %d changed: got %+v want %+v", i, got.Inventory[i], stack)
		}
	}
	if got.Armor[0].Slot != want.Armor[0].Slot || got.Armor[0].ItemID != want.Armor[0].ItemID {
		t.Fatalf("armor changed: got %+v want %+v", got.Armor[0], want.Armor[0])
	}
}
