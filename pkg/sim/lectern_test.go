package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLecternBookInsertRemoveAndPersist(t *testing.T) {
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
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWrittenBook, Count: 1}
	if !e.UseLecternBook(player.ID, pos) {
		t.Fatal("insert written book")
	}
	if !player.Inventory.Slots[0].IsEmpty() {
		t.Fatalf("book remained in hand: %+v", player.Inventory.Slots[0])
	}
	if got := e.ChestSnapshot(pos).Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemWrittenBook, Count: 1}) {
		t.Fatalf("stored book=%+v", got)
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
	if !e.UseLecternBook(player.ID, pos) {
		t.Fatal("retrieve book with empty hand")
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemWrittenBook, Count: 1}) {
		t.Fatalf("returned book=%+v", got)
	}
	if !e.ChestSnapshot(pos).Slots[0].IsEmpty() {
		t.Fatal("lectern retained retrieved book")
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
