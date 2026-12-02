package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestFunctionalWorkstationsPlaceAndDropTheirItem(t *testing.T) {
	for _, workstation := range []struct {
		name string
		id   int32
	}{
		{"stonecutter", inventory.ItemStonecutter},
		{"cartography-table", inventory.ItemCartographyTable},
		{"fletching-table", inventory.ItemFletchingTable},
		{"smithing-table", inventory.ItemSmithingTable},
	} {
		t.Run(workstation.name, func(t *testing.T) {
			itemID := workstation.id
			engine := NewEngine()
			player := engine.AddPlayer("workstation-test", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
			player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: itemID, Count: 2}
			pos := world.BlockPos{X: 10, Y: 64, Z: 10}
			if !engine.SetBlockChecked(pos.X, pos.Y-1, pos.Z, inventory.ItemStone) {
				t.Fatal("failed to place support block")
			}

			if !engine.PlaceBlock(player.ID, pos, itemID) {
				t.Fatal("could not place workstation")
			}
			if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != itemID {
				t.Fatalf("placed workstation state = %d, want %d", got, itemID)
			}
			if held := player.Inventory.GetSelectedItem(); held.ItemID != itemID || held.Count != 1 {
				t.Fatalf("selected stack after placement = %+v, want one item %d", held, itemID)
			}

			if got := engine.BreakBlock(player.ID, pos); got != itemID {
				t.Fatalf("breaking workstation returned %d, want item %d", got, itemID)
			}
			if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemAir {
				t.Fatalf("broken workstation state = %d, want air", got)
			}
			if held := player.Inventory.GetSelectedItem(); held.ItemID != itemID || held.Count != 2 {
				t.Fatalf("selected stack after breaking = %+v, want two items %d", held, itemID)
			}
		})
	}
}
