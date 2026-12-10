package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestFurnaceVariantsUpdateLitBlockStateDuringCooking(t *testing.T) {
	for _, test := range []struct {
		name    string
		itemID  int32
		kind    inventory.FurnaceKind
		inputID int32
	}{
		{"furnace", inventory.ItemFurnace, inventory.FurnaceNormal, inventory.ItemCobblestone},
		{"smoker", inventory.ItemSmoker, inventory.FurnaceSmoker, inventory.ItemRawPorkchop},
		{"blast furnace", inventory.ItemBlastFurnace, inventory.FurnaceBlast, inventory.ItemRawIron},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine := NewEngine()
			pos := world.BlockPos{X: 4, Y: 65, Z: 7}
			unlit := inventory.FurnaceBlockState(test.itemID, 3, false)
			if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, unlit) {
				t.Fatal("failed to place test furnace block state")
			}
			key := FurnaceKey{Dimension: engine.GetDimension(), Position: pos}
			engine.furnaces[key] = &inventory.FurnaceBlockEntity{
				Kind:          test.kind,
				InputSlot:     inventory.ItemStack{ItemID: test.inputID, Count: 1},
				FuelSlot:      inventory.ItemStack{ItemID: inventory.ItemCoal, Count: 1},
				CookTimeTotal: 200,
			}

			engine.Tick()
			itemID, facing, lit, ok := inventory.FurnaceStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
			if !ok || itemID != test.itemID || facing != 3 || !lit {
				t.Fatalf("after ignition furnace state = item %d facing %d lit %t valid %t", itemID, facing, lit, ok)
			}

			engine.UpdateFurnace(pos, func(furnace inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
				furnace.InputSlot = inventory.ItemStack{}
				furnace.BurnTimeRemaining = 1
				return furnace
			})
			engine.Tick()
			itemID, facing, lit, ok = inventory.FurnaceStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
			if !ok || itemID != test.itemID || facing != 3 || lit {
				t.Fatalf("after burnout furnace state = item %d facing %d lit %t valid %t", itemID, facing, lit, ok)
			}
		})
	}
}

func TestBreakingAnyFurnaceVariantDropsItsItemAndContents(t *testing.T) {
	for _, test := range []struct {
		name   string
		itemID int32
	}{
		{"furnace", inventory.ItemFurnace},
		{"smoker", inventory.ItemSmoker},
		{"blast furnace", inventory.ItemBlastFurnace},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine := NewEngine()
			player := engine.AddPlayer("furnace-break-test", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
			pos := world.BlockPos{X: 10, Y: 64, Z: 10}
			state := inventory.FurnaceBlockState(test.itemID, 1, true)
			if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
				t.Fatal("failed to place furnace state")
			}
			kind := inventory.FurnaceKindForBlock(state)
			engine.furnaces[FurnaceKey{Dimension: engine.GetDimension(), Position: pos}] = &inventory.FurnaceBlockEntity{
				Kind:       kind,
				InputSlot:  inventory.ItemStack{ItemID: inventory.ItemRawPorkchop, Count: 2},
				FuelSlot:   inventory.ItemStack{ItemID: inventory.ItemCoal, Count: 3},
				OutputSlot: inventory.ItemStack{ItemID: inventory.ItemCookedPorkchop, Count: 1},
			}

			if got := engine.BreakBlock(player.ID, pos); got != test.itemID {
				t.Fatalf("breaking furnace returned item %d, want %d", got, test.itemID)
			}
			for _, want := range []inventory.ItemStack{
				{ItemID: inventory.ItemRawPorkchop, Count: 2},
				{ItemID: inventory.ItemCoal, Count: 3},
				{ItemID: inventory.ItemCookedPorkchop, Count: 1},
			} {
				found := false
				for _, drop := range engine.ItemDrops {
					if drop.ItemID == want.ItemID && drop.Count == want.Count {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("breaking furnace did not drop stored stack %+v", want)
				}
			}
			if _, exists := engine.furnaces[FurnaceKey{Dimension: engine.GetDimension(), Position: pos}]; exists {
				t.Fatal("breaking furnace left its block entity registered")
			}
		})
	}
}
