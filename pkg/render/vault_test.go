package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestVaultTextureMappingCoversEveryJavaState(t *testing.T) {
	worldFaces := [...]inventory.VaultFacing{
		inventory.VaultFacingEast, inventory.VaultFacingWest, 255,
		255, inventory.VaultFacingSouth, inventory.VaultFacingNorth,
	}
	for facing := inventory.VaultFacingNorth; facing <= inventory.VaultFacingWest; facing++ {
		for _, ominous := range []bool{false, true} {
			for state := inventory.VaultStateInactive; state <= inventory.VaultStateEjecting; state++ {
				blockState := inventory.VaultBlockState(facing, ominous, state)
				textures, ok := Textures[renderTextureID(blockState)]
				if !ok || textures == nil {
					t.Fatalf("vault state facing=%d ominous=%t state=%d has no texture entry", facing, ominous, state)
				}
				for face, worldFacing := range worldFaces {
					if worldFacing == 255 {
						continue
					}
					if textures.SideFaces[face] == nil {
						t.Errorf("state %d has no horizontal face override %d", blockState, face)
					}
					if (worldFacing == facing) != (textures.SideFaces[face] != nil && *textures.SideFaces[face] == expectedVaultFront(t, ominous, state)) {
						t.Errorf("state %d front texture is mapped to wrong horizontal face %d", blockState, face)
					}
				}
				expectedTop := expectedVaultTop(t, ominous, state)
				if textures.Top != expectedTop {
					t.Errorf("state %d top texture does not match state/ominous variant", blockState)
				}
				if textures.Bottom != expectedVaultTexture(t, "vault_bottom", ominous) {
					t.Errorf("state %d bottom texture does not match ominous variant", blockState)
				}
			}
		}
	}
	if Textures[inventory.ItemVault] == nil {
		t.Fatal("vault item has no inventory texture mapping")
	}
}

func expectedVaultFront(t *testing.T, ominous bool, state inventory.VaultState) BlockTexture {
	t.Helper()
	name := "vault_front_off"
	if state == inventory.VaultStateActive || state == inventory.VaultStateUnlocking {
		name = "vault_front_on"
	} else if state == inventory.VaultStateEjecting {
		name = "vault_front_ejecting"
	}
	return expectedVaultTexture(t, name, ominous)
}

func expectedVaultTop(t *testing.T, ominous bool, state inventory.VaultState) BlockTexture {
	t.Helper()
	name := "vault_top"
	if state == inventory.VaultStateEjecting {
		name = "vault_top_ejecting"
	}
	return expectedVaultTexture(t, name, ominous)
}

func expectedVaultTexture(t *testing.T, name string, ominous bool) BlockTexture {
	t.Helper()
	if ominous {
		name += "_ominous"
	}
	texture, ok := GetOfficialTexture("block", name)
	if !ok {
		t.Fatalf("official vault texture %q is missing", name)
	}
	return BlockTexture(texture)
}
