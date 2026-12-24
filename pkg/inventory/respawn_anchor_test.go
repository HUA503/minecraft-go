package inventory

import (
	"strconv"
	"testing"
)

func TestRespawnAnchorStatesAndJavaNBT(t *testing.T) {
	for charges := 0; charges <= RespawnAnchorMaxCharge; charges++ {
		state := RespawnAnchorBlockState(charges)
		gotCharges, ok := RespawnAnchorStateProperties(state)
		if !ok || gotCharges != charges {
			t.Fatalf("charge state %d decoded as (%d,%t)", charges, gotCharges, ok)
		}
		name, props, ok := BlockStateNBT(state)
		if !ok || name != "minecraft:respawn_anchor" || props["charges"] != strconv.Itoa(charges) {
			t.Fatalf("state %d NBT = %q %#v %t", state, name, props, ok)
		}
		if decoded, ok := BlockStateFromNBT(name, props); !ok || decoded != state {
			t.Fatalf("NBT round trip = (%d,%t), want %d", decoded, ok, state)
		}
	}
	if RespawnAnchorBlockState(-1) != 0 || RespawnAnchorBlockState(RespawnAnchorMaxCharge+1) != 0 {
		t.Fatal("invalid respawn-anchor charge should produce no state")
	}
	if _, ok := BlockStateFromNBT("minecraft:respawn_anchor", map[string]string{"charges": "5"}); ok {
		t.Fatal("accepted a respawn anchor above four charges")
	}
	if _, ok := BlockStateFromNBT("minecraft:respawn_anchor", map[string]string{"charges": "2", "waterlogged": "false"}); ok {
		t.Fatal("accepted an unsupported respawn-anchor property")
	}
}

func TestRespawnAnchorCreativeDefinition(t *testing.T) {
	definition, ok := ExtendedBlockByName("minecraft:respawn_anchor")
	if !ok || definition.RuntimeID != ItemRespawnAnchor || definition.Category != CreativeFunctional || definition.DropRuntimeID != ItemRespawnAnchor {
		t.Fatalf("respawn anchor definition = %+v, valid=%t", definition, ok)
	}
	if !IsPlaceableBlock(ItemRespawnAnchor) || BlockItemForState(RespawnAnchorBlockState(3)) != ItemRespawnAnchor {
		t.Fatal("respawn anchor item/state is not recognized as placeable")
	}
	found := false
	for _, item := range CreativeCatalog(CreativeFunctional) {
		if item.ID == ItemRespawnAnchor && item.Name == "重生锚" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("respawn anchor is missing from Functional creative inventory")
	}
}
