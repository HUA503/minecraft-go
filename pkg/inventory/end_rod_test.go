package inventory

import "testing"

func TestEndRodCatalogDirectionAndNBT(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemEndRod)
	if !ok || definition.Name != "minecraft:end_rod" || definition.TextureItem != "end_rod" || definition.Category != CreativeFunctional || definition.DropRuntimeID != ItemEndRod {
		t.Fatalf("end rod definition=%+v, present=%v", definition, ok)
	}
	matches := SearchCreativeCatalog(CreativeFunctional, "minecraft:end_rod")
	if len(matches) != 1 || matches[0].ID != ItemEndRod {
		t.Fatalf("end rod catalog entries=%+v", matches)
	}
	want := [6][3]int32{{0, -1, 0}, {0, 1, 0}, {0, 0, -1}, {0, 0, 1}, {-1, 0, 0}, {1, 0, 0}}
	for facing := 0; facing < 6; facing++ {
		state, valid := EndRodBlockState(facing)
		gotFacing, stateValid := EndRodStateProperties(state)
		boxes, shapeValid := EndRodModelBoxes(state)
		if !valid || !stateValid || gotFacing != facing || !shapeValid || len(boxes) != 2 || BlockItemForState(state) != ItemEndRod {
			t.Errorf("facing %d state=%d decoded=(%d,%v) shape=%v", facing, state, gotFacing, stateValid, shapeValid)
		}
		placed, placedOK := EndRodPlacementState(ItemEndRod, want[facing][0], want[facing][1], want[facing][2])
		if !placedOK || placed != state {
			t.Errorf("facing %d placement=(%d,%v), want state %d", facing, placed, placedOK, state)
		}
		name, properties, encoded := BlockStateNBT(state)
		if !encoded || name != "minecraft:end_rod" {
			t.Errorf("facing %d NBT identity=(%q,%v)", facing, name, encoded)
			continue
		}
		decoded, decodedOK := BlockStateFromNBT(name, properties)
		if !decodedOK || decoded != state {
			t.Errorf("facing %d NBT round trip=(%d,%v), properties=%v", facing, decoded, decodedOK, properties)
		}
		for _, box := range boxes {
			if box.MinX < 0 || box.MinY < 0 || box.MinZ < 0 || box.MaxX > 1 || box.MaxY > 1 || box.MaxZ > 1 || box.MinX >= box.MaxX || box.MinY >= box.MaxY || box.MinZ >= box.MaxZ {
				t.Errorf("facing %d out-of-bounds model box %+v", facing, box)
			}
		}
	}
	if _, ok := EndRodPlacementState(ItemCopperChain, 0, 1, 0); ok {
		t.Fatal("non-rod item produced an end rod placement state")
	}
}
