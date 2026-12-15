package inventory

import "testing"

func TestChiseledBookshelfIsPlaceableAndInCreativeFunctionalTab(t *testing.T) {
	definition, ok := ExtendedBlockByName("minecraft:chiseled_bookshelf")
	if !ok {
		t.Fatal("chiseled bookshelf is missing from the block registry")
	}
	if definition.RuntimeID != ItemChiseledBookshelf || definition.DropRuntimeID != ItemChiseledBookshelf {
		t.Fatalf("chiseled bookshelf definition = %+v", definition)
	}
	if definition.TextureTop != "chiseled_bookshelf_top" || definition.TextureItem != "chiseled_bookshelf_empty" {
		t.Fatalf("chiseled bookshelf textures = top %q, item %q", definition.TextureTop, definition.TextureItem)
	}
	if got := BlockItemForState(ItemChiseledBookshelf); got != ItemChiseledBookshelf {
		t.Fatalf("placed bookshelf drops item %d, want %d", got, ItemChiseledBookshelf)
	}
	if !IsPlaceableBlock(ItemChiseledBookshelf) || GetMaxStackSize(ItemChiseledBookshelf) != 64 {
		t.Fatalf("bookshelf placeable=%v max stack=%d; want placeable with stack size 64", IsPlaceableBlock(ItemChiseledBookshelf), GetMaxStackSize(ItemChiseledBookshelf))
	}
	name, properties, ok := BlockStateNBT(ItemChiseledBookshelf)
	if !ok || name != "minecraft:chiseled_bookshelf" || len(properties) != 0 {
		t.Fatalf("block state NBT = (%q, %v, %v), want empty chiseled bookshelf palette state", name, properties, ok)
	}
	if state, ok := BlockStateFromNBT(name, properties); !ok || state != ItemChiseledBookshelf {
		t.Fatalf("block state NBT round trip = (%d, %v)", state, ok)
	}
	if got := CreativeItemDisplayName(ItemChiseledBookshelf); got != "雕纹书架" {
		t.Fatalf("creative display name = %q", got)
	}
	for _, item := range CreativeCatalog(CreativeFunctional) {
		if item.ID == ItemChiseledBookshelf {
			return
		}
	}
	t.Fatal("chiseled bookshelf is missing from the functional creative tab")
}
