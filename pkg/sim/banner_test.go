package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestColoredBannersRequireSupportAndDropWhenSupportBreaks(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("banner-support", [16]byte{102}, Vec3{X: 40.5, Y: 70, Z: 40.5})
	standing := world.BlockPos{X: 6, Y: 64, Z: 6}
	standingItem := inventory.FirstColoredBannerItem + 14
	standingState := inventory.ColoredBannerBlockState(standingItem, 9, false, 0)
	if inventory.IsRedstoneWire(standingState) {
		t.Fatalf("banner state %d collides with redstone wire state range", standingState)
	}
	if engine.PlaceBlock(player.ID, standing, standingState) {
		t.Fatal("placed standing banner without support")
	}
	if !engine.SetBlockChecked(standing.X, standing.Y-1, standing.Z, inventory.ItemStone) || !engine.PlaceBlock(player.ID, standing, standingState) {
		t.Fatal("failed to place standing banner on solid support")
	}
	if got := engine.GetBlock(standing.X, standing.Y, standing.Z); got != standingState {
		t.Fatalf("standing banner state=%d, want %d", got, standingState)
	}
	engine.BreakBlock(player.ID, world.BlockPos{X: standing.X, Y: standing.Y - 1, Z: standing.Z})
	if got := engine.GetBlock(standing.X, standing.Y, standing.Z); got != 0 {
		t.Fatalf("standing banner survived support loss: state=%d", got)
	}
	if !inventoryContainsItem(player, standingItem) {
		t.Fatal("standing banner did not drop its color item")
	}

	wallSupport := world.BlockPos{X: 12, Y: 64, Z: 6}
	wallItem := inventory.FirstColoredBannerItem + 2
	wallPos := world.BlockPos{X: wallSupport.X - 1, Y: wallSupport.Y, Z: wallSupport.Z}
	wallState := inventory.ColoredBannerBlockState(wallItem, 0, true, inventory.SignFacingWest)
	if !engine.SetBlockChecked(wallSupport.X, wallSupport.Y, wallSupport.Z, inventory.ItemStone) || !engine.PlaceBlock(player.ID, wallPos, wallState) {
		t.Fatal("failed to place wall banner against solid support")
	}
	engine.BreakBlock(player.ID, wallSupport)
	if got := engine.GetBlock(wallPos.X, wallPos.Y, wallPos.Z); got != 0 {
		t.Fatalf("wall banner survived support loss: state=%d", got)
	}
	if !inventoryContainsItem(player, wallItem) {
		t.Fatal("wall banner did not drop its color item")
	}
}

func inventoryContainsItem(player *PlayerEntity, itemID int32) bool {
	for _, stack := range player.Inventory.Slots {
		if stack.ItemID == itemID && stack.Count > 0 {
			return true
		}
	}
	return false
}
