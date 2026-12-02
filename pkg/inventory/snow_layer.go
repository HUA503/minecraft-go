package inventory

const SnowLayerStateBase int32 = 56600

func SnowLayerBlockState(layers int) int32 {
	if layers < 1 || layers > 8 {
		return 0
	}
	return SnowLayerStateBase + int32(layers)
}

func SnowLayerStateProperties(state int32) (layers int, ok bool) {
	layers = int(state - SnowLayerStateBase)
	return layers, layers >= 1 && layers <= 8
}

func IsSnowLayerBlock(state int32) bool {
	_, ok := SnowLayerStateProperties(state)
	return ok
}

func SnowLayerModelBoxes(state int32) ([]BlockBox, bool) {
	layers, ok := SnowLayerStateProperties(state)
	if !ok {
		return nil, false
	}
	height := float32(layers) / 8
	return []BlockBox{{MinX: 0, MinY: 0, MinZ: 0, MaxX: 1, MaxY: height, MaxZ: 1}}, true
}
