package render

import (
	"math"
	"testing"
)

func TestTerrainSkyLightFollowsDayCycleSmoothly(t *testing.T) {
	tests := []struct {
		name string
		tick int64
		want float32
	}{
		{"noon", 6000, 1},
		{"midnight", 18000, .28},
		{"sunset midpoint", 12500, .64},
		{"sunrise midpoint", 23250, .64},
		{"negative wrapped time", -6000, .28},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := TerrainSkyLightMultiplier(test.tick)
			if math.Abs(float64(got-test.want)) > 1e-6 {
				t.Fatalf("terrain sky multiplier at tick %d = %.6f, want %.6f", test.tick, got, test.want)
			}
		})
	}

	for _, edge := range []int64{11500, 13500, 22500, 24000} {
		before := TerrainSkyLightMultiplier(edge - 1)
		after := TerrainSkyLightMultiplier(edge)
		if math.Abs(float64(before-after)) > .001 {
			t.Errorf("daylight has a visible discontinuity at tick %d: %.6f -> %.6f", edge, before, after)
		}
	}
}
