package render

import "testing"

func TestBlendParticlePixelPreservesDepthAndHonorsOcclusion(t *testing.T) {
	fb := NewFramebuffer(3, 3)
	fb.Clear(0xFF0000FF)
	fb.Depth[4] = 10
	fb.blendParticlePixel(1, 1, 5, 0x8000FF00)
	if got, want := fb.Color[4], uint32(0xFF00807F); got != want {
		t.Fatalf("blended center pixel=%08X, want %08X", got, want)
	}
	if got := fb.Depth[4]; got != 10 {
		t.Fatalf("translucent particle changed depth to %v, want 10", got)
	}

	fb.Color[5] = 0xFF112233
	fb.Depth[5] = 4
	fb.blendParticlePixel(2, 1, 5, 0x80FFFFFF)
	if got := fb.Color[5]; got != 0xFF112233 {
		t.Fatalf("particle behind nearer geometry changed pixel to %08X", got)
	}
	fb.blendParticlePixel(-1, 1, 1, 0xFFFFFFFF) // out-of-bounds input is ignored
}
