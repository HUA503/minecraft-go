package sim

import (
	"math"
	"sort"
	"time"
)

// IceBallProjectile is a thrown Java 26.4 ice ball. Velocity is measured in
// blocks per tick; its hit damage scales with the speed at impact.
type IceBallProjectile struct {
	ID       int32
	OwnerID  int32
	Position Vec3
	Velocity Vec3
	AgeTicks int
}

func (e *Engine) SpawnIceBallProjectile(ownerID int32, position, velocity Vec3) *IceBallProjectile {
	if !validPlayerKinematics(position, 0, 0) || !finiteMovementDelta(velocity) || velocity.Length() == 0 || velocity.Length() > 128 {
		return nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.IceBallProjectiles == nil {
		e.IceBallProjectiles = make(map[int32]*IceBallProjectile)
	}
	id := e.nextIceBallID
	e.nextIceBallID++
	projectile := &IceBallProjectile{ID: id, OwnerID: ownerID, Position: position, Velocity: velocity}
	e.IceBallProjectiles[id] = projectile
	return projectile
}

func validIceBallProjectile(projectile *IceBallProjectile) bool {
	return projectile != nil && projectile.AgeTicks >= 0 && validPlayerKinematics(projectile.Position, 0, 0) &&
		finiteMovementDelta(projectile.Velocity) && projectile.Velocity.Length() <= 128
}

func (e *Engine) GetIceBallProjectiles() []IceBallProjectile {
	e.mu.RLock()
	defer e.mu.RUnlock()
	ids := make([]int, 0, len(e.IceBallProjectiles))
	for id := range e.IceBallProjectiles {
		ids = append(ids, int(id))
	}
	sort.Ints(ids)
	out := make([]IceBallProjectile, 0, len(ids))
	for _, id := range ids {
		if projectile := e.IceBallProjectiles[int32(id)]; projectile != nil {
			out = append(out, *projectile)
		}
	}
	return out
}

func (e *Engine) tickIceBallProjectilesLocked(getBlock func(int32, int32, int32) int32) {
	for id, projectile := range e.IceBallProjectiles {
		if !validIceBallProjectile(projectile) || projectile.AgeTicks >= 200 {
			delete(e.IceBallProjectiles, id)
			continue
		}
		projectile.AgeTicks++
		velocity := projectile.Velocity
		speed := velocity.Length()
		if speed <= 1e-9 {
			delete(e.IceBallProjectiles, id)
			continue
		}
		start, end := projectile.Position, projectile.Position.Add(velocity)
		blockHit := RaycastBlocks(start, velocity.Scale(1/speed), speed, getBlock)
		nearestT := 2.0
		var hitMob *MobEntity
		for _, mob := range e.Mobs {
			if !validMobState(mob) || mob.Dimension != e.CurrentDimension {
				continue
			}
			height := mobProjectileHeightForMob(mob)
			min := Vec3{X: mob.Position.X - .35, Y: mob.Position.Y, Z: mob.Position.Z - .35}
			max := Vec3{X: mob.Position.X + .35, Y: mob.Position.Y + height, Z: mob.Position.Z + .35}
			if t, ok := segmentIntersectsAABB(start, end, min, max); ok && t < nearestT {
				nearestT, hitMob = t, mob
			}
		}
		var hitPlayer *PlayerEntity
		for _, player := range e.Players {
			if player == nil || !player.IsAlive || player.ID == projectile.OwnerID || !validPlayerKinematics(player.Position, player.Yaw, player.Pitch) {
				continue
			}
			box := NewPlayerAABB(player.Position)
			if t, ok := segmentIntersectsAABB(start, end, box.Min, box.Max); ok && t < nearestT {
				nearestT, hitMob, hitPlayer = t, nil, player
			}
		}
		if (hitMob != nil || hitPlayer != nil) && (!blockHit.Hit || nearestT*speed < blockHit.Distance) {
			projectile.Position = start.Add(velocity.Scale(nearestT))
			damage := float32(math.Ceil(speed * 1.395))
			var hitMobType MobType
			killedMob := false
			if hitMob != nil && hitMob.HurtTime <= 5 {
				hitMobType = hitMob.Type
				hitMob.Velocity = hitMob.Velocity.Add(velocity.Normalize().Scale(0.25))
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
					killedMob = true
					hitMob.Health = 0
					hitMob.IsAlive = false
					for _, stack := range e.resolveMobDeathLocked(hitMob) {
						e.spawnItemDropStackLocked(stack, hitMob.Position.Add(Vec3{Y: .5}), Vec3{Y: .15}, .2)
					}
					delete(e.Mobs, hitMob.ID)
				}
			} else if hitPlayer != nil && hitPlayer.HurtTimer <= 5 {
				hitPlayer.Velocity = hitPlayer.Velocity.Add(velocity.Normalize().Scale(0.25))
				e.applyPlayerDamageLocked(hitPlayer, damage, "projectile")
			}
			select {
			case e.Events <- WorldEvent{Type: "ice_ball_hit", PlayerID: projectile.OwnerID, Position: projectile.Position, MobType: hitMobType, Killed: killedMob}:
			default:
			}
			delete(e.IceBallProjectiles, id)
			continue
		}
		if blockHit.Hit {
			projectile.Position = blockHit.HitPos
			delete(e.IceBallProjectiles, id)
			continue
		}
		projectile.Position = end
		projectile.Velocity = Vec3{X: velocity.X * .99, Y: velocity.Y*.99 - .03, Z: velocity.Z * .99}
	}
}
