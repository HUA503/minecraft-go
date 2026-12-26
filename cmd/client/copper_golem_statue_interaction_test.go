package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func statueInteractionClient(state, selectedItem int32, count int, creative bool) (*Client, *sim.Engine, *sim.PlayerEntity) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("statue-interaction", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	engine.SetBlock(0, 64, 0, state)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: selectedItem, Count: count}
	return &Client{
		engine: engine, player: player, isLocal: true, isCreative: creative,
		hasTarget: true, targetedPos: world.BlockPos{X: 0, Y: 64, Z: 0},
	}, engine, player
}

func TestHoneycombWaxesCopperStatueAndConsumesOneOnlyOnSuccess(t *testing.T) {
	initial := inventory.CopperGolemStatueBlockState(inventory.FirstCopperGolemStatueItem+2, inventory.CopperGolemPoseRunning, 3, true)
	for _, tc := range []struct {
		name      string
		state     int32
		creative  bool
		wantItem  int32
		wantCount int
	}{
		{name: "survival wax", state: initial, wantItem: inventory.FirstCopperGolemStatueItem + 6, wantCount: 2},
		{name: "already waxed", state: inventory.CopperGolemStatueBlockState(inventory.FirstCopperGolemStatueItem+6, inventory.CopperGolemPoseRunning, 3, true), wantItem: inventory.FirstCopperGolemStatueItem + 6, wantCount: 3},
		{name: "creative wax", state: initial, creative: true, wantItem: inventory.FirstCopperGolemStatueItem + 6, wantCount: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, engine, player := statueInteractionClient(tc.state, inventory.ItemHoneycomb, 3, tc.creative)
			client.UpdateRightClick(true, 0.05)
			if got := client.advancements["minecraft:husbandry/wax_on"]; got != (tc.name != "already waxed") {
				t.Fatalf("wax_on unlocked=%t, want %t", got, tc.name != "already waxed")
			}
			gotState := engine.GetBlock(0, 64, 0)
			item, pose, facing, wet, ok := inventory.CopperGolemStatueStateProperties(gotState)
			if !ok || item != tc.wantItem || pose != inventory.CopperGolemPoseRunning || facing != 3 || !wet {
				t.Fatalf("statue after honeycomb=(%d,%d,%d,%t,%t), want item=%d pose=running facing=3 waterlogged", item, pose, facing, wet, ok, tc.wantItem)
			}
			if got := player.Inventory.Slots[0].Count; got != tc.wantCount {
				t.Fatalf("honeycomb count=%d, want %d", got, tc.wantCount)
			}
		})
	}
}

func TestAxeUnwaxesOrStripsCopperStatueAndConsumesWearOnlyOnChange(t *testing.T) {
	for _, tc := range []struct {
		name      string
		startItem int32
		wantItem  int32
		wantWear  int
	}{
		{name: "unwax", startItem: inventory.FirstCopperGolemStatueItem + 7, wantItem: inventory.FirstCopperGolemStatueItem + 3, wantWear: 1},
		{name: "strip one oxidation stage", startItem: inventory.FirstCopperGolemStatueItem + 3, wantItem: inventory.FirstCopperGolemStatueItem + 2, wantWear: 1},
		{name: "unoxidized axe does not revive", startItem: inventory.FirstCopperGolemStatueItem, wantItem: inventory.FirstCopperGolemStatueItem},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := inventory.CopperGolemStatueBlockState(tc.startItem, inventory.CopperGolemPoseSitting, 2, true)
			client, engine, player := statueInteractionClient(state, inventory.ItemWoodenAxe, 1, false)
			client.UpdateRightClick(true, 0.05)
			if got := client.advancements["minecraft:husbandry/wax_off"]; got != (tc.name == "unwax") {
				t.Fatalf("wax_off unlocked=%t, want %t", got, tc.name == "unwax")
			}
			gotState := engine.GetBlock(0, 64, 0)
			item, pose, facing, wet, ok := inventory.CopperGolemStatueStateProperties(gotState)
			if !ok || item != tc.wantItem || pose != inventory.CopperGolemPoseSitting || facing != 2 || !wet {
				t.Fatalf("statue after axe=(%d,%d,%d,%t,%t), want item=%d pose=sitting facing=2 waterlogged", item, pose, facing, wet, ok, tc.wantItem)
			}
			if got := player.Inventory.Slots[0].Damage; got != tc.wantWear {
				t.Fatalf("axe wear=%d, want %d", got, tc.wantWear)
			}
		})
	}
}

func TestCreativeCopperStatueToolUseDoesNotConsumeDurability(t *testing.T) {
	state := inventory.CopperGolemStatueBlockState(inventory.FirstCopperGolemStatueItem+3, inventory.CopperGolemPoseStar, 1, false)
	client, engine, player := statueInteractionClient(state, inventory.ItemWoodenAxe, 1, true)
	client.UpdateRightClick(true, 0.05)
	if got := engine.GetBlock(0, 64, 0); got != inventory.CopperGolemStatueBlockState(inventory.FirstCopperGolemStatueItem+2, inventory.CopperGolemPoseStar, 1, false) {
		t.Fatalf("creative axe left block state %d", got)
	}
	if got := player.Inventory.Slots[0].Damage; got != 0 {
		t.Fatalf("creative axe wear=%d, want 0", got)
	}
}
