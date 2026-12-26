package render

// translucentFragment is one accepted transparent sample at a framebuffer
// pixel. A linked list lets every pixel keep all visible layers without a
// fixed layer limit.
type translucentFragment struct {
	depth float32
	color uint32
	next  uint32
}

// BeginTranslucentPass starts collecting transparent samples. Resolve them
// after all transparent geometry has been rasterized so intersecting surfaces
// are composited in the correct order at every pixel.
func (fb *Framebuffer) BeginTranslucentPass() {
	if !framebufferHasPixels(fb) {
		return
	}
	if len(fb.translucentHeads) != len(fb.Color) {
		fb.translucentHeads = make([]uint32, len(fb.Color))
		fb.translucentPixels = fb.translucentPixels[:0]
	} else {
		for _, pixel := range fb.translucentPixels {
			fb.translucentHeads[pixel] = 0
		}
		fb.translucentPixels = fb.translucentPixels[:0]
	}
	fb.translucentParts = fb.translucentParts[:0]
	fb.translucentOrder = fb.translucentOrder[:0]
	fb.translucentPass = true
}

func (fb *Framebuffer) addTranslucentFragment(pixel int, depth float32, color uint32) {
	if pixel < 0 || pixel >= len(fb.Color) || pixel >= len(fb.translucentHeads) {
		return
	}
	head := fb.translucentHeads[pixel]
	if head == 0 {
		fb.translucentPixels = append(fb.translucentPixels, pixel)
	}
	fb.translucentParts = append(fb.translucentParts, translucentFragment{
		depth: depth,
		color: color,
		next:  head,
	})
	fb.translucentHeads[pixel] = uint32(len(fb.translucentParts))
}

// ResolveTranslucentPass sorts fragments independently at each pixel, far to
// near, then blends them over the opaque scene. Transparent samples never
// alter the opaque depth buffer.
func (fb *Framebuffer) ResolveTranslucentPass() {
	if fb == nil || !fb.translucentPass {
		return
	}
	fb.translucentPass = false
	for _, pixel := range fb.translucentPixels {
		head := fb.translucentHeads[pixel]
		firstIndex := head - 1
		first := fb.translucentParts[firstIndex]
		if first.next == 0 {
			fb.Color[pixel] = blendTranslucentPixel(fb.Color[pixel], first.color)
			fb.translucentHeads[pixel] = 0
			continue
		}
		secondIndex := first.next - 1
		second := fb.translucentParts[secondIndex]
		if second.next == 0 {
			far, near := first, second
			if second.depth > first.depth {
				far, near = second, first
			}
			color := blendTranslucentPixel(fb.Color[pixel], far.color)
			fb.Color[pixel] = blendTranslucentPixel(color, near.color)
			fb.translucentHeads[pixel] = 0
			continue
		}
		order := fb.translucentOrder[:0]
		for head != 0 {
			order = append(order, head-1)
			head = fb.translucentParts[head-1].next
		}
		// Insertion sort avoids per-pixel allocations and is efficient for the
		// small number of transparent layers typical of a voxel view.
		for index := 1; index < len(order); index++ {
			current := order[index]
			position := index
			for position > 0 && fb.translucentParts[order[position-1]].depth < fb.translucentParts[current].depth {
				order[position] = order[position-1]
				position--
			}
			order[position] = current
		}
		color := fb.Color[pixel]
		for _, index := range order {
			color = blendTranslucentPixel(color, fb.translucentParts[index].color)
		}
		fb.Color[pixel] = color
		fb.translucentHeads[pixel] = 0
		fb.translucentOrder = order[:0]
	}
	fb.translucentPixels = fb.translucentPixels[:0]
	fb.translucentParts = fb.translucentParts[:0]
}

func blendTranslucentPixel(background, foreground uint32) uint32 {
	alpha := (foreground >> 24) & 0xFF
	if alpha == 0 {
		return background
	}
	if alpha == 255 {
		return foreground
	}
	alphaNorm := float32(alpha) / 255.0
	red := uint32(float32((foreground>>16)&0xFF)*alphaNorm + float32((background>>16)&0xFF)*(1-alphaNorm))
	green := uint32(float32((foreground>>8)&0xFF)*alphaNorm + float32((background>>8)&0xFF)*(1-alphaNorm))
	blue := uint32(float32(foreground&0xFF)*alphaNorm + float32(background&0xFF)*(1-alphaNorm))
	return 0xFF000000 | (red << 16) | (green << 8) | blue
}
