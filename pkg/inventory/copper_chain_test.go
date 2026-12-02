package inventory

import "testing"

func TestCopperChainCatalogAxisAndNBT(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemCopperChain)
	if !ok || definition.Name != "minecraft:copper_chain" || definition.TextureSide != "copper_chain" || definition.Category != CreativeFunctional || !definition.RequiresHarvestTool || definition.DropRuntimeID != ItemCopperChain {
		t.Fatalf("copper chain definition = %+v, present=%v", definition, ok)
	}
	matches := SearchCreativeCatalog(CreativeFunctional, "minecraft:copper_chain")
	if len(matches) != 1 || matches[0].ID != ItemCopperChain {
		t.Fatalf("copper chain creative catalog = %+v", matches)
	}
	for axis := 0; axis <= 2; axis++ {
		state, valid := CopperChainBlockState(axis)
		gotAxis, stateValid := CopperChainStateProperties(state)
		boxes, shapeValid := CopperChainModelBoxes(state)
		if !valid || !stateValid || gotAxis != axis || !shapeValid || len(boxes) != 1 || BlockItemForState(state) != ItemCopperChain {
			t.Errorf("axis %d copper chain state=%d decoded=(%d,%v) shape=%v", axis, state, gotAxis, stateValid, shapeValid)
		}
		name, props, nbtValid := BlockStateNBT(state)
		if !nbtValid || name != "minecraft:copper_chain" {
			t.Errorf("axis %d NBT identity=(%q,%v)", axis, name, nbtValid)
			continue
		}
		decoded, decodeValid := BlockStateFromNBT(name, props)
		if !decodeValid || decoded != state {
			t.Errorf("axis %d NBT round trip=(%d,%v) properties=%v", axis, decoded, decodeValid, props)
		}
	}
	for _, face := range [][3]int32{{0, 1, 0}, {0, -1, 0}, {1, 0, 0}, {-1, 0, 0}, {0, 0, 1}, {0, 0, -1}} {
		state, valid := CopperChainPlacementState(ItemCopperChain, face[0], face[1], face[2])
		axis, axisValid := CopperChainStateProperties(state)
		if !valid || !axisValid || (face[1] != 0 && axis != 0) || (face[0] != 0 && axis != 1) || (face[2] != 0 && axis != 2) {
			t.Errorf("face %v copper chain placement state=(%d,%v), axis=(%d,%v)", face, state, valid, axis, axisValid)
		}
	}
	if _, valid := CopperChainPlacementState(ItemLantern, 0, 1, 0); valid {
		t.Fatal("non-chain item produced copper-chain placement state")
	}
}
