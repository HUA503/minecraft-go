package inventory

import "math"

const (
	FirstCopperGolemStatueItem   int32 = 19713
	CopperGolemStatueStateBase   int32 = 69200
	CopperGolemStatueStateStride int32 = 32 // pose(4), facing(4), waterlogged(2)
)

type CopperGolemPose uint8

const (
	CopperGolemPoseStanding CopperGolemPose = iota
	CopperGolemPoseSitting
	CopperGolemPoseRunning
	CopperGolemPoseStar
)

type CopperGolemStatueDefinition struct {
	ItemID    int32
	Name      string
	Display   string
	Oxidation uint8
	Waxed     bool
}

var copperGolemStatueDefinitions = [...]CopperGolemStatueDefinition{
	{FirstCopperGolemStatueItem + 0, "minecraft:copper_golem_statue", "铜傀儡雕像", 0, false},
	{FirstCopperGolemStatueItem + 1, "minecraft:exposed_copper_golem_statue", "斑驳铜傀儡雕像", 1, false},
	{FirstCopperGolemStatueItem + 2, "minecraft:weathered_copper_golem_statue", "风化铜傀儡雕像", 2, false},
	{FirstCopperGolemStatueItem + 3, "minecraft:oxidized_copper_golem_statue", "氧化铜傀儡雕像", 3, false},
	{FirstCopperGolemStatueItem + 4, "minecraft:waxed_copper_golem_statue", "涂蜡铜傀儡雕像", 0, true},
	{FirstCopperGolemStatueItem + 5, "minecraft:waxed_exposed_copper_golem_statue", "涂蜡斑驳铜傀儡雕像", 1, true},
	{FirstCopperGolemStatueItem + 6, "minecraft:waxed_weathered_copper_golem_statue", "涂蜡风化铜傀儡雕像", 2, true},
	{FirstCopperGolemStatueItem + 7, "minecraft:waxed_oxidized_copper_golem_statue", "涂蜡氧化铜傀儡雕像", 3, true},
}

func CopperGolemStatueDefinitions() []CopperGolemStatueDefinition {
	return append([]CopperGolemStatueDefinition(nil), copperGolemStatueDefinitions[:]...)
}

func CopperGolemStatueDefinitionByItem(itemID int32) (CopperGolemStatueDefinition, bool) {
	index := itemID - FirstCopperGolemStatueItem
	if index < 0 || index >= int32(len(copperGolemStatueDefinitions)) {
		return CopperGolemStatueDefinition{}, false
	}
	return copperGolemStatueDefinitions[index], true
}

func CopperGolemStatueBlockState(itemID int32, pose CopperGolemPose, facing int, waterlogged bool) int32 {
	if _, ok := CopperGolemStatueDefinitionByItem(itemID); !ok || pose > CopperGolemPoseStar || facing < 0 || facing > 3 {
		return 0
	}
	if pose == CopperGolemPoseStanding && facing == 0 && !waterlogged {
		return itemID
	}
	itemIndex := itemID - FirstCopperGolemStatueItem
	waterBit := int32(0)
	if waterlogged {
		waterBit = 1
	}
	return CopperGolemStatueStateBase + itemIndex*CopperGolemStatueStateStride + int32(pose)*8 + int32(facing)*2 + waterBit
}

func CopperGolemStatueStateProperties(state int32) (itemID int32, pose CopperGolemPose, facing int, waterlogged bool, ok bool) {
	if _, found := CopperGolemStatueDefinitionByItem(state); found {
		return state, CopperGolemPoseStanding, 0, false, true
	}
	offset := state - CopperGolemStatueStateBase
	if offset < 0 || offset >= int32(len(copperGolemStatueDefinitions))*CopperGolemStatueStateStride {
		return 0, 0, 0, false, false
	}
	itemIndex := offset / CopperGolemStatueStateStride
	properties := offset % CopperGolemStatueStateStride
	return FirstCopperGolemStatueItem + itemIndex, CopperGolemPose(properties / 8), int(properties%8) / 2, properties%2 == 1, true
}

func IsCopperGolemStatueBlock(state int32) bool {
	_, _, _, _, ok := CopperGolemStatueStateProperties(state)
	return ok
}

func CopperGolemStatueCyclePose(state int32) (int32, bool) {
	itemID, pose, facing, waterlogged, ok := CopperGolemStatueStateProperties(state)
	if !ok {
		return 0, false
	}
	return CopperGolemStatueBlockState(itemID, (pose+1)%4, facing, waterlogged), true
}

// CopperGolemStatueWax applies honeycomb to an unwaxed statue. It preserves
// the current pose, facing, oxidation stage, and waterlogged state.
func CopperGolemStatueWax(state int32) (int32, bool) {
	itemID, pose, facing, waterlogged, ok := CopperGolemStatueStateProperties(state)
	if !ok {
		return 0, false
	}
	definition, _ := CopperGolemStatueDefinitionByItem(itemID)
	if definition.Waxed {
		return state, false
	}
	return CopperGolemStatueBlockState(itemID+4, pose, facing, waterlogged), true
}

// CopperGolemStatueAxe removes wax or one oxidation stage. An unwaxed,
// unoxidized statue is left unchanged because this project has no golem mob.
func CopperGolemStatueAxe(state int32) (int32, bool) {
	itemID, pose, facing, waterlogged, ok := CopperGolemStatueStateProperties(state)
	if !ok {
		return 0, false
	}
	definition, _ := CopperGolemStatueDefinitionByItem(itemID)
	if definition.Waxed {
		return CopperGolemStatueBlockState(itemID-4, pose, facing, waterlogged), true
	}
	if definition.Oxidation == 0 {
		return state, false
	}
	return CopperGolemStatueBlockState(itemID-1, pose, facing, waterlogged), true
}

func CopperGolemStatuePlacementState(itemID, faceY int32, yaw float64) (int32, bool) {
	if _, ok := CopperGolemStatueDefinitionByItem(itemID); !ok || faceY != 1 {
		return 0, false
	}
	normalized := math.Mod(yaw, 360)
	if normalized < 0 {
		normalized += 360
	}
	playerFacing := int(math.Floor((normalized+45)/90)) % 4
	return CopperGolemStatueBlockState(itemID, CopperGolemPoseStanding, (4-playerFacing)%4, false), true
}

// CopperGolemStatueModelBoxes returns the collision/render boxes for the
// selected pose in local block coordinates. The pose meshes are deliberately
// made from separate cuboids so the statue keeps its golem silhouette.
func CopperGolemStatueModelBoxes(state int32) ([]BlockBox, bool) {
	_, pose, _, _, ok := CopperGolemStatueStateProperties(state)
	if !ok {
		return nil, false
	}
	box := func(x0, y0, z0, x1, y1, z1 float32) BlockBox {
		return BlockBox{MinX: x0, MinY: y0, MinZ: z0, MaxX: x1, MaxY: y1, MaxZ: z1}
	}
	switch pose {
	case CopperGolemPoseStanding:
		return []BlockBox{
			box(.25, .50, .25, .75, 1, .75),                                                  // head
			box(.3125, .25, .375, .6875, .50, .625),                                          // torso
			box(.1875, .25, .375, .3125, .50, .625), box(.6875, .25, .375, .8125, .50, .625), // arms
			box(.3125, 0, .375, .4375, .25, .625), box(.5625, 0, .375, .6875, .25, .625), // legs
		}, true
	case CopperGolemPoseSitting:
		return []BlockBox{
			box(.25, .625, .25, .75, 1, .75), box(.3125, .375, .375, .6875, .625, .625),
			box(.1875, .375, .375, .3125, .625, .625), box(.6875, .375, .375, .8125, .625, .625),
			box(.25, .25, .25, .75, .375, .75), box(.25, 0, .5, .75, .25, .75),
		}, true
	case CopperGolemPoseRunning:
		return []BlockBox{
			box(.25, .625, .25, .75, 1, .75), box(.3125, .375, .3125, .6875, .625, .6875),
			box(.125, .375, .375, .3125, .625, .625), box(.6875, .375, .375, .875, .625, .625),
			box(.3125, .125, .25, .4375, .375, .625), box(.5625, 0, .375, .6875, .25, .75),
		}, true
	default: // star pose
		return []BlockBox{
			box(.375, .625, .25, .625, 1, .75), box(.375, .375, .375, .625, .625, .625),
			box(.0, .4375, .375, .375, .5625, .625), box(.625, .4375, .375, 1, .5625, .625),
			box(.125, .125, .25, .375, .375, .625), box(.625, .125, .25, .875, .375, .625),
		}, true
	}
}
