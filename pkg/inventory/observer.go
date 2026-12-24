package inventory

import "math"

const (
	ItemObserver      int32 = 19708
	ObserverStateBase int32 = 68500
)

// ObserverFacing shares the six directions used by piston block states.
type ObserverFacing = PistonFacing

func ObserverBlockState(facing ObserverFacing, powered bool) int32 {
	if facing < PistonFacingDown || facing > PistonFacingEast {
		return 0
	}
	state := ObserverStateBase + int32(facing)*2
	if powered {
		state++
	}
	return state
}

func ObserverStateProperties(state int32) (facing ObserverFacing, powered, ok bool) {
	offset := state - ObserverStateBase
	if offset < 0 || offset >= 12 {
		return 0, false, false
	}
	return ObserverFacing(offset / 2), offset%2 == 1, true
}

func ObserverPlacementState(yaw, pitch float64) int32 {
	if math.IsNaN(yaw) || math.IsInf(yaw, 0) || math.IsNaN(pitch) || math.IsInf(pitch, 0) {
		return 0
	}
	state := PistonPlacementState(ItemPiston, yaw, pitch)
	_, facing, ok := PistonStateProperties(state)
	if !ok {
		return 0
	}
	return ObserverBlockState(facing, false)
}

func observerFacingName(facing ObserverFacing) string {
	return [...]string{"down", "up", "north", "south", "west", "east"}[facing]
}

func init() {
	definition := ExtendedBlockDefinition{
		RuntimeID: ItemObserver, Name: "minecraft:observer", TextureTop: "observer_side",
		TextureBottom: "observer_side", TextureSide: "observer_side", TextureItem: "observer_front",
		Category: CreativeRedstone, Hardness: 3, HarvestTool: ToolPickaxe,
		RequiresHarvestTool: true, DropRuntimeID: ItemObserver,
	}
	extendedBlockDefinitions = append(extendedBlockDefinitions, definition)
	extendedBlockByID[ItemObserver] = definition
	extendedBlockByName[definition.Name] = definition
	extendedBlockDisplayNames[definition.Name] = "侦测器"
	for facing := PistonFacingDown; facing <= PistonFacingEast; facing++ {
		for _, powered := range []bool{false, true} {
			state := ObserverBlockState(facing, powered)
			stateDefinition := definition
			stateDefinition.RuntimeID = state
			extendedBlockByID[state] = stateDefinition
		}
	}
}
