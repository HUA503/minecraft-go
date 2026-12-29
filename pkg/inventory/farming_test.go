package inventory

import (
	"strconv"
	"testing"
)

func TestFarmlandAndWheatRuntimeStates(t *testing.T) {
	for moisture := 0; moisture <= 7; moisture++ {
		state := FarmlandBlockState(moisture)
		got, ok := FarmlandMoisture(state)
		if !ok || got != moisture || BlockItemForState(state) != 60 {
			t.Fatalf("farmland moisture %d round trip = (%d, %v), block item %d", moisture, got, ok, BlockItemForState(state))
		}
	}
	if moisture, ok := FarmlandMoisture(60); !ok || moisture != 0 {
		t.Fatalf("legacy farmland state decode = (%d, %v)", moisture, ok)
	}
	for age := 0; age <= 7; age++ {
		state := WheatCropBlockState(age)
		got, ok := WheatCropAge(state)
		if !ok || got != age || !IsReplaceableBlock(state) {
			t.Fatalf("wheat age %d round trip = (%d, %v), replaceable=%v", age, got, ok, IsReplaceableBlock(state))
		}
	}
	if WheatCropBlockState(-1) != WheatCropStateBase || WheatCropBlockState(8) != WheatCropStateBase+7 {
		t.Fatal("crop age helper did not clamp invalid values")
	}
	for _, kind := range []CropKind{CropCarrot, CropPotato, CropBeetroot, CropPumpkinStem, CropMelonStem, CropTorchflower, CropPitcher, CropNetherWart} {
		for age := 0; age <= CropMaxAge(kind); age++ {
			state := CropBlockState(kind, age)
			gotKind, gotAge, ok := CropStateProperties(state)
			if !ok || gotKind != kind || gotAge != age || !IsReplaceableBlock(state) {
				t.Fatalf("crop state kind=%d age=%d decoded as (%d, %d, %v)", kind, age, gotKind, gotAge, ok)
			}
		}
		if got, ok := CropKindForPlantingItem(CropPlantingItem(kind)); !ok || got != kind {
			t.Fatalf("planting item for crop %d decoded as (%d, %v)", kind, got, ok)
		}
	}
}

func TestCocoaPodStateAndNBTProperties(t *testing.T) {
	for facing := 0; facing < 4; facing++ {
		for age := 0; age <= 2; age++ {
			state := CocoaPodBlockState(facing, age)
			gotFacing, gotAge, ok := CocoaPodStateProperties(state)
			if !ok || gotFacing != facing || gotAge != age || BlockItemForState(state) != ItemCocoaBeans || !IsReplaceableBlock(state) {
				t.Fatalf("cocoa state facing=%d age=%d decoded as (%d,%d,%v), block item=%d", facing, age, gotFacing, gotAge, ok, BlockItemForState(state))
			}
			name, props, ok := BlockStateNBT(state)
			if !ok || name != "minecraft:cocoa" || props["facing"] != [...]string{"north", "east", "south", "west"}[facing] || props["age"] != strconv.Itoa(age) {
				t.Fatalf("cocoa state NBT facing=%d age=%d = %q %v (ok=%v)", facing, age, name, props, ok)
			}
			restored, ok := BlockStateFromNBT(name, props)
			if !ok || restored != state {
				t.Fatalf("cocoa NBT round trip = %d (ok=%v), want %d", restored, ok, state)
			}
		}
	}
	for _, props := range []map[string]string{
		{"facing": "up", "age": "0"},
		{"facing": "north", "age": "3"},
		{"facing": "north", "age": "0", "waterlogged": "true"},
		{"facing": "north"},
	} {
		if _, ok := BlockStateFromNBT("minecraft:cocoa", props); ok {
			t.Errorf("accepted invalid cocoa properties %v", props)
		}
	}
}
