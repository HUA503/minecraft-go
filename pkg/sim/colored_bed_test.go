package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestColoredBedPlacementConsumesOneAndBreakingEitherHalfDropsOne(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("colored-bed-test", [16]byte{}, Vec3{X: 0, Y: 70, Z: 0})
	itemID := inventory.FirstColoredBedItem + 14
	foot := world.BlockPos{X: 10, Y: 64, Z: 10}
	footState, _ := inventory.BedPlacementState(itemID, 90)
	dx, dz, headState, _ := inventory.BedOtherHalf(footState)
	head := world.BlockPos{X: foot.X + dx, Y: foot.Y, Z: foot.Z + dz}
	engine.SetBlock(foot.X, foot.Y-1, foot.Z, inventory.ItemStone)
	engine.SetBlock(head.X, head.Y-1, head.Z, inventory.ItemStone)
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: itemID, Count: 2}
	if !engine.PlaceBlock(player.ID, foot, footState) {
		t.Fatal("could not place two-part colored bed")
	}
	if engine.GetBlock(foot.X, foot.Y, foot.Z) != footState || engine.GetBlock(head.X, head.Y, head.Z) != headState {
		t.Fatalf("placed bed states = %d/%d, want %d/%d", engine.GetBlock(foot.X, foot.Y, foot.Z), engine.GetBlock(head.X, head.Y, head.Z), footState, headState)
	}
	if held := player.Inventory.GetSelectedItem(); held.ItemID != itemID || held.Count != 1 {
		t.Fatalf("held bed after placement = %+v, want one item %d", held, itemID)
	}
	if drop, ok := engine.BreakBlockWithTool(player.ID, head, inventory.ItemAir); !ok || drop != itemID {
		t.Fatalf("breaking head returned %d, success %t; want bed %d", drop, ok, itemID)
	}
	if engine.GetBlock(foot.X, foot.Y, foot.Z) != 0 || engine.GetBlock(head.X, head.Y, head.Z) != 0 {
		t.Fatal("breaking one half left its paired bed block")
	}
	drops := engine.GetItemDrops()
	if len(drops) != 1 || drops[0].ItemID != itemID || drops[0].Count != 1 {
		t.Fatalf("bed break drops = %+v, want one bed %d", drops, itemID)
	}
}

func TestColoredBedSleepSetsRespawnAndDoesNotConsumeBed(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("colored-bed-sleep", [16]byte{}, Vec3{X: 0, Y: 70, Z: 0})
	foot := world.BlockPos{X: 10, Y: 64, Z: 10}
	itemID := inventory.FirstColoredBedItem
	footState := inventory.BedBlockState(itemID, 0, false)
	dx, dz, headState, _ := inventory.BedOtherHalf(footState)
	head := world.BlockPos{X: foot.X + dx, Y: foot.Y, Z: foot.Z + dz}
	engine.SetBlock(foot.X, foot.Y, foot.Z, footState)
	engine.SetBlock(head.X, head.Y, head.Z, headState)
	engine.SetBlock(foot.X+1, foot.Y-1, foot.Z, inventory.ItemStone)
	engine.SetWorldTime(6000)
	if slept, exploded := engine.UseBed(player.ID, foot); slept || exploded {
		t.Fatalf("daytime use = slept %t exploded %t, want neither", slept, exploded)
	}
	engine.SetWorldTime(18000)
	if slept, exploded := engine.UseBed(player.ID, foot); !slept || exploded {
		t.Fatalf("nighttime use = slept %t exploded %t, want sleep only", slept, exploded)
	}
	if engine.GetWorldTime() != 0 || player.SpawnPos.X != float64(foot.X)+1.5 || player.SpawnPos.Y != float64(foot.Y) || player.SpawnPos.Z != float64(foot.Z)+0.5 {
		t.Fatalf("sleep set world time/spawn = %d/%+v; want dawn and foot-half spawn", engine.GetWorldTime(), player.SpawnPos)
	}
	if engine.GetBlock(foot.X, foot.Y, foot.Z) != footState || engine.GetBlock(head.X, head.Y, head.Z) != headState {
		t.Fatal("successful sleep removed the colored bed")
	}
}

func TestColoredBedExplodesOutsideOverworld(t *testing.T) {
	engine := NewEngine()
	engine.SwitchDimension(1)
	player := engine.AddPlayer("colored-bed-explosion", [16]byte{}, Vec3{X: 10.5, Y: 64, Z: 10.5})
	foot := world.BlockPos{X: 10, Y: 64, Z: 10}
	footState := inventory.BedBlockState(inventory.FirstColoredBedItem, 1, false)
	dx, dz, headState, _ := inventory.BedOtherHalf(footState)
	engine.SetBlock(foot.X, foot.Y, foot.Z, footState)
	engine.SetBlock(foot.X+dx, foot.Y, foot.Z+dz, headState)
	engine.SetBlock(foot.X+1, foot.Y, foot.Z, inventory.ItemDirt)
	if slept, exploded := engine.UseBed(player.ID, foot); slept || !exploded {
		t.Fatalf("Nether use = slept %t exploded %t, want explosion", slept, exploded)
	}
	if engine.GetBlock(foot.X, foot.Y, foot.Z) != 0 || engine.GetBlock(foot.X+dx, foot.Y, foot.Z+dz) != 0 || engine.GetBlock(foot.X+1, foot.Y, foot.Z) != 0 {
		t.Fatal("bed explosion did not remove bed and nearby dirt")
	}
	if player.Health >= 20 {
		t.Fatalf("bed explosion left player at %.1f health", player.Health)
	}
}
