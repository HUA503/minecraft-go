package inventory

import "testing"

func TestLanternCatalogTexturesAndBlockStates(t *testing.T) {
	want := []struct {
		id      int32
		name    string
		texture string
	}{
		{ItemLantern, "minecraft:lantern", "lantern"},
		{ItemSoulLantern, "minecraft:soul_lantern", "soul_lantern"},
		{ItemCopperLantern, "minecraft:copper_lantern", "copper_lantern"},
	}
	for _, test := range want {
		definition, ok := ExtendedBlockByID(test.id)
		if !ok || definition.Name != test.name || definition.TextureItem != test.texture || definition.Category != CreativeFunctional {
			t.Errorf("lantern %s registry definition = %+v, present=%v", test.name, definition, ok)
		}
		matches := SearchCreativeCatalog(CreativeFunctional, test.name)
		if len(matches) != 1 || matches[0].ID != test.id {
			t.Errorf("lantern %s catalog mapping = %+v", test.name, matches)
		}
		for _, hanging := range []bool{false, true} {
			for _, waterlogged := range []bool{false, true} {
				state := LanternBlockState(test.id, hanging, waterlogged)
				gotID, gotHanging, gotWaterlogged, valid := LanternStateProperties(state)
				if !valid || gotID != test.id || gotHanging != hanging || gotWaterlogged != waterlogged || BlockItemForState(state) != test.id {
					t.Errorf("lantern state %d properties=(%d,%v,%v,%v)", state, gotID, gotHanging, gotWaterlogged, valid)
				}
				name, properties, valid := BlockStateNBT(state)
				if !valid || name != test.name {
					t.Errorf("lantern state %d NBT identity=(%q,%v)", state, name, valid)
					continue
				}
				decoded, valid := BlockStateFromNBT(name, properties)
				if !valid || decoded != state {
					t.Errorf("lantern state %d NBT round trip=(%d,%v), properties=%v", state, decoded, valid, properties)
				}
			}
		}
	}
}

func TestLanternModelBoxesStayInsideBlock(t *testing.T) {
	for _, hanging := range []bool{false, true} {
		boxes := LanternModelBoxes(hanging)
		if len(boxes) < 3 {
			t.Fatalf("hanging=%v has only %d model boxes", hanging, len(boxes))
		}
		for _, box := range boxes {
			if box.MinX < 0 || box.MinY < 0 || box.MinZ < 0 || box.MaxX > 1 || box.MaxY > 1 || box.MaxZ > 1 || box.MinX >= box.MaxX || box.MinY >= box.MaxY || box.MinZ >= box.MaxZ {
				t.Errorf("hanging=%v has out-of-bounds model box %+v", hanging, box)
			}
		}
	}
}
