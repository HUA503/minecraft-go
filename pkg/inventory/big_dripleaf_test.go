package inventory

import "testing"

func TestBigDripleafStatesCatalogAndNBT(t *testing.T) {
	definition, ok := ExtendedBlockByName("minecraft:big_dripleaf")
	if !ok || definition.RuntimeID != ItemBigDripleaf || definition.DropRuntimeID != ItemBigDripleaf {
		t.Fatalf("big dripleaf definition=%+v present=%t", definition, ok)
	}
	found := false
	for _, item := range CreativeCatalog(CreativeNatural) {
		if item.ID == ItemBigDripleaf {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("big dripleaf missing from Natural creative catalog")
	}
	for facing := 0; facing < 4; facing++ {
		for _, waterlogged := range []bool{false, true} {
			stem := BigDripleafStemBlockState(facing, waterlogged)
			gotFacing, gotWaterlogged, valid := BigDripleafStemStateProperties(stem)
			if !valid || gotFacing != facing || gotWaterlogged != waterlogged {
				t.Fatalf("stem state %d=(%d,%t,%t)", stem, gotFacing, gotWaterlogged, valid)
			}
			name, properties, valid := BlockStateNBT(stem)
			if !valid || name != "minecraft:big_dripleaf_stem" {
				t.Fatalf("stem state %d NBT identity=%q valid=%t", stem, name, valid)
			}
			if roundTrip, valid := BlockStateFromNBT(name, properties); !valid || roundTrip != stem {
				t.Fatalf("stem NBT round-trip=%d valid=%t, want %d", roundTrip, valid, stem)
			}
			for tilt := BigDripleafTiltNone; tilt <= BigDripleafTiltFull; tilt++ {
				head := BigDripleafHeadBlockState(facing, tilt, waterlogged)
				gotFacing, gotTilt, gotWaterlogged, valid := BigDripleafHeadStateProperties(head)
				if !valid || gotFacing != facing || gotTilt != tilt || gotWaterlogged != waterlogged {
					t.Fatalf("head state %d=(%d,%d,%t,%t)", head, gotFacing, gotTilt, gotWaterlogged, valid)
				}
				name, properties, valid := BlockStateNBT(head)
				if !valid || name != "minecraft:big_dripleaf" {
					t.Fatalf("head state %d NBT identity=%q valid=%t", head, name, valid)
				}
				if roundTrip, valid := BlockStateFromNBT(name, properties); !valid || roundTrip != head {
					t.Fatalf("head NBT round-trip=%d valid=%t, want %d", roundTrip, valid, head)
				}
			}
		}
	}
}

func TestBigDripleafSubstrateRules(t *testing.T) {
	for _, name := range []string{"coarse_dirt", "podzol", "rooted_dirt", "mycelium", "moss_block", "mud", "muddy_mangrove_roots"} {
		block, ok := ExtendedBlockByName("minecraft:" + name)
		if !ok || !BigDripleafCanStay(block.RuntimeID) {
			t.Errorf("big dripleaf should grow on %s (found=%t id=%d)", name, ok, block.RuntimeID)
		}
	}
	if !BigDripleafCanStay(ItemDirt) || !BigDripleafCanStay(ItemGrass) || !BigDripleafCanStay(60) || !BigDripleafCanStay(82) || BigDripleafCanStay(ItemStone) {
		t.Fatal("big dripleaf accepted/rejected incorrect base blocks")
	}
}
