package inventory

// FarmlandStateBase and WheatCropStateBase allocate internal runtime state
// ranges. They are not Mojang protocol registry IDs.
const (
	FarmlandStateBase        int32 = 54200
	WheatCropStateBase       int32 = 54210
	CarrotCropStateBase      int32 = 54220
	PotatoCropStateBase      int32 = 54230
	BeetrootCropStateBase    int32 = 54240
	PumpkinStemStateBase     int32 = 54250
	MelonStemStateBase       int32 = 54260
	TorchflowerCropStateBase int32 = 54270
	PitcherCropStateBase     int32 = 54280
	ItemBeetrootSeeds        int32 = 435
)

type CropKind uint8

const (
	CropWheat CropKind = iota
	CropCarrot
	CropPotato
	CropBeetroot
	CropPumpkinStem
	CropMelonStem
	CropTorchflower
	CropPitcher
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
	return CropBlockState(CropWheat, age)
}

func WheatCropAge(state int32) (int, bool) {
	kind, age, ok := CropStateProperties(state)
	return age, ok && kind == CropWheat
}

func IsWheatCrop(state int32) bool {
	kind, _, ok := CropStateProperties(state)
	return ok && kind == CropWheat
}

func CropBlockState(kind CropKind, age int) int32 {
	if age < 0 {
		age = 0
	}
	if age > CropMaxAge(kind) {
		age = CropMaxAge(kind)
	}
	return cropStateBase(kind) + int32(age)
}

func CropStateProperties(state int32) (CropKind, int, bool) {
	for kind := CropWheat; kind <= CropPitcher; kind++ {
		base := cropStateBase(kind)
		if state >= base && state <= base+int32(CropMaxAge(kind)) {
			return kind, int(state - base), true
		}
	}
	return 0, 0, false
}

func IsCrop(state int32) bool {
	_, _, ok := CropStateProperties(state)
	return ok
}

func CropMaxAge(kind CropKind) int {
	if kind == CropWheat || kind == CropPumpkinStem || kind == CropMelonStem {
		return 7
	}
	if kind == CropTorchflower {
		return 1
	}
	if kind == CropPitcher {
		return 4
	}
	return 3
}

func CropPlantingItem(kind CropKind) int32 {
	switch kind {
	case CropWheat:
		return ItemWheatSeeds
	case CropCarrot:
		return ItemCarrot
	case CropPotato:
		return ItemPotato
	case CropBeetroot:
		return ItemBeetrootSeeds
	case CropPumpkinStem:
		return ItemPumpkinSeeds
	case CropMelonStem:
		return ItemMelonSeeds
	case CropTorchflower:
		return ItemTorchflowerSeeds
	case CropPitcher:
		return ItemPitcherPod
	default:
		return ItemAir
	}
}

func CropKindForPlantingItem(itemID int32) (CropKind, bool) {
	for kind := CropWheat; kind <= CropPitcher; kind++ {
		if CropPlantingItem(kind) == itemID {
			return kind, true
		}
	}
	return 0, false
}

func CropProduceItem(kind CropKind) int32 {
	switch kind {
	case CropWheat:
		return ItemWheat
	case CropCarrot:
		return ItemCarrot
	case CropPotato:
		return ItemPotato
	case CropBeetroot:
		return ItemBeetroot
	case CropPumpkinStem:
		return ItemPumpkin
	case CropMelonStem:
		return ItemMelon
	case CropTorchflower:
		return ItemTorchflower
	case CropPitcher:
		return ItemPitcherPlant
	default:
		return ItemAir
	}
}

func cropStateBase(kind CropKind) int32 {
	switch kind {
	case CropWheat:
		return WheatCropStateBase
	case CropCarrot:
		return CarrotCropStateBase
	case CropPotato:
		return PotatoCropStateBase
	case CropBeetroot:
		return BeetrootCropStateBase
	case CropPumpkinStem:
		return PumpkinStemStateBase
	case CropMelonStem:
		return MelonStemStateBase
	case CropTorchflower:
		return TorchflowerCropStateBase
	case CropPitcher:
		return PitcherCropStateBase
	default:
		return WheatCropStateBase
	}
}
