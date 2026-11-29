package inventory

import "math"

const (
	StrawBedStateBase   int32 = 53000
	ColoredBedStateBase int32 = 53100
	FirstColoredBedItem int32 = 16240
	LastColoredBedItem  int32 = FirstColoredBedItem + 15
)

var bedCollisionBox = []BlockBox{{MinX: 0, MinY: 0, MinZ: 0, MaxX: 1, MaxY: 9.0 / 16, MaxZ: 1}}

var bedColors = [...]struct{ name, display string }{
	{"white", "白色"}, {"orange", "橙色"}, {"magenta", "品红色"}, {"light_blue", "淡蓝色"},
	{"yellow", "黄色"}, {"lime", "黄绿色"}, {"pink", "粉色"}, {"gray", "灰色"},
	{"light_gray", "淡灰色"}, {"cyan", "青色"}, {"purple", "紫色"}, {"blue", "蓝色"},
	{"brown", "棕色"}, {"green", "绿色"}, {"red", "红色"}, {"black", "黑色"},
}

type coloredBedDefinition struct {
	ItemID                     int32
	Name, DisplayName, Texture string
}

func coloredBedDefinitions() []coloredBedDefinition {
	definitions := make([]coloredBedDefinition, 0, len(bedColors))
	for index, color := range bedColors {
		definitions = append(definitions, coloredBedDefinition{
			ItemID: FirstColoredBedItem + int32(index), Name: "minecraft:" + color.name + "_bed",
			DisplayName: color.display + "床", Texture: color.name + "_bed_head_up",
		})
	}
	return definitions
}

func strawBedBlockDefinition() ExtendedBlockDefinition {
	return ExtendedBlockDefinition{
		RuntimeID: ItemStrawBed, Name: "minecraft:straw_bed",
		TextureTop: "straw_bed_particle", TextureBottom: "straw_bed_particle", TextureSide: "straw_bed_particle",
		TextureItem: "straw_bed_particle", Category: CreativeFunctional, Hardness: 0.2, DropRuntimeID: ItemStrawBed,
	}
}

func coloredBedBlockDefinitions() []ExtendedBlockDefinition {
	definitions := make([]ExtendedBlockDefinition, 0, len(bedColors))
	for _, bed := range coloredBedDefinitions() {
		definitions = append(definitions, ExtendedBlockDefinition{
			RuntimeID: bed.ItemID, Name: bed.Name,
			TextureTop: bed.Texture, TextureBottom: bed.Texture, TextureSide: bed.Texture, TextureItem: bed.Texture,
			Category: CreativeFunctional, Hardness: 0.2, DropRuntimeID: bed.ItemID,
		})
		extendedBlockDisplayNames[bed.Name] = bed.DisplayName
	}
	return definitions
}

func IsStrawBedItem(itemID int32) bool { return itemID == ItemStrawBed }

func IsColoredBedItem(itemID int32) bool {
	return itemID >= FirstColoredBedItem && itemID <= LastColoredBedItem
}

func IsBedItem(itemID int32) bool { return IsStrawBedItem(itemID) || IsColoredBedItem(itemID) }

// StrawBedBlockState encodes the horizontal facing and head/foot half.
// Facing values use Minecraft's order: south, west, north, east.
func StrawBedBlockState(itemID int32, facing int, head bool) int32 {
	if !IsStrawBedItem(itemID) {
		return 0
	}
	return BedBlockState(itemID, facing, head)
}

func StrawBedStateProperties(state int32) (itemID int32, facing int, head bool, ok bool) {
	itemID, facing, head, ok = BedStateProperties(state)
	if !ok || itemID != ItemStrawBed {
		return 0, 0, false, false
	}
	return itemID, facing, head, true
}

func StrawBedPlacementState(itemID int32, yaw float64) (int32, bool) {
	if !IsStrawBedItem(itemID) {
		return 0, false
	}
	// Player yaw 0 faces south (+Z), matching Minecraft's Direction enum.
	facing := int(math.Round(yaw/90)) % 4
	if facing < 0 {
		facing += 4
	}
	return StrawBedBlockState(itemID, facing, false), true
}

// StrawBedOtherHalf returns the neighboring head/foot state paired with this bed state.
func StrawBedOtherHalf(state int32) (dx, dz, otherState int32, ok bool) {
	itemID, facing, head, ok := StrawBedStateProperties(state)
	return bedOtherHalf(itemID, facing, head, ok)
}

func BedBlockState(itemID int32, facing int, head bool) int32 {
	if facing < 0 || facing > 3 {
		return 0
	}
	base := int32(0)
	if itemID == ItemStrawBed {
		base = StrawBedStateBase
	} else if IsColoredBedItem(itemID) {
		base = ColoredBedStateBase + (itemID-FirstColoredBedItem)*8
	} else {
		return 0
	}
	state := base + int32(facing*2)
	if head {
		state++
	}
	return state
}

func BedStateProperties(state int32) (itemID int32, facing int, head bool, ok bool) {
	if state >= StrawBedStateBase && state < StrawBedStateBase+8 {
		offset := state - StrawBedStateBase
		return ItemStrawBed, int(offset / 2), offset%2 == 1, true
	}
	offset := state - ColoredBedStateBase
	if offset < 0 || offset >= int32(len(bedColors)*8) {
		return 0, 0, false, false
	}
	return FirstColoredBedItem + offset/8, int((offset % 8) / 2), offset%2 == 1, true
}

func BedPlacementState(itemID int32, yaw float64) (int32, bool) {
	if !IsBedItem(itemID) {
		return 0, false
	}
	facing := int(math.Round(yaw/90)) % 4
	if facing < 0 {
		facing += 4
	}
	return BedBlockState(itemID, facing, false), true
}

func BedOtherHalf(state int32) (dx, dz, otherState int32, ok bool) {
	itemID, facing, head, ok := BedStateProperties(state)
	return bedOtherHalf(itemID, facing, head, ok)
}

// BedModelBoxes returns the mattress and the two wooden legs visible in this
// half of a vanilla bed. Collision remains the mattress-sized bed shape.
func BedModelBoxes(state int32) (mattress BlockBox, legs []BlockBox, ok bool) {
	_, facing, head, ok := BedStateProperties(state)
	if !ok {
		return BlockBox{}, nil, false
	}
	mattress = BlockBox{MinX: 0, MinY: 3.0 / 16, MinZ: 0, MaxX: 1, MaxY: 9.0 / 16, MaxZ: 1}
	const legSize float32 = 3.0 / 16
	directions := [...]struct{ x, z int }{{0, 1}, {-1, 0}, {0, -1}, {1, 0}}
	outward := directions[facing]
	if !head {
		outward.x, outward.z = -outward.x, -outward.z
	}
	if outward.z != 0 {
		minZ, maxZ := float32(0), legSize
		if outward.z > 0 {
			minZ, maxZ = 1-legSize, 1
		}
		legs = []BlockBox{
			{MinX: 0, MinY: 0, MinZ: minZ, MaxX: legSize, MaxY: 3.0 / 16, MaxZ: maxZ},
			{MinX: 1 - legSize, MinY: 0, MinZ: minZ, MaxX: 1, MaxY: 3.0 / 16, MaxZ: maxZ},
		}
	} else {
		minX, maxX := float32(0), legSize
		if outward.x > 0 {
			minX, maxX = 1-legSize, 1
		}
		legs = []BlockBox{
			{MinX: minX, MinY: 0, MinZ: 0, MaxX: maxX, MaxY: 3.0 / 16, MaxZ: legSize},
			{MinX: minX, MinY: 0, MinZ: 1 - legSize, MaxX: maxX, MaxY: 3.0 / 16, MaxZ: 1},
		}
	}
	return mattress, legs, true
}

func bedOtherHalf(itemID int32, facing int, head, ok bool) (dx, dz, otherState int32, valid bool) {
	if !ok {
		return 0, 0, 0, false
	}
	directions := [...]struct{ x, z int32 }{{0, 1}, {-1, 0}, {0, -1}, {1, 0}}
	direction := directions[facing]
	if head {
		direction.x, direction.z = -direction.x, -direction.z
	}
	return direction.x, direction.z, BedBlockState(itemID, facing, !head), true
}
