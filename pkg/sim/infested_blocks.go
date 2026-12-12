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
