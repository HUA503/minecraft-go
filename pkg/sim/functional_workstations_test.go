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
		{"grindstone", inventory.ItemGrindstone},
		{"anvil", inventory.ItemAnvil},
		{"chipped-anvil", inventory.ItemChippedAnvil},
		{"damaged-anvil", inventory.ItemDamagedAnvil},
		{"cauldron", inventory.ItemCauldron},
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
			wantState := itemID
			if itemID == inventory.ItemGrindstone {
				wantState = inventory.GrindstonePlacementState(float64(player.Yaw))
			}
			if inventory.IsAnvilItem(itemID) {
				wantState = inventory.AnvilPlacementState(itemID, float64(player.Yaw))
			}
			if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != wantState {
				t.Fatalf("placed workstation state = %d, want %d", got, wantState)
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

func TestGrindstoneRequiresFloorSupportAndKeepsInventoryOnFailure(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("unsupported-grindstone-test", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemGrindstone, Count: 2}
	pos := world.BlockPos{X: 10, Y: 64, Z: 10}
	if engine.PlaceBlock(player.ID, pos, inventory.ItemGrindstone) {
		t.Fatal("placed grindstone without a supporting block")
	}
	if got := player.Inventory.GetSelectedItem(); got != (inventory.ItemStack{ItemID: inventory.ItemGrindstone, Count: 2}) {
		t.Fatalf("failed placement changed selected stack to %+v", got)
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemAir {
		t.Fatalf("failed placement changed target block to %d", got)
	}
}

func TestGrindstoneCanMountOnWallsAndCeilings(t *testing.T) {
	for _, test := range []struct {
		name string
		face [3]int32
		want int
	}{
		{name: "ceiling", face: [3]int32{0, -1, 0}, want: inventory.GrindstoneFaceCeiling},
		{name: "wall", face: [3]int32{1, 0, 0}, want: inventory.GrindstoneFaceWall},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine := NewEngine()
			player := engine.AddPlayer("mounted-grindstone-test", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
			player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemGrindstone, Count: 1}
			pos := world.BlockPos{X: 10, Y: 64, Z: 10}
			if !engine.SetBlockChecked(pos.X-test.face[0], pos.Y-test.face[1], pos.Z-test.face[2], inventory.ItemStone) {
				t.Fatal("failed to place support block")
			}
			if !engine.PlaceBlockOnFace(player.ID, pos, inventory.ItemGrindstone, test.face[0], test.face[1], test.face[2]) {
				t.Fatal("could not place supported grindstone")
			}
			face, _, ok := inventory.GrindstoneStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
			if !ok || face != test.want {
				t.Fatalf("placed state face=%d valid=%v, want face=%d", face, ok, test.want)
			}
		})
	}
}
