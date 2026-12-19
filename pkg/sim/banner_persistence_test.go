package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestBannerPatternsPersistWithPlacedBannerAndClearWhenRemoved(t *testing.T) {
	pos := world.BlockPos{X: -3, Y: 72, Z: 5}
	engine := NewEngine()
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.ColoredBannerBlockState(inventory.FirstColoredBannerItem+4, 7, false, 0))
	components := nbt.NewCompound()
	pattern := nbt.NewCompound()
	pattern.Put("pattern", &nbt.StringTag{Value: "minecraft:stripe_bottom"})
	pattern.Put("color", &nbt.StringTag{Value: "red"})
	components.Put("minecraft:banner_patterns", &nbt.ListTag{ElementType: nbt.TagCompound, Elements: []nbt.Tag{pattern}})
	if err := engine.SetBannerPatterns(pos, components); err != nil {
		t.Fatal(err)
	}

	chunkPos := pos.ToChunkPos()
	reloadedChunk, err := world.ChunkFromNBT(engine.World[chunkPos].ToNBT())
	if err != nil {
		t.Fatalf("reload chunk NBT: %v", err)
	}
	reloaded := NewEngine()
	reloaded.LoadChunk(chunkPos, reloadedChunk)
	got, err := reloaded.BannerPatterns(pos)
	if err != nil || len(got) != 1 || got[0] != (inventory.BannerPattern{Pattern: "minecraft:stripe_bottom", Color: "red"}) {
		t.Fatalf("restored patterns=%+v err=%v", got, err)
	}

	reloaded.SetBlock(pos.X, pos.Y, pos.Z, inventory.ItemAir)
	entities, err := reloaded.World[chunkPos].BlockEntities()
	if err != nil || len(entities) != 0 {
		t.Fatalf("banner block entity remained after removal: count=%d err=%v", len(entities), err)
	}
}

func TestBannerPatternsRejectInvalidDataWithoutReplacingStoredEntity(t *testing.T) {
	pos := world.BlockPos{X: 2, Y: 68, Z: 2}
	engine := NewEngine()
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.ColoredBannerBlockState(inventory.FirstColoredBannerItem, 0, false, 0))
	good := nbt.NewCompound()
	entry := nbt.NewCompound()
	entry.Put("pattern", &nbt.StringTag{Value: "minecraft:cross"})
	entry.Put("color", &nbt.StringTag{Value: "blue"})
	good.Put("minecraft:banner_patterns", &nbt.ListTag{ElementType: nbt.TagCompound, Elements: []nbt.Tag{entry}})
	if err := engine.SetBannerPatterns(pos, good); err != nil {
		t.Fatal(err)
	}
	bad := nbt.NewCompound()
	bad.Put("minecraft:banner_patterns", &nbt.StringTag{Value: "corrupt"})
	if err := engine.SetBannerPatterns(pos, bad); err == nil {
		t.Fatal("expected malformed pattern component to be rejected")
	}
	got, err := engine.BannerPatterns(pos)
	if err != nil || len(got) != 1 || got[0].Pattern != "minecraft:cross" || got[0].Color != "blue" {
		t.Fatalf("invalid update changed stored pattern: %+v err=%v", got, err)
	}
}
