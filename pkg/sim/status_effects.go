package sim

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func activeEffectIndex(player *PlayerEntity, id string) int {
	for i := 0; i < player.EffectCount; i++ {
		if player.ActiveEffects[i].ID == id {
			return i
		}
	}
	return -1
}

func (e *Engine) syncClientPlayerEffectsLocked(player *PlayerEntity) {
	if player == nil {
		return
	}
	snapshot, ok := e.clientPlayers[player.ID]
	if !ok {
		return
	}
	snapshot.ActiveEffects = player.ActiveEffects
	snapshot.EffectCount = player.EffectCount
	snapshot.FreezingTicks = player.FreezingTicks
	snapshot.FreezingDamageTicks = player.FreezingDamageTicks
	snapshot.Health = player.Health
	snapshot.IsAlive = player.IsAlive
	snapshot.Air = player.Air
	e.clientPlayers[player.ID] = snapshot
}

// consumeTotemOfUndyingLocked prevents an ordinary lethal hit when the player
// carries a totem in either hand. The engine lock must be held by the caller.
func (e *Engine) consumeTotemOfUndyingLocked(player *PlayerEntity) bool {
	if player == nil || player.Inventory == nil {
		return false
	}
	consume := func(stack *inventory.ItemStack) bool {
		if stack == nil || stack.ItemID != inventory.ItemTotemOfUndying || stack.Count <= 0 {
			return false
		}
		stack.Count--
		if stack.Count == 0 {
			*stack = inventory.ItemStack{}
		}
		return true
	}

	used := consume(&player.Inventory.Offhand)
	if !used && player.Inventory.SelectedHotbar >= 0 && player.Inventory.SelectedHotbar < 9 {
		used = consume(&player.Inventory.Slots[player.Inventory.SelectedHotbar])
	}
	if !used {
		return false
	}

	player.Health = 1
	player.IsAlive = true
	player.HurtTimer = 10
	player.EffectCount = 0
	player.ActiveEffects = [world.MaxActiveStatusEffects]world.PlayerStatusEffect{}
	player.Absorption = 0
	e.addPlayerEffectLocked(player, inventory.FoodStatusEffect{ID: inventory.EffectRegeneration, DurationTicks: 900, Amplifier: 1})
	e.addPlayerEffectLocked(player, inventory.FoodStatusEffect{ID: inventory.EffectFireResistance, DurationTicks: 800})
	e.addPlayerEffectLocked(player, inventory.FoodStatusEffect{ID: inventory.EffectAbsorption, DurationTicks: 100, Amplifier: 1})
	select {
	case e.Events <- WorldEvent{Type: "player_totem_used", PlayerID: player.ID}:
	default:
	}
	if snapshot, ok := e.clientPlayers[player.ID]; ok {
		snapshot.Health = player.Health
		snapshot.IsAlive = player.IsAlive
		snapshot.HurtTimer = player.HurtTimer
		snapshot.Absorption = player.Absorption
		snapshot.ActiveEffects = player.ActiveEffects
		snapshot.EffectCount = player.EffectCount
		if player.Inventory != nil {
			inventoryCopy := *player.Inventory
			snapshot.Inventory = &inventoryCopy
		}
		e.clientPlayers[player.ID] = snapshot
	}
	return true
}

func (e *Engine) addPlayerEffectLocked(player *PlayerEntity, effect inventory.FoodStatusEffect) {
	if effect.ID == "" || effect.DurationTicks <= 0 || effect.Amplifier < 0 {
		return
	}
	index := activeEffectIndex(player, effect.ID)
	if index >= 0 {
		current := player.ActiveEffects[index]
		if effect.Amplifier < current.Amplifier || (effect.Amplifier == current.Amplifier && effect.DurationTicks <= current.DurationTicks) {
			return
		}
		if effect.ID == inventory.EffectAbsorption {
			player.Absorption = float32(math.Max(0, float64(player.Absorption-4*float32(current.Amplifier+1))))
		}
	} else if player.EffectCount == len(player.ActiveEffects) {
		return
	} else {
		index = player.EffectCount
		player.EffectCount++
	}
	player.ActiveEffects[index] = world.PlayerStatusEffect{ID: effect.ID, DurationTicks: effect.DurationTicks, Amplifier: effect.Amplifier}
	if effect.ID == inventory.EffectAbsorption {
		player.Absorption = float32(math.Max(float64(player.Absorption), float64(4*(effect.Amplifier+1))))
	}
	e.syncClientPlayerEffectsLocked(player)
}

// trySpawnSilverfishFromInfestedHitLocked applies the Infested effect's
// per-damage 10% silverfish spawn roll. The caller holds Engine.mu.
func (e *Engine) trySpawnSilverfishFromInfestedHitLocked(position Vec3) {
	roll := e.nextRandomTickValueLocked()
	if roll%10 != 0 {
		return
	}
	count := 1 + int((roll>>8)&1)
	for index := 0; index < count; index++ {
		random := e.nextRandomTickValueLocked()
		offsetX := (float64(random&0xffff)/65535 - 0.5) * 1.2
		offsetZ := (float64((random>>16)&0xffff)/65535 - 0.5) * 1.2
		e.spawnMobLocked(MobSilverfish, position.Add(Vec3{X: offsetX, Y: .1, Z: offsetZ}))
	}
}

func (e *Engine) trySpawnSilverfishFromInfestedMobHitLocked(mob *MobEntity) {
	if mob != nil && mobEffectIndex(mob, inventory.EffectInfested) >= 0 {
		e.trySpawnSilverfishFromInfestedHitLocked(mob.Position)
	}
}

func (e *Engine) consumeFoodEffectsLocked(player *PlayerEntity, food inventory.FoodProperties) {
	if food.ClearAllEffects {
		player.EffectCount = 0
		player.ActiveEffects = [world.MaxActiveStatusEffects]world.PlayerStatusEffect{}
		player.Absorption = 0
		e.syncClientPlayerEffectsLocked(player)
	}
	for _, id := range food.RemoveEffects {
		if index := activeEffectIndex(player, id); index >= 0 {
			e.removePlayerEffectLocked(player, index)
		}
	}
	for _, effect := range food.Effects {
		chance := effect.Chance
		if chance <= 0 || chance > 1 {
			chance = 1
		}
		if float64(e.nextRandomTickValueLocked()%1_000_000)/1_000_000 < chance {
			e.addPlayerEffectLocked(player, effect)
		}
	}
	if food.TeleportRandomly {
		e.teleportPlayerRandomlyLocked(player)
	}
}

func (e *Engine) removePlayerEffectLocked(player *PlayerEntity, index int) {
	if index < 0 || index >= player.EffectCount {
		return
	}
	removed := player.ActiveEffects[index]
	if removed.ID == inventory.EffectAbsorption {
		player.Absorption = float32(math.Max(0, float64(player.Absorption-4*float32(removed.Amplifier+1))))
	}
	copy(player.ActiveEffects[index:], player.ActiveEffects[index+1:player.EffectCount])
	player.EffectCount--
	player.ActiveEffects[player.EffectCount] = world.PlayerStatusEffect{}
	e.syncClientPlayerEffectsLocked(player)
}

func (e *Engine) tickPlayerStatusEffectsLocked(player *PlayerEntity) {
	freezingActive := false
	for index := 0; index < player.EffectCount; {
		effect := &player.ActiveEffects[index]
		effect.DurationTicks--
		interval := 0
		switch effect.ID {
		case inventory.EffectSaturation:
			if player.GameMode != 1 {
				player.Hunger = min(20, player.Hunger+1)
				player.Saturation = min(float32(player.Hunger), player.Saturation+2)
			}
		case inventory.EffectHunger:
			if player.GameMode != 1 {
				player.Exhaustion += 0.005 * float32(effect.Amplifier+1)
			}
		case inventory.EffectPoison:
			interval = max(1, 25>>effect.Amplifier)
			if effect.DurationTicks > 0 && effect.DurationTicks%interval == 0 && player.Health > 1 {
				e.applyPlayerDamageLocked(player, min(float32(1), player.Health-1), "magic")
			}
		case inventory.EffectWither:
			interval = max(1, 40>>effect.Amplifier)
			if effect.DurationTicks > 0 && effect.DurationTicks%interval == 0 {
				e.applyPlayerDamageLocked(player, 1, "wither")
			}
		case inventory.EffectRegeneration:
			interval = max(1, 50>>effect.Amplifier)
			if effect.DurationTicks > 0 && effect.DurationTicks%interval == 0 && player.Health < 20 {
				player.Health = min(20, player.Health+1)
			}
		case inventory.EffectFreezing:
			freezingActive = true
			if playerWearsLeatherArmor(player) || entityTouchesLava(player.Position, 0.6, 1.8, e.getBlockLocked) {
				player.FreezingTicks = max(0, player.FreezingTicks-2)
				player.FreezingDamageTicks = 0
			} else if player.FreezingTicks < 140 {
				player.FreezingTicks++
				player.FreezingDamageTicks = 0
			} else {
				player.FreezingDamageTicks++
				if player.FreezingDamageTicks >= 40 {
					player.FreezingDamageTicks = 0
					e.applyPlayerDamageLocked(player, 1.5, "freezing")
				}
			}
		}
		if effect.DurationTicks <= 0 {
			e.removePlayerEffectLocked(player, index)
			continue
		}
		index++
	}
	if !freezingActive {
		player.FreezingTicks = 0
		player.FreezingDamageTicks = 0
	}
	e.syncClientPlayerEffectsLocked(player)
}

func playerWearsLeatherArmor(player *PlayerEntity) bool {
	if player == nil || player.Inventory == nil {
		return false
	}
	for _, stack := range player.Inventory.Armor {
		switch stack.ItemID {
		case inventory.ItemLeatherHelmet, inventory.ItemLeatherChestplate, inventory.ItemLeatherLeggings, inventory.ItemLeatherBoots:
			if stack.Count > 0 {
				return true
			}
		}
	}
	return false
}

func playerWearsLeatherBoots(player *PlayerEntity) bool {
	if player == nil || player.Inventory == nil || len(player.Inventory.Armor) == 0 {
		return false
	}
	boots := player.Inventory.Armor[0]
	return boots.ItemID == inventory.ItemLeatherBoots && boots.Count > 0
}

func (e *Engine) teleportPlayerRandomlyLocked(player *PlayerEntity) bool {
	if player == nil {
		return false
	}
	for attempt := 0; attempt < 16; attempt++ {
		random := e.nextRandomTickValueLocked()
		x := int32(math.Floor(player.Position.X)) + int32(random%17) - 8
		y := int32(math.Floor(player.Position.Y)) + int32((random>>8)%17) - 8
		z := int32(math.Floor(player.Position.Z)) + int32((random>>16)%17) - 8
		if y <= world.MinWorldY || y+2 >= world.MaxWorldY {
			continue
		}
		feet := Vec3{X: float64(x) + 0.5, Y: float64(y), Z: float64(z) + 0.5}
		chunk, loaded := e.World[world.BlockPos{X: x, Y: y, Z: z}.ToChunkPos()]
		if !loaded || chunk == nil || !IsSolidBlock(e.getBlockLocked(x, y-1, z)) {
			continue
		}
		box := NewPlayerAABB(feet)
		blocked := false
		for by := int32(math.Floor(box.Min.Y)); by < int32(math.Ceil(box.Max.Y)) && !blocked; by++ {
			for bz := int32(math.Floor(box.Min.Z)); bz < int32(math.Ceil(box.Max.Z)) && !blocked; bz++ {
				for bx := int32(math.Floor(box.Min.X)); bx < int32(math.Ceil(box.Max.X)); bx++ {
					if IsSolidBlock(e.getBlockLocked(bx, by, bz)) {
						blocked = true
						break
					}
				}
			}
		}
		if blocked {
			continue
		}
		player.Position = feet
		player.Velocity = Vec3{}
		player.FallDistance = 0
		player.OnGround = true
		select {
		case e.Events <- WorldEvent{Type: "player_teleport", PlayerID: player.ID, Position: feet}:
		default:
		}
		return true
	}
	return false
}
