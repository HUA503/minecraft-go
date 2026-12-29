package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestFilledMapItemIDSurvivesPlayerSnapshotRestore(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("map keeper", [16]byte{}, Vec3{X: 2, Y: 64, Z: 2})
	stack, ok := inventory.FilledMapStack(91)
	if !ok {
		t.Fatal("create filled map stack")
	}
	player.Inventory.Slots[4] = stack
	saved, ok, err := engine.SnapshotPlayerSaveData(player.ID)
	if err != nil || !ok {
		t.Fatalf("snapshot player: present=%v err=%v", ok, err)
	}
	player.Inventory.Slots[4] = inventory.ItemStack{}
	if err := engine.RestorePlayerSaveData(player.ID, saved); err != nil {
		t.Fatalf("restore player: %v", err)
	}
	if id, valid := inventory.FilledMapID(player.Inventory.Slots[4]); !valid || id != 91 {
		t.Fatalf("restored map stack = %+v, id=%d/%v", player.Inventory.Slots[4], id, valid)
	}
	if _, _, err := world.ClonePlayerItemStacks(saved.Inventory, saved.Armor); err != nil {
		t.Fatalf("clone map component snapshot: %v", err)
	}
}
