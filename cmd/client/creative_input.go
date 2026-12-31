package main

import (
	"unicode"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
)

func editCreativeSearchKey(query string, cursor, anchor, key int, extend bool) (string, int, int, bool) {
	runes := []rune(query)
	cursor = max(0, min(cursor, len(runes)))
	anchor = max(0, min(anchor, len(runes)))
	start, end := min(cursor, anchor), max(cursor, anchor)
	if key == 0x08 || key == 0x2E { // Backspace / Delete
		if start != end {
			runes = append(runes[:start], runes[end:]...)
			cursor, anchor = start, start
		} else if key == 0x08 && cursor > 0 {
			runes = append(runes[:cursor-1], runes[cursor:]...)
			cursor--
			anchor = cursor
		} else if key == 0x2E && cursor < len(runes) {
			runes = append(runes[:cursor], runes[cursor+1:]...)
			anchor = cursor
		}
		return string(runes), cursor, anchor, true
	}
	moveTo := cursor
	switch key {
	case 0x25: // Left
		if !extend && start != end {
			moveTo = start
		} else if moveTo > 0 {
			moveTo--
		}
	case 0x27: // Right
		if !extend && start != end {
			moveTo = end
		} else if moveTo < len(runes) {
			moveTo++
		}
	case 0x24: // Home
		moveTo = 0
	case 0x23: // End
		moveTo = len(runes)
	default:
		return query, cursor, anchor, false
	}
	if extend {
		cursor = moveTo
	} else {
		cursor, anchor = moveTo, moveTo
	}
	return query, cursor, anchor, true
}

func insertCreativeSearchRune(query string, cursor, anchor int, ch rune, maxRunes int) (string, int, int, bool) {
	runes := []rune(query)
	cursor = max(0, min(cursor, len(runes)))
	anchor = max(0, min(anchor, len(runes)))
	start, end := min(cursor, anchor), max(cursor, anchor)
	if start == end && len(runes) >= maxRunes || start != end && len(runes)-(end-start) >= maxRunes {
		return query, cursor, anchor, false
	}
	runes = append(runes[:start], append([]rune{ch}, runes[end:]...)...)
	cursor = start + 1
	return string(runes), cursor, cursor, true
}

func replaceCreativeSearchSelection(query string, cursor, anchor int, replacement string, maxRunes int) (string, int, int, bool) {
	runes := []rune(query)
	cursor = max(0, min(cursor, len(runes)))
	anchor = max(0, min(anchor, len(runes)))
	start, end := min(cursor, anchor), max(cursor, anchor)
	insert := make([]rune, 0, len([]rune(replacement)))
	for _, ch := range replacement {
		if !unicode.IsControl(ch) {
			insert = append(insert, ch)
		}
	}
	if len(runes)-(end-start)+len(insert) > maxRunes {
		insert = insert[:max(0, maxRunes-(len(runes)-(end-start)))]
	}
	updated := make([]rune, 0, len(runes)-(end-start)+len(insert))
	updated = append(updated, runes[:start]...)
	updated = append(updated, insert...)
	updated = append(updated, runes[end:]...)
	newCursor := start + len(insert)
	return string(updated), newCursor, newCursor, string(updated) != query
}

// scrollCreativeCatalog converts Win32 wheel deltas (120 units per notch) into
// catalog rows while retaining high-resolution partial-wheel movement.
func scrollCreativeCatalog(current, delta, maxScroll, remainder int) (int, int) {
	if maxScroll <= 0 {
		return 0, 0
	}
	total := delta + remainder
	steps := total / 120
	remainder = total - steps*120
	current -= steps
	if current < 0 {
		current = 0
		if remainder > 0 {
			remainder = 0
		}
	} else if current > maxScroll {
		current = maxScroll
		if remainder < 0 {
			remainder = 0
		}
	}
	return current, remainder
}

// moveCreativeKeyboardFocus mirrors the Creative inventory's tab and item
// groups. The returned category changes only when Enter/Space activates a tab.
func moveCreativeKeyboardFocus(focus render.GUISlotHit, key int, shift bool, category inventory.CreativeCategory, query string, scrollRow int, presetValues ...inventory.CreativeHotbarPresets) (render.GUISlotHit, inventory.CreativeCategory, int, bool) {
	if key == 0x09 { // Tab cycles between the tab and item groups.
		if category == inventory.CreativeInventory {
			if shift {
				switch focus.Type {
				case render.SlotCreativeTrash:
					return render.GUISlotHit{Type: render.SlotOffhand, Index: 0}, category, scrollRow, true
				case render.SlotOffhand:
					return render.GUISlotHit{Type: render.SlotCreativeArmor, Index: 0}, category, scrollRow, true
				case render.SlotCreativeArmor:
					return render.GUISlotHit{Type: render.SlotInventory, Index: 9}, category, scrollRow, true
				case render.SlotInventory:
					return render.GUISlotHit{Type: render.SlotCreativeTab, Index: int(category)}, category, scrollRow, true
				case render.SlotCreativeTab:
					return render.GUISlotHit{Type: render.SlotCreativeTrash, Index: 0}, category, scrollRow, true
				}
			} else {
				switch focus.Type {
				case render.SlotCreativeTab:
					return render.GUISlotHit{Type: render.SlotInventory, Index: 9}, category, scrollRow, true
				case render.SlotInventory:
					return render.GUISlotHit{Type: render.SlotCreativeArmor, Index: 0}, category, scrollRow, true
				case render.SlotCreativeArmor:
					return render.GUISlotHit{Type: render.SlotOffhand, Index: 0}, category, scrollRow, true
				case render.SlotOffhand:
					return render.GUISlotHit{Type: render.SlotCreativeTrash, Index: 0}, category, scrollRow, true
				case render.SlotCreativeTrash:
					return render.GUISlotHit{Type: render.SlotCreativeTab, Index: int(category)}, category, scrollRow, true
				}
			}
		}
		if focus.Type == render.SlotInventory || focus.Type == render.SlotCreativeArmor || focus.Type == render.SlotOffhand || focus.Type == render.SlotCreativeTrash {
			return render.GUISlotHit{Type: render.SlotCreativeTab, Index: int(category)}, category, scrollRow, true
		}
		if shift {
			if focus.Type == render.SlotCreativeTab {
				if category == inventory.CreativeInventory {
					return render.GUISlotHit{Type: render.SlotInventory, Index: 9}, category, scrollRow, true
				}
				return render.GUISlotHit{Type: render.SlotCreativeItem, Index: 0}, category, scrollRow, true
			}
			return render.GUISlotHit{Type: render.SlotCreativeTab, Index: int(category)}, category, scrollRow, true
		}
		if focus.Type == render.SlotCreativeTab {
			if category == inventory.CreativeInventory {
				return render.GUISlotHit{Type: render.SlotInventory, Index: 9}, category, scrollRow, true
			}
			return render.GUISlotHit{Type: render.SlotCreativeItem, Index: 0}, category, scrollRow, true
		}
		return render.GUISlotHit{Type: render.SlotCreativeTab, Index: int(category)}, category, scrollRow, true
	}
	if key == 0x0D || key == 0x20 { // Enter / Space activates the focused control.
		return focus, category, scrollRow, focus.Type == render.SlotCreativeTab || focus.Type == render.SlotCreativeItem
	}
	if key != 0x25 && key != 0x26 && key != 0x27 && key != 0x28 {
		return focus, category, scrollRow, false
	}
	if focus.Type == render.SlotCreativeTab {
		operatorTab := inventory.CreativeCategory(-1)
		if render.CreativeOperatorTabEnabled() {
			operatorTab = inventory.CreativeOperator
		}
		rows := [2][7]inventory.CreativeCategory{
			{inventory.CreativeBlocks, inventory.CreativeDecoration, inventory.CreativeNatural, inventory.CreativeFunctional, inventory.CreativeRedstone, inventory.CreativeHotbar, inventory.CreativeAll},
			{inventory.CreativeTools, inventory.CreativeCombat, inventory.CreativeFood, inventory.CreativeMaterials, inventory.CreativeSpawnEggs, operatorTab, inventory.CreativeInventory},
		}
		row, col := 0, -1
		for r := range rows {
			for c, tab := range rows[r] {
				if int(tab) == focus.Index {
					row, col = r, c
				}
			}
		}
		if col < 0 {
			col = 6
		}
		switch key {
		case 0x25:
			for col > 0 {
				col--
				if rows[row][col] >= 0 {
					break
				}
			}
		case 0x27:
			for col < 6 {
				col++
				if rows[row][col] >= 0 {
					break
				}
			}
		case 0x26, 0x28:
			other := 1 - row
			if rows[other][col] >= 0 {
				row = other
			}
		}
		return render.GUISlotHit{Type: render.SlotCreativeTab, Index: int(rows[row][col])}, category, scrollRow, true
	}
	if focus.Type == render.SlotInventory && category == inventory.CreativeInventory {
		index := focus.Index
		if index < 0 || index >= 36 {
			index = 9
		}
		col, row := index, -1
		if index >= 9 {
			col = (index - 9) % 9
			row = (index - 9) / 9
		}
		switch key {
		case 0x25:
			if col > 0 {
				col--
			}
		case 0x27:
			if col < 8 {
				col++
			}
		case 0x26:
			if index < 9 {
				index = 27 + col
			} else if row > 0 {
				index -= 9
			}
		case 0x28:
			if index < 9 {
				return focus, category, scrollRow, true
			} else if row < 2 {
				index += 9
			} else {
				index = col
			}
		}
		if key == 0x25 || key == 0x27 {
			if index < 9 {
				index = col
			} else {
				index = 9 + row*9 + col
			}
		}
		return render.GUISlotHit{Type: render.SlotInventory, Index: index}, category, scrollRow, true
	}
	if category == inventory.CreativeInventory && focus.Type == render.SlotCreativeArmor {
		index := max(0, min(focus.Index, 3))
		switch key {
		case 0x26:
			index = max(0, index-1)
		case 0x28:
			index = min(3, index+1)
		case 0x25:
			return render.GUISlotHit{Type: render.SlotInventory, Index: 9}, category, scrollRow, true
		case 0x27:
			return render.GUISlotHit{Type: render.SlotOffhand, Index: 0}, category, scrollRow, true
		}
		return render.GUISlotHit{Type: render.SlotCreativeArmor, Index: index}, category, scrollRow, true
	}
	if category == inventory.CreativeInventory && focus.Type == render.SlotOffhand {
		if key == 0x25 {
			return render.GUISlotHit{Type: render.SlotCreativeArmor, Index: 0}, category, scrollRow, true
		}
		if key == 0x27 {
			return render.GUISlotHit{Type: render.SlotCreativeTrash, Index: 0}, category, scrollRow, true
		}
		return focus, category, scrollRow, true
	}
	if category == inventory.CreativeInventory && focus.Type == render.SlotCreativeTrash {
		if key == 0x25 {
			return render.GUISlotHit{Type: render.SlotOffhand, Index: 0}, category, scrollRow, true
		}
		return focus, category, scrollRow, true
	}
	if focus.Type != render.SlotCreativeItem {
		return focus, category, scrollRow, false
	}
	items := inventory.SearchCreativeCatalogView(category, query)
	if category == inventory.CreativeHotbar && len(presetValues) > 0 {
		items = render.CreativeHotbarCatalog(presetValues[0])
	}
	if len(items) == 0 {
		return focus, category, scrollRow, false
	}
	index := max(0, min(focus.Index, len(items)-1))
	switch key {
	case 0x25:
		if index%9 > 0 {
			index--
		}
	case 0x27:
		if index%9 < 8 && index+1 < len(items) {
			index++
		}
	case 0x26:
		index = max(0, index-9)
	case 0x28:
		index = min(len(items)-1, index+9)
	}
	maxScroll := creativeCatalogMaxScroll(category, query)
	row := index / 9
	if row < scrollRow {
		scrollRow = row
	} else if row >= (scrollRow + 5) {
		scrollRow = row - 4
	}
	scrollRow = max(0, min(scrollRow, maxScroll))
	return render.GUISlotHit{Type: render.SlotCreativeItem, Index: index}, category, scrollRow, true
}

type creativeInventoryDrag struct {
	Active            bool
	Button            int
	StartIndex        int
	TargetSlots       []int
	TargetPresetSlots []int
	SourcePresetIndex int
	SourceIsPreset    bool
}

func (drag *creativeInventoryDrag) addPresetTarget(index int) {
	if drag == nil || index < 0 || drag.SourceIsPreset && index == drag.SourcePresetIndex {
		return
	}
	for _, existing := range drag.TargetPresetSlots {
		if existing == index {
			return
		}
	}
	drag.TargetPresetSlots = append(drag.TargetPresetSlots, index)
}

func (drag *creativeInventoryDrag) addTarget(index int) {
	if drag == nil || index < 0 {
		return
	}
	for _, existing := range drag.TargetSlots {
		if existing == index {
			return
		}
	}
	drag.TargetSlots = append(drag.TargetSlots, index)
}

// applyCreativeHotbarPresetClick applies the normal left/right slot click rules
// to one saved creative hotbar preset slot.
func applyCreativeHotbarPresetClick(presets *inventory.CreativeHotbarPresets, cursor *inventory.ItemStack, index, button int) bool {
	if presets == nil || cursor == nil || index < 0 || index >= 81 || (button != 1 && button != 2) {
		return false
	}
	slot := &presets[index/9][index%9]
	oldSlot, oldCursor := *slot, *cursor
	if button == 1 {
		inventory.HandleSlotLeftClick(cursor, slot)
	} else {
		inventory.HandleSlotRightClick(cursor, slot)
	}
	return *slot != oldSlot || *cursor != oldCursor
}

func applyCreativeInventoryKeyboardSlot(inv *inventory.PlayerInventory, cursor *inventory.ItemStack, index, button int, shift bool) bool {
	if inv == nil || cursor == nil || index < 0 || index >= len(inv.Slots) || (button != 1 && button != 2) {
		return false
	}
	slot := &inv.Slots[index]
	if shift {
		if slot.IsEmpty() {
			return false
		}
		start, end := 0, 9
		if index < 9 {
			start, end = 9, 36
		}
		for dst := start; dst < end; dst++ {
			if inv.Slots[dst].IsEmpty() {
				inv.Slots[dst] = *slot
				*slot = inventory.ItemStack{}
				return true
			}
		}
		return false
	}
	oldCursor, oldSlot := *cursor, *slot
	if button == 1 {
		handleSlotLeftClick(cursor, slot)
	} else {
		handleSlotRightClick(cursor, slot)
	}
	return *cursor != oldCursor || *slot != oldSlot
}

func applyCreativeArmorKeyboardSlot(inv *inventory.PlayerInventory, cursor *inventory.ItemStack, index, button int, shift bool) bool {
	if inv == nil || cursor == nil || index < 0 || index >= len(inv.Armor) || (button != 1 && button != 2) {
		return false
	}
	slot := &inv.Armor[index]
	if shift {
		if slot.IsEmpty() {
			return false
		}
		for dst := range inv.Slots {
			if inv.Slots[dst].IsEmpty() {
				inv.Slots[dst] = *slot
				*slot = inventory.ItemStack{}
				return true
			}
		}
		return false
	}
	oldCursor, oldSlot := *cursor, *slot
	inventory.HandleArmorSlotClick(cursor, slot, index, button)
	return *cursor != oldCursor || *slot != oldSlot
}

// distributeCreativePresetCursor implements creative quick-craft over saved
// hotbar slots: left-drag divides evenly, right-drag puts one in each slot.
func distributeCreativePresetCursor(presets *inventory.CreativeHotbarPresets, cursor *inventory.ItemStack, targets []int, button int) int {
	if presets == nil || cursor == nil || cursor.IsEmpty() || (button != 1 && button != 2) {
		return 0
	}
	maxStack := inventory.GetMaxStackSize(cursor.ItemID)
	if maxStack <= 0 {
		return 0
	}
	eligible := make([]int, 0, len(targets))
	seen := make(map[int]struct{}, len(targets))
	for _, index := range targets {
		if index < 0 || index >= 81 {
			continue
		}
		if _, exists := seen[index]; exists {
			continue
		}
		seen[index] = struct{}{}
		slot := presets[index/9][index%9]
		if !slot.IsEmpty() && (slot.ItemID != cursor.ItemID || slot.Damage != cursor.Damage) {
			continue
		}
		if slot.Count >= maxStack {
			continue
		}
		eligible = append(eligible, index)
	}
	if len(eligible) > cursor.Count {
		eligible = eligible[:cursor.Count]
	}
	if len(eligible) == 0 {
		return 0
	}
	perSlot := 1
	if button == 1 {
		perSlot = cursor.Count / len(eligible)
		if perSlot == 0 {
			return 0
		}
	}
	placed := 0
	for _, index := range eligible {
		slot := &presets[index/9][index%9]
		add := min(perSlot, maxStack-slot.Count, cursor.Count-placed)
		if add <= 0 {
			continue
		}
		if slot.IsEmpty() {
			*slot = inventory.ItemStack{ItemID: cursor.ItemID, Damage: cursor.Damage}
		}
		slot.Count += add
		placed += add
	}
	cursor.Count -= placed
	if cursor.Count <= 0 {
		*cursor = inventory.ItemStack{}
	}
	return placed
}

func (drag *creativeInventoryDrag) reset() {
	if drag == nil {
		return
	}
	*drag = creativeInventoryDrag{}
}

// applyCreativeHotbarKey applies the creative inventory number-key shortcut to
// the hovered catalog item or player inventory slot.
func applyCreativeHotbarKey(inv *inventory.PlayerInventory, hit render.GUISlotHit, items []inventory.CreativeItem, hotbarSlot int, presets ...inventory.CreativeHotbarPresets) bool {
	if inv == nil || hotbarSlot < 0 || hotbarSlot >= 9 {
		return false
	}
	switch hit.Type {
	case render.SlotCreativeItem:
		if len(presets) > 0 && hit.Index >= 0 && hit.Index < 81 {
			stack := presets[0][hit.Index/9][hit.Index%9]
			if stack.IsEmpty() {
				return false
			}
			stack.Count = inventory.GetMaxStackSize(stack.ItemID)
			inv.Slots[hotbarSlot] = stack
			return true
		}
		if hit.Index < 0 || hit.Index >= len(items) {
			return false
		}
		item := items[hit.Index]
		if item.ID <= 0 {
			return false
		}
		inv.Slots[hotbarSlot] = inventory.CreativeStackFromItem(item, 1)
		return true
	case render.SlotInventory:
		if hit.Index < 0 || hit.Index >= len(inv.Slots) || hit.Index == hotbarSlot {
			return false
		}
		inv.Slots[hotbarSlot], inv.Slots[hit.Index] = inv.Slots[hit.Index], inv.Slots[hotbarSlot]
		return true
	default:
		return false
	}
}

// applyCreativeOffhandClick uses the same creative cursor rules as a player
// slot and supports shift-click transfer back into the main inventory.
func applyCreativeOffhandClick(inv *inventory.PlayerInventory, cursor *inventory.ItemStack, button int, shift bool) bool {
	if inv == nil || cursor == nil {
		return false
	}
	slot := &inv.Offhand
	oldSlot, oldCursor := *slot, *cursor
	switch button {
	case 1:
		if shift && !slot.IsEmpty() {
			for index := range inv.Slots {
				if inv.Slots[index].IsEmpty() {
					inv.Slots[index], *slot = *slot, inventory.ItemStack{}
					break
				}
			}
		} else {
			inventory.HandleSlotLeftClick(cursor, slot)
		}
	case 2:
		inventory.HandleSlotRightClick(cursor, slot)
	case 3:
		if !slot.IsEmpty() {
			*cursor = inventory.CreativeItemStack(slot.ItemID, 3)
		}
	default:
		return false
	}
	return *slot != oldSlot || *cursor != oldCursor
}

// distributeCreativeCursor applies the vanilla creative quick-craft modes:
// left-drag divides the cursor stack evenly; right-drag places one per slot.
func distributeCreativeCursor(inv *inventory.PlayerInventory, cursor *inventory.ItemStack, targets []int, button int) int {
	if inv == nil || cursor == nil || cursor.IsEmpty() || (button != 1 && button != 2) {
		return 0
	}
	maxStack := inventory.GetMaxStackSize(cursor.ItemID)
	if maxStack <= 0 {
		return 0
	}
	eligible := make([]int, 0, len(targets))
	seen := make(map[int]struct{}, len(targets))
	for _, index := range targets {
		if index < 0 || index >= len(inv.Slots) {
			continue
		}
		if _, exists := seen[index]; exists {
			continue
		}
		seen[index] = struct{}{}
		slot := inv.Slots[index]
		if !slot.IsEmpty() && (slot.ItemID != cursor.ItemID || slot.Damage != cursor.Damage) {
			continue
		}
		if slot.Count >= maxStack {
			continue
		}
		eligible = append(eligible, index)
	}
	if len(eligible) > cursor.Count {
		eligible = eligible[:cursor.Count]
	}
	if len(eligible) == 0 {
		return 0
	}
	perSlot := 1
	if button == 1 {
		perSlot = cursor.Count / len(eligible)
		if perSlot == 0 {
			return 0
		}
	}
	placed := 0
	for _, index := range eligible {
		slot := &inv.Slots[index]
		room := maxStack - slot.Count
		add := min(perSlot, room, cursor.Count-placed)
		if add <= 0 {
			continue
		}
		if slot.IsEmpty() {
			*slot = inventory.ItemStack{ItemID: cursor.ItemID, Damage: cursor.Damage}
		}
		slot.Count += add
		placed += add
	}
	cursor.Count -= placed
	if cursor.Count <= 0 {
		*cursor = inventory.ItemStack{}
	}
	return placed
}
