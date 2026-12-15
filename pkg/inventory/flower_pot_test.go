package inventory

import "testing"

func TestFlowerPotCatalogBlockStateAndShape(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemFlowerPot)
	if !ok || definition.Name != "minecraft:flower_pot" || definition.TextureItem != "flower_pot" || definition.Category != CreativeFunctional || definition.DropRuntimeID != ItemFlowerPot {
		t.Fatalf("flower pot definition=%+v valid=%v", definition, ok)
	}
	if !IsPlaceableBlock(ItemFlowerPot) {
		t.Fatal("flower pot is not placeable")
	}
	if got, ok := ItemRegistryName(ItemFlowerPot); !ok || got != "minecraft:flower_pot" {
		t.Fatalf("registry name=(%q,%v)", got, ok)
	}
	if name, properties, ok := BlockStateNBT(ItemFlowerPot); !ok || name != "minecraft:flower_pot" || len(properties) != 0 {
		t.Fatalf("block state NBT=(%q,%v,%v)", name, properties, ok)
	}
	boxes, ok := BlockCollisionBoxes(ItemFlowerPot)
	if !ok || len(boxes) != 5 {
		t.Fatalf("flower pot model boxes=%v valid=%v, want five open-shell pieces", boxes, ok)
	}
	for _, box := range boxes {
		if box.MinX < 5.0/16 || box.MaxX > 11.0/16 || box.MaxY > 6.0/16 {
			t.Fatalf("flower pot geometry outside vanilla shell bounds: %+v", box)
		}
	}
	for _, item := range CreativeCatalog(CreativeFunctional) {
		if item.ID == ItemFlowerPot {
			return
		}
	}
	t.Fatal("flower pot is absent from Functional creative tab")
}

func TestFlowerPotCraftingRecipe(t *testing.T) {
	grid := []int32{
		ItemAir, ItemBrick, ItemAir,
		ItemBrick, ItemAir, ItemBrick,
		ItemAir, ItemAir, ItemAir,
	}
	if got, ok := NewCraftingManager().MatchCrafting(grid, 3); !ok || got != (ItemStack{ItemID: ItemFlowerPot, Count: 1}) {
		t.Fatalf("flower pot crafting result=(%+v,%v)", got, ok)
	}
}
