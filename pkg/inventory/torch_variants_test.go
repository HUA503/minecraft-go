package inventory

import "testing"

func TestTorchVariantsHaveCreativeEntriesAndBlockBehavior(t *testing.T) {
	want := map[string]struct {
		id      int32
		texture string
	}{
		"minecraft:soul_torch":   {ItemSoulTorch, "soul_torch"},
		"minecraft:copper_torch": {ItemCopperTorch, "copper_torch"},
	}
	for name, expected := range want {
		definition, ok := ExtendedBlockByID(expected.id)
		if !ok || definition.Name != name || definition.TextureItem != expected.texture || definition.DropRuntimeID != expected.id || definition.Category != CreativeFunctional {
			t.Errorf("torch definition %s = %+v, present=%v", name, definition, ok)
		}
		if !IsPlaceableBlock(expected.id) || !IsTorch(expected.id) || !IsExtendedFoliage(expected.id) || !IsReplaceableBlock(expected.id) {
			t.Errorf("torch %s lacks placeable, crossed-model, or replaceable behavior", name)
		}
		if got := SearchCreativeCatalog(CreativeFunctional, name); len(got) != 1 || got[0].ID != expected.id {
			t.Errorf("functional catalog lookup for %s = %#v", name, got)
		}
	}
	item, ok := ModernCreativeItemByID(ItemRedstoneTorch)
	if !ok || item.Name != "minecraft:redstone_torch" || item.Texture != "redstone_torch" || item.Category != CreativeRedstone || !IsPlaceableBlock(ItemRedstoneTorch) || !IsTorch(ItemRedstoneTorch) {
		t.Fatalf("redstone torch item definition=%+v present=%v placeable=%v", item, ok, IsPlaceableBlock(ItemRedstoneTorch))
	}
	if BlockItemForState(75) != ItemRedstoneTorch || BlockItemForState(76) != ItemRedstoneTorch {
		t.Fatal("lit and unlit redstone torch states do not map back to the item")
	}
	if got := SearchCreativeCatalog(CreativeRedstone, "minecraft:redstone_torch"); len(got) != 1 || got[0].ID != ItemRedstoneTorch {
		t.Fatalf("redstone tab lookup = %#v", got)
	}
	crafted, ok := NewCraftingManager().MatchCrafting([]int32{331, ItemAir, ItemStick, ItemAir}, 2)
	if !ok || crafted != (ItemStack{ItemID: ItemRedstoneTorch, Count: 1}) {
		t.Fatalf("redstone torch recipe = %+v, matched=%v", crafted, ok)
	}
}
