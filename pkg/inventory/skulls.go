package inventory

// Skull items use stable project-local IDs. Their block states occupy a
// separate range so each of the seven head variants can preserve floor
// rotation and wall facing through saves.
const (
	FirstSkullItem   int32 = 31000
	FirstSkullState  int32 = 32000
	SkullStateStride int32 = 32
)

const (
	ItemSkeletonSkull = FirstSkullItem + iota
	ItemWitherSkeletonSkull
	ItemPlayerHead
	ItemZombieHead
	ItemCreeperHead
	ItemPiglinHead
	ItemDragonHead
)

type SkullDefinition struct {
	ItemID                 int32
	Name, Display, Texture string
}

var skullDefinitions = [...]SkullDefinition{
	{ItemSkeletonSkull, "minecraft:skeleton_skull", "骷髅头颅", "entity/skeleton/skeleton.png"},
	{ItemWitherSkeletonSkull, "minecraft:wither_skeleton_skull", "凋灵骷髅头颅", "entity/skeleton/wither_skeleton.png"},
	{ItemPlayerHead, "minecraft:player_head", "玩家头颅", "entity/player/wide/steve.png"},
	{ItemZombieHead, "minecraft:zombie_head", "僵尸头颅", "entity/zombie/zombie.png"},
	{ItemCreeperHead, "minecraft:creeper_head", "苦力怕头颅", "entity/creeper/creeper.png"},
	{ItemPiglinHead, "minecraft:piglin_head", "猪灵头颅", "entity/piglin/piglin.png"},
	{ItemDragonHead, "minecraft:dragon_head", "末影龙头颅", "entity/enderdragon/dragon.png"},
}

// SkullBlockState returns a supported floor (rotation 0..15) or wall
// (facing north/east/south/west) state for a skull item.
func SkullBlockState(itemID int32, wall bool, orientation int) int32 {
	index := itemID - FirstSkullItem
	if index < 0 || index >= int32(len(skullDefinitions)) {
		return 0
	}
	if wall {
		if orientation < 0 || orientation > 3 {
			return 0
		}
		return FirstSkullState + index*SkullStateStride + 16 + int32(orientation)
	}
	if orientation < 0 || orientation > 15 {
		return 0
	}
	return FirstSkullState + index*SkullStateStride + int32(orientation)
}

// SkullStateProperties decodes a local skull block state.
func SkullStateProperties(state int32) (itemID int32, wall bool, orientation int, ok bool) {
	index := (state - FirstSkullState) / SkullStateStride
	variant := (state - FirstSkullState) % SkullStateStride
	if state < FirstSkullState || index < 0 || index >= int32(len(skullDefinitions)) {
		return 0, false, 0, false
	}
	if variant < 16 {
		return FirstSkullItem + index, false, int(variant), true
	}
	if variant >= 16 && variant < 20 {
		return FirstSkullItem + index, true, int(variant - 16), true
	}
	return 0, false, 0, false
}

func SkullDefinitionByItem(itemID int32) (SkullDefinition, bool) {
	index := itemID - FirstSkullItem
	if index < 0 || index >= int32(len(skullDefinitions)) {
		return SkullDefinition{}, false
	}
	return skullDefinitions[index], true
}

func SkullDefinitions() []SkullDefinition {
	return append([]SkullDefinition(nil), skullDefinitions[:]...)
}

// SkullPlacementState chooses a floor rotation for top/bottom clicks and a
// cardinal wall-facing state for side clicks. yaw is the player's facing.
func SkullPlacementState(itemID int32, faceX, faceY, faceZ int32, yaw float64) (int32, bool) {
	if _, ok := SkullDefinitionByItem(itemID); !ok {
		return 0, false
	}
	if faceY != 0 {
		rotation := int((yaw+11.25)/22.5) & 15
		return SkullBlockState(itemID, false, rotation), true
	}
	if faceX == 0 && faceZ == 0 {
		return 0, false
	}
	// The wall skull faces out from the supporting block, in the clicked-face direction.
	facing := 0
	if faceX > 0 {
		facing = 1
	} else if faceX < 0 {
		facing = 3
	} else if faceZ > 0 {
		facing = 2
	} else {
		facing = 0
	}
	return SkullBlockState(itemID, true, facing), true
}
