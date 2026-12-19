package sim

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// pollinateCropNearBee gives one nearby crop a growth stage when a pollen-
// carrying bee passes over it. Bee AI calls this periodically; the world lock
// keeps crop state and the random tick source safe across parallel mob ticks.
func (e *Engine) pollinateCropNearBee(position Vec3) bool {
	if e == nil || !finiteVec3(position) {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.nextRandomTickValueLocked()%3 != 0 {
		return false
	}

	baseX, baseY, baseZ := int32(math.Floor(position.X)), int32(math.Floor(position.Y)), int32(math.Floor(position.Z))
	candidates := make([]world.BlockPos, 0, 16)
	for y := baseY - 2; y <= baseY; y++ {
		for z := baseZ - 2; z <= baseZ+2; z++ {
			for x := baseX - 2; x <= baseX+2; x++ {
				state := e.getBlockLocked(x, y, z)
				kind, age, crop := inventory.CropStateProperties(state)
				if !crop || age >= inventory.CropMaxAge(kind) {
					continue
				}
				_, farmland := inventory.FarmlandMoisture(e.getBlockLocked(x, y-1, z))
				if farmland {
					candidates = append(candidates, world.BlockPos{X: x, Y: y, Z: z})
				}
			}
		}
	}
	if len(candidates) == 0 {
		return false
	}
	chosen := candidates[e.nextRandomTickValueLocked()%uint64(len(candidates))]
	state := e.getBlockLocked(chosen.X, chosen.Y, chosen.Z)
	kind, age, ok := inventory.CropStateProperties(state)
	if !ok || age >= inventory.CropMaxAge(kind) {
		return false
	}
	e.setCropAgeLocked(chosen, kind, age+1)
	return true
}
