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
	CocoaPodStateBase        int32 = 54300
	NetherWartCropStateBase  int32 = 54320
	ItemSoulSand             int32 = 88
	ItemBeetrootSeeds        int32 = 435
)

// CocoaPodBlockState packs the four horizontal facings and three vanilla
// growth stages into project-local block-state IDs.
func CocoaPodBlockState(facing, age int) int32 {
	if facing < 0 || facing > 3 || age < 0 || age > 2 {
		return 0
	}
	return CocoaPodStateBase + int32(facing*3+age)
}

// CocoaPodStateProperties decodes a cocoa block's outward facing and age.
func CocoaPodStateProperties(state int32) (facing, age int, ok bool) {
	offset := state - CocoaPodStateBase
	if offset < 0 || offset >= 12 {
		return 0, 0, false
	}
	return int(offset / 3), int(offset % 3), true
}

func IsCocoaPod(state int32) bool {
	_, _, ok := CocoaPodStateProperties(state)
	return ok
}

// CocoaPodModelBox returns the stage-sized outline/model used for selection.
// Cocoa pods remain passable in sim.IsSolidBlock, so this box does not impede
// player movement.
func CocoaPodModelBox(state int32) (BlockBox, bool) {
	facing, age, ok := CocoaPodStateProperties(state)
	if !ok {
		return BlockBox{}, false
	}
	widths := [...]float32{4.0 / 16, 6.0 / 16, 8.0 / 16}
	heights := [...]float32{5.0 / 16, 7.0 / 16, 9.0 / 16}
	depths := [...]float32{3.0 / 16, 4.0 / 16, 5.0 / 16}
	w, h, d := widths[age], heights[age], depths[age]
	box := BlockBox{MinY: (1 - h) / 2, MaxY: (1 + h) / 2}
	switch facing {
	case 0: // north; attached to the jungle log to the south
		box.MinX, box.MaxX, box.MinZ, box.MaxZ = (1-w)/2, (1+w)/2, 1-d, 1
	case 1: // east
		box.MinX, box.MaxX, box.MinZ, box.MaxZ = 0, d, (1-w)/2, (1+w)/2
	case 2: // south
		box.MinX, box.MaxX, box.MinZ, box.MaxZ = (1-w)/2, (1+w)/2, 0, d
	case 3: // west
		box.MinX, box.MaxX, box.MinZ, box.MaxZ = 1-d, 1, (1-w)/2, (1+w)/2
	}
	return box, true
}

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
	CropNetherWart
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
	for kind := CropWheat; kind <= CropNetherWart; kind++ {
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
	case CropNetherWart:
		return ItemNetherWart
	default:
		return ItemAir
	}
}

func CropKindForPlantingItem(itemID int32) (CropKind, bool) {
	for kind := CropWheat; kind <= CropNetherWart; kind++ {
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
	case CropNetherWart:
		return ItemNetherWart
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
	case CropNetherWart:
		return NetherWartCropStateBase
	default:
		return WheatCropStateBase
	}
}
