package inventory

import "testing"

func TestCopperBulbAxeScrapesOneOxidationStageAndPreservesPower(t *testing.T) {
	for oxidation := int32(1); oxidation <= 3; oxidation++ {
		for _, lit := range []bool{false, true} {
			for _, powered := range []bool{false, true} {
				state := CopperBulbBlockState(FirstCopperBulbItem+oxidation, lit, powered)
				got, changed := CopperBulbAxe(state)
				itemID, gotLit, gotPowered, valid := CopperBulbStateProperties(got)
				if !changed || !valid || itemID != FirstCopperBulbItem+oxidation-1 || gotLit != lit || gotPowered != powered {
					t.Errorf("scrape oxidation=%d lit=%t powered=%t => (%d,%t,%t,%t), changed=%t", oxidation, lit, powered, itemID, gotLit, gotPowered, valid, changed)
				}
			}
		}
	}
	state := CopperBulbBlockState(FirstCopperBulbItem, true, true)
	if got, changed := CopperBulbAxe(state); changed || got != state {
		t.Fatalf("scraping base copper bulb => (%d,%t), want unchanged", got, changed)
	}
	if got, changed := CopperBulbAxe(1); changed || got != 1 {
		t.Fatalf("scraping non-bulb state => (%d,%t), want unchanged", got, changed)
	}
}
