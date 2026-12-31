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
	snapshot := reloaded.SnapshotSectionBlocks(-16, 64, 0)
	if got := snapshot.BannerPatternsAt(pos.X, pos.Y, pos.Z); len(got) != 1 || got[0] != (inventory.BannerPattern{Pattern: "stripe_bottom", Color: "red"}) {
		t.Fatalf("mesh snapshot banner patterns=%+v", got)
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

func TestBannerCustomNameReadFromPlacedBlockEntity(t *testing.T) {
	pos := world.BlockPos{X: 6, Y: 70, Z: -2}
	engine := NewEngine()
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.ColoredBannerBlockState(inventory.FirstColoredBannerItem+3, 0, false, 0))
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: "minecraft:banner"})
	entity.Put("x", &nbt.IntTag{Value: pos.X})
	entity.Put("y", &nbt.IntTag{Value: pos.Y})
	entity.Put("z", &nbt.IntTag{Value: pos.Z})
	entity.Put("CustomName", &nbt.StringTag{Value: `{"text":"Home"}`})
	if err := engine.World[pos.ToChunkPos()].SetBlockEntities([]*nbt.CompoundTag{entity}); err != nil {
		t.Fatal(err)
	}
	got, err := engine.BannerCustomNameInDimension(0, pos)
	if err != nil || got != `{"text":"Home"}` {
		t.Fatalf("banner custom name=%q err=%v", got, err)
	}
	unnamed := world.BlockPos{X: pos.X + 1, Y: pos.Y, Z: pos.Z}
	engine.SetBlock(unnamed.X, unnamed.Y, unnamed.Z, inventory.ColoredBannerBlockState(inventory.FirstColoredBannerItem, 0, false, 0))
	if got, err := engine.BannerCustomNameInDimension(0, unnamed); err != nil || got != "" {
		t.Fatalf("unnamed banner custom name=%q err=%v", got, err)
	}
}

func TestBreakingDecoratedBannerKeepsPatternsInCollectedAndDroppedItems(t *testing.T) {
	newEngine := func() (*Engine, *PlayerEntity, world.BlockPos, int32) {
		engine := NewEngine()
		engine.LoadChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
		player := engine.AddPlayer("Builder", [16]byte{}, Vec3{X: 2.5, Y: 64, Z: 2.5})
		pos := world.BlockPos{X: 8, Y: 64, Z: 8}
		banner := inventory.FirstColoredBannerItem + 5
		engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.ColoredBannerBlockState(banner, 0, false, 0))
		components := nbt.NewCompound()
		entry := nbt.NewCompound()
		entry.Put("pattern", &nbt.StringTag{Value: "minecraft:flower"})
		entry.Put("color", &nbt.StringTag{Value: "blue"})
		components.Put("minecraft:banner_patterns", &nbt.ListTag{ElementType: nbt.TagCompound, Elements: []nbt.Tag{entry}})
		if err := engine.SetBannerPatterns(pos, components); err != nil {
			t.Fatal(err)
		}
		return engine, player, pos, banner
	}

	t.Run("collected", func(t *testing.T) {
		engine, player, pos, banner := newEngine()
		if got := engine.BreakBlock(player.ID, pos); got != banner {
			t.Fatalf("break returned item %d, want %d", got, banner)
		}
		for _, stack := range player.Inventory.Slots {
			if stack.ItemID != banner || stack.Count < 1 {
				continue
			}
			patterns, valid := inventory.BannerPatterns(stack.Components)
			if !valid || len(patterns) != 1 || patterns[0] != (inventory.BannerPattern{Pattern: "flower", Color: "blue"}) {
				t.Fatalf("collected banner lost its pattern: %+v valid=%t", patterns, valid)
			}
			return
		}
		t.Fatal("broken banner was not collected")
	})

	t.Run("physical drop", func(t *testing.T) {
		engine, player, pos, banner := newEngine()
		if got, ok := engine.BreakBlockWithTool(player.ID, pos, inventory.ItemShears); !ok || got != banner {
			t.Fatalf("break with tool returned %d,%t, want %d,true", got, ok, banner)
		}
		for _, drop := range engine.GetItemDrops() {
			if drop.ItemID != banner {
				continue
			}
			patterns, valid := inventory.BannerPatterns(drop.Components)
			if !valid || len(patterns) != 1 || patterns[0] != (inventory.BannerPattern{Pattern: "flower", Color: "blue"}) {
				t.Fatalf("dropped banner lost its pattern: %+v valid=%t", patterns, valid)
			}
			return
		}
		t.Fatal("broken banner did not create a physical drop")
	})
}
