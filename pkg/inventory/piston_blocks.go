package inventory

import "math"

const (
	ItemPiston       int32 = 19700
	ItemStickyPiston int32 = 19701

	// PistonBlockStateBase reserves twelve project-local states for the two
	// piston variants, each with Java's six-direction facing property.
	PistonBlockStateBase int32 = 68400
)

// PistonFacing follows the six direction values stored by Java block states.
type PistonFacing int

const (
	PistonFacingDown PistonFacing = iota
	PistonFacingUp
	PistonFacingNorth
	PistonFacingSouth
	PistonFacingWest
	PistonFacingEast
)

func IsPistonItem(itemID int32) bool {
	return itemID == ItemPiston || itemID == ItemStickyPiston
}

// PistonBlockState encodes a piston variant and one of Java's six facings.
// Invalid input returns zero, which is not a piston state.
func PistonBlockState(itemID int32, facing PistonFacing) int32 {
	if !IsPistonItem(itemID) || facing < PistonFacingDown || facing > PistonFacingEast {
		return 0
	}
	return PistonBlockStateBase + (itemID-ItemPiston)*6 + int32(facing)
}

// PistonStateProperties decodes a project-local piston block state.
func PistonStateProperties(state int32) (itemID int32, facing PistonFacing, ok bool) {
	offset := state - PistonBlockStateBase
	if offset < 0 || offset >= 12 {
		return 0, 0, false
	}
	return ItemPiston + offset/6, PistonFacing(offset % 6), true
}

// PistonPlacementState points the piston head toward the placer, opposite the
// direction the player's view ray points. Pitch selects vertical facings when
// the player looks at least 45 degrees above or below the horizon.
func PistonPlacementState(itemID int32, yaw, pitch float64) int32 {
	if !IsPistonItem(itemID) || math.IsNaN(yaw) || math.IsInf(yaw, 0) || math.IsNaN(pitch) || math.IsInf(pitch, 0) {
		return 0
	}
	if pitch >= 45 {
		return PistonBlockState(itemID, PistonFacingUp)
	}
	if pitch <= -45 {
		return PistonBlockState(itemID, PistonFacingDown)
	}

	angle := math.Mod(yaw, 360)
	if angle < 0 {
		angle += 360
	}
	quarter := int(math.Floor((angle+45)/90)) % 4
	facing := [...]PistonFacing{PistonFacingNorth, PistonFacingEast, PistonFacingSouth, PistonFacingWest}[quarter]
	return PistonBlockState(itemID, facing)
}

// PistonBlockDefinitions returns the two vanilla block identities and their
// bundled face textures for integration with the extended block registry.
func PistonBlockDefinitions() []ExtendedBlockDefinition {
	return []ExtendedBlockDefinition{
		{RuntimeID: ItemPiston, Name: "minecraft:piston", TextureTop: "piston_top", TextureBottom: "piston_bottom", TextureSide: "piston_side", TextureItem: "piston_top", Category: CreativeRedstone, Hardness: 1.5, HarvestTool: ToolPickaxe, DropRuntimeID: ItemPiston},
		{RuntimeID: ItemStickyPiston, Name: "minecraft:sticky_piston", TextureTop: "piston_top_sticky", TextureBottom: "piston_bottom", TextureSide: "piston_side", TextureItem: "piston_top_sticky", Category: CreativeRedstone, Hardness: 1.5, HarvestTool: ToolPickaxe, DropRuntimeID: ItemStickyPiston},
	}
}

func init() {
	for _, definition := range PistonBlockDefinitions() {
		extendedBlockDefinitions = append(extendedBlockDefinitions, definition)
		extendedBlockByID[definition.RuntimeID] = definition
		extendedBlockByName[definition.Name] = definition
	}
	extendedBlockDisplayNames["minecraft:piston"] = "活塞"
	extendedBlockDisplayNames["minecraft:sticky_piston"] = "粘性活塞"
}

func pistonFacingName(facing PistonFacing) string {
	if facing < PistonFacingDown || facing > PistonFacingEast {
		return ""
	}
	return [...]string{"down", "up", "north", "south", "west", "east"}[facing]
}

func parsePistonFacing(value string) (PistonFacing, bool) {
	switch value {
	case "down":
		return PistonFacingDown, true
	case "up":
		return PistonFacingUp, true
	case "north":
		return PistonFacingNorth, true
	case "south":
		return PistonFacingSouth, true
	case "west":
		return PistonFacingWest, true
	case "east":
		return PistonFacingEast, true
	default:
		return 0, false
	}
}
