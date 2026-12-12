package inventory

import "strings"

// Infested blocks are separate Functional creative entries that use the
// matching vanilla host-block texture.
func infestedBlockDefinitions() []ExtendedBlockDefinition {
	blocks := []struct {
		name, texture, display string
		hardness               float64
	}{
		{"infested_stone", "stone", "蠹虫石头", 0.75},
		{"infested_cobblestone", "cobblestone", "蠹虫圆石", 1.0},
		{"infested_stone_bricks", "stone_bricks", "蠹虫石砖", 0.75},
		{"infested_mossy_stone_bricks", "mossy_stone_bricks", "蠹虫苔石砖", 0.75},
		{"infested_cracked_stone_bricks", "cracked_stone_bricks", "蠹虫裂纹石砖", 0.75},
		{"infested_chiseled_stone_bricks", "chiseled_stone_bricks", "蠹虫雕纹石砖", 0.75},
		{"infested_deepslate", "deepslate", "蠹虫深板岩", 1.5},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(blocks))
	for index, block := range blocks {
		name := "minecraft:" + block.name
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: 17300 + int32(index), Name: name,
			TextureTop: block.texture, TextureBottom: block.texture,
			TextureSide: block.texture, TextureItem: block.texture,
			Category: CreativeFunctional, Hardness: block.hardness,
			DropsNothing: true,
		})
		extendedBlockDisplayNames[name] = block.display
	}
	return definitions
}

// IsInfestedBlock reports whether runtimeID represents a silverfish host block.
func IsInfestedBlock(runtimeID int32) bool {
	definition, ok := ExtendedBlockByID(runtimeID)
	return ok && strings.HasPrefix(definition.Name, "minecraft:infested_")
}

// InfestedHostBlock returns the normal host block that replaces an infested
// block when nearby silverfish call for help.
func InfestedHostBlock(runtimeID int32) (int32, bool) {
	definition, ok := ExtendedBlockByID(runtimeID)
	if !ok || !strings.HasPrefix(definition.Name, "minecraft:infested_") {
		return 0, false
	}
	hostName := strings.TrimPrefix(definition.Name, "minecraft:infested_")
	switch hostName {
	case "stone":
		return ItemStone, true
	case "cobblestone":
		return ItemCobblestone, true
	}
	hostID, ok := ItemIDByRegistryName("minecraft:" + hostName)
	if !ok {
		return 0, false
	}
	return hostID, true
}

// InfestedVariantForHostBlock returns the matching infested block variant for
// a host block state, if that host type can contain a silverfish.
func InfestedVariantForHostBlock(runtimeID int32) (int32, bool) {
	hostItem := BlockItemForState(runtimeID)
	hostName, ok := ItemRegistryName(hostItem)
	if !ok || !strings.HasPrefix(hostName, "minecraft:") {
		return 0, false
	}
	infested, ok := ExtendedBlockByName("minecraft:infested_" + strings.TrimPrefix(hostName, "minecraft:"))
	if !ok {
		return 0, false
	}
	return infested.RuntimeID, true
}
