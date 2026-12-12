package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestStandingAndWallSignPlacementRequiresTheCorrectSupport(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("sign-placement", [16]byte{91}, Vec3{X: 40.5, Y: 70, Z: 40.5})
	standing := world.BlockPos{X: 4, Y: 64, Z: 4}
	if !engine.SetBlockChecked(standing.X, standing.Y-1, standing.Z, inventory.ItemStone) {
		t.Fatal("set standing-sign support")
	}
	standingState := inventory.SignBlockState(inventory.FirstSignItem, 7, 0, false, false)
	if !engine.PlaceBlock(player.ID, standing, standingState) {
		t.Fatal("place standing sign on solid support")
	}
	if got := engine.GetBlock(standing.X, standing.Y, standing.Z); got != standingState {
		t.Fatalf("standing sign state=%d, want %d", got, standingState)
	}

	unsupported := world.BlockPos{X: 8, Y: 64, Z: 4}
	unsupportedState := inventory.SignBlockState(inventory.FirstSignItem, 0, 0, false, false)
	if engine.PlaceBlock(player.ID, unsupported, unsupportedState) {
		t.Fatal("placed standing sign without a solid support")
	}

	wallSupport := world.BlockPos{X: 12, Y: 64, Z: 4}
	wallSign := world.BlockPos{X: wallSupport.X + 1, Y: wallSupport.Y, Z: wallSupport.Z}
	if !engine.SetBlockChecked(wallSupport.X, wallSupport.Y, wallSupport.Z, inventory.ItemStone) {
		t.Fatal("set wall-sign support")
	}
	wallState := inventory.SignBlockState(inventory.FirstSignItem+2, 0, inventory.SignFacingEast, true, false)
	if !engine.PlaceBlock(player.ID, wallSign, wallState) {
		t.Fatal("place wall sign on its facing-side support")
	}
	if got := engine.GetBlock(wallSign.X, wallSign.Y, wallSign.Z); got != wallState {
		t.Fatalf("wall sign state=%d, want %d", got, wallState)
	}
}

func TestWaterloggedSignBreakKeepsWaterAndDropsTheSign(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("wet-sign", [16]byte{92}, Vec3{X: 40.5, Y: 70, Z: 40.5})
	pos := world.BlockPos{X: 5, Y: 64, Z: 5}
	if !engine.SetBlockChecked(pos.X, pos.Y-1, pos.Z, inventory.ItemStone) || !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.FluidBlockState(false, 0)) {
		t.Fatal("prepare waterlogged standing-sign position")
	}
	state := inventory.SignBlockState(inventory.FirstSignItem, 2, 0, false, true)
	if !engine.PlaceBlock(player.ID, pos, state) {
		t.Fatal("place sign waterlogged in source water")
	}
	if got := engine.BreakBlock(player.ID, pos); got != inventory.FirstSignItem {
		t.Fatalf("breaking wet sign returned item %d, want %d", got, inventory.FirstSignItem)
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); !inventory.IsWaterBlock(got) {
		t.Fatalf("breaking waterlogged sign left block %d, want water", got)
	}
	foundDrop := false
	for _, stack := range player.Inventory.Slots {
		if stack.ItemID == inventory.FirstSignItem && stack.Count > 0 {
			foundDrop = true
			break
		}
	}
	if !foundDrop {
		t.Fatal("breaking sign did not return its item")
	}
}

func TestRemovingSignSupportDropsAttachedSign(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("sign-support", [16]byte{93}, Vec3{X: 40.5, Y: 70, Z: 40.5})
	support := world.BlockPos{X: 10, Y: 64, Z: 10}
	if !engine.SetBlockChecked(support.X, support.Y, support.Z, inventory.ItemStone) {
		t.Fatal("set wall-sign support")
	}
	pos := world.BlockPos{X: support.X - 1, Y: support.Y, Z: support.Z}
	state := inventory.SignBlockState(inventory.FirstSignItem+4, 0, inventory.SignFacingWest, true, false)
	if !engine.PlaceBlock(player.ID, pos, state) {
		t.Fatal("place wall sign")
	}
	engine.BreakBlock(player.ID, support)
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != 0 {
		t.Fatalf("sign survived removal of its support: state=%d", got)
	}
	for _, stack := range player.Inventory.Slots {
		if stack.ItemID == inventory.FirstSignItem+4 && stack.Count > 0 {
			return
		}
	}
	t.Fatal("unsupported sign was removed without dropping its item")
}

func TestHangingSignNeedsCeilingSupportAndDropsWhenItIsRemoved(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("hanging-sign", [16]byte{94}, Vec3{X: 40.5, Y: 70, Z: 40.5})
	pos := world.BlockPos{X: 15, Y: 63, Z: 15}
	itemID := inventory.FirstSignItem + 1
	state := inventory.HangingSignBlockState(itemID, 6, true, false)
	if engine.PlaceBlock(player.ID, pos, state) {
		t.Fatal("placed hanging sign without ceiling support")
	}
	if !engine.SetBlockChecked(pos.X, pos.Y+1, pos.Z, inventory.ItemStone) {
		t.Fatal("set ceiling support")
	}
	if !engine.PlaceBlock(player.ID, pos, state) {
		t.Fatal("failed to place hanging sign below solid ceiling")
	}
	engine.BreakBlock(player.ID, world.BlockPos{X: pos.X, Y: pos.Y + 1, Z: pos.Z})
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != 0 {
		t.Fatalf("hanging sign survived support removal: %d", got)
	}
	for _, stack := range player.Inventory.Slots {
		if stack.ItemID == itemID && stack.Count > 0 {
			return
		}
	}
	t.Fatal("unsupported hanging sign was removed without dropping its item")
}

func TestHangingSignCanHangFromFenceOrAnotherHangingSign(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("hanging-sign-chain", [16]byte{95}, Vec3{X: 40.5, Y: 70, Z: 40.5})
	fencePos := world.BlockPos{X: 20, Y: 64, Z: 20}
	if !engine.SetBlockChecked(fencePos.X, fencePos.Y+1, fencePos.Z, inventory.FirstWoodFenceItem) {
		t.Fatal("set fence support")
	}
	state := inventory.HangingSignBlockState(inventory.FirstSignItem+1, 4, false, false)
	if !engine.PlaceBlock(player.ID, fencePos, state) {
		t.Fatal("failed to hang sign below fence")
	}
	childPos := world.BlockPos{X: 20, Y: 63, Z: 20}
	childState := inventory.HangingSignBlockState(inventory.FirstSignItem+3, 8, false, false)
	if !engine.PlaceBlock(player.ID, childPos, childState) {
		t.Fatal("failed to hang second sign below hanging sign")
	}
	engine.BreakBlock(player.ID, fencePos)
	if got := engine.GetBlock(childPos.X, childPos.Y, childPos.Z); got != 0 {
		t.Fatalf("child hanging sign survived support chain break: %d", got)
	}
	if got := engine.GetBlock(fencePos.X, fencePos.Y, fencePos.Z); got != 0 {
		t.Fatalf("first hanging sign survived fence removal: %d", got)
	}
	drops := map[int32]int{}
	for _, stack := range player.Inventory.Slots {
		if !stack.IsEmpty() {
			drops[stack.ItemID] += stack.Count
		}
	}
	if drops[inventory.FirstSignItem+1] == 0 || drops[inventory.FirstSignItem+3] == 0 {
		t.Fatalf("support chain did not drop both signs: %#v", drops)
	}
}

func TestWallHangingSignNeedsSupportButUsesItsBracketAfterward(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("wall-hanging-sign", [16]byte{96}, Vec3{X: 40.5, Y: 70, Z: 40.5})
	pos := world.BlockPos{X: 25, Y: 64, Z: 25}
	itemID := inventory.FirstSignItem + 1
	state := inventory.WallHangingSignBlockState(itemID, inventory.SignFacingNorth, false)
	if engine.PlaceBlock(player.ID, pos, state) {
		t.Fatal("placed wall hanging sign without side support")
	}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z+1, inventory.ItemStone) {
		t.Fatal("set wall support")
	}
	if !engine.PlaceBlock(player.ID, pos, state) {
		t.Fatal("failed to place wall hanging sign")
	}
	engine.BreakBlock(player.ID, world.BlockPos{X: pos.X, Y: pos.Y, Z: pos.Z + 1})
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != state {
		t.Fatalf("bracket-mounted sign fell with wall: got %d want %d", got, state)
	}
	if got := engine.BreakBlock(player.ID, pos); got != itemID {
		t.Fatalf("breaking wall hanging sign returned item %d, want %d", got, itemID)
	}
}
