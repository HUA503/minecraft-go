package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestChestSlotClicksCommitOrRestoreCursor(t *testing.T) {
	engine := sim.NewEngine()
	pos := world.BlockPos{X: 3, Y: 64, Z: 5}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemChest) {
		t.Fatal("place chest")
	}
	client := &Client{engine: engine, cursorItem: inventory.ItemStack{ItemID: inventory.ItemApple, Count: 5}}
	if !client.clickChestSlot(pos, 0, 2) {
		t.Fatal("right-click into chest was rejected")
	}
	if got := engine.ChestSnapshot(pos).Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemApple, Count: 1}) {
		t.Fatalf("chest slot after right-click=%+v, want one apple", got)
	}
	if want := (inventory.ItemStack{ItemID: inventory.ItemApple, Count: 4}); client.cursorItem != want {
		t.Fatalf("cursor after right-click=%+v, want %+v", client.cursorItem, want)
	}

	client.cursorItem = inventory.ItemStack{ItemID: inventory.ItemBundle, Count: 1, BundleContents: [inventory.BundleCapacity]inventory.BundleContentStack{
		{ItemID: inventory.ItemDiamond, Count: 255},
	}, BundleContentCount: 1}
	if client.clickChestSlot(pos, 1, 1) {
		t.Fatal("accepted a chest update containing a malformed bundle")
	}
	if got, want := engine.ChestSnapshot(pos).Slots[1], (inventory.ItemStack{}); got != want {
		t.Fatalf("chest slot after rejected click=%+v, want empty", got)
	}
	wantCursor := inventory.ItemStack{ItemID: inventory.ItemBundle, Count: 1, BundleContents: [inventory.BundleCapacity]inventory.BundleContentStack{
		{ItemID: inventory.ItemDiamond, Count: 255},
	}, BundleContentCount: 1}
	if client.cursorItem != wantCursor {
		t.Fatalf("cursor after rejected click=%+v, want original bundle %+v", client.cursorItem, wantCursor)
	}
}

func TestBarrelOpensItsOwn27SlotContainer(t *testing.T) {
	engine := sim.NewEngine()
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemBarrel) {
		t.Fatal("place barrel")
	}
	client := &Client{engine: engine, cursorItem: inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 3}}
	client.openChest(pos)
	if !client.isChestOpen || client.currentChestTitle != "木桶" || client.hasCurrentChestPartner {
		t.Fatalf("barrel open state: open=%v title=%q partner=%v", client.isChestOpen, client.currentChestTitle, client.hasCurrentChestPartner)
	}
	if facing, open, ok := inventory.BarrelStateProperties(engine.GetBlockIfLoaded(pos.X, pos.Y, pos.Z)); !ok || facing != inventory.BarrelFacingUp || !open {
		t.Fatalf("barrel block state while menu is open=(%d,%v,%v)", facing, open, ok)
	}
	if !client.clickChestSlot(pos, 26, 1) {
		t.Fatal("barrel inventory rejected a slot update")
	}
	if got := engine.ChestSnapshot(pos).Slots[26]; got != (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 3}) {
		t.Fatalf("barrel last slot=%+v", got)
	}
	client.CloseCurrentGUI()
	if facing, open, ok := inventory.BarrelStateProperties(engine.GetBlockIfLoaded(pos.X, pos.Y, pos.Z)); !ok || facing != inventory.BarrelFacingUp || open {
		t.Fatalf("barrel block state after menu closes=(%d,%v,%v)", facing, open, ok)
	}
}

func TestOpeningAndClosingWaterloggedBarrelPreservesWater(t *testing.T) {
	engine := sim.NewEngine()
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	initial := inventory.BarrelBlockState(inventory.BarrelFacingWest, false, true)
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, initial) {
		t.Fatal("place waterlogged barrel")
	}
	client := &Client{engine: engine}
	client.openChest(pos)
	if facing, open, waterlogged, ok := inventory.BarrelWaterloggedStateProperties(engine.GetBlockIfLoaded(pos.X, pos.Y, pos.Z)); !ok || facing != inventory.BarrelFacingWest || !open || !waterlogged {
		t.Fatalf("barrel while open=(%d,%v,%v,%v), want west/open/waterlogged", facing, open, waterlogged, ok)
	}
	client.CloseCurrentGUI()
	if facing, open, waterlogged, ok := inventory.BarrelWaterloggedStateProperties(engine.GetBlockIfLoaded(pos.X, pos.Y, pos.Z)); !ok || facing != inventory.BarrelFacingWest || open || !waterlogged {
		t.Fatalf("barrel after close=(%d,%v,%v,%v), want west/closed/waterlogged", facing, open, waterlogged, ok)
	}
}

func TestShulkerBoxOpensItsOwnContainerWithLocalizedColorTitle(t *testing.T) {
	engine := sim.NewEngine()
	pos := world.BlockPos{X: 7, Y: 64, Z: 9}
	shulker := inventory.FirstDyedShulkerBox + 4
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, shulker) {
		t.Fatal("place shulker box")
	}
	client := &Client{engine: engine, cursorItem: inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 3}}
	client.openChest(pos)
	wantTitle := inventory.CreativeItemDisplayName(shulker)
	if !client.isChestOpen || client.currentChestTitle != wantTitle || client.hasCurrentChestPartner {
		t.Fatalf("shulker open state: open=%v title=%q partner=%v, want %q", client.isChestOpen, client.currentChestTitle, client.hasCurrentChestPartner, wantTitle)
	}
	if !client.clickChestSlot(pos, 26, 1) {
		t.Fatal("shulker inventory rejected a slot update")
	}
	if got := engine.ChestSnapshot(pos).Slots[26]; got != (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 3}) {
		t.Fatalf("shulker last slot=%+v", got)
	}
}

func TestLocalClientPlacesBarrelFacingClickedSurface(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(0, 64, 2, inventory.ItemStone)
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	loadClientTestChunkNeighborhood(engine)
	player := engine.AddPlayer("barrel-placement-test", [16]byte{}, sim.Vec3{X: 12, Y: 64, Z: 12})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBarrel, Count: 1}
	client := &Client{isLocal: true, engine: engine, player: player, camera: render.NewCamera(.5, 64.5, 0), hasTarget: true}
	if !client.PlaceBlockInFront() {
		t.Fatal("placement ray failed to place barrel against stone")
	}
	placed := engine.GetBlockIfLoaded(0, 64, 1)
	facing, open, ok := inventory.BarrelStateProperties(placed)
	if !ok || facing != inventory.BarrelFacingNorth || open {
		t.Fatalf("placed barrel state=(%d,%v,%v), want north-facing closed", facing, open, ok)
	}
	if got := player.Inventory.Slots[0].Count; got != 0 {
		t.Fatalf("remaining barrel stack=%d, want 0", got)
	}
}

func TestLocalClientPlacesBarrelIntoWaterAndKeepsWaterloggedState(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(0, 64, 2, inventory.FluidBlockState(false, 0))
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	loadClientTestChunkNeighborhood(engine)
	player := engine.AddPlayer("barrel-water-placement-test", [16]byte{}, sim.Vec3{X: 12, Y: 64, Z: 12})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBarrel, Count: 1}
	camera := render.NewCamera(.5, 66, .5)
	camera.Pitch = -30
	client := &Client{
		isLocal: true, engine: engine, player: player, camera: camera,
		hasTarget: true, targetedPos: world.BlockPos{X: 0, Y: 64, Z: 2},
	}
	if !client.PlaceBlockInFront() {
		t.Fatal("placement ray did not place barrel into the water")
	}
	state := engine.GetBlockIfLoaded(0, 64, 2)
	if _, _, waterlogged, ok := inventory.BarrelWaterloggedStateProperties(state); !ok || !waterlogged {
		t.Fatalf("barrel placed in water state=%d waterlogged=%v valid=%v", state, waterlogged, ok)
	}
	if got := player.Inventory.Slots[0].Count; got != 0 {
		t.Fatalf("remaining barrel stack=%d, want 0", got)
	}
}

func TestLocalClientPlacesWoodSignFacingClickedWall(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(0, 64, 2, inventory.ItemStone)
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	loadClientTestChunkNeighborhood(engine)
	player := engine.AddPlayer("sign-placement-test", [16]byte{}, sim.Vec3{X: 12, Y: 64, Z: 12})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.FirstSignItem, Count: 1}
	client := &Client{isLocal: true, engine: engine, player: player, camera: render.NewCamera(.5, 64.5, 0), hasTarget: true}
	if !client.PlaceBlockInFront() {
		t.Fatal("placement ray failed to place sign against stone")
	}
	state := engine.GetBlockIfLoaded(0, 64, 1)
	itemID, _, facing, wall, wet, ok := inventory.SignStateProperties(state)
	if !ok || itemID != inventory.FirstSignItem || facing != inventory.SignFacingNorth || !wall || wet {
		t.Fatalf("placed sign state=(%d,%d,%v,%v,%v), want north-facing dry wall sign", itemID, facing, wall, wet, ok)
	}
	if got := player.Inventory.Slots[0].Count; got != 0 {
		t.Fatalf("remaining sign stack=%d, want 0", got)
	}
}

func TestLocalClientPlacesHangingSignBelowCeiling(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(0, 65, 2, inventory.ItemStone)
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	loadClientTestChunkNeighborhood(engine)
	player := engine.AddPlayer("hanging-sign-placement-test", [16]byte{}, sim.Vec3{X: 12, Y: 64, Z: 12})
	itemID := inventory.FirstSignItem + 1
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: itemID, Count: 1}
	client := &Client{isLocal: true, engine: engine, player: player, camera: render.NewCamera(.5, 64.5, 2.5), hasTarget: true}
	client.camera.Pitch = 89
	if !client.PlaceBlockInFront() {
		t.Fatal("placement ray failed to place hanging sign below ceiling")
	}
	state := engine.GetBlockIfLoaded(0, 64, 2)
	gotItem, rotation, attached, wet, ok := inventory.HangingSignStateProperties(state)
	if !ok || gotItem != itemID || rotation != 0 || !attached || wet {
		t.Fatalf("placed hanging sign=(%d,%d,%v,%v,%v)", gotItem, rotation, attached, wet, ok)
	}
	if got := player.Inventory.Slots[0].Count; got != 0 {
		t.Fatalf("remaining hanging-sign stack=%d, want 0", got)
	}
}

func TestLocalClientUsesVChainsForFenceMountedHangingSign(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(0, 65, 2, inventory.FirstWoodFenceItem)
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	loadClientTestChunkNeighborhood(engine)
	player := engine.AddPlayer("fence-hanging-sign-test", [16]byte{}, sim.Vec3{X: 12, Y: 64, Z: 12})
	itemID := inventory.FirstSignItem + 1
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: itemID, Count: 1}
	client := &Client{isLocal: true, engine: engine, player: player, camera: render.NewCamera(.5, 64.5, 2.5), hasTarget: true}
	client.camera.Pitch = 89
	if !client.PlaceBlockInFront() {
		t.Fatal("placement ray failed to hang sign below fence")
	}
	state := engine.GetBlockIfLoaded(0, 64, 2)
	gotItem, rotation, attached, wet, ok := inventory.HangingSignStateProperties(state)
	if !ok || gotItem != itemID || rotation != 0 || attached || wet {
		t.Fatalf("fence-mounted hanging sign=(%d,%d,%v,%v,%v), want V-chain state", gotItem, rotation, attached, wet, ok)
	}
}

func TestLocalClientPlacesWallHangingSignOnSolidSide(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(0, 64, 2, inventory.ItemStone)
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	loadClientTestChunkNeighborhood(engine)
	player := engine.AddPlayer("wall-hanging-sign-client-test", [16]byte{}, sim.Vec3{X: 12, Y: 64, Z: 12})
	itemID := inventory.FirstSignItem + 1
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: itemID, Count: 1}
	client := &Client{isLocal: true, engine: engine, player: player, camera: render.NewCamera(.5, 64.5, 0), hasTarget: true}
	if !client.PlaceBlockInFront() {
		t.Fatal("placement ray failed to place wall hanging sign")
	}
	state := engine.GetBlockIfLoaded(0, 64, 1)
	gotItem, facing, wet, ok := inventory.WallHangingSignStateProperties(state)
	if !ok || gotItem != itemID || facing != inventory.SignFacingNorth || wet {
		t.Fatalf("wall hanging sign=(%d,%d,%v,%v)", gotItem, facing, wet, ok)
	}
	if got := player.Inventory.Slots[0].Count; got != 0 {
		t.Fatalf("remaining hanging-sign stack=%d, want 0", got)
	}
}

func TestDoubleChestSlotRoutingPreservesBothBlockEntitySlots(t *testing.T) {
	primary := world.BlockPos{X: 15, Y: 64, Z: 0}
	partner := world.BlockPos{X: 16, Y: 64, Z: 0}
	for _, test := range []struct {
		index    int
		position world.BlockPos
		slot     int
		valid    bool
	}{{0, primary, 0, true}, {26, primary, 26, true}, {27, partner, 0, true}, {53, partner, 26, true}, {54, world.BlockPos{}, -1, false}, {-1, world.BlockPos{}, -1, false}} {
		position, slot, valid := chestSlotLocation(primary, partner, true, test.index)
		if position != test.position || slot != test.slot || valid != test.valid {
			t.Errorf("chestSlotLocation(index=%d)=(%v,%d,%v), want (%v,%d,%v)", test.index, position, slot, valid, test.position, test.slot, test.valid)
		}
	}
}
