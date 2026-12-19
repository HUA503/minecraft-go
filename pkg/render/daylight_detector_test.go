package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestDaylightDetectorUsesVanillaTexturesForBothModes(t *testing.T) {
	for _, texture := range []string{"daylight_detector_top", "daylight_detector_inverted_top", "daylight_detector_side"} {
		if _, ok := GetOfficialTexture("block", texture); !ok {
			t.Fatalf("missing bundled daylight detector texture %q", texture)
		}
	}
	for inverted := false; ; inverted = true {
		for power := 0; power <= 15; power++ {
			state := inventory.DaylightDetectorBlockState(power, inverted)
			faces, ok := Textures[inventory.BlockTextureForState(state)]
			if !ok || faces == nil {
				t.Fatalf("missing rendered texture for detector power=%d inverted=%t", power, inverted)
			}
			wantName := "daylight_detector_top"
			if inverted {
				wantName = "daylight_detector_inverted_top"
			}
			want, _ := GetOfficialTexture("block", wantName)
			if faces.Top != BlockTexture(want) {
				t.Errorf("detector power=%d inverted=%t top texture does not match %s", power, inverted, wantName)
			}
		}
		if inverted {
			break
		}
	}
}
