package inventory

import "math"

const (
	ItemPiston       int32 = 19700
	ItemStickyPiston int32 = 19701
	ItemPistonHead   int32 = 19702

	// PistonBlockStateBase reserves 24 project-local states for two piston
	// variants, six facings, and the extended property.
	PistonBlockStateBase int32 = 68400
	PistonHeadStateBase  int32 = 68424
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
	return PistonBlockStateExtended(itemID, facing, false)
}

// PistonBlockStateExtended encodes a piston variant, facing, and extension.
func PistonBlockStateExtended(itemID int32, facing PistonFacing, extended bool) int32 {
	if !IsPistonItem(itemID) || facing < PistonFacingDown || facing > PistonFacingEast {
		return 0
	}
	index := (itemID-ItemPiston)*12 + int32(facing)*2
	if extended {
		index++
	}
	return PistonBlockStateBase + index
}

// PistonStateProperties decodes a project-local piston block state.
func PistonStateProperties(state int32) (itemID int32, facing PistonFacing, ok bool) {
	itemID, facing, _, ok = PistonStatePropertiesExtended(state)
	return itemID, facing, ok
}

// PistonStatePropertiesExtended decodes the variant, facing and extension.
func PistonStatePropertiesExtended(state int32) (itemID int32, facing PistonFacing, extended bool, ok bool) {
	offset := state - PistonBlockStateBase
	if offset < 0 || offset >= 24 {
		return 0, 0, false, false
	}
	return ItemPiston + offset/12, PistonFacing((offset % 12) / 2), offset%2 == 1, true
}

// PistonHeadBlockState encodes a piston head's facing, sticky type and short
// arm flag. The head is a world block state, not a creative item.
func PistonHeadBlockState(facing PistonFacing, sticky, short bool) int32 {
	if facing < PistonFacingDown || facing > PistonFacingEast {
		return 0
	}
	index := int32(facing) * 2
	if short {
		index++
	}
	if sticky {
		index += 12
	}
	return PistonHeadStateBase + index
}

func PistonHeadStateProperties(state int32) (facing PistonFacing, sticky, short, ok bool) {
	offset := state - PistonHeadStateBase
	if offset < 0 || offset >= 24 {
		return 0, false, false, false
	}
	return PistonFacing((offset % 12) / 2), offset >= 12, offset%2 == 1, true
}

// PistonHeadModelBoxes returns the head arm and plate in one piston-head cell.
func PistonHeadModelBoxes(state int32) ([]BlockBox, bool) {
	facing, _, short, ok := PistonHeadStateProperties(state)
	if !ok {
		return nil, false
	}
	shorten := float32(0)
	if short {
		shorten = 4.0 / 16
	}
	arm := BlockBox{MinX: 6.0 / 16, MinY: 6.0 / 16, MinZ: 6.0 / 16, MaxX: 10.0 / 16, MaxY: 10.0 / 16, MaxZ: 10.0 / 16}
	plate := BlockBox{MinX: 0, MinY: 0, MinZ: 0, MaxX: 1, MaxY: 1, MaxZ: 4.0 / 16}
	switch facing {
	case PistonFacingNorth:
		arm.MinZ, arm.MaxZ = 4.0/16+shorten, 1
		plate.MinZ, plate.MaxZ = 0, 4.0/16
	case PistonFacingSouth:
		arm.MinZ, arm.MaxZ = 0, 12.0/16-shorten
		plate.MinZ, plate.MaxZ = 12.0/16, 1
	case PistonFacingWest:
		arm.MinX, arm.MaxX = 4.0/16+shorten, 1
		plate.MinX, plate.MaxX = 0, 4.0/16
	case PistonFacingEast:
		arm.MinX, arm.MaxX = 0, 12.0/16-shorten
		plate.MinX, plate.MaxX = 12.0/16, 1
	case PistonFacingDown:
		arm.MinY, arm.MaxY = 4.0/16+shorten, 1
		plate.MinY, plate.MaxY = 0, 4.0/16
	case PistonFacingUp:
		arm.MinY, arm.MaxY = 0, 12.0/16-shorten
		plate.MinY, plate.MaxY = 12.0/16, 1
	}
	return []BlockBox{arm, plate}, true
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
