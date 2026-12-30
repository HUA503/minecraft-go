package sim

import (
	"math"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

var conduitFrameOffsets = func() []world.BlockPos {
	offsets := make([]world.BlockPos, 0, 42)
	for a := int32(-2); a <= 2; a += 4 {
		for b := int32(-2); b <= 2; b++ {
			offsets = append(offsets,
				world.BlockPos{X: a, Y: b}, world.BlockPos{X: b, Y: a},
				world.BlockPos{X: a, Z: b}, world.BlockPos{X: b, Z: a},
				world.BlockPos{Y: a, Z: b}, world.BlockPos{Y: b, Z: a},
			)
		}
	}
	// The three rings share their six axial endpoints. De-duplicate these
	// positions so frame size matches the 42-block maximum.
	seen := make(map[world.BlockPos]struct{}, 42)
	unique := offsets[:0]
	for _, pos := range offsets {
		if _, ok := seen[pos]; ok {
			continue
		}
		seen[pos] = struct{}{}
		unique = append(unique, pos)
	}
	return unique
}()

func isConduitFrameBlock(state int32) bool {
	if state == 169 { // Legacy sea lantern runtime ID.
		return true
	}
	for _, name := range [...]string{"prismarine", "prismarine_bricks", "dark_prismarine"} {
		if definition, ok := inventory.ExtendedBlockByName("minecraft:" + name); ok && definition.RuntimeID == state {
			return true
		}
	}
	return false
}

func (e *Engine) indexConduitStateLocked(dimension int, pos world.BlockPos, state int32) {
	if dimension < 0 || dimension >= len(e.conduitBlocks) {
		return
	}
	if state == inventory.ItemConduit {
		e.conduitBlocks[dimension][pos] = struct{}{}
	} else {
		delete(e.conduitBlocks[dimension], pos)
	}
}

func (e *Engine) indexConduitsChunkLocked(dimension int, chunk *world.Chunk) {
	if dimension < 0 || dimension >= len(e.conduitBlocks) || chunk == nil {
		return
	}
	for y := int32(world.MinWorldY); y <= int32(world.MaxWorldY); y++ {
		for z := int32(0); z < 16; z++ {
			for x := int32(0); x < 16; x++ {
				pos := world.BlockPos{X: chunk.Pos.X*16 + x, Y: y, Z: chunk.Pos.Z*16 + z}
				if chunk.GetBlock(pos.X, pos.Y, pos.Z) == inventory.ItemConduit {
					e.conduitBlocks[dimension][pos] = struct{}{}
				}
			}
		}
	}
}

func conduitFrameCountLocked(e *Engine, center world.BlockPos) int {
	count := 0
	for _, offset := range conduitFrameOffsets {
		if isConduitFrameBlock(e.getBlockLocked(center.X+offset.X, center.Y+offset.Y, center.Z+offset.Z)) {
			count++
		}
	}
	return count
}

func conduitRadius(frameCount int) float64 {
	switch {
	case frameCount < 16:
		return 0
	case frameCount < 21:
		return 32
	case frameCount < 28:
		return 48
	case frameCount < 35:
		return 64
	case frameCount < 42:
		return 80
	default:
		return 96
	}
}

func (e *Engine) conduitWaterEnclosedLocked(center world.BlockPos) bool {
	for dy := int32(-1); dy <= 1; dy++ {
		for dz := int32(-1); dz <= 1; dz++ {
			for dx := int32(-1); dx <= 1; dx++ {
				if dx == 0 && dy == 0 && dz == 0 {
					continue // The conduit occupies the center water cell.
				}
				if !inventory.IsWaterBlock(e.getBlockLocked(center.X+dx, center.Y+dy, center.Z+dz)) {
					return false
				}
			}
		}
	}
	return true
}

// tickConduitsLocked refreshes conduit power at a 1-second cadence. The caller
// holds Engine.mu and Engine.mobMu through Tick.
func (e *Engine) tickConduitsLocked() {
	positions := e.conduitBlocks[e.CurrentDimension]
	for pos := range positions {
		if e.World[pos.ToChunkPos()] == nil {
			continue
		}
		if e.getBlockLocked(pos.X, pos.Y, pos.Z) != inventory.ItemConduit {
			delete(positions, pos)
			continue
		}
		frameCount := conduitFrameCountLocked(e, pos)
		radius := conduitRadius(frameCount)
		if radius == 0 || !e.conduitWaterEnclosedLocked(pos) {
			continue
		}
		if frameCount == 42 && e.TickCount%40 == 0 {
			e.conduitAttackHostilesLocked(pos)
		}
		radiusSquared := radius * radius
		for _, player := range e.Players {
			if player == nil || !player.IsAlive {
				continue
			}
			dx := player.Position.X - (float64(pos.X) + 0.5)
			dy := player.Position.Y - (float64(pos.Y) + 0.5)
			dz := player.Position.Z - (float64(pos.Z) + 0.5)
			if dx*dx+dy*dy+dz*dz > radiusSquared {
				continue
			}
			head := world.BlockPos{
				X: int32(math.Floor(player.Position.X)),
				Y: int32(math.Floor(player.Position.Y + 1.6)),
				Z: int32(math.Floor(player.Position.Z)),
			}
			if !inventory.IsWaterBlock(e.getBlockLocked(head.X, head.Y, head.Z)) {
				continue
			}
			e.addPlayerEffectLocked(player, inventory.FoodStatusEffect{ID: inventory.EffectConduitPower, DurationTicks: 40})
		}
	}
}

func conduitHostileMob(mobType MobType) bool {
	switch mobType {
	case MobZombie, MobSkeleton, MobCreeper, MobEnderman, MobSpider, MobSilverfish,
		MobStray, MobHusk, MobZombieVillager, MobFrostbite, MobCaveSpider, MobSlime:
		return true
	default:
		return false
	}
}

// conduitAttackHostilesLocked mirrors the full-frame conduit pulse. Tick holds
// mobMu and mu, so this performs the same state changes as DamageMob without
// trying to reacquire either lock.
func (e *Engine) conduitAttackHostilesLocked(center world.BlockPos) {
	cx, cy, cz := float64(center.X)+0.5, float64(center.Y)+0.5, float64(center.Z)+0.5
	targets := make([]*MobEntity, 0, 4)
	for _, mob := range e.Mobs {
		if !validMobState(mob) || mob.Dimension != e.CurrentDimension || !conduitHostileMob(mob.Type) || mob.HurtTime > 5 {
			continue
		}
		dx, dy, dz := mob.Position.X-cx, mob.Position.Y-cy, mob.Position.Z-cz
		if dx*dx+dy*dy+dz*dz > 64 {
			continue
		}
		mobBlock := world.BlockPos{
			X: int32(math.Floor(mob.Position.X)),
			Y: int32(math.Floor(mob.Position.Y)),
			Z: int32(math.Floor(mob.Position.Z)),
		}
		if !inventory.IsWaterBlock(e.getBlockLocked(mobBlock.X, mobBlock.Y, mobBlock.Z)) {
			continue
		}
		targets = append(targets, mob)
	}
	if len(targets) == 0 {
		return
	}
	// A complete conduit picks one eligible wet hostile per pulse.
	mob := targets[int(e.nextRandomTickValueLocked()%uint64(len(targets)))]
	damage := mobDamageAfterResistance(mob, 4)
	if damage <= 0 {
		return
	}
	mob.Health -= damage
	e.trySpawnSilverfishFromInfestedMobHitLocked(mob)
	mob.HurtTime = 10
	mob.LastHurtTime = time.Now()
	e.silverfishCallForHelpLocked(mob)
	e.markMobChunkDirtyLocked(mob.Dimension, mob.Position)
	if mob.Health > 0 {
		return
	}
	mob.Health = 0
	mob.IsAlive = false
	drops := e.resolveMobDeathLocked(mob)
	for _, stack := range drops {
		e.spawnItemDropStackLocked(stack, mob.Position.Add(Vec3{Y: 0.5}), Vec3{Y: 0.15}, 0.2)
	}
	delete(e.Mobs, mob.ID)
}
