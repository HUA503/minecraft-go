package render

import (
	"math"
	"testing"
	"unsafe"
)

func TestVertexStaysCompactForLargeChunkMeshes(t *testing.T) {
	if size := unsafe.Sizeof(Vertex{}); size > 28 {
		t.Fatalf("mesh vertex size = %d bytes, want at most 28 bytes", size)
	}
}

func TestLightingMultiplierQuantizationPreservesRenderPrecision(t *testing.T) {
	for _, want := range []float32{0, 0.5, 0.6, 0.65, 0.8, 0.9, 0.95, 1} {
		got := DecodeLightingMultiplier(encodeLightingMultiplier(want))
		if difference := math.Abs(float64(got - want)); difference > 0.5/float64(maxLightingMultiplier) {
			t.Errorf("lighting multiplier %.6f decoded as %.8f (error %.8f)", want, got, difference)
		}
	}
	for _, test := range []struct {
		input, want float32
	}{{-1, 0}, {2, 1}, {float32(math.NaN()), 0}, {float32(math.Inf(1)), 1}} {
		got := DecodeLightingMultiplier(encodeLightingMultiplier(test.input))
		if got != test.want {
			t.Errorf("out-of-range light %v decoded as %v, want %v", test.input, got, test.want)
		}
	}
}
