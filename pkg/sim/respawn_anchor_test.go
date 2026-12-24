package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestRespawnAnchorConsumesGlowstoneToCharge(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("respawn-anchor-test", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.RespawnAnchorBlockState(0)) {
		t.Fatal("could not place respawn anchor")
	}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemGlowstoneBlock, Count: 4}
	for charges := 1; charges <= inventory.RespawnAnchorMaxCharge; charges++ {
		state, used := engine.ChargeRespawnAnchor(player.ID, pos)
		if !used || state != inventory.RespawnAnchorBlockState(charges) {
			t.Fatalf("charge %d returned state=%d used=%t", charges, state, used)
		}
		if got := player.Inventory.GetSelectedItem().Count; got != 4-charges {
			t.Fatalf("after charge %d glowstone count=%d", charges, got)
		}
	}
	if _, used := engine.ChargeRespawnAnchor(player.ID, pos); used {
		t.Fatal("charged an already full anchor")
	}
}

func TestRespawnAnchorCreativeChargeDoesNotConsumeGlowstone(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("respawn-anchor-creative-test", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	player.GameMode = 1
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.RespawnAnchorBlockState(2)) {
		t.Fatal("could not place respawn anchor")
	}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemGlowstoneBlock, Count: 5}
	state, used := engine.ChargeRespawnAnchor(player.ID, pos)
	if !used || state != inventory.RespawnAnchorBlockState(3) {
		t.Fatalf("creative charge returned state=%d used=%t", state, used)
	}
	if got := player.Inventory.GetSelectedItem().Count; got != 5 {
		t.Fatalf("creative mode consumed glowstone: count=%d", got)
	}
}
