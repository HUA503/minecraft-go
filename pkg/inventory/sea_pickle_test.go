package inventory

import (
	"strconv"
	"testing"
)

func TestSeaPickleStatesCatalogAndNBT(t *testing.T) {
	item, ok := ExtendedBlockByID(ItemSeaPickle)
	if !ok || item.Name != "minecraft:sea_pickle" || item.Category != CreativeNatural || !IsPlaceableBlock(ItemSeaPickle) {
		t.Fatalf("sea pickle catalog definition = %+v, found=%v", item, ok)
	}
	if got := SearchCreativeCatalog(CreativeNatural, "sea pickle"); len(got) != 1 || got[0].ID != ItemSeaPickle {
		t.Fatalf("Natural sea pickle search results = %+v", got)
	}
	for count := 1; count <= 4; count++ {
		for _, waterlogged := range []bool{false, true} {
			state := SeaPickleBlockState(count, waterlogged)
			gotCount, gotWaterlogged, valid := SeaPickleStateProperties(state)
			if !valid || gotCount != count || gotWaterlogged != waterlogged || BlockItemForState(state) != ItemSeaPickle {
				t.Fatalf("sea pickle count=%d waterlogged=%v state=%d decoded as (%d,%v,%v)", count, waterlogged, state, gotCount, gotWaterlogged, valid)
			}
			name, props, valid := BlockStateNBT(state)
			if !valid || name != "minecraft:sea_pickle" || props["pickles"] != strconv.Itoa(count) || props["waterlogged"] != map[bool]string{true: "true", false: "false"}[waterlogged] {
				t.Fatalf("sea pickle NBT count=%d wet=%v = (%q,%v,%v)", count, waterlogged, name, props, valid)
			}
			decoded, valid := BlockStateFromNBT(name, props)
			if !valid || decoded != state {
				t.Fatalf("sea pickle NBT round trip state=%d -> %d valid=%v", state, decoded, valid)
			}
			minDrop, maxDrop := BlockDropCountRange(state)
			if minDrop != count || maxDrop != count {
				t.Fatalf("sea pickle count %d drop range = %d..%d", count, minDrop, maxDrop)
			}
		}
	}
}

func TestSeaPickleModelScalesWithCount(t *testing.T) {
	for count := 1; count <= 4; count++ {
		boxes := SeaPickleModelBoxes(count)
		if len(boxes) != count+1 {
			t.Errorf("sea pickle count %d model has %d boxes, want plate plus %d pickle bodies", count, len(boxes), count)
		}
		if got := len(SeaPickleModelBoxes(count)); got == 0 {
			t.Errorf("sea pickle count %d has no model", count)
		}
	}
}
