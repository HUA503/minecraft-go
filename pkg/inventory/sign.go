package inventory

import (
	"math"
	"strconv"
	"strings"
)

// SignBlockStateBase stores the supported standing and wall sign states.
// Each wood variant reserves 40 IDs: 16 standing rotations, 4 wall facings,
// and a waterlogged bit for each orientation.
const SignBlockStateBase int32 = 62000
const HangingSignBlockStateBase int32 = 64000
const WallHangingSignBlockStateBase int32 = 66000

type SignFacing uint8

const (
	SignFacingNorth SignFacing = iota
	SignFacingSouth
	SignFacingWest
	SignFacingEast
)

func IsWoodSignItem(itemID int32) bool {
	offset := itemID - FirstSignItem
	return offset >= 0 && offset < 26 && offset%2 == 0
}

func IsWoodHangingSignItem(itemID int32) bool {
	offset := itemID - FirstSignItem
	return offset >= 1 && offset < 26 && offset%2 == 1
}

func IsWoodSignBlock(state int32) bool {
	_, _, _, _, _, ok := SignStateProperties(state)
	if ok {
		return true
	}
	_, _, _, _, ok = HangingSignStateProperties(state)
	if ok {
		return true
	}
	_, _, _, ok = WallHangingSignStateProperties(state)
	return ok
}

func HangingSignSupportUsesVChains(blockID int32) bool {
	if IsFenceBlock(blockID) {
		return true
	}
	if axis, ok := IronChainStateProperties(blockID); ok && axis == 0 {
		return true
	}
	if axis, ok := CopperChainStateProperties(blockID); ok && axis == 0 {
		return true
	}
	_, _, _, _, ok := HangingSignStateProperties(blockID)
	return ok
}

func HangingSignPlanksBlock(itemID int32) int32 {
	item, ok := ModernCreativeItemByID(itemID)
	if !ok || !IsWoodHangingSignItem(itemID) {
		return ItemOakPlanks
	}
	wood := strings.TrimSuffix(strings.TrimPrefix(item.Name, "minecraft:"), "_hanging_sign")
	if planks, ok := ExtendedBlockByName("minecraft:" + wood + "_planks"); ok {
		return planks.RuntimeID
	}
	return ItemOakPlanks
}

func standingSignBlockDefinitions() []ExtendedBlockDefinition {
	woods := [...]string{"oak", "spruce", "birch", "jungle", "acacia", "dark_oak", "mangrove", "cherry", "pale_oak", "poplar", "bamboo", "crimson", "warped"}
	definitions := make([]ExtendedBlockDefinition, 0, len(woods))
	for index, wood := range woods {
		itemID := FirstSignItem + int32(index*2)
		item, _ := ModernCreativeItemByID(itemID)
		name := item.Name
		texture := wood + "_sign"
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: itemID, Name: name, TextureTop: texture, TextureBottom: texture,
			TextureSide: texture, TextureItem: texture, Category: CreativeFunctional,
			Hardness: 1, HarvestTool: ToolAxe, DropRuntimeID: itemID,
		})
		extendedBlockDisplayNames[name] = item.Display
	}
	return definitions
}

func hangingSignBlockDefinitions() []ExtendedBlockDefinition {
	definitions := make([]ExtendedBlockDefinition, 0, 13)
	for index := 0; index < 13; index++ {
		itemID := FirstSignItem + int32(index*2+1)
		item, _ := ModernCreativeItemByID(itemID)
		texture := [...]string{"oak", "spruce", "birch", "jungle", "acacia", "dark_oak", "mangrove", "cherry", "pale_oak", "poplar", "bamboo", "crimson", "warped"}[index] + "_sign"
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: itemID, Name: item.Name, TextureTop: texture, TextureBottom: texture,
			TextureSide: texture, TextureItem: texture, Category: CreativeFunctional,
			Hardness: 1, HarvestTool: ToolAxe, DropRuntimeID: itemID,
		})
		extendedBlockDisplayNames[item.Name] = item.Display
	}
	return definitions
}

func HangingSignBlockState(itemID int32, rotation int, attached, waterlogged bool) int32 {
	if !IsWoodHangingSignItem(itemID) || rotation < 0 || rotation > 15 {
		return 0
	}
	variant := (itemID - FirstSignItem - 1) / 2
	local := int32(rotation * 4)
	if attached {
		local += 2
	}
	if waterlogged {
		local++
	}
	return HangingSignBlockStateBase + variant*64 + local
}

func HangingSignPlacementState(itemID int32, yaw float64, attached, waterlogged bool) int32 {
	if !IsWoodHangingSignItem(itemID) {
		return 0
	}
	rotation := int(math.Floor(yaw/22.5+0.5)) & 15
	return HangingSignBlockState(itemID, rotation, attached, waterlogged)
}

func HangingSignStateProperties(state int32) (itemID int32, rotation int, attached, waterlogged, ok bool) {
	offset := state - HangingSignBlockStateBase
	if offset < 0 || offset >= 13*64 {
		return 0, 0, false, false, false
	}
	variant, local := offset/64, offset%64
	itemID = FirstSignItem + variant*2 + 1
	rotation = int(local / 4)
	attached = local&2 != 0
	waterlogged = local&1 != 0
	return itemID, rotation, attached, waterlogged, true
}

func WallHangingSignBlockState(itemID int32, facing SignFacing, waterlogged bool) int32 {
	if !IsWoodHangingSignItem(itemID) || facing > SignFacingEast {
		return 0
	}
	variant := (itemID - FirstSignItem - 1) / 2
	local := int32(facing) * 2
	if waterlogged {
		local++
	}
	return WallHangingSignBlockStateBase + variant*8 + local
}

func WallHangingSignStateProperties(state int32) (itemID int32, facing SignFacing, waterlogged, ok bool) {
	offset := state - WallHangingSignBlockStateBase
	if offset < 0 || offset >= 13*8 {
		return 0, 0, false, false
	}
	variant, local := offset/8, offset%8
	return FirstSignItem + variant*2 + 1, SignFacing(local / 2), local%2 == 1, true
}

func SignBlockState(itemID int32, rotation int, facing SignFacing, wall, waterlogged bool) int32 {
	if !IsWoodSignItem(itemID) {
		return 0
	}
	variant := (itemID - FirstSignItem) / 2
	waterBit := int32(0)
	if waterlogged {
		waterBit = 1
	}
	if wall {
		if facing > SignFacingEast {
			return 0
		}
		return SignBlockStateBase + variant*40 + 32 + int32(facing)*2 + waterBit
	}
	if rotation < 0 || rotation > 15 {
		return 0
	}
	return SignBlockStateBase + variant*40 + int32(rotation)*2 + waterBit
}

func SignStateProperties(state int32) (itemID int32, rotation int, facing SignFacing, wall, waterlogged, ok bool) {
	offset := state - SignBlockStateBase
	if offset < 0 || offset >= 13*40 {
		return 0, 0, 0, false, false, false
	}
	variant, local := offset/40, offset%40
	itemID = FirstSignItem + variant*2
	waterlogged = local%2 != 0
	local /= 2
	if local >= 16 {
		return itemID, 0, SignFacing(local - 16), true, waterlogged, true
	}
	return itemID, int(local), 0, false, waterlogged, true
}

func SignPlacementState(itemID int32, yaw float64, faceX, faceY, faceZ int32, waterlogged bool) int32 {
	if IsWoodHangingSignItem(itemID) {
		if faceY == -1 {
			return HangingSignPlacementState(itemID, yaw, true, waterlogged)
		}
		if faceY == 0 {
			facing, ok := signFacingForFace(faceX, faceZ)
			if ok {
				return WallHangingSignBlockState(itemID, facing, waterlogged)
			}
		}
		return 0
	}
	if !IsWoodSignItem(itemID) {
		return 0
	}
	if faceY == 0 {
		facing, ok := signFacingForFace(faceX, faceZ)
		if !ok {
			return 0
		}
		return SignBlockState(itemID, 0, facing, true, waterlogged)
	}
	rotation := int(math.Floor(yaw/22.5+0.5)) & 15
	return SignBlockState(itemID, rotation, 0, false, waterlogged)
}

func signFacingForFace(faceX, faceZ int32) (SignFacing, bool) {
	switch {
	case faceZ < 0:
		return SignFacingNorth, true
	case faceZ > 0:
		return SignFacingSouth, true
	case faceX < 0:
		return SignFacingWest, true
	case faceX > 0:
		return SignFacingEast, true
	default:
		return 0, false
	}
}

func SignStateNBT(state int32) (string, map[string]string, bool) {
	if itemID, facing, waterlogged, ok := WallHangingSignStateProperties(state); ok {
		name, named := ItemRegistryName(itemID)
		if !named {
			return "", nil, false
		}
		name = strings.TrimSuffix(name, "_hanging_sign") + "_wall_hanging_sign"
		return name, map[string]string{
			"facing":      [...]string{"north", "south", "west", "east"}[facing],
			"waterlogged": strconv.FormatBool(waterlogged),
		}, true
	}
	if itemID, rotation, attached, waterlogged, ok := HangingSignStateProperties(state); ok {
		name, named := ItemRegistryName(itemID)
		if !named {
			return "", nil, false
		}
		return name, map[string]string{
			"rotation":    strconv.Itoa(rotation),
			"attached":    strconv.FormatBool(attached),
			"waterlogged": strconv.FormatBool(waterlogged),
		}, true
	}
	itemID, rotation, facing, wall, waterlogged, ok := SignStateProperties(state)
	if !ok {
		return "", nil, false
	}
	name, named := ItemRegistryName(itemID)
	if !named {
		return "", nil, false
	}
	props := map[string]string{"waterlogged": strconv.FormatBool(waterlogged)}
	if wall {
		props["facing"] = [...]string{"north", "south", "west", "east"}[facing]
	} else {
		props["rotation"] = strconv.Itoa(rotation)
	}
	return name, props, true
}

func SignStateFromNBT(name string, props map[string]string) (int32, bool) {
	if strings.HasSuffix(name, "_wall_hanging_sign") {
		itemName := strings.TrimSuffix(name, "_wall_hanging_sign") + "_hanging_sign"
		item, ok := ModernCreativeItemByName(itemName)
		if !ok || !IsWoodHangingSignItem(item.RuntimeID) {
			return 0, false
		}
		facingName, facingExists := props["facing"]
		facing, facingOK := map[string]SignFacing{"north": SignFacingNorth, "south": SignFacingSouth, "west": SignFacingWest, "east": SignFacingEast}[facingName]
		waterlogged := false
		if value, exists := props["waterlogged"]; exists {
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return 0, false
			}
			waterlogged = parsed
		}
		if !facingExists || !facingOK || !onlyBlockStateProperties(props, "facing", "waterlogged") {
			return 0, false
		}
		return WallHangingSignBlockState(item.RuntimeID, facing, waterlogged), true
	}
	item, ok := ModernCreativeItemByName(name)
	if !ok || (!IsWoodSignItem(item.RuntimeID) && !IsWoodHangingSignItem(item.RuntimeID)) {
		return 0, false
	}
	waterlogged := false
	if value, exists := props["waterlogged"]; exists {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return 0, false
		}
		waterlogged = parsed
	}
	if IsWoodHangingSignItem(item.RuntimeID) {
		rotation := 0
		if value, exists := props["rotation"]; exists {
			parsed, err := strconv.Atoi(value)
			if err != nil || parsed < 0 || parsed > 15 {
				return 0, false
			}
			rotation = parsed
		}
		attached := false
		if value, exists := props["attached"]; exists {
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return 0, false
			}
			attached = parsed
		}
		if !onlyBlockStateProperties(props, "rotation", "attached", "waterlogged") {
			return 0, false
		}
		return HangingSignBlockState(item.RuntimeID, rotation, attached, waterlogged), true
	}
	if facingName, exists := props["facing"]; exists {
		facing, ok := map[string]SignFacing{"north": SignFacingNorth, "south": SignFacingSouth, "west": SignFacingWest, "east": SignFacingEast}[facingName]
		if !ok || !onlyBlockStateProperties(props, "facing", "waterlogged") {
			return 0, false
		}
		return SignBlockState(item.RuntimeID, 0, facing, true, waterlogged), true
	}
	rotation := 0
	if value, exists := props["rotation"]; exists {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 || parsed > 15 {
			return 0, false
		}
		rotation = parsed
	}
	if !onlyBlockStateProperties(props, "rotation", "waterlogged") {
		return 0, false
	}
	return SignBlockState(item.RuntimeID, rotation, 0, false, waterlogged), true
}
