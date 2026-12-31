package main

import (
	"bytes"
	"net"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/protocol"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func inventorySnapshotFromPacket(t *testing.T, packet protocol.Packet) *world.PlayerSaveData {
	t.Helper()
	var encoded bytes.Buffer
	if err := protocol.SendPacket(&encoded, packet); err != nil {
		t.Fatalf("encode response packet: %v", err)
	}
	raw, err := protocol.ReadRawPacket(&encoded)
	if err != nil {
		t.Fatalf("read response packet: %v", err)
	}
	if raw.ID != 0x35 {
		t.Fatalf("response packet id = %#x, want 0x35", raw.ID)
	}
	var snapshot protocol.PlayerInventorySnapshotPacket
	if err := snapshot.Decode(raw.Reader()); err != nil {
		t.Fatalf("decode response packet: %v", err)
	}
	saved, err := world.DecodePlayerSaveData(snapshot.Data)
	if err != nil {
		t.Fatalf("decode player inventory snapshot: %v", err)
	}
	return saved
}

func TestSessionInventoryClickMutatesAuthoritativelyAndReturnsCursor(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("inventory-wire", [16]byte{51}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 12}
	player.Inventory.Slots[1] = inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 7}
	server := &Server{simEngine: engine}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID, outbound: make(chan protocol.Packet, 4), done: make(chan struct{})}

	click := &protocol.InventoryClickIntentPacket{Sequence: 1, Slot: 0, Button: 1}
	var payload bytes.Buffer
	if err := click.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: click.PacketID(), Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle click: %v", err)
	}
	response := <-session.outbound
	snapshot := response.(*protocol.PlayerInventorySnapshotPacket)
	if snapshot.Sequence != 1 {
		t.Fatalf("snapshot sequence = %d, want 1", snapshot.Sequence)
	}
	saved := inventorySnapshotFromPacket(t, response)
	if !player.Inventory.Slots[0].IsEmpty() || player.Inventory.Slots[1].ItemID != inventory.ItemDirt || player.Inventory.Slots[1].Count != 7 {
		t.Fatalf("server inventory after click = slot0 %+v, slot1 %+v", player.Inventory.Slots[0], player.Inventory.Slots[1])
	}
	if got := findSavedSlot(saved.Inventory, -107); got.ItemID != inventory.ItemStone || got.Count != 12 {
		t.Fatalf("snapshot cursor stack = %+v, want stone x12", got)
	}

	// A replayed sequence must return the current snapshot without applying the
	// second claimed click.
	duplicate := &protocol.InventoryClickIntentPacket{Sequence: 1, Slot: 1, Button: 1}
	payload.Reset()
	if err := duplicate.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: duplicate.PacketID(), Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle duplicate click: %v", err)
	}
	replayed := <-session.outbound
	if got := inventorySnapshotFromPacket(t, replayed); findSavedSlot(got.Inventory, 1).ItemID != inventory.ItemDirt {
		t.Fatalf("replayed click changed slot1: %+v", findSavedSlot(got.Inventory, 1))
	}
	if got := replayed.(*protocol.PlayerInventorySnapshotPacket).Sequence; got != 1 {
		t.Fatalf("replay snapshot sequence = %d, want 1", got)
	}

	place := &protocol.InventoryClickIntentPacket{Sequence: 2, Slot: 2, Button: 1}
	payload.Reset()
	if err := place.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: place.PacketID(), Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle place click: %v", err)
	}
	if got := findSavedSlot(inventorySnapshotFromPacket(t, <-session.outbound).Inventory, 2); got.ItemID != inventory.ItemStone || got.Count != 12 {
		t.Fatalf("placed stack in slot2 = %+v, want stone x12", got)
	}

	split := &protocol.InventoryClickIntentPacket{Sequence: 3, Slot: 1, Button: 2}
	payload.Reset()
	if err := split.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: split.PacketID(), Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle split click: %v", err)
	}
	snapshotAfterSplit := inventorySnapshotFromPacket(t, <-session.outbound)
	if got := findSavedSlot(snapshotAfterSplit.Inventory, -107); got.ItemID != inventory.ItemDirt || got.Count != 4 {
		t.Fatalf("split cursor = %+v, want dirt x4", got)
	}
	if got := findSavedSlot(snapshotAfterSplit.Inventory, 1); got.ItemID != inventory.ItemDirt || got.Count != 3 {
		t.Fatalf("split source = %+v, want dirt x3", got)
	}

	shift := &protocol.InventoryClickIntentPacket{Sequence: 4, Slot: 1, Button: 1, Shift: true}
	payload.Reset()
	if err := shift.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: shift.PacketID(), Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle shift click: %v", err)
	}
	snapshotAfterShift := inventorySnapshotFromPacket(t, <-session.outbound)
	if got := findSavedSlot(snapshotAfterShift.Inventory, 9); got.ItemID != inventory.ItemDirt || got.Count != 3 {
		t.Fatalf("shift destination = %+v, want dirt x3 in main inventory", got)
	}
	if got := findSavedSlot(snapshotAfterShift.Inventory, -107); got.ItemID != inventory.ItemDirt || got.Count != 4 {
		t.Fatalf("shift cursor changed = %+v, want dirt x4", got)
	}
}

func TestSessionRejectedInventoryClickReturnsCurrentInventoryAndCursor(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("creative-inventory-reject", [16]byte{52}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.GameMode = 1
	player.Inventory.Slots[4] = inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 3}
	session := &ClientSession{
		server: &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}, state: protocol.StatePlay, playerID: player.ID,
		cursorItem: inventory.ItemStack{ItemID: inventory.ItemApple, Count: 2},
		outbound:   make(chan protocol.Packet, 1), done: make(chan struct{}),
	}
	intent := &protocol.InventoryClickIntentPacket{Sequence: 1, Slot: 4, Button: 1, Shift: true}
	if err := session.handleInventoryClick(intent); err != nil {
		t.Fatalf("handle rejected click: %v", err)
	}
	saved := inventorySnapshotFromPacket(t, <-session.outbound)
	if got := findSavedSlot(saved.Inventory, 4); got.ItemID != inventory.ItemDirt || got.Count != 3 {
		t.Fatalf("rejected click changed inventory slot: %+v", got)
	}
	if got := findSavedSlot(saved.Inventory, -107); got.ItemID != inventory.ItemApple || got.Count != 2 {
		t.Fatalf("rejected click cursor snapshot = %+v, want apple x2", got)
	}
	if session.inventorySequence != 1 {
		t.Fatalf("sequence after rejected operation = %d, want 1", session.inventorySequence)
	}
}

func TestSessionCloseReturnsCarriedStackBeforePersistingPlayer(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create player save storage: %v", err)
	}
	defer storage.Close()
	engine := sim.NewEngine()
	player := engine.AddPlayer("inventory-disconnect", [16]byte{61}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 12}
	server := &Server{simEngine: engine, saveManager: storage}
	clientConn, peerConn := net.Pipe()
	defer peerConn.Close()
	session := &ClientSession{
		server: server, state: protocol.StatePlay, playerID: player.ID, uuid: [16]byte{61}, conn: clientConn,
		cursorItem: inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 5},
		outbound:   make(chan protocol.Packet, 1), done: make(chan struct{}),
	}
	session.Close()

	saved, err := storage.LoadPlayer([16]byte{61})
	if err != nil {
		t.Fatalf("load disconnected player: %v", err)
	}
	if got := findSavedSlot(saved.Inventory, 0); got.ItemID != inventory.ItemStone || got.Count != 12 {
		t.Fatalf("original inventory stack changed during disconnect: %+v", got)
	}
	if got := findSavedSlot(saved.Inventory, 1); got.ItemID != inventory.ItemDirt || got.Count != 5 {
		t.Fatalf("carried cursor stack was not persisted: %+v", got)
	}
}

func TestSessionInventoryMoveEnablesAuthoritativeBlockPlacement(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("inventory-place", [16]byte{62}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.Inventory.Slots[9] = inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 3}
	if !engine.SetBlockChecked(9, 64, 8, inventory.ItemStone) {
		t.Fatal("place support stone failed")
	}
	session := &ClientSession{
		server: &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}, state: protocol.StatePlay, playerID: player.ID,
		outbound: make(chan protocol.Packet, 1), done: make(chan struct{}),
	}
	move := &protocol.InventoryClickIntentPacket{Sequence: 1, Slot: 9, Button: 1, Shift: true}
	var payload bytes.Buffer
	if err := move.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: move.PacketID(), Data: payload.Bytes()}); err != nil {
		t.Fatalf("move dirt into selected hotbar: %v", err)
	}
	<-session.outbound // consume authoritative inventory acknowledgement

	place := &protocol.BlockPlaceIntentPacket{X: 9, Y: 65, Z: 8, BlockState: inventory.ItemDirt, FaceY: 1}
	payload.Reset()
	if err := place.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: place.PacketID(), Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle authoritative block placement: %v", err)
	}
	if got := engine.GetBlock(9, 65, 8); got != inventory.ItemDirt {
		t.Fatalf("placed block state = %d, want dirt after server inventory move", got)
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 2}) {
		t.Fatalf("selected stack after placement = %+v, want 2 dirt", got)
	}
}

func TestSessionCreativeCatalogPickUsesAuthoritativeGameModeAndReturnsCursor(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("creative-catalog-pick", [16]byte{63}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.GameMode = 1
	session := &ClientSession{
		server: &Server{simEngine: engine}, state: protocol.StatePlay, playerID: player.ID,
		outbound: make(chan protocol.Packet, 2), done: make(chan struct{}),
	}
	intent := &protocol.CreativeCatalogPickIntentPacket{Sequence: 1, ItemID: inventory.ItemDirt, Button: 1}
	var payload bytes.Buffer
	if err := intent.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: intent.PacketID(), Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle creative catalog pick: %v", err)
	}
	response := <-session.outbound
	snapshot := response.(*protocol.PlayerInventorySnapshotPacket)
	if snapshot.Sequence != 1 {
		t.Fatalf("snapshot sequence = %d, want 1", snapshot.Sequence)
	}
	if got := findSavedSlot(inventorySnapshotFromPacket(t, response).Inventory, -107); got.ItemID != inventory.ItemDirt || got.Count != inventory.GetMaxStackSize(inventory.ItemDirt) {
		t.Fatalf("left-click creative cursor = %+v, want full dirt stack", got)
	}
	if session.cursorItem.ItemID != inventory.ItemDirt || session.cursorItem.Count != 64 {
		t.Fatalf("authoritative session cursor = %+v, want dirt x64", session.cursorItem)
	}

	// A right-click pick uses the same registered catalog item but yields one.
	intent = &protocol.CreativeCatalogPickIntentPacket{Sequence: 2, ItemID: inventory.ItemDirt, Button: 2}
	payload.Reset()
	if err := intent.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: intent.PacketID(), Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle single-item creative pick: %v", err)
	}
	if got := findSavedSlot(inventorySnapshotFromPacket(t, <-session.outbound).Inventory, -107); got.ItemID != inventory.ItemDirt || got.Count != 1 {
		t.Fatalf("right-click creative cursor = %+v, want dirt x1", got)
	}
}

func TestSessionShiftCreativeCatalogPickAddsInventoryWithoutChangingCursor(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("creative-catalog-shift-pick", [16]byte{92}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.GameMode = 1
	session := &ClientSession{
		server: &Server{simEngine: engine}, state: protocol.StatePlay, playerID: player.ID,
		cursorItem: inventory.ItemStack{ItemID: inventory.ItemApple, Count: 2},
		outbound:   make(chan protocol.Packet, 1), done: make(chan struct{}),
	}
	intent := &protocol.CreativeCatalogPickIntentPacket{Sequence: 1, ItemID: inventory.ItemDirt, Button: 1, Shift: true}
	var payload bytes.Buffer
	if err := intent.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: intent.PacketID(), Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle shift creative catalog pick: %v", err)
	}
	snapshot := inventorySnapshotFromPacket(t, <-session.outbound)
	if got := findSavedSlot(snapshot.Inventory, 0); got.ItemID != inventory.ItemDirt || got.Count != 64 {
		t.Fatalf("shift pick inventory slot 0 = %+v, want dirt x64", got)
	}
	if got := findSavedSlot(snapshot.Inventory, -107); got.ItemID != inventory.ItemApple || got.Count != 2 {
		t.Fatalf("shift pick cursor = %+v, want apple x2", got)
	}
	if session.cursorItem != (inventory.ItemStack{ItemID: inventory.ItemApple, Count: 2}) {
		t.Fatalf("shift pick changed session cursor: %+v", session.cursorItem)
	}
}

func TestSessionCreativeCatalogPickRejectsNonCreativeAndUnknownItems(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("creative-catalog-pick-reject", [16]byte{64}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.GameMode = 0
	session := &ClientSession{
		server: &Server{simEngine: engine}, state: protocol.StatePlay, playerID: player.ID,
		cursorItem: inventory.ItemStack{ItemID: inventory.ItemApple, Count: 2},
		outbound:   make(chan protocol.Packet, 2), done: make(chan struct{}),
	}
	for index, intent := range []*protocol.CreativeCatalogPickIntentPacket{
		{Sequence: 1, ItemID: inventory.ItemDirt, Button: 1},
		{Sequence: 2, ItemID: 2_000_000_000, Button: 1},
	} {
		var payload bytes.Buffer
		if err := intent.Encode(&payload); err != nil {
			t.Fatal(err)
		}
		if err := session.handlePacket(&protocol.RawPacket{ID: intent.PacketID(), Data: payload.Bytes()}); err != nil {
			t.Fatalf("handle rejected creative pick %d: %v", index, err)
		}
		snapshot := inventorySnapshotFromPacket(t, <-session.outbound)
		if got := findSavedSlot(snapshot.Inventory, -107); got.ItemID != inventory.ItemApple || got.Count != 2 {
			t.Fatalf("rejected creative pick %d changed cursor to %+v", index, got)
		}
	}
	if session.cursorItem.ItemID != inventory.ItemApple || session.cursorItem.Count != 2 {
		t.Fatalf("rejected picks changed authoritative cursor: %+v", session.cursorItem)
	}
}

func TestSessionCreativePowderSnowCatalogPickToHotbarEnablesBucketUse(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	player := engine.AddPlayer("creative-powder-snow", [16]byte{65}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.GameMode = 1
	clicked := world.BlockPos{X: 9, Y: 64, Z: 8}
	if !engine.SetBlockChecked(clicked.X, clicked.Y, clicked.Z, inventory.ItemStone) {
		t.Fatal("place clicked stone failed")
	}
	session := &ClientSession{
		server: &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)},
		state:  protocol.StatePlay, playerID: player.ID,
		outbound: make(chan protocol.Packet, 4), done: make(chan struct{}),
	}
	var payload bytes.Buffer
	pick := &protocol.CreativeCatalogPickIntentPacket{Sequence: 1, ItemID: inventory.ItemPowderSnowBucket, Button: 1}
	if err := pick.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: pick.PacketID(), Data: payload.Bytes()}); err != nil {
		t.Fatalf("pick powder snow bucket from creative catalog: %v", err)
	}
	if got := findSavedSlot(inventorySnapshotFromPacket(t, <-session.outbound).Inventory, -107); got.ItemID != inventory.ItemPowderSnowBucket || got.Count != 1 {
		t.Fatalf("creative pick cursor = %+v, want powder snow bucket", got)
	}

	put := &protocol.InventoryClickIntentPacket{Sequence: 2, Slot: 0, Button: 1}
	payload.Reset()
	if err := put.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: put.PacketID(), Data: payload.Bytes()}); err != nil {
		t.Fatalf("put powder snow bucket in hotbar: %v", err)
	}
	_ = <-session.outbound
	if got := engine.PlayerSelectedItemID(player.ID); got != inventory.ItemPowderSnowBucket {
		t.Fatalf("authoritative selected item after creative hotbar click = %d, want powder snow bucket", got)
	}

	use := &protocol.BlockUseIntentPacket{
		X: clicked.X, Y: clicked.Y, Z: clicked.Z, Action: protocol.BlockUsePowderSnowBucket, FaceY: 1,
	}
	payload.Reset()
	if err := use.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: use.PacketID(), Data: payload.Bytes()}); err != nil {
		t.Fatalf("use authoritative powder snow bucket: %v", err)
	}
	if got := engine.GetBlock(clicked.X, clicked.Y+1, clicked.Z); got != inventory.ItemPowderSnow {
		t.Fatalf("server placed block = %d, want powder snow", got)
	}
}

func findSavedSlot(stacks []world.SavedItemStack, slot int) world.SavedItemStack {
	for _, stack := range stacks {
		if stack.Slot == slot {
			return stack
		}
	}
	return world.SavedItemStack{}
}
