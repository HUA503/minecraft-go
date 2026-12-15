package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// removeUnsupportedBells removes wall, floor and ceiling bells carried by a
// block that was just mined. Tool mining creates a world drop; creative-style
// breaking gives the bell directly to the player when possible.
func (e *Engine) removeUnsupportedBells(support world.BlockPos, playerID int32, giveToPlayer bool) {
	for dx := int32(-1); dx <= 1; dx++ {
		for dy := int32(-1); dy <= 1; dy++ {
			for dz := int32(-1); dz <= 1; dz++ {
				if absInt32(dx)+absInt32(dy)+absInt32(dz) != 1 {
					continue
				}
				pos := world.BlockPos{X: support.X + dx, Y: support.Y + dy, Z: support.Z + dz}
				state := e.GetBlock(pos.X, pos.Y, pos.Z)
				sx, sy, sz, ok := inventory.BellSupportOffset(state)
				if !ok || pos.X+sx != support.X || pos.Y+sy != support.Y || pos.Z+sz != support.Z {
					continue
				}
				if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemAir) {
					continue
				}
				e.mu.Lock()
				if giveToPlayer {
					e.giveItemOrDropLocked(playerID, inventory.ItemBell, 1, pos)
				} else {
					e.spawnItemDropLocked(inventory.ItemBell, 1, Vec3{X: float64(pos.X) + .5, Y: float64(pos.Y) + .5, Z: float64(pos.Z) + .5}, Vec3{Y: .18}, .2)
				}
				e.mu.Unlock()
			}
		}
	}
}
