package inventory

import "testing"

func TestEmptyCauldronCatalogShapeAndState(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemCauldron)
	if !ok || definition.Name != "minecraft:cauldron" || !IsPlaceableBlock(ItemCauldron) {
		t.Fatalf("empty cauldron registration = %+v,%v", definition, ok)
	}
	boxes, ok := BlockCollisionBoxes(ItemCauldron)
	if !ok || len(boxes) != 5 {
		t.Fatalf("cauldron collision boxes = %v,%v", boxes, ok)
	}
	name, props, ok := BlockStateNBT(ItemCauldron)
	if !ok || name != "minecraft:cauldron" || len(props) != 0 {
		t.Fatalf("cauldron NBT = %q %v %v", name, props, ok)
	}
	if state, ok := BlockStateFromNBT(name, props); !ok || state != ItemCauldron {
		t.Fatalf("cauldron NBT round trip = %d,%v", state, ok)
	}
}
