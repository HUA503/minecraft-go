package inventory

const (
	ItemRespawnAnchor      int32 = 19703
	RespawnAnchorStateBase int32 = ItemRespawnAnchor
	RespawnAnchorMaxCharge       = 4
)

// RespawnAnchorBlockState returns the local block state for a charge value.
func RespawnAnchorBlockState(charges int) int32 {
	if charges < 0 || charges > RespawnAnchorMaxCharge {
		return 0
	}
	return RespawnAnchorStateBase + int32(charges)
}

// RespawnAnchorStateProperties decodes a local respawn-anchor block state.
func RespawnAnchorStateProperties(state int32) (charges int, ok bool) {
	charge := state - RespawnAnchorStateBase
	if charge < 0 || charge > RespawnAnchorMaxCharge {
		return 0, false
	}
	return int(charge), true
}

func init() {
	definition := ExtendedBlockDefinition{
		RuntimeID: ItemRespawnAnchor, Name: "minecraft:respawn_anchor",
		TextureTop: "respawn_anchor_top_off", TextureBottom: "respawn_anchor_bottom",
		TextureSide: "respawn_anchor_side0", TextureItem: "respawn_anchor_side0",
		Category: CreativeFunctional, Hardness: 50, HarvestTool: ToolPickaxe,
		RequiresHarvestTool: true, DropRuntimeID: ItemRespawnAnchor,
	}
	extendedBlockDefinitions = append(extendedBlockDefinitions, definition)
	extendedBlockByID[ItemRespawnAnchor] = definition
	extendedBlockByName[definition.Name] = definition
	extendedBlockDisplayNames[definition.Name] = "重生锚"
	for charge := 0; charge <= RespawnAnchorMaxCharge; charge++ {
		state := RespawnAnchorBlockState(charge)
		stateDefinition := definition
		stateDefinition.RuntimeID = state
		extendedBlockByID[state] = stateDefinition
	}
}
