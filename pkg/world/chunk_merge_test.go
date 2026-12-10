package world

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/nbt"
)

func TestMergePreservedChunkMetadataCopiesRootAndSectionData(t *testing.T) {
	pos := ChunkPos{}
	source := NewChunk(pos)
	source.SetBiome(1, 64, 1, 7)
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: "minecraft:chest"})
	entity.Put("x", &nbt.IntTag{Value: 1})
	entity.Put("y", &nbt.IntTag{Value: 64})
	entity.Put("z", &nbt.IntTag{Value: 1})
	entity.Put("CustomName", &nbt.StringTag{Value: "must survive regeneration"})
	if err := source.SetBlockEntities([]*nbt.CompoundTag{entity}); err != nil {
		t.Fatal(err)
	}

	candidate := NewChunk(pos)
	if err := candidate.MergePreservedMetadataFrom(source); err != nil {
		t.Fatalf("merge metadata: %v", err)
	}
	if got := candidate.GetBiome(1, 64, 1); got != 7 {
		t.Fatalf("merged biome=%d, want 7", got)
	}
	entities, err := candidate.BlockEntities()
	if err != nil || len(entities) != 1 {
		t.Fatalf("merged block entities=%v, error=%v", entities, err)
	}
	name, ok := entities[0].Get("CustomName").(*nbt.StringTag)
	if !ok || name.Value != "must survive regeneration" {
		t.Fatalf("opaque block entity field=%v, want preserved custom name", entities[0].Get("CustomName"))
	}
	name.Value = "mutated copy"
	entities[0].Put("CustomName", name)
	sourceEntities, err := source.BlockEntities()
	if err != nil || len(sourceEntities) != 1 {
		t.Fatalf("source block entities=%v, error=%v", sourceEntities, err)
	}
	sourceName, _ := sourceEntities[0].Get("CustomName").(*nbt.StringTag)
	if sourceName.Value != "must survive regeneration" {
		t.Fatal("metadata merge shares mutable NBT with source chunk")
	}
}
