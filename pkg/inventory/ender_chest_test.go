package inventory

import "testing"

func TestEnderChestRegistryAndStateRoundTrip(t *testing.T) {
	definition, ok := ModernCreativeItemByID(ItemEnderChest)
	if !ok || definition.Name != "minecraft:ender_chest" || definition.Category != CreativeFunctional || definition.MaxStack != 64 {
		t.Fatalf("ender chest creative definition = %+v, %v", definition, ok)
	}
	if !IsPlaceableBlock(ItemEnderChest) || GetMaxStackSize(ItemEnderChest) != 64 {
		t.Fatal("ender chest is not registered as a placeable block")
	}
	if IsOpaqueFullBlock(ItemEnderChest) {
		t.Fatal("ender chest must not occlude neighboring faces like a full cube")
	}
	boxes, valid := BlockCollisionBoxes(ItemEnderChest)
	if !valid || len(boxes) != 1 || boxes[0].MaxY != 14.0/16 {
		t.Fatalf("ender chest collision/model boxes = %+v, valid=%v", boxes, valid)
	}
	for facing := 0; facing < 4; facing++ {
		for _, waterlogged := range []bool{false, true} {
			state := EnderChestBlockState(facing, waterlogged)
			gotFacing, gotWaterlogged, valid := EnderChestStateProperties(state)
			if !valid || gotFacing != facing || gotWaterlogged != waterlogged || BlockItemForState(state) != ItemEnderChest {
				t.Fatalf("state %d properties = %d,%t,%t", state, gotFacing, gotWaterlogged, valid)
			}
			name, props, valid := BlockStateNBT(state)
			if !valid || name != "minecraft:ender_chest" {
				t.Fatalf("state NBT = %s %v %t", name, props, valid)
			}
			restored, valid := BlockStateFromNBT(name, props)
			if !valid || restored != state {
				t.Fatalf("state roundtrip = %d,%t; want %d", restored, valid, state)
			}
		}
	}
	if EnderChestPlacementState(0, true) != EnderChestBlockState(2, true) {
		t.Fatal("placement state does not face the placer")
	}
}
