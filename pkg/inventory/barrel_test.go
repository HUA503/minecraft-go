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
	if name, props, valid := BlockStateNBT(ItemBarrel); !valid || name != "minecraft:barrel" || props["facing"] != "up" || props["open"] != "false" || props["waterlogged"] != "false" {
		t.Fatalf("barrel block state NBT = %q, %v, %v", name, props, valid)
	}
	if got, valid := BlockStateFromNBT("minecraft:barrel", nil); !valid || got != ItemBarrel {
		t.Fatalf("restored barrel block state = %d, %v", got, valid)
	}
	if got, valid := BlockStateFromNBT("minecraft:barrel", map[string]string{"facing": "north", "open": "true", "waterlogged": "true"}); !valid || got != BarrelBlockState(BarrelFacingNorth, true, true) {
		t.Fatalf("restored waterlogged barrel = %d, %v", got, valid)
	}
	facingNames := [...]string{"down", "up", "north", "south", "west", "east"}
	for facing := BarrelFacingDown; facing <= BarrelFacingEast; facing++ {
		for _, open := range []bool{false, true} {
			for _, waterlogged := range []bool{false, true} {
				state := BarrelBlockState(facing, open, waterlogged)
				if state == 0 || !IsPlaceableBlock(state) || !IsChestOrBarrelBlock(state) || BlockItemForState(state) != ItemBarrel {
					t.Errorf("barrel state %d is not recognized (facing=%d open=%v)", state, facing, open)
				}
				gotFacing, gotOpen, gotWaterlogged, ok := BarrelWaterloggedStateProperties(state)
				if !ok || gotFacing != facing || gotOpen != open || gotWaterlogged != waterlogged {
					t.Errorf("barrel state %d properties=(%d,%v,%v,%v)", state, gotFacing, gotOpen, gotWaterlogged, ok)
				}
				if legacyFacing, legacyOpen, legacyOK := BarrelStateProperties(state); !legacyOK || legacyFacing != facing || legacyOpen != open {
					t.Errorf("barrel state %d legacy properties=(%d,%v,%v)", state, legacyFacing, legacyOpen, legacyOK)
				}
				name, props, ok := BlockStateNBT(state)
				if !ok || name != "minecraft:barrel" || props["facing"] != facingNames[facing] || props["open"] != map[bool]string{true: "true", false: "false"}[open] || props["waterlogged"] != map[bool]string{true: "true", false: "false"}[waterlogged] {
					t.Errorf("barrel state %d NBT=(%q,%v,%v)", state, name, props, ok)
				}
				restored, ok := BlockStateFromNBT(name, props)
				if !ok || restored != state {
					t.Errorf("barrel state %d restored as %d (%v)", state, restored, ok)
				}
			}
		}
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

func TestTrappedChestRegistryCreativeAndBlockState(t *testing.T) {
	if !IsPlaceableBlock(ItemTrappedChest) || !IsChestOrBarrelBlock(ItemTrappedChest) || !IsContainerBlock(ItemTrappedChest) {
		t.Fatal("trapped chest is not registered as a placeable container")
	}
	if got := BlockItemForState(ItemTrappedChest); got != ItemTrappedChest {
		t.Fatalf("trapped chest block item = %d", got)
	}
	if name, ok := ItemRegistryName(ItemTrappedChest); !ok || name != "minecraft:trapped_chest" {
		t.Fatalf("trapped chest item registry name = %q, %t", name, ok)
	}
	if name, props, ok := BlockStateNBT(ItemTrappedChest); !ok || name != "minecraft:trapped_chest" || props["facing"] != "north" || props["type"] != "single" || props["waterlogged"] != "false" {
		t.Fatalf("trapped chest block state NBT = %q, %v, %t", name, props, ok)
	}
	if _, ok := BlockStateFromNBT("minecraft:trapped_chest", map[string]string{"facing": "up"}); ok {
		t.Fatal("unsupported trapped chest properties were accepted")
	}
	for facing := 0; facing < 4; facing++ {
		for chestType := TrappedChestTypeSingle; chestType <= TrappedChestTypeRight; chestType++ {
			for _, waterlogged := range []bool{false, true} {
				state := TrappedChestBlockState(facing, chestType, waterlogged)
				if state == 0 || BlockItemForState(state) != ItemTrappedChest || !IsPlaceableBlock(state) {
					t.Errorf("trapped chest state %d is not a placeable trapped chest", state)
				}
				name, props, ok := BlockStateNBT(state)
				restored, restoreOK := BlockStateFromNBT(name, props)
				if !ok || name != "minecraft:trapped_chest" || !restoreOK || restored != state {
					t.Errorf("trapped chest state round trip: %d -> %q %v -> %d (%v/%v)", state, name, props, restored, ok, restoreOK)
				}
			}
		}
	}
	found := false
	for _, item := range CreativeCatalog(CreativeRedstone) {
		if item.ID == ItemTrappedChest && creativeItemRegistryName(item.ID) == "minecraft:trapped_chest" {
			found = true
		}
	}
	if !found {
		t.Fatal("trapped chest missing from redstone creative tab")
	}
}

func TestBarrelPlacementFacesClickedSideOrPlayer(t *testing.T) {
	tests := []struct {
		name   string
		face   [3]int32
		yaw    float64
		facing BarrelFacing
	}{
		{"north wall", [3]int32{0, 0, -1}, 90, BarrelFacingNorth},
		{"south wall", [3]int32{0, 0, 1}, 90, BarrelFacingSouth},
		{"west wall", [3]int32{-1, 0, 0}, 90, BarrelFacingWest},
		{"east wall", [3]int32{1, 0, 0}, 90, BarrelFacingEast},
		{"floor placement", [3]int32{0, 1, 0}, 0, BarrelFacingNorth},
		{"ceiling placement", [3]int32{0, -1, 0}, 90, BarrelFacingWest},
	}
	for _, test := range tests {
		state := BarrelPlacementState(test.face[0], test.face[1], test.face[2], test.yaw)
		facing, open, ok := BarrelStateProperties(state)
		if !ok || facing != test.facing || open {
			t.Errorf("%s state=(%d,%v,%v), want facing=%d closed", test.name, facing, open, ok, test.facing)
		}
	}
	if state := BarrelPlacementState(0, 0, 0, 0); state != 0 {
		t.Fatalf("invalid placement face produced state %d", state)
	}
}
