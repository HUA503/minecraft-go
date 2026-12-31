package render

import "testing"

func TestDrawRawImageRejectsInvalidFramebuffers(t *testing.T) {
	image := &RawImage{Width: 1, Height: 1, Pixels: []uint32{0xffffffff}}

	var nilFramebuffer *Framebuffer
	nilFramebuffer.DrawRawImage(0, 0, image)
	nilFramebuffer.DrawRawImageScaled(0, 0, 1, image)

	invalid := []*Framebuffer{
		{Width: 1, Height: 1, Color: nil, Depth: []float32{1}},
		{Width: 2, Height: 2, Color: make([]uint32, 3), Depth: make([]float32, 4)},
		{Width: 2, Height: 2, Color: make([]uint32, 4), Depth: make([]float32, 3)},
		{Width: int(^uint(0) >> 1), Height: 2},
	}
	for _, fb := range invalid {
		fb.DrawRawImage(0, 0, image)
		fb.DrawRawImageScaled(0, 0, 1, image)
	}
}

func TestDrawRawImageStillBlendsIntoValidFramebuffer(t *testing.T) {
	fb := NewFramebuffer(1, 1)
	fb.Color[0] = 0xff0000ff
	fb.DrawRawImage(0, 0, &RawImage{Width: 1, Height: 1, Pixels: []uint32{0x80ff0000}})
	if got := fb.Color[0]; got != 0xff80007f {
		t.Fatalf("blended pixel = %#08x, want %#08x", got, uint32(0xff80007f))
	}
}
