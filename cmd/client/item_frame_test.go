package main

import (
	"math"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLocalClientCanPlaceAndDrawItemFrameWithoutWindow(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(0, 64, 2, inventory.ItemStone)
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	loadClientTestChunkNeighborhood(engine)
	player := engine.AddPlayer("client-frame-test", [16]byte{}, sim.Vec3{X: 10, Y: 64, Z: 10})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemFrame, Count: 1}
	client := &Client{
		isLocal: true, engine: engine, player: player, camera: render.NewCamera(.5, 64.5, 0), hasTarget: true,
		framebuf: render.NewFramebuffer(320, 240),
	}
	if !client.PlaceBlockInFront() {
		t.Fatal("client failed to place a frame against the targeted block")
	}
	frames := engine.GetItemFrames()
	if len(frames) != 1 || frames[0].Position != (world.BlockPos{X: 0, Y: 64, Z: 1}) || frames[0].Facing != 2 {
		t.Fatalf("placed frames = %+v", frames)
	}
	if !engine.SetItemFrameItem(frames[0].Position, frames[0].Facing, inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 1}) {
		t.Fatal("could not put a diamond icon in the test frame")
	}
	frames = engine.GetItemFrames()
	client.camera.Z = 3
	client.camera.Yaw = 180
	if _, ok := render.GetOfficialImage("block/item_frame"); !ok {
		t.Fatal("bundled item-frame texture is unavailable")
	}
	if _, ok := render.GetOfficialItemSprite(inventory.ItemDiamond); !ok {
		t.Fatal("bundled diamond item sprite is unavailable")
	}
	client.framebuf.Clear(0xFF102030)
	client.drawItemFrame(frames[0])
	changedPixels := 0
	for _, pixel := range client.framebuf.Color {
		if pixel != 0xFF102030 {
			changedPixels++
		}
	}
	if changedPixels < 10 {
		t.Fatalf("textured frame and item rendered only %d pixels", changedPixels)
	}
}

func TestItemFrameFacingNormalMapping(t *testing.T) {
	normals := [][3]int32{{0, 0, 1}, {-1, 0, 0}, {0, 0, -1}, {1, 0, 0}, {0, 1, 0}, {0, -1, 0}}
	for index, normal := range normals {
		facing, ok := sim.ItemFrameFacingFromNormal(normal[0], normal[1], normal[2])
		if !ok || int(facing) != index {
			t.Errorf("normal %v maps to (%d,%t), want facing %d", normal, facing, ok, index)
		}
		yaw, pitch := itemFrameFacingAngles(uint8(index))
		yawRad, pitchRad := yaw*math.Pi/180, pitch*math.Pi/180
		gotNormal := [3]float64{
			math.Cos(pitchRad) * math.Sin(yawRad),
			-math.Sin(pitchRad),
			math.Cos(pitchRad) * math.Cos(yawRad),
		}
		for axis := range gotNormal {
			if math.Abs(gotNormal[axis]-float64(normal[axis])) > 1e-9 {
				t.Errorf("facing %d points along %v, want %v", index, gotNormal, normal)
				break
			}
		}
	}
	if _, ok := sim.ItemFrameFacingFromNormal(1, 1, 0); ok {
		t.Fatal("non-unit face normal was accepted")
	}
}

func TestFilledMapItemFrameUsesSavedMapRaster(t *testing.T) {
	engine := sim.NewEngine()
	data, err := engine.CreateMap(0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	colors := make([]byte, 128*128)
	colors[17] = 50 // water at full brightness
	if err := engine.UpdateMapColors(data.ID, colors); err != nil {
		t.Fatal(err)
	}
	stack, ok := inventory.FilledMapStack(data.ID)
	if !ok {
		t.Fatal("create filled map stack")
	}
	client := &Client{engine: engine}
	image := client.itemFrameDisplayImage(stack)
	if image == nil || image.Width != 128 || image.Height != 128 {
		t.Fatalf("map frame image = %#v", image)
	}
	if image.Pixels[17] != 0xFF4040FF {
		t.Fatalf("map frame water pixel = %#08X", image.Pixels[17])
	}
}

func TestItemFrameSpriteRotationStaysInFramePlane(t *testing.T) {
	image := &render.RawImage{Width: 16, Height: 16, Pixels: make([]uint32, 16*16)}
	for y := 0; y < image.Height; y++ {
		for x := 0; x < image.Width; x++ {
			if x < 4 {
				image.Pixels[y*image.Width+x] = 0xFFFF2020
			} else {
				image.Pixels[y*image.Width+x] = 0xFF2050FF
			}
		}
	}
	renderAtRotation := func(rotation uint8) []uint32 {
		framebuf := render.NewFramebuffer(160, 160)
		framebuf.Clear(0xFF101010)
		client := &Client{framebuf: framebuf, camera: render.NewCamera(0, 0, 4)}
		client.camera.Yaw = 180
		client.renderItemFrameSprite(0, 0, 0, .5, .5, 0, 0, rotation, image)
		return append([]uint32(nil), framebuf.Color...)
	}
	zeroRotation := renderAtRotation(0)
	quarterTurn := renderAtRotation(2)
	differentPixels := 0
	for i, pixel := range zeroRotation {
		if pixel != quarterTurn[i] {
			differentPixels++
		}
	}
	if differentPixels < 20 {
		t.Fatalf("90-degree item-frame rotation changed only %d framebuffer pixels", differentPixels)
	}
}

func TestLocalClientCanInsertRotateAndBreakTargetedItemFrame(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(0, 64, 2, inventory.ItemStone)
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	loadClientTestChunkNeighborhood(engine)
	player := engine.AddPlayer("frame-input-test", [16]byte{}, sim.Vec3{X: 10, Y: 64, Z: 10})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemFrame, Count: 1}
	client := &Client{
		isLocal: true, engine: engine, player: player, camera: render.NewCamera(.5, 64.5, 0), framebuf: render.NewFramebuffer(160, 120), hasTarget: true,
	}
	if !client.PlaceBlockInFront() {
		t.Fatal("failed to place the test frame")
	}
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 3}
	client.UpdateRaycastTarget()
	if !client.hasTargetedFrame {
		t.Fatal("crosshair did not select the frame in front of its support block")
	}
	client.UpdateRightClick(true, 0.016)
	if frame := engine.GetItemFrames()[0]; frame.Item != (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 1}) || player.Inventory.Slots[0].Count != 2 {
		t.Fatalf("inserted frame=%+v selected stack=%+v", frame.Item, player.Inventory.Slots[0])
	}
	player.Inventory.Slots[0] = inventory.ItemStack{}
	client.placeCooldown = 0
	client.UpdateRaycastTarget()
	client.UpdateRightClick(true, 0.016)
	if got := engine.GetItemFrames()[0].Rotation; got != 1 {
		t.Fatalf("empty-hand right click rotation = %d, want 1", got)
	}
	client.UpdateRaycastTarget()
	client.UpdateMining(true, 0.016)
	if len(engine.GetItemFrames()) != 0 {
		t.Fatal("left click did not remove the targeted item frame")
	}
	if got := engine.GetBlockIfLoaded(0, 64, 2); got != inventory.ItemStone {
		t.Fatalf("holding left click mined the frame support: block ID %d", got)
	}
	if !client.frameBreakLatch {
		t.Fatal("frame break did not latch until the mouse button is released")
	}
	if drops := engine.GetItemDrops(); len(drops) != 2 {
		t.Fatalf("breaking frame with displayed item produced drops %+v, want frame and diamond", drops)
	}
}

func loadClientTestChunkNeighborhood(engine *sim.Engine) {
	for dx := int32(-1); dx <= 1; dx++ {
		for dz := int32(-1); dz <= 1; dz++ {
			if dx == 0 && dz == 0 {
				continue
			}
			pos := world.ChunkPos{X: dx, Z: dz}
			engine.LoadGeneratedChunk(pos, world.NewChunk(pos))
		}
	}
}
