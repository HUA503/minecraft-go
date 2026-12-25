package inventory

import "testing"

func TestCopperChestRegistryAndAllStateRoundTrips(t *testing.T) {
	if FirstCopperChestItem != 19721 || LastCopperChestItem != 19728 || CopperChestStateBase != 69500 {
		t.Fatal("copper chest IDs/state range changed without updating the collision audit")
	}
	for oxidation := 0; oxidation < 4; oxidation++ {
		for waxed := false; ; waxed = true {
			itemID := CopperChestItem(oxidation, waxed)
			definition, ok := ModernCreativeItemByID(itemID)
			if !ok || definition.Name == "" || definition.Category != CreativeFunctional || definition.MaxStack != 64 {
				t.Fatalf("oxidation=%d waxed=%t item definition=%+v ok=%t", oxidation, waxed, definition, ok)
			}
			block, ok := ExtendedBlockByID(itemID)
			if !ok || block.DropRuntimeID != itemID || !IsPlaceableBlock(itemID) {
				t.Fatalf("oxidation=%d waxed=%t block definition=%+v ok=%t", oxidation, waxed, block, ok)
			}
			for chestType := CopperChestTypeSingle; chestType <= CopperChestTypeRight; chestType++ {
				for facing := CopperChestFacingNorth; facing <= CopperChestFacingWest; facing++ {
					for _, open := range []bool{false, true} {
						for _, waterlogged := range []bool{false, true} {
							state := CopperChestBlockState(itemID, facing, chestType, open, waterlogged)
							gotItem, gotFacing, gotType, gotOpen, gotWet, valid := CopperChestStateProperties(state)
							if !valid || gotItem != itemID || gotFacing != facing || gotType != chestType || gotOpen != open || gotWet != waterlogged || BlockItemForState(state) != itemID {
								t.Fatalf("state=%d properties=(%d,%d,%d,%t,%t,%t)", state, gotItem, gotFacing, gotType, gotOpen, gotWet, valid)
							}
							name, props, valid := BlockStateNBT(state)
							if !valid || name != definition.Name {
								t.Fatalf("state NBT = %q %+v %t, want %q", name, props, valid, definition.Name)
							}
							restored, valid := BlockStateFromNBT(name, props)
							if !valid || restored != state {
								t.Fatalf("NBT roundtrip = %d,%t, want %d", restored, valid, state)
							}
						}
					}
				}
			}
			if waxed {
				break
			}
		}
	}
	if _, _, _, _, _, ok := CopperChestStateProperties(0); ok {
		t.Fatal("air unexpectedly resolved as a copper chest")
	}
	if !IsContainerBlock(CopperChestItem(0, false)) || IsOpaqueFullBlock(CopperChestItem(0, false)) {
		t.Fatal("copper chest should be a non-opaque storage block")
	}
}

func TestCopperChestCreativeFamilyAppearsInBothTabs(t *testing.T) {
	for _, category := range []CreativeCategory{CreativeFunctional, CreativeRedstone} {
		catalog := CreativeCatalog(category)
		for oxidation := 0; oxidation < 4; oxidation++ {
			for _, waxed := range []bool{false, true} {
				itemID := CopperChestItem(oxidation, waxed)
				found := false
				for _, item := range catalog {
					if item.ID == itemID && item.Category == category {
						found = true
						break
					}
				}
				if !found {
					t.Fatalf("category=%d missing copper chest item %d", category, itemID)
				}
			}
		}
	}
}
