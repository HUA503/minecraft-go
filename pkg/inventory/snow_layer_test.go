package inventory

import "testing"

func TestSnowLayerCatalogStatesAndNBT(t *testing.T) {
	items := SearchCreativeCatalog(CreativeNatural, "minecraft:snow")
	if len(items) != 1 || items[0].ID != ItemSnowLayer || !IsPlaceableBlock(ItemSnowLayer) {
		t.Fatalf("snow layer catalog entry=%+v placeable=%v", items, IsPlaceableBlock(ItemSnowLayer))
	}
	for layers := 1; layers <= 8; layers++ {
		state := SnowLayerBlockState(layers)
		gotLayers, ok := SnowLayerStateProperties(state)
		if !ok || gotLayers != layers {
			t.Fatalf("layers=%d state properties=(%d,%v)", layers, gotLayers, ok)
		}
		boxes, ok := SnowLayerModelBoxes(state)
		if !ok || len(boxes) != 1 || boxes[0].MaxY != float32(layers)/8 {
			t.Fatalf("layers=%d boxes=%+v ok=%v", layers, boxes, ok)
		}
		name, properties, ok := BlockStateNBT(state)
		if !ok || name != "minecraft:snow" || properties["layers"] != string(rune('0'+layers)) {
			t.Fatalf("layers=%d NBT=(%s,%v,%v)", layers, name, properties, ok)
		}
		if decoded, ok := BlockStateFromNBT(name, properties); !ok || decoded != state {
			t.Fatalf("layers=%d decoded=(%d,%v), want %d", layers, decoded, ok, state)
		}
	}
}
