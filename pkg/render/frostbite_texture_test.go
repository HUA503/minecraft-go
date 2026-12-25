package render

import "testing"

func TestCompositeTextureLayerPreservesBaseAndAppliesOverlay(t *testing.T) {
	base, baseOK := GetOfficialImage("entity/zombie/frostbite.png")
	layer, layerOK := GetOfficialImage("entity/zombie/frostbite_outer_layer.png")
	if !baseOK || !layerOK {
		t.Fatal("frostbite base or outer-layer texture is missing")
	}
	composite := CompositeTextureLayer(base, layer)
	if composite == nil || composite.Width != base.Width || composite.Height != base.Height {
		t.Fatalf("composite = %+v, want dimensions %dx%d", composite, base.Width, base.Height)
	}
	changed := false
	for index, layerPixel := range layer.Pixels {
		if layerPixel>>24 == 0 && composite.Pixels[index] != base.Pixels[index] {
			t.Fatalf("transparent layer pixel %d changed its base pixel", index)
		}
		if layerPixel>>24 != 0 && composite.Pixels[index] != base.Pixels[index] {
			changed = true
		}
	}
	if !changed {
		t.Fatal("outer-layer texture did not change any base pixels")
	}
}

func TestCompositeTextureLayerRejectsMismatchedDimensions(t *testing.T) {
	base := &RawImage{Width: 1, Height: 1, Pixels: []uint32{0xff000000}}
	layer := &RawImage{Width: 2, Height: 1, Pixels: []uint32{0xffffffff, 0xffffffff}}
	if got := CompositeTextureLayer(base, layer); got != nil {
		t.Fatalf("mismatched texture layers produced an image: %+v", got)
	}
}
