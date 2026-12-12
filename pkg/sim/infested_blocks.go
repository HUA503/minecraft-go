package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// releaseSilverfishFromInfestedBlock applies the infested-block break behavior.
// The caller must have already removed the block and must not hold Engine.mu.
func (e *Engine) releaseSilverfishFromInfestedBlock(playerID int32, pos world.BlockPos, blockID int32) {
	if !inventory.IsInfestedBlock(blockID) {
		return
	}
	e.mobMu.Lock()
	defer e.mobMu.Unlock()
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.Difficulty == 0 {
		return
	}
	if player, ok := e.Players[playerID]; ok && player != nil && player.GameMode == 1 {
		return
	}
	e.spawnMobLocked(MobSilverfish, Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y), Z: float64(pos.Z) + 0.5})
}

// silverfishCallForHelpLocked wakes loaded infested blocks near a silverfish
// after it is hit. The public combat entry points hold mobMu and Engine.mu.
func (e *Engine) silverfishCallForHelpLocked(mob *MobEntity) {
	if mob == nil || mob.Type != MobSilverfish || mob.Dimension != e.CurrentDimension || mob.Health <= 0 || e.Difficulty == 0 {
		return
	}
	center := mobBlockPos(mob.Position)
	for y := center.Y - 5; y <= center.Y+5; y++ {
		for z := center.Z - 10; z <= center.Z+10; z++ {
			for x := center.X - 10; x <= center.X+10; x++ {
				block := e.getBlockLocked(x, y, z)
				if !inventory.IsInfestedBlock(block) {
					continue
				}
				host, ok := inventory.InfestedHostBlock(block)
				if !ok {
					continue
				}
				e.setBlockLocked(x, y, z, host)
				e.spawnMobLocked(MobSilverfish, Vec3{X: float64(x) + 0.5, Y: float64(y), Z: float64(z) + 0.5})
			}
		}
	}
}
