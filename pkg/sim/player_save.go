package sim

import (
	"fmt"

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
	p.ActiveEffects = [16]world.PlayerStatusEffect{}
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
