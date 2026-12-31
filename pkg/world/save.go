package world

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"sync"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
)

// MaxActiveStatusEffects covers vanilla's current effect set while leaving
// room for custom effects from commands or future data packs.
const MaxActiveStatusEffects = 64

// SavedItemStack holds an item stack for persistent storage.
type SavedItemStack struct {
	Slot               int
	ItemID             int32
	Count              int
	Damage             int
	Components         *nbt.CompoundTag
	BundleContents     [inventory.BundleCapacity]inventory.BundleContentStack
	BundleContentCount uint8
}

// PlayerStatusEffect is a persistent active effect on the local player.
type PlayerStatusEffect struct {
	ID            string
	DurationTicks int
	Amplifier     int
}

// SavedFurnace preserves the local simulator's furnace inventory and timers.
// Item IDs are internal runtime IDs; the namespaced furnace data is stored in
// a project-owned level.dat field and is not a vanilla Java block-entity codec.
type SavedFurnace struct {
	Dimension                             int
	X, Y, Z                               int32
	Kind                                  uint8
	InputID, FuelID                       int32
	OutputID                              int32
	InputCount, FuelCount, OutputCount    int
	InputDamage, FuelDamage, OutputDamage int
	BurnTimeRemaining, MaxBurnTime        int
	CookTimeProgress, CookTimeTotal       int
}

// SavedBrewingStand stores the local simulator's brewing inventory and timers.
// Potion type strings preserve the potion component across level.dat round trips.
type SavedBrewingStand struct {
	Dimension        int
	X, Y, Z          int32
	BottleIDs        [3]int32
	BottlePotions    [3]string
	BottleDamage     [3]int
	IngredientID     int32
	IngredientCount  int
	IngredientDamage int
	Fuel             int
	BrewTime         int
}

// PlayerOffhandInventorySlot is the signed byte slot used by Java player NBT.
const PlayerOffhandInventorySlot = -106

// PlayerSaveData holds persistent player information matching vanilla Minecraft level.dat.
type PlayerSaveData struct {
	X, Y, Z             float64
	Yaw, Pitch          float32
	Health              float32
	Air                 int // Underwater breath ticks; stored as vanilla TAG_Short.
	Hunger              int
	Saturation          float32
	Absorption          float32
	FreezingTicks       int
	FreezingDamageTicks int
	ExperienceLevel     int
	ExperiencePoints    int // Current bar points; stored in a project-owned field for lossless local round trips.
	ExperienceTotal     int // Vanilla XpTotal: cumulative experience points gained.
	SelectedHotbar      int // Active hotbar index, stored in a project-owned field.
	Effects             []PlayerStatusEffect
	GameMode            int // 0: Survival, 1: Creative
	Inventory           []SavedItemStack
	EnderItems          []SavedItemStack // Player-owned 27-slot Ender Chest inventory.
	Armor               []SavedItemStack
	Advancements        []string
}

// LevelData holds top-level world metadata.
type LevelData struct {
	Seed          int64
	Time          int64
	DayTime       int64
	SpawnX        int32
	SpawnY        int32
	SpawnZ        int32
	LevelName     string
	GameMode      int // 0: Survival, 1: Creative
	AllowCommands bool
	MobGriefing   bool
	Player        *PlayerSaveData
	Furnaces      []SavedFurnace
	BrewingStands []SavedBrewingStand
}

// SaveManager coordinates persistence for chunks and world level data in Anvil MCA format.
type SaveManager struct {
	worldDir  string
	regionDir string
	regions   map[string]*Region
	lockRef   *worldLockRef
	closed    bool
	mu        sync.Mutex
	playerMu  sync.Mutex
}

func NewSaveManager(worldDir string) (*SaveManager, error) {
	return NewDimensionSaveManager(worldDir, 0)
}

func cloneWorldNBTCompound(compound *nbt.CompoundTag) *nbt.CompoundTag {
	if compound == nil {
		return nil
	}
	cloned := nbt.NewCompound()
	for key, value := range compound.Value {
		cloned.Put(key, value)
	}
	return cloned
}

// NewDimensionSaveManager creates a SaveManager rooted in the canonical Minecraft dimension subfolder:
// dim 0: <worldDir>/region
// dim 1: <worldDir>/DIM-1/region (Nether)
// dim 2: <worldDir>/DIM1/region  (The End)
func NewDimensionSaveManager(worldDir string, dim int) (*SaveManager, error) {
	return newDimensionSaveManager(worldDir, dim, nil)
}

func newDimensionSaveManager(worldDir string, dim int, sharedLock *worldLockRef) (*SaveManager, error) {
	if err := os.MkdirAll(worldDir, 0755); err != nil {
		return nil, fmt.Errorf("create world directory: %w", err)
	}
	lockRef, err := acquireWorldLock(worldDir, sharedLock)
	if err != nil {
		return nil, err
	}
	keepLock := false
	defer func() {
		if !keepLock {
			_ = releaseWorldLock(lockRef)
		}
	}()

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
	manager := &SaveManager{
		worldDir:  worldDir,
		regionDir: regionDir,
		regions:   make(map[string]*Region),
		lockRef:   lockRef,
	}
	keepLock = true
	return manager, nil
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
	sm.mu.Lock()
	closed := sm.closed
	lockRef := sm.lockRef
	sm.mu.Unlock()
	if closed || lockRef == nil {
		return nil, os.ErrClosed
	}
	if dim == 0 && sm.regionDir == filepath.Join(sm.worldDir, "region") {
		return sm, nil
	}
	return newDimensionSaveManager(sm.worldDir, dim, lockRef)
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
	chunk.LoadedFromStorage = true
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
	hasExistingLevel := false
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
		for _, field := range []struct {
			name   string
			typeID nbt.TagType
		}{
			{"RandomSeed", nbt.TagLong}, {"Time", nbt.TagLong}, {"DayTime", nbt.TagLong},
			{"SpawnX", nbt.TagInt}, {"SpawnY", nbt.TagInt}, {"SpawnZ", nbt.TagInt},
			{"LevelName", nbt.TagString}, {"GameType", nbt.TagInt}, {"allowCommands", nbt.TagByte},
		} {
			if err := validateOptionalTagType(existingData, field.name, field.typeID); err != nil {
				return fmt.Errorf("refuse to replace invalid level.dat: %w", err)
			}
		}
		if _, err := loadSavedFurnaces(existingData); err != nil {
			return fmt.Errorf("refuse to replace invalid level.dat furnaces: %w", err)
		}
		if _, err := loadSavedBrewingStands(existingData); err != nil {
			return fmt.Errorf("refuse to replace invalid level.dat brewing stands: %w", err)
		}
		if _, err := loadSavedMobGriefing(existingData); err != nil {
			return fmt.Errorf("refuse to replace invalid level.dat game rules: %w", err)
		}
		if playerRaw := existingData.Get("Player"); playerRaw != nil {
			playerTag, ok := playerRaw.(*nbt.CompoundTag)
			if !ok || playerTag == nil {
				return fmt.Errorf("refuse to replace invalid level.dat: Player is not a compound")
			}
			if err := validateExistingPlayerFields(playerTag); err != nil {
				return fmt.Errorf("refuse to replace invalid level.dat player data: %w", err)
			}
			if data.Player != nil {
				for _, validate := range []struct {
					name string
					load func(*nbt.CompoundTag) error
				}{
					{"inventory", func(tag *nbt.CompoundTag) error { _, err := loadSavedInventory(tag); return err }},
					{"armor", func(tag *nbt.CompoundTag) error { _, err := loadSavedArmor(tag); return err }},
					{"active effects", func(tag *nbt.CompoundTag) error { _, err := loadSavedEffects(tag); return err }},
					{"advancements", func(tag *nbt.CompoundTag) error { _, err := loadSavedAdvancements(tag); return err }},
					{"Health", func(tag *nbt.CompoundTag) error { return validateOptionalTagType(tag, "Health", nbt.TagFloat) }},
					{"Air", func(tag *nbt.CompoundTag) error { return validateOptionalTagType(tag, "Air", nbt.TagShort) }},
					{"foodLevel", func(tag *nbt.CompoundTag) error { return validateOptionalTagType(tag, "foodLevel", nbt.TagInt) }},
					{"foodSaturationLevel", func(tag *nbt.CompoundTag) error {
						return validateOptionalTagType(tag, "foodSaturationLevel", nbt.TagFloat)
					}},
					{"AbsorptionAmount", func(tag *nbt.CompoundTag) error {
						return validateOptionalTagType(tag, "AbsorptionAmount", nbt.TagFloat)
					}},
					{"playerGameType", func(tag *nbt.CompoundTag) error { return validateOptionalTagType(tag, "playerGameType", nbt.TagInt) }},
					{"MinecraftGoSelectedHotbar", func(tag *nbt.CompoundTag) error {
						return validateOptionalTagType(tag, "MinecraftGoSelectedHotbar", nbt.TagInt)
					}},
					{"XpLevel", func(tag *nbt.CompoundTag) error { return validateOptionalTagType(tag, "XpLevel", nbt.TagInt) }},
					{"XpP", func(tag *nbt.CompoundTag) error { return validateOptionalTagType(tag, "XpP", nbt.TagFloat) }},
					{"XpTotal", func(tag *nbt.CompoundTag) error { return validateOptionalTagType(tag, "XpTotal", nbt.TagInt) }},
					{"MinecraftGoExpPoints", func(tag *nbt.CompoundTag) error {
						return validateOptionalTagType(tag, "MinecraftGoExpPoints", nbt.TagInt)
					}},
					{"Pos", func(tag *nbt.CompoundTag) error { return validateOptionalPlayerList(tag, "Pos", nbt.TagDouble, 3) }},
					{"Rotation", func(tag *nbt.CompoundTag) error { return validateOptionalPlayerList(tag, "Rotation", nbt.TagFloat, 2) }},
				} {
					if err := validate.load(playerTag); err != nil {
						return fmt.Errorf("refuse to replace invalid level.dat player %s: %w", validate.name, err)
					}
				}
			}
		}
		root = existingRoot
		dataTag = existingData
		hasExistingLevel = true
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
	dataTag.Put("DataVersion", &nbt.IntTag{Value: MinecraftDataVersion})
	dataTag.Put("RandomSeed", &nbt.LongTag{Value: data.Seed})
	dataTag.Put("Time", &nbt.LongTag{Value: data.Time})
	dataTag.Put("DayTime", &nbt.LongTag{Value: data.DayTime})
	dataTag.Put("SpawnX", &nbt.IntTag{Value: data.SpawnX})
	dataTag.Put("SpawnY", &nbt.IntTag{Value: data.SpawnY})
	dataTag.Put("SpawnZ", &nbt.IntTag{Value: data.SpawnZ})
	dataTag.Put("LevelName", &nbt.StringTag{Value: data.LevelName})
	dataTag.Put("GameType", &nbt.IntTag{Value: int32(data.GameMode)})
	if data.AllowCommands {
		dataTag.Put("allowCommands", &nbt.ByteTag{Value: 1})
	} else {
		dataTag.Put("allowCommands", &nbt.ByteTag{Value: 0})
	}
	gameRules, ok := dataTag.Get("GameRules").(*nbt.CompoundTag)
	if !ok || gameRules == nil {
		gameRules = nbt.NewCompound()
		dataTag.Put("GameRules", gameRules)
	}
	gameRules.Put("mobGriefing", &nbt.StringTag{Value: strconv.FormatBool(data.MobGriefing)})
	furnaces := &nbt.ListTag{ElementType: nbt.TagCompound, Elements: make([]nbt.Tag, 0, len(data.Furnaces))}
	for _, furnace := range data.Furnaces {
		tag := nbt.NewCompound()
		for key, value := range map[string]int32{
			"X": furnace.X, "Y": furnace.Y, "Z": furnace.Z,
			"InputID": furnace.InputID, "FuelID": furnace.FuelID, "OutputID": furnace.OutputID,
		} {
			tag.Put(key, &nbt.IntTag{Value: value})
		}
		tag.Put("Dimension", &nbt.IntTag{Value: int32(furnace.Dimension)})
		tag.Put("Kind", &nbt.ByteTag{Value: int8(furnace.Kind)})
		for key, value := range map[string]int32{
			"InputCount": int32(furnace.InputCount), "FuelCount": int32(furnace.FuelCount), "OutputCount": int32(furnace.OutputCount),
			"InputDamage": int32(furnace.InputDamage), "FuelDamage": int32(furnace.FuelDamage), "OutputDamage": int32(furnace.OutputDamage),
			"BurnTimeRemaining": int32(furnace.BurnTimeRemaining), "MaxBurnTime": int32(furnace.MaxBurnTime),
			"CookTimeProgress": int32(furnace.CookTimeProgress), "CookTimeTotal": int32(furnace.CookTimeTotal),
		} {
			tag.Put(key, &nbt.IntTag{Value: value})
		}
		furnaces.Elements = append(furnaces.Elements, tag)
	}
	dataTag.Put("MinecraftGoFurnaces", furnaces)
	brewingStands := &nbt.ListTag{ElementType: nbt.TagCompound, Elements: make([]nbt.Tag, 0, len(data.BrewingStands))}
	for _, stand := range data.BrewingStands {
		tag := nbt.NewCompound()
		for key, value := range map[string]int32{"X": stand.X, "Y": stand.Y, "Z": stand.Z, "IngredientID": stand.IngredientID} {
			tag.Put(key, &nbt.IntTag{Value: value})
		}
		for key, value := range map[string]int32{"Dimension": int32(stand.Dimension), "IngredientCount": int32(stand.IngredientCount), "IngredientDamage": int32(stand.IngredientDamage), "Fuel": int32(stand.Fuel), "BrewTime": int32(stand.BrewTime)} {
			tag.Put(key, &nbt.IntTag{Value: value})
		}
		for i := range stand.BottleIDs {
			tag.Put(fmt.Sprintf("Bottle%dID", i), &nbt.IntTag{Value: stand.BottleIDs[i]})
			tag.Put(fmt.Sprintf("Bottle%dDamage", i), &nbt.IntTag{Value: int32(stand.BottleDamage[i])})
			tag.Put(fmt.Sprintf("Bottle%dPotion", i), &nbt.StringTag{Value: stand.BottlePotions[i]})
		}
		brewingStands.Elements = append(brewingStands.Elements, tag)
	}
	dataTag.Put("MinecraftGoBrewingStands", brewingStands)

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
		pTag.Put("Air", &nbt.ShortTag{Value: int16(data.Player.Air)})
		pTag.Put("foodLevel", &nbt.IntTag{Value: int32(data.Player.Hunger)})
		pTag.Put("foodSaturationLevel", &nbt.FloatTag{Value: data.Player.Saturation})
		pTag.Put("AbsorptionAmount", &nbt.FloatTag{Value: data.Player.Absorption})
		pTag.Put("TicksFrozen", &nbt.IntTag{Value: int32(data.Player.FreezingTicks)})
		pTag.Put("MinecraftGoFreezingDamageTicks", &nbt.IntTag{Value: int32(data.Player.FreezingDamageTicks)})
		pTag.Put("playerGameType", &nbt.IntTag{Value: int32(data.Player.GameMode)})
		pTag.Put("MinecraftGoSelectedHotbar", &nbt.IntTag{Value: int32(data.Player.SelectedHotbar)})
		pTag.Put("XpLevel", &nbt.IntTag{Value: int32(data.Player.ExperienceLevel)})
		pTag.Put("XpP", &nbt.FloatTag{Value: float32(data.Player.ExperiencePoints) / float32(experienceBarCap(data.Player.ExperienceLevel))})
		pTag.Put("XpTotal", &nbt.IntTag{Value: int32(data.Player.ExperienceTotal)})
		pTag.Put("MinecraftGoExpPoints", &nbt.IntTag{Value: int32(data.Player.ExperiencePoints)})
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
				if it.Components != nil {
					itemTag.Put("components", cloneWorldNBTCompound(it.Components))
				}
				if it.BundleContentCount > 0 {
					bundleList := &nbt.ListTag{ElementType: nbt.TagCompound}
					for i := 0; i < int(it.BundleContentCount); i++ {
						content := it.BundleContents[i]
						contentTag := nbt.NewCompound()
						contentTag.Put("id", &nbt.IntTag{Value: content.ItemID})
						contentTag.Put("Count", &nbt.ByteTag{Value: int8(content.Count)})
						contentTag.Put("Damage", &nbt.ShortTag{Value: int16(content.Damage)})
						if content.Components != nil {
							contentTag.Put("components", cloneWorldNBTCompound(content.Components))
						}
						bundleList.Elements = append(bundleList.Elements, contentTag)
					}
					itemTag.Put("BundleItems", bundleList)
				}
				invList.Elements = append(invList.Elements, itemTag)
			}
		}
		pTag.Put("Inventory", invList)
		enderList := &nbt.ListTag{ElementType: nbt.TagCompound}
		for _, it := range data.Player.EnderItems {
			if it.Count <= 0 || it.ItemID <= 0 {
				continue
			}
			itemTag := nbt.NewCompound()
			itemTag.Put("Slot", &nbt.ByteTag{Value: int8(it.Slot)})
			itemTag.Put("id", &nbt.IntTag{Value: it.ItemID})
			itemTag.Put("Count", &nbt.ByteTag{Value: int8(it.Count)})
			itemTag.Put("Damage", &nbt.ShortTag{Value: int16(it.Damage)})
			if it.Components != nil {
				itemTag.Put("components", cloneWorldNBTCompound(it.Components))
			}
			if it.BundleContentCount > 0 {
				bundleList := &nbt.ListTag{ElementType: nbt.TagCompound}
				for index := 0; index < int(it.BundleContentCount); index++ {
					content := it.BundleContents[index]
					contentTag := nbt.NewCompound()
					contentTag.Put("id", &nbt.IntTag{Value: content.ItemID})
					contentTag.Put("Count", &nbt.ByteTag{Value: int8(content.Count)})
					contentTag.Put("Damage", &nbt.ShortTag{Value: int16(content.Damage)})
					if content.Components != nil {
						contentTag.Put("components", cloneWorldNBTCompound(content.Components))
					}
					bundleList.Elements = append(bundleList.Elements, contentTag)
				}
				itemTag.Put("BundleItems", bundleList)
			}
			enderList.Elements = append(enderList.Elements, itemTag)
		}
		pTag.Put("EnderItems", enderList)
		armorList := &nbt.ListTag{ElementType: nbt.TagCompound}
		for _, it := range data.Player.Armor {
			if it.Count > 0 && it.ItemID > 0 && it.Slot >= 0 && it.Slot < 4 {
				itemTag := nbt.NewCompound()
				itemTag.Put("Slot", &nbt.ByteTag{Value: int8(it.Slot)})
				itemTag.Put("id", &nbt.IntTag{Value: it.ItemID})
				itemTag.Put("Count", &nbt.ByteTag{Value: int8(it.Count)})
				itemTag.Put("Damage", &nbt.ShortTag{Value: int16(it.Damage)})
				if it.Components != nil {
					itemTag.Put("components", cloneWorldNBTCompound(it.Components))
				}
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
	if hasExistingLevel {
		if err := backupFileAtomically(datPath, datPath+"_old"); err != nil {
			return fmt.Errorf("preserve previous level.dat: %w", err)
		}
	}
	if err := replaceFile(tmpPath, datPath); err != nil {
		return fmt.Errorf("replace level.dat: %w", err)
	}
	return nil
}

func backupFileAtomically(sourcePath, backupPath string) error {
	source, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer source.Close()

	backup, err := os.CreateTemp(filepath.Dir(backupPath), filepath.Base(backupPath)+".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := backup.Name()
	defer os.Remove(tmpPath)
	if _, err := io.Copy(backup, source); err != nil {
		_ = backup.Close()
		return err
	}
	if err := backup.Sync(); err != nil {
		_ = backup.Close()
		return err
	}
	if err := backup.Close(); err != nil {
		return err
	}
	return replaceFile(tmpPath, backupPath)
}

// validateLevelDataForSave prevents narrowing conversions in the player NBT
// serializer from silently wrapping values and corrupting an otherwise valid
// world save. In particular, inventory counts/slots use signed bytes and item
// damage uses a signed short in the legacy player format.
func validateLevelDataForSave(data *LevelData) error {
	if data.GameMode < 0 || data.GameMode > 3 {
		return fmt.Errorf("invalid world game mode %d", data.GameMode)
	}
	if err := ValidateSavedFurnaces(data.Furnaces); err != nil {
		return err
	}
	if err := ValidateSavedBrewingStands(data.BrewingStands); err != nil {
		return err
	}
	if data.Player == nil {
		return nil
	}
	p := data.Player
	if p.GameMode < 0 || p.GameMode > 3 {
		return fmt.Errorf("invalid player game mode %d", p.GameMode)
	}
	if err := validateSavedPlayerFields(p); err != nil {
		return err
	}
	for _, effect := range p.Effects {
		if effect.ID == "" || len(effect.ID) > 128 || effect.DurationTicks <= 0 || int64(effect.DurationTicks) > 1<<31-1 || effect.Amplifier < 0 || effect.Amplifier > 255 {
			return fmt.Errorf("invalid player status effect %q", effect.ID)
		}
	}
	validateStacks := func(label string, stacks []SavedItemStack, armor bool) error {
		seen := make(map[int]struct{}, len(stacks))
		for _, stack := range stacks {
			if stack.ItemID <= 0 || stack.Count <= 0 || stack.Count > inventory.GetMaxStackSize(stack.ItemID) || stack.Count > 127 || stack.Damage < 0 || stack.Damage > 32767 {
				return fmt.Errorf("invalid %s item stack: slot=%d id=%d count=%d damage=%d", label, stack.Slot, stack.ItemID, stack.Count, stack.Damage)
			}
			if stack.Slot < -128 || stack.Slot > 127 || (armor && (stack.Slot < 0 || stack.Slot >= 4)) {
				return fmt.Errorf("invalid %s item slot %d", label, stack.Slot)
			}
			hasBundleData := stack.BundleContentCount > 0
			if !hasBundleData {
				for _, content := range stack.BundleContents {
					if content != (inventory.BundleContentStack{}) {
						hasBundleData = true
						break
					}
				}
			}
			if armor && (inventory.IsBundleItem(stack.ItemID) || hasBundleData) {
				return fmt.Errorf("invalid %s bundle item in armor slot %d", label, stack.Slot)
			}
			if inventory.IsBundleItem(stack.ItemID) {
				if !inventory.ValidateBundleContents(stack.ItemID, stack.Count, stack.BundleContents, stack.BundleContentCount) {
					return fmt.Errorf("invalid %s bundle contents in slot %d", label, stack.Slot)
				}
			} else if hasBundleData {
				return fmt.Errorf("invalid %s bundle contents on non-bundle item in slot %d", label, stack.Slot)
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
	if err := validateStacks("ender chest", p.EnderItems, false); err != nil {
		return err
	}
	for _, stack := range p.EnderItems {
		if stack.Slot < 0 || stack.Slot >= 27 {
			return fmt.Errorf("ender chest item slot %d is outside 0..26", stack.Slot)
		}
	}
	if err := validateStacks("armor", p.Armor, true); err != nil {
		return err
	}
	return nil
}

// validateExistingPlayerFields rejects values that the client would otherwise
// clamp or discard when loading the existing level.dat player compound.
func validateExistingPlayerFields(tag *nbt.CompoundTag) error {
	player := PlayerSaveData{Health: 20, Air: 300, Hunger: 20, Saturation: 5}
	if raw := tag.Get("Health"); raw != nil {
		value, ok := raw.(*nbt.FloatTag)
		if !ok {
			return fmt.Errorf("Health must be TAG_Float")
		}
		player.Health = value.Value
	}
	if raw := tag.Get("Air"); raw != nil {
		value, ok := raw.(*nbt.ShortTag)
		if !ok {
			return fmt.Errorf("Air must be TAG_Short")
		}
		player.Air = int(value.Value)
	}
	if raw := tag.Get("foodLevel"); raw != nil {
		value, ok := raw.(*nbt.IntTag)
		if !ok {
			return fmt.Errorf("foodLevel must be TAG_Int")
		}
		player.Hunger = int(value.Value)
	}
	if raw := tag.Get("foodSaturationLevel"); raw != nil {
		value, ok := raw.(*nbt.FloatTag)
		if !ok {
			return fmt.Errorf("foodSaturationLevel must be TAG_Float")
		}
		player.Saturation = value.Value
	}
	if raw := tag.Get("AbsorptionAmount"); raw != nil {
		value, ok := raw.(*nbt.FloatTag)
		if !ok {
			return fmt.Errorf("AbsorptionAmount must be TAG_Float")
		}
		player.Absorption = value.Value
	}
	if raw := tag.Get("TicksFrozen"); raw != nil {
		value, ok := raw.(*nbt.IntTag)
		if !ok {
			return fmt.Errorf("TicksFrozen must be TAG_Int")
		}
		player.FreezingTicks = int(value.Value)
	}
	if raw := tag.Get("MinecraftGoFreezingDamageTicks"); raw != nil {
		value, ok := raw.(*nbt.IntTag)
		if !ok {
			return fmt.Errorf("MinecraftGoFreezingDamageTicks must be TAG_Int")
		}
		player.FreezingDamageTicks = int(value.Value)
	}
	if err := loadSavedExperience(tag, &player); err != nil {
		return err
	}
	if raw := tag.Get("Pos"); raw != nil {
		if err := validateOptionalPlayerList(tag, "Pos", nbt.TagDouble, 3); err != nil {
			return err
		}
		list := raw.(*nbt.ListTag)
		player.X = list.Elements[0].(*nbt.DoubleTag).Value
		player.Y = list.Elements[1].(*nbt.DoubleTag).Value
		player.Z = list.Elements[2].(*nbt.DoubleTag).Value
	}
	if raw := tag.Get("Rotation"); raw != nil {
		if err := validateOptionalPlayerList(tag, "Rotation", nbt.TagFloat, 2); err != nil {
			return err
		}
		list := raw.(*nbt.ListTag)
		player.Yaw = list.Elements[0].(*nbt.FloatTag).Value
		player.Pitch = list.Elements[1].(*nbt.FloatTag).Value
	}
	if raw := tag.Get("playerGameType"); raw != nil {
		value, ok := raw.(*nbt.IntTag)
		if !ok {
			return fmt.Errorf("playerGameType must be TAG_Int")
		}
		player.GameMode = int(value.Value)
	}
	if raw := tag.Get("MinecraftGoSelectedHotbar"); raw != nil {
		value, ok := raw.(*nbt.IntTag)
		if !ok {
			return fmt.Errorf("MinecraftGoSelectedHotbar must be TAG_Int")
		}
		player.SelectedHotbar = int(value.Value)
	}
	effects, err := loadSavedEffects(tag)
	if err != nil {
		return err
	}
	player.Effects = effects
	if player.GameMode < 0 || player.GameMode > 3 {
		return fmt.Errorf("player game mode %d is outside 0..3", player.GameMode)
	}
	if player.SelectedHotbar < 0 || player.SelectedHotbar > 8 {
		return fmt.Errorf("player selected hotbar %d is outside 0..8", player.SelectedHotbar)
	}
	return validateSavedPlayerFields(&player)
}

func validateSavedPlayerFields(player *PlayerSaveData) error {
	if player == nil {
		return nil
	}
	for name, value := range map[string]float64{
		"X": player.X, "Y": player.Y, "Z": player.Z,
		"Yaw": float64(player.Yaw), "Pitch": float64(player.Pitch),
		"Health": float64(player.Health), "Saturation": float64(player.Saturation),
		"Absorption": float64(player.Absorption),
	} {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("invalid non-finite player %s", name)
		}
	}
	if player.Health < 0 || player.Health > 20 {
		return fmt.Errorf("player health %g is outside the supported range 0..20", player.Health)
	}
	if player.Air < -20 || player.Air > 300 {
		return fmt.Errorf("player air %d is outside the supported range -20..300", player.Air)
	}
	if player.Hunger < 0 || player.Hunger > 20 {
		return fmt.Errorf("player hunger %d is outside the vanilla range 0..20", player.Hunger)
	}
	if player.Saturation < 0 || player.Saturation > 20 || player.Saturation > float32(player.Hunger) {
		return fmt.Errorf("player saturation %g is outside the supported range 0..min(20, hunger)", player.Saturation)
	}
	if player.Absorption < 0 || player.Absorption > 20 {
		return fmt.Errorf("player absorption %g is outside the supported range 0..20", player.Absorption)
	}
	if player.FreezingTicks < 0 || player.FreezingTicks > 140 {
		return fmt.Errorf("player TicksFrozen %d is outside the supported range 0..140", player.FreezingTicks)
	}
	if player.FreezingDamageTicks < 0 || player.FreezingDamageTicks >= 40 {
		return fmt.Errorf("player freezing damage ticks %d is outside the supported range 0..39", player.FreezingDamageTicks)
	}
	if player.ExperienceLevel < 0 || player.ExperienceLevel > 100_000 {
		return fmt.Errorf("player experience level %d is outside the supported range 0..100000", player.ExperienceLevel)
	}
	if player.ExperiencePoints < 0 || player.ExperiencePoints >= experienceBarCap(player.ExperienceLevel) {
		return fmt.Errorf("player current experience points %d exceed the level %d bar", player.ExperiencePoints, player.ExperienceLevel)
	}
	if player.ExperienceTotal < 0 || int64(player.ExperienceTotal) > (int64(1)<<31)-1 {
		return fmt.Errorf("player total experience %d is outside the TAG_Int range", player.ExperienceTotal)
	}
	if math.Abs(player.X) > WorldBorderLimit || math.Abs(player.Z) > WorldBorderLimit || player.Y < -2048 || player.Y > 2048 {
		return fmt.Errorf("player position (%g, %g, %g) is outside the supported world bounds", player.X, player.Y, player.Z)
	}
	if player.Pitch < -90 || player.Pitch > 90 {
		return fmt.Errorf("player pitch %g is outside the supported range -90..90", player.Pitch)
	}
	if len(player.Effects) > 16 {
		return fmt.Errorf("player has %d active effects; the supported limit is 16", len(player.Effects))
	}
	return nil
}

func loadSavedExperience(tag *nbt.CompoundTag, player *PlayerSaveData) error {
	if raw := tag.Get("XpLevel"); raw != nil {
		value, ok := raw.(*nbt.IntTag)
		if !ok {
			return fmt.Errorf("XpLevel must be TAG_Int")
		}
		player.ExperienceLevel = int(value.Value)
	}
	if raw := tag.Get("XpTotal"); raw != nil {
		value, ok := raw.(*nbt.IntTag)
		if !ok {
			return fmt.Errorf("XpTotal must be TAG_Int")
		}
		player.ExperienceTotal = int(value.Value)
	}
	pointsTag := tag.Get("MinecraftGoExpPoints")
	if pointsTag != nil {
		value, ok := pointsTag.(*nbt.IntTag)
		if !ok {
			return fmt.Errorf("MinecraftGoExpPoints must be TAG_Int")
		}
		player.ExperiencePoints = int(value.Value)
		if raw := tag.Get("XpP"); raw != nil {
			progress, ok := raw.(*nbt.FloatTag)
			if !ok {
				return fmt.Errorf("XpP must be TAG_Float")
			}
			if !finiteExperienceProgress(progress.Value) || math.Abs(float64(progress.Value)-float64(value.Value)/float64(experienceBarCap(player.ExperienceLevel))) > 1e-6 {
				return fmt.Errorf("XpP does not match MinecraftGoExpPoints")
			}
		}
	} else if raw := tag.Get("XpP"); raw != nil {
		progress, ok := raw.(*nbt.FloatTag)
		if !ok {
			return fmt.Errorf("XpP must be TAG_Float")
		}
		if !finiteExperienceProgress(progress.Value) {
			return fmt.Errorf("XpP is outside the supported range [0, 1)")
		}
		player.ExperiencePoints = int(math.Round(float64(progress.Value) * float64(experienceBarCap(player.ExperienceLevel))))
	}
	if tag.Get("XpTotal") == nil {
		player.ExperienceTotal = int(experienceTotalAtLevel(player.ExperienceLevel)) + player.ExperiencePoints
	}
	return nil
}

func finiteExperienceProgress(progress float32) bool {
	return !math.IsNaN(float64(progress)) && !math.IsInf(float64(progress), 0) && progress >= 0 && progress < 1
}

func experienceBarCap(level int) int {
	if level >= 30 {
		return 112 + (level-30)*9
	}
	if level >= 15 {
		return 37 + (level-15)*5
	}
	return 7 + level*2
}

func experienceTotalAtLevel(level int) int64 {
	n := int64(level)
	switch {
	case level <= 16:
		return n*n + 6*n
	case level <= 31:
		return (5*n*n - 81*n + 720) / 2
	default:
		return (9*n*n - 325*n + 4440) / 2
	}
}

// ValidateSavedFurnaces rejects malformed or unsafe furnace NBT values.
func ValidateSavedFurnaces(furnaces []SavedFurnace) error {
	if len(furnaces) > 1<<16 {
		return fmt.Errorf("furnace count %d exceeds save limit", len(furnaces))
	}
	type savedFurnaceKey struct {
		dimension int
		position  BlockPos
	}
	seen := make(map[savedFurnaceKey]struct{}, len(furnaces))
	validateStack := func(label string, id int32, count, damage int) error {
		if id == 0 {
			if count != 0 || damage != 0 {
				return fmt.Errorf("empty furnace %s slot has count or damage", label)
			}
			return nil
		}
		if id < 0 || count <= 0 || count > inventory.GetMaxStackSize(id) || damage < 0 || damage > 32767 {
			return fmt.Errorf("invalid furnace %s stack: id=%d count=%d damage=%d", label, id, count, damage)
		}
		return nil
	}
	for _, furnace := range furnaces {
		if furnace.Kind > 2 {
			return fmt.Errorf("invalid furnace kind %d", furnace.Kind)
		}
		if furnace.Dimension < 0 || furnace.Dimension > 2 {
			return fmt.Errorf("invalid furnace dimension %d", furnace.Dimension)
		}
		pos := BlockPos{X: furnace.X, Y: furnace.Y, Z: furnace.Z}
		if !ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
			return fmt.Errorf("invalid furnace position %v", pos)
		}
		key := savedFurnaceKey{dimension: furnace.Dimension, position: pos}
		if _, ok := seen[key]; ok {
			return fmt.Errorf("duplicate furnace position %v", pos)
		}
		seen[key] = struct{}{}
		if err := validateStack("input", furnace.InputID, furnace.InputCount, furnace.InputDamage); err != nil {
			return err
		}
		if err := validateStack("fuel", furnace.FuelID, furnace.FuelCount, furnace.FuelDamage); err != nil {
			return err
		}
		if err := validateStack("output", furnace.OutputID, furnace.OutputCount, furnace.OutputDamage); err != nil {
			return err
		}
		if furnace.BurnTimeRemaining < 0 || furnace.BurnTimeRemaining > 1_000_000 || furnace.MaxBurnTime < furnace.BurnTimeRemaining || furnace.MaxBurnTime > 1_000_000 ||
			furnace.CookTimeTotal <= 0 || furnace.CookTimeTotal > 10_000 || furnace.CookTimeProgress < 0 || furnace.CookTimeProgress >= furnace.CookTimeTotal {
			return fmt.Errorf("invalid furnace timers at %v", pos)
		}
	}
	return nil
}

// ValidateSavedBrewingStands rejects malformed or unsafe brewing-stand data.
func ValidateSavedBrewingStands(stands []SavedBrewingStand) error {
	if len(stands) > 1<<16 {
		return fmt.Errorf("brewing stand count %d exceeds save limit", len(stands))
	}
	type key struct {
		dimension int
		position  BlockPos
	}
	seen := make(map[key]struct{}, len(stands))
	for _, stand := range stands {
		if stand.Dimension < 0 || stand.Dimension > 2 {
			return fmt.Errorf("invalid brewing stand dimension %d", stand.Dimension)
		}
		pos := BlockPos{X: stand.X, Y: stand.Y, Z: stand.Z}
		if !ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
			return fmt.Errorf("invalid brewing stand position %v", pos)
		}
		k := key{dimension: stand.Dimension, position: pos}
		if _, ok := seen[k]; ok {
			return fmt.Errorf("duplicate brewing stand position %v", pos)
		}
		seen[k] = struct{}{}
		if stand.Fuel < 0 || stand.Fuel > inventory.BrewingStandFuelCapacity || stand.BrewTime < 0 || stand.BrewTime > inventory.BrewingDurationTicks {
			return fmt.Errorf("invalid brewing stand timers at %v", pos)
		}
		if stand.IngredientID == 0 {
			if stand.IngredientCount != 0 || stand.IngredientDamage != 0 {
				return fmt.Errorf("empty brewing ingredient has count or damage at %v", pos)
			}
		} else if stand.IngredientID < 0 || stand.IngredientCount <= 0 || stand.IngredientCount > inventory.GetMaxStackSize(stand.IngredientID) || stand.IngredientDamage < 0 || stand.IngredientDamage > 32767 {
			return fmt.Errorf("invalid brewing ingredient at %v", pos)
		}
		for i, id := range stand.BottleIDs {
			if id == 0 {
				if stand.BottlePotions[i] != "" || stand.BottleDamage[i] != 0 {
					return fmt.Errorf("empty brewing bottle slot %d has data at %v", i, pos)
				}
				continue
			}
			if id < 0 || !inventory.IsPotionItem(id) || stand.BottlePotions[i] == "" || len(stand.BottlePotions[i]) > 128 || stand.BottleDamage[i] < 0 || stand.BottleDamage[i] > 32767 {
				return fmt.Errorf("invalid brewing bottle slot %d at %v", i, pos)
			}
		}
	}
	return nil
}

func loadSavedMobGriefing(data *nbt.CompoundTag) (bool, error) {
	gameRulesRaw := data.Get("GameRules")
	if gameRulesRaw == nil {
		return true, nil // Java's default for existing worlds without explicit rules.
	}
	gameRules, ok := gameRulesRaw.(*nbt.CompoundTag)
	if !ok || gameRules == nil {
		return false, fmt.Errorf("GameRules is not a compound")
	}
	raw := gameRules.Get("mobGriefing")
	if raw == nil {
		return true, nil
	}
	value, ok := raw.(*nbt.StringTag)
	if !ok || value == nil {
		return false, fmt.Errorf("GameRules.mobGriefing is not a string")
	}
	parsed, err := strconv.ParseBool(value.Value)
	if err != nil {
		return false, fmt.Errorf("GameRules.mobGriefing has invalid value %q", value.Value)
	}
	return parsed, nil
}

func validateOptionalTagType(tag *nbt.CompoundTag, key string, expected nbt.TagType) error {
	if raw := tag.Get(key); raw != nil && raw.Type() != expected {
		return fmt.Errorf("invalid %s tag: expected %s, got %s", key, expected, raw.Type())
	}
	return nil
}

func validateOptionalPlayerList(tag *nbt.CompoundTag, key string, elementType nbt.TagType, count int) error {
	raw := tag.Get(key)
	if raw == nil {
		return nil
	}
	list, ok := raw.(*nbt.ListTag)
	if !ok || len(list.Elements) != count || list.ElementType != elementType {
		return fmt.Errorf("invalid player %s tag: expected a list of %d %s values", key, count, elementType)
	}
	for index, element := range list.Elements {
		if element == nil || element.Type() != elementType {
			return fmt.Errorf("invalid player %s element %d: expected %s", key, index, elementType)
		}
	}
	return nil
}

func loadSavedInventory(tag *nbt.CompoundTag) ([]SavedItemStack, error) {
	stacks, err := loadSavedInventoryField(tag, "Inventory")
	if err != nil {
		return nil, fmt.Errorf("invalid level.dat player inventory: %w", err)
	}
	return stacks, nil
}

func loadSavedInventoryField(tag *nbt.CompoundTag, field string) ([]SavedItemStack, error) {
	raw := tag.Get(field)
	if raw == nil {
		return nil, nil
	}
	list, ok := raw.(*nbt.ListTag)
	if !ok {
		return nil, fmt.Errorf("expected TAG_List, got %s", raw.Type())
	}
	if len(list.Elements) == 0 {
		return nil, nil
	}
	if list.ElementType != nbt.TagCompound {
		return nil, fmt.Errorf("expected compound elements, got %s", list.ElementType)
	}

	stacks := make([]SavedItemStack, 0, len(list.Elements))
	seenSlots := make(map[int]struct{}, len(list.Elements))
	for index, element := range list.Elements {
		item, ok := element.(*nbt.CompoundTag)
		if !ok || item == nil {
			return nil, fmt.Errorf("entry %d: expected TAG_Compound", index)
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
				return nil, fmt.Errorf("entry %d: malformed Damage tag", index)
			}
			damage = int32(damageTag.Value)
		}

		// Empty item compounds occur in some vanilla player lists. Ignore them,
		// but fail closed on partially present stacks so a later save cannot
		// silently replace unreadable items with an empty or zero-valued stack.
		if !hasSlot && !hasCount && !hasID && item.Get("Damage") == nil && item.Get("BundleItems") == nil && item.Get("components") == nil {
			continue
		}
		if !hasSlot || !hasCount || !hasID {
			return nil, fmt.Errorf("entry %d: incomplete stack", index)
		}
		if itemID <= 0 || countTag.Value <= 0 || int(countTag.Value) > inventory.GetMaxStackSize(itemID) {
			return nil, fmt.Errorf("entry %d: item id %d or count %d is invalid", index, itemID, countTag.Value)
		}
		slot := int(slotTag.Value)
		if _, duplicate := seenSlots[slot]; duplicate {
			return nil, fmt.Errorf("duplicate slot %d", slot)
		}
		seenSlots[slot] = struct{}{}
		components, componentsOK := item.Get("components").(*nbt.CompoundTag)
		if item.Get("components") != nil && !componentsOK {
			return nil, fmt.Errorf("entry %d: malformed components", index)
		}
		extraComponents := cloneWorldNBTCompound(components)
		if extraComponents != nil {
			delete(extraComponents.Value, "minecraft:damage")
			delete(extraComponents.Value, "minecraft:bundle_contents")
			if len(extraComponents.Value) == 0 {
				extraComponents = nil
			}
		}
		savedStack := SavedItemStack{Slot: slot, ItemID: itemID, Count: int(countTag.Value), Damage: int(damage), Components: extraComponents}
		if err := loadBundleContents(item, index, &savedStack); err != nil {
			return nil, err
		}
		if inventory.IsBundleItem(itemID) && !inventory.ValidateBundleContents(itemID, savedStack.Count, savedStack.BundleContents, savedStack.BundleContentCount) {
			return nil, fmt.Errorf("invalid level.dat player inventory entry %d: invalid bundle contents", index)
		}
		stacks = append(stacks, savedStack)
	}
	return stacks, nil
}

func loadBundleContents(item *nbt.CompoundTag, entryIndex int, stack *SavedItemStack) error {
	raw := item.Get("BundleItems")
	if raw == nil {
		return nil
	}
	if stack == nil || !inventory.IsBundleItem(stack.ItemID) {
		return fmt.Errorf("invalid level.dat player inventory entry %d: BundleItems on a non-bundle item", entryIndex)
	}
	list, ok := raw.(*nbt.ListTag)
	if !ok || list.ElementType != nbt.TagCompound || len(list.Elements) > inventory.BundleCapacity {
		return fmt.Errorf("invalid level.dat player inventory entry %d: malformed BundleItems list", entryIndex)
	}
	for i, element := range list.Elements {
		content, ok := element.(*nbt.CompoundTag)
		if !ok || content == nil {
			return fmt.Errorf("invalid level.dat player inventory entry %d: BundleItems element %d is not a compound", entryIndex, i)
		}
		var itemID int32
		switch idTag := content.Get("id").(type) {
		case *nbt.IntTag:
			itemID = idTag.Value
		case *nbt.ShortTag:
			itemID = int32(idTag.Value)
		default:
			return fmt.Errorf("invalid level.dat player inventory entry %d: BundleItems element %d has invalid id", entryIndex, i)
		}
		countTag, ok := content.Get("Count").(*nbt.ByteTag)
		if !ok || countTag.Value <= 0 {
			return fmt.Errorf("invalid level.dat player inventory entry %d: BundleItems element %d has invalid Count", entryIndex, i)
		}
		damage := uint16(0)
		if damageRaw := content.Get("Damage"); damageRaw != nil {
			damageTag, valid := damageRaw.(*nbt.ShortTag)
			if !valid || damageTag.Value < 0 {
				return fmt.Errorf("invalid level.dat player inventory entry %d: BundleItems element %d has invalid Damage", entryIndex, i)
			}
			damage = uint16(damageTag.Value)
		}
		components, componentsOK := content.Get("components").(*nbt.CompoundTag)
		if content.Get("components") != nil && !componentsOK {
			return fmt.Errorf("invalid level.dat player inventory entry %d: BundleItems element %d has malformed components", entryIndex, i)
		}
		extraComponents := cloneWorldNBTCompound(components)
		if extraComponents != nil {
			delete(extraComponents.Value, "minecraft:damage")
			if len(extraComponents.Value) == 0 {
				extraComponents = nil
			}
		}
		stack.BundleContents[i] = inventory.BundleContentStack{ItemID: itemID, Count: uint8(countTag.Value), Damage: damage, Components: extraComponents}
	}
	stack.BundleContentCount = uint8(len(list.Elements))
	return nil
}

func loadSavedArmor(tag *nbt.CompoundTag) ([]SavedItemStack, error) {
	raw := tag.Get("ArmorItems")
	if raw == nil {
		return nil, nil
	}
	list, ok := raw.(*nbt.ListTag)
	if !ok {
		return nil, fmt.Errorf("invalid level.dat player armor: expected TAG_List, got %s", raw.Type())
	}
	if len(list.Elements) == 0 {
		return nil, nil
	}
	if list.ElementType != nbt.TagCompound {
		return nil, fmt.Errorf("invalid level.dat player armor: expected compound elements, got %s", list.ElementType)
	}

	stacks := make([]SavedItemStack, 0, len(list.Elements))
	seenSlots := make(map[int]struct{}, len(list.Elements))
	for index, element := range list.Elements {
		item, ok := element.(*nbt.CompoundTag)
		if !ok || item == nil {
			return nil, fmt.Errorf("invalid level.dat player armor entry %d: expected TAG_Compound", index)
		}
		if item.Get("BundleItems") != nil {
			return nil, fmt.Errorf("invalid level.dat player armor entry %d: bundles are not armor", index)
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
				return nil, fmt.Errorf("invalid level.dat player armor entry %d: malformed Damage tag", index)
			}
			damage = int32(damageTag.Value)
		}
		if !hasSlot && !hasCount && !hasID && item.Get("Damage") == nil {
			continue
		}
		if !hasCount || !hasID {
			return nil, fmt.Errorf("invalid level.dat player armor entry %d: incomplete stack", index)
		}
		slot := index
		if hasSlot {
			slot = int(slotTag.Value)
		} else if len(list.Elements) != 4 {
			return nil, fmt.Errorf("invalid level.dat player armor entry %d: missing Slot tag", index)
		}
		if slot < 0 || slot >= 4 || itemID <= 0 || countTag.Value <= 0 {
			return nil, fmt.Errorf("invalid level.dat player armor entry %d: slot %d, item id %d, or count %d is invalid", index, slot, itemID, countTag.Value)
		}
		if _, duplicate := seenSlots[slot]; duplicate {
			return nil, fmt.Errorf("invalid level.dat player armor: duplicate slot %d", slot)
		}
		seenSlots[slot] = struct{}{}
		components, componentsOK := item.Get("components").(*nbt.CompoundTag)
		if item.Get("components") != nil && !componentsOK {
			return nil, fmt.Errorf("invalid level.dat player armor entry %d: malformed components", index)
		}
		extraComponents := cloneWorldNBTCompound(components)
		if extraComponents != nil {
			delete(extraComponents.Value, "minecraft:damage")
			if len(extraComponents.Value) == 0 {
				extraComponents = nil
			}
		}
		stacks = append(stacks, SavedItemStack{Slot: slot, ItemID: itemID, Count: int(countTag.Value), Damage: int(damage), Components: extraComponents})
	}
	return stacks, nil
}

func loadSavedEffects(tag *nbt.CompoundTag) ([]PlayerStatusEffect, error) {
	raw := tag.Get("ActiveEffects")
	if raw == nil {
		return nil, nil
	}
	list, ok := raw.(*nbt.ListTag)
	if !ok {
		return nil, fmt.Errorf("invalid level.dat active effects: expected TAG_List, got %s", raw.Type())
	}
	if len(list.Elements) == 0 {
		return nil, nil
	}
	if list.ElementType != nbt.TagCompound {
		return nil, fmt.Errorf("invalid level.dat active effects: expected compound elements, got %s", list.ElementType)
	}
	effects := make([]PlayerStatusEffect, 0, len(list.Elements))
	for index, element := range list.Elements {
		effectTag, ok := element.(*nbt.CompoundTag)
		if !ok || effectTag == nil {
			return nil, fmt.Errorf("invalid level.dat active effect %d: expected TAG_Compound", index)
		}
		idTag, hasID := effectTag.Get("id").(*nbt.StringTag)
		durationTag, hasDuration := effectTag.Get("duration").(*nbt.IntTag)
		amplifierTag, hasAmplifier := effectTag.Get("amplifier").(*nbt.ByteTag)
		if !hasID || !hasDuration || !hasAmplifier || idTag.Value == "" || len(idTag.Value) > 128 || durationTag.Value <= 0 {
			return nil, fmt.Errorf("invalid level.dat active effect %d: incomplete or invalid fields", index)
		}
		effects = append(effects, PlayerStatusEffect{ID: idTag.Value, DurationTicks: int(durationTag.Value), Amplifier: int(uint8(amplifierTag.Value))})
	}
	return effects, nil
}

func loadSavedAdvancements(tag *nbt.CompoundTag) ([]string, error) {
	raw := tag.Get("Advancements")
	if raw == nil {
		return nil, nil
	}
	list, ok := raw.(*nbt.ListTag)
	if !ok {
		return nil, fmt.Errorf("invalid level.dat advancements: expected TAG_List, got %s", raw.Type())
	}
	if len(list.Elements) == 0 {
		return nil, nil
	}
	if list.ElementType != nbt.TagString {
		return nil, fmt.Errorf("invalid level.dat advancements: expected string elements, got %s", list.ElementType)
	}
	ids := make([]string, 0, len(list.Elements))
	for index, element := range list.Elements {
		idTag, ok := element.(*nbt.StringTag)
		if !ok || idTag == nil || idTag.Value == "" || len(idTag.Value) > 256 {
			return nil, fmt.Errorf("invalid level.dat advancement %d: invalid id", index)
		}
		ids = append(ids, idTag.Value)
	}
	return ids, nil
}

// LoadLevel reads level.dat if present.
func (sm *SaveManager) LoadLevel() (*LevelData, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	if sm.closed {
		return nil, os.ErrClosed
	}

	datPath := filepath.Join(sm.worldDir, "level.dat")
	encoded, err := os.ReadFile(datPath)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
		return sm.recoverLevelFromBackup(datPath, err)
	}
	data, err := decodeLevelData(encoded)
	if err != nil {
		return sm.recoverLevelFromBackup(datPath, err)
	}
	return data, nil
}

// SavePlayer writes one player's data to a UUID-scoped playerdata directory.
// It reuses the level.dat player NBT codec without changing this world's
// level.dat, so multiplayer players can be persisted independently.
func (sm *SaveManager) SavePlayer(uuid [16]byte, player *PlayerSaveData) error {
	if player == nil {
		return fmt.Errorf("cannot save nil player data")
	}
	sm.playerMu.Lock()
	defer sm.playerMu.Unlock()
	sm.mu.Lock()
	if sm.closed {
		sm.mu.Unlock()
		return os.ErrClosed
	}
	worldDir := sm.worldDir
	sm.mu.Unlock()

	playerDir := filepath.Join(worldDir, "players", fmt.Sprintf("%x", uuid[:]))
	playerManager, err := NewSaveManager(playerDir)
	if err != nil {
		return fmt.Errorf("open player data storage: %w", err)
	}
	saveErr := playerManager.SaveLevel(&LevelData{LevelName: "Player Data", GameMode: player.GameMode, Player: player})
	closeErr := playerManager.Close()
	if saveErr != nil {
		return fmt.Errorf("save player data: %w", saveErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close player data storage: %w", closeErr)
	}
	return nil
}

// LoadPlayer reads data for a UUID-scoped player. A missing file returns
// (nil, nil), which lets servers initialize a new player's defaults.
func (sm *SaveManager) LoadPlayer(uuid [16]byte) (*PlayerSaveData, error) {
	sm.playerMu.Lock()
	defer sm.playerMu.Unlock()
	sm.mu.Lock()
	if sm.closed {
		sm.mu.Unlock()
		return nil, os.ErrClosed
	}
	worldDir := sm.worldDir
	sm.mu.Unlock()

	playerDir := filepath.Join(worldDir, "players", fmt.Sprintf("%x", uuid[:]))
	if _, err := os.Stat(filepath.Join(playerDir, "level.dat")); err != nil && os.IsNotExist(err) {
		if _, backupErr := os.Stat(filepath.Join(playerDir, "level.dat_old")); os.IsNotExist(backupErr) {
			return nil, nil
		}
	}
	playerManager, err := NewSaveManager(playerDir)
	if err != nil {
		return nil, fmt.Errorf("open player data storage: %w", err)
	}
	data, loadErr := playerManager.LoadLevel()
	closeErr := playerManager.Close()
	if loadErr != nil {
		if os.IsNotExist(loadErr) {
			return nil, nil
		}
		return nil, fmt.Errorf("load player data: %w", loadErr)
	}
	if closeErr != nil {
		return nil, fmt.Errorf("close player data storage: %w", closeErr)
	}
	if data == nil || data.Player == nil {
		return nil, nil
	}
	return data.Player, nil
}

func (sm *SaveManager) recoverLevelFromBackup(datPath string, currentErr error) (*LevelData, error) {
	backupPath := datPath + "_old"
	backupBytes, err := os.ReadFile(backupPath)
	if err != nil {
		if os.IsNotExist(currentErr) && os.IsNotExist(err) {
			return nil, currentErr
		}
		return nil, fmt.Errorf("level.dat could not be loaded (%v), and level.dat_old is unavailable: %w", currentErr, err)
	}
	data, err := decodeLevelData(backupBytes)
	if err != nil {
		return nil, fmt.Errorf("level.dat could not be loaded (%v), and level.dat_old is invalid: %w", currentErr, err)
	}

	if _, err := os.Stat(datPath); err == nil {
		archive, createErr := os.CreateTemp(sm.worldDir, "level.dat_corrupt-*")
		if createErr != nil {
			return nil, fmt.Errorf("create corrupt level.dat archive: %w", createErr)
		}
		archivePath := archive.Name()
		if closeErr := archive.Close(); closeErr != nil {
			_ = os.Remove(archivePath)
			return nil, fmt.Errorf("close corrupt level.dat archive: %w", closeErr)
		}
		if err := backupFileAtomically(datPath, archivePath); err != nil {
			_ = os.Remove(archivePath)
			return nil, fmt.Errorf("archive corrupt level.dat: %w", err)
		}
		log.Printf("[World] Preserved unreadable level.dat at %s", archivePath)
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("inspect unreadable level.dat before recovery: %w", err)
	}

	if err := backupFileAtomically(backupPath, datPath); err != nil {
		return nil, fmt.Errorf("restore level.dat from level.dat_old: %w", err)
	}
	log.Printf("[World] Restored level.dat from its last-good backup after load failure: %v", currentErr)
	return data, nil
}

func decodeLevelData(encoded []byte) (*LevelData, error) {
	_, root, err := nbt.ReadGzipped(bytes.NewReader(encoded))
	if err != nil {
		return nil, err
	}
	if root == nil {
		return nil, fmt.Errorf("invalid level.dat: missing root compound")
	}
	dataTag, ok := root.Get("Data").(*nbt.CompoundTag)
	if !ok || dataTag == nil {
		return nil, fmt.Errorf("invalid level.dat: missing Data compound")
	}
	for _, field := range []struct {
		name   string
		typeID nbt.TagType
	}{
		{"RandomSeed", nbt.TagLong}, {"Time", nbt.TagLong}, {"DayTime", nbt.TagLong},
		{"SpawnX", nbt.TagInt}, {"SpawnY", nbt.TagInt}, {"SpawnZ", nbt.TagInt},
		{"LevelName", nbt.TagString}, {"GameType", nbt.TagInt}, {"allowCommands", nbt.TagByte},
	} {
		if err := validateOptionalTagType(dataTag, field.name, field.typeID); err != nil {
			return nil, fmt.Errorf("invalid level.dat Data: %w", err)
		}
	}
	mobGriefing, err := loadSavedMobGriefing(dataTag)
	if err != nil {
		return nil, fmt.Errorf("invalid level.dat game rules: %w", err)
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
		AllowCommands: func() bool {
			value, ok := dataTag.Get("allowCommands").(*nbt.ByteTag)
			return ok && value.Value != 0
		}(),
		MobGriefing: mobGriefing,
	}
	res.Furnaces, err = loadSavedFurnaces(dataTag)
	if err != nil {
		return nil, err
	}
	res.BrewingStands, err = loadSavedBrewingStands(dataTag)
	if err != nil {
		return nil, err
	}

	if playerRaw := dataTag.Get("Player"); playerRaw != nil {
		pTag, ok := playerRaw.(*nbt.CompoundTag)
		if !ok || pTag == nil {
			return nil, fmt.Errorf("invalid level.dat: Player is not a compound")
		}
		pd := &PlayerSaveData{
			Health:     20.0,
			Air:        300,
			Hunger:     20,
			Saturation: 5.0,
		}
		if raw := pTag.Get("playerGameType"); raw != nil {
			gameModeTag, ok := raw.(*nbt.IntTag)
			if !ok {
				return nil, fmt.Errorf("invalid level.dat player playerGameType: expected TAG_Int")
			}
			pd.GameMode = int(gameModeTag.Value)
		}
		if raw := pTag.Get("MinecraftGoSelectedHotbar"); raw != nil {
			selectedHotbarTag, ok := raw.(*nbt.IntTag)
			if !ok {
				return nil, fmt.Errorf("invalid level.dat player MinecraftGoSelectedHotbar: expected TAG_Int")
			}
			pd.SelectedHotbar = int(selectedHotbarTag.Value)
		}
		if raw := pTag.Get("Health"); raw != nil {
			healthTag, ok := raw.(*nbt.FloatTag)
			if !ok {
				return nil, fmt.Errorf("invalid level.dat player Health: expected TAG_Float")
			}
			pd.Health = healthTag.Value
		}
		if raw := pTag.Get("Air"); raw != nil {
			airTag, ok := raw.(*nbt.ShortTag)
			if !ok {
				return nil, fmt.Errorf("invalid level.dat player Air: expected TAG_Short")
			}
			pd.Air = int(airTag.Value)
		}
		if raw := pTag.Get("foodLevel"); raw != nil {
			foodTag, ok := raw.(*nbt.IntTag)
			if !ok {
				return nil, fmt.Errorf("invalid level.dat player foodLevel: expected TAG_Int")
			}
			pd.Hunger = int(foodTag.Value)
		}
		if raw := pTag.Get("foodSaturationLevel"); raw != nil {
			saturationTag, ok := raw.(*nbt.FloatTag)
			if !ok {
				return nil, fmt.Errorf("invalid level.dat player foodSaturationLevel: expected TAG_Float")
			}
			pd.Saturation = saturationTag.Value
		}
		if raw := pTag.Get("AbsorptionAmount"); raw != nil {
			absorptionTag, ok := raw.(*nbt.FloatTag)
			if !ok {
				return nil, fmt.Errorf("invalid level.dat player AbsorptionAmount: expected TAG_Float")
			}
			pd.Absorption = absorptionTag.Value
		}
		if raw := pTag.Get("TicksFrozen"); raw != nil {
			freezingTag, ok := raw.(*nbt.IntTag)
			if !ok {
				return nil, fmt.Errorf("invalid level.dat player TicksFrozen: expected TAG_Int")
			}
			pd.FreezingTicks = int(freezingTag.Value)
		}
		if raw := pTag.Get("MinecraftGoFreezingDamageTicks"); raw != nil {
			damageTicksTag, ok := raw.(*nbt.IntTag)
			if !ok {
				return nil, fmt.Errorf("invalid level.dat player MinecraftGoFreezingDamageTicks: expected TAG_Int")
			}
			pd.FreezingDamageTicks = int(damageTicksTag.Value)
		}
		if err := loadSavedExperience(pTag, pd); err != nil {
			return nil, fmt.Errorf("invalid level.dat player experience: %w", err)
		}
		pd.Effects, err = loadSavedEffects(pTag)
		if err != nil {
			return nil, err
		}

		if raw := pTag.Get("Pos"); raw != nil {
			posList, ok := raw.(*nbt.ListTag)
			if !ok || len(posList.Elements) != 3 || posList.ElementType != nbt.TagDouble {
				return nil, fmt.Errorf("invalid level.dat player Pos: expected a list of three doubles")
			}
			coords := [3]*float64{&pd.X, &pd.Y, &pd.Z}
			for index, element := range posList.Elements {
				doubleTag, ok := element.(*nbt.DoubleTag)
				if !ok {
					return nil, fmt.Errorf("invalid level.dat player Pos element %d: expected TAG_Double", index)
				}
				*coords[index] = doubleTag.Value
			}
		}

		if raw := pTag.Get("Rotation"); raw != nil {
			rotationList, ok := raw.(*nbt.ListTag)
			if !ok || len(rotationList.Elements) != 2 || rotationList.ElementType != nbt.TagFloat {
				return nil, fmt.Errorf("invalid level.dat player Rotation: expected a list of two floats")
			}
			for index, element := range rotationList.Elements {
				rotationTag, ok := element.(*nbt.FloatTag)
				if !ok {
					return nil, fmt.Errorf("invalid level.dat player Rotation element %d: expected TAG_Float", index)
				}
				if index == 0 {
					pd.Yaw = rotationTag.Value
				} else {
					pd.Pitch = rotationTag.Value
				}
			}
		}

		pd.Inventory, err = loadSavedInventory(pTag)
		if err != nil {
			return nil, err
		}
		pd.EnderItems, err = loadSavedInventoryField(pTag, "EnderItems")
		if err != nil {
			return nil, fmt.Errorf("invalid level.dat player EnderItems: %w", err)
		}
		for i := range pd.EnderItems {
			entry := nbt.NewCompound()
			entry.Put("id", &nbt.IntTag{Value: pd.EnderItems[i].ItemID})
			entry.Put("Count", &nbt.ByteTag{Value: int8(pd.EnderItems[i].Count)})
			if pd.EnderItems[i].BundleContentCount > 0 {
				bundleList := &nbt.ListTag{ElementType: nbt.TagCompound}
				for j := 0; j < int(pd.EnderItems[i].BundleContentCount); j++ {
					content := pd.EnderItems[i].BundleContents[j]
					contentTag := nbt.NewCompound()
					contentTag.Put("id", &nbt.IntTag{Value: content.ItemID})
					contentTag.Put("Count", &nbt.ByteTag{Value: int8(content.Count)})
					contentTag.Put("Damage", &nbt.ShortTag{Value: int16(content.Damage)})
					if content.Components != nil {
						contentTag.Put("components", cloneWorldNBTCompound(content.Components))
					}
					bundleList.Elements = append(bundleList.Elements, contentTag)
				}
				entry.Put("BundleItems", bundleList)
			}
			if err := loadBundleContents(entry, i, &pd.EnderItems[i]); err != nil {
				return nil, fmt.Errorf("invalid level.dat player EnderItems: %w", err)
			}
		}
		for _, stack := range pd.EnderItems {
			if stack.Slot < 0 || stack.Slot >= 27 {
				return nil, fmt.Errorf("invalid level.dat player EnderItems slot %d: outside 0..26", stack.Slot)
			}
		}
		pd.Armor, err = loadSavedArmor(pTag)
		if err != nil {
			return nil, err
		}
		pd.Advancements, err = loadSavedAdvancements(pTag)
		if err != nil {
			return nil, err
		}
		res.Player = pd
	}
	if err := validateLevelDataForSave(res); err != nil {
		return nil, fmt.Errorf("invalid level.dat contents: %w", err)
	}

	return res, nil
}

func loadSavedFurnaces(tag *nbt.CompoundTag) ([]SavedFurnace, error) {
	raw := tag.Get("MinecraftGoFurnaces")
	if raw == nil {
		return nil, nil
	}
	list, ok := raw.(*nbt.ListTag)
	if !ok || list.ElementType != nbt.TagCompound {
		return nil, fmt.Errorf("invalid MinecraftGoFurnaces: expected compound list")
	}
	if len(list.Elements) > 1<<16 {
		return nil, fmt.Errorf("invalid MinecraftGoFurnaces: count %d exceeds save limit", len(list.Elements))
	}
	fields := []string{
		"Dimension", "X", "Y", "Z", "InputID", "FuelID", "OutputID",
		"InputCount", "FuelCount", "OutputCount", "InputDamage", "FuelDamage", "OutputDamage",
		"BurnTimeRemaining", "MaxBurnTime", "CookTimeProgress", "CookTimeTotal",
	}
	readInt := func(compound *nbt.CompoundTag, key string) (int32, error) {
		value, ok := compound.Get(key).(*nbt.IntTag)
		if !ok || value == nil {
			return 0, fmt.Errorf("field %s is missing or not an int", key)
		}
		return value.Value, nil
	}
	furnaces := make([]SavedFurnace, 0, len(list.Elements))
	for index, element := range list.Elements {
		compound, ok := element.(*nbt.CompoundTag)
		if !ok || compound == nil {
			return nil, fmt.Errorf("invalid MinecraftGoFurnaces entry %d: expected compound", index)
		}
		values := make(map[string]int32, len(fields))
		for _, field := range fields {
			value, err := readInt(compound, field)
			if err != nil {
				return nil, fmt.Errorf("invalid MinecraftGoFurnaces entry %d: %w", index, err)
			}
			values[field] = value
		}
		furnace := SavedFurnace{
			Dimension: int(values["Dimension"]),
			X:         values["X"], Y: values["Y"], Z: values["Z"],
			InputID: values["InputID"], FuelID: values["FuelID"], OutputID: values["OutputID"],
			InputCount: int(values["InputCount"]), FuelCount: int(values["FuelCount"]), OutputCount: int(values["OutputCount"]),
			InputDamage: int(values["InputDamage"]), FuelDamage: int(values["FuelDamage"]), OutputDamage: int(values["OutputDamage"]),
			BurnTimeRemaining: int(values["BurnTimeRemaining"]), MaxBurnTime: int(values["MaxBurnTime"]),
			CookTimeProgress: int(values["CookTimeProgress"]), CookTimeTotal: int(values["CookTimeTotal"]),
		}
		if kind, exists := compound.Get("Kind").(*nbt.ByteTag); exists && kind.Value >= 0 {
			furnace.Kind = uint8(kind.Value)
		} else if compound.Get("Kind") != nil {
			return nil, fmt.Errorf("invalid MinecraftGoFurnaces entry %d: field Kind is malformed", index)
		}
		furnaces = append(furnaces, furnace)
	}
	if err := ValidateSavedFurnaces(furnaces); err != nil {
		return nil, err
	}
	return furnaces, nil
}

func loadSavedBrewingStands(tag *nbt.CompoundTag) ([]SavedBrewingStand, error) {
	raw := tag.Get("MinecraftGoBrewingStands")
	if raw == nil {
		return nil, nil
	}
	list, ok := raw.(*nbt.ListTag)
	if !ok || list.ElementType != nbt.TagCompound {
		return nil, fmt.Errorf("invalid MinecraftGoBrewingStands: expected compound list")
	}
	if len(list.Elements) > 1<<16 {
		return nil, fmt.Errorf("invalid MinecraftGoBrewingStands: count %d exceeds save limit", len(list.Elements))
	}
	readInt := func(compound *nbt.CompoundTag, field string) (int32, error) {
		value, ok := compound.Get(field).(*nbt.IntTag)
		if !ok || value == nil {
			return 0, fmt.Errorf("field %s is missing or not an int", field)
		}
		return value.Value, nil
	}
	stands := make([]SavedBrewingStand, 0, len(list.Elements))
	for index, element := range list.Elements {
		compound, ok := element.(*nbt.CompoundTag)
		if !ok || compound == nil {
			return nil, fmt.Errorf("invalid MinecraftGoBrewingStands entry %d: expected compound", index)
		}
		fields := []string{"Dimension", "X", "Y", "Z", "IngredientID", "IngredientCount", "IngredientDamage", "Fuel", "BrewTime"}
		values := make(map[string]int32, len(fields))
		for _, field := range fields {
			value, err := readInt(compound, field)
			if err != nil {
				return nil, fmt.Errorf("invalid MinecraftGoBrewingStands entry %d: %w", index, err)
			}
			values[field] = value
		}
		stand := SavedBrewingStand{
			Dimension: int(values["Dimension"]), X: values["X"], Y: values["Y"], Z: values["Z"],
			IngredientID: values["IngredientID"], IngredientCount: int(values["IngredientCount"]), IngredientDamage: int(values["IngredientDamage"]),
			Fuel: int(values["Fuel"]), BrewTime: int(values["BrewTime"]),
		}
		for i := range stand.BottleIDs {
			id, err := readInt(compound, fmt.Sprintf("Bottle%dID", i))
			if err != nil {
				return nil, fmt.Errorf("invalid MinecraftGoBrewingStands entry %d: %w", index, err)
			}
			stand.BottleIDs[i] = id
			damage, err := readInt(compound, fmt.Sprintf("Bottle%dDamage", i))
			if err != nil {
				return nil, fmt.Errorf("invalid MinecraftGoBrewingStands entry %d: %w", index, err)
			}
			stand.BottleDamage[i] = int(damage)
			potion, exists := compound.Get(fmt.Sprintf("Bottle%dPotion", i)).(*nbt.StringTag)
			if !exists || potion == nil {
				return nil, fmt.Errorf("invalid MinecraftGoBrewingStands entry %d: bottle %d potion is missing or not a string", index, i)
			}
			stand.BottlePotions[i] = potion.Value
		}
		stands = append(stands, stand)
	}
	if err := ValidateSavedBrewingStands(stands); err != nil {
		return nil, err
	}
	return stands, nil
}

// Close closes all open region files.
func (sm *SaveManager) Close() error {
	sm.mu.Lock()
	if sm.closed {
		sm.mu.Unlock()
		return nil
	}
	sm.closed = true
	regions := sm.regions
	lockRef := sm.lockRef
	sm.lockRef = nil
	sm.regions = make(map[string]*Region)
	sm.mu.Unlock()

	var firstErr error
	for _, reg := range regions {
		if err := reg.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if err := releaseWorldLock(lockRef); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr
}
