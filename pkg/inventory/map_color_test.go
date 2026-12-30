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
