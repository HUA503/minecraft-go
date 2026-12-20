package inventory

import "testing"

func TestAnvilStatesPreserveVariantFacingAndShape(t *testing.T) {
	for itemID := ItemAnvil; itemID <= ItemDamagedAnvil; itemID++ {
		definition, ok := ExtendedBlockByID(itemID)
		if !ok || !IsPlaceableBlock(itemID) {
			t.Fatalf("anvil item %d is not registered/placeable", itemID)
		}
		for facing := 0; facing < 4; facing++ {
			state := AnvilBlockState(itemID, facing)
			gotItem, gotFacing, ok := AnvilStateProperties(state)
			if !ok || gotItem != itemID || gotFacing != facing || BlockItemForState(state) != itemID || BlockTextureForState(state) != itemID {
				t.Fatalf("state %d decoded as item=%d facing=%d ok=%v", state, gotItem, gotFacing, ok)
			}
			name, props, ok := BlockStateNBT(state)
			if !ok || props["facing"] != [...]string{"north", "east", "south", "west"}[facing] {
				t.Fatalf("NBT for state %d = %q %v %v", state, name, props, ok)
			}
			decoded, ok := BlockStateFromNBT(name, props)
			if !ok || decoded != state {
				t.Fatalf("NBT round trip = %d,%v, want %d", decoded, ok, state)
			}
			boxes, ok := BlockCollisionBoxes(state)
			if !ok || len(boxes) != 3 {
				t.Fatalf("anvil boxes = %v,%v", boxes, ok)
			}
		}
		if definition.TextureTop == "" || definition.TextureSide != "anvil" {
			t.Fatalf("bad anvil texture definition: %+v", definition)
		}
	}
}
