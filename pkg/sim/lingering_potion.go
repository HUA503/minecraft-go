package sim

import "sort"

// LingeringPotionCloud applies its potion repeatedly to nearby players while
// its radius and remaining lifetime decay.
type LingeringPotionCloud struct {
	ID               int32
	Potion           string
	Position         Vec3
	Radius           float64
	DurationTicks    int
	AgeTicks         int
	ReapplyAtTick    map[int32]int
	ReapplyAtMobTick map[int32]int
}

func (e *Engine) spawnLingeringPotionCloudLocked(potion string, position Vec3) {
	if _, ok := drinkablePotionProperties[potion]; !ok || !validPlayerKinematics(position, 0, 0) {
		return
	}
	if e.LingeringPotionClouds == nil {
		e.LingeringPotionClouds = make(map[int32]*LingeringPotionCloud)
	}
	e.nextLingeringCloudID++
	e.LingeringPotionClouds[e.nextLingeringCloudID] = &LingeringPotionCloud{
		ID: e.nextLingeringCloudID, Potion: potion, Position: position,
		Radius: 3, DurationTicks: 600, ReapplyAtTick: make(map[int32]int), ReapplyAtMobTick: make(map[int32]int),
	}
	select {
	case e.Events <- WorldEvent{Type: "potion_cloud"}:
	default:
	}
}

func validLingeringPotionCloud(cloud *LingeringPotionCloud) bool {
	if cloud == nil || cloud.DurationTicks < 0 || cloud.AgeTicks < 0 || cloud.Radius < 0 ||
		!validPlayerKinematics(cloud.Position, 0, 0) || cloud.ReapplyAtTick == nil || cloud.ReapplyAtMobTick == nil {
		return false
	}
	_, ok := drinkablePotionProperties[cloud.Potion]
	return ok
}

func (e *Engine) GetLingeringPotionClouds() []LingeringPotionCloud {
	e.mu.RLock()
	defer e.mu.RUnlock()
	ids := make([]int, 0, len(e.LingeringPotionClouds))
	for id := range e.LingeringPotionClouds {
		ids = append(ids, int(id))
	}
	sort.Ints(ids)
	clouds := make([]LingeringPotionCloud, 0, len(ids))
	for _, id := range ids {
		if cloud := e.LingeringPotionClouds[int32(id)]; cloud != nil {
			snapshot := *cloud
			snapshot.ReapplyAtTick = make(map[int32]int, len(cloud.ReapplyAtTick))
			for playerID, tick := range cloud.ReapplyAtTick {
				snapshot.ReapplyAtTick[playerID] = tick
			}
			snapshot.ReapplyAtMobTick = make(map[int32]int, len(cloud.ReapplyAtMobTick))
			for mobID, tick := range cloud.ReapplyAtMobTick {
				snapshot.ReapplyAtMobTick[mobID] = tick
			}
			clouds = append(clouds, snapshot)
		}
	}
	return clouds
}

func (e *Engine) tickLingeringPotionCloudsLocked() {
	for id, cloud := range e.LingeringPotionClouds {
		if !validLingeringPotionCloud(cloud) || cloud.DurationTicks <= 0 {
			delete(e.LingeringPotionClouds, id)
			continue
		}
		cloud.AgeTicks++
		cloud.DurationTicks--
		cloud.Radius = 3 * float64(cloud.DurationTicks) / 600
		if cloud.Radius <= .1 {
			delete(e.LingeringPotionClouds, id)
			continue
		}
		for _, player := range e.Players {
			if player == nil || !player.IsAlive || !validPlayerKinematics(player.Position, player.Yaw, player.Pitch) ||
				cloud.AgeTicks < cloud.ReapplyAtTick[player.ID] || player.Position.Add(Vec3{Y: .9}).DistanceTo(cloud.Position) > cloud.Radius {
				continue
			}
			e.applyLingeringPotionToPlayerLocked(player, cloud.Potion)
			cloud.ReapplyAtTick[player.ID] = cloud.AgeTicks + 20
		}
		for _, mob := range e.Mobs {
			if !validMobState(mob) || mob.Dimension != e.CurrentDimension || cloud.AgeTicks < cloud.ReapplyAtMobTick[mob.ID] ||
				mob.Position.Add(Vec3{Y: mobProjectileHeightForMob(mob) * .5}).DistanceTo(cloud.Position) > cloud.Radius {
				continue
			}
			properties, ok := drinkablePotionProperties[cloud.Potion]
			if !ok {
				continue
			}
			e.applyPotionPropertiesToMobLocked(mob, properties, .25, 1)
			cloud.ReapplyAtMobTick[mob.ID] = cloud.AgeTicks + 20
		}
	}
}

func (e *Engine) applyLingeringPotionToPlayerLocked(player *PlayerEntity, potion string) {
	properties, ok := drinkablePotionProperties[potion]
	if !ok {
		return
	}
	if properties.instantHeal > 0 {
		player.Health = min(20, player.Health+float32(properties.instantHeal)*.25)
	}
	if properties.instantHarm > 0 {
		e.applyPlayerDamageLocked(player, float32(properties.instantHarm)*.25, "magic")
	}
	if properties.effect.ID != "" {
		effect := properties.effect
		effect.DurationTicks = max(1, effect.DurationTicks/4)
		e.addPlayerEffectLocked(player, effect)
	}
	if properties.extraEffect.ID != "" {
		effect := properties.extraEffect
		effect.DurationTicks = max(1, effect.DurationTicks/4)
		e.addPlayerEffectLocked(player, effect)
	}
}
