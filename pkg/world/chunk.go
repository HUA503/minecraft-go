package world

import (
	"errors"
	"fmt"
	"math"

	"github.com/HUA503/minecraft-go/pkg/nbt"
)

// MinecraftDataVersion is the chunk/level data version for Java Edition 26.4.1.
const MinecraftDataVersion int32 = 5141

const (
	MinSectionY = -4
	MaxSectionY = 19
	NumSections = 24 // -4 to 19 inclusive (-64 to 319 height)
	ChunkWidth  = 16
	ChunkHeight = 384
	MinWorldY   = -64
	MaxWorldY   = 319
	// Moving entities can travel beyond the buildable sections.
	MinEntityY = -2048
	MaxEntityY = 2048
	// WorldBorderLimit is the vanilla horizontal world border in block coordinates.
	WorldBorderLimit = 29_999_984
)

// ValidBlockCoordinates reports whether a block position is inside the supported
// world height and horizontal world border. Keep this check at mutation and
// network boundaries so malformed coordinates cannot allocate distant chunks.
func ValidBlockCoordinates(x, y, z int32) bool {
	return y >= MinWorldY && y <= MaxWorldY &&
		x >= -WorldBorderLimit && x <= WorldBorderLimit &&
		z >= -WorldBorderLimit && z <= WorldBorderLimit
}

// ChunkPos represents the (X, Z) coordinates of a chunk in chunk space.
type ChunkPos struct {
	X int32
	Z int32
}

func (cp ChunkPos) String() string {
	return fmt.Sprintf("[%d, %d]", cp.X, cp.Z)
}

// BlockPos represents an absolute 3D position in world space.
type BlockPos struct {
	X int32
	Y int32
	Z int32
}

func (bp BlockPos) ToChunkPos() ChunkPos {
	return ChunkPos{
		X: int32(math.Floor(float64(bp.X) / 16.0)),
		Z: int32(math.Floor(float64(bp.Z) / 16.0)),
	}
}

func (bp BlockPos) ToSectionY() int {
	return int(math.Floor(float64(bp.Y)/16.0)) - MinSectionY
}

// Section represents a 16x16x16 sub-chunk section.
type Section struct {
	YIndex      int // 0 to 23
	BlockStates *PalettedContainer
	Biomes      *PalettedContainer
	NonAirCount int
	extraNBT    map[string]nbt.Tag
}

const maxChunkExtraNBTNodes = 600_000
const maxChunkBlockEntities = 1 << 16
const maxChunkEntities = 1 << 16

func cloneChunkNBTTag(tag nbt.Tag, depth int, budget *int) (nbt.Tag, error) {
	if tag == nil {
		return nil, errors.New("nil NBT tag")
	}
	if depth > 256 {
		return nil, errors.New("NBT tag nesting exceeds clone limit")
	}
	*budget--
	if *budget < 0 {
		return nil, errors.New("NBT tag count exceeds clone limit")
	}
	switch value := tag.(type) {
	case *nbt.ByteTag:
		return &nbt.ByteTag{Value: value.Value}, nil
	case *nbt.ShortTag:
		return &nbt.ShortTag{Value: value.Value}, nil
	case *nbt.IntTag:
		return &nbt.IntTag{Value: value.Value}, nil
	case *nbt.LongTag:
		return &nbt.LongTag{Value: value.Value}, nil
	case *nbt.FloatTag:
		return &nbt.FloatTag{Value: value.Value}, nil
	case *nbt.DoubleTag:
		return &nbt.DoubleTag{Value: value.Value}, nil
	case *nbt.ByteArrayTag:
		return &nbt.ByteArrayTag{Value: append([]byte(nil), value.Value...)}, nil
	case *nbt.StringTag:
		return &nbt.StringTag{Value: value.Value}, nil
	case *nbt.IntArrayTag:
		return &nbt.IntArrayTag{Value: append([]int32(nil), value.Value...)}, nil
	case *nbt.LongArrayTag:
		return &nbt.LongArrayTag{Value: append([]int64(nil), value.Value...)}, nil
	case *nbt.ListTag:
		clone := &nbt.ListTag{ElementType: value.ElementType, Elements: make([]nbt.Tag, len(value.Elements))}
		for i, element := range value.Elements {
			copied, err := cloneChunkNBTTag(element, depth+1, budget)
			if err != nil {
				return nil, fmt.Errorf("clone list element %d: %w", i, err)
			}
			clone.Elements[i] = copied
		}
		return clone, nil
	case *nbt.CompoundTag:
		clone := nbt.NewCompound()
		for name, child := range value.Value {
			copied, err := cloneChunkNBTTag(child, depth+1, budget)
			if err != nil {
				return nil, fmt.Errorf("clone compound field %q: %w", name, err)
			}
			clone.Put(name, copied)
		}
		return clone, nil
	default:
		return nil, fmt.Errorf("unsupported NBT tag type %T", tag)
	}
}

func cloneChunkExtraNBT(source map[string]nbt.Tag) (map[string]nbt.Tag, error) {
	if len(source) == 0 {
		return nil, nil
	}
	clone := make(map[string]nbt.Tag, len(source))
	budget := maxChunkExtraNBTNodes
	for name, tag := range source {
		copied, err := cloneChunkNBTTag(tag, 0, &budget)
		if err != nil {
			return nil, fmt.Errorf("clone preserved NBT field %q: %w", name, err)
		}
		clone[name] = copied
	}
	return clone, nil
}

// copyChunkExtraNBTMap detaches the map container while sharing immutable tag
// values. Chunk setters replace tags instead of mutating existing NBT trees.
func copyChunkExtraNBTMap(source map[string]nbt.Tag) map[string]nbt.Tag {
	if len(source) == 0 {
		return nil
	}
	clone := make(map[string]nbt.Tag, len(source))
	for name, tag := range source {
		clone[name] = tag
	}
	return clone
}

func NewSection(yIndex int) *Section {
	return &Section{
		YIndex:      yIndex,
		BlockStates: NewPalettedContainer(4096, 0), // 4096 blocks, default air (0)
		Biomes:      NewPalettedContainer(64, 1),   // 64 biomes (4x4x4), default plains (1)
	}
}

func (s *Section) GetBlock(localX, localY, localZ int) int32 {
	if s == nil || s.BlockStates == nil || localX < 0 || localX >= ChunkWidth || localY < 0 || localY >= ChunkWidth || localZ < 0 || localZ >= ChunkWidth {
		return 0
	}
	idx := (localY << 8) | (localZ << 4) | localX
	return s.BlockStates.Get(idx)
}

func (s *Section) SetBlock(localX, localY, localZ int, state int32) {
	if s == nil || localX < 0 || localX >= ChunkWidth || localY < 0 || localY >= ChunkWidth || localZ < 0 || localZ >= ChunkWidth || state < 0 {
		return
	}
	if s.BlockStates == nil {
		s.BlockStates = NewPalettedContainer(4096, 0)
	}
	idx := (localY << 8) | (localZ << 4) | localX
	previous := s.BlockStates.Get(idx)
	if previous == 0 && state != 0 {
		s.NonAirCount++
	} else if previous != 0 && state == 0 {
		s.NonAirCount--
	}
	s.BlockStates.Set(idx, state)
}

// IsEmpty reports whether a section contains only air blocks.
func (s *Section) IsEmpty() bool {
	return s == nil || s.NonAirCount == 0
}

func (s *Section) SetBiome(bx, by, bz int, biomeID int32) {
	if s == nil || bx < 0 || bx >= 4 || by < 0 || by >= 4 || bz < 0 || bz >= 4 || biomeID < 0 {
		return
	}
	idx := (by << 4) | (bz << 2) | bx
	if s.Biomes == nil {
		s.Biomes = NewPalettedContainer(64, 1)
	}
	s.Biomes.Set(idx, biomeID)
}

func (s *Section) GetBiome(bx, by, bz int) int32 {
	if s == nil || bx < 0 || bx >= 4 || by < 0 || by >= 4 || bz < 0 || bz >= 4 {
		return 1
	}
	idx := (by << 4) | (bz << 2) | bx
	if s.Biomes != nil {
		return s.Biomes.Get(idx)
	}
	return 1
}

// Chunk represents a full 16x384x16 vertical column of 24 sections.
type Chunk struct {
	Pos      ChunkPos
	Sections [NumSections]*Section
	IsDirty  bool
	Revision uint64
	// LoadedFromStorage marks chunks loaded from or committed to a saved
	// region. This runtime flag is intentionally not serialized to chunk NBT.
	LoadedFromStorage bool
	ModifiedBlocks    map[BlockPos]int32
	extraNBT          map[string]nbt.Tag
}

func NewChunk(pos ChunkPos) *Chunk {
	c := &Chunk{
		Pos:            pos,
		ModifiedBlocks: make(map[BlockPos]int32),
	}
	for i := 0; i < NumSections; i++ {
		c.Sections[i] = NewSection(i)
	}
	return c
}

// Clone creates a detached chunk snapshot suitable for serialization while
// the live world continues to receive edits.
func (c *Chunk) Clone() *Chunk {
	if c == nil {
		return nil
	}
	clone := &Chunk{
		Pos:               c.Pos,
		IsDirty:           c.IsDirty,
		Revision:          c.Revision,
		LoadedFromStorage: c.LoadedFromStorage,
		extraNBT:          copyChunkExtraNBTMap(c.extraNBT),
	}
	if len(c.ModifiedBlocks) > 0 {
		clone.ModifiedBlocks = make(map[BlockPos]int32, len(c.ModifiedBlocks))
		for pos, state := range c.ModifiedBlocks {
			clone.ModifiedBlocks[pos] = state
		}
	}
	clonePalette := func(source *PalettedContainer) *PalettedContainer {
		if source == nil {
			return nil
		}
		return &PalettedContainer{
			Capacity: source.Capacity,
			Palette:  append([]int32(nil), source.Palette...),
			Data:     append([]int32(nil), source.Data...),
		}
	}
	for i, section := range c.Sections {
		if section == nil {
			continue
		}
		clone.Sections[i] = &Section{
			YIndex:      section.YIndex,
			BlockStates: clonePalette(section.BlockStates),
			Biomes:      clonePalette(section.Biomes),
			NonAirCount: section.NonAirCount,
			extraNBT:    copyChunkExtraNBTMap(section.extraNBT),
		}
	}
	return clone
}

// HasPersistedContent reports whether a clean chunk contains anything that a
// generator must not replace: blocks, non-default biomes, tracked edits, or
// preserved root NBT. A freshly allocated empty chunk returns false.
func (c *Chunk) HasPersistedContent() bool {
	if c == nil {
		return false
	}
	if len(c.ModifiedBlocks) > 0 || len(c.extraNBT) > 0 {
		return true
	}
	for _, section := range c.Sections {
		if section == nil {
			continue
		}
		if !section.IsEmpty() {
			return true
		}
		if len(section.extraNBT) > 0 {
			return true
		}
		if section.Biomes != nil {
			for index := 0; index < 64; index++ {
				if section.Biomes.Get(index) != 1 {
					return true
				}
			}
		}
	}
	return false
}

// ExtraNBT returns a detached copy of an opaque root-level chunk tag. Callers
// use this for namespaced data the engine understands while preserving all
// unrelated vanilla and third-party chunk fields.
func (c *Chunk) ExtraNBT(name string) (nbt.Tag, bool, error) {
	if c == nil || c.extraNBT == nil {
		return nil, false, nil
	}
	tag, ok := c.extraNBT[name]
	if !ok {
		return nil, false, nil
	}
	budget := maxChunkExtraNBTNodes
	copyTag, err := cloneChunkNBTTag(tag, 0, &budget)
	if err != nil {
		return nil, false, err
	}
	return copyTag, true, nil
}

// SetExtraNBT replaces or removes an opaque root-level chunk tag. Reserved
// fields are written by Chunk.ToNBT and cannot be overridden through this API.
func (c *Chunk) SetExtraNBT(name string, tag nbt.Tag) error {
	if c == nil {
		return errors.New("cannot set extra NBT on a nil chunk")
	}
	if name == "" {
		return errors.New("extra NBT name cannot be empty")
	}
	switch name {
	case "DataVersion", "xPos", "yPos", "zPos", "Status", "sections", "ModifiedBlocks",
		"block_entities", "entities", "block_ticks", "fluid_ticks", "structures", "Heightmaps",
		"CarvingMasks", "below_zero_retrogen", "isLightOn", "InhabitedTime", "LastUpdate",
		"PostProcessing", "ToBeTicked", "LiquidTicks", "UpgradeData", "blending_data":
		return fmt.Errorf("cannot replace reserved chunk NBT field %q", name)
	}
	candidate := make(map[string]nbt.Tag, len(c.extraNBT)+1)
	for existingName, existingTag := range c.extraNBT {
		candidate[existingName] = existingTag
	}
	if tag == nil {
		delete(candidate, name)
	} else {
		candidate[name] = tag
	}
	cloned, err := cloneChunkExtraNBT(candidate)
	if err != nil {
		return fmt.Errorf("set extra chunk NBT field %q: %w", name, err)
	}
	c.extraNBT = cloned
	c.IsDirty = true
	c.Revision++
	return nil
}

// MergePreservedMetadataFrom copies opaque root/section NBT and biome palettes
// from an already installed chunk into a regenerated candidate. Existing data
// wins on key collisions because it came from the chunk already visible to the
// running world.
func (c *Chunk) MergePreservedMetadataFrom(source *Chunk) error {
	if c == nil || source == nil {
		return nil
	}
	root, err := cloneChunkExtraNBT(source.extraNBT)
	if err != nil {
		return fmt.Errorf("clone source chunk metadata: %w", err)
	}
	if len(root) > 0 {
		if c.extraNBT == nil {
			c.extraNBT = make(map[string]nbt.Tag, len(root))
		}
		for name, tag := range root {
			c.extraNBT[name] = tag
		}
	}
	for index, sourceSection := range source.Sections {
		if sourceSection == nil {
			continue
		}
		if c.Sections[index] == nil {
			c.Sections[index] = NewSection(index)
		}
		targetSection := c.Sections[index]
		if sourceSection.Biomes != nil {
			targetSection.Biomes = &PalettedContainer{
				Capacity: sourceSection.Biomes.Capacity,
				Palette:  append([]int32(nil), sourceSection.Biomes.Palette...),
				Data:     append([]int32(nil), sourceSection.Biomes.Data...),
			}
		}
		sectionExtras, err := cloneChunkExtraNBT(sourceSection.extraNBT)
		if err != nil {
			return fmt.Errorf("clone source section %d metadata: %w", index, err)
		}
		if len(sectionExtras) == 0 {
			continue
		}
		if targetSection.extraNBT == nil {
			targetSection.extraNBT = make(map[string]nbt.Tag, len(sectionExtras))
		}
		for name, tag := range sectionExtras {
			targetSection.extraNBT[name] = tag
		}
	}
	return nil
}

// GetBlock returns the block state ID at absolute world coordinates.
func (c *Chunk) GetBlock(x, y, z int32) int32 {
	if c == nil || !ValidBlockCoordinates(x, y, z) || (BlockPos{X: x, Y: y, Z: z}).ToChunkPos() != c.Pos {
		return 0 // Air
	}
	secIdx := int(math.Floor(float64(y)/16.0)) - MinSectionY
	if secIdx < 0 || secIdx >= NumSections {
		return 0
	}
	localX := int(x & 15)
	localY := int(y & 15)
	localZ := int(z & 15)
	return c.Sections[secIdx].GetBlock(localX, localY, localZ)
}

// SetBlock sets the block state ID at absolute world coordinates.
func (c *Chunk) SetBlock(x, y, z int32, state int32) {
	if c == nil || !ValidBlockCoordinates(x, y, z) || (BlockPos{X: x, Y: y, Z: z}).ToChunkPos() != c.Pos || state < 0 {
		return
	}
	secIdx := int(math.Floor(float64(y)/16.0)) - MinSectionY
	if secIdx < 0 || secIdx >= NumSections {
		return
	}
	localX := int(x & 15)
	localY := int(y & 15)
	localZ := int(z & 15)
	if c.Sections[secIdx] == nil {
		c.Sections[secIdx] = NewSection(secIdx)
	}
	c.Sections[secIdx].SetBlock(localX, localY, localZ, state)
	c.IsDirty = true
	c.Revision++
	if c.ModifiedBlocks == nil {
		c.ModifiedBlocks = make(map[BlockPos]int32)
	}
	c.ModifiedBlocks[BlockPos{X: x, Y: y, Z: z}] = state
}

// BlockEntities returns detached copies of the chunk's standard block_entities
// list. Unknown entity payload fields remain intact when callers update it.
func (c *Chunk) BlockEntities() ([]*nbt.CompoundTag, error) {
	if c == nil || c.extraNBT == nil {
		return nil, nil
	}
	raw := c.extraNBT["block_entities"]
	if raw == nil {
		return nil, nil
	}
	list, ok := raw.(*nbt.ListTag)
	if !ok || list.ElementType != nbt.TagCompound {
		return nil, errors.New("invalid chunk block_entities list")
	}
	if len(list.Elements) > maxChunkBlockEntities {
		return nil, fmt.Errorf("chunk block_entities count %d exceeds limit", len(list.Elements))
	}
	result := make([]*nbt.CompoundTag, 0, len(list.Elements))
	budget := maxChunkExtraNBTNodes
	seen := make(map[BlockPos]struct{}, len(list.Elements))
	for index, element := range list.Elements {
		compound, ok := element.(*nbt.CompoundTag)
		if !ok || compound == nil {
			return nil, fmt.Errorf("invalid chunk block_entities entry %d", index)
		}
		id, idOK := compound.Get("id").(*nbt.StringTag)
		x, xOK := compound.Get("x").(*nbt.IntTag)
		y, yOK := compound.Get("y").(*nbt.IntTag)
		z, zOK := compound.Get("z").(*nbt.IntTag)
		pos := BlockPos{}
		if x != nil {
			pos.X = x.Value
		}
		if y != nil {
			pos.Y = y.Value
		}
		if z != nil {
			pos.Z = z.Value
		}
		if !idOK || id == nil || id.Value == "" || !xOK || x == nil || !yOK || y == nil || !zOK || z == nil ||
			!ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.ToChunkPos() != c.Pos {
			return nil, fmt.Errorf("invalid chunk block_entities entry %d identity or position", index)
		}
		if _, duplicate := seen[pos]; duplicate {
			return nil, fmt.Errorf("duplicate chunk block entity at %v", pos)
		}
		seen[pos] = struct{}{}
		copyTag, err := cloneChunkNBTTag(compound, 0, &budget)
		if err != nil {
			return nil, fmt.Errorf("clone chunk block_entities entry %d: %w", index, err)
		}
		result = append(result, copyTag.(*nbt.CompoundTag))
	}
	return result, nil
}

// SetBlockEntities replaces the standard block_entities list with detached
// copies and marks the chunk dirty for the next save.
func (c *Chunk) SetBlockEntities(entities []*nbt.CompoundTag) error {
	if c == nil {
		return errors.New("cannot set block entities on a nil chunk")
	}
	if len(entities) > maxChunkBlockEntities {
		return fmt.Errorf("chunk block_entities count %d exceeds limit", len(entities))
	}
	list := &nbt.ListTag{ElementType: nbt.TagCompound, Elements: make([]nbt.Tag, 0, len(entities))}
	budget := maxChunkExtraNBTNodes
	seen := make(map[BlockPos]struct{}, len(entities))
	for index, entity := range entities {
		if entity == nil {
			return fmt.Errorf("nil chunk block_entities entry %d", index)
		}
		id, idOK := entity.Get("id").(*nbt.StringTag)
		x, xOK := entity.Get("x").(*nbt.IntTag)
		y, yOK := entity.Get("y").(*nbt.IntTag)
		z, zOK := entity.Get("z").(*nbt.IntTag)
		pos := BlockPos{}
		if x != nil {
			pos.X = x.Value
		}
		if y != nil {
			pos.Y = y.Value
		}
		if z != nil {
			pos.Z = z.Value
		}
		if !idOK || id == nil || id.Value == "" || !xOK || x == nil || !yOK || y == nil || !zOK || z == nil ||
			!ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.ToChunkPos() != c.Pos {
			return fmt.Errorf("invalid chunk block_entities entry %d identity or position", index)
		}
		if _, duplicate := seen[pos]; duplicate {
			return fmt.Errorf("duplicate chunk block entity at %v", pos)
		}
		seen[pos] = struct{}{}
		copyTag, err := cloneChunkNBTTag(entity, 0, &budget)
		if err != nil {
			return fmt.Errorf("clone chunk block_entities entry %d: %w", index, err)
		}
		list.Elements = append(list.Elements, copyTag)
	}
	if c.extraNBT == nil {
		c.extraNBT = make(map[string]nbt.Tag)
	}
	if len(list.Elements) == 0 {
		delete(c.extraNBT, "block_entities")
	} else {
		c.extraNBT["block_entities"] = list
	}
	c.IsDirty = true
	c.Revision++
	return nil
}

// Entities returns detached copies of the chunk's standard entities list.
// Entity payloads are retained verbatim so callers can preserve fields they do
// not model, including passengers, equipment and item data.
func (c *Chunk) Entities() ([]*nbt.CompoundTag, error) {
	if c == nil || c.extraNBT == nil {
		return nil, nil
	}
	raw := c.extraNBT["entities"]
	if raw == nil {
		return nil, nil
	}
	list, ok := raw.(*nbt.ListTag)
	if !ok || (len(list.Elements) > 0 && list.ElementType != nbt.TagCompound) {
		return nil, errors.New("invalid chunk entities list")
	}
	if len(list.Elements) > maxChunkEntities {
		return nil, fmt.Errorf("chunk entities count %d exceeds limit", len(list.Elements))
	}
	result := make([]*nbt.CompoundTag, 0, len(list.Elements))
	budget := maxChunkExtraNBTNodes
	for index, element := range list.Elements {
		compound, ok := element.(*nbt.CompoundTag)
		if !ok || compound == nil {
			return nil, fmt.Errorf("invalid chunk entity entry %d", index)
		}
		if err := validateChunkEntityIdentity(compound, c.Pos); err != nil {
			return nil, fmt.Errorf("invalid chunk entity entry %d: %w", index, err)
		}
		copyTag, err := cloneChunkNBTTag(compound, 0, &budget)
		if err != nil {
			return nil, fmt.Errorf("clone chunk entity entry %d: %w", index, err)
		}
		result = append(result, copyTag.(*nbt.CompoundTag))
	}
	return result, nil
}

// SetEntities replaces the standard entities list with detached copies and
// marks the chunk dirty. Multiple entities may share a block position.
func (c *Chunk) SetEntities(entities []*nbt.CompoundTag) error {
	if c == nil {
		return errors.New("cannot set entities on a nil chunk")
	}
	if len(entities) > maxChunkEntities {
		return fmt.Errorf("chunk entities count %d exceeds limit", len(entities))
	}
	list := &nbt.ListTag{ElementType: nbt.TagCompound, Elements: make([]nbt.Tag, 0, len(entities))}
	budget := maxChunkExtraNBTNodes
	for index, entity := range entities {
		if entity == nil {
			return fmt.Errorf("nil chunk entity entry %d", index)
		}
		if err := validateChunkEntityIdentity(entity, c.Pos); err != nil {
			return fmt.Errorf("invalid chunk entity entry %d: %w", index, err)
		}
		copyTag, err := cloneChunkNBTTag(entity, 0, &budget)
		if err != nil {
			return fmt.Errorf("clone chunk entity entry %d: %w", index, err)
		}
		list.Elements = append(list.Elements, copyTag)
	}
	if c.extraNBT == nil {
		c.extraNBT = make(map[string]nbt.Tag)
	}
	if len(list.Elements) == 0 {
		delete(c.extraNBT, "entities")
	} else {
		c.extraNBT["entities"] = list
	}
	c.IsDirty = true
	c.Revision++
	return nil
}

func validateChunkEntityIdentity(entity *nbt.CompoundTag, chunkPos ChunkPos) error {
	id, idOK := entity.Get("id").(*nbt.StringTag)
	position, positionOK := entity.Get("Pos").(*nbt.ListTag)
	if !idOK || id == nil || id.Value == "" || !positionOK || position == nil ||
		position.ElementType != nbt.TagDouble || len(position.Elements) != 3 {
		return errors.New("expected nonempty string id and three-double Pos")
	}
	coordinates := [3]int32{}
	for index, tag := range position.Elements {
		double, ok := tag.(*nbt.DoubleTag)
		if !ok || double == nil || math.IsNaN(double.Value) || math.IsInf(double.Value, 0) {
			return fmt.Errorf("invalid Pos coordinate %d", index)
		}
		blockCoordinate := math.Floor(double.Value)
		if blockCoordinate < -WorldBorderLimit || blockCoordinate > WorldBorderLimit ||
			(index == 1 && (double.Value < MinEntityY || double.Value > MaxEntityY)) {
			return fmt.Errorf("Pos coordinate %d is outside supported world bounds", index)
		}
		coordinates[index] = int32(blockCoordinate)
	}
	if (BlockPos{X: coordinates[0], Z: coordinates[2]}).ToChunkPos() != chunkPos {
		return errors.New("Pos is outside owning chunk")
	}
	return nil
}

// SetBiome sets the biome ID for the 4x4 vertical column containing (x, z) at section y.
func (c *Chunk) SetBiome(x, y, z int32, biomeID int32) {
	if c == nil || !ValidBlockCoordinates(x, y, z) || (BlockPos{X: x, Y: y, Z: z}).ToChunkPos() != c.Pos || biomeID < 0 {
		return
	}
	secIdx := int(math.Floor(float64(y)/16.0)) - MinSectionY
	if secIdx < 0 || secIdx >= NumSections {
		return
	}
	sec := c.Sections[secIdx]
	if sec == nil {
		sec = NewSection(secIdx)
		c.Sections[secIdx] = sec
	}
	bx := int((x & 15) >> 2)
	bz := int((z & 15) >> 2)
	for by := 0; by < 4; by++ {
		sec.SetBiome(bx, by, bz, biomeID)
	}
	c.IsDirty = true
	c.Revision++
}

// GetBiome returns the biome ID for the 4x4x4 block volume containing (x, y, z).
func (c *Chunk) GetBiome(x, y, z int32) int32 {
	if c == nil || !ValidBlockCoordinates(x, y, z) || (BlockPos{X: x, Y: y, Z: z}).ToChunkPos() != c.Pos {
		return 1 // Plains
	}
	secIdx := int(math.Floor(float64(y)/16.0)) - MinSectionY
	if secIdx < 0 || secIdx >= NumSections {
		return 1
	}
	sec := c.Sections[secIdx]
	if sec == nil {
		return 1
	}
	bx := int((x & 15) >> 2)
	by := int((y & 15) >> 2)
	bz := int((z & 15) >> 2)
	return sec.GetBiome(bx, by, bz)
}

// ToNBT serializes a Chunk to standard Minecraft Anvil NBT format.
func (c *Chunk) ToNBT() *nbt.CompoundTag {
	root := nbt.NewCompound()
	rootExtras, err := cloneChunkExtraNBT(c.extraNBT)
	if err != nil {
		// Extra tags are validated and detached by ChunkFromNBT. This fallback
		// keeps serialization lossless if an internal caller supplied an invalid
		// tag after construction; the normal path returns detached copies.
		rootExtras = c.extraNBT
	}
	for name, tag := range rootExtras {
		root.Put(name, tag)
	}
	root.Put("DataVersion", &nbt.IntTag{Value: MinecraftDataVersion})
	root.Put("xPos", &nbt.IntTag{Value: c.Pos.X})
	root.Put("yPos", &nbt.IntTag{Value: MinSectionY})
	root.Put("zPos", &nbt.IntTag{Value: c.Pos.Z})
	root.Put("Status", &nbt.StringTag{Value: "minecraft:full"})

	sectionsList := &nbt.ListTag{
		ElementType: nbt.TagCompound,
		Elements:    make([]nbt.Tag, 0, NumSections),
	}

	for i := 0; i < NumSections; i++ {
		sec := c.Sections[i]
		if sec == nil {
			sec = NewSection(i)
		}
		secTag := nbt.NewCompound()
		sectionExtras, err := cloneChunkExtraNBT(sec.extraNBT)
		if err != nil {
			sectionExtras = sec.extraNBT
		}
		for name, tag := range sectionExtras {
			secTag.Put(name, tag)
		}
		secY := int32(i + MinSectionY) // -4 to 19
		secTag.Put("Y", &nbt.ByteTag{Value: int8(secY)})

		secTag.Put("block_states", encodePalettedContainer(sec.BlockStates, true))
		secTag.Put("biomes", encodePalettedContainer(sec.Biomes, false))

		sectionsList.Elements = append(sectionsList.Elements, secTag)
	}

	root.Put("sections", sectionsList)

	return root
}

// ChunkFromNBT parses a Chunk from NBT tag data.
func ChunkFromNBT(tag *nbt.CompoundTag) (*Chunk, error) {
	if tag == nil {
		return nil, errors.New("nil chunk tag")
	}
	xTag, ok := tag.Get("xPos").(*nbt.IntTag)
	if !ok || xTag == nil {
		return nil, errors.New("invalid chunk: missing or non-int xPos")
	}
	zTag, ok := tag.Get("zPos").(*nbt.IntTag)
	if !ok || zTag == nil {
		return nil, errors.New("invalid chunk: missing or non-int zPos")
	}
	x := xTag.Value
	z := zTag.Value
	c := NewChunk(ChunkPos{X: x, Z: z})
	sectionsValue := tag.Get("sections")
	modifiedBlocksValue := tag.Get("ModifiedBlocks")
	if sectionsValue == nil && modifiedBlocksValue == nil {
		return nil, errors.New("invalid chunk: missing sections and ModifiedBlocks payload")
	}
	rootKnown := map[string]struct{}{
		"DataVersion": {}, "xPos": {}, "yPos": {}, "zPos": {}, "Status": {},
		"sections": {}, "ModifiedBlocks": {},
	}
	rootExtraTags := make(map[string]nbt.Tag)
	for name, value := range tag.Value {
		if _, known := rootKnown[name]; !known {
			rootExtraTags[name] = value
		}
	}
	var err error
	c.extraNBT, err = cloneChunkExtraNBT(rootExtraTags)
	if err != nil {
		return nil, err
	}
	if _, err := c.BlockEntities(); err != nil {
		return nil, err
	}
	if _, err := c.Entities(); err != nil {
		return nil, err
	}

	if secValue := sectionsValue; secValue != nil {
		secList, ok := secValue.(*nbt.ListTag)
		if !ok || (len(secList.Elements) > 0 && secList.ElementType != nbt.TagCompound) {
			return nil, errors.New("invalid chunk sections list")
		}
		seenSections := make(map[int]struct{}, len(secList.Elements))
		for sectionIndex, elem := range secList.Elements {
			secTag, ok := elem.(*nbt.CompoundTag)
			if !ok {
				return nil, fmt.Errorf("invalid chunk section %d", sectionIndex)
			}
			var secY int
			if byteY, ok := secTag.Get("Y").(*nbt.ByteTag); ok {
				secY = int(byteY.Value)
			} else if intY, ok := secTag.Get("Y").(*nbt.IntTag); ok {
				secY = int(intY.Value)
			} else {
				return nil, fmt.Errorf("chunk section %d has invalid Y", sectionIndex)
			}
			secIdx := secY - MinSectionY
			if secIdx < 0 || secIdx >= NumSections {
				return nil, fmt.Errorf("chunk section %d has out-of-range Y %d", sectionIndex, secY)
			}
			if _, duplicate := seenSections[secIdx]; duplicate {
				return nil, fmt.Errorf("chunk contains duplicate section Y %d", secY)
			}
			seenSections[secIdx] = struct{}{}
			sec := c.Sections[secIdx]
			sectionExtraTags := make(map[string]nbt.Tag)
			for name, value := range secTag.Value {
				if name != "Y" && name != "BlockStates" && name != "Biomes" && name != "block_states" && name != "biomes" {
					sectionExtraTags[name] = value
				}
			}
			sec.extraNBT, err = cloneChunkExtraNBT(sectionExtraTags)
			if err != nil {
				return nil, fmt.Errorf("chunk section Y %d: %w", secY, err)
			}

			if statesValue := secTag.Get("BlockStates"); statesValue != nil {
				bArr, ok := statesValue.(*nbt.IntArrayTag)
				if !ok || len(bArr.Value) != 4096 {
					return nil, fmt.Errorf("chunk section Y %d has invalid BlockStates", secY)
				}
				for idx, val := range bArr.Value {
					if val < 0 {
						return nil, fmt.Errorf("chunk section Y %d has negative block state", secY)
					}
					localX := idx & 15
					localY := idx >> 8
					localZ := (idx >> 4) & 15
					sec.SetBlock(localX, localY, localZ, val)
				}
			}
			if statesValue := secTag.Get("block_states"); statesValue != nil {
				if err := decodePalettedContainer(statesValue, sec.BlockStates, true); err != nil {
					return nil, fmt.Errorf("chunk section Y %d block_states: %w", secY, err)
				}
				sec.NonAirCount = 0
				for _, state := range sec.BlockStates.Data[:4096] {
					if state != 0 {
						sec.NonAirCount++
					}
				}
			}
			if biomesValue := secTag.Get("Biomes"); biomesValue != nil {
				bArr, ok := biomesValue.(*nbt.IntArrayTag)
				if !ok || len(bArr.Value) != 64 {
					return nil, fmt.Errorf("chunk section Y %d has invalid Biomes", secY)
				}
				for idx, val := range bArr.Value {
					if val < 0 {
						return nil, fmt.Errorf("chunk section Y %d has negative biome ID", secY)
					}
					sec.Biomes.Set(idx, val)
				}
			}
			if biomesValue := secTag.Get("biomes"); biomesValue != nil {
				if err := decodePalettedContainer(biomesValue, sec.Biomes, false); err != nil {
					return nil, fmt.Errorf("chunk section Y %d biomes: %w", secY, err)
				}
			}
		}
	}

	// Also support backwards-compatible "ModifiedBlocks" list tag
	if modValue := modifiedBlocksValue; modValue != nil {
		modBlocks, ok := modValue.(*nbt.ListTag)
		if !ok || (len(modBlocks.Elements) > 0 && modBlocks.ElementType != nbt.TagCompound) {
			return nil, errors.New("invalid ModifiedBlocks list")
		}
		const maxModifiedBlocks = ChunkWidth * ChunkWidth * ChunkHeight
		if len(modBlocks.Elements) > maxModifiedBlocks {
			return nil, fmt.Errorf("ModifiedBlocks count %d exceeds chunk capacity", len(modBlocks.Elements))
		}
		for i, elem := range modBlocks.Elements {
			if bTag, ok := elem.(*nbt.CompoundTag); ok {
				if _, ok := bTag.Get("x").(*nbt.IntTag); !ok {
					return nil, fmt.Errorf("ModifiedBlocks entry %d has invalid x", i)
				}
				if _, ok := bTag.Get("y").(*nbt.IntTag); !ok {
					return nil, fmt.Errorf("ModifiedBlocks entry %d has invalid y", i)
				}
				if _, ok := bTag.Get("z").(*nbt.IntTag); !ok {
					return nil, fmt.Errorf("ModifiedBlocks entry %d has invalid z", i)
				}
				if _, ok := bTag.Get("state").(*nbt.IntTag); !ok {
					return nil, fmt.Errorf("ModifiedBlocks entry %d has invalid state", i)
				}
				bx := bTag.GetInt("x")
				by := bTag.GetInt("y")
				bz := bTag.GetInt("z")
				state := bTag.GetInt("state")
				pos := BlockPos{X: bx, Y: by, Z: bz}
				if !ValidBlockCoordinates(bx, by, bz) || pos.ToChunkPos() != c.Pos || state < 0 {
					return nil, fmt.Errorf("ModifiedBlocks entry %d has invalid position or state", i)
				}
				c.SetBlock(bx, by, bz, state)
			} else {
				return nil, fmt.Errorf("invalid ModifiedBlocks entry %d", i)
			}
		}
	}

	c.IsDirty = false
	return c, nil
}
