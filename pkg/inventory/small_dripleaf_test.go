package inventory

import "testing"

func TestSmallDripleafCatalogAndStateRoundTrip(t *testing.T) {
	definition, ok := ExtendedBlockByName("minecraft:small_dripleaf")
	if !ok || definition.RuntimeID != ItemSmallDripleaf || definition.DropRuntimeID != ItemSmallDripleaf || !definition.DropsOnlyWithShears {
		t.Fatalf("small dripleaf definition = %+v, present=%t", definition, ok)
	}
	found := false
	for _, item := range CreativeCatalog(CreativeNatural) {
		if item.ID == ItemSmallDripleaf {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("small dripleaf missing from Natural creative catalog")
	}
	for facing := 0; facing < 4; facing++ {
		for upper := 0; upper < 2; upper++ {
			for _, waterlogged := range []bool{false, true} {
				state := SmallDripleafBlockState(facing, upper == 1, waterlogged)
				item, gotFacing, gotUpper, gotWater, valid := SmallDripleafStateProperties(state)
				if !valid || item != ItemSmallDripleaf || gotFacing != facing || gotUpper != (upper == 1) || gotWater != waterlogged {
					t.Fatalf("state %d properties=(%d,%d,%t,%t,%t)", state, item, gotFacing, gotUpper, gotWater, valid)
				}
				name, props, valid := BlockStateNBT(state)
				if !valid || name != "minecraft:small_dripleaf" {
					t.Fatalf("state %d NBT identity=%q valid=%t", state, name, valid)
				}
				if got, valid := BlockStateFromNBT(name, props); !valid || got != state {
					t.Fatalf("NBT round-trip state=%d valid=%t, want %d", got, valid, state)
				}
			}
		}
	}
	if _, valid := BlockStateFromNBT("minecraft:small_dripleaf", map[string]string{"facing": "up", "half": "lower", "waterlogged": "false"}); valid {
		t.Fatal("invalid facing unexpectedly decoded")
	}
}

func TestSmallDripleafSupportRules(t *testing.T) {
	moss, mossOK := ExtendedBlockByName("minecraft:moss_block")
	coarseDirt, coarseOK := ExtendedBlockByName("minecraft:coarse_dirt")
	mud, mudOK := ExtendedBlockByName("minecraft:mud")
	if !mossOK || !coarseOK || !mudOK {
		t.Fatal("expected moss, coarse dirt, and mud definitions")
	}
	if !SmallDripleafCanStay(82, false) || !SmallDripleafCanStay(moss.RuntimeID, false) {
		t.Fatal("small dripleaf should stay on clay and moss")
	}
	if SmallDripleafCanStay(ItemDirt, false) || !SmallDripleafCanStay(ItemDirt, true) || !SmallDripleafCanStay(coarseDirt.RuntimeID, true) || !SmallDripleafCanStay(mud.RuntimeID, true) {
		t.Fatal("underwater planting substrates were not accepted/restricted correctly")
	}
	if SmallDripleafCanStay(coarseDirt.RuntimeID, false) || SmallDripleafCanStay(1, true) {
		t.Fatal("unsupported dry or underwater substrate was accepted")
	}
}
