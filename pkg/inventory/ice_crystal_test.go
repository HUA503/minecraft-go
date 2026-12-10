package inventory

import "testing"

func TestIceCrystalCatalogMountingStatesAndNBT(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemIceCrystal)
	if !ok || definition.Name != "minecraft:ice_crystal" || definition.Category != CreativeNatural || !IsPlaceableBlock(ItemIceCrystal) {
		t.Fatalf("ice crystal definition = %+v, registered=%t", definition, ok)
	}
	if got := BlockItemForState(ItemIceCrystal); got != ItemIceCrystal {
		t.Fatalf("ice crystal item maps to block item %d", got)
	}
	found := false
	for _, item := range CreativeCatalog(CreativeNatural) {
		if item.ID == ItemIceCrystal {
			found = true
		}
	}
	if !found {
		t.Fatal("ice crystal is missing from the Natural creative catalog")
	}
	for facing := AmethystBudDown; facing <= AmethystBudEast; facing++ {
		state := IceCrystalBlockState(facing)
		gotFacing, valid := IceCrystalStateProperties(state)
		if !valid || gotFacing != facing || BlockItemForState(state) != ItemIceCrystal {
			t.Fatalf("facing %d state %d resolves to (%d,%t)", facing, state, gotFacing, valid)
		}
		name, props, valid := BlockStateNBT(state)
		if !valid || name != definition.Name || props["facing"] != [...]string{"down", "up", "north", "south", "west", "east"}[facing] {
			t.Fatalf("state %d NBT = (%q,%v,%t)", state, name, props, valid)
		}
		restored, valid := BlockStateFromNBT(name, props)
		if !valid || restored != state {
			t.Fatalf("state %d NBT round trip = (%d,%t)", state, restored, valid)
		}
		if box, valid := IceCrystalModelBox(state); !valid || box.MinX >= box.MaxX || box.MinY >= box.MaxY || box.MinZ >= box.MaxZ {
			t.Fatalf("facing %d collision/model box = (%+v,%t)", facing, box, valid)
		}
	}
	if IceCrystalBlockState(AmethystBudFacing(6)) != 0 {
		t.Fatal("invalid facing produced an ice-crystal state")
	}
}

func TestIceCrystalPlacementMapsClickedFace(t *testing.T) {
	for _, tc := range []struct {
		face [3]int32
		want AmethystBudFacing
	}{
		{[3]int32{0, -1, 0}, AmethystBudDown},
		{[3]int32{0, 1, 0}, AmethystBudUp},
		{[3]int32{0, 0, -1}, AmethystBudNorth},
		{[3]int32{0, 0, 1}, AmethystBudSouth},
		{[3]int32{-1, 0, 0}, AmethystBudWest},
		{[3]int32{1, 0, 0}, AmethystBudEast},
	} {
		state, ok := IceCrystalPlacementState(tc.face[0], tc.face[1], tc.face[2])
		facing, valid := IceCrystalStateProperties(state)
		if !ok || !valid || facing != tc.want {
			t.Errorf("face %v => state %d facing=%d valid=%t", tc.face, state, facing, valid)
		}
	}
	if _, ok := IceCrystalPlacementState(1, 1, 0); ok {
		t.Fatal("non-axis-aligned placement face was accepted")
	}
}
