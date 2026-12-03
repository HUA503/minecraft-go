package inventory

import "testing"

func TestNetherVineCatalogStatesAndTextures(t *testing.T) {
	for _, item := range []int32{ItemWeepingVines, ItemTwistingVines} {
		items := SearchCreativeCatalog(CreativeNatural, ItemRegistryNameMustForTest(item))
		if len(items) != 1 || items[0].ID != item || !IsPlaceableBlock(item) {
			t.Fatalf("item %d catalog=%+v placeable=%v", item, items, IsPlaceableBlock(item))
		}
		for _, head := range []bool{false, true} {
			state := NetherVineState(item, head)
			gotItem, gotHead, ok := NetherVineItem(state)
			if !ok || gotItem != item || gotHead != head || BlockItemForState(state) != item || !IsClimbableBlock(state) {
				t.Fatalf("state %d decoded=(%d,%v,%v)", state, gotItem, gotHead, ok)
			}
			if _, hasShape := BlockCollisionBoxes(state); !hasShape {
				t.Fatalf("state %d should have a non-colliding shape", state)
			}
			name, props, ok := BlockStateNBT(state)
			if !ok {
				t.Fatalf("state %d has no NBT mapping", state)
			}
			decoded, ok := BlockStateFromNBT(name, props)
			if !ok || decoded != state {
				t.Fatalf("state %d round trip=(%d,%v), NBT=%s%v", state, decoded, ok, name, props)
			}
			wantTexture := item
			if !head && item == ItemWeepingVines {
				wantTexture = WeepingVinesPlantTextureID
			} else if !head {
				wantTexture = TwistingVinesPlantTextureID
			}
			if got := BlockTextureForState(state); got != wantTexture {
				t.Errorf("state %d texture=%d, want %d", state, got, wantTexture)
			}
		}
	}
}

func ItemRegistryNameMustForTest(id int32) string {
	name, ok := ItemRegistryName(id)
	if !ok {
		panic("missing registry name")
	}
	return name
}
