package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLecternBookInsertReaderPageAndPersist(t *testing.T) {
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
	if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.LecternBlockState(inventory.LecternFacingWest)) {
		t.Fatal("place lectern")
	}
	player := e.AddPlayer("lectern-test", [16]byte{8}, Vec3{X: 8, Y: 66, Z: 8})
	content := nbt.NewCompound()
	content.Put("title", &nbt.StringTag{Value: "stable title"})
	components := nbt.NewCompound()
	components.Put("minecraft:written_book_content", content)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWrittenBook, Count: 1, Components: components}
	if !e.UseLecternBook(player.ID, pos) {
		t.Fatal("insert written book")
	}
	if !player.Inventory.Slots[0].IsEmpty() {
		t.Fatalf("book remained in hand: %+v", player.Inventory.Slots[0])
	}
	if got := e.ChestSnapshot(pos).Slots[0]; got.ItemID != inventory.ItemWrittenBook || got.Count != 1 || got.Components == nil {
		t.Fatalf("stored book=%+v", got)
	}
	detached := e.ChestSnapshot(pos)
	detached.Slots[0].Components.Get("minecraft:written_book_content").(*nbt.CompoundTag).Put("title", &nbt.StringTag{Value: "mutated"})
	storedTitle := e.ChestSnapshot(pos).Slots[0].Components.Get("minecraft:written_book_content").(*nbt.CompoundTag).Get("title").(*nbt.StringTag).Value
	if storedTitle != "stable title" {
		t.Fatalf("snapshot mutation changed stored book title to %q", storedTitle)
	}
	if err := e.UnloadChunk(pos.ToChunkPos()); err != nil {
		t.Fatal(err)
	}
	savedChunk, err := storage.LoadChunk(pos.ToChunkPos())
	if err != nil {
		t.Fatal(err)
	}
	savedEntities, err := savedChunk.BlockEntities()
	if err != nil || len(savedEntities) != 1 {
		t.Fatalf("saved entities=%d err=%v", len(savedEntities), err)
	}
	if savedEntities[0].Get("Book") == nil || savedEntities[0].Get("Page") == nil {
		t.Fatal("saved lectern is missing vanilla Book/Page tags")
	}
	if _, err := e.GetChunkInDimensionWithError(0, pos.ToChunkPos()); err != nil {
		t.Fatal(err)
	}
	if got := e.ChestSnapshot(pos).Slots[0]; got.ItemID != inventory.ItemWrittenBook || got.Count != 1 {
		t.Fatalf("restored book=%+v", got)
	}
	if !e.SetLecternPage(pos, 7) {
		t.Fatal("save current page")
	}
	if err := e.UnloadChunk(pos.ToChunkPos()); err != nil {
		t.Fatal(err)
	}
	if _, err := e.GetChunkInDimensionWithError(0, pos.ToChunkPos()); err != nil {
		t.Fatal(err)
	}
	if e.UseLecternBook(player.ID, pos) {
		t.Fatal("lectern interaction removed its book instead of opening it")
	}
	if got := e.ChestSnapshot(pos); got.Slots[0].ItemID != inventory.ItemWrittenBook || got.LecternPage != 7 {
		t.Fatalf("lectern state after viewing=%+v", got)
	}
}

func TestLecternRejectsNonBook(t *testing.T) {
	stack := inventory.ItemStack{ItemID: inventory.ItemStone, Count: 1}
	e := NewEngine()
	pos := world.BlockPos{X: 1, Y: 64, Z: 1}
	e.SetBlock(pos.X, pos.Y, pos.Z, inventory.LecternBlockState(inventory.LecternFacingNorth))
	player := e.AddPlayer("invalid-lectern-book", [16]byte{byte(stack.ItemID)}, Vec3{X: 3, Y: 66, Z: 3})
	player.Inventory.Slots[0] = stack
	if e.UseLecternBook(player.ID, pos) {
		t.Fatalf("accepted invalid stack %+v", stack)
	}
	if got := player.Inventory.Slots[0]; got != stack {
		t.Fatalf("invalid stack changed to %+v", got)
	}
}

func TestLecternReadsVanillaBookAndPageTags(t *testing.T) {
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: "minecraft:lectern"})
	entity.Put("Page", &nbt.IntTag{Value: 7})
	book := nbt.NewCompound()
	book.Put("id", &nbt.StringTag{Value: "minecraft:written_book"})
	book.Put("count", &nbt.IntTag{Value: 1})
	components := nbt.NewCompound()
	components.Put("minecraft:written_book_content", &nbt.StringTag{Value: "preserved book data"})
	book.Put("components", components)
	entity.Put("Book", book)

	loaded, err := chestItemsFromBlockEntity(entity, world.BlockPos{X: 1, Y: 64, Z: 1})
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Slots[0].ItemID != inventory.ItemWrittenBook || loaded.Slots[0].Count != 1 || loaded.LecternPage != 7 {
		t.Fatalf("loaded lectern=%+v", loaded)
	}
	if loaded.Slots[0].Components == nil || loaded.Slots[0].Components.Get("minecraft:written_book_content") == nil {
		t.Fatal("written book component was lost")
	}
}
