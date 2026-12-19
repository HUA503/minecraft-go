package inventory

import "testing"

func TestExtendedBlockByIDFastLookupPreservesItemAndStateDefinitions(t *testing.T) {
	tests := []struct {
		name string
		id   int32
		want string
	}{
		{"barrel item", ItemBarrel, "minecraft:barrel"},
		{"barrel variant", BarrelBlockState(BarrelFacingWest, true, true), "minecraft:barrel"},
		{"bell item", ItemBell, "minecraft:bell"},
		{"bell variant", BellBlockState(BellFacingSouth, BellAttachmentCeiling, true), "minecraft:bell"},
		{"loom item", ItemLoom, "minecraft:loom"},
		{"loom state", LoomBlockState(LoomFacingEast), "minecraft:loom"},
		{"scaffolding state", ScaffoldingState(3, true, true), "minecraft:scaffolding"},
		{"daylight detector state", DaylightDetectorBlockState(12, true), "minecraft:daylight_detector"},
		{"copper bulb state", CopperBulbBlockState(FirstCopperBulbItem+2, true, false), "minecraft:weathered_copper_bulb"},
		{"bookshelf state", ChiseledBookshelfBlockState(2, 37), "minecraft:chiseled_bookshelf"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			definition, ok := ExtendedBlockByID(test.id)
			if !ok || definition.Name != test.want {
				t.Fatalf("ExtendedBlockByID(%d) = (%q,%t), want %q", test.id, definition.Name, ok, test.want)
			}
		})
	}
}
