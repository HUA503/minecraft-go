package inventory

import "math"

func init() {
	extendedBlockDisplayNames["minecraft:loom"] = "织布机"
}

const (
	ItemLoom      int32 = 16624
	LoomStateBase int32 = 67500
)

const (
	LoomFacingNorth = iota
	LoomFacingEast
	LoomFacingSouth
	LoomFacingWest
)

func LoomBlockState(facing int) int32 {
	if facing < LoomFacingNorth || facing > LoomFacingWest {
		return 0
	}
	return LoomStateBase + int32(facing)
}

func LoomStateProperties(state int32) (facing int, ok bool) {
	offset := state - LoomStateBase
	if offset < 0 || offset > LoomFacingWest {
		return 0, false
	}
	return int(offset), true
}

// LoomPlacementState points the loom's front face toward the player.
func LoomPlacementState(yaw float64) int32 {
	angle := math.Mod(yaw, 360)
	if angle < 0 {
		angle += 360
	}
	yawQuarter := int(math.Floor((angle+45)/90)) % 4
	return LoomBlockState((4 - yawQuarter) % 4)
}

func loomBlockDefinition() ExtendedBlockDefinition {
	return ExtendedBlockDefinition{
		RuntimeID: ItemLoom, Name: "minecraft:loom",
		TextureTop: "loom_top", TextureBottom: "loom_bottom", TextureSide: "loom_side", TextureItem: "loom_front",
		Category: CreativeFunctional, Hardness: 2.5, HarvestTool: ToolAxe, DropRuntimeID: ItemLoom,
	}
}
