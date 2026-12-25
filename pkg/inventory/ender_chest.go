package inventory

import "math"

const (
	ItemEnderChest        int32 = 17820
	EnderChestStateBase   int32 = 55500
	EnderChestFacingNorth       = 0
	EnderChestFacingEast        = 1
	EnderChestFacingSouth       = 2
	EnderChestFacingWest        = 3
)

// EnderChestBlockState stores horizontal facing and waterlogging. The item ID
// itself is the north-facing, dry default state.
func EnderChestBlockState(facing int, waterlogged bool) int32 {
	if facing < EnderChestFacingNorth || facing > EnderChestFacingWest {
		return 0
	}
	if facing == EnderChestFacingNorth && !waterlogged {
		return ItemEnderChest
	}
	state := EnderChestStateBase + int32(facing*2)
	if waterlogged {
		state++
	}
	return state
}

func EnderChestStateProperties(state int32) (facing int, waterlogged bool, ok bool) {
	if state == ItemEnderChest {
		return EnderChestFacingNorth, false, true
	}
	index := state - EnderChestStateBase
	if index < 0 || index >= 8 {
		return 0, false, false
	}
	return int(index / 2), index%2 != 0, true
}

// EnderChestPlacementState faces the player, like a placed vanilla ender chest.
func EnderChestPlacementState(yaw float64, waterlogged bool) int32 {
	if math.IsNaN(yaw) || math.IsInf(yaw, 0) {
		return 0
	}
	return EnderChestBlockState((int(math.Floor(yaw*4/360+0.5))+2)&3, waterlogged)
}

func init() {
	definition := ExtendedBlockDefinition{
		RuntimeID: ItemEnderChest, Name: "minecraft:ender_chest",
		TextureTop: "ender_chest", TextureBottom: "ender_chest", TextureSide: "ender_chest", TextureItem: "ender_chest",
		Category: CreativeFunctional, Hardness: 22.5, HarvestTool: ToolPickaxe, RequiresHarvestTool: true, DropRuntimeID: ItemEnderChest,
	}
	extendedBlockByID[ItemEnderChest] = definition
	extendedBlockByName[definition.Name] = definition
}
