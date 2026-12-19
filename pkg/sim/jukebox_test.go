package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestJukeboxInsertPersistAndEjectRecord(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e := NewEngine()
	defer e.CloseStorage()
	if err := e.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	pos := world.BlockPos{X: -3, Y: 64, Z: 5}
	if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemJukebox) {
		t.Fatal("place jukebox")
	}
	player := e.AddPlayer("jukebox-test", [16]byte{1}, Vec3{X: 8, Y: 66, Z: 8})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemMusicDiscFlurry, Count: 1}
	if handled, err := e.UseJukebox(player.ID, pos); err != nil || !handled {
		t.Fatalf("insert record handled=%t err=%v", handled, err)
	}
	if !player.Inventory.Slots[0].IsEmpty() {
		t.Fatalf("survival inventory after insertion = %+v, want empty", player.Inventory.Slots[0])
	}
	if err := e.UnloadChunk(pos.ToChunkPos()); err != nil {
		t.Fatalf("save/unload jukebox chunk: %v", err)
	}
	if _, err := e.GetChunkInDimensionWithError(0, pos.ToChunkPos()); err != nil {
		t.Fatalf("reload jukebox chunk: %v", err)
	}
	chunk := e.GetChunkInDimension(0, pos.ToChunkPos())
	entities, err := chunk.BlockEntities()
	if err != nil {
		t.Fatalf("read reloaded block entities: %v", err)
	}
	index, itemID, hasRecord, err := jukeboxRecord(entities, pos)
	if err != nil || !hasRecord || index < 0 || itemID != inventory.ItemMusicDiscFlurry {
		t.Fatalf("reloaded record index=%d item=%d present=%t err=%v", index, itemID, hasRecord, err)
	}
	if handled, err := e.UseJukebox(player.ID, pos); err != nil || !handled {
		t.Fatalf("eject reloaded record handled=%t err=%v", handled, err)
	}
	entities, err = chunk.BlockEntities()
	if err != nil {
		t.Fatalf("read block entities after ejection: %v", err)
	}
	if _, _, hasRecord, err := jukeboxRecord(entities, pos); err != nil || hasRecord {
		t.Fatalf("record remains after ejection: present=%t err=%v", hasRecord, err)
	}
	drops := e.GetItemDrops()
	if len(drops) != 1 || drops[0].ItemID != inventory.ItemMusicDiscFlurry || drops[0].Count != 1 {
		t.Fatalf("ejected item drops = %+v, want one Flurry disc", drops)
	}
}

func TestJukeboxCreativeInsertDoesNotConsumeRecord(t *testing.T) {
	e := NewEngine()
	pos := world.BlockPos{X: 1, Y: 64, Z: 1}
	e.SetBlock(pos.X, pos.Y, pos.Z, inventory.ItemJukebox)
	player := e.AddPlayer("creative-jukebox", [16]byte{2}, Vec3{X: 2, Y: 65, Z: 2})
	player.GameMode = 1
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemMusicDisc13, Count: 1}
	if handled, err := e.UseJukebox(player.ID, pos); err != nil || !handled {
		t.Fatalf("creative insertion handled=%t err=%v", handled, err)
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemMusicDisc13, Count: 1}) {
		t.Fatalf("creative inventory after insertion = %+v, disc was consumed", got)
	}
}

func TestJukeboxReusesEmptyBlockEntityAndPreservesUnknownFields(t *testing.T) {
	e := NewEngine()
	pos := world.BlockPos{X: 2, Y: 64, Z: 2}
	e.SetBlock(pos.X, pos.Y, pos.Z, inventory.ItemJukebox)
	player := e.AddPlayer("empty-jukebox", [16]byte{4}, Vec3{X: 2, Y: 65, Z: 2})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemMusicDiscCat, Count: 1}
	chunk := e.GetChunkInDimension(0, pos.ToChunkPos())
	empty := nbt.NewCompound()
	empty.Put("id", &nbt.StringTag{Value: jukeboxBlockEntityID})
	empty.Put("x", &nbt.IntTag{Value: pos.X})
	empty.Put("y", &nbt.IntTag{Value: pos.Y})
	empty.Put("z", &nbt.IntTag{Value: pos.Z})
	empty.Put("customPlaybackField", &nbt.IntTag{Value: 42})
	if err := chunk.SetBlockEntities([]*nbt.CompoundTag{empty}); err != nil {
		t.Fatal(err)
	}
	if handled, err := e.UseJukebox(player.ID, pos); err != nil || !handled {
		t.Fatalf("insert into existing jukebox block entity handled=%t err=%v", handled, err)
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		t.Fatal(err)
	}
	if len(entities) != 1 || entities[0].Get("customPlaybackField") == nil || entities[0].Get("RecordItem") == nil {
		t.Fatalf("jukebox block entity after insert did not preserve fields: %+v", entities)
	}
	if handled, err := e.UseJukebox(player.ID, pos); err != nil || !handled {
		t.Fatalf("eject from existing jukebox block entity handled=%t err=%v", handled, err)
	}
	entities, err = chunk.BlockEntities()
	if err != nil || len(entities) != 1 || entities[0].Get("customPlaybackField") == nil || entities[0].Get("RecordItem") != nil {
		t.Fatalf("jukebox block entity after eject = %+v, err=%v", entities, err)
	}
}

func TestJukeboxRejectsMalformedRecordWithoutMutatingIt(t *testing.T) {
	e := NewEngine()
	pos := world.BlockPos{X: 1, Y: 64, Z: 1}
	e.SetBlock(pos.X, pos.Y, pos.Z, inventory.ItemJukebox)
	player := e.AddPlayer("malformed-jukebox", [16]byte{3}, Vec3{X: 2, Y: 65, Z: 2})
	chunk := e.GetChunkInDimension(0, pos.ToChunkPos())
	bad := nbt.NewCompound()
	bad.Put("id", &nbt.StringTag{Value: jukeboxBlockEntityID})
	bad.Put("x", &nbt.IntTag{Value: pos.X})
	bad.Put("y", &nbt.IntTag{Value: pos.Y})
	bad.Put("z", &nbt.IntTag{Value: pos.Z})
	bad.Put("RecordItem", &nbt.StringTag{Value: "not an item stack"})
	if err := chunk.SetBlockEntities([]*nbt.CompoundTag{bad}); err != nil {
		t.Fatal(err)
	}
	if handled, err := e.UseJukebox(player.ID, pos); err == nil || handled {
		t.Fatalf("malformed record handled=%t err=%v, want an error", handled, err)
	}
	entities, err := chunk.BlockEntities()
	if err != nil || len(entities) != 1 || entities[0].Get("RecordItem") == nil {
		t.Fatalf("malformed block entity was changed: entities=%v err=%v", entities, err)
	}
}
