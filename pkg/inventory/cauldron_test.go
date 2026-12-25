package inventory

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/nbt"
)

func TestEmptyCauldronCatalogShapeAndState(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemCauldron)
	if !ok || definition.Name != "minecraft:cauldron" || !IsPlaceableBlock(ItemCauldron) {
		t.Fatalf("empty cauldron registration = %+v,%v", definition, ok)
	}
	boxes, ok := BlockCollisionBoxes(ItemCauldron)
	if !ok || len(boxes) != 5 {
		t.Fatalf("cauldron collision boxes = %v,%v", boxes, ok)
	}
	name, props, ok := BlockStateNBT(ItemCauldron)
	if !ok || name != "minecraft:cauldron" || len(props) != 0 {
		t.Fatalf("cauldron NBT = %q %v %v", name, props, ok)
	}
	if state, ok := BlockStateFromNBT(name, props); !ok || state != ItemCauldron {
		t.Fatalf("cauldron NBT round trip = %d,%v", state, ok)
	}
}

func TestCauldronFluidStatesRoundTrip(t *testing.T) {
	for kind := CauldronWater; kind <= CauldronLava; kind++ {
		start, end := 0, 3
		if kind != CauldronLava {
			start = 1
		} else {
			end = 0
		}
		for level := start; level <= end; level++ {
			state := CauldronBlockState(kind, level)
			gotKind, gotLevel, ok := CauldronStateProperties(state)
			if !ok || gotKind != kind || gotLevel != level || BlockItemForState(state) != ItemCauldron {
				t.Fatalf("state %d decoded to %d/%d/%v", state, gotKind, gotLevel, ok)
			}
			name, props, ok := BlockStateNBT(state)
			if !ok {
				t.Fatalf("state %d has no NBT mapping", state)
			}
			restored, ok := BlockStateFromNBT(name, props)
			if !ok || restored != state {
				t.Fatalf("%s %v restored as %d,%v", name, props, restored, ok)
			}
		}
	}
	if CauldronBlockState(CauldronWater, 0) != 0 || CauldronBlockState(CauldronLava, 1) != 0 {
		t.Fatal("invalid cauldron levels accepted")
	}
}

func TestWaterPotionCreativeStackHasPotionContents(t *testing.T) {
	stack := CreativeItemStack(ItemWaterPotion, 2)
	if stack.ItemID != ItemWaterPotion || stack.Count != 1 || !IsWaterPotion(stack) {
		t.Fatalf("water potion stack=%+v", stack)
	}
	if item, ok := ModernCreativeItemByID(ItemWaterPotion); !ok || item.Name != "minecraft:potion" || item.Texture != "potion" {
		t.Fatalf("water potion definition=%+v,%v", item, ok)
	}
}

func TestCreativePotionBottleFormsHaveSeparateItemsAndWaterComponents(t *testing.T) {
	for _, tc := range []struct {
		id      int32
		name    string
		texture string
	}{
		{ItemWaterPotion, "minecraft:potion", "potion"},
		{ItemSplashPotion, "minecraft:splash_potion", "splash_potion"},
		{ItemLingeringPotion, "minecraft:lingering_potion", "lingering_potion"},
	} {
		definition, ok := ModernCreativeItemByID(tc.id)
		if !ok || definition.Name != tc.name || definition.Texture != tc.texture || definition.Category != CreativeFood {
			t.Errorf("potion bottle definition=%+v,%t, want %s/%s", definition, ok, tc.name, tc.texture)
		}
		stack := CreativeStackFromItem(CreativeItem{ID: tc.id}, 1)
		if stack.ItemID != tc.id || stack.Count != 1 || PotionType(stack) != "minecraft:water" {
			t.Errorf("creative potion stack=%+v, potion=%q", stack, PotionType(stack))
		}
	}
}

func TestCreativeCatalogStackTemplateClonesComponentData(t *testing.T) {
	items := SearchCreativeCatalog(CreativeFood, "minecraft:potion")
	var water CreativeItem
	found := false
	for _, item := range items {
		if item.ID == ItemWaterPotion {
			water, found = item, true
			break
		}
	}
	if !found {
		t.Fatalf("water-potion creative entry missing from %+v", items)
	}
	first := CreativeStackFromItem(water, 1)
	second := CreativeStackFromItem(water, 1)
	if first.ItemID != ItemWaterPotion || first.Count != 1 || !IsWaterPotion(first) {
		t.Fatalf("creative stack from template=%+v", first)
	}
	contents, _ := first.Components.Get("minecraft:potion_contents").(*nbt.CompoundTag)
	contents.Put("potion", &nbt.StringTag{Value: "minecraft:awkward"})
	third := CreativeStackFromItem(water, 1)
	if !IsWaterPotion(second) || !IsWaterPotion(third) {
		t.Fatal("editing one created potion mutated another created stack or the item template")
	}
}
