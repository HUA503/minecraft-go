package render

import "github.com/HUA503/minecraft-go/pkg/world"

// TerrainSkyLightMultiplier returns a smooth daylight contribution for the
// software terrain renderer. It follows the same sunset, night, and sunrise
// intervals as the sky renderer, while retaining a small ambient floor so
// unlit terrain remains visible in this renderer's current no-lightmap path.
func TerrainSkyLightMultiplier(worldTime int64) float32 {
	timeOfDay := worldTime % world.TicksPerDay
	if timeOfDay < 0 {
		timeOfDay += world.TicksPerDay
	}

	var skyLight float64
	switch {
	case timeOfDay < 11500:
		skyLight = 15
	case timeOfDay < 13500:
		skyLight = 15 - 11*float64(timeOfDay-11500)/2000
	case timeOfDay < 22500:
		skyLight = 4
	default:
		skyLight = 4 + 11*float64(timeOfDay-22500)/1500
	}

	const minimumAmbient = 0.28
	return float32(minimumAmbient + (1-minimumAmbient)*(skyLight-4)/11)
}
