package sim

import (
	"math"
	"sort"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
)

// ArrowProjectile is a fired arrow. Velocity is measured in blocks per tick.
type ArrowProjectile struct {
	ID            int32
	OwnerID       int32
	Stack         inventory.ItemStack
	Position      Vec3
	Velocity      Vec3
	AgeTicks      int
	Recoverable   bool
	PiercingLevel int
	PiercedCount  int
	ShotID        int32
	HitMobIDs     []int32
	HitPlayerIDs  []int32
}

// ArrowProjectileOptions contains optional metadata that belongs to one fired arrow.
type ArrowProjectileOptions struct {
	PiercingLevel int
	ShotID        int32
}

func (e *Engine) SpawnArrowProjectile(ownerID int32, position, velocity Vec3, recoverable bool) *ArrowProjectile {
	return e.SpawnArrowProjectileStack(ownerID, inventory.ItemStack{ItemID: inventory.ItemArrow, Count: 1}, position, velocity, recoverable)
}

// SpawnArrowProjectileStack retains tipped/spectral arrow components through
// flight and block pickup. Each entity always carries exactly one projectile.
func (e *Engine) SpawnArrowProjectileStack(ownerID int32, stack inventory.ItemStack, position, velocity Vec3, recoverable bool, piercingLevel ...int) *ArrowProjectile {
	options := ArrowProjectileOptions{}
	if len(piercingLevel) > 0 {
		options.PiercingLevel = piercingLevel[0]
	}
	return e.SpawnArrowProjectileStackWithOptions(ownerID, stack, position, velocity, recoverable, options)
}

func (e *Engine) SpawnArrowProjectileStackWithOptions(ownerID int32, stack inventory.ItemStack, position, velocity Vec3, recoverable bool, options ArrowProjectileOptions) *ArrowProjectile {
	if e == nil {
		return nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.spawnArrowProjectileStackLocked(ownerID, stack, position, velocity, recoverable, options)
}

func (e *Engine) spawnArrowProjectileStackLocked(ownerID int32, stack inventory.ItemStack, position, velocity Vec3, recoverable bool, options ArrowProjectileOptions) *ArrowProjectile {
	if options.PiercingLevel < 0 || options.PiercingLevel > 4 || options.ShotID < 0 {
		return nil
	}
	if (stack.ItemID != inventory.ItemArrow && stack.ItemID != inventory.ItemSpectralArrow && stack.ItemID != inventory.ItemTippedArrow) || stack.Count != 1 {
		return nil
	}
	if !validPlayerKinematics(position, 0, 0) || !finiteMovementDelta(velocity) || velocity.Length() == 0 || velocity.Length() > 128 {
		return nil
	}
	if e.ArrowProjectiles == nil {
		e.ArrowProjectiles = make(map[int32]*ArrowProjectile)
	}
	id := e.nextArrowID
	e.nextArrowID++
	p := &ArrowProjectile{ID: id, OwnerID: ownerID, Stack: stack.Clone(), Position: position, Velocity: velocity, Recoverable: recoverable, PiercingLevel: options.PiercingLevel, ShotID: options.ShotID}
	e.ArrowProjectiles[id] = p
	return p
}

func (e *Engine) GetArrowProjectiles() []ArrowProjectile {
	e.mu.RLock()
	defer e.mu.RUnlock()
	ids := make([]int, 0, len(e.ArrowProjectiles))
	for id := range e.ArrowProjectiles {
		ids = append(ids, int(id))
	}
	sort.Ints(ids)
	out := make([]ArrowProjectile, 0, len(ids))
	for _, id := range ids {
		if p := e.ArrowProjectiles[int32(id)]; p != nil {
			snapshot := *p
			snapshot.Stack = p.Stack.Clone()
			snapshot.HitMobIDs = append([]int32(nil), p.HitMobIDs...)
			snapshot.HitPlayerIDs = append([]int32(nil), p.HitPlayerIDs...)
			out = append(out, snapshot)
		}
	}
	return out
}

func (e *Engine) tickArrowProjectilesLocked(getBlock func(int32, int32, int32) int32) {
	for id, p := range e.ArrowProjectiles {
		if p == nil || p.AgeTicks < 0 || p.PiercingLevel < 0 || p.PiercingLevel > 4 || p.PiercedCount < 0 || p.PiercedCount > p.PiercingLevel || p.Stack.Count != 1 || (p.Stack.ItemID != inventory.ItemArrow && p.Stack.ItemID != inventory.ItemSpectralArrow && p.Stack.ItemID != inventory.ItemTippedArrow) || !validPlayerKinematics(p.Position, 0, 0) || !finiteMovementDelta(p.Velocity) || p.Velocity.Length() > 128 || p.AgeTicks >= 1200 {
			delete(e.ArrowProjectiles, id)
			continue
		}
		p.AgeTicks++
		v := p.Velocity
		speed := v.Length()
		if speed <= 1e-9 {
			delete(e.ArrowProjectiles, id)
			continue
		}
		start, end := p.Position, p.Position.Add(v)
		blockHit := RaycastBlocks(start, v.Scale(1/speed), speed, getBlock)
		nearest := 2.0
		var hitMob *MobEntity
		for _, mob := range e.Mobs {
			if !validMobState(mob) || mob.Dimension != e.CurrentDimension || containsProjectileTarget(p.HitMobIDs, mob.ID) {
				continue
			}
			h := mobProjectileHeightForMob(mob)
			min := Vec3{mob.Position.X - .35, mob.Position.Y, mob.Position.Z - .35}
			max := Vec3{mob.Position.X + .35, mob.Position.Y + h, mob.Position.Z + .35}
			if t, ok := segmentIntersectsAABB(start, end, min, max); ok && t < nearest {
				nearest, hitMob = t, mob
			}
		}
		var hitPlayer *PlayerEntity
		for _, player := range e.Players {
			if player == nil || !player.IsAlive || player.ID == p.OwnerID || containsProjectileTarget(p.HitPlayerIDs, player.ID) || !validPlayerKinematics(player.Position, player.Yaw, player.Pitch) {
				continue
			}
			box := NewPlayerAABB(player.Position)
			if t, ok := segmentIntersectsAABB(start, end, box.Min, box.Max); ok && t < nearest {
				nearest, hitMob, hitPlayer = t, nil, player
			}
		}
		if (hitMob != nil || hitPlayer != nil) && (!blockHit.Hit || nearest*speed < blockHit.Distance) {
			pos := start.Add(v.Scale(nearest))
			damage := float32(math.Ceil(speed * 2.0))
			mobType := MobType(0)
			killed := false
			if hitMob != nil && hitMob.HurtTime <= 5 {
				mobType = hitMob.Type
				hitMob.Velocity = hitMob.Velocity.Add(v.Normalize().Scale(.25))
				effectiveDamage := mobDamageAfterResistance(hitMob, damage)
				if effectiveDamage > 0 {
					hitMob.Health -= effectiveDamage
					e.trySpawnSilverfishFromInfestedMobHitLocked(hitMob)
					hitMob.HurtTime = 10
					hitMob.LastHurtTime = time.Now()
					e.silverfishCallForHelpLocked(hitMob)
					e.markMobChunkDirtyLocked(hitMob.Dimension, hitMob.Position)
				}
				if effectiveDamage > 0 && hitMob.Health <= 0 {
					killed = true
					hitMob.Health = 0
					hitMob.IsAlive = false
					for _, stack := range e.resolveMobDeathLocked(hitMob) {
						e.spawnItemDropStackLocked(stack, hitMob.Position.Add(Vec3{Y: .5}), Vec3{Y: .15}, .2)
					}
					delete(e.Mobs, hitMob.ID)
				}
			} else if hitPlayer != nil && hitPlayer.HurtTimer <= 5 {
				hitPlayer.Velocity = hitPlayer.Velocity.Add(v.Normalize().Scale(.25))
				e.applyPlayerDamageLocked(hitPlayer, damage, "projectile")
			}
			if hitPlayer != nil && p.Stack.ItemID == inventory.ItemTippedArrow {
				e.applyTippedArrowToPlayerLocked(hitPlayer, p.Stack)
			}
			if hitMob != nil && hitMob.IsAlive && p.Stack.ItemID == inventory.ItemTippedArrow {
				e.applyTippedArrowToMobLocked(hitMob, p.Stack)
				killed = killed || !hitMob.IsAlive
			}
			if p.Stack.ItemID == inventory.ItemSpectralArrow {
				if hitMob != nil {
					hitMob.GlowingTicks = max(hitMob.GlowingTicks, 200)
					e.markMobChunkDirtyLocked(hitMob.Dimension, hitMob.Position)
				} else if hitPlayer != nil {
					e.addPlayerEffectLocked(hitPlayer, inventory.FoodStatusEffect{ID: inventory.EffectGlowing, DurationTicks: 200})
				}
			}
			select {
			case e.Events <- WorldEvent{Type: "arrow_hit_entity", PlayerID: p.OwnerID, Position: pos, MobType: mobType, Killed: killed, ShotID: p.ShotID}:
			default:
			}
			if p.PiercedCount < p.PiercingLevel {
				if hitMob != nil {
					p.HitMobIDs = append(p.HitMobIDs, hitMob.ID)
				}
				if hitPlayer != nil {
					p.HitPlayerIDs = append(p.HitPlayerIDs, hitPlayer.ID)
				}
				p.PiercedCount++
				p.Position = pos.Add(v.Normalize().Scale(.36))
				continue
			}
			delete(e.ArrowProjectiles, id)
			continue
		}
		if blockHit.Hit {
			if p.Recoverable {
				e.spawnItemDropStackLocked(p.Stack, blockHit.HitPos, Vec3{}, .5)
			}
			delete(e.ArrowProjectiles, id)
			continue
		}
		p.Position = end
		p.Velocity = Vec3{X: v.X * .99, Y: v.Y*.99 - .05, Z: v.Z * .99}
	}
}

func (e *Engine) applyTippedArrowToMobLocked(mob *MobEntity, stack inventory.ItemStack) {
	if mob == nil || !mob.IsAlive || e.Mobs[mob.ID] != mob || stack.Components == nil {
		return
	}
	contents, ok := stack.Components.Get("minecraft:potion_contents").(*nbt.CompoundTag)
	if !ok {
		return
	}
	if potion := contents.GetString("potion"); potion != "" {
		if properties, found := drinkablePotionProperties[potion]; found {
			if properties.instantHeal > 0 {
				properties.instantHeal = max(1, properties.instantHeal/8)
			}
			if properties.instantHarm > 0 {
				properties.instantHarm = max(1, properties.instantHarm/8)
			}
			e.applyPotionPropertiesToMobLocked(mob, properties, 1, .125)
			if !mob.IsAlive {
				return
			}
		}
	}
	if custom, ok := contents.Get("custom_effects").(*nbt.ListTag); ok {
		for _, raw := range custom.Elements {
			entry, ok := raw.(*nbt.CompoundTag)
			if !ok || entry.GetString("id") == "" || entry.GetInt("duration") <= 0 {
				continue
			}
			mob.addStatusEffect(inventory.FoodStatusEffect{ID: entry.GetString("id"), DurationTicks: max(1, int(entry.GetInt("duration"))/8), Amplifier: max(0, int(entry.GetInt("amplifier")))})
		}
	}
	e.markMobChunkDirtyLocked(mob.Dimension, mob.Position)
}

func containsProjectileTarget(ids []int32, id int32) bool {
	for _, candidate := range ids {
		if candidate == id {
			return true
		}
	}
	return false
}

func (e *Engine) applyTippedArrowToPlayerLocked(player *PlayerEntity, stack inventory.ItemStack) {
	if player == nil || stack.Components == nil {
		return
	}
	contents, ok := stack.Components.Get("minecraft:potion_contents").(*nbt.CompoundTag)
	if !ok {
		return
	}
	if potion := contents.GetString("potion"); potion != "" {
		if properties, found := drinkablePotionProperties[potion]; found {
			if properties.instantHeal > 0 {
				player.Health = min(float32(20), player.Health+float32(max(1, properties.instantHeal/8)))
				e.syncClientPlayerEffectsLocked(player)
			}
			if properties.instantHarm > 0 {
				e.applyPlayerDamageLocked(player, float32(max(1, properties.instantHarm/8)), "magic")
			}
			for _, effect := range []inventory.FoodStatusEffect{properties.effect, properties.extraEffect} {
				if effect.ID == "" {
					continue
				}
				effect.DurationTicks = max(1, effect.DurationTicks/8)
				e.addPlayerEffectLocked(player, effect)
			}
		}
	}
	custom, ok := contents.Get("custom_effects").(*nbt.ListTag)
	if !ok {
		return
	}
	for _, raw := range custom.Elements {
		entry, ok := raw.(*nbt.CompoundTag)
		if !ok {
			continue
		}
		effectID := entry.GetString("id")
		duration := int(entry.GetInt("duration"))
		if effectID == "" || duration <= 0 {
			continue
		}
		e.addPlayerEffectLocked(player, inventory.FoodStatusEffect{ID: effectID, DurationTicks: max(1, duration/8), Amplifier: max(0, int(entry.GetInt("amplifier")))})
	}
}
