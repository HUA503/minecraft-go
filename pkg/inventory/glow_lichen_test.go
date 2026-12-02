package inventory

import "testing"

func TestGlowLichenCreativeFacesAndNBT(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemGlowLichen)
	if !ok || definition.Name != "minecraft:glow_lichen" || definition.TextureItem != "glow_lichen" || definition.Category != CreativeNatural {
		t.Fatalf("glow lichen definition=%+v, present=%v", definition, ok)
	}
	for _, category := range []CreativeCategory{CreativeNatural, CreativeFunctional} {
		matches := SearchCreativeCatalog(category, "minecraft:glow_lichen")
		if len(matches) != 1 || matches[0].ID != ItemGlowLichen {
			t.Errorf("glow lichen catalog category %d=%+v", category, matches)
		}
	}
	for faces := uint8(1); faces <= 0x3f; faces++ {
		for _, wet := range []bool{false, true} {
			state := GlowLichenBlockState(faces, wet)
			gotFaces, gotWet, valid := GlowLichenStateProperties(state)
			boxes, shapeValid := GlowLichenModelBoxes(state)
			if !valid || gotFaces != faces || gotWet != wet || !shapeValid || len(boxes) != bitCount(faces) || BlockItemForState(state) != ItemGlowLichen {
				t.Errorf("faces=%06b wet=%v state=(%d,%v,%v), boxes=%d", faces, wet, gotFaces, gotWet, valid, len(boxes))
			}
			name, properties, encoded := BlockStateNBT(state)
			if !encoded || name != "minecraft:glow_lichen" {
				t.Errorf("faces=%06b NBT identity=(%q,%v)", faces, name, encoded)
				continue
			}
			decoded, decodedOK := BlockStateFromNBT(name, properties)
			if !decodedOK || decoded != state {
				t.Errorf("faces=%06b NBT round trip=(%d,%v), properties=%v", faces, decoded, decodedOK, properties)
			}
		}
	}
	if GlowLichenBlockState(0, false) != 0 || GlowLichenBlockState(0x80, false) != 0 {
		t.Fatal("invalid glow-lichen face mask produced a runtime state")
	}
}

func bitCount(value uint8) int {
	count := 0
	for value != 0 {
		count += int(value & 1)
		value >>= 1
	}
	return count
}

func TestGlowLichenPlacementFaceMapsFromStruckFace(t *testing.T) {
	tests := []struct {
		face [3]int32
		want uint8
	}{
		{[3]int32{0, 1, 0}, LichenFaceUp}, {[3]int32{0, -1, 0}, LichenFaceDown},
		{[3]int32{0, 0, 1}, LichenFaceNorth}, {[3]int32{0, 0, -1}, LichenFaceSouth},
		{[3]int32{1, 0, 0}, LichenFaceWest}, {[3]int32{-1, 0, 0}, LichenFaceEast},
	}
	for _, test := range tests {
		got, ok := GlowLichenPlacementFace(test.face[0], test.face[1], test.face[2])
		if !ok || got != test.want {
			t.Errorf("struck face %v maps to (%06b,%v), want %06b", test.face, got, ok, test.want)
		}
	}
}
