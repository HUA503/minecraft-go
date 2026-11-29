package world

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync"

	"github.com/HUA503/minecraft-go/pkg/nbt"
)

// SavedItemStack holds an item stack for persistent storage.
type SavedItemStack struct {
	Slot   int
	ItemID int32
	Count  int
	Damage int
}

// PlayerStatusEffect is a persistent active effect on the local player.
type PlayerStatusEffect struct {
	ID            string
	DurationTicks int
	Amplifier     int
}

// PlayerOffhandInventorySlot is the signed byte slot used by Java player NBT.
const PlayerOffhandInventorySlot = -106

// PlayerSaveData holds persistent player information matching vanilla Minecraft level.dat.
type PlayerSaveData struct {
	X, Y, Z      float64
	Yaw, Pitch   float32
	Health       float32
	Hunger       int
	Saturation   float32
	Absorption   float32
	Effects      []PlayerStatusEffect
	GameMode     int // 0: Survival, 1: Creative
	Inventory    []SavedItemStack
	Armor        []SavedItemStack
	Advancements []string
}

// LevelData holds top-level world metadata.
type LevelData struct {
	Seed      int64
	Time      int64
	DayTime   int64
	SpawnX    int32
	SpawnY    int32
	SpawnZ    int32
	LevelName string
	GameMode  int // 0: Survival, 1: Creative
	Player    *PlayerSaveData
}

// SaveManager coordinates persistence for chunks and world level data in Anvil MCA format.
type SaveManager struct {
	worldDir  string
	regionDir string
	regions   map[string]*Region
	closed    bool
	mu        sync.Mutex
}

func NewSaveManager(worldDir string) (*SaveManager, error) {
	return NewDimensionSaveManager(worldDir, 0)
}

// NewDimensionSaveManager creates a SaveManager rooted in the canonical Minecraft dimension subfolder:
// dim 0: <worldDir>/region
// dim 1: <worldDir>/DIM-1/region (Nether)
// dim 2: <worldDir>/DIM1/region  (The End)
func NewDimensionSaveManager(worldDir string, dim int) (*SaveManager, error) {
	var regionDir string
	switch dim {
	case 1:
		regionDir = filepath.Join(worldDir, "DIM-1", "region")
	case 2:
		regionDir = filepath.Join(worldDir, "DIM1", "region")
	default:
		regionDir = filepath.Join(worldDir, "region")
	}
	nearestExistingDir, err := nearestExistingDirectory(regionDir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(regionDir, 0755); err != nil {
		return nil, err
	}
	if err := syncDirectoryTree(regionDir, nearestExistingDir); err != nil {
		return nil, fmt.Errorf("sync dimension region directories: %w", err)
	}
	return &SaveManager{
		worldDir:  worldDir,
		regionDir: regionDir,
		regions:   make(map[string]*Region),
	}, nil
}

func nearestExistingDirectory(path string) (string, error) {
	for current := filepath.Clean(path); ; current = filepath.Dir(current) {
		info, err := os.Stat(current)
		if err == nil {
			if !info.IsDir() {
				return "", fmt.Errorf("%q exists but is not a directory", current)
			}
			return current, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", err
		}
	}
}

// GetDimensionStorage returns a SaveManager targeting the specified dimension.
func (sm *SaveManager) GetDimensionStorage(dim int) (*SaveManager, error) {
	if sm == nil {
		return nil, fmt.Errorf("cannot create dimension storage from a nil save manager")
	}
	if dim == 0 && sm.regionDir == filepath.Join(sm.worldDir, "region") {
		return sm, nil
	}
	return NewDimensionSaveManager(sm.worldDir, dim)
}

// getRegion returns or opens the Region file for the given chunk coordinates.
func (sm *SaveManager) getRegion(chunkX, chunkZ int32) (*Region, error) {
	regX := int32(math.Floor(float64(chunkX) / 32.0))
	regZ := int32(math.Floor(float64(chunkZ) / 32.0))
	key := fmt.Sprintf("r.%d.%d.mca", regX, regZ)

	sm.mu.Lock()
	defer sm.mu.Unlock()
	if sm.closed {
		return nil, os.ErrClosed
	}

	if reg, exists := sm.regions[key]; exists {
		return reg, nil
	}

	path := filepath.Join(sm.regionDir, key)
	reg, err := OpenRegion(path)
	if err != nil {
		return nil, err
	}
	sm.regions[key] = reg
	return reg, nil
}

// SaveChunk writes a dirty chunk to its corresponding region file.
func (sm *SaveManager) SaveChunk(chunk *Chunk) error {
	if chunk == nil {
		return nil
	}
	reg, err := sm.getRegion(chunk.Pos.X, chunk.Pos.Z)
	if err != nil {
		return err
	}
	if err := reg.WriteChunkData(chunk.Pos.X, chunk.Pos.Z, chunk.ToNBT()); err != nil {
		return err
	}
	chunk.IsDirty = false
	return nil
}

// LoadChunk reads a chunk from its region file if it exists.
func (sm *SaveManager) LoadChunk(cp ChunkPos) (*Chunk, error) {
	reg, err := sm.getRegion(cp.X, cp.Z)
	if err != nil {
		return nil, err
	}
	tag, err := reg.ReadChunkData(cp.X, cp.Z)
	if err != nil {
		return nil, err
	}
	chunk, err := ChunkFromNBT(tag)
	if err != nil {
		return nil, err
	}
	if chunk.Pos != cp {
		return nil, fmt.Errorf("corrupt chunk at region slot %v: payload coordinates are %v", cp, chunk.Pos)
	}
	return chunk, nil
}

// SaveLevel writes level.dat with world seed, spawn point, and time.
func (sm *SaveManager) SaveLevel(data *LevelData) error {
	if data == nil {
		return nil
	}
	if err := validateLevelDataForSave(data); err != nil {
		return err
	}
	sm.mu.Lock()
	defer sm.mu.Unlock()
	if sm.closed {
		return os.ErrClosed
	}

	datPath := filepath.Join(sm.worldDir, "level.dat")
	root := nbt.NewCompound()
	dataTag := nbt.NewCompound()
	if existingFile, openErr := os.Open(datPath); openErr == nil {
		_, existingRoot, readErr := nbt.ReadGzipped(existingFile)
		closeErr := existingFile.Close()
		if readErr != nil {
			return fmt.Errorf("refuse to replace unreadable level.dat: %w", readErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close existing level.dat after read: %w", closeErr)
		}
		if existingRoot == nil {
			return fmt.Errorf("refuse to replace invalid level.dat: missing root compound")
		}
		existingData, ok := existingRoot.Get("Data").(*nbt.CompoundTag)
		if !ok || existingData == nil {
			return fmt.Errorf("refuse to replace invalid level.dat: missing Data compound")
		}
		if playerRaw := existingData.Get("Player"); playerRaw != nil {
			playerTag, ok := playerRaw.(*nbt.CompoundTag)
			if !ok || playerTag == nil {
				return fmt.Errorf("refuse to replace invalid level.dat: Player is not a compound")
			}
			if data.Player != nil {
				if _, err := loadSavedInventory(playerTag); err != nil {
					return fmt.Errorf("refuse to replace invalid level.dat player inventory: %w", err)
				}
			}
		}
		root = existingRoot
		dataTag = existingData
	} else if !os.IsNotExist(openErr) {
		return fmt.Errorf("open existing level.dat: %w", openErr)
	}
	if data.Player != nil {
		playerTag, ok := dataTag.Get("Player").(*nbt.CompoundTag)
		if !ok || playerTag == nil {
			playerTag = nbt.NewCompound()
			dataTag.Put("Player", playerTag)
		}
	}
	dataTag.Put("DataVersion", &nbt.IntTag{Value: 5023})
	dataTag.Put("RandomSeed", &nbt.LongTag{Value: data.Seed})
	dataTag.Put("Time", &nbt.LongTag{Value: data.Time})
	dataTag.Put("DayTime", &nbt.LongTag{Value: data.DayTime})
	dataTag.Put("SpawnX", &nbt.IntTag{Value: data.SpawnX})
	dataTag.Put("SpawnY", &nbt.IntTag{Value: data.SpawnY})
	dataTag.Put("SpawnZ", &nbt.IntTag{Value: data.SpawnZ})
	dataTag.Put("LevelName", &nbt.StringTag{Value: data.LevelName})
	dataTag.Put("GameType", &nbt.IntTag{Value: int32(data.GameMode)})

	if data.Player != nil {
		pTag := dataTag.Get("Player").(*nbt.CompoundTag)
		posList := &nbt.ListTag{ElementType: nbt.TagDouble}
		posList.Elements = []nbt.Tag{
			&nbt.DoubleTag{Value: data.Player.X},
			&nbt.DoubleTag{Value: data.Player.Y},
			&nbt.DoubleTag{Value: data.Player.Z},
		}
		pTag.Put("Pos", posList)

		rotList := &nbt.ListTag{ElementType: nbt.TagFloat}
		rotList.Elements = []nbt.Tag{
			&nbt.FloatTag{Value: data.Player.Yaw},
			&nbt.FloatTag{Value: data.Player.Pitch},
		}
		pTag.Put("Rotation", rotList)
		pTag.Put("Health", &nbt.FloatTag{Value: data.Player.Health})
		pTag.Put("foodLevel", &nbt.IntTag{Value: int32(data.Player.Hunger)})
		pTag.Put("foodSaturationLevel", &nbt.FloatTag{Value: data.Player.Saturation})
		pTag.Put("AbsorptionAmount", &nbt.FloatTag{Value: data.Player.Absorption})
		pTag.Put("playerGameType", &nbt.IntTag{Value: int32(data.Player.GameMode)})
		effectsList := &nbt.ListTag{ElementType: nbt.TagCompound}
		for _, effect := range data.Player.Effects {
			if effect.ID == "" || effect.DurationTicks <= 0 || effect.Amplifier < 0 {
				continue
			}
			effectTag := nbt.NewCompound()
			effectTag.Put("id", &nbt.StringTag{Value: effect.ID})
			effectTag.Put("duration", &nbt.IntTag{Value: int32(effect.DurationTicks)})
			effectTag.Put("amplifier", &nbt.ByteTag{Value: int8(effect.Amplifier)})
			effectsList.Elements = append(effectsList.Elements, effectTag)
		}
		pTag.Put("ActiveEffects", effectsList)

		invList := &nbt.ListTag{ElementType: nbt.TagCompound}
		for _, it := range data.Player.Inventory {
			if it.Count > 0 && it.ItemID > 0 {
				itemTag := nbt.NewCompound()
				itemTag.Put("Slot", &nbt.ByteTag{Value: int8(it.Slot)})
				itemTag.Put("id", &nbt.IntTag{Value: it.ItemID})
				itemTag.Put("Count", &nbt.ByteTag{Value: int8(it.Count)})
				itemTag.Put("Damage", &nbt.ShortTag{Value: int16(it.Damage)})
				invList.Elements = append(invList.Elements, itemTag)
			}
		}
		pTag.Put("Inventory", invList)
		armorList := &nbt.ListTag{ElementType: nbt.TagCompound}
		for _, it := range data.Player.Armor {
			if it.Count > 0 && it.ItemID > 0 && it.Slot >= 0 && it.Slot < 4 {
				itemTag := nbt.NewCompound()
				itemTag.Put("Slot", &nbt.ByteTag{Value: int8(it.Slot)})
				itemTag.Put("id", &nbt.IntTag{Value: it.ItemID})
				itemTag.Put("Count", &nbt.ByteTag{Value: int8(it.Count)})
				itemTag.Put("Damage", &nbt.ShortTag{Value: int16(it.Damage)})
				armorList.Elements = append(armorList.Elements, itemTag)
			}
		}
		pTag.Put("ArmorItems", armorList)
		advancements := &nbt.ListTag{ElementType: nbt.TagString}
		for _, id := range data.Player.Advancements {
			if id != "" {
				advancements.Elements = append(advancements.Elements, &nbt.StringTag{Value: id})
			}
		}
		pTag.Put("Advancements", advancements)
		dataTag.Put("Player", pTag)
	}

	root.Put("Data", dataTag)

	f, err := os.CreateTemp(sm.worldDir, "level.dat.tmp-*")
	if err != nil {
		return err
	}
	tmpPath := f.Name()
	defer os.Remove(tmpPath)
	if err := nbt.WriteGzipped(f, "", root); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := replaceFile(tmpPath, datPath); err != nil {
		return fmt.Errorf("replace level.dat: %w", err)
	}
	return nil
}

// validateLevelDataForSave prevents narrowing conversions in the player NBT
// serializer from silently wrapping values and corrupting an otherwise valid
// world save. In particular, inventory counts/slots use signed bytes and item
// damage uses a signed short in the legacy player format.
func validateLevelDataForSave(data *LevelData) error {
	if data.GameMode < 0 || data.GameMode > 3 {
		return fmt.Errorf("invalid world game mode %d", data.GameMode)
	}
	if data.Player == nil {
		return nil
	}
	p := data.Player
	if p.GameMode < 0 || p.GameMode > 3 {
		return fmt.Errorf("invalid player game mode %d", p.GameMode)
	}
	for name, value := range map[string]float64{
		"X": float64(p.X), "Y": float64(p.Y), "Z": float64(p.Z),
		"Yaw": float64(p.Yaw), "Pitch": float64(p.Pitch),
		"Health": float64(p.Health), "Saturation": float64(p.Saturation),
		"Absorption": float64(p.Absorption),
	} {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("invalid non-finite player %s", name)
		}
	}
	if p.Hunger < 0 || p.Hunger > 127 {
		return fmt.Errorf("player hunger %d does not fit the saved byte field", p.Hunger)
	}
	for _, effect := range p.Effects {
		if effect.ID == "" || len(effect.ID) > 128 || effect.DurationTicks <= 0 || effect.Amplifier < 0 || effect.Amplifier > 127 {
			return fmt.Errorf("invalid player status effect %q", effect.ID)
		}
	}
	validateStacks := func(label string, stacks []SavedItemStack, armor bool) error {
		seen := make(map[int]struct{}, len(stacks))
		for _, stack := range stacks {
			if stack.ItemID <= 0 || stack.Count <= 0 || stack.Count > 127 || stack.Damage < 0 || stack.Damage > 32767 {
				return fmt.Errorf("invalid %s item stack: slot=%d id=%d count=%d damage=%d", label, stack.Slot, stack.ItemID, stack.Count, stack.Damage)
			}
			if stack.Slot < -128 || stack.Slot > 127 || (armor && (stack.Slot < 0 || stack.Slot >= 4)) {
				return fmt.Errorf("invalid %s item slot %d", label, stack.Slot)
			}
			if _, duplicate := seen[stack.Slot]; duplicate {
				return fmt.Errorf("duplicate %s item slot %d", label, stack.Slot)
			}
			seen[stack.Slot] = struct{}{}
		}
		return nil
	}
	if err := validateStacks("inventory", p.Inventory, false); err != nil {
		return err
	}
	if err := validateStacks("armor", p.Armor, true); err != nil {
		return err
	}
	return nil
}

func loadSavedInventory(tag *nbt.CompoundTag) ([]SavedItemStack, error) {
	raw := tag.Get("Inventory")
	if raw == nil {
		return nil, nil
	}
	list, ok := raw.(*nbt.ListTag)
	if !ok {
		return nil, fmt.Errorf("invalid level.dat player inventory: expected TAG_List, got %s", raw.Type())
	}
	if len(list.Elements) == 0 {
		return nil, nil
	}
	if list.ElementType != nbt.TagCompound {
		return nil, fmt.Errorf("invalid level.dat player inventory: expected compound elements, got %s", list.ElementType)
	}

	stacks := make([]SavedItemStack, 0, len(list.Elements))
	seenSlots := make(map[int]struct{}, len(list.Elements))
	for index, element := range list.Elements {
		item, ok := element.(*nbt.CompoundTag)
		if !ok || item == nil {
			return nil, fmt.Errorf("invalid level.dat player inventory entry %d: expected TAG_Compound", index)
		}
		slotTag, hasSlot := item.Get("Slot").(*nbt.ByteTag)
		countTag, hasCount := item.Get("Count").(*nbt.ByteTag)
		var itemID int32
		var hasID bool
		switch idTag := item.Get("id").(type) {
		case *nbt.IntTag:
			itemID, hasID = idTag.Value, true
		case *nbt.ShortTag:
			itemID, hasID = int32(idTag.Value), true
		}
		damage := int32(0)
		if damageRaw := item.Get("Damage"); damageRaw != nil {
			damageTag, valid := damageRaw.(*nbt.ShortTag)
			if !valid || damageTag.Value < 0 {
				return nil, fmt.Errorf("invalid level.dat player inventory entry %d: malformed Damage tag", index)
			}
			damage = int32(damageTag.Value)
		}

		// Empty item compounds occur in some vanilla player lists. Ignore them,
		// but fail closed on partially present stacks so a later save cannot
		// silently replace unreadable items with an empty or zero-valued stack.
		if !hasSlot && !hasCount && !hasID && item.Get("Damage") == nil {
			continue
		}
		if !hasSlot || !hasCount || !hasID {
			return nil, fmt.Errorf("invalid level.dat player inventory entry %d: incomplete stack", index)
		}
		if itemID <= 0 || countTag.Value <= 0 {
			return nil, fmt.Errorf("invalid level.dat player inventory entry %d: item id %d or count %d is invalid", index, itemID, countTag.Value)
		}
		slot := int(slotTag.Value)
		if _, duplicate := seenSlots[slot]; duplicate {
			return nil, fmt.Errorf("invalid level.dat player inventory: duplicate slot %d", slot)
		}
		seenSlots[slot] = struct{}{}
		stacks = append(stacks, SavedItemStack{Slot: slot, ItemID: itemID, Count: int(countTag.Value), Damage: int(damage)})
	}
	return stacks, nil
}

// LoadLevel reads level.dat if present.
func (sm *SaveManager) LoadLevel() (*LevelData, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	if sm.closed {
		return nil, os.ErrClosed
	}

	datPath := filepath.Join(sm.worldDir, "level.dat")
	f, err := os.Open(datPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	_, root, err := nbt.ReadGzipped(f)
	if err != nil {
		return nil, err
	}
	dataTag, ok := root.Get("Data").(*nbt.CompoundTag)
	if !ok || dataTag == nil {
		return nil, fmt.Errorf("invalid level.dat: missing Data compound")
	}

	res := &LevelData{
		Seed:      dataTag.GetLong("RandomSeed"),
		Time:      dataTag.GetLong("Time"),
		DayTime:   dataTag.GetLong("DayTime"),
		SpawnX:    dataTag.GetInt("SpawnX"),
		SpawnY:    dataTag.GetInt("SpawnY"),
		SpawnZ:    dataTag.GetInt("SpawnZ"),
		LevelName: dataTag.GetString("LevelName"),
		GameMode:  int(dataTag.GetInt("GameType")),
	}

	if playerRaw := dataTag.Get("Player"); playerRaw != nil {
		pTag, ok := playerRaw.(*nbt.CompoundTag)
		if !ok || pTag == nil {
			return nil, fmt.Errorf("invalid level.dat: Player is not a compound")
		}
		pd := &PlayerSaveData{
			Health:     20.0,
			Hunger:     20,
			Saturation: 5.0,
			GameMode:   int(pTag.GetInt("playerGameType")),
		}
		if hTag, hasH := pTag.Get("Health").(*nbt.FloatTag); hasH {
			pd.Health = hTag.Value
		}
		if fTag, hasF := pTag.Get("foodLevel").(*nbt.IntTag); hasF {
			pd.Hunger = int(fTag.Value)
		}
		if saturationTag, ok := pTag.Get("foodSaturationLevel").(*nbt.FloatTag); ok {
			pd.Saturation = saturationTag.Value
		}
		if absorptionTag, ok := pTag.Get("AbsorptionAmount").(*nbt.FloatTag); ok {
			pd.Absorption = absorptionTag.Value
		}
		if effects, ok := pTag.Get("ActiveEffects").(*nbt.ListTag); ok {
			for _, raw := range effects.Elements {
				effectTag, ok := raw.(*nbt.CompoundTag)
				if !ok || effectTag == nil {
					continue
				}
				id := effectTag.GetString("id")
				duration := int(effectTag.GetInt("duration"))
				amplifier := int(effectTag.GetByte("amplifier"))
				if id == "" || len(id) > 128 || duration <= 0 || amplifier < 0 || amplifier > 255 {
					continue
				}
				pd.Effects = append(pd.Effects, PlayerStatusEffect{ID: id, DurationTicks: duration, Amplifier: amplifier})
			}
		}

		if posList, ok := pTag.Get("Pos").(*nbt.ListTag); ok && len(posList.Elements) >= 3 {
			if d0, ok := posList.Elements[0].(*nbt.DoubleTag); ok {
				pd.X = d0.Value
			}
			if d1, ok := posList.Elements[1].(*nbt.DoubleTag); ok {
				pd.Y = d1.Value
			}
			if d2, ok := posList.Elements[2].(*nbt.DoubleTag); ok {
				pd.Z = d2.Value
			}
		}

		if rotList, ok := pTag.Get("Rotation").(*nbt.ListTag); ok && len(rotList.Elements) >= 2 {
			if r0, ok := rotList.Elements[0].(*nbt.FloatTag); ok {
				pd.Yaw = r0.Value
			}
			if r1, ok := rotList.Elements[1].(*nbt.FloatTag); ok {
				pd.Pitch = r1.Value
			}
		}

		pd.Inventory, err = loadSavedInventory(pTag)
		if err != nil {
			return nil, err
		}
		if armorList, ok := pTag.Get("ArmorItems").(*nbt.ListTag); ok {
			for _, itemRaw := range armorList.Elements {
				if itemComp, ok := itemRaw.(*nbt.CompoundTag); ok {
					pd.Armor = append(pd.Armor, SavedItemStack{
						Slot: int(itemComp.GetByte("Slot")), ItemID: itemComp.GetInt("id"),
						Count: int(itemComp.GetByte("Count")), Damage: int(itemComp.GetShort("Damage")),
					})
				}
			}
		}
		if advancements, ok := pTag.Get("Advancements").(*nbt.ListTag); ok {
			for _, raw := range advancements.Elements {
				if id, ok := raw.(*nbt.StringTag); ok && id.Value != "" {
					pd.Advancements = append(pd.Advancements, id.Value)
				}
			}
		}
		res.Player = pd
	}

	return res, nil
}

// Close closes all open region files.
func (sm *SaveManager) Close() error {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	if sm.closed {
		return nil
	}
	sm.closed = true

	var firstErr error
	for _, reg := range sm.regions {
		if err := reg.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	sm.regions = make(map[string]*Region)
	return firstErr
}
