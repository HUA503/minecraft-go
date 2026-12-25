package inventory

import "math"

const (
	ItemDispenser      int32 = 19709
	DispenserStateBase int32 = 68600
)

type DispenserFacing = PistonFacing

func DispenserBlockState(facing DispenserFacing, triggered bool) int32 {
	if facing < PistonFacingDown || facing > PistonFacingEast {
		return 0
	}
	state := DispenserStateBase + int32(facing)*2
	if triggered {
		state++
	}
	return state
}

func DispenserStateProperties(state int32) (facing DispenserFacing, triggered, ok bool) {
	offset := state - DispenserStateBase
	if offset < 0 || offset >= 12 {
		return 0, false, false
	}
	return DispenserFacing(offset / 2), offset%2 == 1, true
}

func IsDispenserBlock(state int32) bool {
	if state == ItemDispenser {
		return true
	}
	_, _, ok := DispenserStateProperties(state)
	return ok
}

func DispenserPlacementState(yaw, pitch float64) int32 {
	if math.IsNaN(yaw) || math.IsInf(yaw, 0) || math.IsNaN(pitch) || math.IsInf(pitch, 0) {
		return 0
	}
	state := PistonPlacementState(ItemPiston, yaw, pitch)
	_, facing, ok := PistonStateProperties(state)
	if !ok {
		return 0
	}
	return DispenserBlockState(facing, false)
}

func init() {
	definition := ExtendedBlockDefinition{
		RuntimeID: ItemDispenser, Name: "minecraft:dispenser", TextureTop: "furnace_top",
		TextureBottom: "furnace_top", TextureSide: "furnace_side", TextureItem: "dispenser_front",
		Category: CreativeRedstone, Hardness: 3.5, HarvestTool: ToolPickaxe,
		RequiresHarvestTool: true, DropRuntimeID: ItemDispenser,
	}
	extendedBlockDefinitions = append(extendedBlockDefinitions, definition)
	extendedBlockByID[ItemDispenser] = definition
	extendedBlockByName[definition.Name] = definition
	extendedBlockDisplayNames[definition.Name] = "发射器"
	for facing := PistonFacingDown; facing <= PistonFacingEast; facing++ {
		for _, triggered := range []bool{false, true} {
			state := DispenserBlockState(facing, triggered)
			stateDefinition := definition
			stateDefinition.RuntimeID = state
			extendedBlockByID[state] = stateDefinition
		}
	}
}
