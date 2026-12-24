package inventory

const (
	ItemConduit       int32 = 19710
	ItemHeartOfTheSea int32 = 16111
)

// ConduitModelBoxes approximates the inactive conduit cage with three crossed
// square rings and its central core. Coordinates are block-local.
func ConduitModelBoxes() []BlockBox {
	boxes := make([]BlockBox, 0, 13)
	const lo, hi, thick = float32(2.0 / 16), float32(14.0 / 16), float32(2.0 / 16)
	const innerLo, innerHi = float32(4.0 / 16), float32(12.0 / 16)
	const midLo, midHi = float32(7.0 / 16), float32(9.0 / 16)
	// XY ring.
	boxes = append(boxes,
		BlockBox{MinX: lo, MinY: lo, MinZ: midLo, MaxX: hi, MaxY: lo + thick, MaxZ: midHi},
		BlockBox{MinX: lo, MinY: hi - thick, MinZ: midLo, MaxX: hi, MaxY: hi, MaxZ: midHi},
		BlockBox{MinX: lo, MinY: innerLo, MinZ: midLo, MaxX: lo + thick, MaxY: innerHi, MaxZ: midHi},
		BlockBox{MinX: hi - thick, MinY: innerLo, MinZ: midLo, MaxX: hi, MaxY: innerHi, MaxZ: midHi},
	)
	// XZ ring.
	boxes = append(boxes,
		BlockBox{MinX: lo, MinY: midLo, MinZ: lo, MaxX: hi, MaxY: midHi, MaxZ: lo + thick},
		BlockBox{MinX: lo, MinY: midLo, MinZ: hi - thick, MaxX: hi, MaxY: midHi, MaxZ: hi},
		BlockBox{MinX: lo, MinY: midLo, MinZ: innerLo, MaxX: lo + thick, MaxY: midHi, MaxZ: innerHi},
		BlockBox{MinX: hi - thick, MinY: midLo, MinZ: innerLo, MaxX: hi, MaxY: midHi, MaxZ: innerHi},
	)
	// YZ ring.
	boxes = append(boxes,
		BlockBox{MinX: midLo, MinY: lo, MinZ: lo, MaxX: midHi, MaxY: hi, MaxZ: lo + thick},
		BlockBox{MinX: midLo, MinY: lo, MinZ: hi - thick, MaxX: midHi, MaxY: hi, MaxZ: hi},
		BlockBox{MinX: midLo, MinY: lo, MinZ: innerLo, MaxX: midHi, MaxY: lo + thick, MaxZ: innerHi},
		BlockBox{MinX: midLo, MinY: hi - thick, MinZ: innerLo, MaxX: midHi, MaxY: hi, MaxZ: innerHi},
	)
	boxes = append(boxes, BlockBox{MinX: 6.0 / 16, MinY: 6.0 / 16, MinZ: 6.0 / 16, MaxX: 10.0 / 16, MaxY: 10.0 / 16, MaxZ: 10.0 / 16})
	return boxes
}

func init() {
	definition := ExtendedBlockDefinition{
		RuntimeID: ItemConduit, Name: "minecraft:conduit", TextureTop: "conduit",
		TextureBottom: "conduit", TextureSide: "conduit", TextureItem: "conduit",
		Category: CreativeFunctional, Hardness: 3, HarvestTool: ToolPickaxe,
		RequiresHarvestTool: true, DropRuntimeID: ItemConduit,
	}
	extendedBlockDefinitions = append(extendedBlockDefinitions, definition)
	extendedBlockByID[ItemConduit] = definition
	extendedBlockByName[definition.Name] = definition
	extendedBlockDisplayNames[definition.Name] = "潮涌核心"
}
