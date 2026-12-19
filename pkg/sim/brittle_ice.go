package sim

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

const brittleIceCrackStageTicks int64 = 18

type brittleIceRuntimeKey struct {
	Dimension int
	Position  world.BlockPos
}

// updateBrittleIceContactsLocked advances the four block states while players
// or mobs stand on brittle ice. Engine.Tick calls this with Engine.mu held.
func (e *Engine) updateBrittleIceContactsLocked() {
	if e.brittleIceCrackAt == nil {
		e.brittleIceCrackAt = make(map[brittleIceRuntimeKey]int64)
	}
	active := make(map[brittleIceRuntimeKey]struct{})
	visit := func(position Vec3, radius float64) {
		if !finiteVec3(position) || math.IsNaN(radius) || math.IsInf(radius, 0) || radius < 0 {
			return
		}
		y := int32(math.Floor(position.Y - 1e-4))
		minX := int32(math.Floor(position.X - radius))
		maxX := int32(math.Floor(position.X + radius - 1e-6))
		minZ := int32(math.Floor(position.Z - radius))
		maxZ := int32(math.Floor(position.Z + radius - 1e-6))
		for z := minZ; z <= maxZ; z++ {
			for x := minX; x <= maxX; x++ {
				pos := world.BlockPos{X: x, Y: y, Z: z}
				cp := pos.ToChunkPos()
				chunk := e.World[cp]
				if chunk == nil {
					continue
				}
				state := chunk.GetBlock(x, y, z)
				if !inventory.IsBrittleIce(state) {
					continue
				}
				key := brittleIceRuntimeKey{Dimension: e.CurrentDimension, Position: pos}
				active[key] = struct{}{}
				due, exists := e.brittleIceCrackAt[key]
				if !exists {
					e.brittleIceCrackAt[key] = e.TickCount + brittleIceCrackStageTicks
					continue
				}
				if e.TickCount < due {
					continue
				}
				age, _ := inventory.BrittleIceStateProperties(state)
				if age >= inventory.BrittleIceMaxAge {
					// Brittle ice is collectible only with Silk Touch. The current
					// tool model has no Silk Touch enchantment, so the block breaks
					// without producing an item.
					e.setBlockLocked(x, y, z, inventory.ItemAir)
					delete(e.brittleIceCrackAt, key)
					continue
				}
				e.setBlockLocked(x, y, z, inventory.BrittleIceBlockState(age+1))
				e.brittleIceCrackAt[key] = e.TickCount + brittleIceCrackStageTicks
			}
		}
	}
	for _, player := range e.Players {
		if player != nil && player.IsAlive && player.OnGround {
			visit(player.Position, 0.3)
		}
	}
	for _, mob := range e.Mobs {
		if mob != nil && mob.IsAlive && mob.Dimension == e.CurrentDimension && mob.Velocity.Y == 0 {
			radius, _ := mobMovementDimensionsForMob(mob)
			if mob.IsBaby {
				radius *= 0.5
			}
			visit(mob.Position, radius)
		}
	}
	for key := range e.brittleIceCrackAt {
		if _, stillStanding := active[key]; !stillStanding {
			delete(e.brittleIceCrackAt, key)
		}
	}
}
