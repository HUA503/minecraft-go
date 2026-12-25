package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestPlaceAndBreakPaintingUsesHangingEntityStateAndDrop(t *testing.T) {
	e := NewEngine()
	p := e.AddPlayer("painting", [16]byte{}, Vec3{X: 8.5, Y: 64, Z: 8.5})
	position := world.BlockPos{X: 8, Y: 64, Z: 8}
	e.SetBlock(8, 64, 7, inventory.ItemStone)
	p.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemPainting, Count: 2}
	if !e.PlacePainting(p.ID, position, 0) {
		t.Fatal("could not place painting on a solid wall")
	}
	if got := p.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("painting stack after survival placement = %d, want 1", got)
	}
	frames := e.GetItemFrames()
	if len(frames) != 1 || !frames[0].Painting || frames[0].Glow || frames[0].Position != position || frames[0].Facing != 0 {
		t.Fatalf("placed painting state = %+v", frames)
	}
	if e.RotateItemFrame(position, 0) || e.SetItemFrameItem(position, 0, inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 1}) {
		t.Fatal("painting accepted item-frame-only interaction")
	}
	if !e.BreakItemFrame(p.ID, position, 0) {
		t.Fatal("could not break painting")
	}
	found := false
	for _, drop := range e.GetItemDrops() {
		if drop.ItemID == inventory.ItemPainting && drop.Count == 1 {
			found = true
		}
	}
	if !found {
		t.Fatal("breaking the painting did not drop one painting item")
	}
}

func TestPaintingNBTAndChunkRestorePreserveKebabVariant(t *testing.T) {
	frame := ItemFrameEntity{Position: world.BlockPos{X: 7, Y: 64, Z: 7}, Facing: 2, Painting: true}
	encoded, err := itemFrameEntityNBT(frame)
	if err != nil {
		t.Fatal(err)
	}
	if id := encoded.Get("id").(*nbt.StringTag).Value; id != "minecraft:painting" {
		t.Fatalf("painting NBT id = %q", id)
	}
	if variant := encoded.Get("variant").(*nbt.StringTag).Value; variant != "minecraft:kebab" {
		t.Fatalf("painting NBT variant = %q", variant)
	}
	decoded, isPainting, err := parseItemFrameEntity(encoded)
	if err != nil || !isPainting || decoded != frame {
		t.Fatalf("painting NBT round trip = %+v, recognized=%v, err=%v", decoded, isPainting, err)
	}
	chunk := world.NewChunk(world.ChunkPos{X: 0, Z: 0})
	if err := chunk.SetEntities([]*nbt.CompoundTag{encoded}); err != nil {
		t.Fatal(err)
	}
	e := NewEngine()
	e.mu.Lock()
	if err := e.restoreItemFramesFromChunkLocked(0, chunk); err != nil {
		e.mu.Unlock()
		t.Fatal(err)
	}
	e.mu.Unlock()
	frames := e.GetItemFrames()
	if len(frames) != 1 || frames[0] != frame {
		t.Fatalf("restored painting = %+v", frames)
	}
}

func TestPaintingRejectsFloorCeilingAndUnsupportedVariant(t *testing.T) {
	e := NewEngine()
	p := e.AddPlayer("painting", [16]byte{}, Vec3{X: 8.5, Y: 64, Z: 8.5})
	position := world.BlockPos{X: 8, Y: 64, Z: 8}
	e.SetBlock(8, 64, 8, inventory.ItemStone)
	for _, facing := range []uint8{4, 5} {
		p.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemPainting, Count: 1}
		if e.PlacePainting(p.ID, position, facing) {
			t.Fatalf("placed painting on vertical face %d", facing)
		}
	}
	frame := ItemFrameEntity{Position: position, Facing: 0, Painting: true}
	encoded, err := itemFrameEntityNBT(frame)
	if err != nil {
		t.Fatal(err)
	}
	encoded.Put("variant", &nbt.StringTag{Value: "minecraft:donkey_kong"})
	if _, recognized, err := parseItemFrameEntity(encoded); !recognized || err == nil {
		t.Fatalf("unsupported painting variant accepted: recognized=%v err=%v", recognized, err)
	}
}
