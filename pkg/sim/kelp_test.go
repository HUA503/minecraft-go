package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestKelpRequiresWaterAndSupportAndDropsItself(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("kelp-test", [16]byte{}, Vec3{X: 8.5, Y: 70, Z: 8.5})
	pos := world.BlockPos{X: 0, Y: 64, Z: 0}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemKelp, Count: 2}
	if engine.PlaceBlock(player.ID, pos, inventory.ItemKelp) {
		t.Fatal("kelp placed in air")
	}
	if !engine.SetBlockChecked(pos.X, pos.Y-1, pos.Z, inventory.ItemStone) || !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, 9) {
		t.Fatal("failed to prepare the supported water column")
	}
	if !engine.PlaceBlock(player.ID, pos, inventory.ItemKelp) {
		t.Fatal("kelp did not replace supported water")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemKelp {
		t.Fatalf("placed kelp state = %d, want %d", got, inventory.ItemKelp)
	}
	if held := player.Inventory.GetSelectedItem(); held.ItemID != inventory.ItemKelp || held.Count != 1 {
		t.Fatalf("kelp stack after placement = %+v, want one kelp", held)
	}
	if got := engine.BreakBlock(player.ID, pos); got != inventory.ItemKelp {
		t.Fatalf("breaking kelp returned %d, want %d", got, inventory.ItemKelp)
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); !inventory.IsWaterBlock(got) {
		t.Fatalf("breaking kelp left state %d, want source water", got)
	}
	if held := player.Inventory.GetSelectedItem(); held.ItemID != inventory.ItemKelp || held.Count != 2 {
		t.Fatalf("kelp stack after breaking = %+v, want two kelp", held)
	}
}
