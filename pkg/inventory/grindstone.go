package inventory

import "math"

const (
	ItemGrindstone           int32 = 17700
	GrindstoneStateBase      int32 = 67900
	GrindstoneLegTextureID   int32 = 69000
	GrindstonePivotTextureID int32 = 69001
	GrindstoneWheelTextureID int32 = 69002
	GrindstoneFaceFloor            = 0
	GrindstoneFaceWall             = 1
	GrindstoneFaceCeiling          = 2
	GrindstoneFacingNorth          = 0
	GrindstoneFacingEast           = 1
	GrindstoneFacingSouth          = 2
	GrindstoneFacingWest           = 3
)

// GrindstoneBlockState encodes Java's face and horizontal-facing properties.
func GrindstoneBlockState(face, facing int) int32 {
	if face < GrindstoneFaceFloor || face > GrindstoneFaceCeiling || facing < GrindstoneFacingNorth || facing > GrindstoneFacingWest {
		return 0
	}
	return GrindstoneStateBase + int32(face*4+facing)
}

func GrindstoneStateProperties(state int32) (face, facing int, ok bool) {
	offset := state - GrindstoneStateBase
	if offset < 0 || offset >= 12 {
		return 0, 0, false
	}
	return int(offset / 4), int(offset % 4), true
}

// GrindstoneModelBoxes returns the five vanilla model elements as collision
// boxes, rotated for the selected mounting face and horizontal facing.
func GrindstoneModelBoxes(state int32) ([]BlockBox, bool) {
	face, facing, ok := GrindstoneStateProperties(state)
	if !ok {
		if state != ItemGrindstone {
			return nil, false
		}
		face, facing = GrindstoneFaceFloor, GrindstoneFacingNorth
	}
	boxes := [...]BlockBox{
		{MinX: 12.0 / 16, MinY: 0, MinZ: 6.0 / 16, MaxX: 14.0 / 16, MaxY: 7.0 / 16, MaxZ: 10.0 / 16},
		{MinX: 2.0 / 16, MinY: 0, MinZ: 6.0 / 16, MaxX: 4.0 / 16, MaxY: 7.0 / 16, MaxZ: 10.0 / 16},
		{MinX: 12.0 / 16, MinY: 7.0 / 16, MinZ: 5.0 / 16, MaxX: 14.0 / 16, MaxY: 13.0 / 16, MaxZ: 11.0 / 16},
		{MinX: 2.0 / 16, MinY: 7.0 / 16, MinZ: 5.0 / 16, MaxX: 4.0 / 16, MaxY: 13.0 / 16, MaxZ: 11.0 / 16},
		{MinX: 4.0 / 16, MinY: 4.0 / 16, MinZ: 2.0 / 16, MaxX: 12.0 / 16, MaxY: 1, MaxZ: 14.0 / 16},
	}
	rotX, rotY := 0, facing*90
	if face == GrindstoneFaceWall {
		rotX = 90
	}
	if face == GrindstoneFaceCeiling {
		rotX = 180
		rotY = (2 + facing) % 4 * 90
	}
	for i := range boxes {
		boxes[i] = rotateBlockBox(boxes[i], rotX, rotY)
	}
	return boxes[:], true
}

func rotateBlockBox(box BlockBox, rotX, rotY int) BlockBox {
	points := [8][3]float32{
		{box.MinX, box.MinY, box.MinZ}, {box.MinX, box.MinY, box.MaxZ},
		{box.MinX, box.MaxY, box.MinZ}, {box.MinX, box.MaxY, box.MaxZ},
		{box.MaxX, box.MinY, box.MinZ}, {box.MaxX, box.MinY, box.MaxZ},
		{box.MaxX, box.MaxY, box.MinZ}, {box.MaxX, box.MaxY, box.MaxZ},
	}
	minX, minY, minZ := float32(1), float32(1), float32(1)
	maxX, maxY, maxZ := float32(0), float32(0), float32(0)
	for _, point := range points {
		x, y, z := point[0]-.5, point[1]-.5, point[2]-.5
		for turn := 0; turn < rotX/90; turn++ {
			y, z = -z, y
		}
		for turn := 0; turn < rotY/90; turn++ {
			x, z = -z, x
		}
		x, y, z = x+.5, y+.5, z+.5
		if x < minX {
			minX = x
		}
		if x > maxX {
			maxX = x
		}
		if y < minY {
			minY = y
		}
		if y > maxY {
			maxY = y
		}
		if z < minZ {
			minZ = z
		}
		if z > maxZ {
			maxZ = z
		}
	}
	return BlockBox{MinX: minX, MinY: minY, MinZ: minZ, MaxX: maxX, MaxY: maxY, MaxZ: maxZ}
}

// GrindstonePlacementState places a grindstone on the clicked face and turns
// its front toward the player. The face vector points from the supporting
// block toward the new block, matching the block raycast hit normal.
func GrindstonePlacementState(yaw float64, faceVector ...int32) int32 {
	face := GrindstoneFaceFloor
	if len(faceVector) >= 3 {
		sx, sy, sz := faceVector[0], faceVector[1], faceVector[2]
		switch {
		case sx == 0 && sy == 1 && sz == 0:
			face = GrindstoneFaceFloor
		case sx == 0 && sy == -1 && sz == 0:
			face = GrindstoneFaceCeiling
		case sy == 0 && (sx == -1 || sx == 1) && sz == 0,
			sy == 0 && sx == 0 && (sz == -1 || sz == 1):
			face = GrindstoneFaceWall
		default:
			return 0
		}
	}
	angle := math.Mod(yaw, 360)
	if angle < 0 {
		angle += 360
	}
	yawQuarter := int(math.Floor((angle+45)/90)) % 4
	facing := (4 - yawQuarter) % 4
	return GrindstoneBlockState(face, facing)
}

func grindstoneBlockDefinition() ExtendedBlockDefinition {
	return ExtendedBlockDefinition{
		RuntimeID: ItemGrindstone, Name: "minecraft:grindstone",
		TextureTop: "grindstone_round", TextureBottom: "grindstone_round",
		TextureSide: "grindstone_side", TextureItem: "grindstone_side",
		Category: CreativeFunctional, Hardness: 2, HarvestTool: ToolPickaxe,
		DropRuntimeID: ItemGrindstone,
	}
}
