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

func TestMusicDiscComparatorOutputsMatchJavaValues(t *testing.T) {
	tests := []struct {
		itemID int32
		want   int
	}{
		{inventory.ItemMusicDisc13, 1},
		{inventory.ItemMusicDiscCat, 2},
		{inventory.ItemMusicDiscBlocks, 3},
		{inventory.ItemMusicDiscChirp, 4},
		{inventory.ItemMusicDiscFar, 5},
		{inventory.ItemMusicDiscMall, 6},
		{inventory.ItemMusicDiscMellohi, 7},
		{inventory.ItemMusicDiscFlurry, 7},
		{inventory.ItemMusicDiscStal, 8},
		{inventory.ItemMusicDiscBounce, 8},
		{inventory.ItemMusicDiscStrad, 9},
		{inventory.ItemMusicDiscLavaChicken, 9},
		{inventory.ItemMusicDiscWard, 10},
		{inventory.ItemMusicDiscTears, 10},
		{inventory.ItemMusicDisc11, 11},
		{inventory.ItemMusicDiscCreatorMusicBox, 11},
		{inventory.ItemMusicDiscWait, 12},
		{inventory.ItemMusicDiscCreator, 12},
		{inventory.ItemMusicDiscPigstep, 13},
		{inventory.ItemMusicDiscPrecipice, 13},
		{inventory.ItemMusicDiscOtherside, 14},
		{inventory.ItemMusicDiscRelic, 14},
		{inventory.ItemMusicDisc5, 15},
	}
	for _, test := range tests {
		if got := musicDiscComparatorOutput(test.itemID); got != test.want {
			t.Errorf("music disc %s comparator output = %d, want %d", inventory.CreativeItemDisplayName(test.itemID), got, test.want)
		}
	}
	if got := musicDiscComparatorOutput(inventory.ItemJukebox); got != 0 {
		t.Fatalf("non-disc comparator output = %d, want 0", got)
	}
}

func TestComparatorReadsJukeboxDiscAndTurnsOffAfterEjection(t *testing.T) {
	e := NewEngine()
	compPos := world.BlockPos{X: 8, Y: 64, Z: 8}
	jukeboxPos := world.BlockPos{X: 8, Y: 64, Z: 7}
	e.SetBlock(jukeboxPos.X, jukeboxPos.Y, jukeboxPos.Z, inventory.ItemJukebox)
	e.SetBlock(compPos.X, compPos.Y, compPos.Z, inventory.ComparatorBlockState(2, false, false, 0))
	player := e.AddPlayer("jukebox-comparator", [16]byte{5}, Vec3{X: 8, Y: 65, Z: 8})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemMusicDiscFlurry, Count: 1}
	if handled, err := e.UseJukebox(player.ID, jukeboxPos); err != nil || !handled {
		t.Fatalf("insert Flurry for comparator test handled=%t err=%v", handled, err)
	}
	for range 3 {
		e.Tick()
	}
	requireComparatorOutput(t, e, compPos, 7)
	// Comparator output reflects the stored record even without a playback clock.
	e.mu.Lock()
	output := e.comparatorInputPowerLocked(jukeboxPos, compPos, true)
	e.mu.Unlock()
	if output != 7 {
		t.Fatalf("stored but stopped Flurry comparator input = %d, want 7", output)
	}
	if handled, err := e.UseJukebox(player.ID, jukeboxPos); err != nil || !handled {
		t.Fatalf("eject Flurry for comparator test handled=%t err=%v", handled, err)
	}
	for range 3 {
		e.Tick()
	}
	requireComparatorOutput(t, e, compPos, 0)
}

func TestJukeboxBlockEntitySnapshotSyncsInsertedRecord(t *testing.T) {
	pos := world.BlockPos{X: 3, Y: 64, Z: 5}
	server := NewEngine()
	server.SetBlock(pos.X, pos.Y, pos.Z, inventory.ItemJukebox)
	player := server.AddPlayer("jukebox-sync", [16]byte{9}, Vec3{X: 3, Y: 65, Z: 5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemMusicDiscPigstep, Count: 1}
	if handled, err := server.UseJukebox(player.ID, pos); err != nil || !handled {
		t.Fatalf("server insert handled=%t err=%v", handled, err)
	}
	snapshot, err := server.JukeboxBlockEntitySnapshot(pos)
	if err != nil {
		t.Fatalf("server snapshot: %v", err)
	}

	client := NewEngine()
	client.SetBlock(pos.X, pos.Y, pos.Z, inventory.ItemJukebox)
	if err := client.ApplyJukeboxBlockEntitySnapshot(pos, snapshot); err != nil {
		t.Fatalf("apply client snapshot: %v", err)
	}
	clientSnapshot, err := client.JukeboxBlockEntitySnapshot(pos)
	if err != nil {
		t.Fatalf("client snapshot: %v", err)
	}
	_, recordID, hasRecord, err := jukeboxRecord([]*nbt.CompoundTag{clientSnapshot}, pos)
	if err != nil || !hasRecord || recordID != inventory.ItemMusicDiscPigstep {
		t.Fatalf("client record=(%d,%t), err=%v; want Pigstep", recordID, hasRecord, err)
	}
}

func TestJukeboxSnapshotRejectsMismatchedIdentity(t *testing.T) {
	e := NewEngine()
	pos := world.BlockPos{X: 1, Y: 64, Z: 1}
	e.SetBlock(pos.X, pos.Y, pos.Z, inventory.ItemJukebox)
	snapshot := nbt.NewCompound()
	snapshot.Put("id", &nbt.StringTag{Value: jukeboxBlockEntityID})
	snapshot.Put("x", &nbt.IntTag{Value: pos.X + 1})
	snapshot.Put("y", &nbt.IntTag{Value: pos.Y})
	snapshot.Put("z", &nbt.IntTag{Value: pos.Z})
	if err := e.ApplyJukeboxBlockEntitySnapshot(pos, snapshot); err == nil {
		t.Fatal("accepted jukebox snapshot for a different position")
	}
}
