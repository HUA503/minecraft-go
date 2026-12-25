package inventory

import (
	"fmt"
	"math"
	"testing"
)

func TestVaultCreativeItemAndStatePalette(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemVault)
	if !ok || definition.Name != "minecraft:vault" || definition.Category != CreativeFunctional || !definition.DropsNothing {
		t.Fatalf("vault definition = %+v, exists=%t", definition, ok)
	}
	if ItemVault != 19712 {
		t.Fatalf("local vault item ID = %d, want next extended block ID 19712", ItemVault)
	}
	if !IsPlaceableBlock(ItemVault) {
		t.Fatal("vault item is not placeable")
	}
	found := false
	for _, item := range CreativeCatalogView(CreativeFunctional) {
		found = found || item.ID == ItemVault
	}
	if !found {
		t.Fatal("vault is missing from Functional creative catalog")
	}

	seen := make(map[int32]bool, 32)
	for facing := VaultFacingNorth; facing <= VaultFacingWest; facing++ {
		for _, ominous := range []bool{false, true} {
			for state := VaultStateInactive; state <= VaultStateEjecting; state++ {
				runtimeID := VaultBlockState(facing, ominous, state)
				if seen[runtimeID] {
					t.Fatalf("duplicate vault state runtime ID %d", runtimeID)
				}
				seen[runtimeID] = true
				gotFacing, gotOminous, gotState, valid := VaultStateProperties(runtimeID)
				if !valid || gotFacing != facing || gotOminous != ominous || gotState != state {
					t.Fatalf("state %d decodes to (%d,%t,%d,%t)", runtimeID, gotFacing, gotOminous, gotState, valid)
				}
				if got := BlockItemForState(runtimeID); got != ItemVault {
					t.Errorf("BlockItemForState(%d) = %d, want vault item %d", runtimeID, got, ItemVault)
				}
				name, properties, valid := BlockStateNBT(runtimeID)
				if !valid || name != "minecraft:vault" || len(properties) != 3 {
					t.Fatalf("NBT state %d = (%q,%v,%t)", runtimeID, name, properties, valid)
				}
				restored, valid := BlockStateFromNBT(name, properties)
				if !valid || restored != runtimeID {
					t.Errorf("NBT round trip %d => %v => %d (%t)", runtimeID, properties, restored, valid)
				}
			}
		}
	}
	if len(seen) != 32 {
		t.Fatalf("registered %d vault states, want 32", len(seen))
	}
	if name, props, valid := BlockStateNBT(ItemVault); !valid || name != "minecraft:vault" || props["facing"] != "north" || props["vault_state"] != "inactive" {
		t.Errorf("item default palette = (%q,%v,%t)", name, props, valid)
	}
}

func TestVaultNBTRejectsUnsupportedProperties(t *testing.T) {
	base := map[string]string{"facing": "north", "ominous": "false", "vault_state": "inactive"}
	for name, value := range map[string]string{"extra": "x", "ominous": "yes", "facing": "up", "vault_state": "ejected"} {
		props := make(map[string]string, len(base)+1)
		for key, current := range base {
			props[key] = current
		}
		props[name] = value
		if _, ok := BlockStateFromNBT("minecraft:vault", props); ok {
			t.Errorf("accepted invalid properties %v", props)
		}
	}
	if _, ok := BlockStateFromNBT("minecraft:vault", map[string]string{"facing": "north"}); ok {
		t.Error("accepted incomplete vault state")
	}
}

func TestVaultPlacementUsesPlayerHorizontalFacing(t *testing.T) {
	for _, test := range []struct {
		yaw    float64
		facing VaultFacing
	}{{0, VaultFacingNorth}, {90, VaultFacingEast}, {180, VaultFacingSouth}, {270, VaultFacingWest}} {
		state := VaultPlacementState(test.yaw, true)
		facing, ominous, vaultState, ok := VaultStateProperties(state)
		if !ok || facing != test.facing || !ominous || vaultState != VaultStateInactive {
			t.Errorf("yaw %.0f => %s ominous=%t state=%s valid=%t; want facing %s", test.yaw,
				fmt.Sprint(facing), ominous, fmt.Sprint(vaultState), ok, fmt.Sprint(test.facing))
		}
	}
	if VaultPlacementState(math.NaN(), false) != 0 {
		t.Error("NaN yaw produced a vault state")
	}
}
