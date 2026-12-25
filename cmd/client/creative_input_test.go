package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
)

func TestCreativeSearchSelectionEditing(t *testing.T) {
	t.Run("backspace removes selected runes", func(t *testing.T) {
		query, cursor, anchor, handled := editCreativeSearchKey("stone", 4, 1, 0x08, false)
		if !handled || query != "se" || cursor != 1 || anchor != 1 {
			t.Fatalf("selection backspace = %q, %d, %d, %v; want %q, 1, 1, true", query, cursor, anchor, handled, "se")
		}
	})
	t.Run("typing replaces selection", func(t *testing.T) {
		query, cursor, anchor, changed := insertCreativeSearchRune("stone", 4, 1, 'X', 64)
		if !changed || query != "sXe" || cursor != 2 || anchor != 2 {
			t.Fatalf("selection insertion = %q, %d, %d, %v; want %q, 2, 2, true", query, cursor, anchor, changed, "sXe")
		}
	})
	t.Run("shift movement retains anchor", func(t *testing.T) {
		query, cursor, anchor, handled := editCreativeSearchKey("stone", 2, 2, 0x27, true)
		if !handled || query != "stone" || cursor != 3 || anchor != 2 {
			t.Fatalf("shift-right = %q, %d, %d, %v; want %q, 3, 2, true", query, cursor, anchor, handled, "stone")
		}
	})
	t.Run("delete selection at rune limit", func(t *testing.T) {
		query, cursor, anchor, changed := insertCreativeSearchRune("中文", 1, 0, 'A', 2)
		if !changed || query != "A文" || cursor != 1 || anchor != 1 {
			t.Fatalf("full query selection insertion = %q, %d, %d, %v; want %q, 1, 1, true", query, cursor, anchor, changed, "A文")
		}
	})
}

func TestCreativeSearchClipboardPasteReplacesSelection(t *testing.T) {
	query, cursor, anchor, changed := replaceCreativeSearchSelection("stone", 4, 1, "brick", 64)
	if !changed || query != "sbricke" || cursor != 6 || anchor != 6 {
		t.Fatalf("pasted selection = %q, %d, %d, %v; want %q, 6, 6, true", query, cursor, anchor, changed, "sbricke")
	}
}

func TestCreativeSearchClipboardPasteSanitizesAndRespectsLimit(t *testing.T) {
	query, cursor, anchor, changed := replaceCreativeSearchSelection("ab", 2, 1, "中\n文ABC", 4)
	if !changed || query != "a中文A" || cursor != 4 || anchor != 4 {
		t.Fatalf("sanitized limited paste = %q, %d, %d, %v; want %q, 4, 4, true", query, cursor, anchor, changed, "a中文A")
	}
}

func TestCreativeKeyboardFocusNavigatesVanillaTabGroupsAndCatalogRows(t *testing.T) {
	tab := render.GUISlotHit{Type: render.SlotCreativeTab, Index: int(inventory.CreativeBlocks)}
	focus, category, scroll, handled := moveCreativeKeyboardFocus(tab, 0x28, false, inventory.CreativeBlocks, "", 0)
	if !handled || focus.Type != render.SlotCreativeTab || focus.Index != int(inventory.CreativeTools) || category != inventory.CreativeBlocks || scroll != 0 {
		t.Fatalf("tab-down focus=(%+v, %d, %d, %v), want Tools tab without activating it", focus, category, scroll, handled)
	}

	focus, category, _, handled = moveCreativeKeyboardFocus(tab, 0x09, false, inventory.CreativeBlocks, "", 0)
	if !handled || focus.Type != render.SlotCreativeItem || focus.Index != 0 || category != inventory.CreativeBlocks {
		t.Fatalf("Tab from category focus=(%+v, %d, %v), want first catalog item", focus, category, handled)
	}

	focus, category, scroll, handled = moveCreativeKeyboardFocus(focus, 0x28, false, inventory.CreativeBlocks, "", 0)
	if !handled || focus.Type != render.SlotCreativeItem || focus.Index != 9 || category != inventory.CreativeBlocks || scroll != 0 {
		t.Fatalf("catalog down focus=(%+v, %d, %d, %v), want item 9", focus, category, scroll, handled)
	}

	items := inventory.SearchCreativeCatalogView(inventory.CreativeBlocks, "")
	lastVisible := render.GUISlotHit{Type: render.SlotCreativeItem, Index: min(len(items)-1, 44)}
	focus, _, scroll, handled = moveCreativeKeyboardFocus(lastVisible, 0x28, false, inventory.CreativeBlocks, "", 0)
	if !handled || focus.Index != min(len(items)-1, 53) || scroll != 1 {
		t.Fatalf("page-boundary focus=(%+v, %d, %v), want visible next row and scroll row 1", focus, scroll, handled)
	}
}

func TestCreativeKeyboardFocusNavigatesPlayerInventoryGrid(t *testing.T) {
	tab := render.GUISlotHit{Type: render.SlotCreativeTab, Index: int(inventory.CreativeInventory)}
	focus, _, _, handled := moveCreativeKeyboardFocus(tab, 0x09, false, inventory.CreativeInventory, "", 0)
	if !handled || focus != (render.GUISlotHit{Type: render.SlotInventory, Index: 9}) {
		t.Fatalf("Tab from inventory category focus=%+v handled=%v, want storage slot 9", focus, handled)
	}
	focus, _, _, handled = moveCreativeKeyboardFocus(focus, 0x28, false, inventory.CreativeInventory, "", 0)
	if !handled || focus != (render.GUISlotHit{Type: render.SlotInventory, Index: 18}) {
		t.Fatalf("down from storage row 1 focus=%+v handled=%v, want slot 18", focus, handled)
	}
	focus, _, _, handled = moveCreativeKeyboardFocus(render.GUISlotHit{Type: render.SlotInventory, Index: 27}, 0x28, false, inventory.CreativeInventory, "", 0)
	if !handled || focus != (render.GUISlotHit{Type: render.SlotInventory, Index: 0}) {
		t.Fatalf("down from last storage row focus=%+v handled=%v, want hotbar slot 0", focus, handled)
	}
}

func TestCreativeKeyboardFocusCyclesSpecialInventorySlots(t *testing.T) {
	focus := render.GUISlotHit{Type: render.SlotCreativeTab, Index: int(inventory.CreativeInventory)}
	want := []render.GUISlotHit{
		{Type: render.SlotInventory, Index: 9},
		{Type: render.SlotCreativeArmor, Index: 0},
		{Type: render.SlotOffhand, Index: 0},
		{Type: render.SlotCreativeTrash, Index: 0},
		{Type: render.SlotCreativeTab, Index: int(inventory.CreativeInventory)},
	}
	for _, expected := range want {
		var handled bool
		focus, _, _, handled = moveCreativeKeyboardFocus(focus, 0x09, false, inventory.CreativeInventory, "", 0)
		if !handled || focus != expected {
			t.Fatalf("Tab focus=%+v handled=%v, want %+v", focus, handled, expected)
		}
	}

	focus = render.GUISlotHit{Type: render.SlotCreativeArmor, Index: 0}
	focus, _, _, handled := moveCreativeKeyboardFocus(focus, 0x28, false, inventory.CreativeInventory, "", 0)
	if !handled || focus != (render.GUISlotHit{Type: render.SlotCreativeArmor, Index: 1}) {
		t.Fatalf("down through armor focus=%+v handled=%v", focus, handled)
	}
}

func TestCreativeKeyboardInventorySlotUsesMouseClickSemantics(t *testing.T) {
	inv := &inventory.PlayerInventory{}
	inv.Slots[9] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 12}
	cursor := inventory.ItemStack{}
	if !applyCreativeInventoryKeyboardSlot(inv, &cursor, 9, 1, false) || cursor.ItemID != inventory.ItemStone || cursor.Count != 12 || !inv.Slots[9].IsEmpty() {
		t.Fatalf("left activation cursor=%+v slot=%+v", cursor, inv.Slots[9])
	}
	if !applyCreativeInventoryKeyboardSlot(inv, &cursor, 10, 2, false) || cursor.Count != 11 || inv.Slots[10].Count != 1 {
		t.Fatalf("right activation cursor=%+v slot=%+v", cursor, inv.Slots[10])
	}
	if !applyCreativeInventoryKeyboardSlot(inv, &cursor, 10, 1, true) || inv.Slots[0].Count != 1 || !inv.Slots[10].IsEmpty() {
		t.Fatalf("shift activation hotbar=%+v source=%+v", inv.Slots[0], inv.Slots[10])
	}
}

func TestCreativeKeyboardArmorSlotUsesMouseClickSemantics(t *testing.T) {
	inv := &inventory.PlayerInventory{}
	inv.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemLeatherHelmet, Count: 1}
	cursor := inventory.ItemStack{}
	if !applyCreativeInventoryKeyboardSlot(inv, &cursor, 0, 1, false) {
		t.Fatal("could not pick helmet up from hotbar")
	}
	if !applyCreativeArmorKeyboardSlot(inv, &cursor, 3, 1, false) || inv.Armor[3].ItemID != inventory.ItemLeatherHelmet || !cursor.IsEmpty() {
		t.Fatalf("helmet equip cursor=%+v armor=%+v", cursor, inv.Armor)
	}
	if !applyCreativeArmorKeyboardSlot(inv, &cursor, 3, 1, true) || !inv.Armor[3].IsEmpty() || inv.Slots[0].ItemID != inventory.ItemLeatherHelmet {
		t.Fatalf("shift remove armor=%+v hotbar=%+v", inv.Armor, inv.Slots[0])
	}
}

func TestNewClientDefaultsCreativeInventoryToSearch(t *testing.T) {
	client := NewClient("", "test", false, 320, 240)
	if client.creativeTab != inventory.CreativeAll {
		t.Fatalf("initial creative tab = %d, want search (%d)", client.creativeTab, inventory.CreativeAll)
	}
}

func TestSpyglassIsInCreativeToolsCatalog(t *testing.T) {
	item, ok := inventory.ModernCreativeItemByID(inventory.ItemSpyglass)
	if !ok || item.Name != "minecraft:spyglass" || item.Category != inventory.CreativeTools || item.MaxStack != 1 {
		t.Fatalf("spyglass definition = %+v, found=%t", item, ok)
	}
	if got := inventory.GetMaxStackSize(inventory.ItemSpyglass); got != 1 {
		t.Fatalf("spyglass maximum stack size = %d, want 1", got)
	}
	items := inventory.SearchCreativeCatalog(inventory.CreativeTools, "spyglass")
	if len(items) != 1 || items[0].ID != inventory.ItemSpyglass {
		t.Fatalf("search for spyglass = %+v", items)
	}
}

func TestTridentUsesOfficialCombatCatalogAndItemProperties(t *testing.T) {
	item, ok := inventory.ModernCreativeItemByID(inventory.ItemTrident)
	if !ok || item.Name != "minecraft:trident" || item.Category != inventory.CreativeCombat || item.Texture != "trident" || item.MaxStack != 1 {
		t.Fatalf("trident definition = %+v, found=%t", item, ok)
	}
	tool, ok := inventory.GetToolProperties(inventory.ItemTrident)
	if !ok || tool.MaxDurability != 250 || tool.AttackDamage != 9 {
		t.Fatalf("trident melee properties = %+v, found=%t", tool, ok)
	}
	if inventory.GetMaxStackSize(inventory.ItemTrident) != 1 {
		t.Fatal("trident should not stack")
	}
	found := false
	for _, entry := range inventory.CreativeCatalog(inventory.CreativeCombat) {
		if entry.ID == inventory.ItemTrident {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("trident is absent from the creative combat tab")
	}
}

func TestCreativeHotbarNumberKeyCopiesCatalogItem(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	items := []inventory.CreativeItem{{ID: inventory.ItemStone}}
	if !applyCreativeHotbarKey(inv, render.GUISlotHit{Type: render.SlotCreativeItem, Index: 0}, items, 4) {
		t.Fatal("catalog item shortcut was not handled")
	}
	if got := inv.Slots[4]; got.ItemID != inventory.ItemStone || got.Count != inventory.GetMaxStackSize(inventory.ItemStone) {
		t.Fatalf("hotbar slot = %+v, want a maximum stone stack", got)
	}
}

func TestCreativeHotbarNumberKeyPreservesCatalogItemComponents(t *testing.T) {
	items := inventory.SearchCreativeCatalog(inventory.CreativeFood, "minecraft:potion")
	var water inventory.CreativeItem
	found := false
	for _, item := range items {
		if item.ID == inventory.ItemWaterPotion {
			water, found = item, true
			break
		}
	}
	if !found {
		t.Fatalf("water potion missing from %d potion catalog entries", len(items))
	}
	inv := inventory.NewPlayerInventory()
	if !applyCreativeHotbarKey(inv, render.GUISlotHit{Type: render.SlotCreativeItem, Index: 0}, []inventory.CreativeItem{water}, 0) {
		t.Fatal("number-key shortcut did not copy potion")
	}
	if !inventory.IsWaterPotion(inv.Slots[0]) {
		t.Fatalf("hotbar shortcut lost potion components: %+v", inv.Slots[0])
	}
}

func TestCreativeHotbarNumberKeySwapsInventorySlot(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 32}
	inv.Slots[12] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 7}
	if !applyCreativeHotbarKey(inv, render.GUISlotHit{Type: render.SlotInventory, Index: 12}, nil, 0) {
		t.Fatal("inventory swap shortcut was not handled")
	}
	if inv.Slots[0].ItemID != inventory.ItemDiamond || inv.Slots[0].Count != 7 || inv.Slots[12].ItemID != inventory.ItemStone || inv.Slots[12].Count != 32 {
		t.Fatalf("inventory/hotbar stacks were not swapped: hotbar=%+v inventory=%+v", inv.Slots[0], inv.Slots[12])
	}
}

func TestCreativeHotbarNumberKeyCopiesPresetStackData(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	var presets inventory.CreativeHotbarPresets
	presets[2][3] = inventory.ItemStack{ItemID: 267, Count: 1, Damage: 12}
	if !applyCreativeHotbarKey(inv, render.GUISlotHit{Type: render.SlotCreativeItem, Index: 21}, nil, 5, presets) {
		t.Fatal("preset item shortcut was not handled")
	}
	if got := inv.Slots[5]; got.ItemID != 267 || got.Count != 1 || got.Damage != 12 {
		t.Fatalf("hotbar item = %+v, want preset item with durability", got)
	}
}

func TestCreativeHotbarNumberKeyRejectsInvalidTargets(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 9}
	if applyCreativeHotbarKey(inv, render.GUISlotHit{Type: render.SlotInventory, Index: 0}, nil, 0) {
		t.Fatal("same-slot swap should be ignored")
	}
	if applyCreativeHotbarKey(inv, render.GUISlotHit{Type: render.SlotCreativeItem, Index: 2}, []inventory.CreativeItem{{ID: inventory.ItemStone}}, 1) {
		t.Fatal("out-of-range catalog index should be ignored")
	}
	if applyCreativeHotbarKey(inv, render.GUISlotHit{Type: render.SlotCreativeItem, Index: 0}, []inventory.CreativeItem{{ID: inventory.ItemStone}}, 9) {
		t.Fatal("out-of-range hotbar slot should be ignored")
	}
	if inv.Slots[0].Count != 9 || !inv.Slots[1].IsEmpty() {
		t.Fatalf("invalid shortcut changed inventory: %+v", inv.Slots[:2])
	}
}

func TestCreativeOffhandSlotUsesCreativeClickSemantics(t *testing.T) {
	t.Run("split", func(t *testing.T) {
		inv := inventory.NewPlayerInventory()
		cursor := inventory.ItemStack{}
		inv.Offhand = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 12}
		if !applyCreativeOffhandClick(inv, &cursor, 2, false) || cursor != (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 6}) || inv.Offhand.Count != 6 {
			t.Fatalf("right click offhand: cursor=%+v offhand=%+v", cursor, inv.Offhand)
		}
	})
	t.Run("swap", func(t *testing.T) {
		inv := inventory.NewPlayerInventory()
		cursor := inventory.ItemStack{ItemID: inventory.ItemStone, Count: 2}
		inv.Offhand = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 6}
		if !applyCreativeOffhandClick(inv, &cursor, 1, false) || cursor != (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 6}) || inv.Offhand != (inventory.ItemStack{ItemID: inventory.ItemStone, Count: 2}) {
			t.Fatalf("left click offhand: cursor=%+v offhand=%+v", cursor, inv.Offhand)
		}
	})
	t.Run("middle-click copy", func(t *testing.T) {
		inv := inventory.NewPlayerInventory()
		cursor := inventory.ItemStack{}
		inv.Offhand = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 6}
		if !applyCreativeOffhandClick(inv, &cursor, 3, false) || cursor.Count != inventory.GetMaxStackSize(inventory.ItemDiamond) {
			t.Fatalf("middle click did not copy max stack: cursor=%+v", cursor)
		}
	})
	t.Run("shift transfer", func(t *testing.T) {
		inv := inventory.NewPlayerInventory()
		cursor := inventory.ItemStack{}
		inv.Offhand = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 6}
		if !applyCreativeOffhandClick(inv, &cursor, 1, true) || inv.Slots[0] != (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 6}) || !inv.Offhand.IsEmpty() {
			t.Fatalf("shift-click did not quick-transfer offhand: slot=%+v offhand=%+v", inv.Slots[0], inv.Offhand)
		}
	})
}

func TestCreativeCursorDragLeftDistributesEvenly(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	cursor := inventory.ItemStack{ItemID: inventory.ItemStone, Count: 12}
	placed := distributeCreativeCursor(inv, &cursor, []int{0, 1, 2}, 1)
	if placed != 12 || !cursor.IsEmpty() {
		t.Fatalf("placed=%d cursor=%+v, want all 12 placed", placed, cursor)
	}
	for i := 0; i < 3; i++ {
		if got := inv.Slots[i]; got.ItemID != inventory.ItemStone || got.Count != 4 {
			t.Fatalf("slot %d = %+v, want 4 stone", i, got)
		}
	}
}

func TestCreativeCursorDragRightPlacesOnePerSlot(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	cursor := inventory.ItemStack{ItemID: inventory.ItemStone, Count: 3}
	placed := distributeCreativeCursor(inv, &cursor, []int{0, 1, 2, 3}, 2)
	if placed != 3 || cursor.Count != 0 || !cursor.IsEmpty() {
		t.Fatalf("placed=%d cursor=%+v, want 3 placed and empty cursor", placed, cursor)
	}
	for i := 0; i < 3; i++ {
		if got := inv.Slots[i]; got.ItemID != inventory.ItemStone || got.Count != 1 {
			t.Fatalf("slot %d = %+v, want 1 stone", i, got)
		}
	}
	if !inv.Slots[3].IsEmpty() {
		t.Fatalf("fourth target should stay empty: %+v", inv.Slots[3])
	}
}

func TestCreativeCursorDragMergesCompatibleStacksAndCapsSlots(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 63}
	cursor := inventory.ItemStack{ItemID: inventory.ItemStone, Count: 5}
	placed := distributeCreativeCursor(inv, &cursor, []int{0, 1}, 2)
	if placed != 2 || cursor.Count != 3 || inv.Slots[0].Count != 64 || inv.Slots[1].Count != 1 {
		t.Fatalf("placed=%d cursor=%+v slots=%+v", placed, cursor, inv.Slots[:2])
	}
}

func TestCreativeCursorDragSkipsIncompatibleAndInvalidTargets(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 4}
	cursor := inventory.ItemStack{ItemID: inventory.ItemStone, Count: 2}
	placed := distributeCreativeCursor(inv, &cursor, []int{0, -1, 1, 1, len(inv.Slots)}, 2)
	if placed != 1 || cursor.Count != 1 || inv.Slots[0].Count != 4 || inv.Slots[1].Count != 1 {
		t.Fatalf("placed=%d cursor=%+v slots=%+v", placed, cursor, inv.Slots[:2])
	}
}

func TestCreativePresetSlotClickTakesAndPlacesWithVanillaSemantics(t *testing.T) {
	var presets inventory.CreativeHotbarPresets
	presets[0][2] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 12, Damage: 3}
	cursor := inventory.ItemStack{}
	if !applyCreativeHotbarPresetClick(&presets, &cursor, 2, 2) {
		t.Fatal("right-click did not take half of saved preset stack")
	}
	if cursor.ItemID != inventory.ItemStone || cursor.Count != 6 || cursor.Damage != 3 || presets[0][2].Count != 6 {
		t.Fatalf("right-click take cursor=%+v slot=%+v", cursor, presets[0][2])
	}
	if !applyCreativeHotbarPresetClick(&presets, &cursor, 3, 1) {
		t.Fatal("left-click did not place cursor into an empty preset slot")
	}
	if !cursor.IsEmpty() || presets[0][3] != (inventory.ItemStack{ItemID: inventory.ItemStone, Count: 6, Damage: 3}) {
		t.Fatalf("left-click place cursor=%+v target=%+v", cursor, presets[0][3])
	}
}

func TestCreativePresetDragDistributesAndPersistsStackData(t *testing.T) {
	var presets inventory.CreativeHotbarPresets
	presets[1][0] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 62, Damage: 4}
	cursor := inventory.ItemStack{ItemID: inventory.ItemStone, Count: 6, Damage: 4}
	placed := distributeCreativePresetCursor(&presets, &cursor, []int{9, 10, 10, 99}, 1)
	if placed != 5 || cursor.Count != 1 {
		t.Fatalf("placed=%d cursor=%+v, want 5 placed and one remaining", placed, cursor)
	}
	if presets[1][0] != (inventory.ItemStack{ItemID: inventory.ItemStone, Count: 64, Damage: 4}) || presets[1][1] != (inventory.ItemStack{ItemID: inventory.ItemStone, Count: 3, Damage: 4}) {
		t.Fatalf("preset stacks after drag = %+v %+v", presets[1][0], presets[1][1])
	}
}

func TestCreativePresetDragExcludesSourceAndDuplicateTargets(t *testing.T) {
	drag := creativeInventoryDrag{SourcePresetIndex: 4, SourceIsPreset: true}
	drag.addPresetTarget(4)
	drag.addPresetTarget(5)
	drag.addPresetTarget(5)
	if len(drag.TargetPresetSlots) != 1 || drag.TargetPresetSlots[0] != 5 {
		t.Fatalf("preset targets=%v, want only slot 5", drag.TargetPresetSlots)
	}
	drag.reset()
	if drag.Active || len(drag.TargetPresetSlots) != 0 || drag.SourceIsPreset {
		t.Fatalf("drag reset left stale state: %+v", drag)
	}
}

func TestCreativeCatalogWheelUsesWin32NotchesAndRetainsRemainder(t *testing.T) {
	row, remainder := scrollCreativeCatalog(5, 60, 20, 0)
	if row != 5 || remainder != 60 {
		t.Fatalf("half-notch up = row %d remainder %d, want row 5 remainder 60", row, remainder)
	}
	row, remainder = scrollCreativeCatalog(row, 60, 20, remainder)
	if row != 4 || remainder != 0 {
		t.Fatalf("second half-notch up = row %d remainder %d, want row 4 remainder 0", row, remainder)
	}
	row, remainder = scrollCreativeCatalog(row, -360, 20, remainder)
	if row != 7 || remainder != 0 {
		t.Fatalf("three notches down = row %d remainder %d, want row 7 remainder 0", row, remainder)
	}
}

func TestCreativeCatalogWheelClampsAndClearsOutwardRemainder(t *testing.T) {
	row, remainder := scrollCreativeCatalog(1, 360, 20, 0)
	if row != 0 || remainder != 0 {
		t.Fatalf("scroll past top = row %d remainder %d, want both zero", row, remainder)
	}
	row, remainder = scrollCreativeCatalog(19, -360, 20, 0)
	if row != 20 || remainder != 0 {
		t.Fatalf("scroll past bottom = row %d remainder %d, want row 20 remainder 0", row, remainder)
	}
	row, remainder = scrollCreativeCatalog(9, 120, 0, 60)
	if row != 0 || remainder != 0 {
		t.Fatalf("non-scrollable catalog = row %d remainder %d, want both zero", row, remainder)
	}
}
