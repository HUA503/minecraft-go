package inventory

// Infested blocks are listed as separate Functional creative entries and use
// the matching vanilla host-block texture. The silverfish release behavior is
// tracked separately because the simulation does not yet implement silverfish.
func infestedBlockDefinitions() []ExtendedBlockDefinition {
	blocks := []struct {
		name, texture, display string
	}{
		{"infested_stone", "stone", "蠹虫石头"},
		{"infested_cobblestone", "cobblestone", "蠹虫圆石"},
		{"infested_stone_bricks", "stone_bricks", "蠹虫石砖"},
		{"infested_mossy_stone_bricks", "mossy_stone_bricks", "蠹虫苔石砖"},
		{"infested_cracked_stone_bricks", "cracked_stone_bricks", "蠹虫裂纹石砖"},
		{"infested_chiseled_stone_bricks", "chiseled_stone_bricks", "蠹虫雕纹石砖"},
		{"infested_deepslate", "deepslate", "蠹虫深板岩"},
	}
	definitions := make([]ExtendedBlockDefinition, 0, len(blocks))
	for index, block := range blocks {
		name := "minecraft:" + block.name
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: 17300 + int32(index), Name: name,
			TextureTop: block.texture, TextureBottom: block.texture,
			TextureSide: block.texture, TextureItem: block.texture,
			Category: CreativeFunctional, Hardness: 0.75,
			DropsNothing: true,
		})
		extendedBlockDisplayNames[name] = block.display
	}
	return definitions
}
