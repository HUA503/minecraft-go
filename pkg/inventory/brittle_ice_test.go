package inventory

import (
	"strconv"
	"testing"
)

func TestBrittleIceCreativeBlockAndAgeStateRoundTrip(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemBrittleIce)
	if !ok || definition.Name != "minecraft:brittle_ice" || definition.Category != CreativeNatural || !IsPlaceableBlock(ItemBrittleIce) {
		t.Fatalf("brittle ice definition = %+v, exists=%v", definition, ok)
	}
	if name, ok := ItemRegistryName(ItemBrittleIce); !ok || name != "minecraft:brittle_ice" {
		t.Fatalf("registry identity = %q, exists=%v", name, ok)
	}
	matches := SearchCreativeCatalog(CreativeNatural, "minecraft:brittle_ice")
	if len(matches) != 1 || matches[0].ID != ItemBrittleIce {
		t.Fatalf("brittle ice creative search results = %+v", matches)
	}

	for age := 0; age <= BrittleIceMaxAge; age++ {
		state := BrittleIceBlockState(age)
		gotAge, valid := BrittleIceStateProperties(state)
		if !valid || gotAge != age || BlockItemForState(state) != ItemBrittleIce || BlockTextureForState(state) != BrittleIceTextureBase+int32(age) {
			t.Fatalf("age %d state properties=(%d,%v), item=%d texture=%d", age, gotAge, valid, BlockItemForState(state), BlockTextureForState(state))
		}
		name, props, valid := BlockStateNBT(state)
		if !valid || name != "minecraft:brittle_ice" || props["age"] != strconv.Itoa(age) {
			t.Fatalf("age %d block NBT = %q %v valid=%v", age, name, props, valid)
		}
		restored, valid := BlockStateFromNBT(name, props)
		if !valid || restored != state {
			t.Fatalf("age %d block NBT restored state %d, valid=%v; want %d", age, restored, valid, state)
		}
	}
	if BrittleIceBlockState(-1) != 0 || BrittleIceBlockState(BrittleIceMaxAge+1) != 0 {
		t.Fatal("invalid age produced a Brittle Ice block state")
	}
	if _, ok := BlockStateFromNBT("minecraft:brittle_ice", map[string]string{"age": "4"}); ok {
		t.Fatal("unsupported age was accepted")
	}
}
