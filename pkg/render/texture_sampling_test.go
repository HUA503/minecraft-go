package render

import "testing"

func TestBlockTextureFaceSelectionAndSampling(t *testing.T) {
	const testBlockID int32 = 2_147_483_000
	previous, hadPrevious := Textures[testBlockID]
	t.Cleanup(func() {
		if hadPrevious {
			Textures[testBlockID] = previous
		} else {
			delete(Textures, testBlockID)
		}
	})

	const (
		topColor        = uint32(0xFF204060)
		bottomColor     = uint32(0xFF406020)
		sideColor       = uint32(0xFF602040)
		directionalSide = uint32(0xFF804020)
	)
	var top, bottom, side, specialSide BlockTexture
	fillTexture := func(texture *BlockTexture, color uint32) {
		for y := range texture {
			for x := range texture[y] {
				texture[y][x] = color
			}
		}
	}
	fillTexture(&top, topColor)
	fillTexture(&bottom, bottomColor)
	fillTexture(&side, sideColor)
	fillTexture(&specialSide, directionalSide)
	Textures[testBlockID] = &BlockFaceTextures{
		Top: top, Bottom: bottom, Side: side,
		SideFaces: [6]*BlockTexture{nil, nil, nil, nil, nil, &specialSide},
	}

	for _, tc := range []struct {
		faceIndex int
		want      uint32
	}{
		{faceIndex: 2, want: topColor},
		{faceIndex: 3, want: bottomColor},
		{faceIndex: 0, want: sideColor},
		{faceIndex: 5, want: directionalSide},
	} {
		face, ok := blockTextureFace(testBlockID, tc.faceIndex)
		if !ok {
			t.Fatalf("face %d did not resolve", tc.faceIndex)
		}
		if got := sampleBlockTextureFace(face, 0.5, 0.5, 0.75); got != ApplyLighting(tc.want, 0.75) {
			t.Errorf("resolved face %d sampled %#08x, want %#08x", tc.faceIndex, got, ApplyLighting(tc.want, 0.75))
		}
		if got := SampleBlockColor(testBlockID, tc.faceIndex, 0.5, 0.5, 0.75); got != ApplyLighting(tc.want, 0.75) {
			t.Errorf("public sampler face %d returned %#08x, want %#08x", tc.faceIndex, got, ApplyLighting(tc.want, 0.75))
		}
	}
}

func TestBlockTextureFaceMissingBlockFallback(t *testing.T) {
	const missingBlockID int32 = 2_147_482_999
	if _, exists := Textures[missingBlockID]; exists {
		t.Fatal("test block ID unexpectedly has a texture")
	}
	if face, ok := blockTextureFace(missingBlockID, 0); ok || face != nil {
		t.Fatalf("missing block texture resolved to face %p, ok=%v", face, ok)
	}
	if got, want := SampleBlockColor(missingBlockID, 0, 0.5, 0.5, 0.75), ApplyLighting(0xFF808080, 0.75); got != want {
		t.Fatalf("missing block fallback = %#08x, want %#08x", got, want)
	}
}

func TestBlockTextureSamplerClampsCoordinatesWithoutFloatClampPass(t *testing.T) {
	var face BlockTexture
	for y := range face {
		for x := range face[y] {
			face[y][x] = 0xFF000000 | uint32(y*16+x)
		}
	}
	for _, tc := range []struct {
		name string
		u, v float32
		want uint32
	}{
		{name: "negative coordinates", u: -2, v: -1, want: 0xFF000000},
		{name: "upper edge", u: 1, v: 1, want: 0xFF0000FF},
		{name: "large finite coordinates", u: 1e20, v: 1e20, want: 0xFF0000FF},
		{name: "interior texel", u: 0.5, v: 0.5, want: 0xFF000088},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := sampleBlockTextureFace(&face, tc.u, tc.v, 1); got != tc.want {
				t.Fatalf("sampleBlockTextureFace(%v, %v)=%#08x, want %#08x", tc.u, tc.v, got, tc.want)
			}
		})
	}
}
