package inventory

import "testing"

func TestJava264FlurryMusicDiscIsCataloguedAndNonStackable(t *testing.T) {
	definition, ok := ModernCreativeItemByID(ItemMusicDiscFlurry)
	if !ok || definition.Name != "minecraft:music_disc_flurry" || definition.Category != CreativeTools || definition.MaxStack != 1 {
		t.Fatalf("Flurry disc definition = %+v, found=%v", definition, ok)
	}
	if got := GetMaxStackSize(ItemMusicDiscFlurry); got != 1 {
		t.Fatalf("Flurry disc max stack = %d, want 1", got)
	}
	if got := SearchCreativeCatalog(CreativeTools, "music_disc_flurry"); len(got) != 1 || got[0].ID != ItemMusicDiscFlurry {
		t.Fatalf("Flurry disc creative search = %+v", got)
	}
}
