package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLecternReaderModalOpensPagesAndSavesCurrentPage(t *testing.T) {
	engine := sim.NewEngine()
	pos := world.BlockPos{X: 2, Y: 64, Z: 2}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.LecternBlockState(inventory.LecternFacingNorth)) {
		t.Fatal("place lectern")
	}
	player := engine.AddPlayer("lectern-ui", [16]byte{7}, sim.Vec3{X: 4, Y: 66, Z: 4})
	content := nbt.NewCompound()
	content.Put("pages", &nbt.ListTag{ElementType: nbt.TagString, Elements: []nbt.Tag{
		&nbt.StringTag{Value: "one"}, &nbt.StringTag{Value: "two"}, &nbt.StringTag{Value: "three"},
	}})
	components := nbt.NewCompound()
	components.Put("minecraft:written_book_content", content)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWrittenBook, Count: 1, Components: components}
	client := &Client{engine: engine, player: player}

	if !client.interactWithLectern(pos) || !client.lecternBookOpen || client.lecternBookPage != 0 || len(client.lecternBookPages) != 3 {
		t.Fatalf("reader state after opening=%+v", client)
	}
	client.stepLecternBookPage(2)
	if client.lecternBookPage != 2 {
		t.Fatalf("reader page after next=%d, want 2", client.lecternBookPage)
	}
	client.stepLecternBookPage(2)
	if client.lecternBookPage != 2 {
		t.Fatalf("reader advanced beyond last page: %d", client.lecternBookPage)
	}
	client.closeLecternBook()
	if client.lecternBookOpen || engine.ChestSnapshot(pos).LecternPage != 2 {
		t.Fatalf("close did not save page: open=%t page=%d", client.lecternBookOpen, engine.ChestSnapshot(pos).LecternPage)
	}
}
