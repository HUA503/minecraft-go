package render

import "testing"

func TestStatusEffectOverlaysChangeOnlyExpectedFramebuffer(t *testing.T) {
	vision := NewFramebuffer(9, 9)
	for i := range vision.Color {
		vision.Color[i] = 0xFF101010
	}
	vision.DrawNightVisionOverlay()
	if vision.Color[40] == 0xFF101010 || vision.Color[40]&0xFFFFFF < 0xD2D2D2 {
		t.Fatalf("night vision did not brighten a dark center pixel: %#08x", vision.Color[40])
	}

	blindness := NewFramebuffer(41, 41)
	for i := range blindness.Color {
		blindness.Color[i] = 0xFFFFFFFF
	}
	blindness.DrawBlindnessOverlay()
	center := blindness.Color[20*blindness.Width+20] & 0xFFFFFF
	edge := blindness.Color[20*blindness.Width] & 0xFFFFFF
	if center <= edge || center == 0 || edge == 0xFFFFFF {
		t.Fatalf("blindness vignette center/edge = %#06x/%#06x", center, edge)
	}

	nausea := NewFramebuffer(32, 32)
	for y := 0; y < nausea.Height; y++ {
		for x := 0; x < nausea.Width; x++ {
			if (x+y)%2 == 0 {
				nausea.Color[y*nausea.Width+x] = 0xFFFFFFFF
			} else {
				nausea.Color[y*nausea.Width+x] = 0xFF000000
			}
		}
	}
	before := append([]uint32(nil), nausea.Color...)
	nausea.DrawNauseaOverlay(1.2)
	changed := false
	for i, pixel := range nausea.Color {
		if pixel != before[i] {
			changed = true
			break
		}
	}
	if !changed {
		t.Fatal("nausea distortion did not move any framebuffer pixels")
	}
	scratch := &nausea.effectScratch[0]
	nausea.DrawNauseaOverlay(2.4)
	if &nausea.effectScratch[0] != scratch {
		t.Fatal("nausea overlay allocated a new full-frame scratch buffer on the next frame")
	}
}
