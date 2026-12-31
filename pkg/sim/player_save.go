package sim

import (
	"fmt"
	"reflect"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// SnapshotPlayerSaveData returns a detached persistence snapshot for one active
// player. Item component trees are deep-cloned before the engine lock is
// released to keep autosaves independent from live inventory mutations.
func (e *Engine) SnapshotPlayerSaveData(playerID int32) (*world.PlayerSaveData, bool, error) {
	if e == nil {
		return nil, false, fmt.Errorf("missing simulation engine")
	}
	e.mu.RLock()
	p := e.Players[playerID]
	if p == nil {
		e.mu.RUnlock()
		return nil, false, nil
	}
	saved := &world.PlayerSaveData{
		X: p.Position.X, Y: p.Position.Y, Z: p.Position.Z,
		Yaw: p.Yaw, Pitch: p.Pitch, Health: p.Health, Air: p.Air,
		Hunger: p.Hunger, Saturation: p.Saturation, Absorption: p.Absorption,
		FreezingTicks: p.FreezingTicks, FreezingDamageTicks: p.FreezingDamageTicks,
		ExperienceLevel: p.Level, ExperiencePoints: p.ExpTotal, ExperienceTotal: p.ExperienceTotal,
		GameMode: p.GameMode,
	}
	if p.Inventory != nil {
		saved.SelectedHotbar = p.Inventory.SelectedHotbar
		for slot, stack := range p.Inventory.Slots {
			if stack.Count > 0 && stack.ItemID > 0 {
				saved.Inventory = append(saved.Inventory, saveItemStack(slot, stack))
			}
		}
		if stack := p.Inventory.Offhand; stack.Count > 0 && stack.ItemID > 0 {
			saved.Inventory = append(saved.Inventory, saveItemStack(world.PlayerOffhandInventorySlot, stack))
		}
		for slot, stack := range p.Inventory.Armor {
			if stack.Count > 0 && stack.ItemID > 0 {
				saved.Armor = append(saved.Armor, saveItemStack(slot, stack))
			}
		}
	}
	for i := 0; i < p.EffectCount && i < len(p.ActiveEffects); i++ {
		if effect := p.ActiveEffects[i]; effect.ID != "" && effect.DurationTicks > 0 {
			saved.Effects = append(saved.Effects, effect)
		}
	}
	clonedInventory, clonedArmor, err := world.ClonePlayerItemStacks(saved.Inventory, saved.Armor)
	e.mu.RUnlock()
	if err != nil {
		return nil, false, err
	}
	saved.Inventory = clonedInventory
	saved.Armor = clonedArmor
	return saved, true, nil
}

func saveItemStack(slot int, stack inventory.ItemStack) world.SavedItemStack {
	return world.SavedItemStack{
		Slot: slot, ItemID: stack.ItemID, Count: stack.Count, Damage: stack.Damage,
		Components:     stack.Components,
		BundleContents: stack.BundleContents, BundleContentCount: stack.BundleContentCount,
	}
}

// RestorePlayerSaveData applies a previously validated world player snapshot
// to an active server player. Invalid item slots or values fail closed.
func (e *Engine) RestorePlayerSaveData(playerID int32, saved *world.PlayerSaveData) error {
	if e == nil || saved == nil {
		return fmt.Errorf("missing simulation or player save data")
	}
	if !validPlayerKinematics(Vec3{X: saved.X, Y: saved.Y, Z: saved.Z}, saved.Yaw, saved.Pitch) ||
		saved.GameMode < 0 || saved.GameMode > 3 || saved.SelectedHotbar < 0 || saved.SelectedHotbar > 8 ||
		saved.Health < 0 || saved.Health > 20 || saved.Hunger < 0 || saved.Hunger > 20 ||
		saved.Air < -20 || saved.Air > 300 || saved.Saturation < 0 || saved.Saturation > float32(saved.Hunger) {
		return fmt.Errorf("invalid saved player state")
	}
	if len(saved.Inventory) > 37 || len(saved.Armor) > 4 || len(saved.Effects) > 16 {
		return fmt.Errorf("saved player inventory or effects exceed supported capacity")
	}
	var restored inventory.PlayerInventory
	restored.SelectedHotbar = saved.SelectedHotbar
	seen := make(map[int]struct{}, len(saved.Inventory))
	for _, stack := range saved.Inventory {
		if err := validateSavedStack(stack); err != nil {
			return err
		}
		if _, duplicate := seen[stack.Slot]; duplicate {
			return fmt.Errorf("duplicate saved inventory slot %d", stack.Slot)
		}
		seen[stack.Slot] = struct{}{}
		if stack.Slot == world.PlayerOffhandInventorySlot {
			restored.Offhand = restoreItemStack(stack)
			continue
		}
		if stack.Slot < 0 || stack.Slot >= len(restored.Slots) {
			return fmt.Errorf("saved inventory slot %d is out of range", stack.Slot)
		}
		restored.Slots[stack.Slot] = restoreItemStack(stack)
	}
	for _, stack := range saved.Armor {
		if err := validateSavedStack(stack); err != nil {
			return err
		}
		if stack.Slot < 0 || stack.Slot >= len(restored.Armor) || !inventory.CanEquipArmor(stack.Slot, stack.ItemID) {
			return fmt.Errorf("invalid saved armor slot %d for item %d", stack.Slot, stack.ItemID)
		}
		if restored.Armor[stack.Slot].Count > 0 {
			return fmt.Errorf("duplicate saved armor slot %d", stack.Slot)
		}
		restored.Armor[stack.Slot] = restoreItemStack(stack)
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	p := e.Players[playerID]
	if p == nil {
		return fmt.Errorf("player %d is not active", playerID)
	}
	p.Position = Vec3{X: saved.X, Y: saved.Y, Z: saved.Z}
	p.SpawnPos = p.Position
	p.Yaw, p.Pitch = saved.Yaw, saved.Pitch
	p.Health, p.Air = saved.Health, saved.Air
	p.Hunger, p.Saturation, p.Absorption = saved.Hunger, saved.Saturation, saved.Absorption
	p.FreezingTicks, p.FreezingDamageTicks = saved.FreezingTicks, saved.FreezingDamageTicks
	p.Level, p.ExpTotal, p.ExperienceTotal = saved.ExperienceLevel, saved.ExperiencePoints, saved.ExperienceTotal
	p.ExpProgress = 0
	if cap := p.ExpBarCap(); cap > 0 {
		p.ExpProgress = float32(p.ExpTotal) / float32(cap)
	}
	p.GameMode = saved.GameMode
	p.Inventory = &restored
	p.EffectCount = len(saved.Effects)
	p.ActiveEffects = [world.MaxActiveStatusEffects]world.PlayerStatusEffect{}
	copy(p.ActiveEffects[:], saved.Effects)
	protection := inventory.CalculateArmorProtection(restored.Armor)
	p.ArmorDefense, p.ArmorToughness = protection.Defense, protection.Toughness
	return nil
}

// SetPlayerSelectedHotbar applies a validated client hotbar selection to the
// authoritative player state.
func (e *Engine) SetPlayerSelectedHotbar(playerID int32, slot int) bool {
	if e == nil || slot < 0 || slot > 8 {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	p := e.Players[playerID]
	if p == nil || p.Inventory == nil {
		return false
	}
	p.Inventory.SelectedHotbar = slot
	return true
}

// PlayerSelectedItemID returns a locked copy of the authoritative selected
// stack's item ID for network actions that must not trust a client tool claim.
func (e *Engine) PlayerSelectedItemID(playerID int32) int32 {
	if e == nil {
		return inventory.ItemAir
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	p := e.Players[playerID]
	if p == nil || p.Inventory == nil {
		return inventory.ItemAir
	}
	return p.Inventory.GetSelectedItem().ItemID
}

// PlayerSelectedItemStack returns a detached copy of the authoritative held
// stack so server actions can inspect components without trusting client data.
func (e *Engine) PlayerSelectedItemStack(playerID int32) inventory.ItemStack {
	if e == nil {
		return inventory.ItemStack{}
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	p := e.Players[playerID]
	if p == nil || p.Inventory == nil {
		return inventory.ItemStack{}
	}
	return p.Inventory.GetSelectedItem().Clone()
}

// PlayerCanPlaceBlockItem validates a server-side placement against the active
// player's game mode and selected stack without trusting a client item ID.
func (e *Engine) PlayerCanPlaceBlockItem(playerID int32, itemID int32) bool {
	if e == nil || !inventory.IsPlaceableBlock(itemID) {
		return false
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	p := e.Players[playerID]
	if p == nil || p.Inventory == nil {
		return false
	}
	if p.GameMode == 1 {
		return true
	}
	if p.GameMode != 0 {
		return false
	}
	selected := p.Inventory.GetSelectedItem()
	return selected.ItemID == itemID && selected.Count > 0
}

// InitializePlayerStarterInventory assigns the project's multiplayer starter
// kit atomically before the new session begins receiving world updates.
func (e *Engine) InitializePlayerStarterInventory(playerID int32) bool {
	if e == nil {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	p := e.Players[playerID]
	if p == nil {
		return false
	}
	p.Inventory = &inventory.PlayerInventory{}
	p.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWoodenPickaxe, Count: 1}
	p.Inventory.Slots[1] = inventory.ItemStack{ItemID: inventory.ItemOakPlanks, Count: 64}
	p.Inventory.Slots[2] = inventory.ItemStack{ItemID: inventory.ItemCobblestone, Count: 64}
	p.Inventory.Slots[3] = inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 64}
	p.Inventory.Slots[4] = inventory.ItemStack{ItemID: 268, Count: 1}
	p.Inventory.Slots[5] = inventory.ItemStack{ItemID: 271, Count: 1}
	p.Inventory.Slots[6] = inventory.ItemStack{ItemID: 269, Count: 1}
	p.Inventory.Slots[7] = inventory.ItemStack{ItemID: inventory.ItemCookedPorkchop, Count: 16}
	p.Inventory.Slots[8] = inventory.ItemStack{ItemID: inventory.ItemApple, Count: 16}
	p.Inventory.SelectedHotbar = 1
	return true
}

func validateSavedStack(stack world.SavedItemStack) error {
	if stack.ItemID <= 0 || stack.Count <= 0 || stack.Count > inventory.GetMaxStackSize(stack.ItemID) || stack.Damage < 0 {
		return fmt.Errorf("invalid saved item stack in slot %d", stack.Slot)
	}
	if _, ok := inventory.ItemRegistryName(stack.ItemID); !ok {
		return fmt.Errorf("unknown saved item id %d", stack.ItemID)
	}
	if inventory.IsBundleItem(stack.ItemID) {
		if !inventory.ValidateBundleContents(stack.ItemID, stack.Count, stack.BundleContents, stack.BundleContentCount) {
			return fmt.Errorf("invalid saved bundle in slot %d", stack.Slot)
		}
	} else if stack.BundleContentCount != 0 || stack.BundleContents != ([inventory.BundleCapacity]inventory.BundleContentStack{}) {
		return fmt.Errorf("non-bundle item in slot %d has bundle contents", stack.Slot)
	}
	return nil
}

func restoreItemStack(stack world.SavedItemStack) inventory.ItemStack {
	return inventory.ItemStack{
		ItemID: stack.ItemID, Count: stack.Count, Damage: stack.Damage,
		Components:     stack.Components,
		BundleContents: stack.BundleContents, BundleContentCount: stack.BundleContentCount,
	}
}

// ApplyPlayerInventorySnapshot replaces only the active player's inventory
// state from a validated player-save snapshot. The temporary NBT slot -107 is
// returned as cursor state; all other player fields remain untouched.
func (e *Engine) ApplyPlayerInventorySnapshot(playerID int32, saved *world.PlayerSaveData) (inventory.ItemStack, error) {
	if e == nil || saved == nil {
		return inventory.ItemStack{}, fmt.Errorf("missing simulation or player inventory snapshot")
	}
	if saved.SelectedHotbar < 0 || saved.SelectedHotbar > 8 || len(saved.Inventory) > 38 || len(saved.Armor) > 4 {
		return inventory.ItemStack{}, fmt.Errorf("invalid player inventory snapshot bounds")
	}
	var cursorSaved *world.SavedItemStack
	var inventorySaved []world.SavedItemStack
	seen := make(map[int]struct{}, len(saved.Inventory))
	for index := range saved.Inventory {
		stack := saved.Inventory[index]
		if err := validateSavedStack(stack); err != nil {
			return inventory.ItemStack{}, err
		}
		if _, duplicate := seen[stack.Slot]; duplicate {
			return inventory.ItemStack{}, fmt.Errorf("duplicate saved inventory slot %d", stack.Slot)
		}
		seen[stack.Slot] = struct{}{}
		switch {
		case stack.Slot == -107:
			copy := stack
			cursorSaved = &copy
		case stack.Slot == world.PlayerOffhandInventorySlot || (stack.Slot >= 0 && stack.Slot < 36):
			inventorySaved = append(inventorySaved, stack)
		default:
			return inventory.ItemStack{}, fmt.Errorf("saved inventory slot %d is out of range", stack.Slot)
		}
	}
	seenArmor := make(map[int]struct{}, len(saved.Armor))
	for _, stack := range saved.Armor {
		if err := validateSavedStack(stack); err != nil {
			return inventory.ItemStack{}, err
		}
		if stack.Slot < 0 || stack.Slot >= 4 || !inventory.CanEquipArmor(stack.Slot, stack.ItemID) {
			return inventory.ItemStack{}, fmt.Errorf("invalid saved armor slot %d for item %d", stack.Slot, stack.ItemID)
		}
		if _, duplicate := seenArmor[stack.Slot]; duplicate {
			return inventory.ItemStack{}, fmt.Errorf("duplicate saved armor slot %d", stack.Slot)
		}
		seenArmor[stack.Slot] = struct{}{}
	}
	clonedInventory, clonedArmor, err := world.ClonePlayerItemStacks(inventorySaved, saved.Armor)
	if err != nil {
		return inventory.ItemStack{}, err
	}
	var cursor inventory.ItemStack
	if cursorSaved != nil {
		clonedCursor, _, cloneErr := world.ClonePlayerItemStacks([]world.SavedItemStack{*cursorSaved}, nil)
		if cloneErr != nil {
			return inventory.ItemStack{}, cloneErr
		}
		cursor = restoreItemStack(clonedCursor[0])
	}
	var restored inventory.PlayerInventory
	restored.SelectedHotbar = saved.SelectedHotbar
	for _, stack := range clonedInventory {
		if stack.Slot == world.PlayerOffhandInventorySlot {
			restored.Offhand = restoreItemStack(stack)
		} else {
			restored.Slots[stack.Slot] = restoreItemStack(stack)
		}
	}
	for _, stack := range clonedArmor {
		restored.Armor[stack.Slot] = restoreItemStack(stack)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil {
		return inventory.ItemStack{}, fmt.Errorf("player %d is not active", playerID)
	}
	player.Inventory = &restored
	protection := inventory.CalculateArmorProtection(restored.Armor)
	player.ArmorDefense, player.ArmorToughness = protection.Defense, protection.Toughness
	return cursor, nil
}

// ApplyPlayerInventoryClick applies a bounded left/right click to an active
// survival or creative player's personal inventory. Slot mapping is 0..35 inventory,
// 36..39 armor and 40 offhand. Shift-click moves between hotbar and main
// inventory, or equips a matching item into an empty armor slot.
func (e *Engine) ApplyPlayerInventoryClick(playerID int32, cursor *inventory.ItemStack, slot, button uint8, shift bool) bool {
	if e == nil || cursor == nil || slot > 40 || (button != 1 && button != 2) {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil || (player.GameMode != 0 && player.GameMode != 1) || (player.GameMode == 1 && shift) {
		return false
	}
	inv := player.Inventory
	if shift {
		if slot < 36 {
			source := &inv.Slots[slot]
			if source.IsEmpty() {
				return false
			}
			if armorSlot, ok := inventory.ArmorSlotForItem(source.ItemID); ok && inv.Armor[armorSlot].IsEmpty() {
				inv.Armor[armorSlot] = *source
				*source = inventory.ItemStack{}
				protection := inventory.CalculateArmorProtection(inv.Armor)
				player.ArmorDefense, player.ArmorToughness = protection.Defense, protection.Toughness
				return true
			}
			start, end := 9, 36
			if slot >= 9 {
				start, end = 0, 9
			}
			return shiftPlayerStack(source, inv.Slots[start:end])
		}
		var source *inventory.ItemStack
		if slot < 40 {
			source = &inv.Armor[slot-36]
		} else {
			source = &inv.Offhand
		}
		return shiftPlayerStack(source, inv.Slots[9:36])
	}
	if slot < 36 {
		if button == 1 {
			inventory.HandleSlotLeftClick(cursor, &inv.Slots[slot])
		} else {
			inventory.HandleSlotRightClick(cursor, &inv.Slots[slot])
		}
		return true
	}
	if slot < 40 {
		armorSlot := int(slot - 36)
		inventory.HandleArmorSlotClick(cursor, &inv.Armor[armorSlot], armorSlot, int(button))
		protection := inventory.CalculateArmorProtection(inv.Armor)
		player.ArmorDefense, player.ArmorToughness = protection.Defense, protection.Toughness
		return true
	}
	if button == 1 {
		inventory.HandleSlotLeftClick(cursor, &inv.Offhand)
	} else {
		inventory.HandleSlotRightClick(cursor, &inv.Offhand)
	}
	return true
}

// AddCreativeCatalogStack grants a server-validated creative catalog stack to
// the player's inventory. It is used by the catalog's shift-click action,
// which leaves the cursor untouched.
func (e *Engine) AddCreativeCatalogStack(playerID int32, stack inventory.ItemStack) bool {
	if e == nil || stack.IsEmpty() || stack.Count > inventory.GetMaxStackSize(stack.ItemID) {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.GameMode != 1 || player.Inventory == nil {
		return false
	}
	return player.Inventory.AddItemStack(stack) < stack.Count
}

func shiftPlayerStack(source *inventory.ItemStack, destinations []inventory.ItemStack) bool {
	if source == nil || source.IsEmpty() {
		return false
	}
	remaining := *source
	moved := false
	for _, requireEmpty := range []bool{false, true} {
		for index := range destinations {
			destination := &destinations[index]
			if requireEmpty != destination.IsEmpty() {
				continue
			}
			if destination.IsEmpty() {
				*destination = remaining
				remaining = inventory.ItemStack{}
				moved = true
				break
			}
			if destination.ItemID != remaining.ItemID || destination.Damage != remaining.Damage || !reflect.DeepEqual(destination.Components, remaining.Components) {
				continue
			}
			capacity := inventory.GetMaxStackSize(destination.ItemID) - destination.Count
			if capacity <= 0 {
				continue
			}
			transfer := remaining.Count
			if transfer > capacity {
				transfer = capacity
			}
			destination.Count += transfer
			remaining.Count -= transfer
			moved = true
			if remaining.Count <= 0 {
				remaining = inventory.ItemStack{}
				break
			}
		}
		if remaining.IsEmpty() {
			break
		}
	}
	*source = remaining
	return moved
}

// ReturnPlayerInventoryCursor puts a session cursor stack back into the active
// player's inventory before a network session is removed. It merges compatible
// stacks, uses an empty slot, then drops any valid remainder at the player so
// disconnects cannot silently destroy a held stack.
func (e *Engine) ReturnPlayerInventoryCursor(playerID int32, cursor inventory.ItemStack) bool {
	if e == nil {
		return false
	}
	if cursor.IsEmpty() {
		return true
	}
	if err := validateSavedStack(saveItemStack(-107, cursor)); err != nil {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil {
		return false
	}
	remaining := cursor
	shiftPlayerStack(&remaining, player.Inventory.Slots[:])
	for _, destination := range []*inventory.ItemStack{&player.Inventory.Offhand} {
		mergeCursorStack(&remaining, destination)
	}
	if armorSlot, ok := inventory.ArmorSlotForItem(remaining.ItemID); ok {
		mergeCursorStack(&remaining, &player.Inventory.Armor[armorSlot])
	}
	if !remaining.IsEmpty() {
		drop := e.spawnItemDropStackLocked(remaining, player.Position.Add(Vec3{X: 0.2, Y: 1, Z: 0.2}), Vec3{Y: 0.2}, 0.3)
		if drop == nil {
			return false
		}
	}
	protection := inventory.CalculateArmorProtection(player.Inventory.Armor)
	player.ArmorDefense, player.ArmorToughness = protection.Defense, protection.Toughness
	return true
}

func mergeCursorStack(cursor, destination *inventory.ItemStack) {
	if cursor == nil || destination == nil || cursor.IsEmpty() {
		return
	}
	if destination.IsEmpty() {
		*destination = *cursor
		*cursor = inventory.ItemStack{}
		return
	}
	if cursor.ItemID != destination.ItemID || cursor.Damage != destination.Damage || !reflect.DeepEqual(cursor.Components, destination.Components) {
		return
	}
	space := inventory.GetMaxStackSize(destination.ItemID) - destination.Count
	if space <= 0 {
		return
	}
	transfer := cursor.Count
	if transfer > space {
		transfer = space
	}
	destination.Count += transfer
	cursor.Count -= transfer
	if cursor.Count <= 0 {
		*cursor = inventory.ItemStack{}
	}
}
