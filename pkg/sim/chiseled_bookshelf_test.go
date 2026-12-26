package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestChiseledBookshelfInsertRemoveAndComparatorSignal(t *testing.T) {
	e := NewEngine()
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ChiseledBookshelfBlockState(1, 0)) {
		t.Fatal("place bookshelf")
	}
	player := e.AddPlayer("bookshelf-test", [16]byte{1}, Vec3{X: 12, Y: 66, Z: 12})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBook, Count: 2}
	if !e.UseChiseledBookshelfSlot(player.ID, pos, 4) {
		t.Fatal("insert book")
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("held book count=%d, want 1", got)
	}
	shelf := e.ChestSnapshot(pos)
	if shelf.Slots[4] != (inventory.ItemStack{ItemID: inventory.ItemBook, Count: 1}) || shelf.LastInteractedSlot != 4 {
		t.Fatalf("shelf after insert = %+v", shelf)
	}
	if _, mask, ok := inventory.ChiseledBookshelfStateProperties(e.GetBlock(pos.X, pos.Y, pos.Z)); !ok || mask != 1<<4 {
		t.Fatalf("occupied mask=%06b ok=%t", mask, ok)
	}
	e.mu.Lock()
	strength := e.comparatorInputPowerLocked(pos, world.BlockPos{}, true)
	e.mu.Unlock()
	if strength != 5 {
		t.Fatalf("comparator signal=%d, want 5 for slot 4", strength)
	}
	if !e.UseChiseledBookshelfSlot(player.ID, pos, 4) {
		t.Fatal("remove book")
	}
	if got := player.Inventory.Slots[0].Count; got != 2 {
		t.Fatalf("returned book count=%d, want 2", got)
	}
	shelf = e.ChestSnapshot(pos)
	if !shelf.Slots[4].IsEmpty() || shelf.LastInteractedSlot != 4 {
		t.Fatalf("shelf after remove = %+v", shelf)
	}
}

func TestChiseledBookshelfBlockEntitySnapshotRoundTrip(t *testing.T) {
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	source := NewEngine()
	if !source.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ChiseledBookshelfBlockState(2, 0)) {
		t.Fatal("place source bookshelf")
	}
	player := source.AddPlayer("bookshelf-sync", [16]byte{19}, Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWrittenBook, Count: 1}
	if !source.UseChiseledBookshelfSlot(player.ID, pos, 3) {
		t.Fatal("insert source book")
	}
	snapshot, err := source.ChestBlockEntitySnapshot(pos)
	if err != nil {
		t.Fatalf("create block entity snapshot: %v", err)
	}
	target := NewEngine()
	if !target.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ChiseledBookshelfBlockState(2, 0)) {
		t.Fatal("place target bookshelf")
	}
	if err := target.ApplyChestBlockEntitySnapshot(pos, snapshot); err != nil {
		t.Fatalf("apply block entity snapshot: %v", err)
	}
	got := target.ChestSnapshot(pos)
	if got.Slots[3].ItemID != inventory.ItemWrittenBook || got.Slots[3].Count != 1 || got.LastInteractedSlot != 3 {
		t.Fatalf("synced shelf = %+v, want written book in slot 3", got)
	}
	if _, mask, ok := inventory.ChiseledBookshelfStateProperties(target.GetBlock(pos.X, pos.Y, pos.Z)); !ok || mask != 1<<3 {
		t.Fatalf("synced bookshelf mask=%06b valid=%t", mask, ok)
	}
}

func TestChiseledBookshelfFailedRemovalKeepsBook(t *testing.T) {
	e := NewEngine()
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	e.SetBlock(pos.X, pos.Y, pos.Z, inventory.ChiseledBookshelfBlockState(0, 1))
	if !e.UpdateChest(pos, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		chest.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBook, Count: 1}
		return chest
	}) {
		t.Fatal("seed bookshelf")
	}
	player := e.AddPlayer("full-inventory", [16]byte{2}, Vec3{X: 12, Y: 66, Z: 12})
	for i := range player.Inventory.Slots {
		player.Inventory.Slots[i] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 64}
	}
	if e.UseChiseledBookshelfSlot(player.ID, pos, 0) {
		t.Fatal("removed book with no room in player inventory")
	}
	if got := e.ChestSnapshot(pos).Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemBook, Count: 1}) {
		t.Fatalf("book was lost: %+v", got)
	}
}

func TestChiseledBookshelfAcceptsEachVanillaBookItem(t *testing.T) {
	for _, itemID := range []int32{
		inventory.ItemBook,
		inventory.ItemWritableBook,
		inventory.ItemWrittenBook,
		inventory.ItemEnchantedBook,
	} {
		t.Run(inventory.CreativeItemDisplayName(itemID), func(t *testing.T) {
			e := NewEngine()
			pos := world.BlockPos{X: 8, Y: 64, Z: 8}
			e.SetBlock(pos.X, pos.Y, pos.Z, inventory.ChiseledBookshelfBlockState(0, 0))
			player := e.AddPlayer("book-variant", [16]byte{byte(itemID)}, Vec3{X: 12, Y: 66, Z: 12})
			player.Inventory.Slots[0] = inventory.ItemStack{ItemID: itemID, Count: 1}
			if !e.UseChiseledBookshelfSlot(player.ID, pos, 0) {
				t.Fatal("could not insert book type")
			}
			if got := e.ChestSnapshot(pos).Slots[0]; got.ItemID != itemID || got.Count != 1 {
				t.Fatalf("stored stack=%+v, want item %d x1", got, itemID)
			}
		})
	}
}

func TestChiseledBookshelfPersistsSlotsAndLastInteractedSlot(t *testing.T) {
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
	e.SetBlock(pos.X, pos.Y, pos.Z, inventory.ChiseledBookshelfBlockState(3, 0))
	player := e.AddPlayer("persist-test", [16]byte{3}, Vec3{X: 8, Y: 66, Z: 8})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWritableBook, Count: 1}
	if !e.UseChiseledBookshelfSlot(player.ID, pos, 2) {
		t.Fatal("insert writable book")
	}
	if err := e.UnloadChunk(pos.ToChunkPos()); err != nil {
		t.Fatal(err)
	}
	if _, err := e.GetChunkInDimensionWithError(0, pos.ToChunkPos()); err != nil {
		t.Fatal(err)
	}
	shelf := e.ChestSnapshot(pos)
	if shelf.LastInteractedSlot != 2 || shelf.Slots[2] != (inventory.ItemStack{ItemID: inventory.ItemWritableBook, Count: 1}) {
		t.Fatalf("restored shelf = %+v", shelf)
	}
	facing, mask, ok := inventory.ChiseledBookshelfStateProperties(e.GetBlock(pos.X, pos.Y, pos.Z))
	if !ok || facing != 3 || mask != 1<<2 {
		t.Fatalf("restored state facing=%d mask=%06b ok=%t", facing, mask, ok)
	}
}
