package inventory

import "math"

const (
	ItemAnvil        int32 = 17800
	ItemChippedAnvil int32 = 17801
	ItemDamagedAnvil int32 = 17802
	AnvilStateBase   int32 = 68100
)

func IsAnvilItem(id int32) bool { return id >= ItemAnvil && id <= ItemDamagedAnvil }

func AnvilBlockState(itemID int32, facing int) int32 {
	if !IsAnvilItem(itemID) || facing < 0 || facing > 3 {
		return 0
	}
	return AnvilStateBase + (itemID-ItemAnvil)*4 + int32(facing)
}

func AnvilStateProperties(state int32) (itemID int32, facing int, ok bool) {
	offset := state - AnvilStateBase
	if offset < 0 || offset >= 12 {
		return 0, 0, false
	}
	return ItemAnvil + offset/4, int(offset % 4), true
}

func AnvilPlacementState(itemID int32, yaw float64) int32 {
	angle := math.Mod(yaw, 360)
	if angle < 0 {
		angle += 360
	}
	quarter := int(math.Floor((angle+45)/90)) % 4
	return AnvilBlockState(itemID, (4-quarter)%4)
}

func AnvilModelBoxes(state int32) ([]BlockBox, bool) {
	_, facing, ok := AnvilStateProperties(state)
	if !ok {
		return nil, false
	}
	boxes := [...]BlockBox{
		{MinX: 2.0 / 16, MinY: 0, MinZ: 2.0 / 16, MaxX: 14.0 / 16, MaxY: 4.0 / 16, MaxZ: 14.0 / 16},
		{MinX: 4.0 / 16, MinY: 4.0 / 16, MinZ: 3.0 / 16, MaxX: 12.0 / 16, MaxY: 5.0 / 16, MaxZ: 13.0 / 16},
		{MinX: 6.0 / 16, MinY: 5.0 / 16, MinZ: 4.0 / 16, MaxX: 10.0 / 16, MaxY: 10.0 / 16, MaxZ: 12.0 / 16},
		{MinX: 3.0 / 16, MinY: 10.0 / 16, MinZ: 0, MaxX: 13.0 / 16, MaxY: 1, MaxZ: 1},
	}
	for i := range boxes {
		boxes[i] = rotateBlockBox(boxes[i], 0, facing*90)
	}
	return boxes[:], true
}

func anvilDefinitions() []ExtendedBlockDefinition {
	return []ExtendedBlockDefinition{
		{RuntimeID: ItemAnvil, Name: "minecraft:anvil", TextureTop: "anvil_top", TextureBottom: "anvil", TextureSide: "anvil", TextureItem: "anvil", Category: CreativeFunctional, Hardness: 5, HarvestTool: ToolPickaxe, DropRuntimeID: ItemAnvil},
		{RuntimeID: ItemChippedAnvil, Name: "minecraft:chipped_anvil", TextureTop: "chipped_anvil_top", TextureBottom: "anvil", TextureSide: "anvil", TextureItem: "anvil", Category: CreativeFunctional, Hardness: 5, HarvestTool: ToolPickaxe, DropRuntimeID: ItemChippedAnvil},
		{RuntimeID: ItemDamagedAnvil, Name: "minecraft:damaged_anvil", TextureTop: "damaged_anvil_top", TextureBottom: "anvil", TextureSide: "anvil", TextureItem: "anvil", Category: CreativeFunctional, Hardness: 5, HarvestTool: ToolPickaxe, DropRuntimeID: ItemDamagedAnvil},
	}
}
