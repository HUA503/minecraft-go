package render

import (
	"fmt"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestRespawnAnchorChargeTextures(t *testing.T) {
	for charges := 0; charges <= inventory.RespawnAnchorMaxCharge; charges++ {
		state := inventory.RespawnAnchorBlockState(charges)
		textureID := renderTextureID(state)
		if textureID != state {
			t.Fatalf("charge %d maps to texture id %d, want state-specific id %d", charges, textureID, state)
		}
		faceTextures, ok := Textures[textureID]
		if !ok || faceTextures == nil {
			t.Fatalf("missing textures for anchor charge %d", charges)
		}
		topName := "respawn_anchor_top_off"
		if charges > 0 {
			topName = "respawn_anchor_top"
		}
		for face, name := range map[int]string{2: topName, 3: "respawn_anchor_bottom", 0: fmt.Sprintf("respawn_anchor_side%d", charges)} {
			got, found := blockTextureFace(state, face)
			want, wantFound := GetOfficialTexture("block", name)
			if !found || !wantFound || got == nil || *got != BlockTexture(want) {
				t.Errorf("charge=%d face=%d texture mismatch for %s", charges, face, name)
			}
		}
	}
}
