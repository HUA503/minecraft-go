package render

const maxTranslucentLayersPerPixel = 2

// translucentFragment is one accepted transparent sample at a framebuffer
// pixel. Each pixel links at most maxTranslucentLayersPerPixel fragments.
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
	fb.translucentPass = true
}

func (fb *Framebuffer) addTranslucentFragment(pixel int, depth float32, color uint32) {
	if pixel < 0 || pixel >= len(fb.Color) || pixel >= len(fb.translucentHeads) {
		return
	}
	head := fb.translucentHeads[pixel]
	if head == 0 {
		fb.translucentPixels = append(fb.translucentPixels, pixel)
		fb.translucentParts = append(fb.translucentParts, translucentFragment{depth: depth, color: color})
		fb.translucentHeads[pixel] = uint32(len(fb.translucentParts))
		return
	}

	firstIndex := head - 1
	if fb.translucentParts[firstIndex].next == 0 {
		first := &fb.translucentParts[firstIndex]
		if depth < first.depth {
			// The new sample becomes the exact nearest layer. Move the old
			// sample into the far tail before appending, then re-fetch by index
			// because append may move the backing array.
			old := *first
			fb.translucentParts = append(fb.translucentParts, translucentFragment{depth: old.depth, color: old.color})
			fb.translucentParts[firstIndex] = translucentFragment{depth: depth, color: color, next: uint32(len(fb.translucentParts))}
			return
		}
		fb.translucentParts = append(fb.translucentParts, translucentFragment{depth: depth, color: color})
		fb.translucentParts[firstIndex].next = uint32(len(fb.translucentParts))
		return
	}

	// Keep the nearest layer exactly and collapse all farther layers into one
	// depth weighted translucent tail. Storage stays bounded by twice the
	// framebuffer pixel count without dropping the opacity of deep glass/water.
	first := &fb.translucentParts[firstIndex]
	secondIndex := first.next - 1
	second := &fb.translucentParts[secondIndex]
	if depth < first.depth {
		*second = mergeTranslucentTail(*second, *first)
		*first = translucentFragment{depth: depth, color: color, next: uint32(secondIndex + 1)}
		return
	}
	incoming := translucentFragment{depth: depth, color: color}
	if depth < second.depth {
		*second = mergeTranslucentTail(*second, incoming)
	} else {
		*second = mergeTranslucentTail(incoming, *second)
	}
}

// mergeTranslucentTail alpha-composites two layers into one straight-alpha
// fragment and tracks their opacity-weighted representative depth.
func mergeTranslucentTail(back, front translucentFragment) translucentFragment {
	frontAlpha := float32((front.color>>24)&0xFF) / 255
	backAlpha := float32((back.color>>24)&0xFF) / 255
	backWeight := backAlpha * (1 - frontAlpha)
	outAlpha := frontAlpha + backWeight
	if outAlpha <= 0 {
		return translucentFragment{}
	}
	blend := func(shift uint) uint32 {
		frontChannel := float32((front.color >> shift) & 0xFF)
		backChannel := float32((back.color >> shift) & 0xFF)
		return uint32((frontChannel*frontAlpha + backChannel*backWeight) / outAlpha)
	}
	depth := (front.depth*frontAlpha + back.depth*backWeight) / outAlpha
	return translucentFragment{
		depth: depth,
		color: uint32(outAlpha*255)<<24 | blend(16)<<16 | blend(8)<<8 | blend(0),
	}
}

// ResolveTranslucentPass blends each depth-weighted far tail, then its exact
// nearest sample, over the opaque scene. Transparent samples never alter the
// opaque depth buffer.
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
		color := blendTranslucentPixel(fb.Color[pixel], second.color)
		fb.Color[pixel] = blendTranslucentPixel(color, first.color)
		fb.translucentHeads[pixel] = 0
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
