package main

import (
	"math"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/sound"
)

// updateBowUse charges while held and releases a standard arrow projectile.
func (c *Client) updateBowUse(isRightDown bool) bool {
	selected := c.player.Inventory.GetSelectedItem()
	if selected.ItemID != inventory.ItemBow || selected.Count == 0 {
		c.bowUseStarted, c.bowUseItem = time.Time{}, 0
		return false
	}
	if !c.isLocal {
		return true
	}
	if c.showInventoryGUI || c.isCraftingTableOpen || c.isFurnaceOpen || c.isHopperOpen || c.isCrafterOpen || c.showPauseMenu || c.showAdvancementsGUI {
		c.bowUseStarted, c.bowUseItem = time.Time{}, 0
		return true
	}
	if isRightDown {
		if c.bowUseItem == 0 {
			c.bowUseStarted, c.bowUseItem = time.Now(), inventory.ItemBow
		}
		return true
	}
	if c.bowUseItem != inventory.ItemBow || c.bowUseStarted.IsZero() {
		return true
	}
	started := c.bowUseStarted
	c.bowUseStarted, c.bowUseItem = time.Time{}, 0
	if c.camera == nil {
		return true
	}
	charge := min(1.0, float64(time.Since(started))/float64(20*(time.Second/20)))
	power := (charge*charge + 2*charge) / 3
	if power < .1 {
		return true
	}
	arrowSlot := -1
	for i := range c.player.Inventory.Slots {
		if c.player.Inventory.Slots[i].ItemID == inventory.ItemArrow && c.player.Inventory.Slots[i].Count > 0 {
			arrowSlot = i
			break
		}
	}
	if arrowSlot < 0 && c.player.Inventory.Offhand.ItemID == inventory.ItemArrow && c.player.Inventory.Offhand.Count > 0 {
		arrowSlot = -2
	}
	infinity := hasInfinity(selected)
	if arrowSlot < 0 && !infinity && !c.isCreative {
		return true
	}
	lx, ly, lz := c.camera.GetLookVector()
	velocity := sim.Vec3{X: lx * 3 * power, Y: ly * 3 * power, Z: lz * 3 * power}
	velocity = velocity.Add(sim.Vec3{X: float64(c.player.Velocity.X) * .05, Y: float64(c.player.Velocity.Y) * .05, Z: float64(c.player.Velocity.Z) * .05})
	origin := sim.Vec3{X: c.camera.X + lx*.35, Y: c.camera.Y + ly*.35, Z: c.camera.Z + lz*.35}
	if c.engine.SpawnArrowProjectile(c.player.ID, origin, velocity, !c.isCreative) == nil {
		return true
	}
	if !c.isCreative {
		if !infinity && arrowSlot >= 0 {
			_ = c.player.Inventory.RemoveItem(arrowSlot, 1)
		} else if !infinity && arrowSlot == -2 {
			c.player.Inventory.Offhand.Count--
			if c.player.Inventory.Offhand.Count <= 0 {
				c.player.Inventory.Offhand = inventory.ItemStack{}
			}
		}
		_ = inventory.ApplyToolWearAmount(&c.player.Inventory.Slots[c.player.Inventory.SelectedHotbar], 1)
	}
	c.isSwinging, c.swingProgress = true, 0
	c.UnlockAdvancement("minecraft:adventure/shoot_arrow", "用弓箭射点什么")
	sound.PlayHardwareFeedback("minecraft:entity.arrow.shoot")
	return true
}

func hasInfinity(stack inventory.ItemStack) bool {
	if stack.Components == nil {
		return false
	}
	component, ok := stack.Components.Get("minecraft:enchantments").(*nbt.CompoundTag)
	if !ok {
		return false
	}
	levels, ok := component.Get("levels").(*nbt.CompoundTag)
	return ok && levels.GetInt("minecraft:infinity") > 0
}

// updateCrossbowUse persists the loaded projectile on the item stack so it
// survives hotbar changes and player/world saves.
func (c *Client) updateCrossbowUse(isRightDown bool) bool {
	inv := c.player.Inventory
	selected := inv.GetSelectedItem()
	if selected.ItemID != inventory.ItemCrossbow || selected.Count == 0 {
		c.crossbowUseStarted = time.Time{}
		return false
	}
	if !c.isLocal {
		return true
	}
	if c.showInventoryGUI || c.isCraftingTableOpen || c.isFurnaceOpen || c.isHopperOpen || c.isCrafterOpen || c.showPauseMenu || c.showAdvancementsGUI {
		c.crossbowUseStarted = time.Time{}
		return true
	}
	if charged := crossbowChargedStack(selected); !charged.IsEmpty() {
		if !isRightDown || c.camera == nil {
			return true
		}
		lx, ly, lz := c.camera.GetLookVector()
		origin := sim.Vec3{X: c.camera.X + lx*.35, Y: c.camera.Y + ly*.35, Z: c.camera.Z + lz*.35}
		spread := enchantmentLevel(selected, "minecraft:multishot") > 0
		piercing := max(0, min(4, enchantmentLevel(selected, "minecraft:piercing")))
		shotID := c.crossbowShotID + 1
		if shotID <= 0 {
			shotID = 1
		}
		c.crossbowShotID = shotID
		c.crossbowShotKills = make(map[sim.MobType]bool)
		angles := []float64{0}
		if spread {
			angles = []float64{-10, 0, 10}
		}
		for _, degrees := range angles {
			angle := degrees * math.Pi / 180
			shotX := lx*math.Cos(angle) - lz*math.Sin(angle)
			shotZ := lx*math.Sin(angle) + lz*math.Cos(angle)
			velocity := sim.Vec3{X: shotX * 3.15, Y: ly * 3.15, Z: shotZ * 3.15}
			velocity = velocity.Add(sim.Vec3{X: float64(c.player.Velocity.X) * .05, Y: float64(c.player.Velocity.Y) * .05, Z: float64(c.player.Velocity.Z) * .05})
			if c.engine.SpawnArrowProjectileStackWithOptions(c.player.ID, charged, origin, velocity, !c.isCreative && degrees == 0, sim.ArrowProjectileOptions{PiercingLevel: piercing, ShotID: shotID}) == nil {
				return true
			}
		}
		slot := &inv.Slots[inv.SelectedHotbar]
		setCrossbowChargedProjectile(slot, 0)
		if !c.isCreative {
			_ = inventory.ApplyToolWearAmount(slot, 1)
		}
		c.UnlockAdvancement("minecraft:adventure/ol_betsy", "用弩进行一次射击")
		c.isSwinging, c.swingProgress = true, 0
		sound.PlayHardwareFeedback("minecraft:item.crossbow.shoot")
		return true
	}
	if isRightDown {
		if c.crossbowUseStarted.IsZero() {
			c.crossbowUseStarted = time.Now()
		}
		return true
	}
	if c.crossbowUseStarted.IsZero() {
		return true
	}
	started := c.crossbowUseStarted
	c.crossbowUseStarted = time.Time{}
	quickCharge := max(0, min(3, enchantmentLevel(selected, "minecraft:quick_charge")))
	loadTime := time.Duration(1250-250*quickCharge) * time.Millisecond
	if time.Since(started) < loadTime {
		return true
	}
	ammoSlot, ammo := findArrowAmmo(inv)
	if ammoSlot == -1 && !c.isCreative {
		return true
	}
	if ammo.IsEmpty() {
		ammo = inventory.ItemStack{ItemID: inventory.ItemArrow, Count: 1}
	}
	if ammoSlot >= 0 && !c.isCreative {
		_ = inv.RemoveItem(ammoSlot, 1)
	} else if ammoSlot == -2 && !c.isCreative {
		inv.Offhand.Count--
		if inv.Offhand.Count <= 0 {
			inv.Offhand = inventory.ItemStack{}
		}
	}
	setCrossbowChargedStack(&inv.Slots[inv.SelectedHotbar], ammo)
	sound.PlayHardwareFeedback("minecraft:item.crossbow.loading_end")
	return true
}

func findArrowAmmo(inv *inventory.PlayerInventory) (slot int, ammo inventory.ItemStack) {
	for i, stack := range inv.Slots {
		if stack.Count > 0 && (stack.ItemID == inventory.ItemArrow || stack.ItemID == inventory.ItemSpectralArrow || stack.ItemID == inventory.ItemTippedArrow) {
			stack.Count = 1
			return i, stack.Clone()
		}
	}
	if inv.Offhand.Count > 0 && (inv.Offhand.ItemID == inventory.ItemArrow || inv.Offhand.ItemID == inventory.ItemSpectralArrow || inv.Offhand.ItemID == inventory.ItemTippedArrow) {
		stack := inv.Offhand
		stack.Count = 1
		return -2, stack.Clone()
	}
	return -1, inventory.ItemStack{}
}

func enchantmentLevel(stack inventory.ItemStack, id string) int {
	if stack.Components == nil {
		return 0
	}
	component, ok := stack.Components.Get("minecraft:enchantments").(*nbt.CompoundTag)
	if !ok {
		return 0
	}
	levels, ok := component.Get("levels").(*nbt.CompoundTag)
	if !ok {
		return 0
	}
	return int(levels.GetInt(id))
}

func crossbowChargedProjectile(stack inventory.ItemStack) int32 {
	return crossbowChargedStack(stack).ItemID
}

func crossbowChargedStack(stack inventory.ItemStack) inventory.ItemStack {
	if stack.Components == nil {
		return inventory.ItemStack{}
	}
	list, ok := stack.Components.Get("minecraft:charged_projectiles").(*nbt.ListTag)
	if !ok || len(list.Elements) == 0 {
		return inventory.ItemStack{}
	}
	entry, ok := list.Elements[0].(*nbt.CompoundTag)
	if !ok {
		return inventory.ItemStack{}
	}
	id, ok := inventory.ItemIDByRegistryName(entry.GetString("id"))
	if !ok || (id != inventory.ItemArrow && id != inventory.ItemSpectralArrow && id != inventory.ItemTippedArrow) {
		return inventory.ItemStack{}
	}
	charged := inventory.ItemStack{ItemID: id, Count: 1}
	if components, ok := entry.Get("components").(*nbt.CompoundTag); ok {
		charged.Components = cloneCrossbowTag(components)
	}
	return charged
}

func setCrossbowChargedProjectile(stack *inventory.ItemStack, itemID int32) {
	if itemID == 0 {
		setCrossbowChargedStack(stack, inventory.ItemStack{})
		return
	}
	setCrossbowChargedStack(stack, inventory.ItemStack{ItemID: itemID, Count: 1})
}

func setCrossbowChargedStack(stack *inventory.ItemStack, ammo inventory.ItemStack) {
	if stack == nil {
		return
	}
	if stack.Components == nil {
		stack.Components = nbt.NewCompound()
	}
	if ammo.IsEmpty() {
		delete(stack.Components.Value, "minecraft:charged_projectiles")
		return
	}
	name, ok := inventory.ItemRegistryName(ammo.ItemID)
	if !ok {
		name = "minecraft:arrow"
	}
	entry := nbt.NewCompound()
	entry.Put("id", &nbt.StringTag{Value: name})
	entry.Put("count", &nbt.IntTag{Value: 1})
	if ammo.Components != nil {
		entry.Put("components", cloneCrossbowTag(ammo.Components))
	}
	stack.Components.Put("minecraft:charged_projectiles", &nbt.ListTag{ElementType: nbt.TagCompound, Elements: []nbt.Tag{entry}})
}

func cloneCrossbowTag(source *nbt.CompoundTag) *nbt.CompoundTag {
	if source == nil {
		return nil
	}
	return (inventory.ItemStack{ItemID: inventory.ItemArrow, Count: 1, Components: source}).Clone().Components
}

// updateShieldUse owns held secondary-button input while a shield is in either
// hand, preventing the same press from also activating or placing a target.
func (c *Client) updateShieldUse(isRightDown bool) bool {
	if !playerInventoryHasShield(c.player.Inventory) {
		c.engine.SetPlayerShieldBlocking(c.player.ID, false)
		return false
	}
	usingGameplayUI := c.showInventoryGUI || c.isCraftingTableOpen || c.isFurnaceOpen || c.isHopperOpen || c.isCrafterOpen ||
		c.showPauseMenu || c.showAdvancementsGUI
	c.engine.SetPlayerShieldBlocking(c.player.ID, isRightDown && c.isLocal && !usingGameplayUI)
	return true
}

func playerInventoryHasShield(inv *inventory.PlayerInventory) bool {
	if inv == nil {
		return false
	}
	if inv.Offhand.ItemID == inventory.ItemShield && inv.Offhand.Count > 0 {
		return true
	}
	selected := inv.SelectedHotbar
	return selected >= 0 && selected < len(inv.Slots[:9]) &&
		inv.Slots[selected].ItemID == inventory.ItemShield && inv.Slots[selected].Count > 0
}

// updateSpearCharge owns secondary-button spear input. Returning true prevents
// the same button press from placing blocks or interacting with containers.
func (c *Client) updateSpearCharge(isRightDown bool) bool {
	selected := c.player.Inventory.GetSelectedItem()
	properties, selectedIsSpear := inventory.GetSpearProperties(selected.ItemID)
	if !selectedIsSpear {
		if c.spearChargeItem != 0 {
			c.spearChargeItem = 0
			c.spearChargeStarted = time.Time{}
			return true
		}
		return false
	}
	if !c.isLocal {
		return true
	}

	if isRightDown {
		if c.spearChargeItem == 0 {
			c.spearChargeItem = selected.ItemID
			c.spearChargeStarted = time.Now()
		}
		return true
	}
	if c.spearChargeItem == 0 {
		return true
	}

	started := c.spearChargeStarted
	chargedItem := c.spearChargeItem
	c.spearChargeItem = 0
	c.spearChargeStarted = time.Time{}
	if chargedItem != selected.ItemID || started.IsZero() {
		return true
	}
	if c.camera == nil {
		return true
	}

	elapsedTicks := int(time.Since(started) / (time.Second / 20))
	if elapsedTicks < properties.ChargeDelayTicks {
		return true
	}
	elapsedAfterDelay := elapsedTicks - properties.ChargeDelayTicks
	if c.isCreative {
		properties.MaxAttackReach = properties.CreativeMaxReach
	}
	lx, ly, lz := c.camera.GetLookVector()
	hits := c.engine.AttackMobsWithSpearCharge(
		sim.Vec3{X: c.camera.X, Y: c.camera.Y, Z: c.camera.Z},
		sim.Vec3{X: lx, Y: ly, Z: lz},
		sim.Vec3{X: float64(c.player.Velocity.X), Y: float64(c.player.Velocity.Y), Z: float64(c.player.Velocity.Z)},
		properties, elapsedAfterDelay,
	)
	if len(hits) > 0 {
		applyAttackItemDurability(c.player.Inventory, c.isCreative)
		c.isSwinging = true
		c.swingProgress = 0
		for _, hit := range hits {
			if hit.Killed {
				c.recordKilledMobAt(hit.Type, hit.Position)
			}
			sound.PlayHardwareFeedback("minecraft:entity.generic.hurt")
			for i := 0; i < 8; i++ {
				c.particles = append(c.particles, render.Particle{
					X:     hit.Position.X + (randFloat()-0.5)*0.5,
					Y:     hit.Position.Y + 0.9 + randFloat()*0.45,
					Z:     hit.Position.Z + (randFloat()-0.5)*0.5,
					Vx:    (randFloat() - 0.5) * 1.6,
					Vy:    randFloat()*1.5 + 0.2,
					Vz:    (randFloat() - 0.5) * 1.6,
					Color: 0xFFFF2222, Life: 0.3, MaxLife: 0.3,
				})
			}
			if hit.Killed {
				sound.PlayHardwareFeedback("minecraft:entity.generic.death")
			}
		}
	}
	return true
}

// updateSpyglass applies the held-use behavior and consumes the right-click so
// the spyglass cannot also place or activate the targeted block.
func (c *Client) updateSpyglass(isRightDown bool) bool {
	selected := c.player.Inventory.GetSelectedItem()
	if selected.ItemID != inventory.ItemSpyglass {
		c.isUsingSpyglass = false
		return false
	}
	c.isUsingSpyglass = isRightDown && c.isLocal &&
		!c.showInventoryGUI && !c.isCraftingTableOpen && !c.isFurnaceOpen && !c.isHopperOpen && !c.isCrafterOpen &&
		!c.showPauseMenu && !c.showAdvancementsGUI
	return true
}

func targetPlayerFOV(usingSpyglass, sprinting, moving, onGround bool) float64 {
	if usingSpyglass {
		return 7.0
	}
	if sprinting && moving && onGround {
		return 82.0
	}
	return 70.0
}

// updateTridentUse charges and releases the vanilla trident throw action.
func (c *Client) updateTridentUse(isRightDown bool) bool {
	selected := c.player.Inventory.GetSelectedItem()
	if selected.ItemID != inventory.ItemTrident {
		c.tridentUseStarted = time.Time{}
		c.tridentUseItem = 0
		return false
	}
	if !c.isLocal {
		return true
	}
	if isRightDown {
		if c.tridentUseItem == 0 {
			c.tridentUseItem = inventory.ItemTrident
			c.tridentUseStarted = time.Now()
		}
		return true
	}
	if c.tridentUseItem != inventory.ItemTrident || c.tridentUseStarted.IsZero() {
		return true
	}
	started := c.tridentUseStarted
	c.tridentUseStarted = time.Time{}
	c.tridentUseItem = 0
	if time.Since(started) < 10*(time.Second/20) || c.camera == nil {
		return true
	}

	stack := selected
	stack.Count = 1
	if !c.isCreative {
		slot := &c.player.Inventory.Slots[c.player.Inventory.SelectedHotbar]
		if inventory.ApplyToolWearAmount(slot, 1) {
			return true
		}
		stack.Damage = slot.Damage
	}
	lx, ly, lz := c.camera.GetLookVector()
	velocity := sim.Vec3{X: lx * 2.5, Y: ly * 2.5, Z: lz * 2.5}
	velocity = velocity.Add(sim.Vec3{
		X: float64(c.player.Velocity.X) * 0.025,
		Y: float64(c.player.Velocity.Y) * 0.025,
		Z: float64(c.player.Velocity.Z) * 0.025,
	})
	origin := sim.Vec3{X: c.camera.X + lx*0.35, Y: c.camera.Y + ly*0.35, Z: c.camera.Z + lz*0.35}
	if c.engine.SpawnTridentProjectile(c.player.ID, stack, origin, velocity, !c.isCreative) != nil {
		c.isSwinging = true
		c.swingProgress = 0
		sound.PlayHardwareFeedback("minecraft:item.trident.throw")
	}
	return true
}

// updateWindChargeUse fires one wind charge when used and enforces a short
// reuse delay. Wind charges do not deal direct damage.
func (c *Client) updateWindChargeUse(isRightDown bool) bool {
	selected := c.player.Inventory.GetSelectedItem()
	if selected.ItemID != inventory.ItemWindCharge {
		return false
	}
	if !c.isLocal || !isRightDown || c.windChargeCooldown > 0 || c.camera == nil || c.showInventoryGUI || c.isCraftingTableOpen || c.isFurnaceOpen || c.isHopperOpen || c.isCrafterOpen || c.showPauseMenu || c.showAdvancementsGUI {
		return true
	}
	lx, ly, lz := c.camera.GetLookVector()
	velocity := sim.Vec3{X: lx * 1.35, Y: ly * 1.35, Z: lz * 1.35}
	origin := sim.Vec3{X: c.camera.X + lx*.35, Y: c.camera.Y + ly*.35, Z: c.camera.Z + lz*.35}
	if c.engine.SpawnWindChargeProjectile(c.player.ID, origin, velocity) == nil {
		return true
	}
	if !c.isCreative {
		_ = c.player.Inventory.RemoveItem(c.player.Inventory.SelectedHotbar, 1)
	}
	c.windChargeCooldown = .65
	c.isSwinging = true
	c.swingProgress = 0
	sound.PlayHardwareFeedback("minecraft:item.wind_charge.throw")
	return true
}

// updateIceBallUse launches the held ice ball and consumes one in Survival.
func (c *Client) updateIceBallUse(isRightDown bool) bool {
	selected := c.player.Inventory.GetSelectedItem()
	if selected.ItemID != inventory.ItemIceBall {
		return false
	}
	if !c.isLocal || !isRightDown || c.iceBallCooldown > 0 || c.camera == nil || c.showInventoryGUI || c.isCraftingTableOpen || c.isFurnaceOpen || c.isHopperOpen || c.isCrafterOpen || c.showPauseMenu || c.showAdvancementsGUI {
		return true
	}
	lx, ly, lz := c.camera.GetLookVector()
	velocity := sim.Vec3{X: lx * 1.5, Y: ly * 1.5, Z: lz * 1.5}
	velocity = velocity.Add(sim.Vec3{
		X: float64(c.player.Velocity.X) * 0.025,
		Y: float64(c.player.Velocity.Y) * 0.025,
		Z: float64(c.player.Velocity.Z) * 0.025,
	})
	origin := sim.Vec3{X: c.camera.X + lx*.35, Y: c.camera.Y + ly*.35, Z: c.camera.Z + lz*.35}
	if c.engine.SpawnIceBallProjectile(c.player.ID, origin, velocity) == nil {
		return true
	}
	if !c.isCreative {
		_ = c.player.Inventory.RemoveItem(c.player.Inventory.SelectedHotbar, 1)
	}
	c.iceBallCooldown = .5
	c.isSwinging = true
	c.swingProgress = 0
	sound.PlayHardwareFeedback("minecraft:entity.snowball.throw")
	return true
}

// updateThrownPotionUse throws the currently held bottle potion and consumes
// one bottle in Survival. The potion payload is copied into the projectile so
// the inventory slot can safely be replaced immediately.
func (c *Client) updateThrownPotionUse(isRightDown bool) bool {
	selected := c.player.Inventory.GetSelectedItem()
	if selected.ItemID != inventory.ItemSplashPotion && selected.ItemID != inventory.ItemLingeringPotion {
		return false
	}
	if !c.isLocal || !isRightDown || c.placeCooldown > 0 || c.camera == nil || c.showInventoryGUI || c.isCraftingTableOpen || c.isFurnaceOpen || c.isHopperOpen || c.isCrafterOpen || c.showPauseMenu || c.showAdvancementsGUI {
		return true
	}
	lx, ly, lz := c.camera.GetLookVector()
	velocity := sim.Vec3{X: lx * .5, Y: ly * .5, Z: lz * .5}
	origin := sim.Vec3{X: c.camera.X + lx*.35, Y: c.camera.Y + ly*.35, Z: c.camera.Z + lz*.35}
	stack := inventory.ItemStack{ItemID: selected.ItemID, Count: 1, Components: selected.Components}
	var projectile *sim.SplashPotionProjectile
	if selected.ItemID == inventory.ItemLingeringPotion {
		projectile = c.engine.SpawnLingeringPotionProjectile(c.player.ID, stack, origin, velocity)
	} else {
		projectile = c.engine.SpawnSplashPotionProjectile(c.player.ID, stack, origin, velocity)
	}
	if projectile == nil {
		return true
	}
	if !c.isCreative {
		_ = c.player.Inventory.RemoveItem(c.player.Inventory.SelectedHotbar, 1)
	}
	c.placeCooldown = .75
	c.isSwinging = true
	c.swingProgress = 0
	sound.PlayHardwareFeedback("minecraft:entity.splash_potion.throw")
	return true
}

// maceSmashBonus applies Java's Mace smash falloff to whole fallen blocks:
// the first 3 add 4 damage each, the next 5 add 2, and later blocks add 1.
// A smash only happens once the player has fallen more than 1.5 blocks.
func maceSmashBonus(fallDistance float32, onGround bool) float32 {
	if onGround || fallDistance <= 1.5 {
		return 0
	}
	blocks := int(math.Floor(float64(fallDistance)))
	bonus := min(blocks, 3) * 4
	if blocks > 3 {
		bonus += min(blocks-3, 5) * 2
	}
	if blocks > 8 {
		bonus += blocks - 8
	}
	return float32(bonus)
}

// applyAttackItemDurability applies the Java weapon component's default cost of
// one durability point after a successful entity hit. Creative mode never
// damages the held stack. It returns true when the held item breaks.
func applyAttackItemDurability(inv *inventory.PlayerInventory, creative bool) bool {
	if inv == nil || creative || inv.SelectedHotbar < 0 || inv.SelectedHotbar >= 9 {
		return false
	}
	stack := &inv.Slots[inv.SelectedHotbar]
	if stack.IsEmpty() {
		return false
	}
	properties, ok := inventory.GetToolProperties(stack.ItemID)
	if !ok || properties.MaxDurability <= 0 {
		return false
	}
	damage := 0
	switch properties.Type {
	case inventory.ToolSword, inventory.ToolSpear:
		damage = 1
	case inventory.ToolPickaxe, inventory.ToolAxe, inventory.ToolShovel, inventory.ToolHoe:
		damage = 2
	default:
		return false
	}
	if inventory.ApplyToolWearAmount(stack, damage) {
		return true
	}
	return false
}
