package inventory

import "testing"

func TestScaffoldingStateRegistryAndGeometry(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemScaffolding)
	if !ok || definition.Name != "minecraft:scaffolding" || definition.Category != CreativeFunctional || definition.DropRuntimeID != ItemScaffolding {
		t.Fatalf("scaffolding definition = %+v, present=%v", definition, ok)
	}
	if !IsPlaceableBlock(ItemScaffolding) || !IsClimbableBlock(ItemScaffolding) {
		t.Fatal("scaffolding is not placeable and climbable")
	}
	if got := SearchCreativeCatalog(CreativeFunctional, "minecraft:scaffolding"); len(got) != 1 || got[0].ID != ItemScaffolding {
		t.Fatalf("functional tab scaffolding search = %#v", got)
	}
	crafting := NewCraftingManager()
	pattern := []int32{ItemBamboo, ItemString, ItemBamboo, ItemBamboo, ItemAir, ItemBamboo, ItemBamboo, ItemAir, ItemBamboo}
	if output, matched := crafting.MatchCrafting(pattern, 3); !matched || output != (ItemStack{ItemID: ItemScaffolding, Count: 6}) {
		t.Fatalf("scaffolding recipe=(%+v,%v)", output, matched)
	}
	for distance := 0; distance <= 7; distance++ {
		for _, bottom := range []bool{false, true} {
			for _, waterlogged := range []bool{false, true} {
				state := ScaffoldingState(distance, bottom, waterlogged)
				gotDistance, gotBottom, gotWaterlogged, valid := ScaffoldingStateProperties(state)
				if !valid || gotDistance != distance || gotBottom != bottom || gotWaterlogged != waterlogged {
					t.Fatalf("state %d properties=(%d,%v,%v,%v), want (%d,%v,%v,true)", state, gotDistance, gotBottom, gotWaterlogged, valid, distance, bottom, waterlogged)
				}
				name, properties, valid := BlockStateNBT(state)
				if !valid || name != "minecraft:scaffolding" {
					t.Fatalf("state %d NBT=(%q,%v,%v)", state, name, properties, valid)
				}
				restored, valid := BlockStateFromNBT(name, properties)
				if !valid || restored != state {
					t.Fatalf("state %d restored=(%d,%v)", state, restored, valid)
				}
			}
		}
	}
	if boxes := ScaffoldingCollisionBoxes(); len(boxes) != 1 || boxes[0].MinY != 14.0/16 {
		t.Fatalf("scaffolding collision boxes = %+v", boxes)
	}
}
