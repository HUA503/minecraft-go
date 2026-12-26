package inventory

import "testing"

func TestPowderSnowBlockDefinition(t *testing.T) {
	block, ok := ExtendedBlockByID(ItemPowderSnow)
	if !ok || block.Name != "minecraft:powder_snow" || block.TextureSide != "powder_snow" || block.Category != CreativeNatural || !IsPlaceableBlock(ItemPowderSnow) {
		t.Fatalf("powder snow block definition=%+v registered=%t", block, ok)
	}
	if IsOpaqueFullBlock(ItemPowderSnow) {
		t.Fatal("powder snow must allow light through")
	}
	if got := BlockTextureForState(ItemPowderSnow); got != ItemPowderSnow {
		t.Fatalf("BlockTextureForState(powder snow)=%d", got)
	}
	found := false
	for _, item := range CreativeCatalog(CreativeNatural) {
		if item.ID == ItemPowderSnow {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("powder snow missing from natural creative catalog")
	}
}
