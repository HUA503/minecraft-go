package inventory

import "testing"

func TestBarrelRegistryCreativeAndBlockState(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemBarrel)
	if !ok || definition.Name != "minecraft:barrel" {
		t.Fatalf("barrel definition = %+v, %v", definition, ok)
	}
	if !IsPlaceableBlock(ItemBarrel) || !IsChestOrBarrelBlock(ItemBarrel) {
		t.Fatal("barrel is not registered as a placeable storage block")
	}
	if BlockItemForState(ItemBarrel) != ItemBarrel || GetMaxStackSize(ItemBarrel) != 64 {
		t.Fatalf("barrel item mapping/stack size = %d/%d", BlockItemForState(ItemBarrel), GetMaxStackSize(ItemBarrel))
	}
	if got := ExtendedBlockItemTextureName(ItemBarrel); got != "barrel_side" {
		t.Fatalf("barrel item texture = %q", got)
	}
	if name, props, valid := BlockStateNBT(ItemBarrel); !valid || name != "minecraft:barrel" || len(props) != 0 {
		t.Fatalf("barrel block state NBT = %q, %v, %v", name, props, valid)
	}
	if got, valid := BlockStateFromNBT("minecraft:barrel", nil); !valid || got != ItemBarrel {
		t.Fatalf("restored barrel block state = %d, %v", got, valid)
	}
	for _, category := range []CreativeCategory{CreativeFunctional, CreativeRedstone} {
		found := false
		for _, item := range CreativeCatalog(category) {
			if item.ID == ItemBarrel && creativeItemRegistryName(item.ID) == "minecraft:barrel" {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("barrel missing from creative tab %d", category)
		}
	}
}
