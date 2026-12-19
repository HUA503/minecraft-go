package inventory

import "strconv"

func init() {
	extendedBlockDisplayNames["minecraft:daylight_detector"] = "阳光探测器"
}

const (
	ItemDaylightDetector       int32 = 16623
	DaylightDetectorStateBase  int32 = 65000
	daylightDetectorStateCount       = 32
)

// DaylightDetectorBlockState stores signal strength (0..15) and inversion.
func DaylightDetectorBlockState(power int, inverted bool) int32 {
	if power < 0 || power > 15 {
		return 0
	}
	state := power
	if inverted {
		state += 16
	}
	return DaylightDetectorStateBase + int32(state)
}

func DaylightDetectorStateProperties(state int32) (power int, inverted bool, ok bool) {
	offset := state - DaylightDetectorStateBase
	if offset < 0 || offset >= daylightDetectorStateCount {
		return 0, false, false
	}
	return int(offset & 15), offset >= 16, true
}

func IsDaylightDetectorBlock(state int32) bool {
	if state == ItemDaylightDetector {
		return true
	}
	_, _, ok := DaylightDetectorStateProperties(state)
	return ok
}

func daylightDetectorBlockDefinition() ExtendedBlockDefinition {
	return ExtendedBlockDefinition{
		RuntimeID: ItemDaylightDetector, Name: "minecraft:daylight_detector",
		TextureTop: "daylight_detector_top", TextureBottom: "daylight_detector_side",
		TextureSide: "daylight_detector_side", TextureItem: "daylight_detector_top",
		Category: CreativeRedstone, Hardness: 0.2, HarvestTool: ToolAxe, DropRuntimeID: ItemDaylightDetector,
	}
}

func daylightDetectorStateNBT(state int32) (map[string]string, bool) {
	power, inverted, ok := DaylightDetectorStateProperties(state)
	if !ok {
		return nil, false
	}
	return map[string]string{"power": strconv.Itoa(power), "inverted": strconv.FormatBool(inverted)}, true
}
