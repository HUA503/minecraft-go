package inventory

import "testing"

func TestJava263ItemFramesAreInDecorationCatalog(t *testing.T) {
	for _, want := range []struct {
		id   int32
		name string
	}{
		{ItemFrame, "minecraft:item_frame"},
		{ItemGlowItemFrame, "minecraft:glow_item_frame"},
	} {
		item, ok := ModernCreativeItemByID(want.id)
		if !ok || item.Name != want.name || item.Category != CreativeFunctional || item.MaxStack != 64 {
			t.Fatalf("item frame entry=%+v ok=%v, want %s in Functional", item, ok, want.name)
		}
		found := false
		for _, candidate := range CreativeCatalog(CreativeFunctional) {
			found = found || candidate.ID == want.id
		}
		if !found {
			t.Fatalf("%s is absent from Functional catalog", want.name)
		}
	}
}
