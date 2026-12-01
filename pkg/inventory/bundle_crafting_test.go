package inventory

import "testing"

func TestBundleDyeCraftingPreservesContentsForEveryColor(t *testing.T) {
	colors := []struct {
		dyeID    int32
		bundleID int32
	}{
		{ItemWhiteDye, ItemWhiteBundle}, {ItemOrangeDye, ItemOrangeBundle},
		{ItemMagentaDye, ItemMagentaBundle}, {ItemLightBlueDye, ItemLightBlueBundle},
		{ItemYellowDye, ItemYellowBundle}, {ItemLimeDye, ItemLimeBundle},
		{ItemPinkDye, ItemPinkBundle}, {ItemGrayDye, ItemGrayBundle},
		{ItemLightGrayDye, ItemLightGrayBundle}, {ItemCyanDye, ItemCyanBundle},
		{ItemPurpleDye, ItemPurpleBundle}, {ItemBlueDye, ItemBlueBundle},
		{ItemBrownDye, ItemBrownBundle}, {ItemGreenDye, ItemGreenBundle},
		{ItemRedDye, ItemRedBundle}, {ItemBlackDye, ItemBlackBundle},
	}
	crafting := NewCraftingManager()
	for _, color := range colors {
		t.Run(creativeItemRegistryName(color.dyeID), func(t *testing.T) {
			bundle := ItemStack{ItemID: ItemBundle, Count: 1, Damage: 3, BundleContentCount: 1}
			bundle.BundleContents[0] = BundleContentStack{ItemID: ItemDiamondPickaxe, Count: 1, Damage: 41}
			grid := []ItemStack{
				{ItemID: color.dyeID, Count: 5},
				{},
				{},
				bundle,
			}
			out, remainders, ok := crafting.MatchCraftingStacksWithRemainders(grid, 2)
			if !ok {
				t.Fatal("bundle plus dye did not match")
			}
			want := bundle
			want.ItemID = color.bundleID
			if out != want {
				t.Fatalf("dyed output = %+v, want payload-preserving stack %+v", out, want)
			}
			if len(remainders) != len(grid) {
				t.Fatalf("craft remainder length = %d, want %d", len(remainders), len(grid))
			}
			for i, remainder := range remainders {
				if remainder != ItemAir {
					t.Fatalf("craft slot %d produced unexpected remainder %d", i, remainder)
				}
			}
		})
	}
}

func TestBundleDyeCraftingRejectsExtraOrInvalidInputs(t *testing.T) {
	crafting := NewCraftingManager()
	bundle := ItemStack{ItemID: ItemBundle, Count: 1}
	dye := ItemStack{ItemID: ItemRedDye, Count: 1}
	tests := []struct {
		name string
		grid []ItemStack
	}{
		{"extra item", []ItemStack{bundle, dye, {ItemID: ItemStone, Count: 1}, {}}},
		{"two dyes", []ItemStack{bundle, dye, {ItemID: ItemBlueDye, Count: 1}, {}}},
		{"two bundles", []ItemStack{bundle, {ItemID: ItemWhiteBundle, Count: 1}, {}, {}}},
		{"invalid bundle count", []ItemStack{{ItemID: ItemBundle, Count: 2}, dye, {}, {}}},
		{"same color", []ItemStack{{ItemID: ItemRedBundle, Count: 1}, dye, {}, {}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if out, _, ok := crafting.MatchCraftingStacksWithRemainders(test.grid, 2); ok {
				t.Fatalf("invalid input matched recipe with output %+v", out)
			}
		})
	}
}
