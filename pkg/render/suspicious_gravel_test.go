package render

import "testing"

func TestSuspiciousGravelUsesBundledVanillaTextures(t *testing.T) {
	for _, name := range []string{"suspicious_gravel_0", "gravel"} {
		if _, ok := GetOfficialTexture("block", name); !ok {
			t.Errorf("missing bundled vanilla suspicious-gravel texture %q", name)
		}
	}
}
