package inventory

// FarmlandStateBase and WheatCropStateBase allocate internal runtime state
// ranges. They are not Mojang protocol registry IDs.
const (
	FarmlandStateBase  int32 = 54200
	WheatCropStateBase int32 = 54210
)

func FarmlandBlockState(moisture int) int32 {
	if moisture < 0 {
		moisture = 0
	}
	if moisture > 7 {
		moisture = 7
	}
	return FarmlandStateBase + int32(moisture)
}

func FarmlandMoisture(state int32) (int, bool) {
	if state == 60 { // legacy dry farmland state
		return 0, true
	}
	if state < FarmlandStateBase || state > FarmlandStateBase+7 {
		return 0, false
	}
	return int(state - FarmlandStateBase), true
}

func IsFarmland(state int32) bool {
	_, ok := FarmlandMoisture(state)
	return ok
}

func WheatCropBlockState(age int) int32 {
	if age < 0 {
		age = 0
	}
	if age > 7 {
		age = 7
	}
	return WheatCropStateBase + int32(age)
}

func WheatCropAge(state int32) (int, bool) {
	if state < WheatCropStateBase || state > WheatCropStateBase+7 {
		return 0, false
	}
	return int(state - WheatCropStateBase), true
}

func IsWheatCrop(state int32) bool {
	_, ok := WheatCropAge(state)
	return ok
}
