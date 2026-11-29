package inventory

import "testing"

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
}
