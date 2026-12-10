package inventory

import (
	"strconv"
	"testing"
)

func TestTurtleEggStatesCatalogAndNBT(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemTurtleEgg)
	if !ok || definition.Name != "minecraft:turtle_egg" || definition.Category != CreativeNatural || !definition.DropsNothing || !IsPlaceableBlock(ItemTurtleEgg) {
		t.Fatalf("turtle egg definition=%+v found=%v placeable=%v", definition, ok, IsPlaceableBlock(ItemTurtleEgg))
	}
	if got := GetMaxStackSize(ItemTurtleEgg); got != 16 {
		t.Fatalf("turtle egg max stack=%d, want 16", got)
	}
	if got := SearchCreativeCatalog(CreativeNatural, "turtle egg"); len(got) != 1 || got[0].ID != ItemTurtleEgg {
		t.Fatalf("Natural turtle egg search results=%+v", got)
	}
	for eggs := 1; eggs <= 4; eggs++ {
		for hatch := 0; hatch <= 2; hatch++ {
			state := TurtleEggBlockState(eggs, hatch)
			gotEggs, gotHatch, valid := TurtleEggStateProperties(state)
			if !valid || gotEggs != eggs || gotHatch != hatch || BlockItemForState(state) != ItemTurtleEgg {
				t.Fatalf("state eggs=%d hatch=%d decoded as %d,%d valid=%v item=%d", eggs, hatch, gotEggs, gotHatch, valid, BlockItemForState(state))
			}
			name, props, valid := BlockStateNBT(state)
			if !valid || name != "minecraft:turtle_egg" || props["eggs"] != strconv.Itoa(eggs) || props["hatch"] != strconv.Itoa(hatch) {
				t.Fatalf("state NBT=(%q,%v,%v), want turtle egg %d/%d", name, props, valid, eggs, hatch)
			}
			decoded, valid := BlockStateFromNBT(name, props)
			if !valid || decoded != state {
				t.Fatalf("NBT round trip state %d -> %d valid=%v", state, decoded, valid)
			}
		}
	}
	if _, valid := BlockStateFromNBT("minecraft:turtle_egg", map[string]string{"eggs": "5", "hatch": "0"}); valid {
		t.Fatal("accepted five eggs in one block state")
	}
}

func TestTurtleEggModelScalesWithEggCount(t *testing.T) {
	for eggs := 1; eggs <= 4; eggs++ {
		if got := len(TurtleEggModelBoxes(eggs)); got != eggs {
			t.Errorf("egg count %d has %d model boxes, want %d", eggs, got, eggs)
		}
	}
}

func TestSuspiciousSandCreativeBlockRegistration(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemSuspiciousSand)
	if !ok || definition.Name != "minecraft:suspicious_sand" || definition.Category != CreativeFunctional || definition.DropRuntimeID != 12 {
		t.Fatalf("suspicious sand definition=%+v found=%v", definition, ok)
	}
	if got := ExtendedBlockItemTextureName(ItemSuspiciousSand); got != "suspicious_sand_0" {
		t.Fatalf("suspicious sand item texture=%q", got)
	}
	if got := SearchCreativeCatalog(CreativeFunctional, "suspicious sand"); len(got) != 1 || got[0].ID != ItemSuspiciousSand {
		t.Fatalf("Functional suspicious sand search results=%+v", got)
	}
}
