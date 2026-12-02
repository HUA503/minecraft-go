package inventory

import "testing"

func TestTorchVariantsHaveFunctionalCreativeEntriesAndBlockBehavior(t *testing.T) {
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
}
