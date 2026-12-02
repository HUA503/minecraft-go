package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestNaturalSolidBlockFamiliesPlaceAndHarvest(t *testing.T) {
	for _, item := range []struct {
		name string
		id   int32
	}{
		{"carved pumpkin", inventory.ItemCarvedPumpkin},
		{"mushroom stem", inventory.ItemMushroomStem},
		{"brown mushroom block", inventory.ItemBrownMushroomBlock},
		{"red mushroom block", inventory.ItemRedMushroomBlock},
		{"mangrove roots", inventory.ItemMangroveRoots},
	} {
		t.Run(item.name, func(t *testing.T) {
			engine := NewEngine()
			player := engine.AddPlayer("natural-block-test", [16]byte{}, Vec3{X: 16.5, Y: 64, Z: 16.5})
			pos := world.BlockPos{X: 0, Y: 64, Z: 0}
			if !engine.PlaceBlock(player.ID, pos, item.id) {
				t.Fatalf("failed to place natural block %d", item.id)
			}
			if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != item.id {
				t.Fatalf("placed block state = %d, want %d", got, item.id)
			}
			if got, _ := engine.BreakBlockWithTool(player.ID, pos, inventory.ItemShears); got != item.id {
				t.Fatalf("shears harvest returned item %d, want %d", got, item.id)
			}
			found := false
			for _, drop := range engine.GetItemDrops() {
				if drop.ItemID == item.id && drop.Count == 1 {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("shears harvest did not create one item drop for %d", item.id)
			}
		})
	}
}
