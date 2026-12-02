package inventory

import "testing"

func TestBambooCatalogAndShape(t *testing.T) {
	item, ok := ModernCreativeItemByName("minecraft:bamboo")
	if !ok || item.RuntimeID != ItemBamboo || item.Category != CreativeNatural || !IsPlaceableBlock(ItemBamboo) || !IsBambooBlock(ItemBamboo) {
		t.Fatalf("bamboo catalog entry=%+v ok=%v placeable=%v", item, ok, IsPlaceableBlock(ItemBamboo))
	}
	boxes, ok := BlockCollisionBoxes(ItemBamboo)
	if !ok || len(boxes) != 1 || boxes[0].MaxX-boxes[0].MinX >= 0.5 || !IsBambooSoil(14205) || IsBambooSoil(ItemStone) || IsReplaceableBlock(ItemBamboo) {
		t.Fatalf("bamboo boxes=%+v ok=%v soil checks incorrect", boxes, ok)
	}
}
