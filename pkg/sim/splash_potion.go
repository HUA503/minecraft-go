package sim

import (
	"sort"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

// SplashPotionProjectile is a thrown potion bottle carrying its named vanilla
// potion component. It is removed on the first entity or block impact.
type SplashPotionProjectile struct {
	ID       int32
	OwnerID  int32
	ItemID   int32
	Potion   string
	Position Vec3
	Velocity Vec3
	AgeTicks int
}

func (e *Engine) SpawnSplashPotionProjectile(ownerID int32, stack inventory.ItemStack, position, velocity Vec3) *SplashPotionProjectile {
	return e.spawnBottlePotionProjectile(ownerID, inventory.ItemSplashPotion, stack, position, velocity)
}

func (e *Engine) SpawnLingeringPotionProjectile(ownerID int32, stack inventory.ItemStack, position, velocity Vec3) *SplashPotionProjectile {
	return e.spawnBottlePotionProjectile(ownerID, inventory.ItemLingeringPotion, stack, position, velocity)
}

func (e *Engine) spawnBottlePotionProjectile(ownerID int32, itemID int32, stack inventory.ItemStack, position, velocity Vec3) *SplashPotionProjectile {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.spawnBottlePotionProjectileLocked(ownerID, itemID, stack, position, velocity)
}

func (e *Engine) spawnBottlePotionProjectileLocked(ownerID int32, itemID int32, stack inventory.ItemStack, position, velocity Vec3) *SplashPotionProjectile {
	potion := inventory.PotionType(stack)
	if stack.ItemID != itemID || stack.Count != 1 ||
		!validPlayerKinematics(position, 0, 0) || !finiteMovementDelta(velocity) || velocity.Length() == 0 || velocity.Length() > 128 {
		return nil
	}
	if _, ok := drinkablePotionProperties[potion]; !ok {
		return nil
	}
	if e.SplashPotionProjectiles == nil {
		e.SplashPotionProjectiles = make(map[int32]*SplashPotionProjectile)
	}
	e.nextSplashPotionID++
	projectile := &SplashPotionProjectile{ID: e.nextSplashPotionID, OwnerID: ownerID, ItemID: itemID, Potion: potion, Position: position, Velocity: velocity}
	e.SplashPotionProjectiles[projectile.ID] = projectile
	return projectile
}

func validSplashPotionProjectile(projectile *SplashPotionProjectile) bool {
	if projectile == nil || (projectile.ItemID != inventory.ItemSplashPotion && projectile.ItemID != inventory.ItemLingeringPotion) || projectile.AgeTicks < 0 || !validPlayerKinematics(projectile.Position, 0, 0) ||
		!finiteMovementDelta(projectile.Velocity) || projectile.Velocity.Length() > 128 {
		return false
	}
	_, ok := drinkablePotionProperties[projectile.Potion]
	return ok
}

func (e *Engine) GetSplashPotionProjectiles() []SplashPotionProjectile {
	e.mu.RLock()
	defer e.mu.RUnlock()
	ids := make([]int, 0, len(e.SplashPotionProjectiles))
	for id := range e.SplashPotionProjectiles {
		ids = append(ids, int(id))
	}
	sort.Ints(ids)
	projectiles := make([]SplashPotionProjectile, 0, len(ids))
	for _, id := range ids {
		if projectile := e.SplashPotionProjectiles[int32(id)]; projectile != nil {
			projectiles = append(projectiles, *projectile)
		}
	}
	return projectiles
}

func (e *Engine) tickSplashPotionProjectilesLocked(getBlock func(int32, int32, int32) int32) {
	for id, projectile := range e.SplashPotionProjectiles {
		if !validSplashPotionProjectile(projectile) || projectile.AgeTicks > 100 {
			delete(e.SplashPotionProjectiles, id)
			continue
		}
		projectile.AgeTicks++
		start := projectile.Position
		end := start.Add(projectile.Velocity)
		speed := projectile.Velocity.Length()
		blockHit := RaycastBlocks(start, projectile.Velocity.Scale(1/speed), speed, getBlock)
		nearestT, hitEntity := 2.0, false
		for _, mob := range e.Mobs {
			if !validMobState(mob) || mob.Dimension != e.CurrentDimension {
				continue
			}
			height := mobProjectileHeightForMob(mob)
			min := Vec3{X: mob.Position.X - .35, Y: mob.Position.Y, Z: mob.Position.Z - .35}
			max := Vec3{X: mob.Position.X + .35, Y: mob.Position.Y + height, Z: mob.Position.Z + .35}
			if t, ok := segmentIntersectsAABB(start, end, min, max); ok && t < nearestT {
				nearestT, hitEntity = t, true
			}
		}
		for _, player := range e.Players {
			if player == nil || !player.IsAlive || player.ID == projectile.OwnerID || !validPlayerKinematics(player.Position, player.Yaw, player.Pitch) {
				continue
			}
			box := NewPlayerAABB(player.Position)
			if t, ok := segmentIntersectsAABB(start, end, box.Min, box.Max); ok && t < nearestT {
				nearestT, hitEntity = t, true
			}
		}
		if hitEntity && (!blockHit.Hit || nearestT*speed < blockHit.Distance) {
			projectile.Position = start.Add(projectile.Velocity.Scale(nearestT))
			e.resolveThrownPotionLocked(projectile)
			delete(e.SplashPotionProjectiles, id)
			continue
		}
		if blockHit.Hit {
			projectile.Position = blockHit.HitPos
			e.resolveThrownPotionLocked(projectile)
			delete(e.SplashPotionProjectiles, id)
			continue
		}
		projectile.Position = end
		projectile.Velocity = Vec3{X: projectile.Velocity.X * .99, Y: projectile.Velocity.Y*.99 - .05, Z: projectile.Velocity.Z * .99}
	}
}

func (e *Engine) resolveThrownPotionLocked(projectile *SplashPotionProjectile) {
	if projectile.ItemID == inventory.ItemLingeringPotion {
		e.spawnLingeringPotionCloudLocked(projectile.Potion, projectile.Position)
		return
	}
	e.applySplashPotionLocked(projectile.Potion, projectile.Position)
}

func (e *Engine) applySplashPotionLocked(potion string, center Vec3) {
	properties, ok := drinkablePotionProperties[potion]
	if !ok {
		return
	}
	for _, player := range e.Players {
		if player == nil || !player.IsAlive || !validPlayerKinematics(player.Position, player.Yaw, player.Pitch) {
			continue
		}
		distance := player.Position.Add(Vec3{Y: .9}).DistanceTo(center)
		if distance > 4 {
			continue
		}
		scale := max(.5, 1-distance/4)
		if properties.instantHeal > 0 {
			player.Health = min(20, player.Health+float32(properties.instantHeal)*float32(scale))
		}
		if properties.instantHarm > 0 {
			e.applyPlayerDamageLocked(player, float32(properties.instantHarm)*float32(scale), "magic")
		}
		if properties.effect.ID != "" {
			effect := properties.effect
			effect.DurationTicks = max(1, int(float64(effect.DurationTicks)*scale))
			e.addPlayerEffectLocked(player, effect)
		}
	}
	if properties.effect.ID == inventory.EffectFreezing {
		for _, mob := range e.Mobs {
			if !validMobState(mob) || mob.Dimension != e.CurrentDimension || mobImmuneToFreezing(mob.Type) {
				continue
			}
			distance := mob.Position.Add(Vec3{Y: mobProjectileHeightForMob(mob) * .5}).DistanceTo(center)
			if distance > 4 {
				continue
			}
			scale := max(.5, 1-distance/4)
			duration := max(1, int(float64(properties.effect.DurationTicks)*scale))
			if duration > mob.FreezingEffectTicks {
				mob.FreezingEffectTicks = duration
			}
		}
	}
	select {
	case e.Events <- WorldEvent{Type: "potion_splash"}:
	default:
	}
}
