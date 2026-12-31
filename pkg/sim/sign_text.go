package sim

import (
	"encoding/json"
	"fmt"
	"log"
	"unicode/utf8"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

const signLineLimit = 384

// SignSnapshot contains the state and plain text needed by a renderer.
type SignSnapshot struct {
	Position     world.BlockPos
	State        int32
	Front        [4]string
	Back         [4]string
	FrontColor   string
	BackColor    string
	FrontGlowing bool
	BackGlowing  bool
}

// SetSignText writes one side of a sign using the current Java sign block
// entity schema. Missing lines are padded with empty strings; more than four
// lines and overlong lines are rejected.
func (e *Engine) SetSignText(pos world.BlockPos, back bool, lines []string) error {
	return e.SetSignTextInDimension(e.GetDimension(), pos, back, lines)
}

// SetSignTextInDimension writes text without changing sign state or orientation.
func (e *Engine) SetSignTextInDimension(dimension int, pos world.BlockPos, back bool, lines []string) error {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return fmt.Errorf("invalid sign position %v", pos)
	}
	if len(lines) > 4 {
		return fmt.Errorf("sign has %d lines; maximum is 4", len(lines))
	}
	var padded [4]string
	copy(padded[:], lines)
	for index, line := range padded {
		if !utf8.ValidString(line) || utf8.RuneCountInString(line) > signLineLimit {
			return fmt.Errorf("sign line %d is invalid or exceeds %d characters", index+1, signLineLimit)
		}
	}
	chunk, err := e.GetChunkInDimensionWithError(dimension, pos.ToChunkPos())
	if err != nil {
		return fmt.Errorf("load sign chunk: %w", err)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if dimension < 0 || dimension >= len(e.DimensionWorlds) || chunk == nil || e.DimensionWorlds[dimension][pos.ToChunkPos()] != chunk {
		return fmt.Errorf("sign chunk %v is not loaded", pos.ToChunkPos())
	}
	if !inventory.IsWoodSignBlock(chunk.GetBlock(pos.X, pos.Y, pos.Z)) {
		return fmt.Errorf("block at %v is not a sign", pos)
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return fmt.Errorf("read sign block entities: %w", err)
	}
	messages, err := signMessages(padded)
	if err != nil {
		return err
	}
	key := "front_text"
	if back {
		key = "back_text"
	}
	merged := make([]*nbt.CompoundTag, 0, len(entities)+1)
	replaced := false
	for _, entity := range entities {
		if blockEntityPosition(entity) == pos {
			id, _ := entity.Get("id").(*nbt.StringTag)
			if !replaced {
				if id == nil || id.Value != "minecraft:sign" {
					empty, err := makeSignBlockEntity(pos, [4]string{})
					if err != nil {
						return err
					}
					entity = empty
				}
				updateSignSideMessages(entity, key, messages)
				merged = append(merged, entity)
				replaced = true
			}
			continue
		}
		merged = append(merged, entity)
	}
	if !replaced {
		empty, err := makeSignBlockEntity(pos, [4]string{})
		if err != nil {
			return err
		}
		updateSignSideMessages(empty, key, messages)
		merged = append(merged, empty)
	}
	if err := chunk.SetBlockEntities(merged); err != nil {
		return fmt.Errorf("write sign block entity: %w", err)
	}
	return nil
}

// SetSignGlowingInDimension toggles the glow flag on one face of a loaded sign
// while preserving its text, color, and other block-entity fields.
func (e *Engine) SetSignGlowingInDimension(dimension int, pos world.BlockPos, back, glowing bool) error {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return fmt.Errorf("invalid sign position %v", pos)
	}
	chunk, err := e.GetChunkInDimensionWithError(dimension, pos.ToChunkPos())
	if err != nil {
		return fmt.Errorf("load sign chunk: %w", err)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if dimension < 0 || dimension >= len(e.DimensionWorlds) || chunk == nil || e.DimensionWorlds[dimension][pos.ToChunkPos()] != chunk || !inventory.IsWoodSignBlock(chunk.GetBlock(pos.X, pos.Y, pos.Z)) {
		return fmt.Errorf("block at %v is not a loaded sign", pos)
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return fmt.Errorf("read sign block entities: %w", err)
	}
	sideName := "front_text"
	if back {
		sideName = "back_text"
	}
	found := false
	for _, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if blockEntityPosition(entity) != pos || id == nil || id.Value != "minecraft:sign" {
			continue
		}
		side, ok := entity.Get(sideName).(*nbt.CompoundTag)
		if !ok || side == nil {
			emptyMessages, _ := signMessages([4]string{})
			side = defaultSignSide(emptyMessages)
		}
		value := int8(0)
		if glowing {
			value = 1
		}
		side.Put("has_glowing_text", &nbt.ByteTag{Value: value})
		entity.Put(sideName, side)
		found = true
		break
	}
	if !found {
		entity, err := makeSignBlockEntity(pos, [4]string{})
		if err != nil {
			return err
		}
		side, _ := entity.Get(sideName).(*nbt.CompoundTag)
		value := int8(0)
		if glowing {
			value = 1
		}
		side.Put("has_glowing_text", &nbt.ByteTag{Value: value})
		entities = append(entities, entity)
	}
	if err := chunk.SetBlockEntities(entities); err != nil {
		return fmt.Errorf("write sign glowing state: %w", err)
	}
	return nil
}

func updateSignSideMessages(entity *nbt.CompoundTag, sideName string, messages *nbt.ListTag) {
	side, ok := entity.Get(sideName).(*nbt.CompoundTag)
	if !ok || side == nil {
		side = defaultSignSide(messages)
	} else {
		side.Put("messages", messages)
		side.Put("filtered_messages", &nbt.ListTag{
			ElementType: nbt.TagString,
			Elements:    append([]nbt.Tag(nil), messages.Elements...),
		})
	}
	entity.Put(sideName, side)
}

// SignText returns the four lines stored on the requested side of a sign.
func (e *Engine) SignText(pos world.BlockPos, back bool) ([4]string, error) {
	return e.SignTextInDimension(e.GetDimension(), pos, back)
}

// SignTextInDimension reads sign text from loaded or persisted chunk data.
func (e *Engine) SignTextInDimension(dimension int, pos world.BlockPos, back bool) ([4]string, error) {
	var empty [4]string
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return empty, fmt.Errorf("invalid sign position %v", pos)
	}
	chunk, err := e.GetChunkInDimensionWithError(dimension, pos.ToChunkPos())
	if err != nil {
		return empty, fmt.Errorf("load sign chunk: %w", err)
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if dimension < 0 || dimension >= len(e.DimensionWorlds) || chunk == nil || e.DimensionWorlds[dimension][pos.ToChunkPos()] != chunk || !inventory.IsWoodSignBlock(chunk.GetBlock(pos.X, pos.Y, pos.Z)) {
		return empty, fmt.Errorf("block at %v is not a loaded sign", pos)
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return empty, fmt.Errorf("read sign block entities: %w", err)
	}
	for _, entity := range entities {
		if blockEntityPosition(entity) != pos {
			continue
		}
		id, _ := entity.Get("id").(*nbt.StringTag)
		if id == nil || id.Value != "minecraft:sign" {
			continue
		}
		key := "front_text"
		if back {
			key = "back_text"
		}
		return parseSignMessages(entity.Get(key))
	}
	return empty, nil
}

// SignSnapshotsInChunks returns sign block entities from already loaded chunks.
// It never triggers disk reads, so render loops can call it without blocking on
// region-file I/O.
func (e *Engine) SignSnapshotsInChunks(dimension int, positions []world.ChunkPos) ([]SignSnapshot, error) {
	if e == nil {
		return nil, fmt.Errorf("missing simulation")
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if dimension < 0 || dimension >= len(e.DimensionWorlds) {
		return nil, fmt.Errorf("invalid dimension %d", dimension)
	}
	chunks := e.DimensionWorlds[dimension]
	seenChunks := make(map[world.ChunkPos]struct{}, len(positions))
	var snapshots []SignSnapshot
	for _, cp := range positions {
		if _, seen := seenChunks[cp]; seen {
			continue
		}
		seenChunks[cp] = struct{}{}
		chunk := chunks[cp]
		if chunk == nil {
			continue
		}
		entities, err := chunk.BlockEntities()
		if err != nil {
			return nil, fmt.Errorf("read sign block entities in chunk %v: %w", cp, err)
		}
		for _, entity := range entities {
			id, _ := entity.Get("id").(*nbt.StringTag)
			if id == nil || id.Value != "minecraft:sign" {
				continue
			}
			pos := blockEntityPosition(entity)
			state := chunk.GetBlock(pos.X, pos.Y, pos.Z)
			if !inventory.IsWoodSignBlock(state) {
				continue
			}
			front, err := parseSignMessages(entity.Get("front_text"))
			if err != nil {
				return nil, fmt.Errorf("decode sign front text at %v: %w", pos, err)
			}
			back, err := parseSignMessages(entity.Get("back_text"))
			if err != nil {
				return nil, fmt.Errorf("decode sign back text at %v: %w", pos, err)
			}
			frontColor, frontGlowing := signSideStyle(entity.Get("front_text"))
			backColor, backGlowing := signSideStyle(entity.Get("back_text"))
			snapshots = append(snapshots, SignSnapshot{
				Position: pos, State: state, Front: front, Back: back,
				FrontColor: frontColor, BackColor: backColor,
				FrontGlowing: frontGlowing, BackGlowing: backGlowing,
			})
		}
	}
	return snapshots, nil
}

func signSideStyle(raw nbt.Tag) (string, bool) {
	side, ok := raw.(*nbt.CompoundTag)
	if !ok || side == nil {
		return "black", false
	}
	color, ok := side.Get("color").(*nbt.StringTag)
	if !ok || color.Value == "" {
		color = &nbt.StringTag{Value: "black"}
	}
	glowing, _ := side.Get("has_glowing_text").(*nbt.ByteTag)
	return color.Value, glowing != nil && glowing.Value != 0
}

func makeSignBlockEntity(pos world.BlockPos, lines [4]string) (*nbt.CompoundTag, error) {
	messages, err := signMessages(lines)
	if err != nil {
		return nil, err
	}
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: "minecraft:sign"})
	entity.Put("x", &nbt.IntTag{Value: pos.X})
	entity.Put("y", &nbt.IntTag{Value: pos.Y})
	entity.Put("z", &nbt.IntTag{Value: pos.Z})
	entity.Put("front_text", defaultSignSide(messages))
	entity.Put("back_text", defaultSignSide(messages))
	entity.Put("is_waxed", &nbt.ByteTag{Value: 0})
	return entity, nil
}

func signMessages(lines [4]string) (*nbt.ListTag, error) {
	messages := &nbt.ListTag{ElementType: nbt.TagString, Elements: make([]nbt.Tag, 0, 4)}
	for _, line := range lines {
		if !utf8.ValidString(line) || utf8.RuneCountInString(line) > signLineLimit {
			return nil, fmt.Errorf("sign text is invalid or exceeds %d characters", signLineLimit)
		}
		encoded, err := json.Marshal(map[string]string{"text": line})
		if err != nil {
			return nil, fmt.Errorf("encode sign text: %w", err)
		}
		messages.Elements = append(messages.Elements, &nbt.StringTag{Value: string(encoded)})
	}
	return messages, nil
}

func defaultSignSide(messages *nbt.ListTag) *nbt.CompoundTag {
	filtered := &nbt.ListTag{ElementType: nbt.TagString, Elements: append([]nbt.Tag(nil), messages.Elements...)}
	side := nbt.NewCompound()
	side.Put("messages", messages)
	side.Put("filtered_messages", filtered)
	side.Put("color", &nbt.StringTag{Value: "black"})
	side.Put("has_glowing_text", &nbt.ByteTag{Value: 0})
	return side
}

func parseSignMessages(raw nbt.Tag) ([4]string, error) {
	var lines [4]string
	side, ok := raw.(*nbt.CompoundTag)
	if !ok || side == nil {
		return lines, nil
	}
	messages, ok := side.Get("messages").(*nbt.ListTag)
	if !ok || messages.ElementType != nbt.TagString || len(messages.Elements) != 4 {
		return lines, fmt.Errorf("invalid sign messages list")
	}
	for index, rawMessage := range messages.Elements {
		message, ok := rawMessage.(*nbt.StringTag)
		if !ok {
			return lines, fmt.Errorf("invalid sign message %d", index+1)
		}
		var component struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal([]byte(message.Value), &component); err != nil {
			return lines, fmt.Errorf("decode sign message %d: %w", index+1, err)
		}
		lines[index] = component.Text
	}
	return lines, nil
}

func blockEntityPosition(entity *nbt.CompoundTag) world.BlockPos {
	if entity == nil {
		return world.BlockPos{}
	}
	x, _ := entity.Get("x").(*nbt.IntTag)
	y, _ := entity.Get("y").(*nbt.IntTag)
	z, _ := entity.Get("z").(*nbt.IntTag)
	if x == nil || y == nil || z == nil {
		return world.BlockPos{}
	}
	return world.BlockPos{X: x.Value, Y: y.Value, Z: z.Value}
}

func (e *Engine) removeSignBlockEntityLocked(chunk *world.Chunk, pos world.BlockPos) {
	entities, err := chunk.BlockEntities()
	if err != nil {
		log.Printf("[World] Could not remove sign block entity at %v: %v", pos, err)
		return
	}
	filtered := make([]*nbt.CompoundTag, 0, len(entities))
	for _, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if blockEntityPosition(entity) == pos && id != nil && id.Value == "minecraft:sign" {
			continue
		}
		filtered = append(filtered, entity)
	}
	if len(filtered) != len(entities) {
		if err := chunk.SetBlockEntities(filtered); err != nil {
			log.Printf("[World] Could not persist sign removal at %v: %v", pos, err)
		}
	}
}

func (e *Engine) ensureSignBlockEntityLocked(chunk *world.Chunk, pos world.BlockPos) {
	entities, err := chunk.BlockEntities()
	if err != nil {
		log.Printf("[World] Could not initialize sign block entity at %v: %v", pos, err)
		return
	}
	for _, entity := range entities {
		if blockEntityPosition(entity) == pos {
			id, _ := entity.Get("id").(*nbt.StringTag)
			if id != nil && id.Value == "minecraft:sign" {
				return
			}
		}
	}
	entity, err := makeSignBlockEntity(pos, [4]string{})
	if err != nil {
		log.Printf("[World] Could not initialize sign block entity at %v: %v", pos, err)
		return
	}
	// A sign block cannot validly share its position with another block entity.
	// Replace a stale mismatched entity at that position to preserve NBT validity.
	filtered := make([]*nbt.CompoundTag, 0, len(entities)+1)
	for _, existing := range entities {
		if blockEntityPosition(existing) != pos {
			filtered = append(filtered, existing)
		}
	}
	filtered = append(filtered, entity)
	if err := chunk.SetBlockEntities(filtered); err != nil {
		log.Printf("[World] Could not initialize sign block entity at %v: %v", pos, err)
	}
}
