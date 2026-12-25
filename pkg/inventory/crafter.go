package inventory

import "math"

const (
	ItemCrafter      int32 = 19711
	ItemDropper      int32 = 153 // Legacy vanilla registry ID already used by the creative catalog.
	CrafterStateBase int32 = 68700
)

type CrafterFacing = PistonFacing

func CrafterBlockState(facing CrafterFacing, triggered bool) int32 {
	if facing < PistonFacingDown || facing > PistonFacingEast {
		return 0
	}
	state := CrafterStateBase + int32(facing)*2
	if triggered {
		state++
	}
	return state
}

func CrafterStateProperties(state int32) (facing CrafterFacing, triggered, ok bool) {
	offset := state - CrafterStateBase
	if offset < 0 || offset >= 12 {
		return 0, false, false
	}
	return CrafterFacing(offset / 2), offset%2 == 1, true
}

func CrafterPlacementState(yaw, pitch float64) int32 {
	if math.IsNaN(yaw) || math.IsInf(yaw, 0) || math.IsNaN(pitch) || math.IsInf(pitch, 0) {
		return 0
	}
	state := PistonPlacementState(ItemPiston, yaw, pitch)
	_, facing, ok := PistonStateProperties(state)
	if !ok {
		return 0
	}
	return CrafterBlockState(facing, false)
}

func init() {
	definition := ExtendedBlockDefinition{
		RuntimeID: ItemCrafter, Name: "minecraft:crafter", TextureTop: "crafter_top",
		TextureBottom: "crafter_bottom", TextureSide: "crafter_west", TextureItem: "crafter_top",
		Category: CreativeRedstone, Hardness: 3.5, HarvestTool: ToolPickaxe,
		RequiresHarvestTool: true, DropRuntimeID: ItemCrafter,
	}
	extendedBlockDefinitions = append(extendedBlockDefinitions, definition)
	extendedBlockByID[ItemCrafter] = definition
	extendedBlockByName[definition.Name] = definition
	extendedBlockDisplayNames[definition.Name] = "合成器"
	for facing := PistonFacingDown; facing <= PistonFacingEast; facing++ {
		for _, triggered := range []bool{false, true} {
			state := CrafterBlockState(facing, triggered)
			stateDefinition := definition
			stateDefinition.RuntimeID = state
			extendedBlockByID[state] = stateDefinition
		}
	}
}
