package inventory

// SulfurSpikeStateBase reserves the twenty vanilla state combinations for
// vertical direction, segment thickness and waterlogging.
const (
	SulfurSpikeStateBase int32 = 57800
	ItemSulfurSpike      int32 = 16610
)

// SulfurSpikeBlockState constructs a stalactite (down=true) or stalagmite.
func SulfurSpikeBlockState(down bool, thickness PointedDripstoneThickness, waterlogged bool) int32 {
	if thickness > DripstoneBase {
		return 0
	}
	direction, wet := int32(0), int32(0)
	if down {
		direction = 1
	}
	if waterlogged {
		wet = 1
	}
	return SulfurSpikeStateBase + direction*10 + int32(thickness)*2 + wet
}

func SulfurSpikeStateProperties(state int32) (down bool, thickness PointedDripstoneThickness, waterlogged bool, ok bool) {
	offset := state - SulfurSpikeStateBase
	if offset < 0 || offset >= 20 {
		return false, 0, false, false
	}
	return offset/10 == 1, PointedDripstoneThickness((offset % 10) / 2), offset%2 == 1, true
}

func IsSulfurSpike(state int32) bool {
	_, _, _, ok := SulfurSpikeStateProperties(state)
	return ok
}

func SulfurSpikeSegmentTexture(state int32) string {
	down, thickness, _, ok := SulfurSpikeStateProperties(state)
	if !ok {
		return "sulfur_spike_up_middle"
	}
	direction := "up"
	if down {
		direction = "down"
	}
	segment := [...]string{"tip", "tip_merge", "frustum", "middle", "base"}[thickness]
	return "sulfur_spike_" + direction + "_" + segment
}

// Sulfur spikes use the same conservative bounds as pointed dripstone.
func SulfurSpikeModelBox(state int32) (BlockBox, bool) {
	down, thickness, _, ok := SulfurSpikeStateProperties(state)
	if !ok {
		return BlockBox{}, false
	}
	return PointedDripstoneModelBox(PointedDripstoneBlockState(down, thickness, false))
}
