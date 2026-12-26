package render

const maxTranslucentLayersPerPixel = 4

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

	// Gather this pixel's bounded chain into stack storage. Keeping four
	// samples per pixel resolves three nearest surfaces exactly and reserves
	// one representative for the deeper tail.
	var indices [maxTranslucentLayersPerPixel]uint32
	var samples [maxTranslucentLayersPerPixel]translucentFragment
	count := 0
	for link := head; link != 0 && count < maxTranslucentLayersPerPixel; link = fb.translucentParts[link-1].next {
		indices[count] = link
		samples[count] = fb.translucentParts[link-1]
		count++
	}
	incoming := translucentFragment{depth: depth, color: color}
	if count < maxTranslucentLayersPerPixel {
		insertAt := count
		for insertAt > 0 && depth < samples[insertAt-1].depth {
			samples[insertAt] = samples[insertAt-1]
			indices[insertAt] = indices[insertAt-1]
			insertAt--
		}
		newIndex := uint32(len(fb.translucentParts) + 1)
		fb.translucentParts = append(fb.translucentParts, incoming)
		indices[insertAt] = newIndex
		for i := 0; i <= count; i++ {
			entry := incoming
			if i != insertAt {
				entry = samples[i]
			}
			if i < count {
				entry.next = indices[i+1]
			}
			fb.translucentParts[indices[i]-1] = entry
		}
		fb.translucentHeads[pixel] = indices[0]
		return
	}

	// Once full, retain the nearest three samples exactly and composite all
	// deeper samples into one alpha-preserving tail. A newly nearer sample
	// displaces the old third sample into that tail.
	if depth < samples[maxTranslucentLayersPerPixel-2].depth {
		tailBack, tailFront := samples[count-2], samples[count-1]
		if tailFront.depth < tailBack.depth {
			tailBack, tailFront = tailFront, tailBack
		}
		tail := mergeTranslucentTail(tailBack, tailFront)
		var exact [maxTranslucentLayersPerPixel - 1]translucentFragment
		exactCount := maxTranslucentLayersPerPixel - 2
		copy(exact[:exactCount], samples[:exactCount])
		insertAt := exactCount
		for insertAt > 0 && depth < exact[insertAt-1].depth {
			insertAt--
		}
		for i := exactCount; i > insertAt; i-- {
			exact[i] = exact[i-1]
		}
		exact[insertAt] = incoming
		for i := 0; i < count-1; i++ {
			samples[i] = exact[i]
		}
		samples[count-1] = tail
	} else {
		tail := samples[count-1]
		if depth < tail.depth {
			tail = mergeTranslucentTail(tail, incoming)
		} else {
			tail = mergeTranslucentTail(incoming, tail)
		}
		samples[count-1] = tail
	}
	for i := 0; i < count; i++ {
		entry := samples[i]
		if i+1 < count {
			entry.next = indices[i+1]
		} else {
			entry.next = 0
		}
		fb.translucentParts[indices[i]-1] = entry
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

// ResolveTranslucentPass blends fragments back-to-front over the opaque scene.
// Transparent samples never alter the opaque depth buffer.
func (fb *Framebuffer) ResolveTranslucentPass() {
	if fb == nil || !fb.translucentPass {
		return
	}
	fb.translucentPass = false
	for _, pixel := range fb.translucentPixels {
		head := fb.translucentHeads[pixel]
		firstIndex := head - 1
		first := fb.translucentParts[firstIndex]
		chain := [maxTranslucentLayersPerPixel]translucentFragment{}
		count := 0
		for fragment := first; ; {
			if count >= len(chain) {
				break
			}
			chain[count] = fragment
			count++
			if fragment.next == 0 {
				break
			}
			fragment = fb.translucentParts[fragment.next-1]
		}
		for i := count - 1; i >= 0; i-- {
			fb.Color[pixel] = blendTranslucentPixel(fb.Color[pixel], chain[i].color)
		}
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
