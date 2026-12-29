package inventory

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/nbt"
)

func TestFilledMapIDComponentPreservesOtherComponents(t *testing.T) {
	components := nbt.NewCompound()
	name := nbt.NewCompound()
	name.Put("text", &nbt.StringTag{Value: "Survey map"})
	components.Put("minecraft:custom_name", name)
	stack := ItemStack{ItemID: ItemMap, Count: 1, Components: components}
	if !SetFilledMapID(&stack, 42) {
		t.Fatal("failed to set map id")
	}
	if id, ok := FilledMapID(stack); !ok || id != 42 {
		t.Fatalf("filled map id = %d (ok=%v)", id, ok)
	}
	if _, ok := components.Get(mapIDComponent).(*nbt.IntTag); ok {
		t.Fatal("setting map id mutated the original component tree")
	}
	if got := stack.Components.Get("minecraft:custom_name").(*nbt.CompoundTag).GetString("text"); got != "Survey map" {
		t.Fatalf("map custom name = %q", got)
	}
	created, ok := FilledMapStack(7)
	if id, hasID := FilledMapID(created); !ok || !hasID || id != 7 || created.Count != 1 {
		t.Fatalf("new filled map = %+v, valid=%v, id=%d/%v", created, ok, id, hasID)
	}
}

func TestFilledMapIDRejectsInvalidStackAndComponent(t *testing.T) {
	if SetFilledMapID(nil, 1) || SetFilledMapID(&ItemStack{ItemID: ItemStone}, 1) || SetFilledMapID(&ItemStack{ItemID: ItemMap}, -1) {
		t.Fatal("accepted invalid map item or id")
	}
	for _, stack := range []ItemStack{
		{ItemID: ItemMap},
		{ItemID: ItemStone, Components: nbt.NewCompound()},
	} {
		if _, ok := FilledMapID(stack); ok {
			t.Errorf("accepted unfilled/non-map stack: %+v", stack)
		}
	}
	malformed := ItemStack{ItemID: ItemMap, Count: 1, Components: nbt.NewCompound()}
	malformed.Components.Put(mapIDComponent, &nbt.StringTag{Value: "1"})
	if _, ok := FilledMapID(malformed); ok {
		t.Fatal("accepted non-integer map id component")
	}
}
