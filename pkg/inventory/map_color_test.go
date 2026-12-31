package inventory

import "testing"

func TestMapColorBaseIDForCommonTerrain(t *testing.T) {
	for _, test := range []struct {
		name string
		id   int32
		want byte
	}{
		{"grass", ItemGrass, 1},
		{"dirt", ItemDirt, 10},
		{"stone", ItemStone, 11},
		{"water", 9, 12},
		{"lava", 11, 4},
		{"sand", 12, 2},
		{"snow", 80, 8},
		{"soul sand", ItemSoulSand, 34},
		{"netherrack", 87, 35},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := MapColorBaseID(test.id); got != test.want {
				t.Fatalf("map base color = %d, want %d", got, test.want)
			}
		})
	}
}

func TestMapColorForDyedBlockFamilies(t *testing.T) {
	dyes := []struct {
		name string
		base byte
	}{
		{"white", 8}, {"orange", 15}, {"magenta", 16}, {"light_blue", 17},
		{"yellow", 18}, {"lime", 19}, {"pink", 20}, {"gray", 21},
		{"light_gray", 22}, {"cyan", 23}, {"purple", 24}, {"blue", 25},
		{"brown", 26}, {"green", 27}, {"red", 28}, {"black", 29},
	}
	families := []string{
		"wool", "carpet", "shulker_box", "bed", "stained_glass",
		"glazed_terracotta", "concrete", "concrete_powder", "candle",
	}
	for _, dye := range dyes {
		for _, family := range families {
			name := dye.name + "_" + family
			got, ok := dyedMapColorForName(name)
			if !ok || got != dye.base {
				t.Errorf("%s map color=(%d,%t), want (%d,true)", name, got, ok, dye.base)
			}
		}
		terracottaName := dye.name + "_terracotta"
		got, ok := dyedMapColorForName(terracottaName)
		want := mapTerracottaColorIDs[dye.name]
		if !ok || got != want {
			t.Errorf("%s map color=(%d,%t), want (%d,true)", terracottaName, got, ok, want)
		}
	}
	if _, ok := dyedMapColorForName("red_stained_glass_pane"); ok {
		t.Fatal("stained glass pane must remain transparent on maps")
	}
}

func TestMapColorBaseIDForModernBlockNames(t *testing.T) {
	for _, test := range []struct {
		name string
		want byte
	}{
		{"minecraft:red_wool", 28},
		{"minecraft:light_blue_glazed_terracotta", 17},
		{"minecraft:black_concrete_powder", 29},
		{"minecraft:orange_stained_glass", 15},
		{"minecraft:white_bed", 8},
		{"minecraft:light_gray_terracotta", 44},
		{"minecraft:pale_oak_leaves", 6},
		{"minecraft:pale_oak_log", 11},
		{"minecraft:pale_oak_planks", 14},
		{"minecraft:poplar_log", 34},
		{"minecraft:poplar_planks", 22},
		{"minecraft:packed_ice_bricks", 5},
		{"minecraft:snow_bricks", 8},
		{"minecraft:polished_calcite_bricks", 36},
	} {
		definition, ok := ExtendedBlockByName(test.name)
		if !ok {
			t.Fatalf("extended block registry is missing %s", test.name)
		}
		if got := MapColorBaseID(definition.RuntimeID); got != test.want {
			t.Errorf("%s map base color=%d, want %d", test.name, got, test.want)
		}
	}
	if definition, ok := ModernCreativeItemByName("minecraft:red_banner"); !ok {
		t.Fatal("modern catalog is missing minecraft:red_banner")
	} else if got := MapColorBaseID(definition.RuntimeID); got != 13 {
		t.Errorf("red banner map base color=%d, want 13", got)
	}
	if definition, ok := ExtendedBlockByName("minecraft:blue_stained_glass_pane"); ok {
		if got := MapColorBaseID(definition.RuntimeID); got != 0 {
			t.Errorf("stained glass pane map base color=%d, want transparent 0", got)
		}
	}
}
