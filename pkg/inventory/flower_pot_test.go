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

func TestPottedPlantRegistryAndPersistenceRoundTrip(t *testing.T) {
	if len(pottedPlantDefinitions) != 39 {
		t.Fatalf("potted plant states=%d, want 39 including poplar sapling and golden dandelion", len(pottedPlantDefinitions))
	}
	for _, definition := range pottedPlantDefinitions {
		state, ok := PottedPlantBlockState(definition.item)
		if !ok || !IsPottedPlantBlock(state) || BlockItemForState(state) != ItemFlowerPot {
			t.Fatalf("potted state for item %d: state=%d valid=%v", definition.item, state, ok)
		}
		want := "minecraft:potted_" + definition.name
		name, properties, ok := BlockStateNBT(state)
		if !ok || name != want || len(properties) != 0 {
			t.Fatalf("BlockStateNBT(%d)=(%q,%v,%v), want %q", state, name, properties, ok, want)
		}
		decoded, ok := BlockStateFromNBT(name, properties)
		if !ok || decoded != state {
			t.Fatalf("BlockStateFromNBT(%q)=(%d,%v), want %d", name, decoded, ok, state)
		}
		if boxes, ok := BlockCollisionBoxes(state); !ok || len(boxes) != 5 {
			t.Fatalf("potted collision boxes=(%v,%v)", boxes, ok)
		}
	}
	if _, ok := PottedPlantBlockState(ItemLargeFern); ok {
		t.Fatal("large fern is not a pottable item; Java's potted fern uses the fern item")
	}
}
