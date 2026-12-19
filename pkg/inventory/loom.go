package inventory

func init() {
	extendedBlockDisplayNames["minecraft:loom"] = "织布机"
}

const ItemLoom int32 = 16624

func loomBlockDefinition() ExtendedBlockDefinition {
	return ExtendedBlockDefinition{
		RuntimeID: ItemLoom, Name: "minecraft:loom",
		TextureTop: "loom_top", TextureBottom: "loom_bottom", TextureSide: "loom_side", TextureItem: "loom_front",
		Category: CreativeFunctional, Hardness: 2.5, HarvestTool: ToolAxe, DropRuntimeID: ItemLoom,
	}
}
