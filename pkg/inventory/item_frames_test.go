package inventory

import "testing"

func TestJava263ItemFramesAreInDecorationCatalog(t *testing.T) {
	for _, want := range []struct {
		id   int32
		name string
	}{
		{ItemFrame, "minecraft:item_frame"},
		{ItemGlowItemFrame, "minecraft:glow_item_frame"},
	} {
		item, ok := ModernCreativeItemByID(want.id)
		if !ok || item.Name != want.name || item.Category != CreativeFunctional || item.MaxStack != 64 {
			t.Fatalf("item frame entry=%+v ok=%v, want %s in Functional", item, ok, want.name)
		}
		found := false
		for _, candidate := range CreativeCatalog(CreativeFunctional) {
			found = found || candidate.ID == want.id
		}
		if !found {
			t.Fatalf("%s is absent from Functional catalog", want.name)
		}
	}
}

func TestJava263ItemFrameRecipes(t *testing.T) {
	crafting := NewCraftingManager()
	frame, ok := crafting.MatchCrafting([]int32{
		ItemStick, ItemStick, ItemStick,
		ItemStick, 334, ItemStick,
		ItemStick, ItemStick, ItemStick,
	}, 3)
	if !ok || frame != (ItemStack{ItemID: ItemFrame, Count: 1}) {
		t.Fatalf("item frame recipe = %+v, matched=%v", frame, ok)
	}
	if _, ok := crafting.MatchCrafting([]int32{
		ItemStick, ItemStick, ItemStick,
		ItemStick, ItemLeatherHelmet, ItemStick,
		ItemStick, ItemStick, ItemStick,
	}, 3); ok {
		t.Fatal("item frame recipe accepted armor instead of leather")
	}

	glowFrame, ok := crafting.MatchCrafting([]int32{16105, ItemFrame, 0, 0}, 2)
	if !ok || glowFrame != (ItemStack{ItemID: ItemGlowItemFrame, Count: 1}) {
		t.Fatalf("glow item frame recipe = %+v, matched=%v", glowFrame, ok)
	}
	if _, ok := crafting.MatchCrafting([]int32{16105, ItemGlowItemFrame, 0, 0}, 2); ok {
		t.Fatal("glow item frame recipe accepted a glow frame as its base")
	}
}
