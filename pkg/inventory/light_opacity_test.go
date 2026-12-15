package inventory

import "testing"

func TestIsOpaqueFullBlock(t *testing.T) {
	for _, test := range []struct {
		name string
		id   int32
		want bool
	}{
		{name: "stone", id: ItemStone, want: true},
		{name: "glass", id: ItemGlass, want: false},
		{name: "ice", id: ItemIce, want: false},
		{name: "slime", id: ItemSlimeBlock, want: false},
		{name: "honey", id: ItemHoneyBlock, want: false},
		{name: "brittle ice", id: ItemBrittleIce, want: false},
		{name: "water", id: 8, want: false},
		{name: "torch", id: ItemTorch, want: false},
		{name: "air", id: 0, want: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := IsOpaqueFullBlock(test.id); got != test.want {
				t.Fatalf("IsOpaqueFullBlock(%d)=%v, want %v", test.id, got, test.want)
			}
		})
	}
}
