package sim

import (
	"sort"
)

// WindChargeProjectile is a small, non-damaging projectile that knocks nearby
// entities away when it hits a block or entity.
type WindChargeProjectile struct {
	ID       int32
	OwnerID  int32
	Position Vec3
	Velocity Vec3
	AgeTicks int
}

func (e *Engine) SpawnWindChargeProjectile(ownerID int32, position, velocity Vec3) *WindChargeProjectile {
	if !validPlayerKinematics(position, 0, 0) || !finiteMovementDelta(velocity) || velocity.Length() == 0 || velocity.Length() > 128 {
		return nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.spawnWindChargeProjectileLocked(ownerID, position, velocity)
}

func (e *Engine) spawnWindChargeProjectileLocked(ownerID int32, position, velocity Vec3) *WindChargeProjectile {
	if !validPlayerKinematics(position, 0, 0) || !finiteMovementDelta(velocity) || velocity.Length() == 0 || velocity.Length() > 128 {
		return nil
	}
	if e.WindChargeProjectiles == nil {
		e.WindChargeProjectiles = make(map[int32]*WindChargeProjectile)
	}
	id := e.nextWindChargeID
	e.nextWindChargeID++
	p := &WindChargeProjectile{ID: id, OwnerID: ownerID, Position: position, Velocity: velocity}
	e.WindChargeProjectiles[id] = p
	return p
}

func validWindChargeProjectile(p *WindChargeProjectile) bool {
	return p != nil && p.AgeTicks >= 0 && validPlayerKinematics(p.Position, 0, 0) && finiteMovementDelta(p.Velocity) && p.Velocity.Length() <= 128
}

func (e *Engine) GetWindChargeProjectiles() []WindChargeProjectile {
	e.mu.RLock()
	defer e.mu.RUnlock()
	ids := make([]int, 0, len(e.WindChargeProjectiles))
	for id := range e.WindChargeProjectiles {
		ids = append(ids, int(id))
	}
	sort.Ints(ids)
	out := make([]WindChargeProjectile, 0, len(ids))
	for _, id := range ids {
		if p := e.WindChargeProjectiles[int32(id)]; p != nil {
			out = append(out, *p)
		}
	}
	return out
}

func (e *Engine) tickWindChargeProjectilesLocked(getBlock func(int32, int32, int32) int32) {
	for id, p := range e.WindChargeProjectiles {
		if !validWindChargeProjectile(p) || p.AgeTicks > 100 {
			delete(e.WindChargeProjectiles, id)
			continue
		}
		p.AgeTicks++
		start := p.Position
		end := start.Add(p.Velocity)
		speed := p.Velocity.Length()
		blockHit := RaycastBlocks(start, p.Velocity.Scale(1/speed), speed, getBlock)
		entityT := 2.0
		hitEntity := false
		for _, mob := range e.Mobs {
			if !validMobState(mob) || mob.Dimension != e.CurrentDimension {
				continue
			}
			h := mobProjectileHeightForMob(mob)
			min := Vec3{X: mob.Position.X - .35, Y: mob.Position.Y, Z: mob.Position.Z - .35}
			max := Vec3{X: mob.Position.X + .35, Y: mob.Position.Y + h, Z: mob.Position.Z + .35}
			if t, ok := segmentIntersectsAABB(start, end, min, max); ok && t < entityT {
				entityT, hitEntity = t, true
			}
		}
		for _, player := range e.Players {
			if player == nil || !player.IsAlive || player.ID == p.OwnerID || !validPlayerKinematics(player.Position, player.Yaw, player.Pitch) {
				continue
			}
			box := NewPlayerAABB(player.Position)
			if t, ok := segmentIntersectsAABB(start, end, box.Min, box.Max); ok && t < entityT {
				entityT, hitEntity = t, true
			}
		}
		if hitEntity && (!blockHit.Hit || entityT*speed < blockHit.Distance) {
			p.Position = start.Add(p.Velocity.Scale(entityT))
			e.applyWindBurstLocked(p.Position)
			delete(e.WindChargeProjectiles, id)
			continue
		}
		if blockHit.Hit {
			p.Position = blockHit.HitPos
			e.applyWindBurstLocked(p.Position)
			delete(e.WindChargeProjectiles, id)
			continue
		}
		p.Position = end
		p.Velocity = Vec3{X: p.Velocity.X * .99, Y: p.Velocity.Y*.99 - .01, Z: p.Velocity.Z * .99}
	}
}

func (e *Engine) applyWindBurstLocked(center Vec3) {
	e.applyWindBurstLockedWithEvents(center, true)
}

func (e *Engine) applyWindBurstLockedWithEvents(center Vec3, emitPlayerEvents bool) {
	const radius = 3.0
	knockback := func(pos, velocity Vec3) Vec3 {
		delta := pos.Sub(center)
		distance := delta.Length()
		if distance > radius || distance < 1e-6 {
			return velocity
		}
		falloff := 1 - distance/radius
		away := delta.Scale(1 / distance)
		return velocity.Add(Vec3{X: away.X * (1.1 * falloff), Y: .45 + .65*falloff, Z: away.Z * (1.1 * falloff)})
	}
	for _, mob := range e.Mobs {
		if validMobState(mob) && mob.Dimension == e.CurrentDimension {
			mob.Velocity = knockback(mob.Position.Add(Vec3{Y: .5}), mob.Velocity)
		}
	}
	for id, player := range e.Players {
		if player != nil && player.IsAlive && validPlayerKinematics(player.Position, player.Yaw, player.Pitch) {
			before := player.Velocity
			player.Velocity = knockback(player.Position.Add(Vec3{Y: .9}), before)
			if emitPlayerEvents && player.Velocity != before {
				select {
				case e.Events <- WorldEvent{Type: "wind_charge_burst", PlayerID: id, Position: player.Position}:
				default:
				}
			}
			if snapshot, ok := e.clientPlayers[id]; ok {
				snapshot.Velocity = player.Velocity
				e.clientPlayers[id] = snapshot
			}
		}
	}
}
