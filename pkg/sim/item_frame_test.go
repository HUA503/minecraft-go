package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestPlaceItemFrameRequiresSupportAndConsumesOnlyInSurvival(t *testing.T) {
	engine := NewEngine()
	framePos := world.BlockPos{X: 0, Y: 64, Z: 0}
	supportPos := world.BlockPos{X: 0, Y: 64, Z: -1}
	frameChunk := world.NewChunk(framePos.ToChunkPos())
	supportChunk := world.NewChunk(supportPos.ToChunkPos())
	supportChunk.SetBlock(supportPos.X, supportPos.Y, supportPos.Z, inventory.ItemStone)
	engine.LoadGeneratedChunk(frameChunk.Pos, frameChunk)
	engine.LoadGeneratedChunk(supportChunk.Pos, supportChunk)
	player := engine.AddPlayer("frame-test", [16]byte{}, Vec3{X: 10, Y: 64, Z: 10})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemFrame, Count: 2}
	if !engine.PlaceItemFrame(player.ID, framePos, 0) {
		t.Fatal("failed to place a supported frame across a chunk boundary")
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("survival frame stack count = %d, want 1", got)
	}
	if engine.PlaceItemFrame(player.ID, framePos, 0) {
		t.Fatal("placed two frames at the same face and position")
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("rejected duplicate placement consumed an item: stack count %d", got)
	}
}

func TestPlaceGlowItemFrameAndDisplayedItemState(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(2, 64, 1, inventory.ItemStone)
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	player := engine.AddPlayer("glow-frame-test", [16]byte{}, Vec3{X: 10, Y: 64, Z: 10})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemGlowItemFrame, Count: 1}
	position := world.BlockPos{X: 2, Y: 64, Z: 2}
	if !engine.PlaceItemFrame(player.ID, position, 0) {
		t.Fatal("failed to place glow item frame")
	}
	if !engine.SetItemFrameItem(position, 0, inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 64}) {
		t.Fatal("failed to set displayed item")
	}
	frames := engine.GetItemFrames()
	if len(frames) != 1 || !frames[0].Glow || frames[0].Item.ItemID != inventory.ItemDiamond || frames[0].Item.Count != 1 {
		t.Fatalf("frame state = %+v", frames)
	}
	frames[0].Item.ItemID = inventory.ItemStone
	if got := engine.GetItemFrames()[0].Item.ItemID; got != inventory.ItemDiamond {
		t.Fatalf("mutating detached frame snapshot changed engine item to %d", got)
	}
}

func TestItemFrameInsertRotateAndBreakInteractions(t *testing.T) {
	engine := NewEngine()
	position := world.BlockPos{X: 3, Y: 64, Z: 3}
	support := world.BlockPos{X: 3, Y: 64, Z: 4}
	chunk := world.NewChunk(position.ToChunkPos())
	chunk.SetBlock(support.X, support.Y, support.Z, inventory.ItemStone)
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	player := engine.AddPlayer("frame-interaction-test", [16]byte{}, Vec3{X: 10, Y: 64, Z: 10})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemFrame, Count: 1}
	if !engine.PlaceItemFrame(player.ID, position, 2) {
		t.Fatal("failed to place test frame")
	}
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 3, Damage: 2}
	if !engine.PutSelectedItemInFrame(player.ID, position, 2) {
		t.Fatal("failed to insert selected item")
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 2, Damage: 2}) {
		t.Fatalf("remaining selected stack = %+v", got)
	}
	if got := engine.GetItemFrames()[0].Item; got != (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 1, Damage: 2}) {
		t.Fatalf("displayed item = %+v", got)
	}
	for rotation := uint8(1); rotation <= 8; rotation++ {
		if !engine.RotateItemFrame(position, 2) {
			t.Fatal("failed to rotate displayed item")
		}
		want := rotation % 8
		if got := engine.GetItemFrames()[0].Rotation; got != want {
			t.Fatalf("rotation after click %d = %d, want %d", rotation, got, want)
		}
	}
	if engine.BreakItemFrame(999, position, 2) {
		t.Fatal("frame break accepted a missing player")
	}
	if len(engine.GetItemFrames()) != 1 {
		t.Fatal("invalid frame-break request removed the entity")
	}
	if !engine.BreakItemFrame(player.ID, position, 2) {
		t.Fatal("failed to break item frame")
	}
	if engine.BreakItemFrame(player.ID, position, 2) {
		t.Fatal("breaking an absent item frame succeeded")
	}
	drops := engine.GetItemDrops()
	gotFrame, gotDisplayed := false, false
	for _, drop := range drops {
		gotFrame = gotFrame || drop.ItemID == inventory.ItemFrame
		gotDisplayed = gotDisplayed || (drop.ItemID == inventory.ItemDiamond && drop.Damage == 2)
	}
	if !gotFrame || !gotDisplayed {
		t.Fatalf("frame break drops = %+v, want frame and displayed damaged diamond", drops)
	}
	if !chunk.IsDirty {
		t.Fatal("frame interaction did not mark its chunk dirty")
	}
}

func TestCreativeItemFrameBreakDoesNotDrop(t *testing.T) {
	engine := NewEngine()
	position := world.BlockPos{X: 0, Y: 64, Z: 0}
	chunk := world.NewChunk(position.ToChunkPos())
	chunk.SetBlock(0, 64, 1, inventory.ItemStone)
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	player := engine.AddPlayer("creative-frame-test", [16]byte{}, Vec3{X: 0, Y: 64, Z: 0})
	player.GameMode = 1
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemFrame, Count: 1}
	if !engine.PlaceItemFrame(player.ID, position, 2) || !engine.SetItemFrameItem(position, 2, inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 1}) {
		t.Fatal("failed to create creative frame fixture")
	}
	if !engine.BreakItemFrame(player.ID, position, 2) {
		t.Fatal("creative frame break failed")
	}
	if drops := engine.GetItemDrops(); len(drops) != 0 {
		t.Fatalf("creative frame break dropped items: %+v", drops)
	}
}

func TestItemFrameDropsWhenBackingBlockIsRemoved(t *testing.T) {
	engine := NewEngine()
	position := world.BlockPos{X: 0, Y: 64, Z: 0}
	support := world.BlockPos{X: 0, Y: 64, Z: -1}
	frameChunk := world.NewChunk(position.ToChunkPos())
	supportChunk := world.NewChunk(support.ToChunkPos())
	supportChunk.SetBlock(support.X, support.Y, support.Z, inventory.ItemStone)
	engine.LoadGeneratedChunk(frameChunk.Pos, frameChunk)
	engine.LoadGeneratedChunk(supportChunk.Pos, supportChunk)
	player := engine.AddPlayer("frame-break-test", [16]byte{}, Vec3{X: 10, Y: 64, Z: 10})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemGlowItemFrame, Count: 1}
	if !engine.PlaceItemFrame(player.ID, position, 0) || !engine.SetItemFrameItem(position, 0, inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 1}) {
		t.Fatal("failed to prepare displayed glow item frame")
	}
	if !engine.SetBlockChecked(support.X, support.Y, support.Z, inventory.ItemAir) {
		t.Fatal("failed to remove backing block")
	}
	if frames := engine.GetItemFrames(); len(frames) != 0 {
		t.Fatalf("unsupported frame remained in world: %+v", frames)
	}
	drops := engine.GetItemDrops()
	gotFrame, gotItem := false, false
	for _, drop := range drops {
		gotFrame = gotFrame || (drop.ItemID == inventory.ItemGlowItemFrame && drop.Count == 1)
		gotItem = gotItem || (drop.ItemID == inventory.ItemDiamond && drop.Count == 1)
	}
	if !gotFrame || !gotItem {
		t.Fatalf("support break drops = %+v, want glow frame and displayed diamond", drops)
	}
}

func TestSaveAllPersistsItemFrameEntityAndRestoresIt(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	defer storage.Close()

	engine := NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("set storage: %v", err)
	}
	position := world.BlockPos{X: -17, Y: 65, Z: 49}
	chunk := world.NewChunk(position.ToChunkPos())
	backing := world.BlockPos{X: -17, Y: 65, Z: 48}
	chunk.SetBlock(backing.X, backing.Y, backing.Z, inventory.ItemStone)
	unknown := nbt.NewCompound()
	unknown.Put("id", &nbt.StringTag{Value: "minecraft:marker"})
	unknown.Put("Pos", &nbt.ListTag{ElementType: nbt.TagDouble, Elements: []nbt.Tag{
		&nbt.DoubleTag{Value: -17.5}, &nbt.DoubleTag{Value: 65.5}, &nbt.DoubleTag{Value: 49.5},
	}})
	unknown.Put("CustomPayload", &nbt.StringTag{Value: "retain"})
	if err := chunk.SetEntities([]*nbt.CompoundTag{unknown}); err != nil {
		t.Fatalf("seed unrelated entity: %v", err)
	}
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	player := engine.AddPlayer("frame-save-test", [16]byte{}, Vec3{X: 10, Y: 64, Z: 10})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemGlowItemFrame, Count: 1}
	if !engine.PlaceItemFrame(player.ID, position, 0) {
		t.Fatal("failed to place glow item frame")
	}
	if !engine.SetItemFrameItem(position, 0, inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 1}) {
		t.Fatal("failed to set displayed item")
	}
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save chunks: %v", err)
	}
	if err := engine.UnloadChunk(position.ToChunkPos()); err != nil {
		t.Fatalf("unload saved frame chunk: %v", err)
	}
	if frames := engine.GetItemFrames(); len(frames) != 0 {
		t.Fatalf("unloaded chunk retained active item frames: %+v", frames)
	}
	if _, err := engine.GetChunkInDimensionWithError(0, chunk.Pos); err != nil {
		t.Fatalf("reload unloaded frame chunk: %v", err)
	}
	if frames := engine.GetItemFrames(); len(frames) != 1 || frames[0].Item.ItemID != inventory.ItemDiamond {
		t.Fatalf("reloaded item frames = %+v", frames)
	}
	restored := NewEngine()
	defer restored.CloseStorage()
	if err := restored.SetStorage(storage); err != nil {
		t.Fatalf("set restored storage: %v", err)
	}
	if _, err := restored.GetChunkInDimensionWithError(0, chunk.Pos); err != nil {
		t.Fatalf("load frame chunk: %v", err)
	}
	frames := restored.GetItemFrames()
	if len(frames) != 1 || frames[0].Position != position || frames[0].Facing != 0 || !frames[0].Glow ||
		frames[0].Rotation != 0 || frames[0].Item != (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 1}) {
		t.Fatalf("restored item frames = %+v", frames)
	}
	loaded := restored.GetChunkInDimension(0, chunk.Pos)
	entities, err := loaded.Entities()
	if err != nil || len(entities) != 2 {
		t.Fatalf("saved entities = %#v, err=%v", entities, err)
	}
	if entities[0].GetString("CustomPayload") != "retain" && entities[1].GetString("CustomPayload") != "retain" {
		t.Fatal("saving item frame discarded unrelated entity data")
	}
	if !engine.SetBlockChecked(backing.X, backing.Y, backing.Z, inventory.ItemAir) {
		t.Fatal("failed to remove reloaded frame support")
	}
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save removed frame: %v", err)
	}
	withoutFrame, err := storage.LoadChunk(chunk.Pos)
	if err != nil {
		t.Fatalf("load chunk after removing frame: %v", err)
	}
	remaining, err := withoutFrame.Entities()
	if err != nil || len(remaining) != 3 {
		t.Fatalf("entity list after frame removal = %#v, err=%v", remaining, err)
	}
	markerCount, itemCount := 0, 0
	for _, entity := range remaining {
		switch entity.GetString("id") {
		case "minecraft:marker":
			markerCount++
		case "minecraft:item":
			itemCount++
		}
	}
	if markerCount != 1 || itemCount != 2 {
		t.Fatalf("entities after support removal: marker=%d item drops=%d; want 1/2", markerCount, itemCount)
	}
}

func TestItemFrameBundlePayloadRoundTripsNBT(t *testing.T) {
	nestedComponents := nbt.NewCompound()
	name := nbt.NewCompound()
	name.Put("text", &nbt.StringTag{Value: "Named stone"})
	nestedComponents.Put("minecraft:custom_name", name)
	frame := ItemFrameEntity{
		Position: world.BlockPos{X: 3, Y: 70, Z: -4},
		Facing:   2,
		Rotation: 5,
		Item: inventory.ItemStack{
			ItemID: inventory.ItemBundle, Count: 1, Damage: 4,
			BundleContentCount: 2,
			BundleContents: [inventory.BundleCapacity]inventory.BundleContentStack{
				{ItemID: inventory.ItemDiamond, Count: 1},
				{ItemID: inventory.ItemStone, Count: 1, Damage: 42, Components: nestedComponents},
			},
		},
	}
	encoded, err := itemFrameEntityNBT(frame)
	if err != nil {
		t.Fatalf("encode item frame: %v", err)
	}
	decoded, isFrame, err := parseItemFrameEntity(encoded)
	if err != nil {
		t.Fatalf("decode item frame: %v", err)
	}
	if !isFrame || decoded.Position != frame.Position || decoded.Facing != frame.Facing || decoded.Rotation != frame.Rotation || decoded.Item.ItemID != frame.Item.ItemID ||
		decoded.Item.Damage != frame.Item.Damage || decoded.Item.BundleContentCount != frame.Item.BundleContentCount ||
		decoded.Item.BundleContents[0].ItemID != inventory.ItemDiamond || decoded.Item.BundleContents[1].Damage != 42 || decoded.Item.BundleContents[1].Components == nil ||
		decoded.Item.BundleContents[1].Components.Get("minecraft:custom_name").(*nbt.CompoundTag).GetString("text") != "Named stone" {
		t.Fatalf("round-tripped frame = %+v, want %+v with nested item components (isFrame=%v)", decoded, frame, isFrame)
	}

	invalid := frame
	invalid.Item.BundleContents[2] = inventory.BundleContentStack{ItemID: inventory.ItemDiamond, Count: 1}
	if _, err := itemFrameEntityNBT(invalid); err == nil {
		t.Fatal("encoded non-canonical trailing bundle content")
	}
}
