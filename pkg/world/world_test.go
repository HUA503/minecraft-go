package world

import (
	"bytes"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
)

func TestChunkBlockAccess(t *testing.T) {
	c := NewChunk(ChunkPos{X: 0, Z: 0})

	// Test deepslate layer at Y = -50
	c.SetBlock(5, -50, 7, 100)
	if val := c.GetBlock(5, -50, 7); val != 100 {
		t.Fatalf("deepslate block mismatch: got %d, expected 100", val)
	}

	// Test surface layer at Y = 64
	c.SetBlock(10, 64, 12, 2) // Grass
	if val := c.GetBlock(10, 64, 12); val != 2 {
		t.Fatalf("surface block mismatch: got %d, expected 2", val)
	}

	// Test sky build limit at Y = 319
	c.SetBlock(0, 319, 0, 1) // Stone
	if val := c.GetBlock(0, 319, 0); val != 1 {
		t.Fatalf("build limit block mismatch: got %d, expected 1", val)
	}

	// Test out-of-bounds Y
	if val := c.GetBlock(0, -65, 0); val != 0 {
		t.Fatalf("out of bounds below should be air (0): got %d", val)
	}
	if val := c.GetBlock(0, 320, 0); val != 0 {
		t.Fatalf("out of bounds above should be air (0): got %d", val)
	}
}

func TestChunkAndLevelUseCurrentJavaDataVersion(t *testing.T) {
	if got := NewChunk(ChunkPos{}).ToNBT().GetInt("DataVersion"); got != MinecraftDataVersion {
		t.Fatalf("chunk DataVersion = %d, want %d", got, MinecraftDataVersion)
	}
	manager, err := NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	if err := manager.SaveLevel(&LevelData{LevelName: "data version test"}); err != nil {
		t.Fatal(err)
	}
	encoded, err := os.ReadFile(filepath.Join(manager.worldDir, "level.dat"))
	if err != nil {
		t.Fatal(err)
	}
	_, root, err := nbt.ReadGzipped(bytes.NewReader(encoded))
	if err != nil {
		t.Fatal(err)
	}
	data, ok := root.Get("Data").(*nbt.CompoundTag)
	if !ok || data.GetInt("DataVersion") != MinecraftDataVersion {
		t.Fatalf("level DataVersion = %v, want %d", data, MinecraftDataVersion)
	}
}

func TestChunkToNBTDoesNotMutateMissingSections(t *testing.T) {
	chunk := NewChunk(ChunkPos{X: 3, Z: -2})
	chunk.Sections[7] = nil
	chunk.IsDirty = false
	chunk.Revision = 19

	serialized := chunk.ToNBT()
	if chunk.Sections[7] != nil {
		t.Fatal("serialization installed an empty section into the live chunk")
	}
	if chunk.IsDirty || chunk.Revision != 19 {
		t.Fatalf("serialization changed chunk bookkeeping: dirty=%v revision=%d", chunk.IsDirty, chunk.Revision)
	}
	reloaded, err := ChunkFromNBT(serialized)
	if err != nil {
		t.Fatalf("deserialize serialized chunk: %v", err)
	}
	if got := reloaded.GetBlock(3*16, 7*16, -2*16); got != 0 {
		t.Fatalf("missing section serialized as block state %d, want air", got)
	}
}

func TestSectionNonAirCountTracksMutationAndChunkRoundTrip(t *testing.T) {
	chunk := NewChunk(ChunkPos{})
	sectionIndex := BlockPos{Y: 64}.ToSectionY()
	section := chunk.Sections[sectionIndex]
	if !section.IsEmpty() || section.NonAirCount != 0 {
		t.Fatalf("new section should be empty: count=%d", section.NonAirCount)
	}

	chunk.SetBlock(2, 64, 3, 1)
	chunk.SetBlock(4, 65, 5, 2)
	if section.IsEmpty() || section.NonAirCount != 2 {
		t.Fatalf("two placed blocks: empty=%v count=%d", section.IsEmpty(), section.NonAirCount)
	}
	chunk.SetBlock(2, 64, 3, 3)
	if section.NonAirCount != 2 {
		t.Fatalf("replacing a non-air block changed count to %d, want 2", section.NonAirCount)
	}
	chunk.SetBlock(2, 64, 3, 0)
	if section.NonAirCount != 1 {
		t.Fatalf("removing one block left count %d, want 1", section.NonAirCount)
	}

	clone := chunk.Clone()
	if got := clone.Sections[sectionIndex].NonAirCount; got != 1 {
		t.Fatalf("cloned section non-air count = %d, want 1", got)
	}
	reloaded, err := ChunkFromNBT(chunk.ToNBT())
	if err != nil {
		t.Fatalf("reload chunk: %v", err)
	}
	if got := reloaded.Sections[sectionIndex].NonAirCount; got != 1 {
		t.Fatalf("reloaded section non-air count = %d, want 1", got)
	}
}

func Test26xRedShrubRuntimeIDSurvivesChunkNBT(t *testing.T) {
	chunk := NewChunk(ChunkPos{X: 0, Z: 0})
	chunk.SetBlock(7, 64, 9, 10100)

	reloaded, err := ChunkFromNBT(chunk.ToNBT())
	if err != nil {
		t.Fatalf("decode chunk containing 26.3 red shrub: %v", err)
	}
	if got := reloaded.GetBlock(7, 64, 9); got != 10100 {
		t.Fatalf("red shrub runtime ID after chunk NBT round trip = %d, want 10100", got)
	}
}

func TestChunkUsesPalettedNBTAndRetainsLegacyReads(t *testing.T) {
	chunk := NewChunk(ChunkPos{})
	chunk.SetBlock(1, 64, 2, 1)
	chunk.SetBlock(3, 64, 2, 2)
	chunk.SetBlock(5, 64, 2, inventory.FluidBlockState(false, 5))
	chunk.SetBlock(7, 64, 2, inventory.FluidBlockState(true, 12))
	chunk.SetBiome(1, 64, 2, 4)

	root := chunk.ToNBT()
	sections := root.Get("sections").(*nbt.ListTag)
	section := sections.Elements[BlockPos{Y: 64}.ToSectionY()].(*nbt.CompoundTag)
	blocks, ok := section.Get("block_states").(*nbt.CompoundTag)
	if !ok || section.Get("BlockStates") != nil {
		t.Fatalf("block_states container missing or legacy field still emitted: %#v", section.Value)
	}
	blockPalette := blocks.Get("palette").(*nbt.ListTag)
	if blockPalette.ElementType != nbt.TagCompound || len(blockPalette.Elements) < 2 {
		t.Fatalf("block palette = %#v, want compound palette with air and used states", blockPalette)
	}
	biomes, ok := section.Get("biomes").(*nbt.CompoundTag)
	if !ok || section.Get("Biomes") != nil {
		t.Fatalf("biomes container missing or legacy field still emitted: %#v", section.Value)
	}
	if got := biomes.Get("palette").(*nbt.ListTag).ElementType; got != nbt.TagString {
		t.Fatalf("biome palette element type = %v, want strings", got)
	}

	reloaded, err := ChunkFromNBT(root)
	if err != nil {
		t.Fatalf("read modern chunk palette: %v", err)
	}
	if got := reloaded.GetBlock(1, 64, 2); got != 1 {
		t.Fatalf("first runtime block ID = %d, want 1", got)
	}
	if got := reloaded.GetBlock(3, 64, 2); got != 2 {
		t.Fatalf("second runtime block ID = %d, want 2", got)
	}
	if got := reloaded.GetBlock(5, 64, 2); got != inventory.FluidBlockState(false, 5) {
		t.Fatalf("water level after NBT round trip = %d", got)
	}
	if got := reloaded.GetBlock(7, 64, 2); got != inventory.FluidBlockState(true, 12) {
		t.Fatalf("lava level after NBT round trip = %d", got)
	}
	if got := reloaded.GetBiome(1, 64, 2); got != 4 {
		t.Fatalf("biome ID = %d, want 4", got)
	}
	if got := reloaded.Sections[BlockPos{Y: 64}.ToSectionY()].NonAirCount; got != 4 {
		t.Fatalf("decoded section non-air count = %d, want 4", got)
	}

	// Previously written project saves used PascalCase integer arrays. Keep
	// accepting those files so upgrading the save code does not lose worlds.
	legacy := NewChunk(ChunkPos{}).ToNBT()
	legacySections := legacy.Get("sections").(*nbt.ListTag)
	legacySection := legacySections.Elements[BlockPos{Y: 64}.ToSectionY()].(*nbt.CompoundTag)
	delete(legacySection.Value, "block_states")
	delete(legacySection.Value, "biomes")
	blockIDs := make([]int32, 4096)
	blockIDs[(2<<4)|1] = 1
	legacySection.Put("BlockStates", &nbt.IntArrayTag{Value: blockIDs})
	biomeIDs := make([]int32, 64)
	biomeIDs[0] = 4
	legacySection.Put("Biomes", &nbt.IntArrayTag{Value: biomeIDs})
	legacyReloaded, err := ChunkFromNBT(legacy)
	if err != nil {
		t.Fatalf("read legacy chunk arrays: %v", err)
	}
	if got := legacyReloaded.GetBlock(1, 64, 2); got != 1 {
		t.Fatalf("legacy block ID = %d, want 1", got)
	}
	if got := legacyReloaded.GetBiome(1, 64, 2); got != 4 {
		t.Fatalf("legacy biome ID = %d, want 4", got)
	}

	// Decode a vanilla-style palette entry without the project's runtime-ID
	// extension, including the current lowercase properties field.
	javaStyle := NewChunk(ChunkPos{}).ToNBT()
	javaSections := javaStyle.Get("sections").(*nbt.ListTag)
	javaSection := javaSections.Elements[BlockPos{Y: 64}.ToSectionY()].(*nbt.CompoundTag)
	state := nbt.NewCompound()
	state.Put("id", &nbt.StringTag{Value: "minecraft:oak_stairs"})
	properties := nbt.NewCompound()
	properties.Put("facing", &nbt.StringTag{Value: "west"})
	properties.Put("half", &nbt.StringTag{Value: "top"})
	properties.Put("shape", &nbt.StringTag{Value: "straight"})
	properties.Put("waterlogged", &nbt.StringTag{Value: "false"})
	state.Put("properties", properties)
	javaPalette := &nbt.ListTag{ElementType: nbt.TagCompound, Elements: []nbt.Tag{state}}
	javaBlockStates := nbt.NewCompound()
	javaBlockStates.Put("palette", javaPalette)
	javaSection.Put("block_states", javaBlockStates)
	javaReloaded, err := ChunkFromNBT(javaStyle)
	if err != nil {
		t.Fatalf("read Java-style block state properties: %v", err)
	}
	wantStair, ok := inventory.StairBlockState(inventory.FirstWoodStairItem, inventory.StairFacing(3), true)
	if !ok || javaReloaded.GetBlock(0, 64, 0) != wantStair {
		t.Fatalf("Java stair state = %d, want %d", javaReloaded.GetBlock(0, 64, 0), wantStair)
	}
}

func TestChunkNBTPreservesUnknownRootAndSectionTags(t *testing.T) {
	chunk := NewChunk(ChunkPos{X: 2, Z: -3})
	root := chunk.ToNBT()
	rootExtra := &nbt.ByteArrayTag{Value: []byte{1, 2, 3}}
	root.Put("custom_root_data", rootExtra)
	heightmaps := nbt.NewCompound()
	heightmaps.Put("custom_heightmap", &nbt.LongArrayTag{Value: []int64{7, 11}})
	root.Put("Heightmaps", heightmaps)

	sections := root.Get("sections").(*nbt.ListTag)
	sectionIndex := BlockPos{Y: 64}.ToSectionY()
	section := sections.Elements[sectionIndex].(*nbt.CompoundTag)
	sectionExtra := &nbt.ByteArrayTag{Value: []byte{4, 5, 6}}
	section.Put("BlockLight", sectionExtra)

	reloaded, err := ChunkFromNBT(root)
	if err != nil {
		t.Fatalf("load chunk with unknown NBT fields: %v", err)
	}
	// The parsed chunk must not retain aliases to a caller-owned input tree.
	rootExtra.Value[0] = 99
	sectionExtra.Value[0] = 99
	reloaded.SetBlock(33, 64, -47, 1)

	saved := reloaded.ToNBT()
	savedRootExtra, ok := saved.Get("custom_root_data").(*nbt.ByteArrayTag)
	if !ok || !bytes.Equal(savedRootExtra.Value, []byte{1, 2, 3}) {
		t.Fatalf("custom root tag after edited chunk save = %#v, want [1 2 3]", saved.Get("custom_root_data"))
	}
	savedHeightmaps, ok := saved.Get("Heightmaps").(*nbt.CompoundTag)
	if !ok || savedHeightmaps.Get("custom_heightmap").(*nbt.LongArrayTag).Value[1] != 11 {
		t.Fatalf("Heightmaps tag was not preserved: %#v", saved.Get("Heightmaps"))
	}
	savedSections := saved.Get("sections").(*nbt.ListTag)
	savedSection := savedSections.Elements[sectionIndex].(*nbt.CompoundTag)
	savedBlockLight, ok := savedSection.Get("BlockLight").(*nbt.ByteArrayTag)
	if !ok || !bytes.Equal(savedBlockLight.Value, []byte{4, 5, 6}) {
		t.Fatalf("unknown section tag after edited chunk save = %#v, want [4 5 6]", savedSection.Get("BlockLight"))
	}

	// Returned save trees are also detached, so callers cannot mutate the
	// chunk's preserved metadata by editing a serialization result.
	savedRootExtra.Value[0] = 88
	savedAgain := reloaded.ToNBT()
	if got := savedAgain.Get("custom_root_data").(*nbt.ByteArrayTag).Value[0]; got != 1 {
		t.Fatalf("mutating serialized NBT changed preserved chunk data to %d", got)
	}
}

func TestChunkBlockEntitiesUseStandardRootListAndStayDetached(t *testing.T) {
	chunk := NewChunk(ChunkPos{X: -2, Z: 3})
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: "minecraft:furnace"})
	entity.Put("x", &nbt.IntTag{Value: -17})
	entity.Put("y", &nbt.IntTag{Value: 65})
	entity.Put("z", &nbt.IntTag{Value: 49})
	entity.Put("CustomName", &nbt.StringTag{Value: "preserve me"})
	if err := chunk.SetBlockEntities([]*nbt.CompoundTag{entity}); err != nil {
		t.Fatalf("set block entities: %v", err)
	}
	entity.Put("CustomName", &nbt.StringTag{Value: "caller mutation"})

	reloaded, err := ChunkFromNBT(chunk.ToNBT())
	if err != nil {
		t.Fatalf("chunk NBT round trip: %v", err)
	}
	entities, err := reloaded.BlockEntities()
	if err != nil {
		t.Fatalf("read block entities: %v", err)
	}
	if len(entities) != 1 || entities[0].GetString("CustomName") != "preserve me" {
		t.Fatalf("block_entities after round trip = %#v", entities)
	}
	list, ok := reloaded.ToNBT().Get("block_entities").(*nbt.ListTag)
	if !ok || list.ElementType != nbt.TagCompound || len(list.Elements) != 1 {
		t.Fatalf("serialized block_entities list = %#v", list)
	}
	entities[0].Put("CustomName", &nbt.StringTag{Value: "returned mutation"})
	again, err := reloaded.BlockEntities()
	if err != nil || again[0].GetString("CustomName") != "preserve me" {
		t.Fatalf("mutating returned entity changed chunk state: %#v, err=%v", again, err)
	}

	bad := nbt.NewCompound()
	bad.Put("id", &nbt.StringTag{Value: "minecraft:furnace"})
	bad.Put("x", &nbt.IntTag{Value: 0})
	bad.Put("y", &nbt.IntTag{Value: 65})
	bad.Put("z", &nbt.IntTag{Value: 49})
	if err := chunk.SetBlockEntities([]*nbt.CompoundTag{bad}); err == nil {
		t.Fatal("accepted a block entity belonging to another chunk")
	}
}

func TestChunkCloneDetachesEntityNBTMapsForAsyncSaveSnapshots(t *testing.T) {
	chunk := NewChunk(ChunkPos{})
	blockEntity := nbt.NewCompound()
	blockEntity.Put("id", &nbt.StringTag{Value: "minecraft:chest"})
	blockEntity.Put("x", &nbt.IntTag{Value: 1})
	blockEntity.Put("y", &nbt.IntTag{Value: 64})
	blockEntity.Put("z", &nbt.IntTag{Value: 1})
	if err := chunk.SetBlockEntities([]*nbt.CompoundTag{blockEntity}); err != nil {
		t.Fatalf("set block entities: %v", err)
	}
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: "minecraft:item_frame"})
	entity.Put("Pos", &nbt.ListTag{ElementType: nbt.TagDouble, Elements: []nbt.Tag{
		&nbt.DoubleTag{Value: 1.5}, &nbt.DoubleTag{Value: 64.5}, &nbt.DoubleTag{Value: 1.5},
	}})
	if err := chunk.SetEntities([]*nbt.CompoundTag{entity}); err != nil {
		t.Fatalf("set entities: %v", err)
	}

	snapshot := chunk.Clone()
	if err := snapshot.SetBlockEntities(nil); err != nil {
		t.Fatalf("clear snapshot block entities: %v", err)
	}
	if err := snapshot.SetEntities(nil); err != nil {
		t.Fatalf("clear snapshot entities: %v", err)
	}
	blockEntities, err := chunk.BlockEntities()
	if err != nil || len(blockEntities) != 1 {
		t.Fatalf("live block entities changed after snapshot edit: count=%d err=%v", len(blockEntities), err)
	}
	entities, err := chunk.Entities()
	if err != nil || len(entities) != 1 {
		t.Fatalf("live entities changed after snapshot edit: count=%d err=%v", len(entities), err)
	}
}

func TestChunkFromNBTRejectsMalformedBlockEntities(t *testing.T) {
	validEntity := func() *nbt.CompoundTag {
		entity := nbt.NewCompound()
		entity.Put("id", &nbt.StringTag{Value: "minecraft:chest"})
		entity.Put("x", &nbt.IntTag{Value: 1})
		entity.Put("y", &nbt.IntTag{Value: 64})
		entity.Put("z", &nbt.IntTag{Value: 2})
		return entity
	}
	for _, tc := range []struct {
		name string
		list nbt.Tag
	}{
		{name: "wrong list tag", list: &nbt.StringTag{Value: "not a list"}},
		{name: "wrong element type", list: &nbt.ListTag{ElementType: nbt.TagString, Elements: []nbt.Tag{&nbt.StringTag{Value: "bad"}}}},
		{name: "duplicate position", list: &nbt.ListTag{ElementType: nbt.TagCompound, Elements: []nbt.Tag{validEntity(), validEntity()}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := NewChunk(ChunkPos{}).ToNBT()
			root.Put("block_entities", tc.list)
			if _, err := ChunkFromNBT(root); err == nil {
				t.Fatal("accepted malformed block_entities")
			}
		})
	}
}

func TestChunkEntitiesUseStandardRootListAndStayDetached(t *testing.T) {
	chunk := NewChunk(ChunkPos{X: -2, Z: 3})
	if err := chunk.SetEntities(nil); err != nil {
		t.Fatalf("set empty entities: %v", err)
	}
	emptyRoot := chunk.ToNBT()
	emptyRoot.Put("entities", &nbt.ListTag{ElementType: nbt.TagEnd})
	if _, err := ChunkFromNBT(emptyRoot); err != nil {
		t.Fatalf("load an empty TAG_End entity list: %v", err)
	}
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: "minecraft:item_frame"})
	entity.Put("Pos", &nbt.ListTag{ElementType: nbt.TagDouble, Elements: []nbt.Tag{
		&nbt.DoubleTag{Value: -17.5}, &nbt.DoubleTag{Value: 65.0}, &nbt.DoubleTag{Value: 49.5},
	}})
	entity.Put("Rotation", &nbt.ByteTag{Value: 2})
	entity.Put("Item", nbt.NewCompound())
	entity.Put("CustomPayload", &nbt.StringTag{Value: "preserve me"})
	if err := chunk.SetEntities([]*nbt.CompoundTag{entity, entity}); err != nil {
		t.Fatalf("set entities sharing a block position: %v", err)
	}
	entity.Put("CustomPayload", &nbt.StringTag{Value: "caller mutation"})

	reloaded, err := ChunkFromNBT(chunk.ToNBT())
	if err != nil {
		t.Fatalf("chunk NBT round trip: %v", err)
	}
	entities, err := reloaded.Entities()
	if err != nil {
		t.Fatalf("read entities: %v", err)
	}
	if len(entities) != 2 || entities[0].GetString("CustomPayload") != "preserve me" {
		t.Fatalf("entities after round trip = %#v", entities)
	}
	list, ok := reloaded.ToNBT().Get("entities").(*nbt.ListTag)
	if !ok || list.ElementType != nbt.TagCompound || len(list.Elements) != 2 {
		t.Fatalf("serialized entities list = %#v", list)
	}
	entities[0].Put("CustomPayload", &nbt.StringTag{Value: "returned mutation"})
	again, err := reloaded.Entities()
	if err != nil || again[0].GetString("CustomPayload") != "preserve me" {
		t.Fatalf("mutating returned entity changed chunk state: %#v, err=%v", again, err)
	}
}

func TestChunkFromNBTRejectsMalformedEntities(t *testing.T) {
	validEntity := func() *nbt.CompoundTag {
		entity := nbt.NewCompound()
		entity.Put("id", &nbt.StringTag{Value: "minecraft:item_frame"})
		entity.Put("Pos", &nbt.ListTag{ElementType: nbt.TagDouble, Elements: []nbt.Tag{
			&nbt.DoubleTag{Value: 1.5}, &nbt.DoubleTag{Value: 64.0}, &nbt.DoubleTag{Value: 2.5},
		}})
		return entity
	}
	wrongPosition := validEntity()
	wrongPosition.Put("Pos", &nbt.StringTag{Value: "bad"})
	outsideChunk := validEntity()
	outsideChunk.Put("Pos", &nbt.ListTag{ElementType: nbt.TagDouble, Elements: []nbt.Tag{
		&nbt.DoubleTag{Value: 16.5}, &nbt.DoubleTag{Value: 64.0}, &nbt.DoubleTag{Value: 2.5},
	}})
	nonFinite := validEntity()
	nonFinite.Put("Pos", &nbt.ListTag{ElementType: nbt.TagDouble, Elements: []nbt.Tag{
		&nbt.DoubleTag{Value: 1.5}, &nbt.DoubleTag{Value: math.NaN()}, &nbt.DoubleTag{Value: 2.5},
	}})
	for _, tc := range []struct {
		name string
		list nbt.Tag
	}{
		{name: "wrong list tag", list: &nbt.StringTag{Value: "not a list"}},
		{name: "wrong element type", list: &nbt.ListTag{ElementType: nbt.TagString, Elements: []nbt.Tag{&nbt.StringTag{Value: "bad"}}}},
		{name: "wrong position", list: &nbt.ListTag{ElementType: nbt.TagCompound, Elements: []nbt.Tag{wrongPosition}}},
		{name: "outside owning chunk", list: &nbt.ListTag{ElementType: nbt.TagCompound, Elements: []nbt.Tag{outsideChunk}}},
		{name: "non-finite position", list: &nbt.ListTag{ElementType: nbt.TagCompound, Elements: []nbt.Tag{nonFinite}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := NewChunk(ChunkPos{}).ToNBT()
			root.Put("entities", tc.list)
			if _, err := ChunkFromNBT(root); err == nil {
				t.Fatal("accepted malformed entities")
			}
		})
	}
}

func TestChunkNBTReadsLargeLegacyModifiedBlockListsWithoutRewritingThem(t *testing.T) {
	const editCount = 20_001 // Five NBT nodes per entry exceeds the former 100,000-node limit.
	chunk := NewChunk(ChunkPos{})
	for i := 0; i < editCount; i++ {
		x := int32(i % ChunkWidth)
		z := int32((i / ChunkWidth) % ChunkWidth)
		y := int32(MinWorldY + i/(ChunkWidth*ChunkWidth))
		chunk.SetBlock(x, y, z, int32(i%255+1))
	}

	root := chunk.ToNBT()
	if root.Get("ModifiedBlocks") != nil {
		t.Fatal("new chunk serialization duplicated section block states as ModifiedBlocks")
	}
	legacyEdits := &nbt.ListTag{ElementType: nbt.TagCompound, Elements: make([]nbt.Tag, 0, editCount)}
	for pos, state := range chunk.ModifiedBlocks {
		entry := nbt.NewCompound()
		entry.Put("x", &nbt.IntTag{Value: pos.X})
		entry.Put("y", &nbt.IntTag{Value: pos.Y})
		entry.Put("z", &nbt.IntTag{Value: pos.Z})
		entry.Put("state", &nbt.IntTag{Value: state})
		legacyEdits.Elements = append(legacyEdits.Elements, entry)
	}
	root.Put("ModifiedBlocks", legacyEdits)

	var encoded bytes.Buffer
	if err := nbt.NewEncoder(&encoded).EncodeNamed("", root); err != nil {
		t.Fatalf("encode legacy chunk: %v", err)
	}
	_, decoded, err := nbt.NewDecoder(bytes.NewReader(encoded.Bytes())).DecodeNamed()
	if err != nil {
		t.Fatalf("decode valid legacy chunk with %d edits: %v", editCount, err)
	}
	reloaded, err := ChunkFromNBT(decoded)
	if err != nil {
		t.Fatalf("load legacy chunk with %d edits: %v", editCount, err)
	}
	if len(reloaded.ModifiedBlocks) != editCount {
		t.Fatalf("reloaded legacy edit map has %d entries, want %d", len(reloaded.ModifiedBlocks), editCount)
	}
	if got, want := reloaded.GetBlock(0, MinWorldY, 0), int32(1); got != want {
		t.Fatalf("reloaded first edited block = %d, want %d", got, want)
	}
}

func TestChunkFromNBTRejectsMissingOrMalformedCoordinates(t *testing.T) {
	tests := []struct {
		name string
		xPos nbt.Tag
		zPos nbt.Tag
	}{
		{name: "missing xPos", zPos: &nbt.IntTag{Value: 0}},
		{name: "missing zPos", xPos: &nbt.IntTag{Value: 0}},
		{name: "non-int xPos", xPos: &nbt.LongTag{Value: 0}, zPos: &nbt.IntTag{Value: 0}},
		{name: "non-int zPos", xPos: &nbt.IntTag{Value: 0}, zPos: &nbt.StringTag{Value: "0"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tag := nbt.NewCompound()
			if tc.xPos != nil {
				tag.Put("xPos", tc.xPos)
			}
			if tc.zPos != nil {
				tag.Put("zPos", tc.zPos)
			}
			if _, err := ChunkFromNBT(tag); err == nil {
				t.Fatal("malformed chunk coordinates were accepted")
			}
		})
	}
}

func TestChunkFromNBTRejectsMissingBlockDataPayload(t *testing.T) {
	tag := nbt.NewCompound()
	tag.Put("xPos", &nbt.IntTag{Value: 0})
	tag.Put("zPos", &nbt.IntTag{Value: 0})
	if _, err := ChunkFromNBT(tag); err == nil {
		t.Fatal("chunk containing only coordinates was accepted as an empty chunk")
	}

	legacy := nbt.NewCompound()
	legacy.Put("xPos", &nbt.IntTag{Value: 0})
	legacy.Put("zPos", &nbt.IntTag{Value: 0})
	legacy.Put("ModifiedBlocks", &nbt.ListTag{ElementType: nbt.TagCompound})
	if _, err := ChunkFromNBT(legacy); err != nil {
		t.Fatalf("valid legacy chunk with an empty ModifiedBlocks payload was rejected: %v", err)
	}
}

func FuzzChunkFromNBTMalformedInput(f *testing.F) {
	valid, err := nbt.Marshal("", NewChunk(ChunkPos{}).ToNBT())
	if err != nil {
		f.Fatalf("encode valid chunk seed: %v", err)
	}
	f.Add(valid)
	f.Add([]byte{})
	f.Add([]byte{byte(nbt.TagCompound), 0, 0, byte(nbt.TagEnd)})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 64*1024*1024+1 {
			t.Skip()
		}
		_, tag, err := nbt.Unmarshal(data)
		if err != nil {
			return
		}
		_, _ = ChunkFromNBT(tag)
	})
}

func TestLoadChunkDoesNotTreatCorruptOriginCoordinatesAsNewChunk(t *testing.T) {
	dir := t.TempDir()
	storage, err := NewSaveManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()

	region, err := storage.getRegion(0, 0)
	if err != nil {
		t.Fatal(err)
	}
	malformed := nbt.NewCompound()
	malformed.Put("zPos", &nbt.IntTag{Value: 0}) // xPos missing used to silently default to zero.
	if err := region.WriteChunkData(0, 0, malformed); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.LoadChunk(ChunkPos{}); err == nil || errors.Is(err, ErrChunkNotFound) {
		t.Fatalf("corrupt origin chunk load error = %v, want a corruption error", err)
	}
}

func TestWriteChunkRefusesToReplaceUnreadableExistingPayload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.0.0.mca")
	region, err := OpenRegion(path)
	if err != nil {
		t.Fatal(err)
	}
	defer region.Close()

	const chunkX, chunkZ = 1, 1
	if err := region.WriteChunkData(chunkX, chunkZ, testChunkTag("keep-corrupt-data")); err != nil {
		t.Fatalf("write original chunk: %v", err)
	}
	index := chunkIndex(chunkX, chunkZ)
	var location [4]byte
	if _, err := region.file.ReadAt(location[:], int64(index*4)); err != nil {
		t.Fatal(err)
	}
	sectorOffset := int64(location[0])<<16 | int64(location[1])<<8 | int64(location[2])
	if sectorOffset < 2 || location[3] == 0 {
		t.Fatalf("invalid test chunk location: %v", location)
	}
	// Damage the compressed payload without changing the MCA location header.
	if _, err := region.file.WriteAt([]byte{0xff}, sectorOffset*SectorSize+5); err != nil {
		t.Fatal(err)
	}
	if err := region.file.Sync(); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := region.WriteChunkData(chunkX, chunkZ, testChunkTag("replacement")); err == nil {
		t.Fatal("WriteChunkData replaced an unreadable existing chunk")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after, before) {
		t.Fatal("refusing the replacement still modified the region file")
	}
}

func TestPalettedContainerPacking(t *testing.T) {
	pc := NewPalettedContainer(4096, 0)
	pc.Set(0, 1)
	pc.Set(100, 2)
	pc.Set(500, 3)
	pc.Set(4095, 1)

	palette, bpe := pc.CompactPalette()
	if len(palette) < 4 {
		t.Fatalf("expected at least 4 unique entries, got %d", len(palette))
	}
	if bpe < 4 {
		t.Fatalf("expected bpe >= 4, got %d", bpe)
	}

	packed := pc.PackToBitStorage(palette, bpe)
	if len(packed) == 0 {
		t.Fatalf("packed storage is empty")
	}

	pc2 := NewPalettedContainer(4096, 0)
	pc2.UnpackFromBitStorage(packed, palette, bpe)

	if pc2.Get(0) != 1 || pc2.Get(100) != 2 || pc2.Get(500) != 3 || pc2.Get(4095) != 1 {
		t.Fatalf("unpacked values mismatch: [0]=%d, [100]=%d, [500]=%d, [4095]=%d",
			pc2.Get(0), pc2.Get(100), pc2.Get(500), pc2.Get(4095))
	}
}

func TestPalettedContainerRejectsInvalidPackingDimensions(t *testing.T) {
	for _, bpe := range []int{-1, 33, 65, 128} {
		pc := NewPalettedContainer(4, 0)
		pc.Set(0, 7)
		pc.UnpackFromBitStorage([]uint64{^uint64(0)}, []int32{0, 1}, bpe)
		if got := pc.Get(0); got != 7 {
			t.Fatalf("invalid bpe %d mutated container value to %d", bpe, got)
		}
		if packed := pc.PackToBitStorage([]int32{0, 7}, bpe); packed != nil {
			t.Fatalf("invalid bpe %d unexpectedly packed data: %v", bpe, packed)
		}
	}

	undersized := &PalettedContainer{Capacity: 4, Data: []int32{1}}
	if packed := undersized.PackToBitStorage([]int32{1}, 1); packed != nil {
		t.Fatalf("undersized data unexpectedly packed: %v", packed)
	}
	undersized.UnpackFromBitStorage([]uint64{1}, []int32{1}, 1)
	if palette, bpe := undersized.CompactPalette(); len(palette) != 1 || palette[0] != 0 || bpe != 0 {
		t.Fatalf("undersized data compacted to (%v,%d), want safe empty default", palette, bpe)
	}
}

func TestRegionFileRoundTrip(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "region_test")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	mcaPath := filepath.Join(tmpDir, "r.0.0.mca")
	region, err := OpenRegion(mcaPath)
	if err != nil {
		t.Fatalf("OpenRegion failed: %v", err)
	}
	defer region.Close()

	// Create test chunk NBT
	chunkNBT := nbt.NewCompound()
	chunkNBT.Put("DataVersion", &nbt.IntTag{Value: 3953})
	chunkNBT.Put("xPos", &nbt.IntTag{Value: 5})
	chunkNBT.Put("zPos", &nbt.IntTag{Value: 8})
	chunkNBT.Put("Status", &nbt.StringTag{Value: "minecraft:full"})

	if err := region.WriteChunkData(5, 8, chunkNBT); err != nil {
		t.Fatalf("WriteChunkData failed: %v", err)
	}

	// Read back chunk
	readNBT, err := region.ReadChunkData(5, 8)
	if err != nil {
		t.Fatalf("ReadChunkData failed: %v", err)
	}

	if readNBT.GetInt("DataVersion") != 3953 {
		t.Fatalf("DataVersion mismatch: got %d", readNBT.GetInt("DataVersion"))
	}
	if readNBT.GetString("Status") != "minecraft:full" {
		t.Fatalf("Status mismatch: got %s", readNBT.GetString("Status"))
	}
}

func TestReadChunkRejectsCorruptUnrelatedLocationEntries(t *testing.T) {
	newChunk := func(name string) *nbt.CompoundTag {
		chunk := nbt.NewCompound()
		chunk.Put("Status", &nbt.StringTag{Value: name})
		return chunk
	}

	t.Run("partial location", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "r.0.0.mca")
		region, err := OpenRegion(path)
		if err != nil {
			t.Fatal(err)
		}
		defer region.Close()
		if err := region.WriteChunkData(1, 1, newChunk("target")); err != nil {
			t.Fatal(err)
		}
		file, err := os.OpenFile(path, os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		badEntry := []byte{0, 0, 0, 1}
		if _, err := file.WriteAt(badEntry, int64(chunkIndex(2, 2)*4)); err != nil {
			_ = file.Close()
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
		if _, err := region.ReadChunkData(1, 1); err == nil {
			t.Fatal("read accepted a region with a partial unrelated location entry")
		}
	})

	t.Run("overlapping unrelated allocations", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "r.0.0.mca")
		region, err := OpenRegion(path)
		if err != nil {
			t.Fatal(err)
		}
		defer region.Close()
		if err := region.WriteChunkData(1, 1, newChunk("target")); err != nil {
			t.Fatal(err)
		}
		if err := region.WriteChunkData(2, 2, newChunk("other")); err != nil {
			t.Fatal(err)
		}
		file, err := os.OpenFile(path, os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		var sharedAllocation [4]byte
		if _, err := file.ReadAt(sharedAllocation[:], int64(chunkIndex(2, 2)*4)); err != nil {
			_ = file.Close()
			t.Fatal(err)
		}
		for _, coordinates := range [][2]int32{{3, 3}, {4, 4}} {
			if _, err := file.WriteAt(sharedAllocation[:], int64(chunkIndex(coordinates[0], coordinates[1])*4)); err != nil {
				_ = file.Close()
				t.Fatal(err)
			}
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
		if _, err := region.ReadChunkData(1, 1); err == nil {
			t.Fatal("read accepted duplicate sector allocations in unrelated entries")
		}
	})
}

func TestOpenRegionInitializesCompleteHeaders(t *testing.T) {
	mcaPath := filepath.Join(t.TempDir(), "r.0.0.mca")
	region, err := OpenRegion(mcaPath)
	if err != nil {
		t.Fatalf("OpenRegion failed: %v", err)
	}
	defer region.Close()

	info, err := os.Stat(mcaPath)
	if err != nil {
		t.Fatalf("stat region file: %v", err)
	}
	if info.Size() != 8192 {
		t.Fatalf("new region file size = %d, want complete 8192-byte header", info.Size())
	}

	data, err := os.ReadFile(mcaPath)
	if err != nil {
		t.Fatalf("read region header: %v", err)
	}
	if len(data) != 8192 {
		t.Fatalf("read header length = %d, want 8192", len(data))
	}
	for i, b := range data {
		if b != 0 {
			t.Fatalf("new region header byte %d = %d, want zero", i, b)
		}
	}
}

type injectedRegionFile struct {
	regionFile
	shortWriteOffset    int64
	shortWriteRemaining int
	failSyncCall        int
	syncCalls           int
	syncErr             error
}

func (f *injectedRegionFile) WriteAt(p []byte, offset int64) (int, error) {
	if offset == f.shortWriteOffset && f.shortWriteRemaining > 0 {
		f.shortWriteRemaining--
		if len(p) <= 1 {
			return 0, nil
		}
		return f.regionFile.WriteAt(p[:len(p)-1], offset)
	}
	return f.regionFile.WriteAt(p, offset)
}

func (f *injectedRegionFile) Sync() error {
	f.syncCalls++
	if f.syncCalls == f.failSyncCall {
		return f.syncErr
	}
	return f.regionFile.Sync()
}

func testChunkTag(status string) *nbt.CompoundTag {
	return testChunkTagAt(1, 1, status)
}

func testChunkTagAt(chunkX, chunkZ int32, status string) *nbt.CompoundTag {
	tag := nbt.NewCompound()
	tag.Put("xPos", &nbt.IntTag{Value: chunkX})
	tag.Put("zPos", &nbt.IntTag{Value: chunkZ})
	tag.Put("Status", &nbt.StringTag{Value: status})
	return tag
}

func TestRegionRollbackPreservesChunkAfterLocationShortWrite(t *testing.T) {
	region, err := OpenRegion(filepath.Join(t.TempDir(), "r.0.0.mca"))
	if err != nil {
		t.Fatal(err)
	}
	defer region.Close()
	if err := region.WriteChunkData(1, 1, testChunkTag("old")); err != nil {
		t.Fatal(err)
	}
	index := chunkIndex(1, 1)
	oldLocation := make([]byte, 4)
	if _, err := region.file.ReadAt(oldLocation, int64(index*4)); err != nil {
		t.Fatal(err)
	}

	region.file = &injectedRegionFile{
		regionFile:          region.file,
		shortWriteOffset:    int64(index * 4),
		shortWriteRemaining: 1,
	}
	if err := region.WriteChunkData(1, 1, testChunkTag("new")); err == nil {
		t.Fatal("expected short location-header write to fail")
	}
	location := make([]byte, 4)
	if _, err := region.file.ReadAt(location, int64(index*4)); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(location, oldLocation) {
		t.Fatalf("location header after rollback = %v, want %v", location, oldLocation)
	}
	got, err := region.ReadChunkData(1, 1)
	if err != nil {
		t.Fatalf("old chunk became unreadable after rollback: %v", err)
	}
	if got.GetString("Status") != "old" {
		t.Fatalf("chunk after rollback has status %q, want old", got.GetString("Status"))
	}
}

func TestRegionRollbackPreservesChunkAfterLocationSyncFailure(t *testing.T) {
	region, err := OpenRegion(filepath.Join(t.TempDir(), "r.0.0.mca"))
	if err != nil {
		t.Fatal(err)
	}
	defer region.Close()
	if err := region.WriteChunkData(1, 1, testChunkTag("old")); err != nil {
		t.Fatal(err)
	}
	index := chunkIndex(1, 1)
	oldLocation := make([]byte, 4)
	if _, err := region.file.ReadAt(oldLocation, int64(index*4)); err != nil {
		t.Fatal(err)
	}
	region.file = &injectedRegionFile{
		regionFile:   region.file,
		failSyncCall: 2, // payload sync succeeds; location-table sync fails
		syncErr:      errors.New("injected location sync failure"),
	}
	if err := region.WriteChunkData(1, 1, testChunkTag("new")); err == nil {
		t.Fatal("expected location-table sync failure")
	}
	location := make([]byte, 4)
	if _, err := region.file.ReadAt(location, int64(index*4)); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(location, oldLocation) {
		t.Fatalf("location header after rollback = %v, want %v", location, oldLocation)
	}
	got, err := region.ReadChunkData(1, 1)
	if err != nil {
		t.Fatalf("old chunk became unreadable after rollback: %v", err)
	}
	if got.GetString("Status") != "old" {
		t.Fatalf("chunk after rollback has status %q, want old", got.GetString("Status"))
	}
}

func TestRegionRecoveryRollsBackPreparedHeaderAfterCrash(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.0.0.mca")
	region, err := OpenRegion(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := region.WriteChunkData(1, 1, testChunkTag("old")); err != nil {
		t.Fatal(err)
	}
	if err := region.WriteChunkData(2, 2, testChunkTagAt(2, 2, "new")); err != nil {
		t.Fatal(err)
	}
	index := chunkIndex(1, 1)
	txn := regionTransaction{index: index}
	if _, err := region.file.ReadAt(txn.oldLocation[:], int64(index*4)); err != nil {
		t.Fatal(err)
	}
	if _, err := region.file.ReadAt(txn.oldTimestamp[:], int64(4096+index*4)); err != nil {
		t.Fatal(err)
	}
	if _, err := region.file.ReadAt(txn.newLocation[:], int64(chunkIndex(2, 2)*4)); err != nil {
		t.Fatal(err)
	}
	txn.newTimestamp = [4]byte{1, 2, 3, 4}
	if err := writeRegionJournal(path+".txn", regionJournalPrepared, txn); err != nil {
		t.Fatal(err)
	}
	if err := writeAtFull(region.file, txn.newLocation[:], int64(index*4)); err != nil {
		t.Fatal(err)
	}
	if err := writeAtFull(region.file, txn.newTimestamp[:], int64(4096+index*4)); err != nil {
		t.Fatal(err)
	}
	if err := region.file.Sync(); err != nil {
		t.Fatal(err)
	}
	if err := region.file.Close(); err != nil {
		t.Fatal(err)
	}
	region.file = nil

	recovered, err := OpenRegion(path)
	if err != nil {
		t.Fatalf("reopen and recover prepared transaction: %v", err)
	}
	defer recovered.Close()
	got, err := recovered.ReadChunkData(1, 1)
	if err != nil {
		t.Fatalf("read chunk after rollback recovery: %v", err)
	}
	if status := got.GetString("Status"); status != "old" {
		t.Fatalf("recovered chunk status = %q, want old", status)
	}
	location := make([]byte, 4)
	if _, err := recovered.file.ReadAt(location, int64(index*4)); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(location, txn.oldLocation[:]) {
		t.Fatalf("recovered location = %v, want old header %v", location, txn.oldLocation)
	}
}

func TestRegionRecoveryReplaysCommittedHeaderAfterCrash(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.0.0.mca")
	region, err := OpenRegion(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := region.WriteChunkData(1, 1, testChunkTag("old")); err != nil {
		t.Fatal(err)
	}
	if err := region.WriteChunkData(2, 2, testChunkTagAt(2, 2, "new")); err != nil {
		t.Fatal(err)
	}
	targetIndex, sourceIndex := chunkIndex(1, 1), chunkIndex(2, 2)
	txn := regionTransaction{index: targetIndex}
	if _, err := region.file.ReadAt(txn.oldLocation[:], int64(targetIndex*4)); err != nil {
		t.Fatal(err)
	}
	if _, err := region.file.ReadAt(txn.oldTimestamp[:], int64(4096+targetIndex*4)); err != nil {
		t.Fatal(err)
	}
	if _, err := region.file.ReadAt(txn.newLocation[:], int64(sourceIndex*4)); err != nil {
		t.Fatal(err)
	}
	txn.newTimestamp = [4]byte{5, 6, 7, 8}
	if err := writeRegionJournal(path+".txn", regionJournalPrepared, txn); err != nil {
		t.Fatal(err)
	}
	if err := writeRegionJournal(path+".txn", regionJournalCommitted, txn); err != nil {
		t.Fatal(err)
	}
	if err := writeAtFull(region.file, make([]byte, 4), int64(sourceIndex*4)); err != nil {
		t.Fatal(err)
	}
	if err := region.file.Sync(); err != nil {
		t.Fatal(err)
	}
	if err := region.file.Close(); err != nil {
		t.Fatal(err)
	}
	region.file = nil

	recovered, err := OpenRegion(path)
	if err != nil {
		t.Fatalf("reopen and replay committed transaction: %v", err)
	}
	defer recovered.Close()
	got, err := recovered.ReadChunkData(1, 1)
	if err != nil {
		t.Fatalf("read chunk after commit recovery: %v", err)
	}
	if status := got.GetString("Status"); status != "new" {
		t.Fatalf("recovered chunk status = %q, want new", status)
	}
}

func TestRegionWriteRecoversRealInterruptedCommitStages(t *testing.T) {
	tests := []struct {
		stage      string
		wantStatus string
	}{
		{stage: "prepared", wantStatus: "old"},
		{stage: "header", wantStatus: "old"},
		{stage: "committed", wantStatus: "new"},
	}
	for _, test := range tests {
		t.Run(test.stage, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "r.0.0.mca")
			region, err := OpenRegion(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := region.WriteChunkData(1, 1, testChunkTag("old")); err != nil {
				t.Fatal(err)
			}
			region.crashHook = func(stage string) error {
				if stage == test.stage {
					return errors.New("simulated process termination")
				}
				return nil
			}
			if err := region.WriteChunkData(1, 1, testChunkTag("new")); err == nil {
				t.Fatal("expected simulated interruption")
			}
			// A real process exit bypasses Region.Close's recovery path.
			if err := region.file.Close(); err != nil {
				t.Fatal(err)
			}
			region.file = nil

			recovered, err := OpenRegion(path)
			if err != nil {
				t.Fatalf("reopen after interruption at %q: %v", test.stage, err)
			}
			defer recovered.Close()
			got, err := recovered.ReadChunkData(1, 1)
			if err != nil {
				t.Fatalf("read chunk after recovery: %v", err)
			}
			if status := got.GetString("Status"); status != test.wantStatus {
				t.Fatalf("recovered status = %q, want %q", status, test.wantStatus)
			}
			if _, err := os.Stat(path + ".txn"); !os.IsNotExist(err) {
				t.Fatalf("transaction journal still exists after recovery: %v", err)
			}
		})
	}
}

func TestRegionOpenPreservesInvalidFullJournalInsteadOfIgnoringIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.0.0.mca")
	region, err := OpenRegion(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := region.WriteChunkData(1, 1, testChunkTag("preserve")); err != nil {
		t.Fatal(err)
	}
	if err := region.file.Close(); err != nil {
		t.Fatal(err)
	}
	region.file = nil

	journal := encodeRegionJournalRecord(regionJournalPrepared, regionTransaction{index: chunkIndex(1, 1)})
	journal[8] ^= 0xFF // invalidate the checksum after a complete record exists
	if err := os.WriteFile(path+".txn", journal, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenRegion(path); err == nil {
		t.Fatal("opening a region with an ambiguous full transaction record should fail")
	}
	if _, err := os.Stat(path + ".txn"); err != nil {
		t.Fatalf("invalid journal was removed instead of preserved: %v", err)
	}
}

func TestPreparedRegionJournalDoesNotReplaceExistingJournal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.0.0.mca.txn")
	want := []byte("existing transaction must remain intact")
	if err := os.WriteFile(path, want, 0600); err != nil {
		t.Fatal(err)
	}
	transaction := regionTransaction{index: chunkIndex(1, 1)}
	if err := writeRegionJournal(path, regionJournalPrepared, transaction); err == nil {
		t.Fatal("prepared journal creation unexpectedly replaced an existing transaction")
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("existing journal changed: got %q, want %q", got, want)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.Contains(entry.Name(), ".txn.tmp-") {
			t.Fatalf("temporary journal file was left behind: %s", entry.Name())
		}
	}
}

func TestSaveChunkKeepsDirtyFlagWhenRegionCommitFails(t *testing.T) {
	sm, err := NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer sm.Close()

	cp := ChunkPos{X: 1, Z: 1}
	chunk := NewChunk(cp)
	chunk.SetBlock(17, 64, 17, 1)
	if err := sm.SaveChunk(chunk); err != nil {
		t.Fatalf("initial SaveChunk: %v", err)
	}
	if chunk.IsDirty {
		t.Fatal("successful save left chunk dirty")
	}
	chunk.SetBlock(17, 64, 17, 2)
	if !chunk.IsDirty {
		t.Fatal("block change did not mark chunk dirty")
	}

	region := sm.regions["r.0.0.mca"]
	region.file = &injectedRegionFile{
		regionFile:          region.file,
		shortWriteOffset:    int64(chunkIndex(cp.X, cp.Z) * 4),
		shortWriteRemaining: 1,
	}
	if err := sm.SaveChunk(chunk); err == nil {
		t.Fatal("expected region commit failure")
	}
	if !chunk.IsDirty {
		t.Fatal("failed save cleared chunk dirty flag")
	}

	saved, err := sm.LoadChunk(cp)
	if err != nil {
		t.Fatalf("load previously committed chunk after failed update: %v", err)
	}
	if got := saved.GetBlock(17, 64, 17); got != 1 {
		t.Fatalf("failed update changed persisted block to %d, want old value 1", got)
	}
}

func TestPointedDripstoneStatesSurviveRegionSaveAndReload(t *testing.T) {
	dir := t.TempDir()
	manager, err := NewSaveManager(dir)
	if err != nil {
		t.Fatalf("create save manager: %v", err)
	}
	chunk := NewChunk(ChunkPos{})
	expected := make(map[[3]int32]int32, 20)
	x, z := int32(1), int32(1)
	for _, down := range []bool{false, true} {
		for thickness := inventory.DripstoneTip; thickness <= inventory.DripstoneBase; thickness++ {
			for _, waterlogged := range []bool{false, true} {
				pos := [3]int32{x, 64, z}
				state := inventory.PointedDripstoneBlockState(down, thickness, waterlogged)
				chunk.SetBlock(pos[0], pos[1], pos[2], state)
				expected[pos] = state
				x++
				if x == 16 {
					x, z = 1, z+1
				}
			}
		}
	}
	if err := manager.SaveChunk(chunk); err != nil {
		t.Fatalf("save chunk: %v", err)
	}
	if err := manager.Close(); err != nil {
		t.Fatalf("close initial save manager: %v", err)
	}

	reopened, err := NewSaveManager(dir)
	if err != nil {
		t.Fatalf("reopen save manager: %v", err)
	}
	defer reopened.Close()
	loaded, err := reopened.LoadChunk(ChunkPos{})
	if err != nil {
		t.Fatalf("reload chunk: %v", err)
	}
	for pos, want := range expected {
		if got := loaded.GetBlock(pos[0], pos[1], pos[2]); got != want {
			t.Errorf("pointed dripstone at %v reloaded as %d, want %d", pos, got, want)
		}
	}
}

func TestSculkVeinStatesSurviveRegionSaveAndReload(t *testing.T) {
	dir := t.TempDir()
	manager, err := NewSaveManager(dir)
	if err != nil {
		t.Fatalf("create save manager: %v", err)
	}
	chunk := NewChunk(ChunkPos{})
	expected := []struct {
		pos   [3]int32
		state int32
	}{
		{[3]int32{2, 64, 3}, inventory.SculkVeinBlockState(inventory.LichenFaceUp, false)},
		{[3]int32{4, 64, 5}, inventory.SculkVeinBlockState(inventory.LichenFaceDown|inventory.LichenFaceNorth|inventory.LichenFaceEast, true)},
	}
	for _, entry := range expected {
		chunk.SetBlock(entry.pos[0], entry.pos[1], entry.pos[2], entry.state)
	}
	if err := manager.SaveChunk(chunk); err != nil {
		t.Fatalf("save chunk: %v", err)
	}
	if err := manager.Close(); err != nil {
		t.Fatalf("close initial save manager: %v", err)
	}

	reopened, err := NewSaveManager(dir)
	if err != nil {
		t.Fatalf("reopen save manager: %v", err)
	}
	defer reopened.Close()
	loaded, err := reopened.LoadChunk(ChunkPos{})
	if err != nil {
		t.Fatalf("reload chunk: %v", err)
	}
	for _, entry := range expected {
		if got := loaded.GetBlock(entry.pos[0], entry.pos[1], entry.pos[2]); got != entry.state {
			t.Errorf("sculk vein at %v reloaded as %d, want %d", entry.pos, got, entry.state)
		}
	}
}

func TestSculkBlocksAndDevicesSurviveRegionSaveAndReload(t *testing.T) {
	dir := t.TempDir()
	manager, err := NewSaveManager(dir)
	if err != nil {
		t.Fatalf("create save manager: %v", err)
	}
	placements := []struct {
		x, z int32
		id   int32
	}{
		{6, 9, inventory.ItemSculk},
		{8, 9, inventory.ItemSculkCatalyst},
		{10, 9, inventory.ItemSculkShrieker},
		{12, 9, inventory.ItemSculkSensor},
		{14, 9, inventory.ItemCalibratedSculkSensor},
	}
	chunk := NewChunk(ChunkPos{})
	for _, placement := range placements {
		chunk.SetBlock(placement.x, 64, placement.z, placement.id)
	}
	if err := manager.SaveChunk(chunk); err != nil {
		t.Fatalf("save chunk: %v", err)
	}
	if err := manager.Close(); err != nil {
		t.Fatalf("close initial save manager: %v", err)
	}

	reopened, err := NewSaveManager(dir)
	if err != nil {
		t.Fatalf("reopen save manager: %v", err)
	}
	defer reopened.Close()
	loaded, err := reopened.LoadChunk(ChunkPos{})
	if err != nil {
		t.Fatalf("reload chunk: %v", err)
	}
	for _, placement := range placements {
		if got := loaded.GetBlock(placement.x, 64, placement.z); got != placement.id {
			t.Errorf("block %d at %d,64,%d reloaded as %d", placement.id, placement.x, placement.z, got)
		}
	}
}

func TestRegionInPlaceOverwriteNoBloat(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "region_bloat_test")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	mcaPath := filepath.Join(tmpDir, "r.0.0.mca")
	region, err := OpenRegion(mcaPath)
	if err != nil {
		t.Fatalf("OpenRegion failed: %v", err)
	}
	defer region.Close()

	chunkNBT := nbt.NewCompound()
	chunkNBT.Put("DataVersion", &nbt.IntTag{Value: 5023})
	chunkNBT.Put("xPos", &nbt.IntTag{Value: 1})
	chunkNBT.Put("zPos", &nbt.IntTag{Value: 1})
	chunkNBT.Put("Status", &nbt.StringTag{Value: "minecraft:full"})

	// First write
	if err := region.WriteChunkData(1, 1, chunkNBT); err != nil {
		t.Fatalf("WriteChunkData 1 failed: %v", err)
	}

	fi, err := os.Stat(mcaPath)
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	size1 := fi.Size()

	// Write 2nd, 3rd, and 4th times
	for i := 0; i < 3; i++ {
		if err := region.WriteChunkData(1, 1, chunkNBT); err != nil {
			t.Fatalf("WriteChunkData %d failed: %v", i+2, err)
		}
	}

	fi2, err := os.Stat(mcaPath)
	if err != nil {
		t.Fatalf("Stat 2 failed: %v", err)
	}
	sizeFinal := fi2.Size()

	if sizeFinal != size1 {
		t.Fatalf("file size bloated on repeated chunk writes! size1=%d, sizeFinal=%d", size1, sizeFinal)
	}
}

func TestSaveAndLoadLevelWithPlayer(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "level_save_test")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	sm, err := NewSaveManager(tmpDir)
	if err != nil {
		t.Fatalf("NewSaveManager failed: %v", err)
	}
	defer sm.Close()

	nestedComponents := nbt.NewCompound()
	customName := nbt.NewCompound()
	customName.Put("text", &nbt.StringTag{Value: "saved in bundle"})
	nestedComponents.Put("minecraft:custom_name", customName)
	bundleComponents := nbt.NewCompound()
	bundleData := nbt.NewCompound()
	bundleData.Put("source", &nbt.StringTag{Value: "player inventory"})
	bundleComponents.Put("minecraft:custom_data", bundleData)
	original := &LevelData{
		Seed:        123456789,
		Time:        5000,
		DayTime:     1200,
		SpawnX:      10,
		SpawnY:      64,
		SpawnZ:      -20,
		LevelName:   "Test World",
		GameMode:    0,
		MobGriefing: false,
		Furnaces: []SavedFurnace{{
			Dimension: 1, X: 10, Y: 64, Z: -20,
			InputID: 15, InputCount: 2, FuelID: inventory.ItemCoal, FuelCount: 1,
			OutputID: inventory.ItemIronIngot, OutputCount: 3,
			BurnTimeRemaining: 640, MaxBurnTime: 1600, CookTimeProgress: 120, CookTimeTotal: 200,
		}},
		Player: &PlayerSaveData{
			X:                   12.5,
			Y:                   65.0,
			Z:                   -18.3,
			Yaw:                 45.0,
			Pitch:               10.0,
			Health:              18.5,
			Air:                 245,
			Hunger:              16,
			Saturation:          3.25,
			Absorption:          4,
			FreezingTicks:       73,
			FreezingDamageTicks: 17,
			ExperienceLevel:     24, ExperiencePoints: 37, ExperienceTotal: 865,
			SelectedHotbar: 5,
			Effects:        []PlayerStatusEffect{{ID: "minecraft:regeneration", DurationTicks: 80, Amplifier: 200}},
			GameMode:       0,
			Inventory: []SavedItemStack{
				{Slot: 0, ItemID: 270, Count: 1, Damage: 5},
				{Slot: 1, ItemID: 4, Count: 64, Damage: 0},
				{Slot: 9, ItemID: 265, Count: 12, Damage: 0},
				{Slot: PlayerOffhandInventorySlot, ItemID: 50, Count: 8, Damage: 0},
				{Slot: 2, ItemID: inventory.ItemBundle, Count: 1, Components: bundleComponents, BundleContents: [inventory.BundleCapacity]inventory.BundleContentStack{
					{ItemID: inventory.ItemDiamondPickaxe, Count: 1, Damage: 17, Components: nestedComponents},
				}, BundleContentCount: 1},
			},
			EnderItems: []SavedItemStack{
				{Slot: 0, ItemID: inventory.ItemDiamond, Count: 12},
				{Slot: 26, ItemID: inventory.ItemEnderPearl, Count: 3, Damage: 1},
			},
			Armor: []SavedItemStack{
				{Slot: 0, ItemID: 313, Count: 1, Damage: 7},
				{Slot: 3, ItemID: 310, Count: 1, Damage: 2},
			},
		},
	}

	if err := sm.SaveLevel(original); err != nil {
		t.Fatalf("SaveLevel failed: %v", err)
	}

	loaded, err := sm.LoadLevel()
	if err != nil {
		t.Fatalf("LoadLevel failed: %v", err)
	}

	if loaded.Seed != original.Seed {
		t.Errorf("Seed mismatch: got %d, want %d", loaded.Seed, original.Seed)
	}
	if loaded.LevelName != original.LevelName {
		t.Errorf("LevelName mismatch: got %s, want %s", loaded.LevelName, original.LevelName)
	}
	if loaded.MobGriefing != original.MobGriefing {
		t.Errorf("mobGriefing mismatch: got %t, want %t", loaded.MobGriefing, original.MobGriefing)
	}
	if !reflect.DeepEqual(loaded.Player.EnderItems, original.Player.EnderItems) {
		t.Errorf("ender chest inventory mismatch: got %+v, want %+v", loaded.Player.EnderItems, original.Player.EnderItems)
	}
	if len(loaded.Furnaces) != 1 || loaded.Furnaces[0] != original.Furnaces[0] {
		t.Errorf("furnace state mismatch: got %+v, want %+v", loaded.Furnaces, original.Furnaces)
	}
	if loaded.Player == nil {
		t.Fatalf("Player data was not loaded")
	}
	if loaded.Player.X != original.Player.X || loaded.Player.Health != original.Player.Health {
		t.Errorf("Player pos/health mismatch: got X=%.1f, Health=%.1f", loaded.Player.X, loaded.Player.Health)
	}
	if loaded.Player.Air != original.Player.Air {
		t.Errorf("Player air round trip mismatch: got %d, want %d", loaded.Player.Air, original.Player.Air)
	}
	if loaded.Player.Hunger != original.Player.Hunger || loaded.Player.Saturation != original.Player.Saturation || loaded.Player.Absorption != original.Player.Absorption {
		t.Errorf("Player food/absorption round trip mismatch: hunger=%d saturation=%v absorption=%v", loaded.Player.Hunger, loaded.Player.Saturation, loaded.Player.Absorption)
	}
	if loaded.Player.FreezingTicks != original.Player.FreezingTicks {
		t.Errorf("Player freezing ticks round trip mismatch: got %d, want %d", loaded.Player.FreezingTicks, original.Player.FreezingTicks)
	}
	if loaded.Player.FreezingDamageTicks != original.Player.FreezingDamageTicks {
		t.Errorf("Player freezing damage ticks round trip mismatch: got %d, want %d", loaded.Player.FreezingDamageTicks, original.Player.FreezingDamageTicks)
	}
	if loaded.Player.ExperienceLevel != original.Player.ExperienceLevel || loaded.Player.ExperiencePoints != original.Player.ExperiencePoints || loaded.Player.ExperienceTotal != original.Player.ExperienceTotal {
		t.Errorf("Player experience round trip mismatch: level=%d points=%d total=%d, want level=%d points=%d total=%d", loaded.Player.ExperienceLevel, loaded.Player.ExperiencePoints, loaded.Player.ExperienceTotal, original.Player.ExperienceLevel, original.Player.ExperiencePoints, original.Player.ExperienceTotal)
	}
	if loaded.Player.SelectedHotbar != original.Player.SelectedHotbar {
		t.Errorf("selected hotbar round trip mismatch: got %d, want %d", loaded.Player.SelectedHotbar, original.Player.SelectedHotbar)
	}
	if len(loaded.Player.Effects) != 1 || loaded.Player.Effects[0] != original.Player.Effects[0] {
		t.Errorf("Player active effects round trip mismatch: %+v", loaded.Player.Effects)
	}
	if len(loaded.Player.Inventory) != len(original.Player.Inventory) {
		t.Fatalf("Player inventory length mismatch: got %d, want %d", len(loaded.Player.Inventory), len(original.Player.Inventory))
	}
	if loaded.Player.Inventory[2].ItemID != 265 || loaded.Player.Inventory[2].Count != 12 {
		t.Errorf("Player inventory item mismatch: %+v", loaded.Player.Inventory[2])
	}
	bundle := loaded.Player.Inventory[4]
	if bundle.Slot != 2 || bundle.ItemID != inventory.ItemBundle || bundle.BundleContentCount != 1 ||
		bundle.Components == nil || bundle.Components.Get("minecraft:custom_data").(*nbt.CompoundTag).GetString("source") != "player inventory" ||
		bundle.BundleContents[0].ItemID != inventory.ItemDiamondPickaxe || bundle.BundleContents[0].Count != 1 || bundle.BundleContents[0].Damage != 17 ||
		bundle.BundleContents[0].Components == nil || bundle.BundleContents[0].Components.Get("minecraft:custom_name").(*nbt.CompoundTag).GetString("text") != "saved in bundle" {
		t.Errorf("bundle payload round trip mismatch: %+v", bundle)
	}
	if got := loaded.Player.Inventory[3]; got.Slot != PlayerOffhandInventorySlot || got.ItemID != 50 || got.Count != 8 {
		t.Errorf("Player offhand round trip mismatch: %+v", got)
	}
	if len(loaded.Player.Armor) != 2 || loaded.Player.Armor[0].Slot != 0 || loaded.Player.Armor[0].ItemID != 313 || loaded.Player.Armor[0].Damage != 7 || loaded.Player.Armor[1].Slot != 3 || loaded.Player.Armor[1].ItemID != 310 {
		t.Errorf("Player armor round trip mismatch: %+v", loaded.Player.Armor)
	}
}

func TestMobGriefingMissingRuleUsesVanillaDefault(t *testing.T) {
	got, err := loadSavedMobGriefing(nbt.NewCompound())
	if err != nil {
		t.Fatalf("load absent GameRules: %v", err)
	}
	if !got {
		t.Fatal("missing mobGriefing rule defaulted to false, want vanilla default true")
	}

	malformed := nbt.NewCompound()
	malformed.Put("GameRules", &nbt.StringTag{Value: "not a compound"})
	if _, err := loadSavedMobGriefing(malformed); err == nil {
		t.Fatal("accepted malformed GameRules tag")
	}
}

func TestLevelAllowCommandsRoundTrips(t *testing.T) {
	manager, err := NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	for _, enabled := range []bool{false, true} {
		if err := manager.SaveLevel(&LevelData{LevelName: "commands test", GameMode: 1, AllowCommands: enabled}); err != nil {
			t.Fatalf("save allowCommands=%t: %v", enabled, err)
		}
		loaded, err := manager.LoadLevel()
		if err != nil {
			t.Fatalf("load allowCommands=%t: %v", enabled, err)
		}
		if loaded.AllowCommands != enabled {
			t.Errorf("loaded allowCommands=%t, want %t", loaded.AllowCommands, enabled)
		}
	}
}

func TestLevelAllowCommandsDefaultsFalseWhenMissing(t *testing.T) {
	data := nbt.NewCompound()
	data.Put("RandomSeed", &nbt.LongTag{})
	data.Put("Time", &nbt.LongTag{})
	data.Put("DayTime", &nbt.LongTag{})
	data.Put("SpawnX", &nbt.IntTag{})
	data.Put("SpawnY", &nbt.IntTag{})
	data.Put("SpawnZ", &nbt.IntTag{})
	data.Put("LevelName", &nbt.StringTag{Value: "legacy world"})
	data.Put("GameType", &nbt.IntTag{})
	root := nbt.NewCompound()
	root.Put("Data", data)
	var encoded bytes.Buffer
	if err := nbt.WriteGzipped(&encoded, "", root); err != nil {
		t.Fatal(err)
	}
	loaded, err := decodeLevelData(encoded.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if loaded.AllowCommands {
		t.Fatal("legacy level without allowCommands should default to disabled")
	}
}

func TestSaveManagerStoresPlayersIndependently(t *testing.T) {
	dir := t.TempDir()
	manager, err := NewSaveManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	if err := manager.SaveLevel(&LevelData{Seed: 1234, Time: 500, DayTime: 1200, LevelName: "shared world"}); err != nil {
		t.Fatal(err)
	}

	firstUUID := [16]byte{1, 2, 3}
	secondUUID := [16]byte{4, 5, 6}
	chargedArrow := nbt.NewCompound()
	chargedArrow.Put("id", &nbt.StringTag{Value: "minecraft:tipped_arrow"})
	chargedArrow.Put("count", &nbt.IntTag{Value: 1})
	potionContents := nbt.NewCompound()
	potionContents.Put("potion", &nbt.StringTag{Value: "minecraft:strong_poison"})
	chargedArrowItemComponents := nbt.NewCompound()
	chargedArrowItemComponents.Put("minecraft:potion_contents", potionContents)
	chargedArrow.Put("components", chargedArrowItemComponents)
	crossbowComponents := nbt.NewCompound()
	crossbowComponents.Put("minecraft:charged_projectiles", &nbt.ListTag{ElementType: nbt.TagCompound, Elements: []nbt.Tag{chargedArrow}})
	first := &PlayerSaveData{
		X: 12.5, Y: 70, Z: -3.25, Yaw: 90, Health: 17, Air: 240, Hunger: 15,
		Saturation: 4.5, GameMode: 1,
		Inventory: []SavedItemStack{{Slot: 0, ItemID: inventory.ItemCrossbow, Count: 1, Components: crossbowComponents}},
	}
	second := &PlayerSaveData{
		X: -20, Y: 64, Z: 8, Health: 20, Air: 300, Hunger: 20,
		Saturation: 5, GameMode: 0,
		Inventory: []SavedItemStack{{Slot: 1, ItemID: inventory.ItemIronIngot, Count: 32}},
	}
	if err := manager.SavePlayer(firstUUID, first); err != nil {
		t.Fatalf("save first player: %v", err)
	}
	if err := manager.SavePlayer(secondUUID, second); err != nil {
		t.Fatalf("save second player: %v", err)
	}

	gotFirst, err := manager.LoadPlayer(firstUUID)
	if err != nil {
		t.Fatalf("load first player: %v", err)
	}
	gotSecond, err := manager.LoadPlayer(secondUUID)
	if err != nil {
		t.Fatalf("load second player: %v", err)
	}
	if !reflect.DeepEqual(gotFirst, first) || !reflect.DeepEqual(gotSecond, second) {
		t.Fatalf("player data was not preserved independently:\nfirst:  got %#v\nwant:   %#v\nsecond: got %#v\nwant:   %#v", gotFirst, first, gotSecond, second)
	}
	missing, err := manager.LoadPlayer([16]byte{7, 8, 9})
	if err != nil || missing != nil {
		t.Fatalf("missing player should load as nil without error, got %#v, %v", missing, err)
	}

	level, err := manager.LoadLevel()
	if err != nil {
		t.Fatal(err)
	}
	if level.Seed != 1234 || level.Time != 500 || level.LevelName != "shared world" || level.Player != nil {
		t.Fatalf("per-player saves changed global level metadata: %#v", level)
	}
}

func TestSaveLevelRejectsInvalidBundleWithoutReplacingSave(t *testing.T) {
	tmpDir := t.TempDir()
	sm, err := NewSaveManager(tmpDir)
	if err != nil {
		t.Fatalf("NewSaveManager failed: %v", err)
	}
	defer sm.Close()
	baseline := &LevelData{
		Seed: 9, LevelName: "preserve me", GameMode: 0,
		Player: &PlayerSaveData{X: 1, Y: 64, Z: 2, Health: 20, Hunger: 20, Saturation: 5},
	}
	if err := sm.SaveLevel(baseline); err != nil {
		t.Fatalf("save baseline: %v", err)
	}
	path := filepath.Join(tmpDir, "level.dat")
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read baseline: %v", err)
	}
	badPayload := [inventory.BundleCapacity]inventory.BundleContentStack{}
	badPayload[0] = inventory.BundleContentStack{ItemID: inventory.ItemStone, Count: 65}
	invalid := *baseline
	player := *baseline.Player
	player.Inventory = []SavedItemStack{{Slot: 0, ItemID: inventory.ItemBundle, Count: 1, BundleContents: badPayload, BundleContentCount: 1}}
	invalid.Player = &player
	if err := sm.SaveLevel(&invalid); err == nil {
		t.Fatal("SaveLevel accepted an overfull bundle")
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read preserved save: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("rejected bundle save modified the previous level.dat")
	}
}

func TestSaveLevelRejectsInvalidFurnaceWithoutReplacingSave(t *testing.T) {
	manager, err := NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	baseline := &LevelData{Seed: 12, LevelName: "furnace preservation", GameMode: 0,
		Furnaces: []SavedFurnace{{X: 1, Y: 64, Z: 2, InputID: 15, InputCount: 1, CookTimeTotal: 200}}}
	if err := manager.SaveLevel(baseline); err != nil {
		t.Fatalf("save baseline: %v", err)
	}
	path := filepath.Join(manager.worldDir, "level.dat")
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	invalid := *baseline
	invalid.Furnaces = append([]SavedFurnace(nil), baseline.Furnaces...)
	invalid.Furnaces[0].InputCount = inventory.GetMaxStackSize(15) + 1
	if err := manager.SaveLevel(&invalid); err == nil {
		t.Fatal("SaveLevel accepted an overstacked furnace input")
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("rejected furnace save modified the previous level.dat")
	}
}

func TestSaveLevelRejectsNarrowingAndNonFiniteValuesWithoutReplacingSave(t *testing.T) {
	tmpDir := t.TempDir()
	sm, err := NewSaveManager(tmpDir)
	if err != nil {
		t.Fatalf("NewSaveManager failed: %v", err)
	}
	defer sm.Close()
	baseline := &LevelData{
		Seed: 9, LevelName: "preserve me", GameMode: 0,
		Player: &PlayerSaveData{
			X: 1, Y: 64, Z: 2, Health: 20, Hunger: 20, Saturation: 5,
			Inventory: []SavedItemStack{{Slot: 0, ItemID: 1, Count: 1}},
		},
	}
	if err := sm.SaveLevel(baseline); err != nil {
		t.Fatalf("save baseline: %v", err)
	}
	path := filepath.Join(tmpDir, "level.dat")
	wantBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read baseline: %v", err)
	}
	tests := []struct {
		name   string
		mutate func(*LevelData)
	}{
		{"count exceeds signed byte", func(data *LevelData) { data.Player.Inventory[0].Count = 128 }},
		{"count exceeds item stack limit", func(data *LevelData) {
			data.Player.Inventory[0].Count = inventory.GetMaxStackSize(data.Player.Inventory[0].ItemID) + 1
		}},
		{"hunger exceeds vanilla limit", func(data *LevelData) { data.Player.Hunger = 21 }},
		{"health exceeds supported limit", func(data *LevelData) { data.Player.Health = 21 }},
		{"saturation exceeds hunger", func(data *LevelData) { data.Player.Saturation = 21 }},
		{"absorption exceeds supported limit", func(data *LevelData) { data.Player.Absorption = 21 }},
		{"position exceeds world border", func(data *LevelData) { data.Player.X = WorldBorderLimit + 1 }},
		{"pitch exceeds supported limit", func(data *LevelData) { data.Player.Pitch = 91 }},
		{"active effects exceed client capacity", func(data *LevelData) {
			data.Player.Effects = make([]PlayerStatusEffect, 17)
			for i := range data.Player.Effects {
				data.Player.Effects[i] = PlayerStatusEffect{ID: "minecraft:speed", DurationTicks: 100, Amplifier: 0}
			}
		}},
		{"slot exceeds signed byte", func(data *LevelData) { data.Player.Inventory[0].Slot = 128 }},
		{"damage exceeds signed short", func(data *LevelData) { data.Player.Inventory[0].Damage = 32768 }},
		{"non-finite player position", func(data *LevelData) { data.Player.X = math.NaN() }},
		{"non-finite player health", func(data *LevelData) { data.Player.Health = float32(math.Inf(1)) }},
		{"duplicate inventory slot", func(data *LevelData) { data.Player.Inventory = append(data.Player.Inventory, data.Player.Inventory[0]) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			invalid := *baseline
			player := *baseline.Player
			player.Inventory = append([]SavedItemStack(nil), baseline.Player.Inventory...)
			player.Armor = append([]SavedItemStack(nil), baseline.Player.Armor...)
			invalid.Player = &player
			test.mutate(&invalid)
			if err := sm.SaveLevel(&invalid); err == nil {
				t.Fatal("SaveLevel accepted data that would wrap or serialize invalid values")
			}
			gotBytes, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read preserved save: %v", err)
			}
			if !bytes.Equal(gotBytes, wantBytes) {
				t.Fatal("rejected save modified the previous level.dat")
			}
		})
	}
}

func TestLoadLevelRejectsMalformedPlayerDataWithoutReplacingSave(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*testing.T, *nbt.CompoundTag)
	}{
		{
			name: "inventory has wrong tag type",
			mutate: func(_ *testing.T, player *nbt.CompoundTag) {
				player.Put("Inventory", &nbt.StringTag{Value: "not an inventory list"})
			},
		},
		{
			name: "stack has wrong count tag type",
			mutate: func(t *testing.T, player *nbt.CompoundTag) {
				list, ok := player.Get("Inventory").(*nbt.ListTag)
				if !ok || len(list.Elements) == 0 {
					t.Fatal("saved inventory list missing")
				}
				item := list.Elements[0].(*nbt.CompoundTag)
				item.Put("Count", &nbt.StringTag{Value: "64"})
			},
		},
		{
			name: "stack has zero count",
			mutate: func(t *testing.T, player *nbt.CompoundTag) {
				list := player.Get("Inventory").(*nbt.ListTag)
				item := list.Elements[0].(*nbt.CompoundTag)
				item.Put("Count", &nbt.ByteTag{Value: 0})
			},
		},
		{
			name: "stack exceeds item stack limit",
			mutate: func(t *testing.T, player *nbt.CompoundTag) {
				list := player.Get("Inventory").(*nbt.ListTag)
				item := list.Elements[0].(*nbt.CompoundTag)
				item.Put("Count", &nbt.ByteTag{Value: int8(inventory.GetMaxStackSize(inventory.ItemStone) + 1)})
			},
		},
		{
			name: "player hunger exceeds vanilla limit",
			mutate: func(_ *testing.T, player *nbt.CompoundTag) {
				player.Put("foodLevel", &nbt.IntTag{Value: 21})
			},
		},
		{
			name: "player health exceeds supported limit",
			mutate: func(_ *testing.T, player *nbt.CompoundTag) {
				player.Put("Health", &nbt.FloatTag{Value: 21})
			},
		},
		{
			name: "player saturation exceeds hunger",
			mutate: func(_ *testing.T, player *nbt.CompoundTag) {
				player.Put("foodSaturationLevel", &nbt.FloatTag{Value: 21})
			},
		},
		{
			name: "player absorption exceeds supported limit",
			mutate: func(_ *testing.T, player *nbt.CompoundTag) {
				player.Put("AbsorptionAmount", &nbt.FloatTag{Value: 21})
			},
		},
		{
			name: "experience level has wrong tag type",
			mutate: func(_ *testing.T, player *nbt.CompoundTag) {
				player.Put("XpLevel", &nbt.StringTag{Value: "12"})
			},
		},
		{
			name: "experience progress is outside vanilla range",
			mutate: func(_ *testing.T, player *nbt.CompoundTag) {
				player.Put("XpP", &nbt.FloatTag{Value: 1.1})
			},
		},
		{
			name: "experience points disagree with vanilla progress",
			mutate: func(_ *testing.T, player *nbt.CompoundTag) {
				player.Put("MinecraftGoExpPoints", &nbt.IntTag{Value: 1})
			},
		},
		{
			name: "cumulative experience is negative",
			mutate: func(_ *testing.T, player *nbt.CompoundTag) {
				player.Put("XpTotal", &nbt.IntTag{Value: -1})
			},
		},
		{
			name: "player position exceeds world border",
			mutate: func(t *testing.T, player *nbt.CompoundTag) {
				list, ok := player.Get("Pos").(*nbt.ListTag)
				if !ok || len(list.Elements) != 3 {
					t.Fatal("saved Pos list missing")
				}
				list.Elements[0] = &nbt.DoubleTag{Value: float64(WorldBorderLimit + 1)}
			},
		},
		{
			name: "player pitch exceeds supported limit",
			mutate: func(t *testing.T, player *nbt.CompoundTag) {
				list, ok := player.Get("Rotation").(*nbt.ListTag)
				if !ok || len(list.Elements) != 2 {
					t.Fatal("saved Rotation list missing")
				}
				list.Elements[1] = &nbt.FloatTag{Value: 91}
			},
		},
		{
			name: "active effects exceed client capacity",
			mutate: func(_ *testing.T, player *nbt.CompoundTag) {
				effects := &nbt.ListTag{ElementType: nbt.TagCompound, Elements: make([]nbt.Tag, 17)}
				for i := range effects.Elements {
					effect := nbt.NewCompound()
					effect.Put("id", &nbt.StringTag{Value: "minecraft:speed"})
					effect.Put("duration", &nbt.IntTag{Value: 100})
					effect.Put("amplifier", &nbt.ByteTag{Value: 0})
					effects.Elements[i] = effect
				}
				player.Put("ActiveEffects", effects)
			},
		},
		{
			name: "stack has invalid item id",
			mutate: func(t *testing.T, player *nbt.CompoundTag) {
				list := player.Get("Inventory").(*nbt.ListTag)
				item := list.Elements[0].(*nbt.CompoundTag)
				item.Put("id", &nbt.IntTag{Value: 0})
			},
		},
		{
			name: "stack is incomplete",
			mutate: func(t *testing.T, player *nbt.CompoundTag) {
				list := player.Get("Inventory").(*nbt.ListTag)
				item := list.Elements[0].(*nbt.CompoundTag)
				delete(item.Value, "id")
			},
		},
		{
			name: "duplicate stack slots",
			mutate: func(t *testing.T, player *nbt.CompoundTag) {
				list, ok := player.Get("Inventory").(*nbt.ListTag)
				if !ok || len(list.Elements) == 0 {
					t.Fatal("saved inventory list missing")
				}
				list.Elements = append(list.Elements, list.Elements[0])
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			manager, err := NewSaveManager(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer manager.Close()
			baseline := &LevelData{Seed: 42, LevelName: "inventory preservation", GameMode: 0,
				Player: &PlayerSaveData{X: 1, Y: 64, Z: 2, Health: 20, Hunger: 20, Saturation: 5,
					Inventory: []SavedItemStack{{Slot: 0, ItemID: 1, Count: 64}}}}
			if err := manager.SaveLevel(baseline); err != nil {
				t.Fatal(err)
			}

			path := filepath.Join(dir, "level.dat")
			encoded, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			_, root, err := nbt.ReadGzipped(bytes.NewReader(encoded))
			if err != nil {
				t.Fatal(err)
			}
			dataTag := root.Get("Data").(*nbt.CompoundTag)
			player := dataTag.Get("Player").(*nbt.CompoundTag)
			test.mutate(t, player)

			var malformed bytes.Buffer
			if err := nbt.WriteGzipped(&malformed, "", root); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, malformed.Bytes(), 0o600); err != nil {
				t.Fatal(err)
			}
			preserved, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := manager.LoadLevel(); err == nil {
				t.Fatal("LoadLevel accepted malformed player data instead of refusing a lossy load")
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(after, preserved) {
				t.Fatal("rejected malformed inventory modified level.dat")
			}
		})
	}
}

func TestSaveLevelPreservesUnknownTagsAndRefusesUnreadableExistingFile(t *testing.T) {
	t.Run("preserves unknown world and player tags", func(t *testing.T) {
		dir := t.TempDir()
		manager, err := NewSaveManager(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer manager.Close()
		level := &LevelData{Seed: 42, LevelName: "preserve tags", GameMode: 0,
			Player: &PlayerSaveData{X: 1, Y: 64, Z: 2, Health: 20, Hunger: 20, Saturation: 5,
				Inventory: []SavedItemStack{{Slot: 0, ItemID: 1, Count: 1}}}}
		if err := manager.SaveLevel(level); err != nil {
			t.Fatal(err)
		}

		path := filepath.Join(dir, "level.dat")
		encoded, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		_, root, err := nbt.ReadGzipped(bytes.NewReader(encoded))
		if err != nil {
			t.Fatal(err)
		}
		dataTag := root.Get("Data").(*nbt.CompoundTag)
		dataTag.Put("CustomWorldTag", &nbt.StringTag{Value: "keep-world"})
		playerTag := dataTag.Get("Player").(*nbt.CompoundTag)
		playerTag.Put("CustomPlayerTag", &nbt.StringTag{Value: "keep-player"})
		var withUnknownTags bytes.Buffer
		if err := nbt.WriteGzipped(&withUnknownTags, "", root); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, withUnknownTags.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}

		level.Time = 99
		level.Player.X = 15
		if err := manager.SaveLevel(level); err != nil {
			t.Fatalf("save updated level: %v", err)
		}
		updated, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		_, updatedRoot, err := nbt.ReadGzipped(bytes.NewReader(updated))
		if err != nil {
			t.Fatal(err)
		}
		updatedData := updatedRoot.Get("Data").(*nbt.CompoundTag)
		if got := updatedData.GetString("CustomWorldTag"); got != "keep-world" {
			t.Fatalf("unknown world tag = %q, want keep-world", got)
		}
		updatedPlayer := updatedData.Get("Player").(*nbt.CompoundTag)
		if got := updatedPlayer.GetString("CustomPlayerTag"); got != "keep-player" {
			t.Fatalf("unknown player tag = %q, want keep-player", got)
		}
		if got := updatedData.GetLong("Time"); got != 99 {
			t.Fatalf("known world field Time = %d, want 99", got)
		}
	})

	t.Run("preserves unreadable existing level.dat", func(t *testing.T) {
		dir := t.TempDir()
		manager, err := NewSaveManager(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer manager.Close()
		path := filepath.Join(dir, "level.dat")
		corrupt := []byte("not a gzip encoded NBT save")
		if err := os.WriteFile(path, corrupt, 0o600); err != nil {
			t.Fatal(err)
		}
		level := &LevelData{Seed: 42, LevelName: "must not replace corruption", GameMode: 0}
		if err := manager.SaveLevel(level); err == nil {
			t.Fatal("SaveLevel replaced an unreadable existing level.dat")
		}
		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(after, corrupt) {
			t.Fatal("refusing to save modified the unreadable level.dat")
		}
	})

	t.Run("refuses to replace malformed player inventory", func(t *testing.T) {
		dir := t.TempDir()
		manager, err := NewSaveManager(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer manager.Close()
		level := &LevelData{Seed: 42, LevelName: "keep malformed inventory", GameMode: 0,
			Player: &PlayerSaveData{X: 1, Y: 64, Z: 2, Health: 20, Hunger: 20, Saturation: 5,
				Inventory: []SavedItemStack{{Slot: 0, ItemID: 1, Count: 1}}}}
		if err := manager.SaveLevel(level); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "level.dat")
		encoded, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		_, root, err := nbt.ReadGzipped(bytes.NewReader(encoded))
		if err != nil {
			t.Fatal(err)
		}
		dataTag := root.Get("Data").(*nbt.CompoundTag)
		playerTag := dataTag.Get("Player").(*nbt.CompoundTag)
		inventory := playerTag.Get("Inventory").(*nbt.ListTag)
		inventory.Elements[0].(*nbt.CompoundTag).Put("Count", &nbt.StringTag{Value: "1"})
		var malformed bytes.Buffer
		if err := nbt.WriteGzipped(&malformed, "", root); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, malformed.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		preserved, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := manager.SaveLevel(level); err == nil {
			t.Fatal("SaveLevel replaced a malformed player inventory")
		}
		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(after, preserved) {
			t.Fatal("refusing to save modified malformed player inventory")
		}
	})
}

func TestSaveLevelPreservesExistingPlayerStateThatWouldBeClamped(t *testing.T) {
	dir := t.TempDir()
	manager, err := NewSaveManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	level := &LevelData{Seed: 42, LevelName: "keep invalid player state", GameMode: 0,
		Player: &PlayerSaveData{X: 1, Y: 64, Z: 2, Health: 20, Hunger: 20, Saturation: 5}}
	if err := manager.SaveLevel(level); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "level.dat")
	encoded, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	_, root, err := nbt.ReadGzipped(bytes.NewReader(encoded))
	if err != nil {
		t.Fatal(err)
	}
	player := root.Get("Data").(*nbt.CompoundTag).Get("Player").(*nbt.CompoundTag)
	player.Put("Health", &nbt.FloatTag{Value: 25})
	var malformed bytes.Buffer
	if err := nbt.WriteGzipped(&malformed, "", root); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, malformed.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	preserved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	level.Time++
	if err := manager.SaveLevel(level); err == nil {
		t.Fatal("SaveLevel overwrote a player health value that the client would clamp")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after, preserved) {
		t.Fatal("refusing to save modified the existing invalid player state")
	}
}

func TestSaveLevelRotatesLastGoodBackup(t *testing.T) {
	dir := t.TempDir()
	manager, err := NewSaveManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	level := &LevelData{Seed: 1, LevelName: "backup rotation", GameMode: 0}
	if err := manager.SaveLevel(level); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "level.dat")
	firstSave, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	level.Seed = 2
	if err := manager.SaveLevel(level); err != nil {
		t.Fatal(err)
	}
	backupPath := filepath.Join(dir, "level.dat_old")
	backup, err := os.ReadFile(backupPath)
	if err != nil {
		t.Fatalf("read previous-level backup: %v", err)
	}
	if !bytes.Equal(backup, firstSave) {
		t.Fatal("level.dat_old does not contain the prior complete level.dat")
	}
	loaded, err := manager.LoadLevel()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Seed != 2 {
		t.Fatalf("current level seed = %d, want latest value 2", loaded.Seed)
	}

	secondSave, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	level.Seed = 3
	if err := manager.SaveLevel(level); err != nil {
		t.Fatal(err)
	}
	backup, err = os.ReadFile(backupPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(backup, secondSave) {
		t.Fatal("level.dat_old was not rotated to the immediately previous save")
	}
}

func TestLoadLevelRestoresLastGoodBackupWithoutDiscardingCorruptFile(t *testing.T) {
	tests := []struct {
		name        string
		removeLevel bool
		corruptOld  bool
		wantRecover bool
	}{
		{name: "corrupt current level", wantRecover: true},
		{name: "missing current level", removeLevel: true, wantRecover: true},
		{name: "both current and backup corrupt", corruptOld: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			manager, err := NewSaveManager(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer manager.Close()
			level := &LevelData{Seed: 11, LevelName: "recover from backup", GameMode: 0}
			if err := manager.SaveLevel(level); err != nil {
				t.Fatal(err)
			}
			level.Seed = 22
			if err := manager.SaveLevel(level); err != nil {
				t.Fatal(err)
			}

			levelPath := filepath.Join(dir, "level.dat")
			backupPath := levelPath + "_old"
			backupBefore, err := os.ReadFile(backupPath)
			if err != nil {
				t.Fatal(err)
			}
			if test.removeLevel {
				if err := os.Remove(levelPath); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(levelPath, []byte("corrupt-current-level"), 0o600); err != nil {
				t.Fatal(err)
			}
			if test.corruptOld {
				if err := os.WriteFile(backupPath, []byte("corrupt-backup-level"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			currentBefore, currentErr := os.ReadFile(levelPath)
			if currentErr != nil && !os.IsNotExist(currentErr) {
				t.Fatal(currentErr)
			}
			if test.corruptOld {
				backupBefore, err = os.ReadFile(backupPath)
				if err != nil {
					t.Fatal(err)
				}
			}

			loaded, loadErr := manager.LoadLevel()
			if test.wantRecover {
				if loadErr != nil {
					t.Fatalf("LoadLevel failed to recover: %v", loadErr)
				}
				if loaded.Seed != 11 {
					t.Fatalf("recovered level seed = %d, want 11", loaded.Seed)
				}
				restored, err := os.ReadFile(levelPath)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(restored, backupBefore) {
					t.Fatal("restored level.dat does not match the last-good backup")
				}
				if !test.removeLevel {
					archives, err := filepath.Glob(filepath.Join(dir, "level.dat_corrupt-*"))
					if err != nil {
						t.Fatal(err)
					}
					if len(archives) != 1 {
						t.Fatalf("corrupt level archive count = %d, want 1", len(archives))
					}
					archived, err := os.ReadFile(archives[0])
					if err != nil {
						t.Fatal(err)
					}
					if !bytes.Equal(archived, currentBefore) {
						t.Fatal("corrupt current level.dat was not preserved byte-for-byte")
					}
				}
			} else {
				if loadErr == nil {
					t.Fatal("LoadLevel succeeded with both current and backup files corrupt")
				}
				afterCurrent, err := os.ReadFile(levelPath)
				if err != nil {
					t.Fatal(err)
				}
				afterBackup, err := os.ReadFile(backupPath)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(afterCurrent, currentBefore) || !bytes.Equal(afterBackup, backupBefore) {
					t.Fatal("failed recovery modified one of the corrupt source files")
				}
				archives, err := filepath.Glob(filepath.Join(dir, "level.dat_corrupt-*"))
				if err != nil {
					t.Fatal(err)
				}
				if len(archives) != 0 {
					t.Fatal("failed backup validation archived or replaced the current file")
				}
			}
		})
	}
}

func TestLoadLevelReportsNewWorldAsNotExistWithoutBackup(t *testing.T) {
	manager, err := NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	if _, err := manager.LoadLevel(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing level.dat without backup error = %v, want os.ErrNotExist", err)
	}
}

func TestLoadLevelRejectsMalformedArmorEffectsAndAdvancements(t *testing.T) {
	tests := []struct {
		name       string
		rejectSave bool
		mutate     func(*testing.T, *nbt.CompoundTag)
	}{
		{
			name:       "armor list has wrong tag type",
			rejectSave: true,
			mutate: func(_ *testing.T, player *nbt.CompoundTag) {
				player.Put("ArmorItems", &nbt.StringTag{Value: "not armor"})
			},
		},
		{
			name:       "duplicate armor slots",
			rejectSave: true,
			mutate: func(t *testing.T, player *nbt.CompoundTag) {
				list := player.Get("ArmorItems").(*nbt.ListTag)
				list.Elements = append(list.Elements, list.Elements[0])
			},
		},
		{
			name:       "active effects has wrong tag type",
			rejectSave: true,
			mutate: func(_ *testing.T, player *nbt.CompoundTag) {
				player.Put("ActiveEffects", &nbt.StringTag{Value: "not effects"})
			},
		},
		{
			name:       "effect is incomplete",
			rejectSave: true,
			mutate: func(t *testing.T, player *nbt.CompoundTag) {
				list := player.Get("ActiveEffects").(*nbt.ListTag)
				delete(list.Elements[0].(*nbt.CompoundTag).Value, "duration")
			},
		},
		{
			name:       "advancements has wrong tag type",
			rejectSave: true,
			mutate: func(_ *testing.T, player *nbt.CompoundTag) {
				player.Put("Advancements", &nbt.IntTag{Value: 1})
			},
		},
		{
			name:       "advancement element has wrong tag type",
			rejectSave: true,
			mutate: func(t *testing.T, player *nbt.CompoundTag) {
				list := player.Get("Advancements").(*nbt.ListTag)
				list.ElementType = nbt.TagInt
				list.Elements[0] = &nbt.IntTag{Value: 1}
			},
		},
		{
			name:       "position has wrong list shape",
			rejectSave: true,
			mutate: func(_ *testing.T, player *nbt.CompoundTag) {
				player.Put("Pos", &nbt.ListTag{ElementType: nbt.TagDouble, Elements: []nbt.Tag{&nbt.DoubleTag{Value: 1}}})
			},
		},
		{
			name:       "health has wrong tag type",
			rejectSave: true,
			mutate: func(_ *testing.T, player *nbt.CompoundTag) {
				player.Put("Health", &nbt.IntTag{Value: 20})
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			manager, err := NewSaveManager(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer manager.Close()
			level := &LevelData{Seed: 42, LevelName: "player metadata preservation", GameMode: 0,
				Player: &PlayerSaveData{X: 1, Y: 64, Z: 2, Health: 20, Hunger: 20, Saturation: 5,
					Effects:      []PlayerStatusEffect{{ID: "minecraft:regeneration", DurationTicks: 80, Amplifier: 1}},
					Inventory:    []SavedItemStack{{Slot: 0, ItemID: 1, Count: 1}},
					Armor:        []SavedItemStack{{Slot: 0, ItemID: 2, Count: 1}},
					Advancements: []string{"minecraft:story/root"}}}
			if err := manager.SaveLevel(level); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "level.dat")
			encoded, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			_, root, err := nbt.ReadGzipped(bytes.NewReader(encoded))
			if err != nil {
				t.Fatal(err)
			}
			player := root.Get("Data").(*nbt.CompoundTag).Get("Player").(*nbt.CompoundTag)
			test.mutate(t, player)
			var malformed bytes.Buffer
			if err := nbt.WriteGzipped(&malformed, "", root); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, malformed.Bytes(), 0o600); err != nil {
				t.Fatal(err)
			}
			preserved, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := manager.LoadLevel(); err == nil {
				t.Fatal("LoadLevel accepted malformed player metadata")
			}
			if test.rejectSave {
				if err := manager.SaveLevel(level); err == nil {
					t.Fatal("SaveLevel replaced malformed player metadata")
				}
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(after, preserved) {
				t.Fatal("rejected malformed player metadata modified level.dat")
			}
		})
	}
}
