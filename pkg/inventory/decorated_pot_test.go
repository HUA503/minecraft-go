package inventory

import "testing"

func TestDecoratedPotRegistryShapeCatalogAndRecipe(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemDecoratedPot)
	if !ok || definition.Name != "minecraft:decorated_pot" || definition.Category != CreativeFunctional || definition.DropRuntimeID != ItemDecoratedPot {
		t.Fatalf("decorated pot definition=%+v valid=%v", definition, ok)
	}
	if !IsPlaceableBlock(ItemDecoratedPot) || BlockItemForState(ItemDecoratedPot) != ItemDecoratedPot {
		t.Fatal("decorated pot is not a placeable self-dropping block")
	}
	if name, props, ok := BlockStateNBT(ItemDecoratedPot); !ok || name != "minecraft:decorated_pot" || len(props) != 0 {
		t.Fatalf("decorated pot state=(%q,%v,%v)", name, props, ok)
	}
	boxes, ok := BlockCollisionBoxes(ItemDecoratedPot)
	if !ok || len(boxes) != 1 || boxes[0].MinX != 1.0/16 || boxes[0].MaxX != 15.0/16 || boxes[0].MaxY != 1 {
		t.Fatalf("decorated pot model shape=%+v valid=%v", boxes, ok)
	}
	found := false
	for _, item := range CreativeCatalog(CreativeFunctional) {
		found = found || item.ID == ItemDecoratedPot
	}
	if !found {
		t.Fatal("decorated pot missing from Functional creative catalog")
	}
	grid := []int32{ItemAir, ItemBrick, ItemAir, ItemBrick, ItemAir, ItemBrick, ItemAir, ItemBrick, ItemAir}
	if got, ok := NewCraftingManager().MatchCrafting(grid, 3); !ok || got != (ItemStack{ItemID: ItemDecoratedPot, Count: 1}) {
		t.Fatalf("decorated pot recipe=(%+v,%v)", got, ok)
	}
}
