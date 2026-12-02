package inventory

const CopperChainStateBase int32 = 51100

func copperChainDefinition() ExtendedBlockDefinition {
	const name = "minecraft:copper_chain"
	extendedBlockDisplayNames[name] = "铜链"
	return ExtendedBlockDefinition{
		RuntimeID: ItemCopperChain, Name: name,
		TextureTop: "copper_chain", TextureBottom: "copper_chain", TextureSide: "copper_chain",
		Category: CreativeFunctional, Hardness: 5, HarvestTool: ToolPickaxe,
		RequiresHarvestTool: true, DropRuntimeID: ItemCopperChain,
	}
}

func CopperChainBlockState(axis int) (int32, bool) {
	if axis < 0 || axis > 2 {
		return 0, false
	}
	if axis == 0 {
		return ItemCopperChain, true
	}
	return CopperChainStateBase + int32(axis-1), true
}

func CopperChainStateProperties(blockID int32) (axis int, ok bool) {
	if blockID == ItemCopperChain {
		return 0, true
	}
	if blockID < CopperChainStateBase || blockID > CopperChainStateBase+1 {
		return 0, false
	}
	return int(blockID-CopperChainStateBase) + 1, true
}

func CopperChainPlacementState(itemID, faceX, faceY, faceZ int32) (int32, bool) {
	if itemID != ItemCopperChain {
		return 0, false
	}
	axis := 2
	if faceY != 0 {
		axis = 0
	} else if faceX != 0 {
		axis = 1
	} else if faceZ == 0 {
		return 0, false
	}
	return CopperChainBlockState(axis)
}

func CopperChainModelBoxes(blockID int32) ([]BlockBox, bool) {
	axis, ok := CopperChainStateProperties(blockID)
	if !ok {
		return nil, false
	}
	const min, max = float32(6.5 / 16), float32(9.5 / 16)
	switch axis {
	case 0:
		return []BlockBox{{MinX: min, MinY: 0, MinZ: min, MaxX: max, MaxY: 1, MaxZ: max}}, true
	case 1:
		return []BlockBox{{MinX: 0, MinY: min, MinZ: min, MaxX: 1, MaxY: max, MaxZ: max}}, true
	default:
		return []BlockBox{{MinX: min, MinY: min, MinZ: 0, MaxX: max, MaxY: max, MaxZ: 1}}, true
	}
}
