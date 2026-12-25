package inventory

import "math"

const (
	ItemVault      int32 = 19712
	VaultStateBase int32 = 68800
)

// VaultFacing follows Java's four horizontal facing values.
type VaultFacing uint8

const (
	VaultFacingNorth VaultFacing = iota
	VaultFacingEast
	VaultFacingSouth
	VaultFacingWest
)

// VaultState is the visual/interaction state serialized by Java as
// vault_state. Unlocking and ejecting are transient animation states.
type VaultState uint8

const (
	VaultStateInactive VaultState = iota
	VaultStateActive
	VaultStateUnlocking
	VaultStateEjecting
)

func VaultBlockState(facing VaultFacing, ominous bool, state VaultState) int32 {
	if facing > VaultFacingWest || state > VaultStateEjecting {
		return 0
	}
	offset := int32(facing)*8 + int32(state)
	if ominous {
		offset += 4
	}
	return VaultStateBase + offset
}

func VaultStateProperties(runtimeID int32) (facing VaultFacing, ominous bool, state VaultState, ok bool) {
	offset := runtimeID - VaultStateBase
	if offset < 0 || offset >= 32 {
		return 0, false, 0, false
	}
	facing = VaultFacing(offset / 8)
	local := offset % 8
	ominous = local >= 4
	state = VaultState(local % 4)
	return facing, ominous, state, true
}

func VaultPlacementState(yaw float64, ominous bool) int32 {
	if math.IsNaN(yaw) || math.IsInf(yaw, 0) {
		return 0
	}
	state := PistonPlacementState(ItemPiston, yaw, 0)
	_, facing, ok := PistonStateProperties(state)
	if !ok {
		return 0
	}
	var vaultFacing VaultFacing
	switch facing {
	case PistonFacingNorth:
		vaultFacing = VaultFacingNorth
	case PistonFacingEast:
		vaultFacing = VaultFacingEast
	case PistonFacingSouth:
		vaultFacing = VaultFacingSouth
	case PistonFacingWest:
		vaultFacing = VaultFacingWest
	default:
		return 0
	}
	return VaultBlockState(vaultFacing, ominous, VaultStateInactive)
}

func VaultFacingName(facing VaultFacing) (string, bool) {
	if facing > VaultFacingWest {
		return "", false
	}
	return [...]string{"north", "east", "south", "west"}[facing], true
}

func VaultStateName(state VaultState) (string, bool) {
	if state > VaultStateEjecting {
		return "", false
	}
	return [...]string{"inactive", "active", "unlocking", "ejecting"}[state], true
}

func ParseVaultFacing(value string) (VaultFacing, bool) {
	switch value {
	case "north":
		return VaultFacingNorth, true
	case "east":
		return VaultFacingEast, true
	case "south":
		return VaultFacingSouth, true
	case "west":
		return VaultFacingWest, true
	default:
		return 0, false
	}
}

func ParseVaultState(value string) (VaultState, bool) {
	switch value {
	case "inactive":
		return VaultStateInactive, true
	case "active":
		return VaultStateActive, true
	case "unlocking":
		return VaultStateUnlocking, true
	case "ejecting":
		return VaultStateEjecting, true
	default:
		return 0, false
	}
}

func IsVaultBlock(state int32) bool {
	if state == ItemVault {
		return true
	}
	_, _, _, ok := VaultStateProperties(state)
	return ok
}

func init() {
	definition := ExtendedBlockDefinition{
		RuntimeID: ItemVault, Name: "minecraft:vault", TextureTop: "vault_top",
		TextureBottom: "vault_bottom", TextureSide: "vault_side_off", TextureItem: "vault_front_off",
		Category: CreativeFunctional, Hardness: -1, DropsNothing: true,
	}
	extendedBlockDefinitions = append(extendedBlockDefinitions, definition)
	extendedBlockByID[ItemVault] = definition
	extendedBlockByName[definition.Name] = definition
	extendedBlockDisplayNames[definition.Name] = "宝库"
	for facing := VaultFacingNorth; facing <= VaultFacingWest; facing++ {
		for ominous := 0; ominous < 2; ominous++ {
			for state := VaultStateInactive; state <= VaultStateEjecting; state++ {
				blockState := VaultBlockState(facing, ominous == 1, state)
				stateDefinition := definition
				stateDefinition.RuntimeID = blockState
				extendedBlockByID[blockState] = stateDefinition
			}
		}
	}
}
