package inventory

import "testing"

func TestChorusCatalogStatesAndProperties(t *testing.T) {
	for _, id := range []int32{ItemChorusPlant, ItemChorusFlower} {
		definition, ok := ExtendedBlockByID(id)
		if !ok || !IsPlaceableBlock(id) || !IsExtendedFoliage(id) || !IsDecorativePlantBlock(id) {
			t.Fatalf("chorus item %d definition=%+v found=%v", id, definition, ok)
		}
		if boxes, ok := BlockCollisionBoxes(id); !ok || len(boxes) != 0 {
			t.Fatalf("chorus item %d collision boxes=%v valid=%v, want a non-solid plant", id, boxes, ok)
		}
	}
	for age := 0; age <= 5; age++ {
		state := ChorusFlowerBlockState(age)
		if got, ok := ChorusFlowerAge(state); !ok || got != age || BlockItemForState(state) != ItemChorusFlower {
			t.Fatalf("flower age %d round trip=(%d,%v), item=%d", age, got, ok, BlockItemForState(state))
		}
		name, props, ok := BlockStateNBT(state)
		if !ok || name != "minecraft:chorus_flower" || props["age"] != string(rune('0'+age)) {
			t.Fatalf("flower state %d NBT=(%q,%v,%v)", age, name, props, ok)
		}
	}
	if name, _, ok := BlockStateNBT(ItemChorusPlant); !ok || name != "minecraft:chorus_plant" {
		t.Fatalf("plant blockstate=(%q,%v)", name, ok)
	}
}
