package world

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/nbt"
)

type unsupportedExtraNBTTag struct{}

func (unsupportedExtraNBTTag) Type() nbt.TagType { return nbt.TagEnd }

func TestChunkExtraNBTRoundTripIsDetachedAndProtectsReservedFields(t *testing.T) {
	chunk := NewChunk(ChunkPos{X: -2, Z: 7})
	entry := nbt.NewCompound()
	entry.Put("value", &nbt.IntTag{Value: 42})
	input := &nbt.ListTag{ElementType: nbt.TagCompound, Elements: []nbt.Tag{entry}}
	if err := chunk.SetExtraNBT("MinecraftGoTestData", input); err != nil {
		t.Fatalf("set extra NBT: %v", err)
	}
	entry.Put("value", &nbt.IntTag{Value: 99})

	stored, found, err := chunk.ExtraNBT("MinecraftGoTestData")
	if err != nil || !found {
		t.Fatalf("read extra NBT: found=%v err=%v", found, err)
	}
	list := stored.(*nbt.ListTag)
	storedEntry := list.Elements[0].(*nbt.CompoundTag)
	if got := storedEntry.Get("value").(*nbt.IntTag).Value; got != 42 {
		t.Fatalf("stored value changed through input alias: %d", got)
	}
	storedEntry.Put("value", &nbt.IntTag{Value: 17})

	reloaded, err := ChunkFromNBT(chunk.ToNBT())
	if err != nil {
		t.Fatalf("chunk NBT round trip: %v", err)
	}
	result, found, err := reloaded.ExtraNBT("MinecraftGoTestData")
	if err != nil || !found {
		t.Fatalf("read round-tripped NBT: found=%v err=%v", found, err)
	}
	if got := result.(*nbt.ListTag).Elements[0].(*nbt.CompoundTag).Get("value").(*nbt.IntTag).Value; got != 42 {
		t.Fatalf("stored value changed through output alias: %d", got)
	}
	if err := chunk.SetExtraNBT("sections", &nbt.ListTag{}); err == nil {
		t.Fatal("allowed replacing reserved sections field")
	}
	if err := chunk.SetExtraNBT("MinecraftGoInvalid", unsupportedExtraNBTTag{}); err == nil {
		t.Fatal("accepted unsupported NBT tag type")
	}
	if _, found, err := chunk.ExtraNBT("MinecraftGoInvalid"); err != nil || found {
		t.Fatalf("failed update partially modified chunk metadata: found=%v err=%v", found, err)
	}
	if err := chunk.SetExtraNBT("MinecraftGoTestData", nil); err != nil {
		t.Fatalf("remove extra NBT: %v", err)
	}
	if _, found, err := chunk.ExtraNBT("MinecraftGoTestData"); err != nil || found {
		t.Fatalf("extra NBT remained after removal: found=%v err=%v", found, err)
	}
}
