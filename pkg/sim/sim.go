package sim

import (
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
	"github.com/HUA503/minecraft-go/pkg/world/gen"
)

// PlayerEntity represents an active player within the simulation.
type PlayerEntity struct {
	ID                       int32
	Username                 string
	UUID                     [16]byte
	Position                 Vec3
	SpawnPos                 Vec3
	Velocity                 Vec3
	Yaw                      float32
	Pitch                    float32
	OnGround                 bool
	Sneaking                 bool
	TurtleEggFallTrampleTick int64
	SlidingOnHoney           bool    // transient edge detector for honey-slide advancement events
	Health                   float32 // 0.0 to 20.0
	Hunger                   int     // 0 to 20
	Saturation               float32 // 0.0 to 20.0 (canonical vanilla saturation)
	Absorption               float32
	FreezingTicks            int
	FreezingDamageTicks      int
	ActiveEffects            [world.MaxActiveStatusEffects]world.PlayerStatusEffect
	EffectCount              int
	Exhaustion               float32 // 0.0 to 4.0
	RegenTimer               int     // Tick counter for natural regeneration
	StarveTimer              int     // Tick counter for starvation damage
	Level                    int     // Experience level (e.g. 0, 1, 30)
	ExpProgress              float32 // Progress to next level: 0.0 to 1.0
	ExpTotal                 int     // Total experience points collected in current level
	ExperienceTotal          int     // Cumulative experience points, persisted as vanilla XpTotal.
	FallDistance             float32
	HurtTimer                int // Damage immunity cooldown (10 ticks / 0.5s in Minecraft Java Edition)
	Air                      int // Underwater breath in ticks (vanilla player NBT Air, normally 0..300).
	IsAlive                  bool
	ShieldBlocking           bool
	ClientDriven             bool
	GameMode                 int // 0: Survival, 1: Creative, 2: Adventure, 3: Spectator
	Inventory                *inventory.PlayerInventory
	ArmorDefense             int
	ArmorToughness           float32
}

// FurnaceKey distinguishes the same block coordinates across dimensions.
type FurnaceKey struct {
	Dimension int
	Position  world.BlockPos
}

// HopperKey distinguishes hopper inventories at matching coordinates across dimensions.
type HopperKey struct {
	Dimension int
	Position  world.BlockPos
}

// CrafterKey distinguishes crafting inventories across dimensions.
type CrafterKey struct {
	Dimension int
	Position  world.BlockPos
}

// VaultKey identifies a ticking vault across dimensions.
type VaultKey struct {
	Dimension int
	Position  world.BlockPos
}

// ChestKey distinguishes chest inventories at matching coordinates across dimensions.
type ChestKey struct {
	Dimension int
	Position  world.BlockPos
}

// ItemFrameKey distinguishes different frame faces at the same position and
// keeps identically placed frames in separate dimensions independent.
type ItemFrameKey struct {
	Dimension int
	Position  world.BlockPos
	Facing    uint8
}

type chunkRuntimeKey struct {
	Dimension int
	Position  world.ChunkPos
}

type bigDripleafRuntimeKey struct {
	Dimension int
	Position  world.BlockPos
}

// AddExp adds canonical Minecraft experience points and levels up accordingly.
func (p *PlayerEntity) AddExp(amount int) {
	if amount <= 0 {
		return
	}
	maxTotal := int((int64(1) << 31) - 1)
	if p.ExperienceTotal >= maxTotal {
		return
	}
	if amount > maxTotal-p.ExperienceTotal {
		amount = maxTotal - p.ExperienceTotal
	}
	p.ExperienceTotal += amount
	p.ExpTotal += amount
	for {
		cap := p.ExpBarCap()
		if p.ExpTotal < cap {
			p.ExpProgress = float32(p.ExpTotal) / float32(cap)
			break
		}
		p.ExpTotal -= cap
		p.Level++
	}
}

// ExpBarCap returns the points required to advance from the current level to the next.
func (p *PlayerEntity) ExpBarCap() int {
	if p.Level >= 30 {
		return 112 + (p.Level-30)*9
	}
	if p.Level >= 15 {
		return 37 + (p.Level-15)*5
	}
	return 7 + p.Level*2
}

// EndCrystal represents an active healing crystal atop an obsidian tower.
type EndCrystal struct {
	ID         int32
	Position   Vec3
	IsAlive    bool
	BeamTarget Vec3
}

// EnderDragon represents the authoritative End dimension boss entity.
type EnderDragon struct {
	Position         Vec3
	Velocity         Vec3
	Yaw              float32
	Pitch            float32
	Health           float32 // 0.0 to 200.0 (100 hearts)
	MaxHealth        float32 // 200.0
	IsAlive          bool
	IsDying          bool
	DeathTicks       int
	Phase            int // 0: circling, 1: dive attack, 2: perched at exit portal
	TargetPos        Vec3
	HealingCrystalID int32
	WingAngle        float32
	DiveCooldown     int
}

// ItemDrop represents a 3D physical item entity in the world dropped from mined blocks or mobs.
type ItemDrop struct {
	ID                 int32
	Dimension          int
	ItemID             int32
	Count              int
	Damage             int
	Components         *nbt.CompoundTag
	BundleContents     [inventory.BundleCapacity]inventory.BundleContentStack
	BundleContentCount uint8
	Position           Vec3
	Velocity           Vec3
	Age                float64
	PickupDelay        float64
	RemoteReplica      bool // client-only: locally simulated, but pickup is server authoritative
}

// WorldEvent represents a simulation event to broadcast to connected clients.
type WorldEvent struct {
	Type     string // "block_update", "bell_ring", "player_move", "player_join", "player_leave", "player_death", "player_respawn", "item_pickup", "dimension_change", "shield_blocked_arrow", "player_totem_used"
	PlayerID int32
	BlockPos world.BlockPos
	BlockID  int32
	Position Vec3
	Yaw      float32
	Pitch    float32
	Health   float32
	MobType  MobType
	Killed   bool
	ShotID   int32
}

// Engine manages the authoritative 20 TPS game simulation.
type Engine struct {
	mu                      sync.RWMutex
	tickFailed              atomic.Bool
	saveMu                  sync.Mutex
	mobMu                   sync.Mutex
	World                   map[world.ChunkPos]*world.Chunk
	DimensionWorlds         map[int]map[world.ChunkPos]*world.Chunk
	CurrentDimension        int // 0: Overworld, 1: Nether, 2: End
	Players                 map[int32]*PlayerEntity
	clientPlayers           map[int32]PlayerEntity
	nextPlayerID            int32
	Mobs                    map[int32]*MobEntity
	nextMobID               int32
	ItemDrops               map[int32]*ItemDrop
	nextItemDropID          int32
	TridentProjectiles      map[int32]*TridentProjectile
	nextTridentID           int32
	ArrowProjectiles        map[int32]*ArrowProjectile
	nextArrowID             int32
	WindChargeProjectiles   map[int32]*WindChargeProjectile
	nextWindChargeID        int32
	IceBallProjectiles      map[int32]*IceBallProjectile
	nextIceBallID           int32
	SplashPotionProjectiles map[int32]*SplashPotionProjectile
	nextSplashPotionID      int32
	LingeringPotionClouds   map[int32]*LingeringPotionCloud
	nextLingeringCloudID    int32
	EnderDragon             *EnderDragon
	EndCrystals             map[int32]*EndCrystal
	nextCrystalID           int32
	TickCount               int64
	WorldTime               int64
	randomTickState         uint64
	Events                  chan WorldEvent
	stopChan                chan struct{}
	loopMu                  sync.Mutex
	tickDone                chan struct{}
	tickLoopStarted         bool
	stopped                 bool
	stopOnce                sync.Once
	Storage                 *world.SaveManager
	DimensionStorage        [3]*world.SaveManager
	furnaces                map[FurnaceKey]*inventory.FurnaceBlockEntity
	brewingStands           map[FurnaceKey]*inventory.BrewingStandBlockEntity
	campfires               map[FurnaceKey]*inventory.CampfireBlockEntity
	hoppers                 map[HopperKey]*inventory.HopperBlockEntity
	crafters                map[CrafterKey]*inventory.CrafterBlockEntity
	vaultStateTicks         map[VaultKey]struct{}
	chests                  map[ChestKey]*inventory.ChestBlockEntity
	chestViewers            map[ChestKey]map[int32]struct{}
	itemFrames              map[ItemFrameKey]ItemFrameEntity
	unloadingChunks         map[chunkRuntimeKey]struct{}
	buttonReleaseAt         map[world.BlockPos]int64
	redstoneWires           [3]map[world.BlockPos]struct{}
	redstoneRepeaters       [3]map[world.BlockPos]struct{}
	redstoneRepeaterTicks   map[redstoneRepeaterKey]redstoneRepeaterPending
	redstoneTargets         [3]map[world.BlockPos]struct{}
	redstoneTargetTicks     map[redstoneRepeaterKey]int64
	redstoneComparators     [3]map[world.BlockPos]struct{}
	pistonBlocks            [3]map[world.BlockPos]struct{}
	observerActivationAt    [3]map[world.BlockPos]int64
	observerPoweredUntil    [3]map[world.BlockPos]int64
	daylightDetectors       [3]map[world.BlockPos]struct{}
	conduitBlocks           [3]map[world.BlockPos]struct{}
	comparatorTicks         map[redstoneRepeaterKey]int64
	bigDripleafTiltAt       map[bigDripleafRuntimeKey]int64
	brittleIceCrackAt       map[brittleIceRuntimeKey]int64
	concretePowderTicks     [3]map[world.BlockPos]struct{}
	fluidTicks              [3]map[world.BlockPos]int64
	pressurePlatePowered    map[world.BlockPos]struct{}
	composterReadyAt        map[composterRuntimeKey]int64
	maps                    map[int32]world.MapData
	mapIDMu                 sync.Mutex
	nextMapID               int32
	IsPaused                bool
	Difficulty              int // 0: Peaceful, 1: Easy, 2: Normal, 3: Hard
	MobGriefing             bool
}

var ErrSimulationTickPanicked = errors.New("simulation tick panicked; refusing to save the in-memory world")

// SimulationTickFailed reports that a tick panicked. The world may have been
// only partially advanced, so persistence must preserve the last saved state.
func (e *Engine) SimulationTickFailed() bool {
	return e != nil && e.tickFailed.Load()
}

// WithHealthySimulation runs a small persistence commit while holding the
// simulation tick lock. A tick cannot fail between the health check and the
// commit, so callers can safely write metadata corresponding to saved chunks.
// The callback must not call back into Engine methods that acquire mobMu.
func (e *Engine) WithHealthySimulation(commit func() error) error {
	if e == nil || commit == nil {
		return errors.New("missing simulation or persistence commit")
	}
	e.mobMu.Lock()
	defer e.mobMu.Unlock()
	if e.tickFailed.Load() {
		return ErrSimulationTickPanicked
	}
	return commit()
}

func NewEngine() *Engine {
	eng := &Engine{
		World:                   make(map[world.ChunkPos]*world.Chunk),
		DimensionWorlds:         make(map[int]map[world.ChunkPos]*world.Chunk),
		CurrentDimension:        0,
		Players:                 make(map[int32]*PlayerEntity),
		clientPlayers:           make(map[int32]PlayerEntity),
		nextPlayerID:            1,
		Mobs:                    make(map[int32]*MobEntity),
		nextMobID:               100,
		ItemDrops:               make(map[int32]*ItemDrop),
		nextItemDropID:          1,
		TridentProjectiles:      make(map[int32]*TridentProjectile),
		ArrowProjectiles:        make(map[int32]*ArrowProjectile),
		WindChargeProjectiles:   make(map[int32]*WindChargeProjectile),
		SplashPotionProjectiles: make(map[int32]*SplashPotionProjectile),
		LingeringPotionClouds:   make(map[int32]*LingeringPotionCloud),
		nextTridentID:           1,
		nextArrowID:             1,
		EndCrystals:             make(map[int32]*EndCrystal),
		nextCrystalID:           1,
		WorldTime:               6000, // Canonical Minecraft noon daylight
		randomTickState:         uint64(time.Now().UnixNano()) | 1,
		Difficulty:              2, // Default: Normal difficulty
		MobGriefing:             true,
		Events:                  make(chan WorldEvent, 1024),
		stopChan:                make(chan struct{}),
		tickDone:                make(chan struct{}),
		furnaces:                make(map[FurnaceKey]*inventory.FurnaceBlockEntity),
		brewingStands:           make(map[FurnaceKey]*inventory.BrewingStandBlockEntity),
		campfires:               make(map[FurnaceKey]*inventory.CampfireBlockEntity),
		hoppers:                 make(map[HopperKey]*inventory.HopperBlockEntity),
		crafters:                make(map[CrafterKey]*inventory.CrafterBlockEntity),
		vaultStateTicks:         make(map[VaultKey]struct{}),
		chests:                  make(map[ChestKey]*inventory.ChestBlockEntity),
		chestViewers:            make(map[ChestKey]map[int32]struct{}),
		itemFrames:              make(map[ItemFrameKey]ItemFrameEntity),
		unloadingChunks:         make(map[chunkRuntimeKey]struct{}),
		buttonReleaseAt:         make(map[world.BlockPos]int64),
		redstoneRepeaterTicks:   make(map[redstoneRepeaterKey]redstoneRepeaterPending),
		redstoneTargetTicks:     make(map[redstoneRepeaterKey]int64),
		comparatorTicks:         make(map[redstoneRepeaterKey]int64),
		bigDripleafTiltAt:       make(map[bigDripleafRuntimeKey]int64),
		brittleIceCrackAt:       make(map[brittleIceRuntimeKey]int64),
		pressurePlatePowered:    make(map[world.BlockPos]struct{}),
		composterReadyAt:        make(map[composterRuntimeKey]int64),
		maps:                    make(map[int32]world.MapData),
	}
	eng.DimensionWorlds[0] = eng.World
	eng.DimensionWorlds[1] = make(map[world.ChunkPos]*world.Chunk)
	eng.DimensionWorlds[2] = make(map[world.ChunkPos]*world.Chunk)
	for dimension := range eng.redstoneWires {
		eng.redstoneWires[dimension] = make(map[world.BlockPos]struct{})
		eng.redstoneRepeaters[dimension] = make(map[world.BlockPos]struct{})
		eng.redstoneTargets[dimension] = make(map[world.BlockPos]struct{})
		eng.redstoneComparators[dimension] = make(map[world.BlockPos]struct{})
		eng.pistonBlocks[dimension] = make(map[world.BlockPos]struct{})
		eng.observerActivationAt[dimension] = make(map[world.BlockPos]int64)
		eng.observerPoweredUntil[dimension] = make(map[world.BlockPos]int64)
		eng.daylightDetectors[dimension] = make(map[world.BlockPos]struct{})
		eng.conduitBlocks[dimension] = make(map[world.BlockPos]struct{})
	}
	for dim := range eng.concretePowderTicks {
		eng.concretePowderTicks[dim] = make(map[world.BlockPos]struct{})
		eng.fluidTicks[dim] = make(map[world.BlockPos]int64)
	}
	return eng
}

// validPlayerKinematics rejects non-finite or unbounded transforms before they
// reach collision and chunk-coordinate conversions. The wider Y range allows
// falling and recovery above/below the playable world without permitting
// float-to-int overflow.
func validPlayerKinematics(position Vec3, yaw, pitch float32) bool {
	return !math.IsNaN(position.X) && !math.IsInf(position.X, 0) && math.Abs(position.X) <= world.WorldBorderLimit &&
		!math.IsNaN(position.Y) && !math.IsInf(position.Y, 0) && position.Y >= world.MinEntityY && position.Y <= world.MaxEntityY &&
		!math.IsNaN(position.Z) && !math.IsInf(position.Z, 0) && math.Abs(position.Z) <= world.WorldBorderLimit &&
		!math.IsNaN(float64(yaw)) && !math.IsInf(float64(yaw), 0) &&
		!math.IsNaN(float64(pitch)) && !math.IsInf(float64(pitch), 0) && pitch >= -90 && pitch <= 90
}

func finiteMovementDelta(delta Vec3) bool {
	const maxPerTickMovement = 128.0
	return !math.IsNaN(delta.X) && !math.IsInf(delta.X, 0) && math.Abs(delta.X) <= maxPerTickMovement &&
		!math.IsNaN(delta.Y) && !math.IsInf(delta.Y, 0) && math.Abs(delta.Y) <= maxPerTickMovement &&
		!math.IsNaN(delta.Z) && !math.IsInf(delta.Z, 0) && math.Abs(delta.Z) <= maxPerTickMovement
}

// GetWorldTime returns the authoritative 24000-tick Minecraft world time.
func (e *Engine) GetWorldTime() int64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.WorldTime
}

// GetWorldClock returns the total tick count and the current day time atomically.
func (e *Engine) GetWorldClock() (ticks, dayTime int64) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.TickCount, e.WorldTime
}

// SetWorldTime sets the authoritative 24000-tick Minecraft world time.
func (e *Engine) SetWorldTime(t int64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.WorldTime = t % 24000
	if e.WorldTime < 0 {
		e.WorldTime += 24000
	}
	e.tickDaylightDetectorsLocked()
}

// SetWorldClock restores the total tick count and current day time from saved world metadata.
func (e *Engine) SetWorldClock(ticks, dayTime int64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if ticks < 0 {
		ticks = 0
	}
	e.TickCount = ticks
	e.WorldTime = dayTime % 24000
	if e.WorldTime < 0 {
		e.WorldTime += 24000
	}
	e.tickDaylightDetectorsLocked()
}

func validItemDropInput(itemID int32, count int, pos, vel Vec3, delay float64) bool {
	_, itemExists := inventory.ItemRegistryName(itemID)
	return itemExists && count > 0 && count <= inventory.GetMaxStackSize(itemID) &&
		validPlayerKinematics(pos, 0, 0) && finiteMovementDelta(vel) && vel.Length() <= 128 &&
		!math.IsNaN(delay) && !math.IsInf(delay, 0) && delay >= 0
}

func validItemDropState(drop *ItemDrop) bool {
	if drop == nil || drop.Dimension < 0 || drop.Dimension >= 3 || drop.ItemID <= 0 || drop.Count <= 0 || drop.Count > inventory.GetMaxStackSize(drop.ItemID) {
		return false
	}
	if _, ok := inventory.ItemRegistryName(drop.ItemID); !ok {
		return false
	}
	if inventory.IsBundleItem(drop.ItemID) {
		if drop.Count != 1 || !inventory.ValidateBundleContents(drop.ItemID, drop.Count, drop.BundleContents, drop.BundleContentCount) {
			return false
		}
	} else if drop.BundleContentCount != 0 || drop.BundleContents != ([inventory.BundleCapacity]inventory.BundleContentStack{}) {
		return false
	}
	return drop.Damage >= 0 && validPlayerKinematics(drop.Position, 0, 0) && finiteMovementDelta(drop.Velocity) &&
		drop.Velocity.Length() <= 128 && !math.IsNaN(drop.Age) && !math.IsInf(drop.Age, 0) && drop.Age >= 0 &&
		!math.IsNaN(drop.PickupDelay) && !math.IsInf(drop.PickupDelay, 0)
}

func (e *Engine) spawnItemDropLocked(itemID int32, count int, pos Vec3, vel Vec3, delay float64) *ItemDrop {
	if !validItemDropInput(itemID, count, pos, vel, delay) {
		return nil
	}
	id := e.nextItemDropID
	e.nextItemDropID++
	drop := &ItemDrop{
		ID: id, Dimension: e.CurrentDimension, ItemID: itemID, Count: count,
		Position: pos, Velocity: vel, Age: 0, PickupDelay: delay,
	}
	e.ItemDrops[id] = drop
	e.markItemDropChunkDirtyLocked(drop.Dimension, drop.Position)
	return drop
}

// giveItemOrDropLocked inserts a mined item into the player's inventory and
// spawns any overflow at the block position. The caller must hold e.mu.
func (e *Engine) giveItemOrDropLocked(playerID int32, itemID int32, count int, pos world.BlockPos) {
	if itemID == inventory.ItemAir || count <= 0 {
		return
	}
	remaining := count
	if player, ok := e.Players[playerID]; ok && player.Inventory != nil {
		remaining = player.Inventory.AddItem(itemID, count)
	}
	if remaining > 0 {
		e.spawnItemDropLocked(itemID, remaining,
			Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 0.5, Z: float64(pos.Z) + 0.5},
			Vec3{Y: 0.1}, 0.2)
	}
}

func (e *Engine) giveItemStackOrDropLocked(playerID int32, stack inventory.ItemStack, pos world.BlockPos) {
	if stack.IsEmpty() {
		return
	}
	remaining := stack.Count
	if player, ok := e.Players[playerID]; ok && player.Inventory != nil {
		remaining = player.Inventory.AddItemStack(stack)
	}
	if remaining > 0 {
		stack.Count = remaining
		e.spawnItemDropStackLocked(stack, Vec3{X: float64(pos.X) + .5, Y: float64(pos.Y) + .5, Z: float64(pos.Z) + .5}, Vec3{Y: .1}, .2)
	}
}

func (e *Engine) SpawnItemDrop(itemID int32, count int, pos Vec3, vel Vec3) *ItemDrop {
	return e.SpawnItemDropWithDelay(itemID, count, pos, vel, 0.3)
}

func (e *Engine) SpawnItemDropWithDelay(itemID int32, count int, pos Vec3, vel Vec3, delay float64) *ItemDrop {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.spawnItemDropLocked(itemID, count, pos, vel, delay)
}

func (e *Engine) spawnItemDropStackLocked(stack inventory.ItemStack, pos, vel Vec3, delay float64) *ItemDrop {
	if stack.Damage < 0 || (inventory.IsBundleItem(stack.ItemID) && !inventory.ValidateBundleContents(stack.ItemID, stack.Count, stack.BundleContents, stack.BundleContentCount)) ||
		(!inventory.IsBundleItem(stack.ItemID) && (stack.BundleContentCount != 0 || stack.BundleContents != ([inventory.BundleCapacity]inventory.BundleContentStack{}))) {
		return nil
	}
	drop := e.spawnItemDropLocked(stack.ItemID, stack.Count, pos, vel, delay)
	if drop != nil {
		drop.Damage = stack.Damage
		drop.Components = cloneNBTCompound(stack.Components)
		drop.BundleContents = stack.BundleContents
		drop.BundleContentCount = stack.BundleContentCount
	}
	return drop
}

// SpawnItemDropStack keeps item durability when a thrown tool becomes pickupable.
func (e *Engine) SpawnItemDropStack(stack inventory.ItemStack, pos, vel Vec3, delay float64) *ItemDrop {
	if stack.IsEmpty() {
		return nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.spawnItemDropStackLocked(stack, pos, vel, delay)
}

// DropSelectedItem atomically removes one item or the whole selected stack
// from the authoritative player inventory and creates the matching entity.
func (e *Engine) DropSelectedItem(playerID int32, fullStack bool, pos, vel Vec3, delay float64) (ItemDrop, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	p := e.Players[playerID]
	if p == nil || p.Inventory == nil || p.Inventory.SelectedHotbar < 0 || p.Inventory.SelectedHotbar >= len(p.Inventory.Slots) {
		return ItemDrop{}, false
	}
	slot := &p.Inventory.Slots[p.Inventory.SelectedHotbar]
	if slot.IsEmpty() {
		return ItemDrop{}, false
	}
	count := 1
	if fullStack {
		count = slot.Count
	}
	stack := *slot
	stack.Count = count
	drop := e.spawnItemDropStackLocked(stack, pos, vel, delay)
	if drop == nil {
		return ItemDrop{}, false
	}
	slot.Count -= count
	if slot.Count == 0 {
		*slot = inventory.ItemStack{}
	}
	snapshot := *drop
	snapshot.Components = cloneNBTCompound(drop.Components)
	return snapshot, true
}

// ApplyItemDropSnapshot inserts/replaces an authoritative drop or removes it.
func (e *Engine) ApplyItemDropSnapshot(drop ItemDrop) bool {
	if drop.ID <= 0 || !validItemDropState(&drop) {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	copyDrop := drop
	copyDrop.Components = cloneNBTCompound(drop.Components)
	if current := e.ItemDrops[drop.ID]; current != nil && current.RemoteReplica {
		copyDrop.RemoteReplica = true
	}
	e.ItemDrops[drop.ID] = &copyDrop
	if drop.ID >= e.nextItemDropID {
		e.nextItemDropID = drop.ID + 1
	}
	return true
}

// ApplyRemoteItemDropSnapshot allocates a local entity ID so remote IDs cannot
// overwrite locally predicted entities in a client replica.
func (e *Engine) ApplyRemoteItemDropSnapshot(drop ItemDrop) (int32, bool) {
	if !validItemDropState(&drop) || drop.ID <= 0 {
		return 0, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	localID := e.nextItemDropID
	e.nextItemDropID++
	drop.ID = localID
	drop.RemoteReplica = true
	drop.Components = cloneNBTCompound(drop.Components)
	e.ItemDrops[localID] = &drop
	return localID, true
}

func (e *Engine) RemoveItemDrop(id int32) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.ItemDrops, id)
}

func (e *Engine) GetItemDrops() []ItemDrop {
	e.mu.RLock()
	defer e.mu.RUnlock()
	drops := make([]ItemDrop, 0, len(e.ItemDrops))
	for _, d := range e.ItemDrops {
		if d != nil && d.Dimension == e.CurrentDimension {
			drops = append(drops, *d)
		}
	}
	return drops
}

// GetPlayerList returns value snapshots of active players.
func (e *Engine) GetPlayerList() []PlayerEntity {
	e.mu.RLock()
	defer e.mu.RUnlock()
	res := make([]PlayerEntity, 0, len(e.Players))
	for id, p := range e.Players {
		if p == nil {
			continue
		}
		if p.ClientDriven {
			if snapshot, ok := e.clientPlayers[id]; ok {
				res = append(res, snapshot)
				continue
			}
		}
		res = append(res, *p)
	}
	return res
}

// SetPlayerClientDriven enables client-owned movement and creates an AI-facing state snapshot.
func (e *Engine) SetPlayerClientDriven(id int32, enabled bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if p := e.Players[id]; p != nil {
		p.ClientDriven = enabled
		if enabled {
			if e.clientPlayers == nil {
				e.clientPlayers = make(map[int32]PlayerEntity)
			}
			snapshot := *p
			e.clientPlayers[id] = snapshot
		} else {
			delete(e.clientPlayers, id)
		}
	}
}

// UpdateClientPlayerSnapshot publishes client-owned movement state for mob AI.
func (e *Engine) UpdateClientPlayerSnapshot(id int32, pos Vec3, gameMode int) {
	if !validPlayerKinematics(pos, 0, 0) || gameMode < 0 || gameMode > 3 {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if snapshot, ok := e.clientPlayers[id]; ok {
		snapshot.Position = pos
		snapshot.GameMode = gameMode
		if player := e.Players[id]; player != nil {
			snapshot.Sneaking = player.Sneaking
			snapshot.ActiveEffects = player.ActiveEffects
			snapshot.EffectCount = player.EffectCount
			snapshot.Air = player.Air
			snapshot.Health = player.Health
			snapshot.IsAlive = player.IsAlive
			if player.Inventory != nil {
				inventoryCopy := *player.Inventory
				snapshot.Inventory = &inventoryCopy
			}
		}
		e.clientPlayers[id] = snapshot
	}
}

// SetPlayerShieldBlocking updates whether a player is actively using a shield.
// Blocking is cleared if the shield is no longer in either usable hand.
func (e *Engine) SetPlayerShieldBlocking(id int32, blocking bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[id]
	if player == nil {
		return
	}
	player.ShieldBlocking = blocking && playerHasShield(player)
	if snapshot, ok := e.clientPlayers[id]; ok {
		snapshot.ShieldBlocking = player.ShieldBlocking
		e.clientPlayers[id] = snapshot
	}
}

func playerHasShield(player *PlayerEntity) bool {
	return playerShieldStack(player) != nil
}

func playerShieldStack(player *PlayerEntity) *inventory.ItemStack {
	if player == nil || player.Inventory == nil {
		return nil
	}
	if stack := &player.Inventory.Offhand; stack.ItemID == inventory.ItemShield && stack.Count > 0 {
		return stack
	}
	selected := player.Inventory.SelectedHotbar
	if selected >= 0 && selected < 9 {
		if stack := &player.Inventory.Slots[selected]; stack.ItemID == inventory.ItemShield && stack.Count > 0 {
			return stack
		}
	}
	return nil
}

func (e *Engine) SpawnMob(mobType MobType, pos Vec3) *MobEntity {
	if !validMobType(mobType) || !validPlayerKinematics(pos, 0, 0) {
		return nil
	}
	e.mobMu.Lock()
	defer e.mobMu.Unlock()
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.spawnMobLocked(mobType, pos)
}

func validMobType(mobType MobType) bool {
	return mobType >= MobZombie && mobType <= MobSulfurCube
}

func validMobState(mob *MobEntity) bool {
	return mob != nil && mob.IsAlive && mob.Dimension >= 0 && mob.Dimension < 3 && validMobType(mob.Type) && mob.GlowingTicks >= 0 && mob.GlowingTicks <= 9600 && mob.EffectCount >= 0 && mob.EffectCount <= len(mob.ActiveEffects) &&
		validMobEffects(mob) &&
		mob.FreezingEffectTicks >= 0 && mob.FreezingEffectTicks <= 9600 && mob.FreezingTicks >= 0 && mob.FreezingTicks <= 140 && mob.FreezingDamageTicks >= 0 && mob.FreezingDamageTicks < 40 &&
		((mob.Type == MobFrostbite && mob.IceBallAmmo >= 0 && mob.IceBallAmmo <= 3 && mob.UnderwaterTicks >= 0 && mob.UnderwaterTicks <= 1200 && mob.WaterConversionTicks >= 0 && mob.WaterConversionTicks < 300 && (mob.WaterConversionStarted || mob.WaterConversionTicks == 0)) ||
			(mob.Type != MobFrostbite && mob.IceBallAmmo == 0 && mob.UnderwaterTicks == 0 && mob.WaterConversionTicks == 0 && !mob.WaterConversionStarted)) &&
		(mob.Type != MobRabbit || mob.RabbitVariant < rabbitVariantCount) &&
		((mob.Type == MobSlime && mob.SlimeSize >= 1 && mob.SlimeSize <= 4) || (mob.Type != MobSlime && mob.SlimeSize == 0)) &&
		((mob.Type == MobSulfurCube && mob.SulfurCubeSize >= 1 && mob.SulfurCubeSize <= 2) || (mob.Type != MobSulfurCube && mob.SulfurCubeSize == 0)) &&
		((mob.Type == MobBee && mob.BeeNectarTicks >= 0 && mob.BeeNectarTicks <= 1200 &&
			mob.BeeStingDeathTicks >= 0 && mob.BeeStingDeathTicks <= 1200 &&
			(mob.BeeHasNectar || mob.BeeNectarTicks == 0) && mob.BeeGoalKind <= 2 &&
			(mob.BeeGoalKind != 1 || !mob.BeeHasNectar) &&
			(mob.BeeGoalKind != 2 || mob.BeeHasNectar && mob.BeeNectarTicks == 0) &&
			((mob.BeeGoalKind == 0 && mob.BeeGoalX == 0 && mob.BeeGoalY == 0 && mob.BeeGoalZ == 0) ||
				(mob.BeeGoalKind != 0 && world.ValidBlockCoordinates(mob.BeeGoalX, mob.BeeGoalY, mob.BeeGoalZ)))) ||
			(mob.Type != MobBee && !mob.BeeHasNectar && !mob.BeeAngry && mob.BeeNectarTicks == 0 && mob.BeeStingDeathTicks == 0 && mob.BeeGoalKind == 0 && mob.BeeGoalX == 0 && mob.BeeGoalY == 0 && mob.BeeGoalZ == 0)) &&
		((mob.Type == MobChicken && mob.EggLayTicks >= 0 && mob.EggLayTicks <= 12000) || (mob.Type != MobChicken && mob.EggLayTicks == 0)) &&
		(mob.Type == MobSheep || !mob.Sheared) &&
		mob.AgeTicks <= 0 && mob.AgeTicks >= -24000 && (!mob.AgeLocked || (mob.IsBaby && mobCanAge(mob.Type))) &&
		mob.LoveTicks >= 0 && mob.LoveTicks <= 600 && mob.BreedingCooldown >= 0 && mob.BreedingCooldown <= 6000 &&
		mob.LovePlayerID >= 0 && (mob.LoveTicks > 0 || mob.LovePlayerID == 0) &&
		validPlayerKinematics(mob.Position, mob.Yaw, mob.Pitch) && finiteMovementDelta(mob.Velocity) &&
		!math.IsNaN(float64(mob.Health)) && !math.IsInf(float64(mob.Health), 0) &&
		!math.IsNaN(float64(mob.MaxHealth)) && !math.IsInf(float64(mob.MaxHealth), 0) &&
		mob.MaxHealth > 0 && mob.Health > 0 && mob.Health <= mob.MaxHealth
}

// mobDeathDropsLocked uses the world RNG for entities whose loot is random.
// The caller must hold Engine.mu.
func (e *Engine) mobDeathDropsLocked(mob *MobEntity) []inventory.ItemStack {
	if mob != nil && (mob.Type == MobRabbit || mob.Type == MobMooshroom || mob.Type == MobSlime) {
		return mob.DeathDropsWithSeed(e.nextRandomTickValueLocked())
	}
	if mob == nil {
		return nil
	}
	return mob.DeathDrops()
}

func (e *Engine) mobDeathDrops(mob *MobEntity) []inventory.ItemStack {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.resolveMobDeathLocked(mob)
}

// applyMobDeathWorldEffects applies death-triggered effects for deaths that
// intentionally do not produce ordinary loot, such as a creeper's own fuse.
func (e *Engine) applyMobDeathWorldEffects(mob *MobEntity) {
	e.mu.Lock()
	defer e.mu.Unlock()
	// Some deaths intentionally skip ordinary drops, but still run every
	// death-triggered status effect and world effect.
	e.resolveMobDeathLocked(mob)
}

// resolveMobDeathLocked collects ordinary drops and applies death-triggered
// world effects. The caller holds Engine.mu.
func (e *Engine) resolveMobDeathLocked(mob *MobEntity) []inventory.ItemStack {
	drops := e.mobDeathDropsLocked(mob)
	e.sculkCatalystBloomLocked(mob)
	if mob != nil && mobEffectIndex(mob, inventory.EffectOozing) >= 0 {
		e.spawnOozingSlimesLocked(mob.Dimension, mob.Position)
	}
	if mob != nil && mobEffectIndex(mob, inventory.EffectWeaving) >= 0 {
		e.spawnWeavingCobwebsLocked(mob.Position)
	}
	if mob != nil && mobEffectIndex(mob, inventory.EffectWindCharged) >= 0 && mob.Dimension == e.CurrentDimension {
		e.applyWindBurstLockedWithEvents(mob.Position, false)
	}
	if mob != nil && mob.Type == MobSlime && mobSlimeSize(mob) > 1 {
		seed := e.nextRandomTickValueLocked()
		childSize := mobSlimeSize(mob) / 2
		childCount := 2 + int(seed%3)
		for i := 0; i < childCount; i++ {
			offsetX := (float64(i%2)*2 - 0.5) * 0.25
			offsetZ := (float64(i/2)*2 - 0.5) * 0.25
			child := e.spawnMobLocked(MobSlime, mob.Position.Add(Vec3{X: offsetX, Y: 0.1, Z: offsetZ}))
			if child == nil {
				continue
			}
			child.SlimeSize = childSize
			child.MaxHealth = float32(childSize * childSize)
			child.Health = child.MaxHealth
			e.markMobChunkDirtyLocked(child.Dimension, child.Position)
		}
	}
	if mob != nil && mob.Type == MobSulfurCube && mobSulfurCubeSize(mob) > 1 {
		for _, offset := range []Vec3{{X: -.18, Z: -.18}, {X: .18, Z: .18}} {
			child := e.spawnMobLocked(MobSulfurCube, mob.Position.Add(Vec3{X: offset.X, Y: .1, Z: offset.Z}))
			if child == nil {
				continue
			}
			child.SulfurCubeSize = 1
			child.MaxHealth = 4
			child.Health = child.MaxHealth
			e.markMobChunkDirtyLocked(child.Dimension, child.Position)
		}
	}
	return drops
}

func (e *Engine) spawnOozingSlimesLocked(dimension int, position Vec3) {
	nearbySlimes := 0
	for _, mob := range e.Mobs {
		if mob != nil && mob.IsAlive && mob.Type == MobSlime && mob.Dimension == dimension &&
			math.Abs(mob.Position.X-position.X) <= 2.5 && math.Abs(mob.Position.Y-position.Y) <= 2.5 && math.Abs(mob.Position.Z-position.Z) <= 2.5 {
			nearbySlimes++
		}
	}
	if nearbySlimes >= 24 {
		return
	}
	for _, offset := range []Vec3{{X: -.2, Z: -.2}, {X: .2, Z: .2}} {
		if nearbySlimes >= 24 {
			break
		}
		slime := e.spawnMobLocked(MobSlime, position.Add(Vec3{X: offset.X, Y: .1, Z: offset.Z}))
		if slime == nil {
			continue
		}
		slime.SlimeSize = 2
		slime.MaxHealth = 4
		slime.Health = 4
		e.markMobChunkDirtyLocked(slime.Dimension, slime.Position)
		nearbySlimes++
	}
}

func (e *Engine) spawnWeavingCobwebsLocked(position Vec3) {
	center := world.BlockPos{X: int32(math.Floor(position.X)), Y: int32(math.Floor(position.Y)), Z: int32(math.Floor(position.Z))}
	positions := make([]world.BlockPos, 0, 27)
	for dy := int32(-1); dy <= 1; dy++ {
		for dz := int32(-1); dz <= 1; dz++ {
			for dx := int32(-1); dx <= 1; dx++ {
				positions = append(positions, world.BlockPos{X: center.X + dx, Y: center.Y + dy, Z: center.Z + dz})
			}
		}
	}
	for index := len(positions) - 1; index > 0; index-- {
		other := int(e.nextRandomTickValueLocked() % uint64(index+1))
		positions[index], positions[other] = positions[other], positions[index]
	}
	want := 2 + int(e.nextRandomTickValueLocked()%2)
	placed := 0
	for _, pos := range positions {
		if pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY || e.getBlockLocked(pos.X, pos.Y, pos.Z) != inventory.ItemAir || !IsSolidBlock(e.getBlockLocked(pos.X, pos.Y-1, pos.Z)) {
			continue
		}
		chunk, loaded := e.World[pos.ToChunkPos()]
		if !loaded || chunk == nil {
			continue
		}
		e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.ItemCobweb)
		placed++
		if placed == want {
			return
		}
	}
}

func validDamageAmount(damage float32) bool {
	return damage > 0 && !math.IsNaN(float64(damage)) && !math.IsInf(float64(damage), 0)
}

func finiteVec3(value Vec3) bool {
	return !math.IsNaN(value.X) && !math.IsInf(value.X, 0) &&
		!math.IsNaN(value.Y) && !math.IsInf(value.Y, 0) &&
		!math.IsNaN(value.Z) && !math.IsInf(value.Z, 0)
}

func (e *Engine) DamageMob(mobID int32, damage float32) (drops []inventory.ItemStack, killed bool) {
	if !validDamageAmount(damage) {
		return nil, false
	}
	e.mobMu.Lock()
	defer e.mobMu.Unlock()
	e.mu.Lock()
	defer e.mu.Unlock()
	mob, ok := e.Mobs[mobID]
	if !ok || !validMobState(mob) {
		return nil, false
	}
	if mob.HurtTime > 5 {
		return nil, false
	}
	damage = mobDamageAfterResistance(mob, damage)
	if damage <= 0 {
		return nil, false
	}
	mob.Health -= damage
	e.trySpawnSilverfishFromInfestedMobHitLocked(mob)
	mob.HurtTime = 10
	mob.LastHurtTime = time.Now()
	if mob.Type == MobBee {
		mob.BeeAngry = true
	}
	e.silverfishCallForHelpLocked(mob)
	e.markMobChunkDirtyLocked(mob.Dimension, mob.Position)
	if mob.Health <= 0 {
		mob.Health = 0
		mob.IsAlive = false
		drops = e.resolveMobDeathLocked(mob)
		for _, stack := range drops {
			e.spawnItemDropStackLocked(stack, mob.Position.Add(Vec3{X: 0, Y: 0.5, Z: 0}), Vec3{X: 0, Y: 0.15, Z: 0}, 0.2)
		}
		delete(e.Mobs, mobID)
		return drops, true
	}
	return nil, false
}

func (e *Engine) GetMobs() []MobEntity {
	e.mobMu.Lock()
	defer e.mobMu.Unlock()
	e.mu.RLock()
	defer e.mu.RUnlock()
	res := make([]MobEntity, 0, len(e.Mobs))
	for _, m := range e.Mobs {
		if validMobState(m) && m.Dimension == e.CurrentDimension {
			res = append(res, *m)
		}
	}
	return res
}

// UseGoldenDandelionInFront toggles aging for the nearest ageable baby mob in
// front of the player. The caller provides the camera ray; survival consumes
// one selected golden dandelion, while creative mode does not.
func (e *Engine) UseGoldenDandelionInFront(playerID int32, origin, look Vec3, reach float64) (int32, bool) {
	if e == nil || !validPlayerKinematics(origin, 0, 0) || !finiteVec3(look) ||
		math.IsNaN(reach) || math.IsInf(reach, 0) || reach <= 0 {
		return 0, false
	}
	e.mobMu.Lock()
	defer e.mobMu.Unlock()
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil || player.GameMode == 3 {
		return 0, false
	}
	slotIndex := player.Inventory.SelectedHotbar
	if slotIndex < 0 || slotIndex >= len(player.Inventory.Slots) ||
		player.Inventory.Slots[slotIndex].ItemID != inventory.ItemGoldenDandelion || player.Inventory.Slots[slotIndex].Count <= 0 {
		return 0, false
	}
	look = look.Normalize()
	var closest *MobEntity
	closestDistance := reach
	for _, mob := range e.Mobs {
		if !validMobState(mob) || mob.Dimension != e.CurrentDimension || !mob.IsBaby || !mobCanAge(mob.Type) {
			continue
		}
		center := mob.Position.Add(Vec3{Y: 0.35})
		toMob := center.Sub(origin)
		distance := toMob.Length()
		if distance > reach || distance <= 1e-9 {
			continue
		}
		direction := toMob.Normalize()
		if direction.X*look.X+direction.Y*look.Y+direction.Z*look.Z < 0.8 {
			continue
		}
		if distance < closestDistance {
			closest, closestDistance = mob, distance
		}
	}
	if closest == nil {
		return 0, false
	}
	toMob := closest.Position.Add(Vec3{Y: 0.35}).Sub(origin)
	if RaycastBlocks(origin, toMob, math.Max(0, closestDistance-1e-4), e.getBlockLocked).Hit {
		return 0, false
	}
	closest.AgeLocked = !closest.AgeLocked
	closest.AgeTicks = -24000
	e.markMobChunkDirtyLocked(closest.Dimension, closest.Position)
	if player.GameMode != 1 {
		_ = player.Inventory.RemoveItem(slotIndex, 1)
	}
	return closest.ID, true
}

// EnderDragonAttackTargetID identifies the Ender Dragon in AttackMobInFront
// results. The dragon is not part of the regular mob entity list.
const EnderDragonAttackTargetID int32 = -999

func (e *Engine) AttackMobInFront(origin, look Vec3, reach float64, damage float32) (int32, bool, bool, Vec3, MobType) {
	if !validDamageAmount(damage) || !validPlayerKinematics(origin, 0, 0) ||
		math.IsNaN(reach) || math.IsInf(reach, 0) || reach <= 0 ||
		math.IsNaN(look.X) || math.IsInf(look.X, 0) ||
		math.IsNaN(look.Y) || math.IsInf(look.Y, 0) ||
		math.IsNaN(look.Z) || math.IsInf(look.Z, 0) {
		return 0, false, false, Vec3{}, 0
	}
	e.mobMu.Lock()
	defer e.mobMu.Unlock()
	e.mu.Lock()
	defer e.mu.Unlock()

	// 1. If in The End (dimension 2), prioritize End Crystals and Ender Dragon
	if e.CurrentDimension == 2 {
		for _, crystal := range e.EndCrystals {
			if !crystal.IsAlive {
				continue
			}
			toCrystal := crystal.Position.Sub(origin)
			dist := toCrystal.Length()
			if dist <= reach+1.5 {
				dir := toCrystal.Normalize()
				dot := dir.X*look.X + dir.Y*look.Y + dir.Z*look.Z
				if dot > 0.70 {
					e.attackEndCrystalLocked(crystal.ID)
					return crystal.ID, true, true, crystal.Position, 0
				}
			}
		}

		if e.EnderDragon != nil && e.EnderDragon.IsAlive && !e.EnderDragon.IsDying {
			toDragon := e.EnderDragon.Position.Sub(origin)
			dist := toDragon.Length()
			if dist <= reach+6.0 {
				dir := toDragon.Normalize()
				dot := dir.X*look.X + dir.Y*look.Y + dir.Z*look.Z
				if dot > 0.55 {
					killed := e.damageEnderDragonLocked(damage)
					return EnderDragonAttackTargetID, killed, true, e.EnderDragon.Position, 0
				}
			}
		}
	}

	var closestMob *MobEntity
	closestDist := reach

	for _, mob := range e.Mobs {
		if !validMobState(mob) || mob.Dimension != e.CurrentDimension {
			continue
		}
		// Target mob center/chest (~0.9m above feet) for authentic hit registration
		_, mobHeight := mobMovementDimensionsForMob(mob)
		mobCenter := mob.Position.Add(Vec3{X: 0, Y: mobHeight * 0.55, Z: 0})
		toMob := mobCenter.Sub(origin)
		dist := toMob.Length()
		if dist > reach {
			continue
		}
		dir := toMob.Normalize()
		dot := dir.X*look.X + dir.Y*look.Y + dir.Z*look.Z
		if dot > 0.80 && dist < closestDist {
			closestDist = dist
			closestMob = mob
		}
	}

	if closestMob == nil {
		return 0, false, false, Vec3{}, 0
	}
	if closestMob.HurtTime > 5 {
		return closestMob.ID, false, false, closestMob.Position, closestMob.Type
	}
	mobType := closestMob.Type
	targetPosition := closestMob.Position

	damage = mobDamageAfterResistance(closestMob, damage)
	if damage <= 0 {
		return closestMob.ID, false, false, targetPosition, mobType
	}
	closestMob.Health -= damage
	e.trySpawnSilverfishFromInfestedMobHitLocked(closestMob)
	closestMob.HurtTime = 10
	closestMob.LastHurtTime = time.Now()
	e.silverfishCallForHelpLocked(closestMob)
	e.markMobChunkDirtyLocked(closestMob.Dimension, closestMob.Position)
	knockback := look.Scale(0.25)
	knockback.Y = 0.12
	closestMob.Velocity = closestMob.Velocity.Add(knockback)

	killed := false
	if closestMob.Health <= 0 {
		closestMob.Health = 0
		closestMob.IsAlive = false
		killed = true
		drops := e.resolveMobDeathLocked(closestMob)
		for _, stack := range drops {
			e.spawnItemDropStackLocked(stack, closestMob.Position.Add(Vec3{X: 0, Y: 0.5, Z: 0}), Vec3{X: 0, Y: 0.15, Z: 0}, 0.2)
		}
		delete(e.Mobs, closestMob.ID)
	}

	return closestMob.ID, killed, true, targetPosition, mobType
}

// MobAttackResult describes one entity hit by a piercing melee attack.
type MobAttackResult struct {
	ID       int32
	Type     MobType
	Position Vec3
	Killed   bool
}

// AttackMobsAlongRay applies one piercing melee attack to each hittable mob
// intersecting the ray segment. The target center is approximated by the
// existing mob combat center, with hitboxMargin expanding its horizontal hitbox.
func (e *Engine) AttackMobsAlongRay(origin, look Vec3, minReach, maxReach, hitboxMargin float64, damage float32) []MobAttackResult {
	if !validDamageAmount(damage) || !validPlayerKinematics(origin, 0, 0) || !finiteVec3(look) ||
		math.IsNaN(minReach) || math.IsInf(minReach, 0) ||
		math.IsNaN(maxReach) || math.IsInf(maxReach, 0) ||
		math.IsNaN(hitboxMargin) || math.IsInf(hitboxMargin, 0) ||
		minReach < 0 || maxReach <= minReach || hitboxMargin < 0 {
		return nil
	}
	return e.attackMobsAlongRay(origin, look, minReach, maxReach, hitboxMargin, func(*MobEntity) (float32, float64, bool) {
		return damage, 0.25, damage > 0
	})
}

// AttackMobsWithSpearCharge resolves the released kinetic spear charge using
// the Java item-component thresholds. elapsedTicks is measured after the
// material-specific charge delay.
func (e *Engine) AttackMobsWithSpearCharge(origin, look, attackerVelocity Vec3, properties inventory.SpearProperties, elapsedTicks int) []MobAttackResult {
	if elapsedTicks < 0 || elapsedTicks > properties.DamageWindowTicks ||
		!validPlayerKinematics(origin, 0, 0) || !finiteVec3(look) || !finiteVec3(attackerVelocity) {
		return nil
	}
	look = look.Normalize()
	return e.attackMobsAlongRay(origin, look, properties.MinAttackReach, properties.MaxAttackReach, properties.HitboxMargin, func(mob *MobEntity) (float32, float64, bool) {
		relativeSpeed := (attackerVelocity.X-mob.Velocity.X)*look.X +
			(attackerVelocity.Y-mob.Velocity.Y)*look.Y +
			(attackerVelocity.Z-mob.Velocity.Z)*look.Z
		if relativeSpeed < float64(properties.DamageMinRelativeSpeed) {
			return 0, 0, false
		}
		damage := float32(math.Floor(relativeSpeed * float64(properties.ChargeDamageMultiplier)))
		if damage <= 0 {
			return 0, 0, false
		}
		attackerSpeed := attackerVelocity.X*look.X + attackerVelocity.Y*look.Y + attackerVelocity.Z*look.Z
		knockback := 0.0
		if elapsedTicks <= properties.KnockbackWindowTicks && attackerSpeed >= float64(properties.KnockbackMinSpeed) {
			knockback = 0.25
		}
		return damage, knockback, true
	})
}

func (e *Engine) attackMobsAlongRay(origin, look Vec3, minReach, maxReach, hitboxMargin float64, damageFor func(*MobEntity) (float32, float64, bool)) []MobAttackResult {
	if !validPlayerKinematics(origin, 0, 0) || !finiteVec3(look) ||
		math.IsNaN(minReach) || math.IsInf(minReach, 0) ||
		math.IsNaN(maxReach) || math.IsInf(maxReach, 0) ||
		math.IsNaN(hitboxMargin) || math.IsInf(hitboxMargin, 0) ||
		minReach < 0 || maxReach <= minReach || hitboxMargin < 0 || damageFor == nil {
		return nil
	}
	look = look.Normalize()
	if look.Length() == 0 {
		return nil
	}

	type candidate struct {
		mob     *MobEntity
		forward float64
	}
	e.mobMu.Lock()
	defer e.mobMu.Unlock()
	e.mu.Lock()
	defer e.mu.Unlock()

	candidates := make([]candidate, 0, len(e.Mobs))
	for _, mob := range e.Mobs {
		if !validMobState(mob) || mob.Dimension != e.CurrentDimension {
			continue
		}
		toCenter := mob.Position.Add(Vec3{Y: 0.9}).Sub(origin)
		forward := toCenter.X*look.X + toCenter.Y*look.Y + toCenter.Z*look.Z
		if forward < minReach || forward > maxReach {
			continue
		}
		perpendicular := toCenter.Sub(look.Scale(forward))
		if perpendicular.Length() <= 0.3+hitboxMargin {
			candidates = append(candidates, candidate{mob: mob, forward: forward})
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].forward == candidates[j].forward {
			return candidates[i].mob.ID < candidates[j].mob.ID
		}
		return candidates[i].forward < candidates[j].forward
	})

	results := make([]MobAttackResult, 0, len(candidates))
	for _, target := range candidates {
		mob := target.mob
		if mob.HurtTime > 5 {
			continue
		}
		damage, knockbackStrength, shouldDamage := damageFor(mob)
		if !validMobState(mob) || !shouldDamage || !validDamageAmount(damage) || math.IsNaN(knockbackStrength) ||
			math.IsInf(knockbackStrength, 0) || knockbackStrength < 0 {
			continue
		}
		damage = mobDamageAfterResistance(mob, damage)
		if damage <= 0 {
			continue
		}
		mob.Health -= damage
		e.trySpawnSilverfishFromInfestedMobHitLocked(mob)
		mob.HurtTime = 10
		mob.LastHurtTime = time.Now()
		e.silverfishCallForHelpLocked(mob)
		e.markMobChunkDirtyLocked(mob.Dimension, mob.Position)
		if knockbackStrength > 0 {
			knockback := look.Scale(knockbackStrength)
			knockback.Y = 0.12
			mob.Velocity = mob.Velocity.Add(knockback)
		}
		killed := mob.Health <= 0
		if killed {
			mob.Health = 0
			mob.IsAlive = false
			drops := e.resolveMobDeathLocked(mob)
			for _, stack := range drops {
				e.spawnItemDropStackLocked(stack, mob.Position.Add(Vec3{Y: 0.5}), Vec3{Y: 0.15}, 0.2)
			}
			delete(e.Mobs, mob.ID)
		}
		results = append(results, MobAttackResult{ID: mob.ID, Type: mob.Type, Position: mob.Position, Killed: killed})
	}
	return results
}

// ApplyMaceSmashKnockback launches nearby living mobs away from the struck
// mob. The primary target is excluded; the ordinary melee hit already applies
// its own knockback to that mob.
func (e *Engine) ApplyMaceSmashKnockback(targetMobID int32, center Vec3, radius, strength float64) {
	if !validPlayerKinematics(center, 0, 0) ||
		math.IsNaN(radius) || math.IsInf(radius, 0) || radius <= 0 || radius > 128 ||
		math.IsNaN(strength) || math.IsInf(strength, 0) || strength <= 0 || strength > 128 {
		return
	}
	e.mobMu.Lock()
	defer e.mobMu.Unlock()
	e.mu.Lock()
	defer e.mu.Unlock()
	for id, mob := range e.Mobs {
		if id == targetMobID || !validMobState(mob) || mob.Dimension != e.CurrentDimension {
			continue
		}
		dx := mob.Position.X - center.X
		dz := mob.Position.Z - center.Z
		distance := math.Hypot(dx, dz)
		if distance > radius {
			continue
		}
		if distance < 0.01 {
			dx, dz, distance = 1, 0, 1
		}
		falloff := 1 - distance/radius
		mob.Velocity.X += dx / distance * strength * falloff
		mob.Velocity.Z += dz / distance * strength * falloff
		mob.Velocity.Y = math.Max(mob.Velocity.Y, strength*0.5*falloff)
	}
}

// SetStorage configures an optional world SaveManager for persistence.
func (e *Engine) SetStorage(s *world.SaveManager) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.Storage == s && e.DimensionStorage[0] == s && (s == nil || e.DimensionStorage[1] != nil && e.DimensionStorage[2] != nil) {
		return nil
	}
	for _, storage := range e.DimensionStorage {
		if storage != nil {
			return ErrStorageAlreadyConfigured
		}
	}
	if e.Storage != nil {
		return ErrStorageAlreadyConfigured
	}
	var nether, end *world.SaveManager
	if s != nil {
		var err error
		nether, err = s.GetDimensionStorage(1)
		if err != nil {
			return err
		}
		end, err = s.GetDimensionStorage(2)
		if err != nil {
			_ = nether.Close()
			return err
		}
	}
	e.Storage = s
	e.DimensionStorage[0] = s
	e.DimensionStorage[1] = nether
	e.DimensionStorage[2] = end
	return nil
}

// ErrStorageAlreadyConfigured is returned when SetStorage would replace
// storage managers that still own world session-lock references. Call
// CloseStorage before attaching a different save.
var ErrStorageAlreadyConfigured = errors.New("engine storage is already configured")

// SaveAll flushes all dirty loaded chunks across all dimensions to storage.
func (e *Engine) SaveAll() error {
	return e.saveAllWithChunkWriter(func(storage *world.SaveManager, snapshot *world.Chunk) error {
		return storage.SaveChunk(snapshot)
	})
}

// saveAllWithChunkWriter keeps storage I/O injectable for lock-contract tests.
// The writer receives a detached snapshot and therefore must never require the
// live world or mob locks to stay held.
func (e *Engine) saveAllWithChunkWriter(writeChunk func(*world.SaveManager, *world.Chunk) error) error {
	e.saveMu.Lock()
	defer e.saveMu.Unlock()
	if e.tickFailed.Load() {
		return ErrSimulationTickPanicked
	}
	type pendingChunk struct {
		dimension int
		position  world.ChunkPos
		storage   *world.SaveManager
		live      *world.Chunk
	}
	var pending []pendingChunk
	e.mobMu.Lock()
	if e.tickFailed.Load() {
		e.mobMu.Unlock()
		return ErrSimulationTickPanicked
	}
	e.mu.Lock()
	e.markMobChunksDirtyLocked()
	for dim, chunks := range e.DimensionWorlds {
		storage := e.DimensionStorage[dim]
		if storage == nil && dim == 0 {
			storage = e.Storage
		}
		if storage == nil {
			continue
		}
		for pos, chunk := range chunks {
			if chunk != nil && chunk.IsDirty {
				pending = append(pending, pendingChunk{dimension: dim, position: pos, storage: storage, live: chunk})
			}
		}
	}
	e.mu.Unlock()
	e.mobMu.Unlock()
	var firstErr error
	for _, item := range pending {
		if e.tickFailed.Load() {
			if firstErr == nil {
				firstErr = ErrSimulationTickPanicked
			}
			break
		}
		e.mobMu.Lock()
		if e.tickFailed.Load() {
			e.mobMu.Unlock()
			if firstErr == nil {
				firstErr = ErrSimulationTickPanicked
			}
			break
		}
		e.mu.RLock()
		if e.tickFailed.Load() {
			e.mu.RUnlock()
			e.mobMu.Unlock()
			if firstErr == nil {
				firstErr = ErrSimulationTickPanicked
			}
			break
		}
		if item.dimension < 0 || item.dimension >= len(e.DimensionWorlds) ||
			e.DimensionWorlds[item.dimension][item.position] != item.live || !item.live.IsDirty {
			e.mu.RUnlock()
			e.mobMu.Unlock()
			continue
		}
		revision := item.live.Revision
		snapshot := item.live.Clone()
		if err := e.syncFurnaceBlockEntitiesLocked(item.dimension, snapshot); err != nil {
			e.mu.RUnlock()
			e.mobMu.Unlock()
			if firstErr == nil {
				firstErr = fmt.Errorf("snapshot furnace block entities for chunk %v: %w", item.position, err)
			}
			continue
		}
		if err := e.syncHopperBlockEntitiesLocked(item.dimension, snapshot); err != nil {
			e.mu.RUnlock()
			e.mobMu.Unlock()
			if firstErr == nil {
				firstErr = fmt.Errorf("snapshot hopper block entities for chunk %v: %w", item.position, err)
			}
			continue
		}
		if err := e.syncCrafterBlockEntitiesLocked(item.dimension, snapshot); err != nil {
			e.mu.RUnlock()
			e.mobMu.Unlock()
			if firstErr == nil {
				firstErr = fmt.Errorf("snapshot crafter block entities for chunk %v: %w", item.position, err)
			}
			continue
		}
		if err := e.syncChestBlockEntitiesLocked(item.dimension, snapshot); err != nil {
			e.mu.RUnlock()
			e.mobMu.Unlock()
			if firstErr == nil {
				firstErr = fmt.Errorf("snapshot chest block entities for chunk %v: %w", item.position, err)
			}
			continue
		}
		if err := e.syncCampfireBlockEntitiesLocked(item.dimension, snapshot); err != nil {
			e.mu.RUnlock()
			e.mobMu.Unlock()
			if firstErr == nil {
				firstErr = fmt.Errorf("snapshot campfire block entities for chunk %v: %w", item.position, err)
			}
			continue
		}
		if err := e.syncItemFrameEntitiesLocked(item.dimension, snapshot); err != nil {
			e.mu.RUnlock()
			e.mobMu.Unlock()
			if firstErr == nil {
				firstErr = fmt.Errorf("snapshot item frame entities for chunk %v: %w", item.position, err)
			}
			continue
		}
		if err := e.syncItemDropEntitiesLocked(item.dimension, snapshot); err != nil {
			e.mu.RUnlock()
			e.mobMu.Unlock()
			if firstErr == nil {
				firstErr = fmt.Errorf("snapshot item entities for chunk %v: %w", item.position, err)
			}
			continue
		}
		if err := e.syncMobEntitiesLocked(item.dimension, snapshot); err != nil {
			e.mu.RUnlock()
			e.mobMu.Unlock()
			if firstErr == nil {
				firstErr = fmt.Errorf("snapshot mob entities for chunk %v: %w", item.position, err)
			}
			continue
		}
		e.mu.RUnlock()
		// Tick holds mobMu while mutating entities and blocks. The chunk and its
		// block-entity snapshots are detached now, so release the simulation lock
		// before touching disk; otherwise slow region writes stall the client loop.
		e.mobMu.Unlock()
		if err := writeChunk(item.storage, snapshot); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		// Disk I/O ran without the simulation locks. A failing tick may have
		// changed live state without advancing its revision during that time.
		e.mobMu.Lock()
		if e.tickFailed.Load() {
			e.mobMu.Unlock()
			return errors.Join(firstErr, ErrSimulationTickPanicked)
		}
		e.mu.Lock()
		if item.dimension >= 0 && item.dimension < len(e.DimensionWorlds) &&
			e.DimensionWorlds[item.dimension][item.position] == item.live {
			item.live.LoadedFromStorage = true
			if item.live.Revision == revision {
				item.live.IsDirty = false
			}
		}
		e.mu.Unlock()
		e.mobMu.Unlock()
	}
	return firstErr
}

// CloseStorage closes all dimension region files after SaveAll has completed.
func (e *Engine) CloseStorage() error {
	e.saveMu.Lock()
	defer e.saveMu.Unlock()
	e.mu.Lock()
	storages := make([]*world.SaveManager, 0, len(e.DimensionStorage)+1)
	seen := make(map[*world.SaveManager]struct{}, len(e.DimensionStorage)+1)
	for i, storage := range e.DimensionStorage {
		if storage == nil {
			continue
		}
		if _, ok := seen[storage]; !ok {
			seen[storage] = struct{}{}
			storages = append(storages, storage)
		}
		e.DimensionStorage[i] = nil
	}
	if e.Storage != nil {
		if _, ok := seen[e.Storage]; !ok {
			storages = append(storages, e.Storage)
		}
		e.Storage = nil
	}
	e.mu.Unlock()

	var firstErr error
	for _, storage := range storages {
		if err := storage.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (e *Engine) LoadChunk(cp world.ChunkPos, c *world.Chunk) {
	e.LoadChunkInDimension(e.GetDimension(), cp, c)
}

// LoadChunkInDimension loads persistent data when present and installs the
// supplied fallback only when the region slot is genuinely empty.
func (e *Engine) LoadChunkInDimension(dim int, cp world.ChunkPos, c *world.Chunk) {
	if c == nil {
		return
	}
	if c.Pos != cp {
		log.Printf("[World] Refusing to install chunk %v at mismatched position %v", c.Pos, cp)
		return
	}
	loaded, err := e.GetChunkInDimensionWithError(dim, cp)
	if err != nil {
		log.Printf("[World] Refusing to replace unreadable chunk %v in dimension %d: %v", cp, dim, err)
		return
	}
	if loaded != nil {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if dim < 0 || dim >= len(e.DimensionWorlds) {
		return
	}
	chunks := e.DimensionWorlds[dim]
	if chunks == nil {
		chunks = make(map[world.ChunkPos]*world.Chunk)
		e.DimensionWorlds[dim] = chunks
	}
	if chunks[cp] == nil {
		if e.composterReadyAt == nil {
			e.composterReadyAt = make(map[composterRuntimeKey]int64)
		}
		if err := e.restoreComposterTicksFromChunkLocked(dim, c); err != nil {
			log.Printf("[World] Refusing to install chunk %v with invalid composter tick data: %v", cp, err)
			return
		}
		if err := e.restoreVaultStateTicksFromChunkLocked(dim, c); err != nil {
			log.Printf("[World] Refusing to install chunk %v with invalid vault tick data: %v", cp, err)
			return
		}
		chunks[cp] = c
		e.indexRedstoneWiresChunkLocked(dim, c)
		e.indexConduitsChunkLocked(dim, c)
		e.scheduleConcretePowderChunkLocked(dim, c)
		e.scheduleFluidChunkLocked(dim, c)
		e.scheduleBigDripleafTiltChunkLocked(dim, c)
	}
}

// LoadGeneratedChunk installs a chunk generated after the caller has already
// checked persistent storage. It avoids a second synchronous disk lookup while
// preserving a chunk another goroutine may have installed in the meantime.
func (e *Engine) LoadGeneratedChunk(cp world.ChunkPos, c *world.Chunk) {
	e.LoadGeneratedChunkInDimension(e.GetDimension(), cp, c)
}

func (e *Engine) LoadGeneratedChunkInDimension(dim int, cp world.ChunkPos, c *world.Chunk) {
	if c == nil {
		return
	}
	if c.Pos != cp {
		log.Printf("[World] Refusing to install generated chunk %v at mismatched position %v", c.Pos, cp)
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if dim < 0 || dim >= len(e.DimensionWorlds) {
		return
	}
	chunks := e.DimensionWorlds[dim]
	if chunks == nil {
		chunks = make(map[world.ChunkPos]*world.Chunk)
		e.DimensionWorlds[dim] = chunks
	}
	newChunk := chunks[cp] == nil
	if existing := chunks[cp]; existing == nil {
		if e.composterReadyAt == nil {
			e.composterReadyAt = make(map[composterRuntimeKey]int64)
		}
		if err := e.restoreComposterTicksFromChunkLocked(dim, c); err != nil {
			log.Printf("[World] Refusing to install generated chunk %v with invalid composter tick data: %v", cp, err)
			return
		}
		if err := e.restoreVaultStateTicksFromChunkLocked(dim, c); err != nil {
			log.Printf("[World] Refusing to install generated chunk %v with invalid vault tick data: %v", cp, err)
			return
		}
		chunks[cp] = c
	} else if existing != c {
		if existing.LoadedFromStorage || (!existing.IsDirty && existing.HasPersistedContent()) {
			// A chunk loaded from disk remains authoritative even if it is empty
			// or has since been edited. A stale generation result must never
			// replace its full section data.
			e.scheduleConcretePowderChunkLocked(dim, existing)
			e.scheduleFluidChunkLocked(dim, existing)
			return
		}
		if err := c.MergePreservedMetadataFrom(existing); err != nil {
			log.Printf("[World] Refusing to replace chunk %v in dimension %d after metadata merge failed: %v", cp, dim, err)
			return
		}
		for pos, state := range existing.ModifiedBlocks {
			c.SetBlock(pos.X, pos.Y, pos.Z, state)
		}
		if e.composterReadyAt == nil {
			e.composterReadyAt = make(map[composterRuntimeKey]int64)
		}
		if err := e.restoreComposterTicksFromChunkLocked(dim, c); err != nil {
			log.Printf("[World] Refusing to replace chunk %v with invalid composter tick data: %v", cp, err)
			return
		}
		if err := e.restoreVaultStateTicksFromChunkLocked(dim, c); err != nil {
			log.Printf("[World] Refusing to replace chunk %v with invalid vault tick data: %v", cp, err)
			return
		}
		chunks[cp] = c
	}
	if newChunk {
		e.indexConduitsChunkLocked(dim, chunks[cp])
	}
	e.indexRedstoneWiresChunkLocked(dim, chunks[cp])
	e.scheduleConcretePowderChunkLocked(dim, chunks[cp])
	e.scheduleFluidChunkLocked(dim, chunks[cp])
	e.scheduleBigDripleafTiltChunkLocked(dim, chunks[cp])
}

func (e *Engine) GetChunk(cp world.ChunkPos) *world.Chunk {
	return e.GetChunkInDimension(e.GetDimension(), cp)
}

func (e *Engine) GetChunkInDimension(dim int, cp world.ChunkPos) *world.Chunk {
	chunk, _ := e.GetChunkInDimensionWithError(dim, cp)
	return chunk
}

// GetChunkInDimensionWithError distinguishes an absent region slot from an
// unreadable chunk, so callers never mistake corruption for fresh terrain.
func (e *Engine) GetChunkInDimensionWithError(dim int, cp world.ChunkPos) (*world.Chunk, error) {
	return e.getChunkInDimensionWithError(dim, cp, false)
}

// getChunkInDimensionWithError loads a chunk and restores its persisted entities.
// mobMuHeld is true only for simulation code already running under mobMu (mob AI
// can inspect blocks in adjacent persisted chunks while Tick owns that lock).
func (e *Engine) getChunkInDimensionWithError(dim int, cp world.ChunkPos, mobMuHeld bool) (*world.Chunk, error) {
	e.mu.RLock()
	if dim < 0 || dim >= len(e.DimensionWorlds) {
		e.mu.RUnlock()
		return nil, nil
	}
	chunks := e.DimensionWorlds[dim]
	var chunk *world.Chunk
	if chunks != nil {
		chunk = chunks[cp]
	}
	storage := e.DimensionStorage[dim]
	if storage == nil && dim == 0 {
		storage = e.Storage
	}
	e.mu.RUnlock()
	if chunk != nil || storage == nil {
		return chunk, nil
	}

	// Region-file reads can be slow. Never hold the global simulation lock while
	// doing disk I/O; install the loaded chunk only after rechecking the map.
	loaded, err := storage.LoadChunk(cp)
	if errors.Is(err, world.ErrChunkNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if loaded == nil {
		return nil, nil
	}
	if loaded.Pos != cp {
		return nil, fmt.Errorf("storage returned chunk %v for requested position %v", loaded.Pos, cp)
	}
	if !mobMuHeld {
		e.mobMu.Lock()
		defer e.mobMu.Unlock()
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if dim >= 0 && dim < len(e.DimensionWorlds) {
		chunks = e.DimensionWorlds[dim]
		if chunks == nil {
			chunks = make(map[world.ChunkPos]*world.Chunk)
			e.DimensionWorlds[dim] = chunks
		}
		if existing := chunks[cp]; existing != nil {
			chunk = existing
		} else {
			if err := e.restoreChunkRuntimeEntitiesTransactionLocked(dim, cp, loaded); err != nil {
				return nil, err
			}
			if e.composterReadyAt == nil {
				e.composterReadyAt = make(map[composterRuntimeKey]int64)
			}
			chunks[cp] = loaded
			chunk = loaded
			e.indexRedstoneWiresChunkLocked(dim, loaded)
			e.indexConduitsChunkLocked(dim, loaded)
			e.scheduleConcretePowderChunkLocked(dim, loaded)
			e.scheduleFluidChunkLocked(dim, loaded)
			e.scheduleBigDripleafTiltChunkLocked(dim, loaded)
		}
	}
	return chunk, nil
}

// restoreChunkRuntimeEntitiesTransactionLocked restores entity state atomically.
// The caller must hold Engine.mu and Engine.mobMu.
func (e *Engine) restoreChunkRuntimeEntitiesTransactionLocked(dim int, cp world.ChunkPos, chunk *world.Chunk) (restoreErr error) {
	return e.runChunkRestoreTransactionLocked(dim, cp, func() error {
		return e.restoreChunkRuntimeEntitiesLocked(dim, cp, chunk)
	})
}

func (e *Engine) runChunkRestoreTransactionLocked(dim int, cp world.ChunkPos, restore func() error) (restoreErr error) {
	snapshot := snapshotChunkRestoreStateLocked(e, dim, cp)
	defer func() {
		if recovered := recover(); recovered != nil {
			snapshot.rollbackLocked(e)
			restoreErr = fmt.Errorf("panic restoring runtime entities for chunk %v: %v", cp, recovered)
		}
	}()
	if restoreErr = restore(); restoreErr != nil {
		snapshot.rollbackLocked(e)
	}
	return restoreErr
}

// restoreChunkRuntimeEntitiesLocked validates and installs all persisted
// runtime entities before the chunk becomes visible in the world maps.
func (e *Engine) restoreChunkRuntimeEntitiesLocked(dim int, cp world.ChunkPos, chunk *world.Chunk) error {
	if err := e.restoreFurnacesFromChunkLocked(dim, chunk); err != nil {
		return fmt.Errorf("load furnace block entities for chunk %v: %w", cp, err)
	}
	if err := e.restoreHoppersFromChunkLocked(dim, chunk); err != nil {
		return fmt.Errorf("load hopper block entities for chunk %v: %w", cp, err)
	}
	if err := e.restoreCraftersFromChunkLocked(dim, chunk); err != nil {
		return fmt.Errorf("load crafter block entities for chunk %v: %w", cp, err)
	}
	if err := e.restoreChestsFromChunkLocked(dim, chunk); err != nil {
		return fmt.Errorf("load chest block entities for chunk %v: %w", cp, err)
	}
	if err := e.restoreCampfiresFromChunkLocked(dim, chunk); err != nil {
		return fmt.Errorf("load campfire block entities for chunk %v: %w", cp, err)
	}
	if err := e.restoreItemFramesFromChunkLocked(dim, chunk); err != nil {
		return fmt.Errorf("load item frame entities for chunk %v: %w", cp, err)
	}
	if err := e.restoreItemDropsFromChunkLocked(dim, chunk); err != nil {
		return fmt.Errorf("load item entities for chunk %v: %w", cp, err)
	}
	if err := e.restoreMobsFromChunkLocked(dim, chunk); err != nil {
		return fmt.Errorf("load mob entities for chunk %v: %w", cp, err)
	}
	if err := e.restoreComposterTicksFromChunkLocked(dim, chunk); err != nil {
		return fmt.Errorf("load composter ticks for chunk %v: %w", cp, err)
	}
	if err := e.restoreVaultStateTicksFromChunkLocked(dim, chunk); err != nil {
		return fmt.Errorf("load vault state ticks for chunk %v: %w", cp, err)
	}
	return nil
}

func (e *Engine) getBlockLocked(x, y, z int32) int32 {
	if !world.ValidBlockCoordinates(x, y, z) {
		return 0
	}
	cp := world.BlockPos{X: x, Y: y, Z: z}.ToChunkPos()
	chunk := e.World[cp]
	if chunk == nil {
		return 0
	}
	return chunk.GetBlock(x, y, z)
}

// IsChunkSectionEmptyInDimension reports whether a loaded or stored chunk
// section contains only air. The section count is read while holding the
// engine lock so concurrent block mutations cannot race the result.
func (e *Engine) IsChunkSectionEmptyInDimension(dim int, cp world.ChunkPos, sectionIndex int) (bool, error) {
	if sectionIndex < 0 || sectionIndex >= world.NumSections {
		return false, fmt.Errorf("chunk section index %d is out of range", sectionIndex)
	}
	if _, err := e.GetChunkInDimensionWithError(dim, cp); err != nil {
		return false, err
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if dim < 0 || dim >= len(e.DimensionWorlds) {
		return false, fmt.Errorf("dimension %d is out of range", dim)
	}
	chunk := e.DimensionWorlds[dim][cp]
	if chunk == nil {
		return true, nil
	}
	return chunk.Sections[sectionIndex].IsEmpty(), nil
}

// NonEmptyChunkSectionsInDimension returns the non-air section bitmap for one
// chunk. It is intended for client mesh scheduling to avoid queueing empty
// vertical sections.
func (e *Engine) NonEmptyChunkSectionsInDimension(dim int, cp world.ChunkPos) ([world.NumSections]bool, error) {
	var nonEmpty [world.NumSections]bool
	if _, err := e.GetChunkInDimensionWithError(dim, cp); err != nil {
		return nonEmpty, err
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if dim < 0 || dim >= len(e.DimensionWorlds) {
		return nonEmpty, fmt.Errorf("dimension %d is out of range", dim)
	}
	chunk := e.DimensionWorlds[dim][cp]
	if chunk == nil {
		return nonEmpty, nil
	}
	for index, section := range chunk.Sections {
		nonEmpty[index] = !section.IsEmpty()
	}
	return nonEmpty, nil
}

// NonEmptyLoadedChunkSectionsInDimension returns section occupancy only for a
// chunk already resident in memory. It never falls through to SaveManager, so
// frame scheduling can safely call it on the UI thread while chunks unload.
func (e *Engine) NonEmptyLoadedChunkSectionsInDimension(dim int, cp world.ChunkPos) ([world.NumSections]bool, bool) {
	var nonEmpty [world.NumSections]bool
	if e == nil {
		return nonEmpty, false
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if dim < 0 || dim >= len(e.DimensionWorlds) || e.CurrentDimension != dim {
		return nonEmpty, false
	}
	chunk := e.DimensionWorlds[dim][cp]
	if chunk == nil {
		return nonEmpty, false
	}
	for index, section := range chunk.Sections {
		nonEmpty[index] = !section.IsEmpty()
	}
	return nonEmpty, true
}

func (e *Engine) GetBlock(x, y, z int32) int32 {
	if !world.ValidBlockCoordinates(x, y, z) {
		return 0
	}
	dimension := e.GetDimension()
	chunk := e.GetChunkInDimension(dimension, world.BlockPos{X: x, Y: y, Z: z}.ToChunkPos())
	if chunk == nil {
		return 0
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.CurrentDimension != dimension {
		return 0
	}
	return chunk.GetBlock(x, y, z)
}

// getBlockDuringMobTick is used only from Engine.Tick while mobMu is held.
// Unlike GetBlock, its chunk-load path must not try to acquire mobMu again.
func (e *Engine) getBlockDuringMobTick(x, y, z int32) int32 {
	if !world.ValidBlockCoordinates(x, y, z) {
		return 0
	}
	dimension := e.GetDimension()
	chunk, err := e.getChunkInDimensionWithError(dimension, world.BlockPos{X: x, Y: y, Z: z}.ToChunkPos(), true)
	if err != nil || chunk == nil {
		return 0
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.CurrentDimension != dimension {
		return 0
	}
	return chunk.GetBlock(x, y, z)
}

// GetBlockIfLoaded reads only the active in-memory world map. Rendering uses it
// to avoid lazy disk I/O while building meshes for chunk boundaries.
func (e *Engine) GetBlockIfLoaded(x, y, z int32) int32 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if !world.ValidBlockCoordinates(x, y, z) {
		return 0
	}
	cp := world.BlockPos{X: x, Y: y, Z: z}.ToChunkPos()
	chunk := e.World[cp]
	if chunk == nil {
		return 0
	}
	return chunk.GetBlock(x, y, z)
}

// getBlockIfLoadedOrBoundary is for client movement collision only. It avoids
// lazy chunk loads and treats unknown terrain as a solid boundary until the
// asynchronous chunk streamer installs that chunk.
func (e *Engine) getBlockIfLoadedOrBoundary(x, y, z int32) int32 {
	if !world.ValidBlockCoordinates(x, y, z) {
		return 0
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	dim := e.CurrentDimension
	if dim < 0 || dim >= len(e.DimensionWorlds) {
		return 0
	}
	chunk := e.DimensionWorlds[dim][world.BlockPos{X: x, Y: y, Z: z}.ToChunkPos()]
	if chunk == nil {
		return 1 // stone boundary; this value is solid in every supported registry.
	}
	return chunk.GetBlock(x, y, z)
}

// IsChunkLoadedInDimension reports whether a chunk is already resident in the
// selected dimension without triggering the lazy disk load used by GetChunk.
func (e *Engine) IsChunkLoadedInDimension(dim int, cp world.ChunkPos) bool {
	if e == nil {
		return false
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	return dim >= 0 && dim < len(e.DimensionWorlds) && e.CurrentDimension == dim && e.DimensionWorlds[dim][cp] != nil
}

func (e *Engine) setBlockLocked(x, y, z int32, state int32) {
	if !world.ValidBlockCoordinates(x, y, z) || state < 0 {
		return
	}
	if lava, _, isFluid := inventory.FluidStateProperties(state); isFluid && !lava && e.waterTouchesBlueIceLocked(x, y, z) {
		state = inventory.ItemBrittleIce
	}
	cp := world.BlockPos{X: x, Y: y, Z: z}.ToChunkPos()
	chunk := e.World[cp]
	storage := e.DimensionStorage[e.CurrentDimension]
	if storage == nil && e.CurrentDimension == 0 {
		storage = e.Storage
	}
	if chunk == nil && storage != nil {
		// Tick-owned block changes must never synthesize a blank chunk over a
		// missing or damaged saved chunk. User-facing SetBlock loads outside
		// this lock before reaching the mutation path.
		return
	}
	if chunk == nil {
		chunk = world.NewChunk(cp)
		e.World[cp] = chunk
	}
	oldState := chunk.GetBlock(x, y, z)
	chunk.SetBlock(x, y, z, state)
	pos := world.BlockPos{X: x, Y: y, Z: z}
	e.onCrafterBlockStateChangeLocked(e.CurrentDimension, pos, oldState, state)
	if oldState != state {
		e.notifyObserversOfBlockChangeLocked(pos)
	}
	e.indexRedstoneWireStateLocked(e.CurrentDimension, pos, oldState, state)
	e.indexRedstoneRepeaterStateLocked(e.CurrentDimension, pos, oldState, state)
	e.indexRedstoneTargetStateLocked(e.CurrentDimension, pos, oldState, state)
	e.indexRedstoneComparatorStateLocked(e.CurrentDimension, pos, oldState, state)
	e.indexPistonStateLocked(e.CurrentDimension, pos, state)
	e.indexDaylightDetectorStateLocked(e.CurrentDimension, pos, state)
	e.indexConduitStateLocked(e.CurrentDimension, pos, state)
	if oldState != state && (inventory.IsRedstoneWire(oldState) || inventory.IsRedstoneWire(state) ||
		redstoneSourcePower(oldState) != redstoneSourcePower(state) ||
		inventory.IsRepeaterBlock(oldState) || inventory.IsRepeaterBlock(state) ||
		inventory.IsComparatorBlock(oldState) || inventory.IsComparatorBlock(state)) {
		e.refreshRedstoneLampsAroundLocked(pos)
		e.refreshCopperBulbsAroundLocked(pos)
		e.refreshWoodShelvesAroundLocked(pos)
		e.refreshRedstoneBellsAroundLocked(pos)
	}
	if oldState != state && inventory.IsWoodShelfBlock(state) && !inventory.IsWoodShelfBlock(oldState) {
		e.refreshWoodShelfLocked(pos)
	}
	if oldState != state && inventory.IsCopperBulbState(state) && !inventory.IsCopperBulbState(oldState) {
		e.refreshCopperBulbLocked(pos)
	}
	if oldState != state {
		if _, _, _, isBell := inventory.BellStateProperties(state); isBell {
			e.refreshRedstoneBellLocked(pos)
		}
	}
	if oldState != state {
		if inventory.IsWoodSignBlock(oldState) && !inventory.IsWoodSignBlock(state) {
			e.removeSignBlockEntityLocked(chunk, pos)
		} else if !inventory.IsWoodSignBlock(oldState) && inventory.IsWoodSignBlock(state) {
			e.ensureSignBlockEntityLocked(chunk, pos)
		}
		if inventory.IsColoredBannerBlock(oldState) && !inventory.IsColoredBannerBlock(state) {
			e.removeBannerBlockEntityLocked(chunk, pos)
		}
	}
	if oldState != state && !IsSolidBlock(state) {
		e.removeUnsupportedItemFramesLocked(e.CurrentDimension, pos)
	}
	if oldState != state && inventory.BlockItemForState(oldState) != inventory.BlockItemForState(state) {
		e.refreshRedstoneWireConnectionsLocked(pos)
	}
	e.scheduleFluidAtAndAroundLocked(e.CurrentDimension, pos)
	if dim := e.CurrentDimension; dim >= 0 && dim < len(e.concretePowderTicks) {
		delete(e.concretePowderTicks[dim], pos)
		if inventory.IsConcretePowderBlock(state) {
			e.concretePowderTicks[dim][pos] = struct{}{}
		}
		for _, offset := range [6][3]int32{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}} {
			neighbor := world.BlockPos{X: x + offset[0], Y: y + offset[1], Z: z + offset[2]}
			if inventory.IsConcretePowderBlock(e.getBlockLocked(neighbor.X, neighbor.Y, neighbor.Z)) {
				e.concretePowderTicks[dim][neighbor] = struct{}{}
			}
		}
	}
	if state == inventory.ItemBlueIce {
		e.convertWaterAroundBlueIceLocked(world.BlockPos{X: x, Y: y, Z: z})
	}

	// Broadcast block update event
	select {
	case e.Events <- WorldEvent{
		Type:     "block_update",
		BlockPos: world.BlockPos{X: x, Y: y, Z: z},
		BlockID:  state,
	}:
	default:
	}
}

func (e *Engine) removeUnsupportedItemFramesLocked(dimension int, support world.BlockPos) {
	if dimension < 0 || dimension >= len(e.DimensionWorlds) {
		return
	}
	for facing, offset := range itemFrameFacingOffsets {
		position := world.BlockPos{X: support.X + offset.X, Y: support.Y + offset.Y, Z: support.Z + offset.Z}
		key := ItemFrameKey{Dimension: dimension, Position: position, Facing: uint8(facing)}
		frame, exists := e.itemFrames[key]
		if !exists {
			continue
		}
		delete(e.itemFrames, key)
		if chunks := e.DimensionWorlds[dimension]; chunks != nil {
			if chunk := chunks[position.ToChunkPos()]; chunk != nil {
				chunk.IsDirty = true
				chunk.Revision++
			}
		}
		itemID := int32(inventory.ItemFrame)
		if frame.Painting {
			itemID = inventory.ItemPainting
		} else if frame.Glow {
			itemID = inventory.ItemGlowItemFrame
		}
		center := Vec3{X: float64(position.X) + .5, Y: float64(position.Y) + .5, Z: float64(position.Z) + .5}
		e.spawnItemDropLocked(itemID, 1, center, Vec3{}, 0.2)
		if !frame.Item.IsEmpty() {
			e.spawnItemDropStackLocked(frame.Item, center, Vec3{}, 0.2)
		}
	}
}

func (e *Engine) SetBlock(x, y, z int32, state int32) {
	_ = e.SetBlockChecked(x, y, z, state)
}

// SetBlockChecked writes to a loaded or genuinely absent chunk and reports
// whether the mutation was applied. An unreadable stored chunk is left intact.
func (e *Engine) SetBlockChecked(x, y, z int32, state int32) bool {
	if !world.ValidBlockCoordinates(x, y, z) || state < 0 {
		return false
	}
	dimension := e.GetDimension()
	cp := world.BlockPos{X: x, Y: y, Z: z}.ToChunkPos()
	loaded, err := e.GetChunkInDimensionWithError(dimension, cp)
	if err != nil {
		log.Printf("[World] Refusing block update in unreadable chunk %v (dimension %d): %v", cp, dimension, err)
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.CurrentDimension != dimension || dimension < 0 || dimension >= len(e.DimensionWorlds) {
		return false
	}
	// Loading can release the lock for disk I/O. Never resurrect a retired
	// chunk without its entities or apply the edit to a replacement world.
	if loaded != nil && e.World[cp] != loaded {
		return false
	}
	if e.World[cp] == nil {
		e.World[cp] = world.NewChunk(cp)
	}
	effectiveState := state
	if inventory.IsConcretePowderBlock(state) {
		pos := world.BlockPos{X: x, Y: y, Z: z}
		oldState := e.getBlockLocked(x, y, z)
		if inventory.IsWaterBlock(oldState) {
			effectiveState, _ = inventory.ConcretePowderHardenedBlock(state)
		} else if concreteState, touchesWater := e.concretePowderWaterContactLocked(pos, state); touchesWater {
			effectiveState = concreteState
		}
	}
	e.setBlockLocked(x, y, z, effectiveState)
	if e.World[cp] == nil {
		return false
	}
	actualState := e.World[cp].GetBlock(x, y, z)
	if inventory.BlockItemForState(actualState) != inventory.ItemTrappedChest {
		delete(e.chestViewers, ChestKey{Dimension: dimension, Position: world.BlockPos{X: x, Y: y, Z: z}})
	}
	key := HopperKey{Dimension: dimension, Position: world.BlockPos{X: x, Y: y, Z: z}}
	chestKey := ChestKey{Dimension: dimension, Position: world.BlockPos{X: x, Y: y, Z: z}}
	if inventory.IsContainerBlock(actualState) {
		if e.chests == nil {
			e.chests = make(map[ChestKey]*inventory.ChestBlockEntity)
		}
		if e.chests[chestKey] == nil {
			e.chests[chestKey] = inventory.NewChestBlockEntity()
		}
	}
	if hopperEntityMatchesBlock(actualState) {
		if e.hoppers == nil {
			e.hoppers = make(map[HopperKey]*inventory.HopperBlockEntity)
		}
		if e.hoppers[key] == nil {
			e.hoppers[key] = inventory.NewHopperBlockEntity()
		}
	}
	if actualState == effectiveState {
		return true
	}
	if requestedFacing, requestedAttachment, _, requestedBell := inventory.BellStateProperties(effectiveState); requestedBell {
		if actualFacing, actualAttachment, _, actualBell := inventory.BellStateProperties(actualState); actualBell &&
			actualFacing == requestedFacing && actualAttachment == requestedAttachment {
			return true
		}
	}
	if inventory.IsRedstoneWire(actualState) && inventory.IsRedstoneWire(effectiveState) {
		return true
	}
	_, _, isFluid := inventory.FluidStateProperties(effectiveState)
	return isFluid && actualState == inventory.ItemBrittleIce
}

// UnloadChunk purges a distant chunk from active simulation, saving it to disk if dirty.
func (e *Engine) UnloadChunk(pos world.ChunkPos) error {
	return e.UnloadChunkInDimension(e.GetDimension(), pos)
}

func (e *Engine) UnloadChunkInDimension(dim int, pos world.ChunkPos) error {
	return e.unloadChunkInDimensionWithWriter(dim, pos, func(storage *world.SaveManager, snapshot *world.Chunk) error {
		return storage.SaveChunk(snapshot)
	})
}

func (e *Engine) unloadChunkInDimensionWithWriter(dim int, pos world.ChunkPos, writeChunk func(*world.SaveManager, *world.Chunk) error) error {
	e.saveMu.Lock()
	defer e.saveMu.Unlock()
	e.mobMu.Lock()
	mobLocked := true
	defer func() {
		if mobLocked {
			e.mobMu.Unlock()
		}
	}()
	// A tick publishes its failure before releasing mobMu. Never snapshot
	// partial changes through the stream worker after a tick has failed.
	if e.tickFailed.Load() {
		return ErrSimulationTickPanicked
	}
	e.mu.Lock()
	if dim < 0 || dim >= len(e.DimensionWorlds) {
		e.mu.Unlock()
		return nil
	}
	chunks := e.DimensionWorlds[dim]
	if chunk, exists := chunks[pos]; exists {
		for _, mob := range e.Mobs {
			if mob != nil && mob.Dimension == dim && mobBlockPos(mob.Position).ToChunkPos() == pos && chunk != nil {
				chunk.IsDirty = true
			}
		}
		storage := e.DimensionStorage[dim]
		if storage == nil && dim == 0 {
			storage = e.Storage
		}
		if chunk != nil && chunk.IsDirty {
			if storage == nil {
				e.mu.Unlock()
				return nil
			}
			revision := chunk.Revision
			snapshot := chunk.Clone()
			if err := e.syncFurnaceBlockEntitiesLocked(dim, snapshot); err != nil {
				e.mu.Unlock()
				return fmt.Errorf("snapshot furnace block entities for chunk %v: %w", pos, err)
			}
			if err := e.syncHopperBlockEntitiesLocked(dim, snapshot); err != nil {
				e.mu.Unlock()
				return fmt.Errorf("snapshot hopper block entities for chunk %v: %w", pos, err)
			}
			if err := e.syncCrafterBlockEntitiesLocked(dim, snapshot); err != nil {
				e.mu.Unlock()
				return fmt.Errorf("snapshot crafter block entities for chunk %v: %w", pos, err)
			}
			if err := e.syncChestBlockEntitiesLocked(dim, snapshot); err != nil {
				e.mu.Unlock()
				return fmt.Errorf("snapshot chest block entities for chunk %v: %w", pos, err)
			}
			if err := e.syncCampfireBlockEntitiesLocked(dim, snapshot); err != nil {
				e.mu.Unlock()
				return fmt.Errorf("snapshot campfire block entities for chunk %v: %w", pos, err)
			}
			if err := e.syncItemFrameEntitiesLocked(dim, snapshot); err != nil {
				e.mu.Unlock()
				return fmt.Errorf("snapshot item frame entities for chunk %v: %w", pos, err)
			}
			if err := e.syncItemDropEntitiesLocked(dim, snapshot); err != nil {
				e.mu.Unlock()
				return fmt.Errorf("snapshot item entities for chunk %v: %w", pos, err)
			}
			if err := e.syncMobEntitiesLocked(dim, snapshot); err != nil {
				e.mu.Unlock()
				return fmt.Errorf("snapshot mob entities for chunk %v: %w", pos, err)
			}
			unloadingKey := chunkRuntimeKey{Dimension: dim, Position: pos}
			if e.unloadingChunks == nil {
				e.unloadingChunks = make(map[chunkRuntimeKey]struct{})
			}
			e.unloadingChunks[unloadingKey] = struct{}{}
			e.mu.Unlock()
			e.mobMu.Unlock()
			mobLocked = false
			saveErr := func() (writeErr error) {
				defer func() {
					if recovered := recover(); recovered != nil {
						writeErr = fmt.Errorf("chunk writer panicked: %v\n%s", recovered, debug.Stack())
					}
				}()
				return writeChunk(storage, snapshot)
			}()
			e.mobMu.Lock()
			mobLocked = true
			e.mu.Lock()
			delete(e.unloadingChunks, unloadingKey)
			if e.tickFailed.Load() {
				e.mu.Unlock()
				return errors.Join(saveErr, ErrSimulationTickPanicked)
			}
			if saveErr != nil {
				e.mu.Unlock()
				return saveErr
			}
			if chunks[pos] != chunk || chunk.Revision != revision {
				e.mu.Unlock()
				return fmt.Errorf("chunk %v changed while being saved; keeping it loaded", pos)
			}
			chunk.IsDirty = false
		}
		for id, drop := range e.ItemDrops {
			if drop != nil && drop.Dimension == dim && itemDropBlockPos(drop.Position).ToChunkPos() == pos {
				delete(e.ItemDrops, id)
			}
		}
		for id, mob := range e.Mobs {
			if mob != nil && mob.Dimension == dim && mobBlockPos(mob.Position).ToChunkPos() == pos {
				delete(e.Mobs, id)
			}
		}
		delete(chunks, pos)
		e.clearRedstoneChunkLocked(dim, pos)
		for key := range e.furnaces {
			if key.Dimension == dim && key.Position.ToChunkPos() == pos {
				delete(e.furnaces, key)
			}
		}
		for key := range e.campfires {
			if key.Dimension == dim && key.Position.ToChunkPos() == pos {
				delete(e.campfires, key)
			}
		}
		for key := range e.hoppers {
			if key.Dimension == dim && key.Position.ToChunkPos() == pos {
				delete(e.hoppers, key)
			}
		}
		for key := range e.crafters {
			if key.Dimension == dim && key.Position.ToChunkPos() == pos {
				delete(e.crafters, key)
			}
		}
		for key := range e.itemFrames {
			if key.Dimension == dim && key.Position.ToChunkPos() == pos {
				delete(e.itemFrames, key)
			}
		}
		for key := range e.chests {
			if key.Dimension == dim && key.Position.ToChunkPos() == pos {
				delete(e.chests, key)
			}
		}
		for key := range e.vaultStateTicks {
			if key.Dimension == dim && key.Position.ToChunkPos() == pos {
				delete(e.vaultStateTicks, key)
			}
		}
	}
	e.mu.Unlock()
	return nil
}

// BreakBlockWithTool processes player mining using held tool, enforcing authentic harvest requirements and tool wear.
func (e *Engine) BreakBlockWithTool(playerID int32, pos world.BlockPos, toolID int32) (int32, bool) {
	return e.BreakBlockWithToolStack(playerID, pos, inventory.ItemStack{ItemID: toolID, Count: 1})
}

// BreakBlockWithToolStack mines a block using the held item ID and its
// enchantment components. The stack is read-only; durability is applied to the
// authoritative inventory slot after the block action completes.
func (e *Engine) BreakBlockWithToolStack(playerID int32, pos world.BlockPos, tool inventory.ItemStack) (int32, bool) {
	toolID := tool.ItemID
	origBlock := e.GetBlock(pos.X, pos.Y, pos.Z)
	bannerComponents := e.bannerItemComponentsAt(pos, origBlock)
	if origBlock == inventory.ItemFlowerPot || inventory.IsPottedPlantBlock(origBlock) {
		if e.breakFlowerPot(playerID, pos, origBlock) {
			return inventory.ItemFlowerPot, true
		}
		return inventory.ItemAir, false
	}
	composterLevel, isMatureComposter := inventory.ComposterStateProperties(origBlock)
	isMatureComposter = isMatureComposter && composterLevel == 8
	if inventory.IsCocoaPod(origBlock) {
		return e.breakCocoaPod(playerID, pos, origBlock, false)
	}
	if inventory.IsCrop(origBlock) {
		return e.breakCropBlockWithTool(playerID, pos, origBlock, false, tool)
	}
	if origBlock == 0 || origBlock == 7 { // Air or Bedrock cannot be mined
		return 0, false
	}

	removedState := int32(0)
	if inventory.IsSeagrass(origBlock) || inventory.IsKelp(origBlock) {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, waterlogged, ok := inventory.SeaPickleStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, _, waterlogged, ok := inventory.LanternStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, waterlogged, ok := inventory.GlowLichenStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, waterlogged, ok := inventory.SculkVeinStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, waterlogged, ok := inventory.BigDripleafStemStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, _, waterlogged, ok := inventory.BigDripleafHeadStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, _, _, waterlogged, ok := inventory.SmallDripleafStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, _, _, _, waterlogged, ok := inventory.SignStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, _, waterlogged, ok := inventory.WallHangingSignStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, _, _, waterlogged, ok := inventory.HangingSignStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, _, waterlogged, ok := inventory.ScaffoldingStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, _, waterlogged, ok := inventory.BarrelWaterloggedStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, removedState) {
		return 0, false
	}
	e.giveScaffoldingDrops(playerID, e.updateScaffoldingNetwork(pos), false)
	e.releaseSilverfishFromInfestedBlock(playerID, pos, origBlock)
	for _, drop := range e.removeUnsupportedSigns(pos) {
		e.mu.Lock()
		e.spawnItemDropLocked(drop.itemID, 1, Vec3{X: float64(drop.position.X) + 0.5, Y: float64(drop.position.Y) + 0.5, Z: float64(drop.position.Z) + 0.5}, Vec3{Y: 0.18}, 0.2)
		e.mu.Unlock()
	}
	e.removeUnsupportedLevers(pos)
	e.removeUnsupportedBells(pos, playerID, false)
	e.removeUnsupportedRedstoneWire(pos)
	e.removeUnsupportedRepeaters(pos)
	if count := e.removeUnsupportedPointedDripstone(pos); count > 0 {
		e.mu.Lock()
		e.spawnItemDropLocked(inventory.ItemPointedDripstone, count, Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 0.5, Z: float64(pos.Z) + 0.5}, Vec3{Y: 0.18}, 0.2)
		e.mu.Unlock()
	}
	if count := e.removeUnsupportedSulfurSpike(pos); count > 0 {
		e.mu.Lock()
		e.spawnItemDropLocked(inventory.ItemSulfurSpike, count, Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 0.5, Z: float64(pos.Z) + 0.5}, Vec3{Y: 0.18}, 0.2)
		e.mu.Unlock()
	}
	if count := e.removeUnsupportedIcicle(pos); count > 0 {
		e.mu.Lock()
		e.spawnItemDropLocked(inventory.ItemIcicle, count, Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 0.5, Z: float64(pos.Z) + 0.5}, Vec3{Y: 0.18}, 0.2)
		e.mu.Unlock()
	}
	e.removeBambooAbove(pos)
	e.removeKelpAbove(playerID, pos, false)
	for _, drop := range e.removeUnsupportedAmethystBuds(pos) {
		e.mu.Lock()
		e.spawnItemDropLocked(drop.itemID, drop.count, Vec3{X: float64(drop.pos.X) + 0.5, Y: float64(drop.pos.Y) + 0.5, Z: float64(drop.pos.Z) + 0.5}, Vec3{Y: 0.18}, 0.2)
		e.mu.Unlock()
	}
	for _, crystal := range e.removeUnsupportedIceCrystals(pos) {
		e.mu.Lock()
		e.spawnItemDropLocked(inventory.ItemIceCrystal, 1, Vec3{X: float64(crystal.X) + 0.5, Y: float64(crystal.Y) + 0.5, Z: float64(crystal.Z) + 0.5}, Vec3{Y: 0.18}, 0.2)
		e.mu.Unlock()
	}
	e.removeUnsupportedGlowLichen(pos)
	e.removeUnsupportedSculkVein(pos)
	e.removeUnsupportedSnowLayer(pos)
	e.removeUnsupportedVine(pos)
	e.removeUnsupportedNetherVines(pos)
	e.removeUnsupportedCaveVines(pos)
	if lantern := e.removeUnsupportedLantern(pos); lantern != 0 {
		e.mu.Lock()
		e.spawnItemDropLocked(lantern, 1, Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 0.5, Z: float64(pos.Z) + 0.5}, Vec3{Y: 0.18}, 0.2)
		e.mu.Unlock()
	}
	if pickle, count := e.removeUnsupportedSeaPickleAbove(pos); count > 0 {
		e.mu.Lock()
		e.spawnItemDropLocked(pickle, count, Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 1.1, Z: float64(pos.Z) + 0.5}, Vec3{Y: 0.18}, 0.2)
		e.mu.Unlock()
	}
	if plant := e.removeUnsupportedCeilingPlantBelow(pos); plant != 0 {
		e.mu.Lock()
		e.spawnItemDropLocked(plant, 1, Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) - 0.1, Z: float64(pos.Z) + 0.5}, Vec3{Y: 0.18}, 0.2)
		e.mu.Unlock()
	}
	e.removeUnsupportedCocoaPods(playerID, pos, false)
	e.removeTallFlowerOtherHalf(pos, origBlock)
	e.removeSmallDripleafOtherHalf(pos, origBlock)
	e.removeBigDripleafOtherParts(pos, origBlock)
	e.removeBedOtherHalf(pos, origBlock)
	for _, drop := range e.removeUnsupportedShelfMushrooms(pos) {
		e.mu.Lock()
		e.spawnItemDropLocked(drop.itemID, drop.count, Vec3{X: float64(drop.pos.X) + 0.5, Y: float64(drop.pos.Y) + 0.5, Z: float64(drop.pos.Z) + 0.5}, Vec3{Y: 0.18}, 0.2)
		e.mu.Unlock()
	}
	if unsupportedBed := e.removeUnsupportedBedAbove(pos); unsupportedBed != 0 {
		e.mu.Lock()
		e.spawnItemDropLocked(unsupportedBed, 1, Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 1.1, Z: float64(pos.Z) + 0.5}, Vec3{Y: 0.18}, 0.2)
		e.mu.Unlock()
	}
	if carpet := e.removeUnsupportedCarpetAbove(pos); carpet != 0 {
		e.mu.Lock()
		e.spawnItemDropLocked(carpet, 1, Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 1.1, Z: float64(pos.Z) + 0.5}, Vec3{Y: 0.18}, 0.2)
		e.mu.Unlock()
	}
	if flower := e.removeUnsupportedFlowerAbove(pos); flower != 0 {
		e.mu.Lock()
		e.spawnItemDropLocked(flower, 1, Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 1.1, Z: float64(pos.Z) + 0.5}, Vec3{Y: 0.18}, 0.2)
		e.mu.Unlock()
	}
	if torch := e.removeUnsupportedTorchAbove(pos); torch != 0 {
		e.mu.Lock()
		e.spawnItemDropLocked(torch, 1, Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 1.1, Z: float64(pos.Z) + 0.5}, Vec3{Y: 0.18}, 0.2)
		e.mu.Unlock()
	}
	e.removeUnsupportedFarmlandAbove(playerID, pos, false)
	e.removeUnsupportedCropAbove(playerID, pos, false)
	e.revertUnsupportedDirtPath(pos)
	e.removeWoodDoorOtherHalf(pos, origBlock)
	if inventory.IsFurnaceBlock(origBlock) {
		e.mu.Lock()
		key := FurnaceKey{Dimension: e.CurrentDimension, Position: pos}
		if f, ok := e.furnaces[key]; ok && f != nil {
			dropPos := Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 0.5, Z: float64(pos.Z) + 0.5}
			if !f.InputSlot.IsEmpty() {
				e.spawnItemDropLocked(f.InputSlot.ItemID, f.InputSlot.Count, dropPos, Vec3{Y: 0.1}, 0.2)
			}
			if !f.FuelSlot.IsEmpty() {
				e.spawnItemDropLocked(f.FuelSlot.ItemID, f.FuelSlot.Count, dropPos, Vec3{Y: 0.1}, 0.2)
			}
			if !f.OutputSlot.IsEmpty() {
				e.spawnItemDropLocked(f.OutputSlot.ItemID, f.OutputSlot.Count, dropPos, Vec3{Y: 0.1}, 0.2)
			}
			delete(e.furnaces, key)
		}
		e.mu.Unlock()
	}
	if origBlock == inventory.ItemBrewingStand {
		e.mu.Lock()
		key := FurnaceKey{Dimension: e.CurrentDimension, Position: pos}
		if stand := e.brewingStands[key]; stand != nil {
			dropPos := Vec3{X: float64(pos.X) + .5, Y: float64(pos.Y) + .5, Z: float64(pos.Z) + .5}
			for _, bottle := range stand.BottleSlots {
				if !bottle.IsEmpty() {
					e.spawnItemDropStackLocked(bottle, dropPos, Vec3{Y: .1}, .2)
				}
			}
			if !stand.Ingredient.IsEmpty() {
				e.spawnItemDropStackLocked(stand.Ingredient, dropPos, Vec3{Y: .1}, .2)
			}
			delete(e.brewingStands, key)
		}
		e.mu.Unlock()
	}
	if inventory.IsCampfireState(origBlock) {
		e.mu.Lock()
		key := FurnaceKey{Dimension: e.CurrentDimension, Position: pos}
		if campfire := e.campfires[key]; campfire != nil {
			dropPos := Vec3{X: float64(pos.X) + .5, Y: float64(pos.Y) + .5, Z: float64(pos.Z) + .5}
			for _, slot := range campfire.Slots {
				if !slot.Input.IsEmpty() {
					e.spawnItemDropStackLocked(slot.Input, dropPos, Vec3{Y: .1}, .2)
				}
			}
			delete(e.campfires, key)
		}
		e.mu.Unlock()
	}
	if inventory.IsHopperState(origBlock) || origBlock == inventory.ItemHopper {
		e.mu.Lock()
		key := HopperKey{Dimension: e.CurrentDimension, Position: pos}
		if hopper := e.hoppers[key]; hopper != nil {
			dropPos := Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 0.5, Z: float64(pos.Z) + 0.5}
			for _, stack := range hopper.Slots {
				if !stack.IsEmpty() {
					e.spawnItemDropStackLocked(stack, dropPos, Vec3{Y: 0.1}, 0.2)
				}
			}
			delete(e.hoppers, key)
		}
		e.mu.Unlock()
	}
	if inventory.IsContainerBlock(origBlock) {
		e.mu.Lock()
		e.dropChestContentsLocked(e.CurrentDimension, pos)
		e.mu.Unlock()
	}

	canHarvest := inventory.CanHarvestBlock(toolID, origBlock)
	var dropItem int32
	if inventory.IsExtendedLeaves(origBlock) {
		if hasSilkTouch(tool) {
			canHarvest = true
			dropItem = origBlock
		} else if toolID == inventory.ItemShears {
			canHarvest = true
			dropItem = origBlock
		} else {
			e.mu.Lock()
			denominator := leafSaplingDropDenominator(origBlock, itemEnchantmentLevel(tool, "minecraft:fortune"))
			canHarvest = e.nextRandomTickValueLocked()%uint64(denominator) == 0
			e.mu.Unlock()
			dropItem = inventory.LeafSaplingDropID(origBlock)
		}
	}

	if canHarvest {
		// Determine drop item
		silkTouchDrop := false
		if !inventory.IsExtendedLeaves(origBlock) {
			dropItem = inventory.BlockItemForState(origBlock)
		}
		switch origBlock {
		case 1, 4: // Stone, Cobblestone -> Cobblestone
			dropItem = inventory.ItemCobblestone
		case 2, 3: // Grass, Dirt -> Dirt
			dropItem = inventory.ItemDirt
		case 5: // Oak Planks
			dropItem = inventory.ItemOakPlanks
		case 17: // Oak Log
			dropItem = inventory.ItemOakLog
		case 16: // Coal Ore -> Coal
			dropItem = inventory.ItemCoal
		case 14: // Gold Ore -> Raw Gold
			dropItem = inventory.ItemRawGold
		case 15: // Iron Ore -> Raw Iron
			dropItem = inventory.ItemRawIron
		case 56: // Diamond Ore -> Diamond
			dropItem = inventory.ItemDiamond
		case 73: // Redstone Ore -> Redstone Dust
			dropItem = 331
		case 74: // Lapis Ore -> Lapis Lazuli
			dropItem = inventory.ItemLapisLazuli
		case 129: // Emerald Ore -> Emerald
			dropItem = inventory.ItemEmerald
		case inventory.ItemGlowstoneBlock:
			dropItem = inventory.ItemGlowstoneDust
		case inventory.ItemMelon:
			dropItem = inventory.ItemMelonSlice
		case inventory.ItemSeaLantern:
			dropItem = inventory.ItemPrismarineCrystals
		case 58: // Crafting Table
			dropItem = inventory.ItemCraftingTable
		case 61, 62: // Furnace, Lit Furnace -> drops Furnace (61)
			dropItem = inventory.ItemFurnace
		case 31: // Tall Grass -> Wheat Seeds
			dropItem = 295
		case inventory.ItemCobweb:
			dropItem = inventory.ItemAir
			if toolID == inventory.ItemShears {
				dropItem = inventory.ItemCobweb
			} else if inventory.IsSwordItem(toolID) {
				dropItem = inventory.ItemString
			}
		case 37, 38, 45, 49, 50, 87, 121, 150:
			dropItem = origBlock
		}
		if inventory.IsFarmland(origBlock) {
			dropItem = inventory.ItemDirt
		}
		if definition, ok := inventory.ExtendedBlockByID(inventory.BlockItemForState(origBlock)); ok && !inventory.IsExtendedLeaves(origBlock) {
			if definition.DropsNothing {
				dropItem = inventory.ItemAir
			} else if definition.DropRuntimeID != 0 {
				dropItem = definition.DropRuntimeID
			}
			if definition.DropsOnlyWithShears && toolID != inventory.ItemShears {
				dropItem = inventory.ItemAir
			}
		}
		if inventory.IsGlowLichenBlock(origBlock) {
			dropItem = inventory.ItemAir
			if toolID == inventory.ItemShears {
				dropItem = inventory.ItemGlowLichen
			}
		}
		if inventory.IsVineBlock(origBlock) {
			dropItem = inventory.ItemAir
			if toolID == inventory.ItemShears {
				dropItem = inventory.ItemVines
			}
		}
		if inventory.IsSnowLayerBlock(origBlock) {
			dropItem = inventory.ItemAir
			if tool, isTool := inventory.GetToolProperties(toolID); isTool && tool.Type == inventory.ToolShovel {
				dropItem = inventory.ItemSnowball
			}
		}
		if inventory.IsGiantMushroomCapBlock(origBlock) && toolID == inventory.ItemShears {
			dropItem = origBlock
		}
		if origBlock == inventory.ItemMushroomStem && toolID == inventory.ItemShears {
			dropItem = origBlock
		}
		if inventory.IsTallGrassOrLargeFern(inventory.BlockItemForState(origBlock)) {
			dropItem = e.tallGrassDrop(inventory.BlockItemForState(origBlock), toolID)
		}
		if inventory.IsCaveVines(origBlock) {
			_, hasBerries, _ := inventory.CaveVinesStateProperties(origBlock)
			dropItem = inventory.ItemAir
			if hasBerries {
				dropItem = inventory.ItemGlowBerries
			}
		}
		// Glass and ordinary ice only drop when mined with Silk Touch. Keep
		// these defaults explicit so the generic block-item fallback cannot
		// accidentally turn them into obtainable blocks.
		blockItem := inventory.BlockItemForState(origBlock)
		if blockItem == inventory.ItemGlass || blockItem == inventory.ItemIce {
			dropItem = inventory.ItemAir
		}
		if blockItem == 13 && !hasSilkTouch(tool) { // Gravel
			fortuneLevel := itemEnchantmentLevel(tool, "minecraft:fortune")
			e.mu.Lock()
			gravelRoll := e.nextRandomTickValueLocked()
			e.mu.Unlock()
			dropItem = blockItem
			if gravelDropsFlint(fortuneLevel, gravelRoll) {
				dropItem = inventory.ItemFlint
			}
		}
		if hasSilkTouch(tool) {
			if silkDrop, ok := silkTouchBlockDrop(origBlock); ok {
				dropItem = silkDrop
				silkTouchDrop = true
			}
		}

		if dropItem != inventory.ItemAir {
			dropPos := Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 0.5, Z: float64(pos.Z) + 0.5}
			fortuneLevel := itemEnchantmentLevel(tool, "minecraft:fortune")
			dropCount := 1
			if silkTouchDrop {
				dropCount = 1
			} else if fortuneLevel > 0 && fortuneUsesDiscreteBlockDrops(origBlock) {
				e.mu.Lock()
				fortuneRoll := e.nextRandomTickValueLocked()
				e.mu.Unlock()
				dropCount, _ = fortuneDiscreteBlockDrop(origBlock, fortuneLevel, fortuneRoll)
			} else {
				dropCount = e.rollBlockDropCount(origBlock)
				if fortuneLevel > 0 && fortuneAffectsBlock(origBlock) {
					e.mu.Lock()
					fortuneRoll := e.nextRandomTickValueLocked()
					e.mu.Unlock()
					dropCount *= fortuneDropMultiplier(fortuneLevel, fortuneRoll)
				}
			}
			if inventory.IsTallGrassOrLargeFern(inventory.BlockItemForState(origBlock)) {
				// Their seed drop is selected separately; their block definition has
				// no fixed drop count, so the random seed was otherwise spawned at 0.
				dropCount = 1
			}
			if inventory.IsGiantMushroomCapBlock(origBlock) && toolID == inventory.ItemShears {
				dropCount = 1
			}
			if origBlock == inventory.ItemMushroomStem && toolID == inventory.ItemShears {
				dropCount = 1
			}
			if _, candleCount, _, isCandle := inventory.CandleStateProperties(origBlock); isCandle {
				dropCount = candleCount
			}
			if inventory.IsGlowLichenBlock(origBlock) && toolID == inventory.ItemShears {
				dropCount = 1
			}
			if inventory.IsSnowLayerBlock(origBlock) {
				layers, _ := inventory.SnowLayerStateProperties(origBlock)
				dropCount = layers
			}
			if inventory.IsVineBlock(origBlock) && toolID == inventory.ItemShears {
				dropCount = 1
			}
			if dropCount > 0 {
				e.mu.Lock()
				if inventory.IsColoredBannerItem(dropItem) && bannerComponents != nil {
					e.spawnItemDropStackLocked(inventory.ItemStack{ItemID: dropItem, Count: dropCount, Components: bannerComponents}, dropPos, Vec3{X: 0, Y: 0.18, Z: 0}, 0.4)
				} else {
					e.spawnItemDropLocked(dropItem, dropCount, dropPos, Vec3{X: 0, Y: 0.18, Z: 0}, 0.4)
				}
				e.mu.Unlock()
			}
		}
		if isMatureComposter {
			e.mu.Lock()
			e.spawnItemDropLocked(inventory.ItemBoneMeal, 1,
				Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 0.5, Z: float64(pos.Z) + 0.5}, Vec3{Y: 0.18}, 0.4)
			e.mu.Unlock()
		}
	}
	if inventory.IsExtendedLeaves(origBlock) && !hasSilkTouch(tool) && toolID != inventory.ItemShears {
		e.spawnLeafFortuneBonusDrops(origBlock, itemEnchantmentLevel(tool, "minecraft:fortune"),
			Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 0.5, Z: float64(pos.Z) + 0.5})
	}

	// Apply tool durability loss if player used a tool
	e.mu.Lock()
	if p, ok := e.Players[playerID]; ok && p.Inventory != nil {
		slot := p.Inventory.SelectedHotbar
		if slot >= 0 && slot < len(p.Inventory.Slots) {
			item := &p.Inventory.Slots[slot]
			if !item.IsEmpty() {
				inventory.ApplyToolWear(item)
			}
		}
	}
	e.mu.Unlock()

	return dropItem, canHarvest
}

func hasSilkTouch(stack inventory.ItemStack) bool {
	return itemEnchantmentLevel(stack, "minecraft:silk_touch") > 0
}

func itemEnchantmentLevel(stack inventory.ItemStack, enchantment string) int {
	if stack.IsEmpty() || stack.Components == nil {
		return 0
	}
	enchantments, ok := stack.Components.Get("minecraft:enchantments").(*nbt.CompoundTag)
	if !ok {
		return 0
	}
	levels, ok := enchantments.Get("levels").(*nbt.CompoundTag)
	if !ok {
		return 0
	}
	switch value := levels.Get(enchantment).(type) {
	case *nbt.ByteTag:
		return max(0, int(value.Value))
	case *nbt.ShortTag:
		return max(0, int(value.Value))
	case *nbt.IntTag:
		return max(0, int(value.Value))
	case *nbt.LongTag:
		if value.Value <= 0 {
			return 0
		}
		return min(3, int(value.Value))
	default:
		return 0
	}
}

func fortuneAffectsBlock(blockState int32) bool {
	blockID := inventory.BlockItemForState(blockState)
	if definition, ok := inventory.ExtendedBlockByID(blockID); ok && strings.HasSuffix(definition.Name, "_ore") {
		return true
	}
	switch blockID {
	case 14, 15, 16, 56, 73, 74, 129:
		return true
	default:
		return false
	}
}

func fortuneUsesDiscreteBlockDrops(blockState int32) bool {
	switch inventory.BlockItemForState(blockState) {
	case inventory.ItemGlowstoneBlock, inventory.ItemMelon, inventory.ItemSeaLantern:
		return true
	default:
		return false
	}
}

func fortuneDiscreteBlockDrop(blockState int32, level int, roll uint64) (int, bool) {
	level = min(max(level, 0), 3)
	minCount, maxCount, capCount := 0, 0, 0
	switch inventory.BlockItemForState(blockState) {
	case inventory.ItemGlowstoneBlock:
		minCount, maxCount, capCount = 2, 4+level, 4
	case inventory.ItemMelon:
		minCount, maxCount, capCount = 3, 7+level, 9
	case inventory.ItemSeaLantern:
		minCount, maxCount, capCount = 2, 3+level, 5
	default:
		return 0, false
	}
	count := minCount + int(roll%uint64(maxCount-minCount+1))
	return min(count, capCount), true
}

func fortuneDropMultiplier(level int, roll uint64) int {
	level = min(max(level, 0), 3)
	if level == 0 {
		return 1
	}
	return max(1, int(roll%uint64(level+2)))
}

func leafSaplingDropDenominator(blockState int32, fortuneLevel int) int {
	fortuneLevel = min(max(fortuneLevel, 0), 3)
	denominators := [...]int{20, 16, 12, 10}
	if strings.HasSuffix(leafBlockName(blockState), "jungle_leaves") {
		denominators = [...]int{40, 36, 32, 24}
	}
	return denominators[fortuneLevel]
}

func leafBlockName(blockState int32) string {
	switch inventory.BlockItemForState(blockState) {
	case 18:
		return "minecraft:oak_leaves"
	case 21:
		return "minecraft:birch_leaves"
	case 23:
		return "minecraft:spruce_leaves"
	default:
		if definition, ok := inventory.ExtendedBlockByID(inventory.BlockItemForState(blockState)); ok {
			return definition.Name
		}
		return ""
	}
}

func leafStickDropDenominator(fortuneLevel int) int {
	return [...]int{50, 45, 40, 30}[min(max(fortuneLevel, 0), 3)]
}

func leafAppleDropDenominator(fortuneLevel int) int {
	return [...]int{200, 180, 160, 120}[min(max(fortuneLevel, 0), 3)]
}

func (e *Engine) spawnLeafFortuneBonusDrops(blockState int32, fortuneLevel int, pos Vec3) {
	name := leafBlockName(blockState)
	if name == "" {
		return
	}
	e.mu.Lock()
	if e.nextRandomTickValueLocked()%uint64(leafStickDropDenominator(fortuneLevel)) == 0 {
		count := 1 + int(e.nextRandomTickValueLocked()%2)
		e.spawnItemDropLocked(inventory.ItemStick, count, pos, Vec3{Y: 0.18}, 0.4)
	}
	if name == "minecraft:oak_leaves" || name == "minecraft:dark_oak_leaves" {
		if e.nextRandomTickValueLocked()%uint64(leafAppleDropDenominator(fortuneLevel)) == 0 {
			e.spawnItemDropLocked(inventory.ItemApple, 1, pos, Vec3{Y: 0.18}, 0.4)
		}
	}
	e.mu.Unlock()
}

func gravelDropsFlint(level int, roll uint64) bool {
	level = min(max(level, 0), 3)
	switch level {
	case 3:
		return true
	case 2:
		return roll%4 == 0
	case 1:
		return roll%7 == 0
	default:
		return roll%10 == 0
	}
}

// silkTouchBlockDrop returns the block item preserved by Silk Touch for the
// legacy and modern blocks whose ordinary mining drop is a different item or
// nothing. The caller is responsible for checking tool harvest eligibility.
func silkTouchBlockDrop(blockState int32) (int32, bool) {
	blockID := inventory.BlockItemForState(blockState)
	switch {
	case inventory.IsExtendedLeaves(blockState):
		return blockID, true
	case inventory.IsBrittleIce(blockState):
		return inventory.ItemBrittleIce, true
	case inventory.IsSculkVeinBlock(blockState):
		return inventory.ItemSculkVein, true
	}
	if definition, ok := inventory.ExtendedBlockByID(blockID); ok &&
		(strings.HasSuffix(definition.Name, "_ore") || definition.Name == "minecraft:ancient_debris") {
		return blockID, true
	}
	switch blockID {
	case inventory.ItemStone,
		inventory.ItemGrass,
		inventory.ItemGlass,
		inventory.ItemIce,
		inventory.ItemCobweb,
		inventory.ItemGlowLichen,
		inventory.ItemVines,
		inventory.ItemGlowstoneBlock,
		inventory.ItemMelon,
		inventory.ItemSeaLantern,
		16,  // Coal ore
		14,  // Gold ore
		15,  // Iron ore
		56,  // Diamond ore
		73,  // Redstone ore
		74,  // Lapis lazuli ore
		129: // Emerald ore
		return blockID, true
	default:
		return 0, false
	}
}

// removeBambooAbove applies bamboo's connected-stalk break behavior after a
// segment is mined. The caller must not hold Engine.mu.
func (e *Engine) removeBambooAbove(pos world.BlockPos) {
	for y := pos.Y + 1; y <= world.MaxWorldY; y++ {
		if !inventory.IsBambooBlock(e.GetBlock(pos.X, y, pos.Z)) {
			return
		}
		if !e.SetBlockChecked(pos.X, y, pos.Z, inventory.ItemAir) {
			return
		}
		e.mu.Lock()
		e.spawnItemDropLocked(inventory.ItemBamboo, 1,
			Vec3{X: float64(pos.X) + 0.5, Y: float64(y) + 0.5, Z: float64(pos.Z) + 0.5}, Vec3{Y: 0.18}, 0.2)
		e.mu.Unlock()
	}
}

// removeKelpAbove removes the rest of a kelp stalk when a segment is mined.
// Kelp occupies source water, so each removed segment restores that water.
// The caller selects whether the dropped kelp goes directly to the player or
// enters the world as a physical item entity.
func (e *Engine) removeKelpAbove(playerID int32, pos world.BlockPos, collect bool) {
	for y := pos.Y + 1; y <= world.MaxWorldY; y++ {
		if !inventory.IsKelp(e.GetBlock(pos.X, y, pos.Z)) {
			return
		}
		above := world.BlockPos{X: pos.X, Y: y, Z: pos.Z}
		if !e.SetBlockChecked(pos.X, y, pos.Z, inventory.FluidBlockState(false, 0)) {
			return
		}
		e.mu.Lock()
		if collect {
			e.giveItemOrDropLocked(playerID, inventory.ItemKelp, 1, above)
		} else {
			e.spawnItemDropLocked(inventory.ItemKelp, 1,
				Vec3{X: float64(pos.X) + 0.5, Y: float64(y) + 0.5, Z: float64(pos.Z) + 0.5}, Vec3{Y: 0.18}, 0.2)
		}
		e.mu.Unlock()
	}
}

// BreakBlock processes player mining, updates block to Air, and adds dropped item to inventory.
func (e *Engine) BreakBlock(playerID int32, pos world.BlockPos) int32 {
	origBlock := e.GetBlock(pos.X, pos.Y, pos.Z)
	bannerComponents := e.bannerItemComponentsAt(pos, origBlock)
	if origBlock == inventory.ItemFlowerPot || inventory.IsPottedPlantBlock(origBlock) {
		if e.breakFlowerPot(playerID, pos, origBlock) {
			return inventory.ItemFlowerPot
		}
		return inventory.ItemAir
	}
	composterLevel, isMatureComposter := inventory.ComposterStateProperties(origBlock)
	isMatureComposter = isMatureComposter && composterLevel == 8
	if inventory.IsCocoaPod(origBlock) {
		itemID, _ := e.breakCocoaPod(playerID, pos, origBlock, true)
		return itemID
	}
	if inventory.IsCrop(origBlock) {
		itemID, _ := e.breakCropBlock(playerID, pos, origBlock, true)
		return itemID
	}
	if origBlock == 0 || origBlock == 7 {
		return 0
	}

	removedState := int32(0)
	if inventory.IsSeagrass(origBlock) || inventory.IsKelp(origBlock) {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, waterlogged, ok := inventory.SeaPickleStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, _, waterlogged, ok := inventory.LanternStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, waterlogged, ok := inventory.GlowLichenStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, waterlogged, ok := inventory.SculkVeinStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, waterlogged, ok := inventory.BigDripleafStemStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, _, waterlogged, ok := inventory.BigDripleafHeadStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, _, _, waterlogged, ok := inventory.SmallDripleafStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, _, _, _, waterlogged, ok := inventory.SignStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, _, waterlogged, ok := inventory.WallHangingSignStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, _, _, waterlogged, ok := inventory.HangingSignStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, _, waterlogged, ok := inventory.ScaffoldingStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if _, _, waterlogged, ok := inventory.BarrelWaterloggedStateProperties(origBlock); ok && waterlogged {
		removedState = inventory.FluidBlockState(false, 0)
	}
	if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, removedState) {
		return 0
	}
	e.giveScaffoldingDrops(playerID, e.updateScaffoldingNetwork(pos), true)
	e.releaseSilverfishFromInfestedBlock(playerID, pos, origBlock)
	for _, drop := range e.removeUnsupportedSigns(pos) {
		e.mu.Lock()
		e.giveItemOrDropLocked(playerID, drop.itemID, 1, drop.position)
		e.mu.Unlock()
	}
	e.removeUnsupportedRedstoneWire(pos)
	e.removeUnsupportedBells(pos, playerID, true)
	e.removeUnsupportedRepeaters(pos)
	if count := e.removeUnsupportedPointedDripstone(pos); count > 0 {
		e.mu.Lock()
		e.giveItemOrDropLocked(playerID, inventory.ItemPointedDripstone, count, pos)
		e.mu.Unlock()
	}
	if count := e.removeUnsupportedSulfurSpike(pos); count > 0 {
		e.mu.Lock()
		e.giveItemOrDropLocked(playerID, inventory.ItemSulfurSpike, count, pos)
		e.mu.Unlock()
	}
	if count := e.removeUnsupportedIcicle(pos); count > 0 {
		e.mu.Lock()
		e.giveItemOrDropLocked(playerID, inventory.ItemIcicle, count, pos)
		e.mu.Unlock()
	}
	e.removeBambooAbove(pos)
	e.removeKelpAbove(playerID, pos, true)
	for _, drop := range e.removeUnsupportedAmethystBuds(pos) {
		e.mu.Lock()
		e.giveItemOrDropLocked(playerID, drop.itemID, drop.count, drop.pos)
		e.mu.Unlock()
	}
	for _, crystal := range e.removeUnsupportedIceCrystals(pos) {
		e.mu.Lock()
		e.giveItemOrDropLocked(playerID, inventory.ItemIceCrystal, 1, crystal)
		e.mu.Unlock()
	}
	e.removeUnsupportedGlowLichen(pos)
	e.removeUnsupportedSculkVein(pos)
	e.removeUnsupportedSnowLayer(pos)
	e.removeUnsupportedVine(pos)
	e.removeUnsupportedNetherVines(pos)
	e.removeUnsupportedCaveVines(pos)
	if lantern := e.removeUnsupportedLantern(pos); lantern != 0 {
		e.mu.Lock()
		e.giveItemOrDropLocked(playerID, lantern, 1, pos)
		e.mu.Unlock()
	}
	if pickle, count := e.removeUnsupportedSeaPickleAbove(pos); count > 0 {
		e.mu.Lock()
		e.giveItemOrDropLocked(playerID, pickle, count, pos)
		e.mu.Unlock()
	}
	if plant := e.removeUnsupportedCeilingPlantBelow(pos); plant != 0 {
		e.mu.Lock()
		e.giveItemOrDropLocked(playerID, plant, 1, pos)
		e.mu.Unlock()
	}
	e.removeUnsupportedCocoaPods(playerID, pos, true)
	e.removeTallFlowerOtherHalf(pos, origBlock)
	e.removeSmallDripleafOtherHalf(pos, origBlock)
	e.removeBigDripleafOtherParts(pos, origBlock)
	e.removeWoodDoorOtherHalf(pos, origBlock)
	for _, drop := range e.removeUnsupportedShelfMushrooms(pos) {
		e.mu.Lock()
		e.giveItemOrDropLocked(playerID, drop.itemID, drop.count, drop.pos)
		e.mu.Unlock()
	}
	if carpet := e.removeUnsupportedCarpetAbove(pos); carpet != 0 {
		e.mu.Lock()
		e.giveItemOrDropLocked(playerID, carpet, 1, pos)
		e.mu.Unlock()
	}
	if flower := e.removeUnsupportedFlowerAbove(pos); flower != 0 {
		e.mu.Lock()
		e.giveItemOrDropLocked(playerID, flower, 1, pos)
		e.mu.Unlock()
	}
	if torch := e.removeUnsupportedTorchAbove(pos); torch != 0 {
		e.mu.Lock()
		e.giveItemOrDropLocked(playerID, torch, 1, pos)
		e.mu.Unlock()
	}
	e.removeUnsupportedFarmlandAbove(playerID, pos, true)
	e.removeUnsupportedCropAbove(playerID, pos, true)
	e.revertUnsupportedDirtPath(pos)
	// Java 26.3 cushions are destroyed when their supporting block is broken.
	// Remove the unsupported block and return its item to the player as well.
	if pos.Y < world.MaxWorldY {
		above := world.BlockPos{X: pos.X, Y: pos.Y + 1, Z: pos.Z}
		unsupported := e.GetBlock(above.X, above.Y, above.Z)
		if inventory.IsCushionBlock(unsupported) && !IsSolidBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) {
			if e.SetBlockChecked(above.X, above.Y, above.Z, 0) {
				e.mu.Lock()
				e.giveItemOrDropLocked(playerID, unsupported, 1, above)
				e.mu.Unlock()
			}
		}
	}
	if inventory.IsFurnaceBlock(origBlock) {
		e.mu.Lock()
		key := FurnaceKey{Dimension: e.CurrentDimension, Position: pos}
		if f, ok := e.furnaces[key]; ok && f != nil {
			dropPos := Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 0.5, Z: float64(pos.Z) + 0.5}
			if !f.InputSlot.IsEmpty() {
				e.spawnItemDropLocked(f.InputSlot.ItemID, f.InputSlot.Count, dropPos, Vec3{Y: 0.1}, 0.2)
			}
			if !f.FuelSlot.IsEmpty() {
				e.spawnItemDropLocked(f.FuelSlot.ItemID, f.FuelSlot.Count, dropPos, Vec3{Y: 0.1}, 0.2)
			}
			if !f.OutputSlot.IsEmpty() {
				e.spawnItemDropLocked(f.OutputSlot.ItemID, f.OutputSlot.Count, dropPos, Vec3{Y: 0.1}, 0.2)
			}
			delete(e.furnaces, key)
		}
		e.mu.Unlock()
	}
	if inventory.IsCampfireState(origBlock) {
		e.mu.Lock()
		key := FurnaceKey{Dimension: e.CurrentDimension, Position: pos}
		if campfire := e.campfires[key]; campfire != nil {
			dropPos := Vec3{X: float64(pos.X) + .5, Y: float64(pos.Y) + .5, Z: float64(pos.Z) + .5}
			for _, slot := range campfire.Slots {
				if !slot.Input.IsEmpty() {
					e.spawnItemDropStackLocked(slot.Input, dropPos, Vec3{Y: .1}, .2)
				}
			}
			delete(e.campfires, key)
		}
		e.mu.Unlock()
	}
	if inventory.IsHopperState(origBlock) || origBlock == inventory.ItemHopper {
		e.mu.Lock()
		key := HopperKey{Dimension: e.CurrentDimension, Position: pos}
		if hopper := e.hoppers[key]; hopper != nil {
			dropPos := Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 0.5, Z: float64(pos.Z) + 0.5}
			for _, stack := range hopper.Slots {
				if !stack.IsEmpty() {
					e.spawnItemDropStackLocked(stack, dropPos, Vec3{Y: 0.1}, 0.2)
				}
			}
			delete(e.hoppers, key)
		}
		e.mu.Unlock()
	}
	if inventory.IsContainerBlock(origBlock) {
		e.mu.Lock()
		e.dropChestContentsLocked(e.CurrentDimension, pos)
		e.mu.Unlock()
	}

	// Determine drop item
	dropItem := inventory.BlockItemForState(origBlock)
	if inventory.IsExtendedLeaves(origBlock) {
		e.mu.Lock()
		dropsSapling := e.nextRandomTickValueLocked()%20 == 0
		e.mu.Unlock()
		if dropsSapling {
			dropItem = inventory.LeafSaplingDropID(origBlock)
		} else {
			dropItem = inventory.ItemAir
		}
	}
	switch origBlock {
	case 1: // Stone -> Cobblestone
		dropItem = inventory.ItemCobblestone
	case 2: // Grass -> Dirt
		dropItem = inventory.ItemDirt
	case 16: // Coal Ore -> Coal
		dropItem = inventory.ItemCoal
	case 14: // Gold Ore -> Raw Gold
		dropItem = inventory.ItemRawGold
	case 15: // Iron Ore -> Raw Iron
		dropItem = inventory.ItemRawIron
	case 56: // Diamond Ore -> Diamond
		dropItem = inventory.ItemDiamond
	case 73: // Redstone Ore -> Redstone Dust
		dropItem = 331
	case 74: // Lapis Ore -> Lapis Lazuli
		dropItem = inventory.ItemLapisLazuli
	case 129: // Emerald Ore -> Emerald
		dropItem = inventory.ItemEmerald
	case inventory.ItemCobweb:
		dropItem = inventory.ItemAir
	}
	if inventory.IsFarmland(origBlock) {
		dropItem = inventory.ItemDirt
	}
	if definition, ok := inventory.ExtendedBlockByID(inventory.BlockItemForState(origBlock)); ok && !inventory.IsExtendedLeaves(origBlock) {
		if definition.DropsNothing {
			dropItem = inventory.ItemAir
		} else if definition.DropRuntimeID != 0 {
			dropItem = definition.DropRuntimeID
		}
		if definition.RequiresHarvestTool {
			toolID := inventory.ItemAir
			e.mu.RLock()
			if player, ok := e.Players[playerID]; ok && player.Inventory != nil {
				toolID = player.Inventory.GetSelectedItem().ItemID
			}
			e.mu.RUnlock()
			if !inventory.CanHarvestBlock(toolID, origBlock) {
				dropItem = inventory.ItemAir
			}
		}
		dropsWithShears := false
		if definition.DropsOnlyWithShears {
			toolID := inventory.ItemAir
			e.mu.RLock()
			if player, ok := e.Players[playerID]; ok && player.Inventory != nil {
				toolID = player.Inventory.GetSelectedItem().ItemID
			}
			e.mu.RUnlock()
			dropsWithShears = toolID == inventory.ItemShears
			if !dropsWithShears {
				dropItem = inventory.ItemAir
			} else {
				dropItem = definition.RuntimeID
			}
		}
	}
	if inventory.IsSnowLayerBlock(origBlock) {
		toolID := inventory.ItemAir
		e.mu.RLock()
		if player, ok := e.Players[playerID]; ok && player.Inventory != nil {
			toolID = player.Inventory.GetSelectedItem().ItemID
		}
		e.mu.RUnlock()
		if tool, isTool := inventory.GetToolProperties(toolID); isTool && tool.Type == inventory.ToolShovel {
			dropItem = inventory.ItemSnowball
		} else {
			dropItem = inventory.ItemAir
		}
	}
	if inventory.IsTallGrassOrLargeFern(inventory.BlockItemForState(origBlock)) {
		dropItem = e.tallGrassDrop(inventory.BlockItemForState(origBlock), inventory.ItemAir)
	}
	if inventory.IsCaveVines(origBlock) {
		_, hasBerries, _ := inventory.CaveVinesStateProperties(origBlock)
		dropItem = inventory.ItemAir
		if hasBerries {
			dropItem = inventory.ItemGlowBerries
		}
	}
	switch origBlock {
	case 14, 15, 16, 56, 73, 74, 129:
		toolID := inventory.ItemAir
		e.mu.RLock()
		if player, ok := e.Players[playerID]; ok && player.Inventory != nil {
			toolID = player.Inventory.GetSelectedItem().ItemID
		}
		e.mu.RUnlock()
		if !inventory.CanHarvestBlock(toolID, origBlock) {
			dropItem = inventory.ItemAir
		}
	}

	dropCount := 0
	if dropItem != inventory.ItemAir {
		dropCount = e.rollBlockDropCount(origBlock)
		if inventory.IsSnowLayerBlock(origBlock) {
			dropCount, _ = inventory.SnowLayerStateProperties(origBlock)
		}
		if definition, ok := inventory.ExtendedBlockByID(inventory.BlockItemForState(origBlock)); ok && definition.DropsOnlyWithShears && dropCount == 0 {
			dropCount = 1
		}
		if _, candleCount, _, isCandle := inventory.CandleStateProperties(origBlock); isCandle {
			dropCount = candleCount
		}
	}
	e.mu.Lock()
	if inventory.IsColoredBannerItem(dropItem) && bannerComponents != nil {
		e.giveItemStackOrDropLocked(playerID, inventory.ItemStack{ItemID: dropItem, Count: dropCount, Components: bannerComponents}, pos)
	} else {
		e.giveItemOrDropLocked(playerID, dropItem, dropCount, pos)
	}
	if isMatureComposter {
		e.giveItemOrDropLocked(playerID, inventory.ItemBoneMeal, 1, pos)
	}
	e.mu.Unlock()

	return dropItem
}

func (e *Engine) removeUnsupportedSnowLayer(support world.BlockPos) {
	if support.Y >= world.MaxWorldY {
		return
	}
	above := world.BlockPos{X: support.X, Y: support.Y + 1, Z: support.Z}
	if inventory.IsSnowLayerBlock(e.GetBlock(above.X, above.Y, above.Z)) && !IsSolidBlock(e.GetBlock(support.X, support.Y, support.Z)) {
		_ = e.SetBlockChecked(above.X, above.Y, above.Z, inventory.ItemAir)
	}
}

func (e *Engine) removeUnsupportedVine(support world.BlockPos) {
	candidates := []struct {
		dx, dy, dz int32
		face       uint8
	}{{0, 0, 1, inventory.VineFaceNorth}, {0, 0, -1, inventory.VineFaceSouth}, {1, 0, 0, inventory.VineFaceWest}, {-1, 0, 0, inventory.VineFaceEast}, {0, -1, 0, inventory.VineFaceUp}}
	for _, candidate := range candidates {
		pos := world.BlockPos{X: support.X + candidate.dx, Y: support.Y + candidate.dy, Z: support.Z + candidate.dz}
		faces, ok := inventory.VineStateProperties(e.GetBlock(pos.X, pos.Y, pos.Z))
		if !ok || faces&candidate.face == 0 {
			continue
		}
		faces &^= candidate.face
		if faces == 0 {
			_ = e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemAir)
		} else {
			_ = e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.VineBlockState(faces))
		}
	}
}

// removeUnsupportedNetherVines removes a vertical stalk whose ceiling/floor
// support was removed. It also clears the unsupported continuation after a
// segment is mined. The caller must not hold Engine.mu.
func (e *Engine) removeUnsupportedNetherVines(support world.BlockPos) {
	for _, direction := range []struct {
		item  int32
		delta int32
	}{{inventory.ItemWeepingVines, -1}, {inventory.ItemTwistingVines, 1}} {
		for y := support.Y + direction.delta; y >= world.MinWorldY && y <= world.MaxWorldY; y += direction.delta {
			state := e.GetBlock(support.X, y, support.Z)
			itemID, _, ok := inventory.NetherVineItem(state)
			if !ok || itemID != direction.item {
				break
			}
			_ = e.SetBlockChecked(support.X, y, support.Z, inventory.ItemAir)
		}
	}
}

// removeUnsupportedCaveVines clears the hanging stalk below a segment or a
// removed ceiling block. Cave vines have no support property on each segment,
// so the chain must be removed when its attachment point disappears.
func (e *Engine) removeUnsupportedCaveVines(support world.BlockPos) {
	if support.Y <= world.MinWorldY || IsSolidBlock(e.GetBlock(support.X, support.Y, support.Z)) {
		return
	}
	for y := support.Y - 1; y >= world.MinWorldY; y-- {
		if !inventory.IsCaveVines(e.GetBlock(support.X, y, support.Z)) {
			return
		}
		_ = e.SetBlockChecked(support.X, y, support.Z, inventory.ItemAir)
	}
}

type unsupportedShelfMushroomDrop struct {
	pos    world.BlockPos
	itemID int32
	count  int
}

func (e *Engine) removeUnsupportedShelfMushrooms(support world.BlockPos) []unsupportedShelfMushroomDrop {
	// Each facing attaches to the block directly opposite its outward direction.
	candidates := [...]struct {
		dx, dz int32
		facing int
	}{
		{0, -1, 0}, {1, 0, 1}, {0, 1, 2}, {-1, 0, 3},
	}
	drops := make([]unsupportedShelfMushroomDrop, 0, len(candidates))
	for _, candidate := range candidates {
		pos := world.BlockPos{X: support.X + candidate.dx, Y: support.Y, Z: support.Z + candidate.dz}
		state := e.GetBlock(pos.X, pos.Y, pos.Z)
		_, facing, age, ok := inventory.ShelfMushroomStateProperties(state)
		if !ok || facing != candidate.facing || !e.SetBlockChecked(pos.X, pos.Y, pos.Z, 0) {
			continue
		}
		minCount, maxCount := inventory.BlockDropCountRange(state)
		count := minCount
		if maxCount > minCount {
			count = e.rollBlockDropCount(state)
		}
		if age == 1 {
			count = 2
		}
		drops = append(drops, unsupportedShelfMushroomDrop{pos: pos, itemID: inventory.ItemShelfMushroom, count: count})
	}
	return drops
}

func (e *Engine) rollBlockDropCount(blockID int32) int {
	minCount, maxCount := inventory.BlockDropCountRange(blockID)
	if maxCount <= minCount {
		return minCount
	}
	e.mu.Lock()
	random := e.nextRandomTickValueLocked()
	e.mu.Unlock()
	return minCount + int(random%uint64(maxCount-minCount+1))
}

// PlaceBlock places a block if it does not intersect the player's bounding box.
func (e *Engine) PlaceBlock(playerID int32, pos world.BlockPos, blockID int32) bool {
	return e.PlaceBlockOnFace(playerID, pos, blockID, 0, 1, 0)
}

// PlaceBlockOnFace places a block using the face normal of the block that was
// clicked. faceX/faceY/faceZ point from that support block toward pos.
func (e *Engine) PlaceBlockOnFace(playerID int32, pos world.BlockPos, blockID int32, faceX, faceY, faceZ int32) bool {
	if inventory.IsAnvilItem(blockID) {
		e.mu.RLock()
		yaw := float64(0)
		if player := e.Players[playerID]; player != nil {
			yaw = float64(player.Yaw)
		}
		e.mu.RUnlock()
		state := inventory.AnvilPlacementState(blockID, yaw)
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || !inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) ||
			!IsSolidBlock(e.GetBlock(pos.X, pos.Y-1, pos.Z)) || e.placementIntersectsPlayer(doorPosState{pos: pos, state: state}) || !e.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
			return false
		}
		e.consumePlacedBlockItem(playerID, blockID)
		return true
	}
	if inventory.IsColoredBannerItem(blockID) {
		blockID = inventory.ColoredBannerBlockState(blockID, 0, false, 0)
	}
	if blockID == inventory.ItemLoom {
		yaw := float32(0)
		e.mu.RLock()
		if player := e.Players[playerID]; player != nil {
			yaw = player.Yaw
		}
		e.mu.RUnlock()
		blockID = inventory.LoomPlacementState(float64(yaw))
	}
	if blockID == inventory.ItemGrindstone {
		yaw := float64(0)
		e.mu.RLock()
		if player := e.Players[playerID]; player != nil {
			yaw = float64(player.Yaw)
		}
		e.mu.RUnlock()
		state := inventory.GrindstonePlacementState(yaw, faceX, faceY, faceZ)
		support := e.GetBlock(pos.X-faceX, pos.Y-faceY, pos.Z-faceZ)
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY ||
			state == 0 || !inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) || !IsSolidBlock(support) ||
			e.placementIntersectsPlayer(doorPosState{pos: pos, state: state}) || !e.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
			return false
		}
		e.consumePlacedBlockItem(playerID, inventory.ItemGrindstone)
		return true
	}
	if inventory.IsScaffolding(blockID) {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY {
			return false
		}
		old := e.GetBlock(pos.X, pos.Y, pos.Z)
		if !inventory.IsReplaceableBlock(old) {
			return false
		}
		below := e.GetBlock(pos.X, pos.Y-1, pos.Z)
		distance, supported := 0, IsSolidBlock(below)
		if inventory.IsScaffolding(below) {
			if d, _, _, ok := inventory.ScaffoldingStateProperties(below); ok {
				distance, supported = d, true
			} else {
				distance, supported = 0, true
			}
		}
		for _, offset := range [][2]int32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			neighbor := e.GetBlock(pos.X+offset[0], pos.Y, pos.Z+offset[1])
			if d, _, _, ok := inventory.ScaffoldingStateProperties(neighbor); ok && d < 6 && (!supported || d+1 < distance) {
				distance, supported = d+1, true
			}
		}
		if !supported || distance > 6 {
			return false
		}
		state := inventory.ScaffoldingState(distance, !inventory.IsScaffolding(below), inventory.IsWaterBlock(old))
		if e.placementIntersectsPlayer(doorPosState{pos: pos, state: state}) || !e.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
			return false
		}
		e.giveScaffoldingDrops(playerID, e.updateScaffoldingNetwork(pos), true)
		e.consumePlacedBlockItem(playerID, inventory.ItemScaffolding)
		return true
	}
	if _, _, _, isBell := inventory.BellStateProperties(blockID); isBell {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY ||
			!inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) {
			return false
		}
		dx, dy, dz, validSupport := inventory.BellSupportOffset(blockID)
		support := world.BlockPos{X: pos.X + dx, Y: pos.Y + dy, Z: pos.Z + dz}
		if !validSupport || !world.ValidBlockCoordinates(support.X, support.Y, support.Z) || !IsSolidBlock(e.GetBlock(support.X, support.Y, support.Z)) {
			return false
		}
		if e.placementIntersectsPlayer(doorPosState{pos: pos, state: blockID}) || !e.SetBlockChecked(pos.X, pos.Y, pos.Z, blockID) {
			return false
		}
		e.consumePlacedBlockItem(playerID, inventory.ItemBell)
		return true
	}
	if itemID, _, _, ok := inventory.CopperBulbStateProperties(blockID); ok {
		blockID = itemID
	}
	if blockID >= inventory.FirstCopperBulbItem && blockID <= inventory.LastCopperBulbItem {
		blockID = inventory.CopperBulbBlockState(blockID, false, false)
	}
	if blockID == inventory.ItemChiseledBookshelf {
		blockID = inventory.ChiseledBookshelfBlockState(0, 0)
	}
	if itemID, facing, waterlogged, isWallHangingSign := inventory.WallHangingSignStateProperties(blockID); isWallHangingSign {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || !inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) {
			return false
		}
		if waterlogged != inventory.IsWaterBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) {
			return false
		}
		support := world.BlockPos{X: pos.X, Y: pos.Y, Z: pos.Z}
		switch facing {
		case inventory.SignFacingNorth:
			support.Z++
		case inventory.SignFacingSouth:
			support.Z--
		case inventory.SignFacingWest:
			support.X++
		case inventory.SignFacingEast:
			support.X--
		}
		if !world.ValidBlockCoordinates(support.X, support.Y, support.Z) || !IsSolidBlock(e.GetBlock(support.X, support.Y, support.Z)) {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, blockID) {
			return false
		}
		e.consumePlacedBlockItem(playerID, itemID)
		return true
	}
	if itemID, _, attached, waterlogged, isHangingSign := inventory.HangingSignStateProperties(blockID); isHangingSign {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || !inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) {
			return false
		}
		if waterlogged != inventory.IsWaterBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) {
			return false
		}
		support := world.BlockPos{X: pos.X, Y: pos.Y + 1, Z: pos.Z}
		supportID := e.GetBlock(support.X, support.Y, support.Z)
		if !world.ValidBlockCoordinates(support.X, support.Y, support.Z) || !isHangingSignSupport(supportID) ||
			(attached && inventory.HangingSignSupportUsesVChains(supportID)) {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, blockID) {
			return false
		}
		e.consumePlacedBlockItem(playerID, itemID)
		return true
	}
	if itemID, _, facing, wall, waterlogged, isSign := inventory.SignStateProperties(blockID); isSign {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || !inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) {
			return false
		}
		if waterlogged != inventory.IsWaterBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) {
			return false
		}
		support := world.BlockPos{X: pos.X, Y: pos.Y - 1, Z: pos.Z}
		if wall {
			support.Y = pos.Y
			switch facing {
			case inventory.SignFacingNorth:
				support.Z++
			case inventory.SignFacingSouth:
				support.Z--
			case inventory.SignFacingWest:
				support.X++
			case inventory.SignFacingEast:
				support.X--
			}
		}
		if !world.ValidBlockCoordinates(support.X, support.Y, support.Z) || !IsSolidBlock(e.GetBlock(support.X, support.Y, support.Z)) {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, blockID) {
			return false
		}
		e.consumePlacedBlockItem(playerID, itemID)
		return true
	}
	if itemID, _, facing, wall, isBanner := inventory.ColoredBannerStateProperties(blockID); isBanner {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || !inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) {
			return false
		}
		support := world.BlockPos{X: pos.X, Y: pos.Y - 1, Z: pos.Z}
		if wall {
			support.Y = pos.Y
			switch facing {
			case inventory.SignFacingNorth:
				support.Z++
			case inventory.SignFacingSouth:
				support.Z--
			case inventory.SignFacingWest:
				support.X++
			case inventory.SignFacingEast:
				support.X--
			}
		}
		if !world.ValidBlockCoordinates(support.X, support.Y, support.Z) || !IsSolidBlock(e.GetBlock(support.X, support.Y, support.Z)) {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, blockID) {
			return false
		}
		e.consumePlacedBlockItem(playerID, itemID)
		return true
	}
	if blockID == inventory.ItemCampfire || blockID == inventory.ItemSoulCampfire {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY ||
			!inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) || !IsSolidBlock(e.GetBlock(pos.X, pos.Y-1, pos.Z)) {
			return false
		}
		signalFire := e.GetBlock(pos.X, pos.Y-1, pos.Z) == inventory.ItemHayBale
		state := inventory.CampfireBlockState(blockID, inventory.CampfireFacingNorth, true, signalFire, false)
		if e.placementIntersectsPlayer(doorPosState{pos: pos, state: state}) || !e.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
			return false
		}
		e.mu.Lock()
		if e.campfires == nil {
			e.campfires = make(map[FurnaceKey]*inventory.CampfireBlockEntity)
		}
		e.campfires[FurnaceKey{Dimension: e.CurrentDimension, Position: pos}] = &inventory.CampfireBlockEntity{}
		e.mu.Unlock()
		e.consumePlacedBlockItem(playerID, blockID)
		return true
	}
	if blockID == inventory.ItemComposter || inventory.IsComposterState(blockID) {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY ||
			!inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) || !IsSolidBlock(e.GetBlock(pos.X, pos.Y-1, pos.Z)) {
			return false
		}
		state := inventory.ComposterBlockState(0)
		if e.placementIntersectsPlayer(doorPosState{pos: pos, state: state}) || !e.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
			return false
		}
		e.consumePlacedBlockItem(playerID, inventory.ItemComposter)
		return true
	}
	if blockID == inventory.ItemFlowerPot {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) ||
			!inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemFlowerPot) {
			return false
		}
		e.consumePlacedBlockItem(playerID, inventory.ItemFlowerPot)
		return true
	}
	if blockID == inventory.ItemHopper || inventory.IsHopperState(blockID) {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY ||
			!inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) || !IsSolidBlock(e.GetBlock(pos.X, pos.Y-1, pos.Z)) {
			return false
		}
		state := blockID
		if blockID == inventory.ItemHopper {
			state = inventory.HopperBlockState(inventory.HopperFacingDown, true)
		}
		if e.placementIntersectsPlayer(doorPosState{pos: pos, state: state}) || !e.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
			return false
		}
		e.mu.Lock()
		if e.hoppers == nil {
			e.hoppers = make(map[HopperKey]*inventory.HopperBlockEntity)
		}
		e.hoppers[HopperKey{Dimension: e.CurrentDimension, Position: pos}] = inventory.NewHopperBlockEntity()
		e.mu.Unlock()
		e.consumePlacedBlockItem(playerID, inventory.ItemHopper)
		return true
	}
	if blockID == inventory.ItemRedstoneTorch {
		blockID = 76 // Store the vanilla lit block state; inventory retains its item runtime ID.
	}
	if blockID == inventory.ItemFrogspawn {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || !inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) ||
			!inventory.IsWaterBlock(e.GetBlock(pos.X, pos.Y-1, pos.Z)) {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemFrogspawn) {
			return false
		}
		e.consumePlacedBlockItem(playerID, inventory.ItemFrogspawn)
		return true
	}
	if blockID == inventory.ItemSnifferEgg {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY ||
			!inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) || !IsSolidBlock(e.GetBlock(pos.X, pos.Y-1, pos.Z)) {
			return false
		}
		if e.placementIntersectsPlayer(doorPosState{pos: pos, state: inventory.ItemSnifferEgg}) || !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemSnifferEgg) {
			return false
		}
		e.consumePlacedBlockItem(playerID, inventory.ItemSnifferEgg)
		return true
	}
	if blockID == inventory.ItemGlowBerries {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY ||
			!inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) || !IsSolidBlock(e.GetBlock(pos.X, pos.Y+1, pos.Z)) {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.CaveVinesState(true, true)) {
			return false
		}
		e.consumePlacedBlockItem(playerID, inventory.ItemGlowBerries)
		return true
	}
	if inventory.IsChorusBlock(blockID) || blockID == inventory.ItemChorusPlant || blockID == inventory.ItemChorusFlower {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY ||
			!inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) {
			return false
		}
		below := e.GetBlock(pos.X, pos.Y-1, pos.Z)
		if below != 121 && !inventory.IsChorusBlock(below) { // End stone or another chorus segment.
			return false
		}
		if inventory.IsChorusBlock(blockID) && e.placementIntersectsPlayer(doorPosState{pos: pos, state: blockID}) {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, blockID) {
			return false
		}
		e.consumePlacedBlockItem(playerID, inventory.BlockItemForState(blockID))
		return true
	}
	if bites, isCakeState := inventory.CakeStateProperties(blockID); isCakeState || blockID == inventory.ItemCake {
		if blockID == inventory.ItemCake {
			blockID = inventory.CakeBlockState(0)
		} else {
			blockID = inventory.CakeBlockState(bites)
		}
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY ||
			!inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) || !IsSolidBlock(e.GetBlock(pos.X, pos.Y-1, pos.Z)) {
			return false
		}
		if e.placementIntersectsPlayer(doorPosState{pos: pos, state: blockID}) || !e.SetBlockChecked(pos.X, pos.Y, pos.Z, blockID) {
			return false
		}
		e.consumePlacedBlockItem(playerID, inventory.ItemCake)
		return true
	}
	beeItem, beeFacing, beeHoney, isBeeState := inventory.BeeHiveStateProperties(blockID)
	if isBeeState || blockID == inventory.ItemBeeNest || blockID == inventory.ItemBeehive {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
			return false
		}
		itemID := blockID
		if isBeeState {
			itemID = beeItem
		} else {
			yaw := float32(0)
			e.mu.RLock()
			if player := e.Players[playerID]; player != nil {
				yaw = player.Yaw
			}
			e.mu.RUnlock()
			beeFacing = int(math.Round(float64(yaw)/90)) % 4
			if beeFacing < 0 {
				beeFacing += 4
			}
			beeHoney = 0
		}
		if !inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) ||
			!e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.BeeHiveBlockState(itemID, beeFacing, beeHoney)) {
			return false
		}
		e.consumePlacedBlockItem(playerID, itemID)
		return true
	}
	if blockID == inventory.ItemBigDripleaf || inventory.IsBigDripleaf(blockID) {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY {
			return false
		}
		facing := 0
		if decodedFacing, _, _, ok := inventory.BigDripleafHeadStateProperties(blockID); ok {
			facing = decodedFacing
		} else if decodedFacing, _, ok := inventory.BigDripleafStemStateProperties(blockID); ok {
			facing = decodedFacing
		} else {
			e.mu.RLock()
			yaw := float32(0)
			if player := e.Players[playerID]; player != nil {
				yaw = player.Yaw
			}
			e.mu.RUnlock()
			facing = int(math.Round(float64(yaw)/90)) % 4
			if facing < 0 {
				facing += 4
			}
		}
		existing := e.GetBlock(pos.X, pos.Y, pos.Z)
		if !inventory.IsReplaceableBlock(existing) || !inventory.BigDripleafCanStay(e.GetBlock(pos.X, pos.Y-1, pos.Z)) {
			return false
		}
		waterlogged := inventory.IsWaterBlock(existing)
		state := inventory.BigDripleafHeadBlockState(facing, inventory.BigDripleafTiltNone, waterlogged)
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
			return false
		}
		e.consumePlacedBlockItem(playerID, inventory.ItemBigDripleaf)
		return true
	}
	if blockID == inventory.ItemSmallDripleaf || inventory.IsSmallDripleaf(blockID) {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY {
			return false
		}
		if _, _, upper, _, state := inventory.SmallDripleafStateProperties(blockID); state && upper {
			return false
		}
		upperPos := world.BlockPos{X: pos.X, Y: pos.Y + 1, Z: pos.Z}
		lowerExisting := e.GetBlock(pos.X, pos.Y, pos.Z)
		upperExisting := e.GetBlock(upperPos.X, upperPos.Y, upperPos.Z)
		lowerWaterlogged := inventory.IsWaterBlock(lowerExisting)
		upperWaterlogged := inventory.IsWaterBlock(upperExisting)
		if !world.ValidBlockCoordinates(upperPos.X, upperPos.Y, upperPos.Z) ||
			!inventory.IsReplaceableBlock(lowerExisting) || !inventory.IsReplaceableBlock(upperExisting) ||
			!inventory.SmallDripleafCanStay(e.GetBlock(pos.X, pos.Y-1, pos.Z), lowerWaterlogged) {
			return false
		}
		e.mu.RLock()
		yaw := float32(0)
		if player := e.Players[playerID]; player != nil {
			yaw = player.Yaw
		}
		e.mu.RUnlock()
		facing := int(math.Round(float64(yaw)/90)) % 4
		if facing < 0 {
			facing += 4
		}
		lowerState := inventory.SmallDripleafBlockState(facing, false, lowerWaterlogged)
		upperState := inventory.SmallDripleafBlockState(facing, true, upperWaterlogged)
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, lowerState) {
			return false
		}
		if !e.SetBlockChecked(upperPos.X, upperPos.Y, upperPos.Z, upperState) {
			_ = e.SetBlockChecked(pos.X, pos.Y, pos.Z, lowerExisting)
			return false
		}
		e.consumePlacedBlockItem(playerID, inventory.ItemSmallDripleaf)
		return true
	}
	iceCrystalFacing, isIceCrystalState := inventory.IceCrystalStateProperties(blockID)
	if isIceCrystalState || blockID == inventory.ItemIceCrystal {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY {
			return false
		}
		if !isIceCrystalState {
			iceCrystalFacing = inventory.AmethystBudUp
		}
		existing := e.GetBlock(pos.X, pos.Y, pos.Z)
		if !inventory.IsReplaceableBlock(existing) {
			return false
		}
		var dx, dy, dz int32
		switch iceCrystalFacing {
		case inventory.AmethystBudDown:
			dy = 1
		case inventory.AmethystBudUp:
			dy = -1
		case inventory.AmethystBudNorth:
			dz = 1
		case inventory.AmethystBudSouth:
			dz = -1
		case inventory.AmethystBudWest:
			dx = 1
		case inventory.AmethystBudEast:
			dx = -1
		default:
			return false
		}
		if !IsSolidBlock(e.GetBlock(pos.X+dx, pos.Y+dy, pos.Z+dz)) || !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.IceCrystalBlockState(iceCrystalFacing)) {
			return false
		}
		e.consumePlacedBlockItem(playerID, inventory.ItemIceCrystal)
		return true
	}
	budItem, facing, waterlogged, isBudState := inventory.AmethystBudStateProperties(blockID)
	if isBudState || inventory.IsAmethystBudItem(blockID) {
		if !isBudState {
			budItem, facing = blockID, inventory.AmethystBudUp
		}
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY {
			return false
		}
		existing := e.GetBlock(pos.X, pos.Y, pos.Z)
		if !inventory.IsReplaceableBlock(existing) {
			return false
		}
		var dx, dy, dz int32
		switch facing {
		case inventory.AmethystBudDown:
			dy = 1
		case inventory.AmethystBudUp:
			dy = -1
		case inventory.AmethystBudNorth:
			dz = 1
		case inventory.AmethystBudSouth:
			dz = -1
		case inventory.AmethystBudWest:
			dx = 1
		case inventory.AmethystBudEast:
			dx = -1
		default:
			return false
		}
		if !IsSolidBlock(e.GetBlock(pos.X+dx, pos.Y+dy, pos.Z+dz)) {
			return false
		}
		waterlogged = waterlogged || inventory.IsWaterBlock(existing)
		state := inventory.AmethystBudBlockState(budItem, facing, waterlogged)
		if state == 0 || !e.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
			return false
		}
		e.consumePlacedBlockItem(playerID, budItem)
		return true
	}
	if blockID == inventory.ItemPointedDripstone {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY {
			return false
		}
		existing := e.GetBlock(pos.X, pos.Y, pos.Z)
		if !inventory.IsReplaceableBlock(existing) {
			return false
		}
		down := false
		below := e.GetBlock(pos.X, pos.Y-1, pos.Z)
		above := e.GetBlock(pos.X, pos.Y+1, pos.Z)
		belowDown, _, _, belowIsDripstone := inventory.PointedDripstoneStateProperties(below)
		aboveDown, _, _, aboveIsDripstone := inventory.PointedDripstoneStateProperties(above)
		supported := false
		switch {
		case belowIsDripstone && !belowDown:
			supported = true
		case aboveIsDripstone && aboveDown:
			down, supported = true, true
		case IsSolidBlock(below):
			supported = true
		case IsSolidBlock(above):
			down, supported = true, true
		}
		if !supported {
			return false
		}
		state := inventory.PointedDripstoneBlockState(down, inventory.DripstoneTip, inventory.IsWaterBlock(existing))
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
			return false
		}
		e.updatePointedDripstoneColumn(pos, down)
		e.consumePlacedBlockItem(playerID, inventory.ItemPointedDripstone)
		return true
	}
	if blockID == inventory.ItemSulfurSpike {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY {
			return false
		}
		existing := e.GetBlock(pos.X, pos.Y, pos.Z)
		if !inventory.IsReplaceableBlock(existing) {
			return false
		}
		below, above := e.GetBlock(pos.X, pos.Y-1, pos.Z), e.GetBlock(pos.X, pos.Y+1, pos.Z)
		belowDown, _, _, belowIsSpike := inventory.SulfurSpikeStateProperties(below)
		aboveDown, _, _, aboveIsSpike := inventory.SulfurSpikeStateProperties(above)
		down, supported := false, false
		switch {
		case belowIsSpike && !belowDown:
			supported = true
		case aboveIsSpike && aboveDown:
			down, supported = true, true
		case IsSolidBlock(below):
			supported = true
		case IsSolidBlock(above):
			down, supported = true, true
		}
		if !supported {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.SulfurSpikeBlockState(down, inventory.DripstoneTip, inventory.IsWaterBlock(existing))) {
			return false
		}
		e.updateSulfurSpikeColumn(pos, down)
		e.consumePlacedBlockItem(playerID, inventory.ItemSulfurSpike)
		return true
	}
	if blockID == inventory.ItemIcicle {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY {
			return false
		}
		existing := e.GetBlock(pos.X, pos.Y, pos.Z)
		if !inventory.IsReplaceableBlock(existing) {
			return false
		}
		down := false
		below, above := e.GetBlock(pos.X, pos.Y-1, pos.Z), e.GetBlock(pos.X, pos.Y+1, pos.Z)
		belowDown, _, _, belowIsIcicle := inventory.IcicleStateProperties(below)
		aboveDown, _, _, aboveIsIcicle := inventory.IcicleStateProperties(above)
		supported := false
		switch {
		case belowIsIcicle && !belowDown:
			supported = true
		case aboveIsIcicle && aboveDown:
			down, supported = true, true
		case IsSolidBlock(below):
			supported = true
		case IsSolidBlock(above):
			down, supported = true, true
		}
		if !supported {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.IcicleBlockState(down, inventory.DripstoneTip, false)) {
			return false
		}
		e.updateIcicleColumn(pos, down)
		e.consumePlacedBlockItem(playerID, inventory.ItemIcicle)
		return true
	}
	if inventory.IsBambooBlock(blockID) {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY ||
			!inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) {
			return false
		}
		below := e.GetBlock(pos.X, pos.Y-1, pos.Z)
		if !inventory.IsBambooBlock(below) && !inventory.IsBambooSoil(below) {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemBamboo) {
			return false
		}
		e.consumePlacedBlockItem(playerID, inventory.ItemBamboo)
		return true
	}
	if requestedFaces, isVine := inventory.VineStateProperties(blockID); isVine {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY {
			return false
		}
		existing := e.GetBlock(pos.X, pos.Y, pos.Z)
		faces := requestedFaces
		if oldFaces, oldIsVine := inventory.VineStateProperties(existing); oldIsVine {
			faces |= oldFaces
		} else if !inventory.IsReplaceableBlock(existing) {
			return false
		}
		for _, support := range []struct {
			face       uint8
			dx, dy, dz int32
		}{{inventory.VineFaceNorth, 0, 0, -1}, {inventory.VineFaceSouth, 0, 0, 1}, {inventory.VineFaceWest, -1, 0, 0}, {inventory.VineFaceEast, 1, 0, 0}, {inventory.VineFaceUp, 0, 1, 0}} {
			if faces&support.face != 0 && !IsSolidBlock(e.GetBlock(pos.X+support.dx, pos.Y+support.dy, pos.Z+support.dz)) {
				return false
			}
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.VineBlockState(faces)) {
			return false
		}
		e.consumePlacedBlockItem(playerID, inventory.ItemVines)
		return true
	}
	if inventory.IsNetherVineItem(blockID) {
		if e.CurrentDimension != 1 || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY {
			return false
		}
		if !inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) {
			return false
		}
		itemID := blockID
		validSupport := false
		if itemID == inventory.ItemWeepingVines {
			validSupport = IsSolidBlock(e.GetBlock(pos.X, pos.Y+1, pos.Z))
		} else {
			validSupport = IsSolidBlock(e.GetBlock(pos.X, pos.Y-1, pos.Z))
		}
		if !validSupport {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.NetherVineState(itemID, true)) {
			return false
		}
		e.consumePlacedBlockItem(playerID, itemID)
		return true
	}
	if blockID == inventory.ItemVines {
		return false
	}
	if inventory.IsSnowLayerBlock(blockID) {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY {
			return false
		}
		existing := e.GetBlock(pos.X, pos.Y, pos.Z)
		layers, ok := inventory.SnowLayerStateProperties(existing)
		if ok {
			if layers == 8 {
				return false
			}
			layers++
		} else if !inventory.IsReplaceableBlock(existing) {
			return false
		} else {
			layers = 1
		}
		if !IsSolidBlock(e.GetBlock(pos.X, pos.Y-1, pos.Z)) {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.SnowLayerBlockState(layers)) {
			return false
		}
		e.consumePlacedBlockItem(playerID, inventory.ItemSnowLayer)
		return true
	}
	if requestedFaces, requestedWaterlogged, isLichen := inventory.GlowLichenStateProperties(blockID); isLichen {
		existing := e.GetBlock(pos.X, pos.Y, pos.Z)
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
			return false
		}
		faces := requestedFaces
		waterlogged := requestedWaterlogged
		if oldFaces, oldWaterlogged, oldIsLichen := inventory.GlowLichenStateProperties(existing); oldIsLichen {
			faces |= oldFaces
			waterlogged = waterlogged || oldWaterlogged
		} else if _, _, isFluid := inventory.FluidStateProperties(existing); isFluid {
			waterlogged = true
		} else if !inventory.IsReplaceableBlock(existing) {
			return false
		}
		if faces == 0 {
			return false
		}
		for _, support := range []struct {
			face       uint8
			dx, dy, dz int32
		}{{inventory.LichenFaceUp, 0, -1, 0}, {inventory.LichenFaceDown, 0, 1, 0}, {inventory.LichenFaceNorth, 0, 0, -1}, {inventory.LichenFaceSouth, 0, 0, 1}, {inventory.LichenFaceWest, -1, 0, 0}, {inventory.LichenFaceEast, 1, 0, 0}} {
			if faces&support.face != 0 && !IsSolidBlock(e.GetBlock(pos.X+support.dx, pos.Y+support.dy, pos.Z+support.dz)) {
				return false
			}
		}
		state := inventory.GlowLichenBlockState(faces, waterlogged)
		if state == 0 || !e.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
			return false
		}
		e.consumePlacedBlockItem(playerID, inventory.ItemGlowLichen)
		return true
	}
	if requestedFaces, requestedWaterlogged, isSculkVein := inventory.SculkVeinStateProperties(blockID); isSculkVein {
		existing := e.GetBlock(pos.X, pos.Y, pos.Z)
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
			return false
		}
		faces := requestedFaces
		waterlogged := requestedWaterlogged
		if oldFaces, oldWaterlogged, oldIsSculkVein := inventory.SculkVeinStateProperties(existing); oldIsSculkVein {
			faces |= oldFaces
			waterlogged = waterlogged || oldWaterlogged
		} else if _, _, isFluid := inventory.FluidStateProperties(existing); isFluid {
			waterlogged = true
		} else if !inventory.IsReplaceableBlock(existing) {
			return false
		}
		if faces == 0 {
			return false
		}
		for _, support := range []struct {
			face       uint8
			dx, dy, dz int32
		}{{inventory.LichenFaceUp, 0, -1, 0}, {inventory.LichenFaceDown, 0, 1, 0}, {inventory.LichenFaceNorth, 0, 0, -1}, {inventory.LichenFaceSouth, 0, 0, 1}, {inventory.LichenFaceWest, -1, 0, 0}, {inventory.LichenFaceEast, 1, 0, 0}} {
			if faces&support.face != 0 && !IsSolidBlock(e.GetBlock(pos.X+support.dx, pos.Y+support.dy, pos.Z+support.dz)) {
				return false
			}
		}
		state := inventory.SculkVeinBlockState(faces, waterlogged)
		if state == 0 || !e.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
			return false
		}
		e.consumePlacedBlockItem(playerID, inventory.ItemSculkVein)
		return true
	}
	if blockID == inventory.ItemGlowLichen {
		return false
	}
	if blockID == inventory.ItemSculkVein {
		return false
	}
	if inventory.IsLanternItem(blockID) {
		existing := e.GetBlock(pos.X, pos.Y, pos.Z)
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || !inventory.IsReplaceableBlock(existing) || pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY {
			return false
		}
		below := IsSolidBlock(e.GetBlock(pos.X, pos.Y-1, pos.Z))
		above := IsSolidBlock(e.GetBlock(pos.X, pos.Y+1, pos.Z))
		if !below && !above {
			return false
		}
		_, _, wet := inventory.FluidStateProperties(existing)
		state := inventory.LanternBlockState(blockID, !below && above, wet)
		if IsSolidBlock(state) && e.placementIntersectsPlayer(doorPosState{pos: pos, state: state}) {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
			return false
		}
		e.consumePlacedBlockItem(playerID, blockID)
		return true
	}
	if blockID == inventory.ItemSeaPickle {
		existing := e.GetBlock(pos.X, pos.Y, pos.Z)
		if count, waterlogged, ok := inventory.SeaPickleStateProperties(existing); ok {
			if count >= 4 {
				return false
			}
			if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.SeaPickleBlockState(count+1, waterlogged)) {
				return false
			}
			e.consumePlacedBlockItem(playerID, blockID)
			return true
		}
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || (existing != 8 && existing != 9) || pos.Y <= world.MinWorldY {
			return false
		}
		below := e.GetBlock(pos.X, pos.Y-1, pos.Z)
		if !inventory.IsCoralBlockOrPlant(below) || !IsSolidBlock(below) {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.SeaPickleBlockState(1, true)) {
			return false
		}
		e.consumePlacedBlockItem(playerID, blockID)
		return true
	}
	if blockID == inventory.ItemTurtleEgg {
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY {
			return false
		}
		existing := e.GetBlock(pos.X, pos.Y, pos.Z)
		eggs, hatch, isEgg := inventory.TurtleEggStateProperties(existing)
		if isEgg {
			if eggs >= 4 {
				return false
			}
			eggs++
		} else {
			if !inventory.IsReplaceableBlock(existing) {
				return false
			}
			below := e.GetBlock(pos.X, pos.Y-1, pos.Z)
			if !IsSolidBlock(below) {
				return false
			}
			eggs, hatch = 1, 0
		}
		state := inventory.TurtleEggBlockState(eggs, hatch)
		if e.placementIntersectsPlayer(doorPosState{pos: pos, state: state}) || !e.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
			return false
		}
		e.consumePlacedBlockItem(playerID, inventory.ItemTurtleEgg)
		return true
	}
	if inventory.IsSeagrass(blockID) {
		existing := e.GetBlock(pos.X, pos.Y, pos.Z)
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || (existing != 8 && existing != 9) {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, blockID) {
			return false
		}
		e.consumePlacedBlockItem(playerID, blockID)
		return true
	}
	if inventory.IsKelp(blockID) {
		existing := e.GetBlock(pos.X, pos.Y, pos.Z)
		if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || pos.Y <= world.MinWorldY || (existing != 8 && existing != 9) {
			return false
		}
		below := e.GetBlock(pos.X, pos.Y-1, pos.Z)
		if !inventory.IsKelp(below) && !IsSolidBlock(below) {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemKelp) {
			return false
		}
		e.consumePlacedBlockItem(playerID, blockID)
		return true
	}
	if inventory.IsCeilingPlant(blockID) {
		above := world.BlockPos{X: pos.X, Y: pos.Y + 1, Z: pos.Z}
		if pos.Y >= world.MaxWorldY || !world.ValidBlockCoordinates(above.X, above.Y, above.Z) ||
			!IsSolidBlock(e.GetBlock(above.X, above.Y, above.Z)) || !inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, blockID) {
			return false
		}
		e.consumePlacedBlockItem(playerID, blockID)
		return true
	}
	if inventory.IsBedItem(blockID) {
		blockID, _ = inventory.BedPlacementState(blockID, 0)
	}
	if _, _, isHead, isBed := inventory.BedStateProperties(blockID); isBed {
		if isHead {
			return false
		}
		return e.placeBed(playerID, pos, blockID)
	}
	if inventory.IsTallFlowerItem(blockID) {
		if pos.Y <= world.MinWorldY || pos.Y >= world.MaxWorldY || !inventory.IsFlowerSoilBlock(e.GetBlock(pos.X, pos.Y-1, pos.Z)) {
			return false
		}
		upperPos := world.BlockPos{X: pos.X, Y: pos.Y + 1, Z: pos.Z}
		if !world.ValidBlockCoordinates(upperPos.X, upperPos.Y, upperPos.Z) ||
			!inventory.IsReplaceableBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) ||
			!inventory.IsReplaceableBlock(e.GetBlock(upperPos.X, upperPos.Y, upperPos.Z)) {
			return false
		}
		upperState, _ := inventory.TallFlowerBlockState(blockID, true)
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, blockID) {
			return false
		}
		if !e.SetBlockChecked(upperPos.X, upperPos.Y, upperPos.Z, upperState) {
			_ = e.SetBlockChecked(pos.X, pos.Y, pos.Z, 0)
			return false
		}
		e.consumePlacedBlockItem(playerID, blockID)
		return true
	}
	if _, _, isTallFlowerState := inventory.TallFlowerStateProperties(blockID); isTallFlowerState {
		return false
	}
	if pressureState, ok := inventory.PressurePlatePlacementState(blockID); ok {
		blockID = pressureState
	}
	if buttonState, ok := inventory.ButtonPlacementState(blockID, 0, 1, 0); ok {
		blockID = buttonState
	}
	if blockID == inventory.ItemLever {
		blockID = inventory.LeverBlockState(inventory.LeverFaceFloor, 0, false)
	}
	if blockID == inventory.ItemRedstoneDust {
		blockID = inventory.RedstoneWireBlockState(0, [4]int{})
	}
	if blockID == inventory.ItemRepeater {
		blockID = inventory.RepeaterBlockState(0, 1, false, false)
	}
	if blockID == inventory.ItemRedstoneLamp {
		blockID = inventory.RedstoneLampOff
	}
	existing := e.GetBlock(pos.X, pos.Y, pos.Z)
	if itemID, facing, _, hinge, upper, isDoor := inventory.WoodDoorStateProperties(blockID); isDoor {
		if upper || pos.Y <= 0 || !inventory.IsReplaceableBlock(existing) || !IsSolidBlock(e.GetBlock(pos.X, pos.Y-1, pos.Z)) {
			return false
		}
		upperPos := world.BlockPos{X: pos.X, Y: pos.Y + 1, Z: pos.Z}
		if !world.ValidBlockCoordinates(upperPos.X, upperPos.Y, upperPos.Z) || !inventory.IsReplaceableBlock(e.GetBlock(upperPos.X, upperPos.Y, upperPos.Z)) {
			return false
		}
		lowerState := inventory.WoodDoorBlockState(itemID, facing, false, hinge, false)
		upperState := inventory.WoodDoorBlockState(itemID, facing, false, hinge, true)
		if e.placementIntersectsPlayer(doorPosState{pos: pos, state: lowerState}) || e.placementIntersectsPlayer(doorPosState{pos: upperPos, state: upperState}) {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, lowerState) {
			return false
		}
		if !e.SetBlockChecked(upperPos.X, upperPos.Y, upperPos.Z, upperState) {
			_ = e.SetBlockChecked(pos.X, pos.Y, pos.Z, 0)
			return false
		}
		e.consumePlacedBlockItem(playerID, itemID)
		return true
	}
	if inventory.IsWoodDoorItem(blockID) {
		return false
	}
	if inventory.IsCandleItem(blockID) {
		if existingItem, count, lit, ok := inventory.CandleStateProperties(existing); ok && existingItem == blockID && count < 4 {
			state := inventory.CandleBlockState(existingItem, count+1, lit)
			if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
				return false
			}
			e.consumePlacedBlockItem(playerID, blockID)
			return true
		}
		blockID = inventory.CandleBlockState(blockID, 1, false)
	}
	if inventory.IsPressurePlateState(blockID) {
		if pos.Y <= 0 || !IsSolidBlock(e.GetBlock(pos.X, pos.Y-1, pos.Z)) {
			return false
		}
	}
	if _, _, _, isButton := inventory.ButtonStateProperties(blockID); isButton {
		sx, sy, sz, _ := inventory.ButtonSupportOffset(blockID)
		if !world.ValidBlockCoordinates(pos.X+sx, pos.Y+sy, pos.Z+sz) || !IsSolidBlock(e.GetBlock(pos.X+sx, pos.Y+sy, pos.Z+sz)) {
			return false
		}
	}
	if _, _, _, isLever := inventory.LeverStateProperties(blockID); isLever {
		sx, sy, sz, _ := inventory.LeverSupportOffset(blockID)
		if !world.ValidBlockCoordinates(pos.X+sx, pos.Y+sy, pos.Z+sz) || !IsSolidBlock(e.GetBlock(pos.X+sx, pos.Y+sy, pos.Z+sz)) {
			return false
		}
	}
	if _, _, isWire := inventory.RedstoneWireStateProperties(blockID); isWire {
		if pos.Y <= world.MinWorldY || !IsSolidBlock(e.GetBlock(pos.X, pos.Y-1, pos.Z)) {
			return false
		}
	}
	if inventory.IsRepeaterBlock(blockID) {
		if pos.Y <= world.MinWorldY || !IsSolidBlock(e.GetBlock(pos.X, pos.Y-1, pos.Z)) {
			return false
		}
	}
	if inventory.IsComparatorBlock(blockID) {
		if pos.Y <= world.MinWorldY || !IsSolidBlock(e.GetBlock(pos.X, pos.Y-1, pos.Z)) {
			return false
		}
		if blockID == inventory.ItemComparator {
			blockID = inventory.ComparatorPlacementState(0)
		}
	}
	if !inventory.IsReplaceableBlock(existing) {
		existingItem, existingIsSlab := inventory.SlabItemForBlockState(existing)
		placedItem, placedIsSlab := inventory.SlabItemForBlockState(blockID)
		if !inventory.IsDoubleSlabState(blockID) || !existingIsSlab || !placedIsSlab || existingItem != placedItem || inventory.IsDoubleSlabState(existing) {
			return false
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, blockID) {
			return false
		}
		e.consumePlacedBlockItem(playerID, placedItem)
		return true
	}
	below := e.GetBlock(pos.X, pos.Y-1, pos.Z)
	if inventory.IsTorch(blockID) && (pos.Y <= world.MinWorldY || !IsSolidBlock(below)) {
		return false // Torches require a sturdy block beneath them in this placement path.
	}
	if inventory.IsLeafLitter(blockID) && (pos.Y <= world.MinWorldY || !IsSolidBlock(below)) {
		return false
	}
	if (inventory.IsCoralPlantBlock(blockID) || inventory.IsCoralFanBlock(blockID)) && (pos.Y <= world.MinWorldY || !IsSolidBlock(below)) {
		return false
	}
	if inventory.IsLiveCoralBlock(blockID) && (inventory.IsCoralPlantBlock(blockID) || inventory.IsCoralFanBlock(blockID)) && !e.hasWaterAtOrAdjacent(pos, existing) {
		return false
	}
	if inventory.IsFlowerPlantBlock(blockID) && (pos.Y <= world.MinWorldY || !inventory.IsFlowerSoilBlock(below)) {
		return false // Flowers require a vanilla flower-supporting soil block.
	}
	if (inventory.IsBush(blockID) || inventory.IsCactusFlower(blockID)) && (pos.Y <= world.MinWorldY || !IsSolidBlock(below)) {
		return false // Bushes and cactus flowers require a supporting top face.
	}
	if inventory.IsDryGrass(blockID) && (pos.Y <= world.MinWorldY || !inventory.IsDryVegetationSupport(below)) {
		return false // Dry grass only grows on the vanilla dry-vegetation substrate tags.
	}
	if inventory.IsAdditionalTreeSapling(blockID) && (pos.Y <= world.MinWorldY || !inventory.IsFlowerSoilBlock(below)) {
		return false // Tree saplings and azalea bushes need a valid dirt-like substrate.
	}
	if _, facing, _, isShelfMushroom := inventory.ShelfMushroomStateProperties(blockID); isShelfMushroom {
		offsets := [4][2]int32{{0, 1}, {-1, 0}, {0, -1}, {1, 0}}
		offset := offsets[facing]
		sx, sz := pos.X+offset[0], pos.Z+offset[1]
		if !world.ValidBlockCoordinates(sx, pos.Y, sz) || !IsSolidBlock(e.GetBlock(sx, pos.Y, sz)) {
			return false // Shelf mushrooms attach to a sturdy horizontal face.
		}
	}
	if (blockID == 10100 || inventory.IsCushionBlock(blockID) || inventory.IsCandleBlock(blockID) || inventory.IsThinCarpetBlock(blockID)) && (pos.Y <= world.MinWorldY || !IsSolidBlock(below) || (inventory.IsThinCarpetBlock(blockID) && inventory.IsThinCarpetBlock(below))) {
		return false // Red shrubs, cushions, candles, and carpets need a solid block beneath them.
	}

	// For solid blocks, prevent placing inside living players
	if IsSolidBlock(blockID) {
		blockBoxes := BlockCollisionAABBsAt(blockID, pos.X, pos.Y, pos.Z, e.GetBlock)

		e.mu.RLock()
		for _, p := range e.Players {
			if p.IsAlive {
				playerBox := NewPlayerAABB(p.Position)
				for _, blockBox := range blockBoxes {
					if PlacementIntersects(playerBox, blockBox) {
						e.mu.RUnlock()
						return false // cannot place inside player
					}
				}
			}
		}
		e.mu.RUnlock()
	}

	if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, blockID) {
		return false
	}

	// Decrement the inventory item represented by this block state (creative
	// mode does not consume items).
	e.consumePlacedBlockItem(playerID, inventory.BlockItemForState(blockID))

	if blockID == inventory.RedstoneLampOff {
		e.mu.Lock()
		e.refreshRedstoneLampLocked(pos)
		e.mu.Unlock()
	}

	if inventory.IsFurnaceBlock(blockID) {
		e.mu.Lock()
		if e.furnaces == nil {
			e.furnaces = make(map[FurnaceKey]*inventory.FurnaceBlockEntity)
		}
		furnace := inventory.NewFurnaceBlockEntity()
		furnace.Kind = inventory.FurnaceKindForBlock(blockID)
		if furnace.Kind != inventory.FurnaceNormal {
			furnace.CookTimeTotal = 100
		}
		e.furnaces[FurnaceKey{Dimension: e.CurrentDimension, Position: pos}] = furnace
		e.mu.Unlock()
	}
	return true
}

func isHangingSignSupport(blockID int32) bool {
	return IsSolidBlock(blockID) || inventory.IsFenceBlock(blockID) || inventory.HangingSignSupportUsesVChains(blockID)
}

// HarvestCaveVineBerries collects one glow berry without breaking the vine.
func (e *Engine) HarvestCaveVineBerries(playerID int32, pos world.BlockPos) bool {
	state := e.GetBlock(pos.X, pos.Y, pos.Z)
	head, berries, ok := inventory.CaveVinesStateProperties(state)
	if !ok || !berries || !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.CaveVinesState(head, false)) {
		return false
	}
	e.mu.Lock()
	e.giveItemOrDropLocked(playerID, inventory.ItemGlowBerries, 1, pos)
	e.mu.Unlock()
	return true
}

// ApplyGlowBerriesToCaveVine adds berries to an existing unfruited vine.
func (e *Engine) ApplyGlowBerriesToCaveVine(playerID int32, pos world.BlockPos) bool {
	state := e.GetBlock(pos.X, pos.Y, pos.Z)
	head, berries, ok := inventory.CaveVinesStateProperties(state)
	if !ok || berries || !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.CaveVinesState(head, true)) {
		return false
	}
	e.consumePlacedBlockItem(playerID, inventory.ItemGlowBerries)
	return true
}

func (e *Engine) removeUnsupportedCarpetAbove(pos world.BlockPos) int32 {
	if pos.Y >= world.MaxWorldY {
		return 0
	}
	above := world.BlockPos{X: pos.X, Y: pos.Y + 1, Z: pos.Z}
	carpet := e.GetBlock(above.X, above.Y, above.Z)
	if !inventory.IsThinCarpetBlock(carpet) || IsSolidBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) {
		return 0
	}
	if e.SetBlockChecked(above.X, above.Y, above.Z, 0) {
		return carpet
	}
	return 0
}

// removeUnsupportedPointedDripstone removes vertical pointed-dripstone runs
// whose solid anchor was just mined. Each falling segment drops as an item;
// waterlogged segments leave their source water behind.
func (e *Engine) removeUnsupportedPointedDripstone(support world.BlockPos) int {
	removed := 0
	for _, direction := range []bool{true, false} { // ceiling-hanging first, then floor-growing
		yOffset := int32(1)
		if direction {
			yOffset = -1
		}
		pos := world.BlockPos{X: support.X, Y: support.Y + yOffset, Z: support.Z}
		for world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) && pos.Y > world.MinWorldY && pos.Y < world.MaxWorldY {
			state := e.GetBlock(pos.X, pos.Y, pos.Z)
			down, _, waterlogged, ok := inventory.PointedDripstoneStateProperties(state)
			if !ok || down != direction {
				break
			}
			anchorY := pos.Y - 1
			if direction {
				anchorY = pos.Y + 1
			}
			anchor := e.GetBlock(pos.X, anchorY, pos.Z)
			anchorDown, _, _, isPointedDripstone := inventory.PointedDripstoneStateProperties(anchor)
			if IsSolidBlock(anchor) || isPointedDripstone && anchorDown == direction {
				break
			}
			replacement := int32(0)
			if waterlogged {
				replacement = inventory.FluidBlockState(false, 0)
			}
			if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, replacement) {
				break
			}
			removed++
			pos.Y += yOffset
		}
	}
	return removed
}

func (e *Engine) removeUnsupportedSulfurSpike(support world.BlockPos) int {
	removed := 0
	for _, down := range []bool{true, false} {
		yOffset := int32(1)
		if down {
			yOffset = -1
		}
		pos := world.BlockPos{X: support.X, Y: support.Y + yOffset, Z: support.Z}
		for world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) && pos.Y > world.MinWorldY && pos.Y < world.MaxWorldY {
			state := e.GetBlock(pos.X, pos.Y, pos.Z)
			segmentDown, _, waterlogged, ok := inventory.SulfurSpikeStateProperties(state)
			if !ok || segmentDown != down {
				break
			}
			anchorY := pos.Y - 1
			if down {
				anchorY = pos.Y + 1
			}
			anchor := e.GetBlock(pos.X, anchorY, pos.Z)
			anchorDown, _, _, isSpike := inventory.SulfurSpikeStateProperties(anchor)
			if IsSolidBlock(anchor) || isSpike && anchorDown == down {
				break
			}
			replacement := int32(0)
			if waterlogged {
				replacement = inventory.FluidBlockState(false, 0)
			}
			if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, replacement) {
				break
			}
			removed++
			pos.Y += yOffset
		}
	}
	return removed
}

func (e *Engine) updateSulfurSpikeColumn(placed world.BlockPos, down bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.updateSulfurSpikeColumnLocked(placed, down)
}

// updateSulfurSpikeColumnLocked updates a sulfur spike chain while Engine.mu
// is held. Random ticks use this helper to avoid re-entering public locking APIs.
func (e *Engine) updateSulfurSpikeColumnLocked(placed world.BlockPos, down bool) {
	if down {
		for placed.Y < world.MaxWorldY {
			nextDown, _, _, ok := inventory.SulfurSpikeStateProperties(e.getBlockLocked(placed.X, placed.Y+1, placed.Z))
			if !ok || !nextDown {
				break
			}
			placed.Y++
		}
	} else {
		for placed.Y > world.MinWorldY {
			nextDown, _, _, ok := inventory.SulfurSpikeStateProperties(e.getBlockLocked(placed.X, placed.Y-1, placed.Z))
			if !ok || nextDown {
				break
			}
			placed.Y--
		}
	}
	minY, maxY := placed.Y, placed.Y
	for minY > world.MinWorldY {
		nextDown, _, _, ok := inventory.SulfurSpikeStateProperties(e.getBlockLocked(placed.X, minY-1, placed.Z))
		if !ok || nextDown != down {
			break
		}
		minY--
	}
	for maxY < world.MaxWorldY {
		nextDown, _, _, ok := inventory.SulfurSpikeStateProperties(e.getBlockLocked(placed.X, maxY+1, placed.Z))
		if !ok || nextDown != down {
			break
		}
		maxY++
	}
	anchorY := maxY + 1
	if !down {
		anchorY = minY - 1
	}
	if !IsSolidBlock(e.getBlockLocked(placed.X, anchorY, placed.Z)) {
		return
	}
	length := int(maxY - minY + 1)
	for index := 0; index < length; index++ {
		y := minY + int32(index)
		if down {
			y = maxY - int32(index)
		}
		thickness := inventory.DripstoneTip
		if length > 1 {
			switch {
			case index == 0:
				thickness = inventory.DripstoneBase
			case index == length-1:
				thickness = inventory.DripstoneTip
			case index == 1:
				thickness = inventory.DripstoneFrustum
			default:
				thickness = inventory.DripstoneMiddle
			}
		}
		_, _, waterlogged, _ := inventory.SulfurSpikeStateProperties(e.getBlockLocked(placed.X, y, placed.Z))
		e.setBlockLocked(placed.X, y, placed.Z, inventory.SulfurSpikeBlockState(down, thickness, waterlogged))
	}
	tipY := maxY
	if down {
		tipY = minY
	}
	opposingY := tipY + 1
	if down {
		opposingY = tipY - 1
	}
	opposing := e.getBlockLocked(placed.X, opposingY, placed.Z)
	opposingDown, _, opposingWet, opposingOK := inventory.SulfurSpikeStateProperties(opposing)
	if !opposingOK || opposingDown == down {
		return
	}
	currentTip := e.getBlockLocked(placed.X, tipY, placed.Z)
	_, _, currentWet, currentOK := inventory.SulfurSpikeStateProperties(currentTip)
	if currentOK {
		e.setBlockLocked(placed.X, tipY, placed.Z, inventory.SulfurSpikeBlockState(down, inventory.DripstoneTipMerge, currentWet))
		e.setBlockLocked(placed.X, opposingY, placed.Z, inventory.SulfurSpikeBlockState(opposingDown, inventory.DripstoneTipMerge, opposingWet))
	}
}

// updatePointedDripstoneColumn assigns the segment shape from its supported
// end toward the pointed end, and merges two opposing tips that meet.
func (e *Engine) updatePointedDripstoneColumn(placed world.BlockPos, down bool) {
	if down {
		for placed.Y < world.MaxWorldY {
			next := e.GetBlock(placed.X, placed.Y+1, placed.Z)
			nextDown, _, _, ok := inventory.PointedDripstoneStateProperties(next)
			if !ok || !nextDown {
				break
			}
			placed.Y++
		}
	} else {
		for placed.Y > world.MinWorldY {
			next := e.GetBlock(placed.X, placed.Y-1, placed.Z)
			nextDown, _, _, ok := inventory.PointedDripstoneStateProperties(next)
			if !ok || nextDown {
				break
			}
			placed.Y--
		}
	}
	minY, maxY := placed.Y, placed.Y
	for minY > world.MinWorldY {
		state := e.GetBlock(placed.X, minY-1, placed.Z)
		nextDown, _, _, ok := inventory.PointedDripstoneStateProperties(state)
		if !ok || nextDown != down {
			break
		}
		minY--
	}
	for maxY < world.MaxWorldY {
		state := e.GetBlock(placed.X, maxY+1, placed.Z)
		nextDown, _, _, ok := inventory.PointedDripstoneStateProperties(state)
		if !ok || nextDown != down {
			break
		}
		maxY++
	}
	anchorY := maxY + 1
	if !down {
		anchorY = minY - 1
	}
	if !IsSolidBlock(e.GetBlock(placed.X, anchorY, placed.Z)) {
		return
	}

	length := int(maxY - minY + 1)
	for index := 0; index < length; index++ {
		y := minY + int32(index)
		if down {
			y = maxY - int32(index)
		}
		thickness := inventory.DripstoneTip
		if length > 1 {
			switch {
			case index == 0:
				thickness = inventory.DripstoneBase
			case index == length-1:
				thickness = inventory.DripstoneTip
			case index == 1:
				thickness = inventory.DripstoneFrustum
			default:
				thickness = inventory.DripstoneMiddle
			}
		}
		state := e.GetBlock(placed.X, y, placed.Z)
		_, _, waterlogged, _ := inventory.PointedDripstoneStateProperties(state)
		_ = e.SetBlockChecked(placed.X, y, placed.Z, inventory.PointedDripstoneBlockState(down, thickness, waterlogged))
	}

	tipY := maxY
	if down {
		tipY = minY
	}
	opposingY := tipY + 1
	if down {
		opposingY = tipY - 1
	}
	opposing := e.GetBlock(placed.X, opposingY, placed.Z)
	opposingDown, _, opposingWet, opposingOK := inventory.PointedDripstoneStateProperties(opposing)
	if !opposingOK || opposingDown == down {
		return
	}
	currentTip := e.GetBlock(placed.X, tipY, placed.Z)
	_, _, currentWet, currentOK := inventory.PointedDripstoneStateProperties(currentTip)
	if currentOK {
		_ = e.SetBlockChecked(placed.X, tipY, placed.Z, inventory.PointedDripstoneBlockState(down, inventory.DripstoneTipMerge, currentWet))
		_ = e.SetBlockChecked(placed.X, opposingY, placed.Z, inventory.PointedDripstoneBlockState(opposingDown, inventory.DripstoneTipMerge, opposingWet))
	}
}

func (e *Engine) removeUnsupportedIcicle(support world.BlockPos) int {
	removed := 0
	for _, down := range []bool{true, false} {
		offset := int32(1)
		if down {
			offset = -1
		}
		pos := world.BlockPos{X: support.X, Y: support.Y + offset, Z: support.Z}
		for world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) && pos.Y > world.MinWorldY && pos.Y < world.MaxWorldY {
			state := e.GetBlock(pos.X, pos.Y, pos.Z)
			segmentDown, _, _, ok := inventory.IcicleStateProperties(state)
			if !ok || segmentDown != down {
				break
			}
			anchorY := pos.Y - 1
			if down {
				anchorY = pos.Y + 1
			}
			anchor := e.GetBlock(pos.X, anchorY, pos.Z)
			anchorDown, _, _, isIcicle := inventory.IcicleStateProperties(anchor)
			if IsSolidBlock(anchor) || isIcicle && anchorDown == down {
				break
			}
			if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, 0) {
				break
			}
			removed++
			pos.Y += offset
		}
	}
	return removed
}

func (e *Engine) updateIcicleColumn(placed world.BlockPos, down bool) {
	if down {
		for placed.Y < world.MaxWorldY {
			nextDown, _, _, ok := inventory.IcicleStateProperties(e.GetBlock(placed.X, placed.Y+1, placed.Z))
			if !ok || !nextDown {
				break
			}
			placed.Y++
		}
	} else {
		for placed.Y > world.MinWorldY {
			nextDown, _, _, ok := inventory.IcicleStateProperties(e.GetBlock(placed.X, placed.Y-1, placed.Z))
			if !ok || nextDown {
				break
			}
			placed.Y--
		}
	}
	minY, maxY := placed.Y, placed.Y
	for minY > world.MinWorldY {
		nextDown, _, _, ok := inventory.IcicleStateProperties(e.GetBlock(placed.X, minY-1, placed.Z))
		if !ok || nextDown != down {
			break
		}
		minY--
	}
	for maxY < world.MaxWorldY {
		nextDown, _, _, ok := inventory.IcicleStateProperties(e.GetBlock(placed.X, maxY+1, placed.Z))
		if !ok || nextDown != down {
			break
		}
		maxY++
	}
	anchorY := maxY + 1
	if !down {
		anchorY = minY - 1
	}
	if !IsSolidBlock(e.GetBlock(placed.X, anchorY, placed.Z)) {
		return
	}
	length := int(maxY - minY + 1)
	for index := 0; index < length; index++ {
		y := minY + int32(index)
		if down {
			y = maxY - int32(index)
		}
		thickness := inventory.DripstoneTip
		attached := index == 0
		if length > 1 {
			switch {
			case index == 0:
				thickness = inventory.DripstoneBase
			case index == length-1:
				thickness = inventory.DripstoneTip
			case index == 1:
				thickness = inventory.DripstoneFrustum
			default:
				thickness = inventory.DripstoneMiddle
			}
		}
		_ = e.SetBlockChecked(placed.X, y, placed.Z, inventory.IcicleBlockState(down, thickness, attached))
	}
	tipY := maxY
	if down {
		tipY = minY
	}
	opposingY := tipY + 1
	if down {
		opposingY = tipY - 1
	}
	opposingDown, _, _, opposingOK := inventory.IcicleStateProperties(e.GetBlock(placed.X, opposingY, placed.Z))
	if !opposingOK || opposingDown == down {
		return
	}
	_ = e.SetBlockChecked(placed.X, tipY, placed.Z, inventory.IcicleBlockState(down, inventory.DripstoneTipMerge, false))
	_ = e.SetBlockChecked(placed.X, opposingY, placed.Z, inventory.IcicleBlockState(opposingDown, inventory.DripstoneTipMerge, false))
}

// removeUnsupportedSeaPickleAbove drops a waterlogged sea pickle back into its
// water cell when the coral support directly below is removed.
func (e *Engine) removeUnsupportedSeaPickleAbove(support world.BlockPos) (int32, int) {
	if support.Y >= world.MaxWorldY {
		return 0, 0
	}
	pos := world.BlockPos{X: support.X, Y: support.Y + 1, Z: support.Z}
	state := e.GetBlock(pos.X, pos.Y, pos.Z)
	count, waterlogged, ok := inventory.SeaPickleStateProperties(state)
	if !ok || inventory.IsCoralBlockOrPlant(e.GetBlock(support.X, support.Y, support.Z)) && IsSolidBlock(e.GetBlock(support.X, support.Y, support.Z)) {
		return 0, 0
	}
	replacement := int32(0)
	if waterlogged {
		replacement = inventory.FluidBlockState(false, 0)
	}
	if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, replacement) {
		return 0, 0
	}
	return inventory.ItemSeaPickle, count
}

// removeUnsupportedLantern checks the two vertical faces whose support may
// have just been removed: floor lanterns above and hanging lanterns below.
func (e *Engine) removeUnsupportedLantern(support world.BlockPos) int32 {
	if support.Y < world.MaxWorldY {
		above := world.BlockPos{X: support.X, Y: support.Y + 1, Z: support.Z}
		state := e.GetBlock(above.X, above.Y, above.Z)
		itemID, hanging, waterlogged, ok := inventory.LanternStateProperties(state)
		if ok && !hanging && !IsSolidBlock(e.GetBlock(support.X, support.Y, support.Z)) {
			replacement := int32(0)
			if waterlogged {
				replacement = inventory.FluidBlockState(false, 0)
			}
			if e.SetBlockChecked(above.X, above.Y, above.Z, replacement) {
				return itemID
			}
		}
	}
	if support.Y > world.MinWorldY {
		below := world.BlockPos{X: support.X, Y: support.Y - 1, Z: support.Z}
		state := e.GetBlock(below.X, below.Y, below.Z)
		itemID, hanging, waterlogged, ok := inventory.LanternStateProperties(state)
		if ok && hanging && !IsSolidBlock(e.GetBlock(support.X, support.Y, support.Z)) {
			replacement := int32(0)
			if waterlogged {
				replacement = inventory.FluidBlockState(false, 0)
			}
			if e.SetBlockChecked(below.X, below.Y, below.Z, replacement) {
				return itemID
			}
		}
	}
	return 0
}

func (e *Engine) removeUnsupportedGlowLichen(support world.BlockPos) {
	candidates := []struct {
		dx, dy, dz int32
		face       uint8
	}{{0, 1, 0, inventory.LichenFaceUp}, {0, -1, 0, inventory.LichenFaceDown}, {0, 0, -1, inventory.LichenFaceSouth}, {0, 0, 1, inventory.LichenFaceNorth}, {-1, 0, 0, inventory.LichenFaceEast}, {1, 0, 0, inventory.LichenFaceWest}}
	for _, candidate := range candidates {
		pos := world.BlockPos{X: support.X + candidate.dx, Y: support.Y + candidate.dy, Z: support.Z + candidate.dz}
		faces, waterlogged, ok := inventory.GlowLichenStateProperties(e.GetBlock(pos.X, pos.Y, pos.Z))
		if !ok || faces&candidate.face == 0 {
			continue
		}
		faces &^= candidate.face
		replacement := int32(0)
		if faces != 0 {
			replacement = inventory.GlowLichenBlockState(faces, waterlogged)
		} else if waterlogged {
			replacement = inventory.FluidBlockState(false, 0)
		}
		_ = e.SetBlockChecked(pos.X, pos.Y, pos.Z, replacement)
	}
}

func (e *Engine) removeUnsupportedSculkVein(support world.BlockPos) {
	candidates := []struct {
		dx, dy, dz int32
		face       uint8
	}{{0, 1, 0, inventory.LichenFaceUp}, {0, -1, 0, inventory.LichenFaceDown}, {0, 0, -1, inventory.LichenFaceSouth}, {0, 0, 1, inventory.LichenFaceNorth}, {-1, 0, 0, inventory.LichenFaceEast}, {1, 0, 0, inventory.LichenFaceWest}}
	for _, candidate := range candidates {
		pos := world.BlockPos{X: support.X + candidate.dx, Y: support.Y + candidate.dy, Z: support.Z + candidate.dz}
		faces, waterlogged, ok := inventory.SculkVeinStateProperties(e.GetBlock(pos.X, pos.Y, pos.Z))
		if !ok || faces&candidate.face == 0 {
			continue
		}
		faces &^= candidate.face
		replacement := int32(0)
		if faces != 0 {
			replacement = inventory.SculkVeinBlockState(faces, waterlogged)
		} else if waterlogged {
			replacement = inventory.FluidBlockState(false, 0)
		}
		_ = e.SetBlockChecked(pos.X, pos.Y, pos.Z, replacement)
	}
}

type unsupportedAmethystBudDrop struct {
	itemID int32
	count  int
	pos    world.BlockPos
}

func (e *Engine) removeUnsupportedAmethystBuds(support world.BlockPos) []unsupportedAmethystBudDrop {
	candidates := [...]world.BlockPos{
		{Y: 1}, {Y: -1}, {Z: 1}, {Z: -1}, {X: 1}, {X: -1},
	}
	drops := make([]unsupportedAmethystBudDrop, 0, len(candidates))
	for _, candidate := range candidates {
		pos := world.BlockPos{X: support.X + candidate.X, Y: support.Y + candidate.Y, Z: support.Z + candidate.Z}
		state := e.GetBlock(pos.X, pos.Y, pos.Z)
		itemID, facing, waterlogged, ok := inventory.AmethystBudStateProperties(state)
		if !ok {
			continue
		}
		var dx, dy, dz int32
		switch facing {
		case inventory.AmethystBudDown:
			dy = 1
		case inventory.AmethystBudUp:
			dy = -1
		case inventory.AmethystBudNorth:
			dz = 1
		case inventory.AmethystBudSouth:
			dz = -1
		case inventory.AmethystBudWest:
			dx = 1
		case inventory.AmethystBudEast:
			dx = -1
		}
		if pos.X+dx != support.X || pos.Y+dy != support.Y || pos.Z+dz != support.Z {
			continue
		}
		replacement := int32(0)
		if waterlogged {
			replacement = inventory.FluidBlockState(false, 0)
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, replacement) {
			continue
		}
		drop := unsupportedAmethystBudDrop{itemID: itemID, count: 1, pos: pos}
		if itemID == inventory.ItemAmethystCluster {
			drop.itemID, drop.count = inventory.ItemAmethystShard, 4
		} else {
			continue
		}
		drops = append(drops, drop)
	}
	return drops
}

func (e *Engine) removeUnsupportedIceCrystals(support world.BlockPos) []world.BlockPos {
	candidates := [...]world.BlockPos{{Y: 1}, {Y: -1}, {Z: 1}, {Z: -1}, {X: 1}, {X: -1}}
	drops := make([]world.BlockPos, 0, len(candidates))
	for _, offset := range candidates {
		pos := world.BlockPos{X: support.X + offset.X, Y: support.Y + offset.Y, Z: support.Z + offset.Z}
		facing, ok := inventory.IceCrystalStateProperties(e.GetBlock(pos.X, pos.Y, pos.Z))
		if !ok {
			continue
		}
		var dx, dy, dz int32
		switch facing {
		case inventory.AmethystBudDown:
			dy = 1
		case inventory.AmethystBudUp:
			dy = -1
		case inventory.AmethystBudNorth:
			dz = 1
		case inventory.AmethystBudSouth:
			dz = -1
		case inventory.AmethystBudWest:
			dx = 1
		case inventory.AmethystBudEast:
			dx = -1
		}
		if pos.X+dx != support.X || pos.Y+dy != support.Y || pos.Z+dz != support.Z {
			continue
		}
		if e.SetBlockChecked(pos.X, pos.Y, pos.Z, 0) {
			drops = append(drops, pos)
		}
	}
	return drops
}

func (e *Engine) removeUnsupportedFlowerAbove(pos world.BlockPos) int32 {
	if pos.Y >= world.MaxWorldY {
		return 0
	}
	above := world.BlockPos{X: pos.X, Y: pos.Y + 1, Z: pos.Z}
	flowerState := e.GetBlock(above.X, above.Y, above.Z)
	supportState := e.GetBlock(pos.X, pos.Y, pos.Z)
	if inventory.IsBigDripleaf(flowerState) && !inventory.BigDripleafCanStay(supportState) && !isBigDripleafStem(supportState) {
		_, _, wetHead, isHead := inventory.BigDripleafHeadStateProperties(flowerState)
		_, wetStem, isStem := inventory.BigDripleafStemStateProperties(flowerState)
		waterlogged := isHead && wetHead || isStem && wetStem
		removedState := int32(0)
		if waterlogged {
			removedState = inventory.FluidBlockState(false, 0)
		}
		_ = e.SetBlockChecked(above.X, above.Y, above.Z, removedState)
		e.removeBigDripleafAbove(above)
		return 0
	}
	if inventory.IsSmallDripleaf(flowerState) {
		_, _, upper, waterlogged, ok := inventory.SmallDripleafStateProperties(flowerState)
		if ok && !upper && !inventory.SmallDripleafCanStay(e.GetBlock(pos.X, pos.Y, pos.Z), waterlogged) {
			removedState := int32(0)
			if waterlogged {
				removedState = inventory.FluidBlockState(false, 0)
			}
			_ = e.SetBlockChecked(above.X, above.Y, above.Z, removedState)
			upperPos := world.BlockPos{X: above.X, Y: above.Y + 1, Z: above.Z}
			if _, _, pairUpper, pairWaterlogged, pairOK := inventory.SmallDripleafStateProperties(e.GetBlock(upperPos.X, upperPos.Y, upperPos.Z)); pairOK && pairUpper {
				pairRemovedState := int32(0)
				if pairWaterlogged {
					pairRemovedState = inventory.FluidBlockState(false, 0)
				}
				_ = e.SetBlockChecked(upperPos.X, upperPos.Y, upperPos.Z, pairRemovedState)
			}
		}
		return 0 // Support loss never bypasses the shears-only drop rule.
	}
	isFlowerOrSapling := inventory.IsFlowerPlantBlock(flowerState) || inventory.IsAdditionalTreeSapling(flowerState)
	isSupportedShrub := inventory.IsBush(flowerState) || inventory.IsCactusFlower(flowerState)
	if !isFlowerOrSapling && !isSupportedShrub && !inventory.IsDryGrass(flowerState) {
		return 0
	}
	support := e.GetBlock(pos.X, pos.Y, pos.Z)
	if isFlowerOrSapling && inventory.IsFlowerSoilBlock(support) || isSupportedShrub && IsSolidBlock(support) {
		return 0
	}
	if inventory.IsDryGrass(flowerState) && inventory.IsDryVegetationSupport(support) {
		return 0
	}
	flowerItem := inventory.BlockItemForState(flowerState)
	if inventory.IsTallGrassOrLargeFern(flowerItem) {
		flowerItem = e.tallGrassDrop(flowerItem, inventory.ItemAir)
	}
	itemID, upper, isTallFlower := inventory.TallFlowerStateProperties(flowerState)
	if isTallFlower && !upper {
		upperPos := world.BlockPos{X: above.X, Y: above.Y + 1, Z: above.Z}
		upperState, _ := inventory.TallFlowerBlockState(itemID, true)
		if e.GetBlock(upperPos.X, upperPos.Y, upperPos.Z) == upperState {
			_ = e.SetBlockChecked(upperPos.X, upperPos.Y, upperPos.Z, 0)
		}
	}
	if e.SetBlockChecked(above.X, above.Y, above.Z, 0) {
		return flowerItem
	}
	return 0
}

func (e *Engine) removeUnsupportedTorchAbove(pos world.BlockPos) int32 {
	if pos.Y >= world.MaxWorldY || IsSolidBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) {
		return 0
	}
	above := world.BlockPos{X: pos.X, Y: pos.Y + 1, Z: pos.Z}
	state := e.GetBlock(above.X, above.Y, above.Z)
	if !inventory.IsTorch(state) || !e.SetBlockChecked(above.X, above.Y, above.Z, inventory.ItemAir) {
		return 0
	}
	return inventory.BlockItemForState(state)
}

func (e *Engine) removeUnsupportedCeilingPlantBelow(pos world.BlockPos) int32 {
	if pos.Y <= world.MinWorldY {
		return 0
	}
	blossomPos := world.BlockPos{X: pos.X, Y: pos.Y - 1, Z: pos.Z}
	plantID := e.GetBlock(blossomPos.X, blossomPos.Y, blossomPos.Z)
	if !inventory.IsCeilingPlant(plantID) || IsSolidBlock(e.GetBlock(pos.X, pos.Y, pos.Z)) {
		return 0
	}
	if e.SetBlockChecked(blossomPos.X, blossomPos.Y, blossomPos.Z, 0) {
		return inventory.CeilingPlantItem(plantID)
	}
	return 0
}

func (e *Engine) hasWaterAtOrAdjacent(pos world.BlockPos, targetBlock int32) bool {
	if inventory.IsWaterBlock(targetBlock) {
		return true
	}
	for _, offset := range [6][3]int32{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}} {
		neighbor := e.GetBlock(pos.X+offset[0], pos.Y+offset[1], pos.Z+offset[2])
		if inventory.IsWaterBlock(neighbor) {
			return true
		}
	}
	return false
}

func (e *Engine) tallGrassDrop(itemID, toolID int32) int32 {
	if !inventory.IsTallGrassOrLargeFern(itemID) {
		return inventory.ItemAir
	}
	if toolID == inventory.ItemShears {
		return itemID
	}
	e.mu.Lock()
	dropsSeed := e.nextRandomTickValueLocked()%8 == 0
	e.mu.Unlock()
	if dropsSeed {
		return 295 // Wheat seeds.
	}
	return inventory.ItemAir
}

func (e *Engine) removeTallFlowerOtherHalf(pos world.BlockPos, blockID int32) {
	_, dy, otherState, ok := inventory.TallFlowerOtherHalf(blockID)
	if !ok || pos.Y+dy < world.MinWorldY || pos.Y+dy > world.MaxWorldY {
		return
	}
	other := world.BlockPos{X: pos.X, Y: pos.Y + dy, Z: pos.Z}
	if e.GetBlock(other.X, other.Y, other.Z) == otherState {
		_ = e.SetBlockChecked(other.X, other.Y, other.Z, 0)
	}
}

func (e *Engine) removeSmallDripleafOtherHalf(pos world.BlockPos, blockID int32) {
	_, facing, upper, _, ok := inventory.SmallDripleafStateProperties(blockID)
	if !ok {
		return
	}
	dy := int32(1)
	if upper {
		dy = -1
	}
	otherPos := world.BlockPos{X: pos.X, Y: pos.Y + dy, Z: pos.Z}
	if otherPos.Y < world.MinWorldY || otherPos.Y > world.MaxWorldY {
		return
	}
	_, otherFacing, otherUpper, waterlogged, otherOK := inventory.SmallDripleafStateProperties(e.GetBlock(otherPos.X, otherPos.Y, otherPos.Z))
	if otherOK && otherFacing == facing && otherUpper != upper {
		otherState := int32(0)
		if waterlogged {
			otherState = inventory.FluidBlockState(false, 0)
		}
		_ = e.SetBlockChecked(otherPos.X, otherPos.Y, otherPos.Z, otherState)
	}
}

func isBigDripleafStem(state int32) bool {
	_, _, ok := inventory.BigDripleafStemStateProperties(state)
	return ok
}

func bigDripleafWaterlogged(state int32) bool {
	if _, waterlogged, ok := inventory.BigDripleafStemStateProperties(state); ok {
		return waterlogged
	}
	if _, _, waterlogged, ok := inventory.BigDripleafHeadStateProperties(state); ok {
		return waterlogged
	}
	return false
}

// Breaking any block in a big dripleaf column breaks the connected plant.
func (e *Engine) removeBigDripleafOtherParts(pos world.BlockPos, brokenState int32) {
	if !inventory.IsBigDripleaf(brokenState) || brokenState == inventory.ItemBigDripleaf {
		return
	}
	e.clearBigDripleafTiltSchedule(pos)
	for _, direction := range [...]int32{-1, 1} {
		for y := pos.Y + direction; y >= world.MinWorldY && y <= world.MaxWorldY; y += direction {
			partPos := world.BlockPos{X: pos.X, Y: y, Z: pos.Z}
			state := e.GetBlock(partPos.X, partPos.Y, partPos.Z)
			if !inventory.IsBigDripleaf(state) || state == inventory.ItemBigDripleaf {
				break
			}
			replacement := int32(0)
			if bigDripleafWaterlogged(state) {
				replacement = inventory.FluidBlockState(false, 0)
			}
			if !e.SetBlockChecked(partPos.X, partPos.Y, partPos.Z, replacement) {
				break
			}
			e.clearBigDripleafTiltSchedule(partPos)
		}
	}
}

func (e *Engine) removeBigDripleafAbove(pos world.BlockPos) {
	for y := pos.Y + 1; y <= world.MaxWorldY; y++ {
		partPos := world.BlockPos{X: pos.X, Y: y, Z: pos.Z}
		state := e.GetBlock(partPos.X, partPos.Y, partPos.Z)
		if !inventory.IsBigDripleaf(state) || state == inventory.ItemBigDripleaf {
			return
		}
		replacement := int32(0)
		if bigDripleafWaterlogged(state) {
			replacement = inventory.FluidBlockState(false, 0)
		}
		if !e.SetBlockChecked(partPos.X, partPos.Y, partPos.Z, replacement) {
			return
		}
		e.clearBigDripleafTiltSchedule(partPos)
	}
}

type doorPosState struct {
	pos   world.BlockPos
	state int32
}

func (e *Engine) placementIntersectsPlayer(candidate doorPosState) bool {
	if !IsSolidBlock(candidate.state) {
		return false
	}
	boxes := BlockCollisionAABBsAt(candidate.state, candidate.pos.X, candidate.pos.Y, candidate.pos.Z, e.GetBlock)
	e.mu.RLock()
	defer e.mu.RUnlock()
	for _, player := range e.Players {
		if !player.IsAlive {
			continue
		}
		playerBox := NewPlayerAABB(player.Position)
		for _, box := range boxes {
			if PlacementIntersects(playerBox, box) {
				return true
			}
		}
	}
	return false
}

// SetCandleLit changes the lit state of a placed candle cluster.
func (e *Engine) SetCandleLit(pos world.BlockPos, lit bool) bool {
	itemID, count, currentLit, ok := inventory.CandleStateProperties(e.GetBlock(pos.X, pos.Y, pos.Z))
	if !ok || currentLit == lit {
		return false
	}
	return e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.CandleBlockState(itemID, count, lit))
}

func (e *Engine) SetFenceGateOpen(pos world.BlockPos, open bool) bool {
	itemID, facing, currentOpen, inWall, ok := inventory.FenceGateStateProperties(e.GetBlock(pos.X, pos.Y, pos.Z))
	if !ok || currentOpen == open {
		return false
	}
	return e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.FenceGateBlockState(itemID, facing, open, inWall))
}

func (e *Engine) SetWoodDoorOpen(pos world.BlockPos, open bool) bool {
	state := e.GetBlock(pos.X, pos.Y, pos.Z)
	itemID, facing, currentOpen, hinge, upper, ok := inventory.WoodDoorStateProperties(state)
	if !ok || currentOpen == open {
		return false
	}
	lowerPos, upperPos := pos, pos
	if upper {
		lowerPos.Y--
	} else {
		upperPos.Y++
	}
	lowerState := e.GetBlock(lowerPos.X, lowerPos.Y, lowerPos.Z)
	upperState := e.GetBlock(upperPos.X, upperPos.Y, upperPos.Z)
	if lowerID, lowerFacing, _, lowerHinge, lowerUpper, valid := inventory.WoodDoorStateProperties(lowerState); !valid || lowerID != itemID || lowerFacing != facing || lowerHinge != hinge || lowerUpper {
		return false
	}
	if upperID, upperFacing, _, upperHinge, upperHalf, valid := inventory.WoodDoorStateProperties(upperState); !valid || upperID != itemID || upperFacing != facing || upperHinge != hinge || !upperHalf {
		return false
	}
	if !e.SetBlockChecked(lowerPos.X, lowerPos.Y, lowerPos.Z, inventory.WoodDoorBlockState(itemID, facing, open, hinge, false)) {
		return false
	}
	if !e.SetBlockChecked(upperPos.X, upperPos.Y, upperPos.Z, inventory.WoodDoorBlockState(itemID, facing, open, hinge, true)) {
		_ = e.SetBlockChecked(lowerPos.X, lowerPos.Y, lowerPos.Z, lowerState)
		return false
	}
	return true
}

func (e *Engine) removeWoodDoorOtherHalf(pos world.BlockPos, brokenState int32) {
	itemID, facing, _, hinge, upper, ok := inventory.WoodDoorStateProperties(brokenState)
	if !ok {
		return
	}
	otherPos := pos
	if upper {
		otherPos.Y--
	} else {
		otherPos.Y++
	}
	otherState := e.GetBlock(otherPos.X, otherPos.Y, otherPos.Z)
	otherItem, otherFacing, _, otherHinge, otherUpper, valid := inventory.WoodDoorStateProperties(otherState)
	if valid && otherItem == itemID && otherFacing == facing && otherHinge == hinge && otherUpper != upper {
		_ = e.SetBlockChecked(otherPos.X, otherPos.Y, otherPos.Z, 0)
	}
}

func (e *Engine) SetWoodTrapdoorOpen(pos world.BlockPos, open bool) bool {
	itemID, facing, currentOpen, top, ok := inventory.WoodTrapdoorStateProperties(e.GetBlock(pos.X, pos.Y, pos.Z))
	if !ok || currentOpen == open {
		return false
	}
	return e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.WoodTrapdoorBlockState(itemID, facing, open, top))
}

// SetIronTrapdoorPowered applies the redstone-controlled open state. Iron
// trapdoors are intentionally not toggled by the player's use action.
func (e *Engine) SetIronTrapdoorPowered(pos world.BlockPos, powered bool) bool {
	facing, open, top, ok := inventory.IronTrapdoorStateProperties(e.GetBlock(pos.X, pos.Y, pos.Z))
	if !ok || open == powered {
		return false
	}
	return e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.IronTrapdoorBlockState(facing, powered, top))
}

func (e *Engine) consumePlacedBlockItem(playerID int32, itemID int32) {
	e.mu.Lock()
	if p, ok := e.Players[playerID]; ok && p.Inventory != nil {
		if p.GameMode != 1 {
			sel := p.Inventory.GetSelectedItem()
			if sel.ItemID == itemID && sel.Count > 0 {
				_ = p.Inventory.RemoveItem(p.Inventory.SelectedHotbar, 1)
			}
		}
	}
	e.mu.Unlock()
}

// UseBoneMealOnRedShrub grows one red shrub in a random adjacent loaded,
// supported position. Bone meal is consumed only after the block update works.
func (e *Engine) UseBoneMealOnRedShrub(playerID int32, pos world.BlockPos) (world.BlockPos, bool) {
	if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return world.BlockPos{}, false
	}
	e.mu.Lock()
	player, ok := e.Players[playerID]
	if !ok || player == nil || player.Inventory == nil || e.CurrentDimension != 0 || e.getBlockLocked(pos.X, pos.Y, pos.Z) != 10100 {
		e.mu.Unlock()
		return world.BlockPos{}, false
	}
	selected := player.Inventory.GetSelectedItem()
	slot := player.Inventory.SelectedHotbar
	if selected.ItemID != inventory.ItemBoneMeal || (player.GameMode != 1 && selected.Count < 1) ||
		player.GameMode != 1 && (slot < 0 || slot >= len(player.Inventory.Slots)) {
		e.mu.Unlock()
		return world.BlockPos{}, false
	}
	start := int(e.nextRandomTickValueLocked() % 4)
	directions := [4][2]int32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	var grown world.BlockPos
	found := false
	for i := 0; i < len(directions); i++ {
		direction := directions[(start+i)%len(directions)]
		candidate := world.BlockPos{X: pos.X + direction[0], Y: pos.Y, Z: pos.Z + direction[1]}
		if !world.ValidBlockCoordinates(candidate.X, candidate.Y, candidate.Z) || candidate.Y <= world.MinWorldY {
			continue
		}
		below := world.BlockPos{X: candidate.X, Y: candidate.Y - 1, Z: candidate.Z}
		if e.World[candidate.ToChunkPos()] == nil || e.World[below.ToChunkPos()] == nil ||
			e.getBlockLocked(candidate.X, candidate.Y, candidate.Z) != 0 || !IsSolidBlock(e.getBlockLocked(below.X, below.Y, below.Z)) {
			continue
		}
		grown, found = candidate, true
		break
	}
	if !found {
		e.mu.Unlock()
		return world.BlockPos{}, false
	}
	// Commit the block mutation and item consumption together so simultaneous
	// uses cannot both grow from a single remaining bone meal.
	e.setBlockLocked(grown.X, grown.Y, grown.Z, 10100)
	if e.getBlockLocked(grown.X, grown.Y, grown.Z) != 10100 {
		e.mu.Unlock()
		return world.BlockPos{}, false
	}
	if player.GameMode != 1 {
		stack := &player.Inventory.Slots[slot]
		stack.Count--
		if stack.Count == 0 {
			*stack = inventory.ItemStack{}
		}
	}
	e.mu.Unlock()
	return grown, true
}

// UseBoneMealOnSeaPickle grows the targeted sea pickle by one up to its
// four-pickle limit, or places one on a nearby underwater coral block.
func (e *Engine) UseBoneMealOnSeaPickle(playerID int32, pos world.BlockPos) ([]world.BlockPos, bool) {
	if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return nil, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil || e.CurrentDimension != 0 {
		return nil, false
	}
	selected := player.Inventory.GetSelectedItem()
	if selected.ItemID != inventory.ItemBoneMeal || player.GameMode != 1 && selected.Count < 1 {
		return nil, false
	}
	candidates := make([]world.BlockPos, 0, 25)
	current := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	center := pos
	if count, _, ok := inventory.SeaPickleStateProperties(current); ok && count < 4 {
		candidates = append(candidates, pos)
	} else {
		if _, _, isPickle := inventory.SeaPickleStateProperties(current); isPickle {
			if pos.Y <= world.MinWorldY {
				return nil, false
			}
			center.Y--
		} else if !inventory.IsCoralBlockOrPlant(current) {
			return nil, false
		}
		for dx := int32(-2); dx <= 2; dx++ {
			for dz := int32(-2); dz <= 2; dz++ {
				base := world.BlockPos{X: center.X + dx, Y: center.Y, Z: center.Z + dz}
				top := world.BlockPos{X: base.X, Y: base.Y + 1, Z: base.Z}
				if !world.ValidBlockCoordinates(top.X, top.Y, top.Z) || e.World[top.ToChunkPos()] == nil || e.World[base.ToChunkPos()] == nil {
					continue
				}
				old := e.getBlockLocked(top.X, top.Y, top.Z)
				_, _, isPickle := inventory.SeaPickleStateProperties(old)
				if inventory.IsCoralBlockOrPlant(e.getBlockLocked(base.X, base.Y, base.Z)) && IsSolidBlock(e.getBlockLocked(base.X, base.Y, base.Z)) && (inventory.IsWaterBlock(old) || isPickle) {
					candidates = append(candidates, top)
				}
			}
		}
	}
	if len(candidates) == 0 {
		return nil, false
	}
	start := int(e.nextRandomTickValueLocked() % uint64(len(candidates)))
	for i := range candidates {
		target := candidates[(start+i)%len(candidates)]
		old := e.getBlockLocked(target.X, target.Y, target.Z)
		newState := int32(0)
		if count, waterlogged, ok := inventory.SeaPickleStateProperties(old); ok {
			if count >= 4 {
				continue
			}
			newState = inventory.SeaPickleBlockState(count+1, waterlogged)
		} else if inventory.IsWaterBlock(old) && target.Y > world.MinWorldY && inventory.IsCoralBlockOrPlant(e.getBlockLocked(target.X, target.Y-1, target.Z)) && IsSolidBlock(e.getBlockLocked(target.X, target.Y-1, target.Z)) {
			newState = inventory.SeaPickleBlockState(1, true)
		} else {
			continue
		}
		e.setBlockLocked(target.X, target.Y, target.Z, newState)
		if e.getBlockLocked(target.X, target.Y, target.Z) != newState {
			return nil, false
		}
		if player.GameMode != 1 {
			slot := player.Inventory.SelectedHotbar
			if slot < 0 || slot >= len(player.Inventory.Slots) || player.Inventory.Slots[slot].ItemID != inventory.ItemBoneMeal || player.Inventory.Slots[slot].Count < 1 {
				return nil, false
			}
			stack := &player.Inventory.Slots[slot]
			stack.Count--
			if stack.Count == 0 {
				*stack = inventory.ItemStack{}
			}
		}
		return []world.BlockPos{target}, true
	}
	return nil, false
}

// UseBoneMealOnDryGrass grows short dry grass in place or spreads tall dry
// grass to one adjacent supported position. Bone meal is consumed on success.
func (e *Engine) UseBoneMealOnDryGrass(playerID int32, pos world.BlockPos) (world.BlockPos, int32, bool) {
	if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return world.BlockPos{}, 0, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil || e.CurrentDimension != 0 {
		return world.BlockPos{}, 0, false
	}
	selected := player.Inventory.GetSelectedItem()
	if selected.ItemID != inventory.ItemBoneMeal || player.GameMode != 1 && selected.Count < 1 {
		return world.BlockPos{}, 0, false
	}
	current := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	newState := int32(0)
	resultPos := pos
	switch current {
	case inventory.ItemDryShortGrass:
		newState = inventory.ItemDryTallGrass
		e.setBlockLocked(pos.X, pos.Y, pos.Z, newState)
	case inventory.ItemDryTallGrass:
		start := int(e.nextRandomTickValueLocked() % 4)
		directions := [4][2]int32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
		for i := range directions {
			direction := directions[(start+i)%len(directions)]
			candidate := world.BlockPos{X: pos.X + direction[0], Y: pos.Y, Z: pos.Z + direction[1]}
			if !world.ValidBlockCoordinates(candidate.X, candidate.Y, candidate.Z) {
				continue
			}
			below := world.BlockPos{X: candidate.X, Y: candidate.Y - 1, Z: candidate.Z}
			if e.World[candidate.ToChunkPos()] == nil || e.World[below.ToChunkPos()] == nil ||
				e.getBlockLocked(candidate.X, candidate.Y, candidate.Z) != 0 ||
				!inventory.IsDryVegetationSupport(e.getBlockLocked(below.X, below.Y, below.Z)) {
				continue
			}
			resultPos, newState = candidate, inventory.ItemDryShortGrass
			e.setBlockLocked(candidate.X, candidate.Y, candidate.Z, newState)
			break
		}
	default:
		return world.BlockPos{}, 0, false
	}
	if newState == 0 {
		return world.BlockPos{}, 0, false
	}
	if player.GameMode != 1 {
		slot := player.Inventory.SelectedHotbar
		if slot < 0 || slot >= len(player.Inventory.Slots) || player.Inventory.Slots[slot].ItemID != inventory.ItemBoneMeal || player.Inventory.Slots[slot].Count < 1 {
			return world.BlockPos{}, 0, false
		}
		player.Inventory.Slots[slot].Count--
		if player.Inventory.Slots[slot].Count == 0 {
			player.Inventory.Slots[slot] = inventory.ItemStack{}
		}
	}
	return resultPos, newState, true
}

// UseBoneMealOnShelfMushroom advances a small shelf mushroom to its large stage.
func (e *Engine) UseBoneMealOnShelfMushroom(playerID int32, pos world.BlockPos) bool {
	if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return false
	}
	e.mu.Lock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil || e.CurrentDimension != 0 {
		e.mu.Unlock()
		return false
	}
	selected := player.Inventory.GetSelectedItem()
	state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	itemID, facing, age, ok := inventory.ShelfMushroomStateProperties(state)
	if selected.ItemID != inventory.ItemBoneMeal || !ok || itemID != inventory.ItemShelfMushroom || age != 0 || (player.GameMode != 1 && selected.Count < 1) {
		e.mu.Unlock()
		return false
	}
	e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.ShelfMushroomBlockState(facing, 1))
	if player.GameMode != 1 {
		slot := player.Inventory.SelectedHotbar
		if slot >= 0 && slot < len(player.Inventory.Slots) {
			stack := &player.Inventory.Slots[slot]
			stack.Count--
			if stack.Count == 0 {
				*stack = inventory.ItemStack{}
			}
		}
	}
	e.mu.Unlock()
	return true
}

func (e *Engine) AddPlayer(username string, uuid [16]byte, spawnPos Vec3) *PlayerEntity {
	if !validPlayerKinematics(spawnPos, 0, 0) {
		spawnPos = Vec3{X: 8.0, Y: 66.0, Z: 8.0}
	}
	e.mu.Lock()
	defer e.mu.Unlock()

	id := e.nextPlayerID
	e.nextPlayerID++

	p := &PlayerEntity{
		ID:         id,
		Username:   username,
		UUID:       uuid,
		Position:   spawnPos,
		SpawnPos:   spawnPos,
		OnGround:   true,
		Health:     20.0,
		Air:        300,
		Hunger:     20,
		Saturation: 5.0,
		IsAlive:    true,
		Inventory:  inventory.NewPlayerInventory(),
	}
	e.Players[id] = p

	select {
	case e.Events <- WorldEvent{
		Type:     "player_join",
		PlayerID: id,
		Position: spawnPos,
		Health:   p.Health,
	}:
	default:
	}

	return p
}

func (e *Engine) RemovePlayer(id int32) {
	e.mu.Lock()
	delete(e.Players, id)
	e.mu.Unlock()

	select {
	case e.Events <- WorldEvent{
		Type:     "player_leave",
		PlayerID: id,
	}:
	default:
	}
}

// SetPlayerArmorProtection updates the simulation snapshot used by damage
// calculations. The caller supplies a value so the engine never reads mutable
// inventory slots while another thread is drawing or editing the GUI.
func (e *Engine) SetPlayerArmorProtection(id int32, protection inventory.ArmorProtection) {
	e.mu.Lock()
	if player, ok := e.Players[id]; ok {
		player.ArmorDefense = max(0, min(20, protection.Defense))
		player.ArmorToughness = float32(math.Max(0, math.Min(20, float64(protection.Toughness))))
	}
	e.mu.Unlock()
}

func armorMitigatesDamage(reason string) bool {
	switch reason {
	case "fall", "starvation", "void", "command", "fatal", "magic", "poison", "wither", "drowning", "suffocation":
		return false
	default:
		return true
	}
}

func mitigatedDamage(amount float32, defense int, toughness float32) float32 {
	if amount <= 0 || defense <= 0 {
		return amount
	}
	effective := float32(defense) - amount/(2+toughness/4)
	minimum := float32(defense) * 0.2
	if effective < minimum {
		effective = minimum
	}
	if effective > 20 {
		effective = 20
	}
	return amount * (1 - effective/25)
}

func (e *Engine) applyPlayerDamageLocked(player *PlayerEntity, amount float32, reason string) bool {
	if player == nil || !player.IsAlive || amount <= 0 || math.IsNaN(float64(amount)) || math.IsInf(float64(amount), 0) {
		return false
	}
	if player.GameMode == 1 && reason != "void" && reason != "command" {
		return false
	}
	if hasFireResistance(player) && isFireDamage(reason) {
		return false
	}
	if reason == "fall" && activeEffectIndex(player, inventory.EffectSlowFalling) >= 0 {
		return false
	}
	if player.HurtTimer > 0 && reason != "void" && reason != "command" && reason != "fatal" {
		return false
	}
	if armorMitigatesDamage(reason) {
		amount = mitigatedDamage(amount, player.ArmorDefense, player.ArmorToughness)
	}
	if reason != "void" && reason != "command" && reason != "fatal" {
		if index := activeEffectIndex(player, inventory.EffectResistance); index >= 0 {
			resistance := float32(min(1.0, 0.2*float64(player.ActiveEffects[index].Amplifier+1)))
			amount *= 1 - resistance
		}
		if player.Absorption > 0 {
			absorbed := min(player.Absorption, amount)
			player.Absorption -= absorbed
			amount -= absorbed
		}
		if amount <= 0 {
			player.HurtTimer = 10
			return true
		}
	}
	player.Health -= amount
	player.HurtTimer = 10
	if activeEffectIndex(player, inventory.EffectInfested) >= 0 {
		e.trySpawnSilverfishFromInfestedHitLocked(player.Position)
	}
	if player.Health > 0 {
		return true
	}
	if reason != "void" && reason != "command" && reason != "fatal" && e.consumeTotemOfUndyingLocked(player) {
		return true
	}
	if activeEffectIndex(player, inventory.EffectOozing) >= 0 {
		e.spawnOozingSlimesLocked(e.CurrentDimension, player.Position)
	}
	if activeEffectIndex(player, inventory.EffectWeaving) >= 0 {
		e.spawnWeavingCobwebsLocked(player.Position)
	}
	if activeEffectIndex(player, inventory.EffectWindCharged) >= 0 {
		e.applyWindBurstLockedWithEvents(player.Position, false)
	}
	player.Health = 0
	player.IsAlive = false
	if snapshot, ok := e.clientPlayers[player.ID]; ok {
		snapshot.IsAlive = false
		e.clientPlayers[player.ID] = snapshot
	}
	select {
	case e.Events <- WorldEvent{Type: "player_death", PlayerID: player.ID}:
	default:
	}
	return true
}

func hasFireResistance(player *PlayerEntity) bool {
	if player == nil {
		return false
	}
	for index := 0; index < player.EffectCount && index < len(player.ActiveEffects); index++ {
		if player.ActiveEffects[index].ID == inventory.EffectFireResistance && player.ActiveEffects[index].DurationTicks > 0 {
			return true
		}
	}
	return false
}

func isFireDamage(reason string) bool {
	switch reason {
	case "fire", "on_fire", "in_fire", "lava", "hot_floor", "campfire":
		return true
	default:
		return false
	}
}

func (e *Engine) DamagePlayer(id int32, amount float32, reason string) {
	e.mu.Lock()
	e.applyPlayerDamageLocked(e.Players[id], amount, reason)
	e.mu.Unlock()
}

// DamagePlayerFrom applies damage with its source position so directional
// defenses such as shields can distinguish frontal hits from attacks behind.
func (e *Engine) DamagePlayerFrom(id int32, amount float32, reason string, source Vec3) {
	e.DamagePlayerFromWithEffect(id, amount, reason, source, nil)
}

// DamagePlayerFromWithEffect applies a directional hit and, if it is not
// blocked by a shield and the player survives, optionally adds a status effect.
func (e *Engine) DamagePlayerFromWithEffect(id int32, amount float32, reason string, source Vec3, effect *inventory.FoodStatusEffect) {
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[id]
	if player != nil && player.ShieldBlocking && !playerHasShield(player) {
		player.ShieldBlocking = false
		if snapshot, ok := e.clientPlayers[id]; ok {
			snapshot.ShieldBlocking = false
			e.clientPlayers[id] = snapshot
		}
	}
	if player != nil && amount > 0 && !math.IsNaN(float64(amount)) && !math.IsInf(float64(amount), 0) &&
		player.ShieldBlocking && playerHasShield(player) && shieldBlocksDamageReason(reason) && shieldFacesSource(player, source) {
		if player.GameMode != 1 {
			if shield := playerShieldStack(player); shield != nil {
				inventory.ApplyToolWearAmount(shield, 1)
			}
		}
		if shield := playerShieldStack(player); shield == nil {
			player.ShieldBlocking = false
		}
		if snapshot, ok := e.clientPlayers[id]; ok {
			snapshot.ShieldBlocking = player.ShieldBlocking
			if player.Inventory != nil {
				inventoryCopy := *player.Inventory
				snapshot.Inventory = &inventoryCopy
			}
			e.clientPlayers[id] = snapshot
		}
		if reason == "skeleton_arrow" {
			select {
			case e.Events <- WorldEvent{Type: "shield_blocked_arrow", PlayerID: id}:
			default:
			}
		}
		return
	}
	e.applyPlayerDamageLocked(player, amount, reason)
	if effect != nil && player != nil && player.IsAlive {
		e.addPlayerEffectLocked(player, *effect)
		if snapshot, ok := e.clientPlayers[id]; ok {
			snapshot.ActiveEffects = player.ActiveEffects
			snapshot.EffectCount = player.EffectCount
			e.clientPlayers[id] = snapshot
		}
	}
}

func shieldBlocksDamageReason(reason string) bool {
	switch reason {
	case "void", "command", "fatal", "fall", "starvation", "magic", "poison", "wither", "drowning", "suffocation":
		return false
	default:
		return true
	}
}

func shieldFacesSource(player *PlayerEntity, source Vec3) bool {
	if player == nil || !validPlayerKinematics(source, 0, 0) ||
		math.IsNaN(float64(player.Yaw)) || math.IsInf(float64(player.Yaw), 0) {
		return false
	}
	dx, dz := source.X-player.Position.X, source.Z-player.Position.Z
	length := math.Hypot(dx, dz)
	if length < 1e-9 {
		return false
	}
	yaw := float64(player.Yaw) * math.Pi / 180
	forwardX, forwardZ := math.Sin(yaw), math.Cos(yaw)
	// Java shields cover a 100-degree horizontal arc in front of the player.
	return (forwardX*dx+forwardZ*dz)/length >= math.Cos(100*math.Pi/180)
}

func (e *Engine) RespawnPlayer(id int32, spawnPos Vec3) {
	if !validPlayerKinematics(spawnPos, 0, 0) {
		return
	}
	e.mu.Lock()
	p, ok := e.Players[id]
	if ok {
		p.Health = 20.0
		p.Hunger = 20
		p.Saturation = 5.0
		p.Exhaustion = 0
		p.RegenTimer = 0
		p.StarveTimer = 0
		p.IsAlive = true
		p.Position = spawnPos
		p.SpawnPos = spawnPos
		p.Velocity = Vec3{}
		p.FallDistance = 0
		p.OnGround = true
		p.Absorption = 0
		p.ActiveEffects = [world.MaxActiveStatusEffects]world.PlayerStatusEffect{}
		p.EffectCount = 0
		if snapshot, ok := e.clientPlayers[id]; ok {
			snapshot.Position = spawnPos
			snapshot.IsAlive = true
			e.clientPlayers[id] = snapshot
		}
	}
	e.mu.Unlock()

	if ok {
		select {
		case e.Events <- WorldEvent{
			Type:     "player_respawn",
			PlayerID: id,
			Position: spawnPos,
			Health:   20.0,
		}:
		default:
		}
	}
}

func (e *Engine) MovePlayer(id int32, pos Vec3, yaw, pitch float32, onGround bool) {
	if !validPlayerKinematics(pos, yaw, pitch) {
		return
	}
	e.mu.Lock()
	p, ok := e.Players[id]
	if ok && p.IsAlive {
		oldPos := p.Position
		// Track fall distance only for server-simulated players (client-driven handles its own)
		if !p.ClientDriven {
			if !onGround && pos.Y < p.Position.Y {
				p.FallDistance += float32(p.Position.Y - pos.Y)
			} else if onGround {
				if p.FallDistance > 3.0 {
					damage := p.FallDistance - 3.0
					e.mu.Unlock()
					e.DamagePlayer(id, damage, "fall")
					e.mu.Lock()
				}
				p.FallDistance = 0
			}
		}

		p.Position = pos
		if onGround && pos != oldPos {
			e.tiltBigDripleafUnderEntityLocked(pos, oldPos, 0.3)
		}
		p.Yaw = yaw
		p.Pitch = pitch
		p.OnGround = onGround
	}
	e.mu.Unlock()

	if ok {
		select {
		case e.Events <- WorldEvent{
			Type:     "player_move",
			PlayerID: id,
			Position: pos,
			Yaw:      yaw,
			Pitch:    pitch,
		}:
		default:
		}
	}
}

// MovePlayerRelative handles movement inputs with authentic AABB voxel collision resolution.
// Prevents any wall or floor clipping, and supports smooth sliding along solid voxel faces.
func (e *Engine) MovePlayerRelative(id int32, delta Vec3, yaw, pitch float32) (Vec3, bool, bool) {
	return e.MovePlayerRelativeWithSneaking(id, delta, yaw, pitch, false)
}

// MovePlayerRelativeWithSneaking resolves player movement and applies landing
// mechanics that depend on the sneak key.
func (e *Engine) MovePlayerRelativeWithSneaking(id int32, delta Vec3, yaw, pitch float32, sneaking bool) (Vec3, bool, bool) {
	return e.movePlayerRelativeWithSneaking(id, delta, yaw, pitch, sneaking, e.GetBlock)
}

// MovePlayerRelativeWithSneakingLoaded resolves movement using only chunks
// already resident in memory. Missing chunks act as temporary solid boundaries
// so client physics cannot trigger a synchronous region-file read or move into
// terrain that has not finished streaming.
func (e *Engine) MovePlayerRelativeWithSneakingLoaded(id int32, delta Vec3, yaw, pitch float32, sneaking bool) (Vec3, bool, bool) {
	return e.movePlayerRelativeWithSneaking(id, delta, yaw, pitch, sneaking, e.getBlockIfLoadedOrBoundary)
}

func (e *Engine) movePlayerRelativeWithSneaking(id int32, delta Vec3, yaw, pitch float32, sneaking bool, getBlock func(int32, int32, int32) int32) (Vec3, bool, bool) {
	if !finiteMovementDelta(delta) || !validPlayerKinematics(Vec3{}, yaw, pitch) {
		e.mu.RLock()
		p := e.Players[id]
		if p == nil {
			e.mu.RUnlock()
			return Vec3{X: 8.0, Y: 66.0, Z: 8.0}, false, false
		}
		position, onGround := p.Position, p.OnGround
		e.mu.RUnlock()
		return position, onGround, false
	}
	e.mu.Lock()
	p, ok := e.Players[id]
	if !ok || !p.IsAlive {
		if ok && !p.IsAlive {
			// Auto respawn player at safe spawn location
			p.Health = 20.0
			p.Hunger = 20
			p.IsAlive = true
			respawnPos := p.SpawnPos
			if respawnPos.X == 0 && respawnPos.Y == 0 && respawnPos.Z == 0 {
				respawnPos = Vec3{X: 8.0, Y: 66.0, Z: 8.0}
			}
			p.Position = respawnPos
			p.Velocity = Vec3{}
			p.FallDistance = 0
			p.OnGround = true
			p.ClientDriven = true
			e.mu.Unlock()
			return p.Position, true, false
		}
		e.mu.Unlock()
		return Vec3{X: 8.0, Y: 66.0, Z: 8.0}, false, false
	}
	p.ClientDriven = true
	delta = applyPlayerMovementEffects(p, delta)
	oldPos := p.Position
	leatherBoots := playerWearsLeatherBoots(p)
	impactVelocityY := p.Velocity.Y
	impactFallDistance := p.FallDistance
	wasOnGround := p.OnGround
	movingDown := delta.Y < 0
	e.mu.Unlock()

	environmentBlockReader := getBlock
	if leatherBoots {
		getBlock = powderSnowBootMovementReader(oldPos, delta, sneaking, getBlock)
	}
	webScale := 0.25
	verticalWebScale := 0.05
	if activeEffectIndex(p, inventory.EffectWeaving) >= 0 {
		webScale = 0.5
		verticalWebScale = 0.5
	}
	delta, inCobweb := movementThroughCobwebWithScale(oldPos, delta, 0.3, 1.8, getBlock, webScale, verticalWebScale)
	delta, slidingOnHoney := movementOnHoneyBlock(oldPos, delta, 0.3, 1.8, getBlock)
	resolvedPos, ground, hitCeiling := ResolveMovementCollisionForBlocks(oldPos, delta, getBlock)
	shelfBounce := ground && !sneaking && impactVelocityY < -0.5 &&
		shelfMushroomLandingAt(resolvedPos, getBlock)
	if shelfBounce {
		ground = false
	}
	// Check if player is in liquid (water 8/9 or lava 10/11) before acquiring lock
	bx := int32(math.Floor(resolvedPos.X))
	by := int32(math.Floor(resolvedPos.Y))
	bz := int32(math.Floor(resolvedPos.Z))
	bFeet := getBlock(bx, by, bz)
	_, _, inLiquid := inventory.FluidStateProperties(bFeet)
	inPowderSnow := entityTouchesPowderSnow(resolvedPos, 0.6, 1.8, environmentBlockReader)
	fallingOntoEggs := !wasOnGround && ground && movingDown && !inLiquid && !inCobweb && !slidingOnHoney && !inPowderSnow
	honeySlideStarted := false

	e.mu.Lock()
	if p, ok := e.Players[id]; ok && p.IsAlive {
		if inLiquid || inCobweb || slidingOnHoney || inPowderSnow {
			p.FallDistance = 0
		} else if ground {
			p.Velocity.Y = 0
			if p.GameMode != 1 && p.FallDistance > 3.0 {
				fallDmg := p.FallDistance - 3.0
				e.mu.Unlock()
				e.DamagePlayer(id, fallDmg, "fall")
				e.mu.Lock()
			}
			p.FallDistance = 0
		} else if shelfBounce {
			p.Velocity.Y = -impactVelocityY * 0.66
			p.FallDistance = 0
		} else if hitCeiling && p.Velocity.Y > 0 {
			p.Velocity.Y = 0
		} else if resolvedPos.Y < oldPos.Y {
			p.FallDistance += float32(oldPos.Y - resolvedPos.Y)
		} else if resolvedPos.Y >= oldPos.Y {
			p.FallDistance = 0
		}
		p.Position = resolvedPos
		p.Yaw = yaw
		p.Pitch = pitch
		p.OnGround = ground
		p.Sneaking = sneaking
		honeySlideStarted = slidingOnHoney && !p.SlidingOnHoney
		p.SlidingOnHoney = slidingOnHoney
		if fallingOntoEggs && impactFallDistance > 0 {
			_, attempted := e.trampleTurtleEggsUnderPlayerLocked(p, 3)
			if attempted {
				p.TurtleEggFallTrampleTick = e.TickCount + 1
			}
		}
		if ground && resolvedPos != oldPos {
			e.tiltBigDripleafUnderEntityLocked(resolvedPos, oldPos, 0.3)
		}

		// Vanilla movement exhaustion
		horizDist := math.Sqrt(delta.X*delta.X + delta.Z*delta.Z)
		if horizDist > 0 {
			p.Exhaustion += float32(horizDist * 0.01)
		}
	}
	e.mu.Unlock()

	select {
	case e.Events <- WorldEvent{
		Type:     "player_move",
		PlayerID: id,
		Position: resolvedPos,
		Yaw:      yaw,
		Pitch:    pitch,
	}:
	default:
	}
	if honeySlideStarted {
		select {
		case e.Events <- WorldEvent{Type: "player_honey_slide", PlayerID: id, Position: resolvedPos}:
		default:
		}
	}

	return resolvedPos, ground, hitCeiling
}

func applyPlayerMovementEffects(player *PlayerEntity, delta Vec3) Vec3 {
	if player == nil {
		return delta
	}
	speed, slowness := 0, 0
	for index := 0; index < player.EffectCount && index < len(player.ActiveEffects); index++ {
		effect := player.ActiveEffects[index]
		if effect.DurationTicks <= 0 {
			continue
		}
		switch effect.ID {
		case inventory.EffectSpeed:
			speed = effect.Amplifier + 1
		case inventory.EffectSlowness:
			slowness = effect.Amplifier + 1
		}
	}
	scale := 1 + 0.2*float64(speed) - 0.15*float64(slowness)
	if activeEffectIndex(player, inventory.EffectFreezing) >= 0 && !playerWearsLeatherArmor(player) {
		freezeProgress := math.Min(1, math.Max(0, float64(player.FreezingTicks)/140))
		scale *= 1 - .5*freezeProgress
	}
	scale = max(0.05, min(4.0, scale))
	delta.X *= scale
	delta.Z *= scale
	return delta
}

func shelfMushroomLandingAt(position Vec3, getBlock func(int32, int32, int32) int32) bool {
	if getBlock == nil {
		return false
	}
	playerBox := NewPlayerAABB(position)
	minX, maxX := int32(math.Floor(playerBox.Min.X)), int32(math.Floor(playerBox.Max.X-1e-6))
	minZ, maxZ := int32(math.Floor(playerBox.Min.Z)), int32(math.Floor(playerBox.Max.Z-1e-6))
	feetY := position.Y
	baseY := int32(math.Floor(feetY))
	for y := baseY - 1; y <= baseY; y++ {
		for z := minZ; z <= maxZ; z++ {
			for x := minX; x <= maxX; x++ {
				blockID := getBlock(x, y, z)
				_, _, _, ok := inventory.ShelfMushroomStateProperties(blockID)
				if !ok {
					continue
				}
				shapes, _ := inventory.BlockCollisionBoxesAt(blockID, x, y, z, getBlock)
				for _, shape := range shapes {
					top := float64(y) + float64(shape.MaxY)
					if math.Abs(top-feetY) > 1e-3 {
						continue
					}
					minBlockX, maxBlockX := float64(x)+float64(shape.MinX), float64(x)+float64(shape.MaxX)
					minBlockZ, maxBlockZ := float64(z)+float64(shape.MinZ), float64(z)+float64(shape.MaxZ)
					if playerBox.Max.X > minBlockX && playerBox.Min.X < maxBlockX &&
						playerBox.Max.Z > minBlockZ && playerBox.Min.Z < maxBlockZ {
						return true
					}
				}
			}
		}
	}
	return false
}

// SetPaused toggles singleplayer simulation pause state.
func (e *Engine) SetPaused(paused bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.IsPaused = paused
}

// Tick executes a single 50ms simulation step.
func (e *Engine) Tick() {
	if e.tickFailed.Load() {
		return
	}
	e.mobMu.Lock()
	defer e.mobMu.Unlock()
	e.mu.Lock()
	engineLocked := true
	defer func() {
		recovered := recover()
		if recovered != nil {
			e.tickFailed.Store(true)
		}
		if engineLocked {
			e.mu.Unlock()
		}
		if recovered != nil {
			panic(recovered)
		}
	}()
	for id, player := range e.Players {
		if player == nil {
			delete(e.Players, id)
		}
	}
	if e.IsPaused {
		e.mu.Unlock()
		engineLocked = false
		return
	}
	for id, mob := range e.Mobs {
		if !validMobState(mob) {
			if mob != nil {
				e.markMobChunkDirtyLocked(mob.Dimension, mob.Position)
			}
			delete(e.Mobs, id)
		}
	}
	e.TickCount++
	e.WorldTime = (e.WorldTime + 1) % 24000
	e.tickDaylightDetectorsLocked()
	e.tickCompostersLocked()
	e.tickCampfiresLocked()
	for pos, releaseTick := range e.buttonReleaseAt {
		if e.TickCount < releaseTick {
			continue
		}
		if itemID, facing, powered, ok := inventory.ButtonStateProperties(e.getBlockLocked(pos.X, pos.Y, pos.Z)); ok && powered {
			e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.ButtonBlockState(itemID, facing, false))
		}
		delete(e.buttonReleaseAt, pos)
	}
	e.tickRedstoneTargetsLocked()
	e.tickRedstoneComparatorsLocked()
	e.tickRedstoneRepeatersLocked()
	e.tickRedstoneWiresLocked()
	e.tickCraftersLocked()
	e.tickDispensersLocked()
	e.tickVaultsLocked()
	e.tickPistonsLocked()
	e.tickObserversLocked()
	if e.TickCount%20 == 0 {
		e.tickConduitsLocked()
	}
	e.tickBigDripleafTiltsLocked()

	getBlock := func(x, y, z int32) int32 {
		cp := world.BlockPos{X: x, Y: y, Z: z}.ToChunkPos()
		chunk, ok := e.World[cp]
		if !ok || chunk == nil {
			return 0
		}
		return chunk.GetBlock(x, y, z)
	}
	isSolid := func(x, y, z int32) bool {
		return IsSolidBlock(getBlock(x, y, z))
	}

	// Apply gravity and drag for free-falling players (skip client-driven players to avoid jitter/double gravity)
	for _, p := range e.Players {
		if !p.IsAlive || p.OnGround || p.ClientDriven {
			continue
		}
		oldPos := p.Position
		wasOnGround := p.OnGround
		impactFallDistance := p.FallDistance
		gravity := 0.08
		if p.Velocity.Y <= 0 && activeEffectIndex(p, inventory.EffectSlowFalling) >= 0 {
			gravity = 0.01
		}
		p.Velocity.Y -= gravity
		if activeEffectIndex(p, inventory.EffectSlowFalling) >= 0 && p.Velocity.Y < -0.125 {
			p.Velocity.Y = -0.125
		}
		p.Velocity = p.Velocity.Scale(0.98) // Air resistance
		delta := Vec3{X: p.Velocity.X, Y: p.Velocity.Y, Z: p.Velocity.Z}
		resPos, ground, hitCeiling := ResolveMovementCollisionForBlocks(p.Position, delta, getBlock)
		if ground {
			p.Velocity.Y = 0
			if p.FallDistance > 3.0 {
				fallDmg := p.FallDistance - 3.0
				e.applyPlayerDamageLocked(p, fallDmg, "fall")
			}
			p.FallDistance = 0
		} else if hitCeiling && p.Velocity.Y > 0 {
			p.Velocity.Y = 0
		} else if resPos.Y < p.Position.Y {
			p.FallDistance += float32(p.Position.Y - resPos.Y)
		}
		p.Position = resPos
		p.OnGround = ground
		if ground && !wasOnGround && resPos.Y < oldPos.Y && impactFallDistance > 0 {
			_, attempted := e.trampleTurtleEggsUnderPlayerLocked(p, 3)
			if attempted {
				p.TurtleEggFallTrampleTick = e.TickCount
			}
		}
	}
	for _, p := range e.Players {
		if p.TurtleEggFallTrampleTick == e.TickCount {
			continue
		}
		_, _ = e.trampleTurtleEggsUnderPlayerLocked(p, 100)
	}
	e.updatePressurePlatesLocked()

	// Update physical floating item drops
	for id, drop := range e.ItemDrops {
		if !validItemDropState(drop) {
			if drop != nil {
				e.markItemDropChunkDirtyLocked(drop.Dimension, drop.Position)
			}
			delete(e.ItemDrops, id)
			continue
		}
		if drop.Dimension != e.CurrentDimension {
			continue
		}
		loadedDimension := e.DimensionWorlds[drop.Dimension]
		currentChunkPos := itemDropBlockPos(drop.Position).ToChunkPos()
		if _, unloading := e.unloadingChunks[chunkRuntimeKey{Dimension: drop.Dimension, Position: currentChunkPos}]; unloading {
			continue
		}
		if len(loadedDimension) > 0 && loadedDimension[currentChunkPos] == nil {
			continue
		}
		previousPosition := drop.Position
		drop.Age = math.Round(drop.Age*20+1) / 20
		if drop.PickupDelay > 0 && drop.PickupDelay != itemDropNeverPickupDelay {
			drop.PickupDelay = math.Max(0, math.Round(drop.PickupDelay*20-1)/20)
		}
		// Item physics: gravity & gentle air resistance
		drop.Velocity.Y -= 0.04
		drop.Position.X += drop.Velocity.X
		drop.Position.Y += drop.Velocity.Y
		drop.Position.Z += drop.Velocity.Z
		destinationChunkPos := itemDropBlockPos(drop.Position).ToChunkPos()
		_, destinationUnloading := e.unloadingChunks[chunkRuntimeKey{Dimension: drop.Dimension, Position: destinationChunkPos}]
		if destinationUnloading || (len(loadedDimension) > 0 && loadedDimension[destinationChunkPos] == nil) {
			drop.Position = previousPosition
			drop.Velocity = Vec3{}
		}

		// Ground rest collision
		bx := int32(math.Floor(drop.Position.X))
		by := int32(math.Floor(drop.Position.Y))
		bz := int32(math.Floor(drop.Position.Z))
		if isSolid(bx, by, bz) {
			drop.Position.Y = float64(by + 1)
			drop.Velocity = Vec3{}
		}

		// Proximity magnetic pull & pickup by any player within reach (2.5 blocks)
		if drop.PickupDelay <= 0 && !drop.RemoteReplica {
			for _, p := range e.Players {
				if !p.IsAlive {
					continue
				}
				dist := p.Position.DistanceTo(drop.Position)
				if dist < 2.5 {
					// Magnetic acceleration towards player
					dx := p.Position.X - drop.Position.X
					dy := (p.Position.Y + 0.6) - drop.Position.Y
					dz := p.Position.Z - drop.Position.Z
					drop.Position.X += dx * 0.2
					drop.Position.Y += dy * 0.2
					drop.Position.Z += dz * 0.2
				}
				if dist < 1.8 {
					rem := p.Inventory.AddItemStack(inventory.ItemStack{
						ItemID: drop.ItemID, Count: drop.Count, Damage: drop.Damage, Components: drop.Components,
						BundleContents: drop.BundleContents, BundleContentCount: drop.BundleContentCount,
					})
					pickedUp := drop.Count - rem
					if pickedUp > 0 {
						select {
						case e.Events <- WorldEvent{
							Type:     "item_pickup",
							PlayerID: p.ID,
							BlockID:  drop.ItemID,
						}:
						default:
						}
					}
					if rem <= 0 {
						delete(e.ItemDrops, id)
					} else {
						drop.Count = rem
					}
					break
				}
			}
		}

		// Despawn ancient item drops after 5 minutes
		if drop.Age >= 300.0 {
			e.markItemDropChunkDirtyLocked(drop.Dimension, previousPosition)
			delete(e.ItemDrops, id)
			continue
		}
		e.markItemDropChunkDirtyLocked(drop.Dimension, previousPosition)
		e.markItemDropChunkDirtyLocked(drop.Dimension, drop.Position)
	}
	e.mergeNearbyItemDropsLocked()
	e.tickHoppersLocked()
	e.tickTridentProjectilesLocked(getBlock)
	e.tickArrowProjectilesLocked(getBlock)
	e.tickWindChargeProjectilesLocked(getBlock)
	e.tickIceBallProjectilesLocked(getBlock)
	e.tickSplashPotionProjectilesLocked(getBlock)
	e.tickLingeringPotionCloudsLocked()

	// Natural Health Regeneration & Starvation per canonical Minecraft Java rules
	for _, p := range e.Players {
		if !p.IsAlive {
			continue
		}
		e.tickPlayerStatusEffectsLocked(p)
		e.tickPlayerContactEffectsLocked(p)

		// In Creative mode (GameMode == 1), health, hunger, saturation remain pristine
		if p.HurtTimer > 0 {
			p.HurtTimer--
		}

		if p.GameMode == 1 {
			p.Health = 20.0
			p.Hunger = 20
			p.Saturation = 5.0
			p.Exhaustion = 0
			continue
		}

		// Peaceful difficulty (0): hunger never drains and health continuously recovers
		if e.Difficulty == 0 {
			p.Hunger = 20
			p.Saturation = 5.0
			p.Exhaustion = 0
			if p.Health < 20.0 {
				p.Health = float32(math.Min(20.0, float64(p.Health+1.0)))
			}
			continue
		}

		// Drain exhaustion: each 4.0 exhaustion consumes 1.0 saturation, or 1 hunger
		for p.Exhaustion >= 4.0 {
			p.Exhaustion -= 4.0
			if p.Saturation > 0 {
				p.Saturation = float32(math.Max(0, float64(p.Saturation-1.0)))
			} else if p.Hunger > 0 {
				p.Hunger--
			}
		}

		// Fast natural regeneration: when Hunger == 20 && Saturation > 0
		if p.Hunger == 20 && p.Saturation > 0 && p.Health < 20.0 {
			p.RegenTimer++
			if p.RegenTimer >= 10 { // Every 0.5s (10 ticks)
				p.Health = float32(math.Min(20.0, float64(p.Health+1.0)))
				p.Exhaustion += 6.0 // Drains saturation quickly
				p.RegenTimer = 0
			}
		} else if p.Hunger >= 18 && p.Health < 20.0 {
			// Normal natural regeneration: when Hunger >= 18
			p.RegenTimer++
			if p.RegenTimer >= 80 { // Every 4.0s (80 ticks)
				p.Health = float32(math.Min(20.0, float64(p.Health+1.0)))
				p.Exhaustion += 6.0
				p.RegenTimer = 0
			}
		} else {
			p.RegenTimer = 0
		}

		// Starvation: when Hunger == 0
		if p.Hunger == 0 {
			p.StarveTimer++
			if p.StarveTimer >= 80 { // Every 4.0s (80 ticks)
				// Easy stops at 10 HP, Normal stops at 1 HP, Hard kills at 0 HP
				canStarve := false
				if e.Difficulty == 1 && p.Health > 10.0 {
					canStarve = true
				} else if e.Difficulty == 2 && p.Health > 1.0 {
					canStarve = true
				} else if e.Difficulty >= 3 {
					canStarve = true
				}
				if canStarve {
					e.applyPlayerDamageLocked(p, 1, "starvation")
				}
				p.StarveTimer = 0
			}
		} else {
			p.StarveTimer = 0
		}
	}

	// Tick active Furnaces
	for key, f := range e.furnaces {
		// Legacy level metadata may be restored before the owning chunk.
		if key.Dimension != e.CurrentDimension || e.World[key.Position.ToChunkPos()] == nil {
			continue
		}
		if f != nil {
			changed := f.Tick()
			if changed {
				pos := key.Position
				e.markChunkDirtyLocked(key.Dimension, pos)
				curBlock := e.getBlockLocked(pos.X, pos.Y, pos.Z)
				if litState, ok := inventory.FurnaceStateWithLit(curBlock, f.IsBurning()); ok && litState != curBlock {
					e.setBlockLocked(pos.X, pos.Y, pos.Z, litState)
				}
			}
		}
	}

	// Tick brewing stands only while their dimension and owning chunk are active.
	for key, stand := range e.brewingStands {
		if key.Dimension < 0 || key.Dimension >= len(e.DimensionWorlds) || key.Dimension != e.CurrentDimension || e.DimensionWorlds[key.Dimension][key.Position.ToChunkPos()] == nil || stand == nil {
			continue
		}
		if stand.Tick() {
			e.markChunkDirtyLocked(key.Dimension, key.Position)
		}
	}

	// Random block ticks are applied only to already loaded chunks near players.
	e.tickFluidBlocksLocked()
	e.tickRandomBlocksLocked()
	e.tickConcretePowderLocked()

	// Periodic natural mob spawning & despawning every 60 ticks (3 seconds)
	if e.TickCount%60 == 0 && len(e.Players) > 0 {
		e.tickNaturalMobSpawningLocked()
	}

	// Tick Ender Dragon Boss when in End dimension
	if e.CurrentDimension == 2 && e.EnderDragon != nil {
		e.tickEnderDragonLocked()
	}

	var activeMobs []*MobEntity
	for _, m := range e.Mobs {
		if validMobState(m) && m.Dimension == e.CurrentDimension {
			activeMobs = append(activeMobs, m)
		}
	}
	breedingTargets := mobBreedingTargets(activeMobs)
	e.mu.Unlock()
	engineLocked = false

	// Tick mob AI and behaviors outside the mutex
	for _, m := range activeMobs {
		oldPosition := m.Position
		target := breedingTargets[m.ID]
		m.tickMobWithBreedingTarget(e, e.getBlockDuringMobTick, target)
		e.mu.Lock()
		engineLocked = true
		if e.Mobs[m.ID] == m {
			if mobBlockPos(oldPosition).ToChunkPos() != mobBlockPos(m.Position).ToChunkPos() {
				e.markMobChunkDirtyLocked(m.Dimension, oldPosition)
			}
			e.markMobChunkDirtyLocked(m.Dimension, m.Position)
		}
		if e.Mobs[m.ID] == m && !validMobState(m) {
			delete(e.Mobs, m.ID)
		}
		e.mu.Unlock()
		engineLocked = false
	}
	e.mu.Lock()
	engineLocked = true
	e.tryBreedAnimalsLocked()
	e.updateBrittleIceContactsLocked()
	e.tickCampfireContactDamageLocked()
	e.mu.Unlock()
	engineLocked = false
}

// tickPlayerContactEffectsLocked applies block-contact status effects using the
// player's current collision box. It runs while Engine.mu is held.
func (e *Engine) tickPlayerContactEffectsLocked(player *PlayerEntity) {
	if player == nil || !player.IsAlive {
		return
	}
	e.tickPlayerAirLocked(player)
	if activeEffectIndex(player, inventory.EffectWither) >= 0 {
		return
	}
	if !playerWearsLeatherArmor(player) && entityTouchesPowderSnow(player.Position, 0.6, 1.8, e.getBlockLocked) {
		e.addPlayerEffectLocked(player, inventory.FoodStatusEffect{ID: inventory.EffectFreezing, DurationTicks: 2})
	}
	box := NewPlayerAABB(player.Position)
	minX, minY, minZ := int32(math.Floor(box.Min.X)), int32(math.Floor(box.Min.Y)), int32(math.Floor(box.Min.Z))
	maxX, maxY, maxZ := int32(math.Ceil(box.Max.X)), int32(math.Ceil(box.Max.Y)), int32(math.Ceil(box.Max.Z))
	for y := minY; y < maxY; y++ {
		for z := minZ; z < maxZ; z++ {
			for x := minX; x < maxX; x++ {
				if e.getBlockLocked(x, y, z) == inventory.ItemWitherRose {
					e.addPlayerEffectLocked(player, inventory.FoodStatusEffect{ID: inventory.EffectWither, DurationTicks: 41})
					return
				}
			}
		}
	}
}

// tickPlayerAirLocked updates the player's breath meter and drowning damage.
// The head block is sampled at the vanilla eye height; the caller holds Engine.mu.
func (e *Engine) tickPlayerAirLocked(player *PlayerEntity) {
	if player == nil || player.GameMode == 1 || player.GameMode == 3 {
		if player != nil {
			player.Air = 300
		}
		return
	}
	headY := int32(math.Floor(player.Position.Y + 1.6))
	headX := int32(math.Floor(player.Position.X))
	headZ := int32(math.Floor(player.Position.Z))
	underwater := inventory.IsWaterBlock(e.getBlockLocked(headX, headY, headZ))
	if activeEffectIndex(player, inventory.EffectWaterBreathing) >= 0 || activeEffectIndex(player, inventory.EffectConduitPower) >= 0 {
		player.Air = 300
		return
	}
	if !underwater {
		player.Air = min(300, player.Air+4)
		return
	}
	player.Air--
	if player.Air <= -20 {
		player.Air = 0
		e.applyPlayerDamageLocked(player, 2, "drown")
	}
}

// damageMobDuringTick updates a mob from TickMob. Engine.Tick holds mobMu while
// mob AI runs outside Engine.mu, so only the engine state lock is acquired here.
func (e *Engine) damageMobDuringTick(mob *MobEntity, damage float32) bool {
	return e.damageMobDuringTickWithResistance(mob, damage, false)
}

func (e *Engine) damageMobDuringTickWithResistance(mob *MobEntity, damage float32, resistanceApplies bool) bool {
	if mob == nil || damage <= 0 {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.Mobs[mob.ID] != mob || !mob.IsAlive || mob.HurtTime > 5 {
		return false
	}
	if resistanceApplies {
		damage = mobDamageAfterResistance(mob, damage)
		if damage <= 0 {
			return false
		}
	}
	mob.Health -= damage
	e.trySpawnSilverfishFromInfestedMobHitLocked(mob)
	mob.HurtTime = 10
	mob.LastHurtTime = time.Now()
	e.markMobChunkDirtyLocked(mob.Dimension, mob.Position)
	if mob.Health > 0 {
		return false
	}
	mob.Health = 0
	mob.IsAlive = false
	drops := e.resolveMobDeathLocked(mob)
	for _, stack := range drops {
		e.spawnItemDropStackLocked(stack, mob.Position.Add(Vec3{Y: 0.5}), Vec3{Y: 0.15}, 0.2)
	}
	delete(e.Mobs, mob.ID)
	return true
}

func (e *Engine) updatePressurePlatesLocked() {
	if e.pressurePlatePowered == nil {
		e.pressurePlatePowered = make(map[world.BlockPos]struct{})
	}
	entityCounts := make(map[world.BlockPos]int)
	plateItems := make(map[world.BlockPos]int32)
	countEntity := func(position Vec3, radius float64, itemEntity bool) {
		if !validPlayerKinematics(position, 0, 0) || math.IsNaN(radius) || math.IsInf(radius, 0) || radius < 0 || radius > 128 {
			return
		}
		baseY := int32(math.Floor(position.Y))
		minY, maxY := baseY, baseY
		if itemEntity {
			minY = baseY - 1
		}
		baseX, baseZ := int32(math.Floor(position.X)), int32(math.Floor(position.Z))
		for y := minY; y <= maxY; y++ {
			for x := baseX - 1; x <= baseX+1; x++ {
				for z := baseZ - 1; z <= baseZ+1; z++ {
					pos := world.BlockPos{X: x, Y: y, Z: z}
					state := e.getBlockLocked(x, y, z)
					itemID, _, ok := inventory.PressurePlateStateProperties(state)
					if !ok || (itemEntity && !inventory.IsWeightedPressurePlate(itemID) && !inventory.IsWoodenPressurePlate(itemID)) ||
						position.X+radius <= float64(x)+.125 || position.X-radius >= float64(x)+.875 ||
						position.Z+radius <= float64(z)+.125 || position.Z-radius >= float64(z)+.875 {
						continue
					}
					if itemEntity {
						if position.Y < float64(y)+.5 || position.Y > float64(y)+1.3 {
							continue
						}
					} else if position.Y < float64(y)+.05 || position.Y > float64(y)+.35 {
						continue
					}
					entityCounts[pos]++
					plateItems[pos] = itemID
				}
			}
		}
	}
	for _, player := range e.Players {
		if player != nil && player.IsAlive {
			countEntity(player.Position, .3, false)
		}
	}
	for _, mob := range e.Mobs {
		if mob != nil && mob.IsAlive && mob.Dimension == e.CurrentDimension {
			countEntity(mob.Position, .35, false)
		}
	}
	for _, drop := range e.ItemDrops {
		if drop != nil && drop.Dimension == e.CurrentDimension {
			countEntity(drop.Position, .125, true)
		}
	}
	for pos := range e.pressurePlatePowered {
		if _, exists := entityCounts[pos]; !exists {
			plateItems[pos], _, _ = inventory.PressurePlateStateProperties(e.getBlockLocked(pos.X, pos.Y, pos.Z))
		}
	}
	for pos, itemID := range plateItems {
		count := entityCounts[pos]
		signal := inventory.WeightedPressurePlateSignal(itemID, count)
		if !inventory.IsWeightedPressurePlate(itemID) && count > 0 {
			signal = 15
		}
		state := int32(0)
		if inventory.IsWeightedPressurePlate(itemID) {
			state = inventory.WeightedPressurePlateBlockState(itemID, signal)
		} else {
			state = inventory.PressurePlateBlockState(itemID, signal > 0)
		}
		if current := e.getBlockLocked(pos.X, pos.Y, pos.Z); current != state {
			e.setBlockLocked(pos.X, pos.Y, pos.Z, state)
		}
		if signal > 0 {
			e.pressurePlatePowered[pos] = struct{}{}
		} else {
			delete(e.pressurePlatePowered, pos)
		}
	}
}

// PressButton powers a button for ten game ticks and schedules its reset.
func (e *Engine) PressButton(pos world.BlockPos) bool {
	state := e.GetBlock(pos.X, pos.Y, pos.Z)
	itemID, facing, powered, ok := inventory.ButtonStateProperties(state)
	if !ok || powered {
		return false
	}
	if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ButtonBlockState(itemID, facing, true)) {
		return false
	}
	e.mu.Lock()
	if e.buttonReleaseAt == nil {
		e.buttonReleaseAt = make(map[world.BlockPos]int64)
	}
	e.buttonReleaseAt[pos] = e.TickCount + 10
	e.mu.Unlock()
	return true
}

// ToggleLever switches a lever between powered and unpowered states. Redstone
// signal propagation is recalculated by the simulation tick.
func (e *Engine) ToggleLever(pos world.BlockPos) bool {
	state := e.GetBlock(pos.X, pos.Y, pos.Z)
	face, facing, powered, ok := inventory.LeverStateProperties(state)
	if !ok {
		return false
	}
	return e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.LeverBlockState(face, facing, !powered))
}

// ToggleDaylightDetector switches a sensor between normal and inverted mode.
func (e *Engine) ToggleDaylightDetector(pos world.BlockPos) bool {
	state := e.GetBlock(pos.X, pos.Y, pos.Z)
	_, inverted, ok := inventory.DaylightDetectorStateProperties(state)
	if !ok && !inventory.IsDaylightDetectorBlock(state) {
		return false
	}
	_, dayTime := e.GetWorldClock()
	return e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.DaylightDetectorBlockState(daylightDetectorSignal(dayTime, !inverted), !inverted))
}

// StartTickLoop runs the 20 TPS loop in a background goroutine.
func (e *Engine) StartTickLoop() {
	e.loopMu.Lock()
	if e.stopped || e.tickLoopStarted {
		e.loopMu.Unlock()
		return
	}
	e.tickLoopStarted = true
	ticker := time.NewTicker(50 * time.Millisecond)
	go func() {
		defer ticker.Stop()
		defer close(e.tickDone)
		defer func() {
			if r := recover(); r != nil {
				stacks := make([]byte, 1<<20)
				n := runtime.Stack(stacks, true)
				message := fmt.Sprintf("SIMULATION TICK LOOP PANIC: %v\n\nGoroutine stacks:\n%s", r, stacks[:n])
				log.Printf("[Simulation] %s", message)
				appendSimulationCrashLog(message)
			}
		}()
		for {
			select {
			case <-ticker.C:
				e.Tick()
			case <-e.stopChan:
				return
			}
		}
	}()
	e.loopMu.Unlock()
}

// TickLoopDone closes when the background simulation loop exits, whether it
// was stopped normally or terminated after a panic. Servers can observe this
// to avoid continuing to accept clients with a dead simulation.
func (e *Engine) TickLoopDone() <-chan struct{} {
	return e.tickDone
}

var simulationCrashLogMu sync.Mutex

func appendSimulationCrashLog(message string) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		log.Printf("[Simulation] Cannot locate user config directory for crash log: %v", err)
		return
	}
	logDir := filepath.Join(configDir, "minecraft-go")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		log.Printf("[Simulation] Cannot create crash log directory %q: %v", logDir, err)
		return
	}
	path := filepath.Join(logDir, "crash.log")
	entry := fmt.Sprintf("\n===== %s =====\n%s\n", time.Now().Format(time.RFC3339Nano), message)
	simulationCrashLogMu.Lock()
	defer simulationCrashLogMu.Unlock()
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Printf("[Simulation] Cannot open crash log %q: %v", path, err)
		return
	}
	if _, err := file.WriteString(entry); err != nil {
		log.Printf("[Simulation] Cannot append crash log %q: %v", path, err)
	}
	if err := file.Close(); err != nil {
		log.Printf("[Simulation] Cannot close crash log %q: %v", path, err)
	}
}

func (e *Engine) Stop() {
	e.stopOnce.Do(func() {
		close(e.stopChan)
		e.loopMu.Lock()
		e.stopped = true
		started := e.tickLoopStarted
		e.loopMu.Unlock()
		if started {
			<-e.tickDone
		}
	})
}

// FurnaceSnapshot returns a detached read snapshot suitable for rendering.
func (e *Engine) FurnaceSnapshot(pos world.BlockPos) inventory.FurnaceBlockEntity {
	e.mu.Lock()
	defer e.mu.Unlock()
	key := FurnaceKey{Dimension: e.CurrentDimension, Position: pos}
	if furnace := e.furnaces[key]; furnace != nil {
		return *furnace
	}
	return *inventory.NewFurnaceBlockEntity()
}

// UpdateFurnace applies an update to a detached value under the simulation
// lock. Returning the value prevents callers from retaining a pointer into
// engine state after the lock is released.
func (e *Engine) UpdateFurnace(pos world.BlockPos, update func(inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity) {
	if update == nil {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.furnaces == nil {
		e.furnaces = make(map[FurnaceKey]*inventory.FurnaceBlockEntity)
	}
	key := FurnaceKey{Dimension: e.CurrentDimension, Position: pos}
	furnace := e.furnaces[key]
	if furnace == nil {
		furnace = inventory.NewFurnaceBlockEntity()
		e.furnaces[key] = furnace
	}
	updated := update(*furnace)
	if updated != *furnace {
		e.furnaces[key] = &updated
		e.markChunkDirtyLocked(key.Dimension, pos)
	}
}

// BrewingStandSnapshot returns a detached read snapshot suitable for rendering.
func (e *Engine) BrewingStandSnapshot(pos world.BlockPos) inventory.BrewingStandBlockEntity {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if stand := e.brewingStands[FurnaceKey{Dimension: e.CurrentDimension, Position: pos}]; stand != nil {
		return *stand
	}
	return inventory.BrewingStandBlockEntity{}
}

// UpdateBrewingStand applies an update to a detached value under the simulation lock.
func (e *Engine) UpdateBrewingStand(pos world.BlockPos, update func(inventory.BrewingStandBlockEntity) inventory.BrewingStandBlockEntity) {
	if update == nil {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.brewingStands == nil {
		e.brewingStands = make(map[FurnaceKey]*inventory.BrewingStandBlockEntity)
	}
	key := FurnaceKey{Dimension: e.CurrentDimension, Position: pos}
	stand := e.brewingStands[key]
	if stand == nil {
		stand = &inventory.BrewingStandBlockEntity{}
	}
	updated := update(*stand)
	if updated != *stand {
		e.brewingStands[key] = &updated
		e.markChunkDirtyLocked(key.Dimension, pos)
	}
}

// SavedBrewingStands snapshots all brewing stand state in stable coordinate order.
func (e *Engine) SavedBrewingStands() []world.SavedBrewingStand {
	e.mu.RLock()
	defer e.mu.RUnlock()
	keys := make([]FurnaceKey, 0, len(e.brewingStands))
	for key := range e.brewingStands {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].Dimension != keys[j].Dimension {
			return keys[i].Dimension < keys[j].Dimension
		}
		if keys[i].Position.X != keys[j].Position.X {
			return keys[i].Position.X < keys[j].Position.X
		}
		if keys[i].Position.Y != keys[j].Position.Y {
			return keys[i].Position.Y < keys[j].Position.Y
		}
		return keys[i].Position.Z < keys[j].Position.Z
	})
	saved := make([]world.SavedBrewingStand, 0, len(keys))
	for _, key := range keys {
		stand := e.brewingStands[key]
		if stand == nil {
			continue
		}
		value := world.SavedBrewingStand{Dimension: key.Dimension, X: key.Position.X, Y: key.Position.Y, Z: key.Position.Z,
			IngredientID: stand.Ingredient.ItemID, IngredientCount: stand.Ingredient.Count, IngredientDamage: stand.Ingredient.Damage,
			Fuel: stand.Fuel, BrewTime: stand.BrewTime}
		for i, bottle := range stand.BottleSlots {
			value.BottleIDs[i], value.BottleDamage[i] = bottle.ItemID, bottle.Damage
			if !bottle.IsEmpty() {
				value.BottlePotions[i] = inventory.PotionType(bottle)
			}
		}
		saved = append(saved, value)
	}
	return saved
}

// RestoreBrewingStands installs validated brewing stand state from level.dat.
func (e *Engine) RestoreBrewingStands(saved []world.SavedBrewingStand) error {
	if err := world.ValidateSavedBrewingStands(saved); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.brewingStands = make(map[FurnaceKey]*inventory.BrewingStandBlockEntity, len(saved))
	for _, value := range saved {
		stand := &inventory.BrewingStandBlockEntity{
			Ingredient: inventory.ItemStack{ItemID: value.IngredientID, Count: value.IngredientCount, Damage: value.IngredientDamage},
			Fuel:       value.Fuel, BrewTime: value.BrewTime,
		}
		for i, id := range value.BottleIDs {
			if id != 0 {
				stand.BottleSlots[i] = inventory.PotionStack(id, value.BottlePotions[i])
			}
		}
		key := FurnaceKey{Dimension: value.Dimension, Position: world.BlockPos{X: value.X, Y: value.Y, Z: value.Z}}
		e.brewingStands[key] = stand
	}
	return nil
}

func (e *Engine) markChunkDirtyLocked(dimension int, pos world.BlockPos) {
	if dimension < 0 || dimension >= len(e.DimensionWorlds) {
		return
	}
	chunk := e.DimensionWorlds[dimension][pos.ToChunkPos()]
	if chunk == nil {
		return
	}
	chunk.IsDirty = true
	chunk.Revision++
}

func savedFurnaceBlockEntity(saved world.SavedFurnace) (*nbt.CompoundTag, error) {
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: furnaceEntityID(inventory.FurnaceKind(saved.Kind))})
	entity.Put("x", &nbt.IntTag{Value: saved.X})
	entity.Put("y", &nbt.IntTag{Value: saved.Y})
	entity.Put("z", &nbt.IntTag{Value: saved.Z})
	entity.Put("BurnTime", &nbt.IntTag{Value: int32(saved.BurnTimeRemaining)})
	entity.Put("MaxBurnTime", &nbt.IntTag{Value: int32(saved.MaxBurnTime)})
	entity.Put("CookTime", &nbt.IntTag{Value: int32(saved.CookTimeProgress)})
	entity.Put("CookTimeTotal", &nbt.IntTag{Value: int32(saved.CookTimeTotal)})
	items := &nbt.ListTag{ElementType: nbt.TagCompound}
	runtimeIDs := []int32{saved.InputID, saved.FuelID, saved.OutputID}
	counts := []int{saved.InputCount, saved.FuelCount, saved.OutputCount}
	damages := []int{saved.InputDamage, saved.FuelDamage, saved.OutputDamage}
	for slot, itemID := range runtimeIDs {
		if itemID == 0 {
			continue
		}
		name, ok := inventory.ItemRegistryName(itemID)
		if !ok {
			return nil, fmt.Errorf("item runtime ID %d has no Java registry name", itemID)
		}
		item := nbt.NewCompound()
		item.Put("Slot", &nbt.ByteTag{Value: int8(slot)})
		item.Put("id", &nbt.StringTag{Value: name})
		item.Put("count", &nbt.IntTag{Value: int32(counts[slot])})
		if damages[slot] > 0 {
			components := nbt.NewCompound()
			components.Put("minecraft:damage", &nbt.IntTag{Value: int32(damages[slot])})
			item.Put("components", components)
		}
		items.Elements = append(items.Elements, item)
	}
	entity.Put("Items", items)
	// Keep runtime IDs alongside the standard registry names. This allows this
	// project to round-trip catalog entries whose legacy numeric IDs differ
	// from current Java item IDs, while vanilla readers ignore the extension.
	entity.Put("MinecraftGoRuntimeItemIds", &nbt.IntArrayTag{Value: runtimeIDs})
	entity.Put("MinecraftGoItemDamage", &nbt.IntArrayTag{Value: []int32{int32(saved.InputDamage), int32(saved.FuelDamage), int32(saved.OutputDamage)}})
	return entity, nil
}

func furnaceEntityID(kind inventory.FurnaceKind) string {
	switch kind {
	case inventory.FurnaceSmoker:
		return "minecraft:smoker"
	case inventory.FurnaceBlast:
		return "minecraft:blast_furnace"
	default:
		return "minecraft:furnace"
	}
}

func isFurnaceEntityID(id string) bool {
	return id == "minecraft:furnace" || id == "minecraft:smoker" || id == "minecraft:blast_furnace"
}

func furnaceEntityMatchesBlock(entityID string, blockID int32) bool {
	itemID, _, _, ok := inventory.FurnaceStateProperties(blockID)
	if !ok {
		return false
	}
	switch entityID {
	case "minecraft:furnace":
		return itemID == inventory.ItemFurnace
	case "minecraft:smoker":
		return itemID == inventory.ItemSmoker
	case "minecraft:blast_furnace":
		return itemID == inventory.ItemBlastFurnace
	default:
		return false
	}
}

func (e *Engine) syncFurnaceBlockEntitiesLocked(dimension int, chunk *world.Chunk) error {
	if chunk == nil {
		return nil
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return err
	}
	byPosition := make(map[world.BlockPos]world.SavedFurnace)
	for key, furnace := range e.furnaces {
		if furnace == nil || key.Dimension != dimension || key.Position.ToChunkPos() != chunk.Pos {
			continue
		}
		byPosition[key.Position] = world.SavedFurnace{
			Dimension: dimension, X: key.Position.X, Y: key.Position.Y, Z: key.Position.Z,
			Kind:    uint8(furnace.Kind),
			InputID: furnace.InputSlot.ItemID, InputCount: furnace.InputSlot.Count, InputDamage: furnace.InputSlot.Damage,
			FuelID: furnace.FuelSlot.ItemID, FuelCount: furnace.FuelSlot.Count, FuelDamage: furnace.FuelSlot.Damage,
			OutputID: furnace.OutputSlot.ItemID, OutputCount: furnace.OutputSlot.Count, OutputDamage: furnace.OutputSlot.Damage,
			BurnTimeRemaining: furnace.BurnTimeRemaining, MaxBurnTime: furnace.MaxBurnTime,
			CookTimeProgress: furnace.CookTimeProgress, CookTimeTotal: furnace.CookTimeTotal,
		}
	}
	for _, saved := range byPosition {
		if err := world.ValidateSavedFurnaces([]world.SavedFurnace{saved}); err != nil {
			return fmt.Errorf("invalid furnace state at %v: %w", world.BlockPos{X: saved.X, Y: saved.Y, Z: saved.Z}, err)
		}
	}
	merged := make([]*nbt.CompoundTag, 0, len(entities)+len(byPosition))
	for _, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if id == nil || !isFurnaceEntityID(id.Value) {
			merged = append(merged, entity)
			continue
		}
		x, _ := entity.Get("x").(*nbt.IntTag)
		y, _ := entity.Get("y").(*nbt.IntTag)
		z, _ := entity.Get("z").(*nbt.IntTag)
		if x == nil || y == nil || z == nil {
			return fmt.Errorf("malformed furnace position in chunk %v", chunk.Pos)
		}
		pos := world.BlockPos{X: x.Value, Y: y.Value, Z: z.Value}
		if _, tracked := byPosition[pos]; tracked {
			continue
		}
		block := chunk.GetBlock(pos.X, pos.Y, pos.Z)
		if furnaceEntityMatchesBlock(id.Value, block) {
			merged = append(merged, entity)
		}
	}
	positions := make([]world.BlockPos, 0, len(byPosition))
	for pos := range byPosition {
		positions = append(positions, pos)
	}
	sort.Slice(positions, func(i, j int) bool {
		if positions[i].X != positions[j].X {
			return positions[i].X < positions[j].X
		}
		if positions[i].Y != positions[j].Y {
			return positions[i].Y < positions[j].Y
		}
		return positions[i].Z < positions[j].Z
	})
	for _, pos := range positions {
		entity, err := savedFurnaceBlockEntity(byPosition[pos])
		if err != nil {
			return err
		}
		merged = append(merged, entity)
	}
	return chunk.SetBlockEntities(merged)
}

func (e *Engine) restoreFurnacesFromChunkLocked(dimension int, chunk *world.Chunk) error {
	entities, err := chunk.BlockEntities()
	if err != nil {
		return err
	}
	restored := make(map[FurnaceKey]*inventory.FurnaceBlockEntity)
	for _, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if id == nil || !isFurnaceEntityID(id.Value) {
			continue
		}
		x, _ := entity.Get("x").(*nbt.IntTag)
		y, _ := entity.Get("y").(*nbt.IntTag)
		z, _ := entity.Get("z").(*nbt.IntTag)
		if x == nil || y == nil || z == nil {
			return fmt.Errorf("malformed furnace position in chunk %v", chunk.Pos)
		}
		pos := world.BlockPos{X: x.Value, Y: y.Value, Z: z.Value}
		blockID := chunk.GetBlock(pos.X, pos.Y, pos.Z)
		if !furnaceEntityMatchesBlock(id.Value, blockID) {
			continue
		}
		runtimeIDs := [3]int32{}
		if raw, ok := entity.Get("MinecraftGoRuntimeItemIds").(*nbt.IntArrayTag); ok {
			if len(raw.Value) != 3 {
				return fmt.Errorf("invalid runtime item ID extension at %v", pos)
			}
			copy(runtimeIDs[:], raw.Value)
		} else if raw, ok := entity.Get("Items").(*nbt.ListTag); ok {
			if len(raw.Elements) > 0 && raw.ElementType != nbt.TagCompound {
				return fmt.Errorf("invalid furnace Items list at %v", pos)
			}
			for _, itemTag := range raw.Elements {
				item, ok := itemTag.(*nbt.CompoundTag)
				if !ok {
					return fmt.Errorf("invalid furnace item entry at %v", pos)
				}
				slot, ok := item.Get("Slot").(*nbt.ByteTag)
				name, nameOK := item.Get("id").(*nbt.StringTag)
				if !ok || !nameOK || slot.Value < 0 || slot.Value > 2 {
					return fmt.Errorf("invalid furnace item identity at %v", pos)
				}
				itemID, exists := inventory.ItemIDByRegistryName(name.Value)
				if !exists {
					return fmt.Errorf("unsupported furnace item %q at %v", name.Value, pos)
				}
				runtimeIDs[slot.Value] = itemID
			}
		} else {
			return fmt.Errorf("furnace Items tag missing or malformed at %v", pos)
		}
		counts := [3]int{}
		damages := [3]int{}
		if raw, ok := entity.Get("Items").(*nbt.ListTag); ok {
			for _, itemTag := range raw.Elements {
				item := itemTag.(*nbt.CompoundTag)
				slot, ok := item.Get("Slot").(*nbt.ByteTag)
				if !ok || slot.Value < 0 || slot.Value > 2 {
					return fmt.Errorf("invalid furnace item slot at %v", pos)
				}
				if count, ok := readFurnaceInt(item, "count"); ok {
					counts[slot.Value] = int(count)
				} else if count, ok := readFurnaceInt(item, "Count"); ok {
					counts[slot.Value] = int(count)
				} else {
					return fmt.Errorf("missing furnace item count at %v", pos)
				}
				if components, ok := item.Get("components").(*nbt.CompoundTag); ok {
					if damage, ok := readFurnaceInt(components, "minecraft:damage"); ok {
						damages[slot.Value] = int(damage)
					}
				}
			}
		}
		if raw, ok := entity.Get("MinecraftGoItemDamage").(*nbt.IntArrayTag); ok && len(raw.Value) == 3 {
			for i := range damages {
				damages[i] = int(raw.Value[i])
			}
		}
		burn, _ := readFurnaceInt(entity, "BurnTime")
		cook, _ := readFurnaceInt(entity, "CookTime")
		total, ok := readFurnaceInt(entity, "CookTimeTotal")
		if !ok || total == 0 {
			total = 200
			if inventory.FurnaceKindForBlock(blockID) != inventory.FurnaceNormal {
				total = 100
			}
		}
		maxBurn, ok := readFurnaceInt(entity, "MaxBurnTime")
		if !ok {
			maxBurn = burn
		}
		saved := world.SavedFurnace{
			Dimension: dimension, X: pos.X, Y: pos.Y, Z: pos.Z,
			InputID: runtimeIDs[0], InputCount: counts[0], InputDamage: damages[0],
			FuelID: runtimeIDs[1], FuelCount: counts[1], FuelDamage: damages[1],
			OutputID: runtimeIDs[2], OutputCount: counts[2], OutputDamage: damages[2],
			BurnTimeRemaining: int(burn), MaxBurnTime: int(maxBurn),
			CookTimeProgress: int(cook), CookTimeTotal: int(total),
		}
		if err := world.ValidateSavedFurnaces([]world.SavedFurnace{saved}); err != nil {
			return fmt.Errorf("invalid furnace state at %v: %w", pos, err)
		}
		key := FurnaceKey{Dimension: dimension, Position: pos}
		restored[key] = &inventory.FurnaceBlockEntity{
			Kind:              inventory.FurnaceKindForBlock(blockID),
			InputSlot:         inventory.ItemStack{ItemID: saved.InputID, Count: saved.InputCount, Damage: saved.InputDamage},
			FuelSlot:          inventory.ItemStack{ItemID: saved.FuelID, Count: saved.FuelCount, Damage: saved.FuelDamage},
			OutputSlot:        inventory.ItemStack{ItemID: saved.OutputID, Count: saved.OutputCount, Damage: saved.OutputDamage},
			BurnTimeRemaining: saved.BurnTimeRemaining, MaxBurnTime: saved.MaxBurnTime,
			CookTimeProgress: saved.CookTimeProgress, CookTimeTotal: saved.CookTimeTotal,
		}
	}
	// Older worlds stored furnace progress in level metadata only. Persist
	// it with the block before a clean unload can retire the runtime entry.
	for key, furnace := range e.furnaces {
		if furnace == nil || key.Dimension != dimension || key.Position.ToChunkPos() != chunk.Pos || restored[key] != nil {
			continue
		}
		pos := key.Position
		if inventory.IsFurnaceBlock(chunk.GetBlock(pos.X, pos.Y, pos.Z)) {
			chunk.IsDirty = true
			chunk.Revision++
			break
		}
	}
	for key, furnace := range restored {
		e.furnaces[key] = furnace
	}
	return nil
}

func readFurnaceInt(tag *nbt.CompoundTag, key string) (int32, bool) {
	switch value := tag.Get(key).(type) {
	case *nbt.ByteTag:
		return int32(value.Value), true
	case *nbt.ShortTag:
		return int32(value.Value), true
	case *nbt.IntTag:
		return value.Value, true
	default:
		return 0, false
	}
}

// SavedFurnaces snapshots all local furnace state in stable coordinate order.
func (e *Engine) SavedFurnaces() []world.SavedFurnace {
	e.mu.RLock()
	defer e.mu.RUnlock()
	positions := make([]FurnaceKey, 0, len(e.furnaces))
	for key := range e.furnaces {
		positions = append(positions, key)
	}
	sort.Slice(positions, func(i, j int) bool {
		if positions[i].Dimension != positions[j].Dimension {
			return positions[i].Dimension < positions[j].Dimension
		}
		if positions[i].Position.X != positions[j].Position.X {
			return positions[i].Position.X < positions[j].Position.X
		}
		if positions[i].Position.Y != positions[j].Position.Y {
			return positions[i].Position.Y < positions[j].Position.Y
		}
		return positions[i].Position.Z < positions[j].Position.Z
	})
	saved := make([]world.SavedFurnace, 0, len(positions))
	for _, key := range positions {
		furnace := e.furnaces[key]
		if furnace == nil {
			continue
		}
		saved = append(saved, world.SavedFurnace{
			Dimension: key.Dimension, X: key.Position.X, Y: key.Position.Y, Z: key.Position.Z,
			Kind:    uint8(furnace.Kind),
			InputID: furnace.InputSlot.ItemID, InputCount: furnace.InputSlot.Count, InputDamage: furnace.InputSlot.Damage,
			FuelID: furnace.FuelSlot.ItemID, FuelCount: furnace.FuelSlot.Count, FuelDamage: furnace.FuelSlot.Damage,
			OutputID: furnace.OutputSlot.ItemID, OutputCount: furnace.OutputSlot.Count, OutputDamage: furnace.OutputSlot.Damage,
			BurnTimeRemaining: furnace.BurnTimeRemaining, MaxBurnTime: furnace.MaxBurnTime,
			CookTimeProgress: furnace.CookTimeProgress, CookTimeTotal: furnace.CookTimeTotal,
		})
	}
	return saved
}

// RestoreFurnaces installs validated furnace state loaded from the world save.
func (e *Engine) RestoreFurnaces(saved []world.SavedFurnace) error {
	data := &world.LevelData{Furnaces: saved}
	if err := world.ValidateSavedFurnaces(data.Furnaces); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.furnaces = make(map[FurnaceKey]*inventory.FurnaceBlockEntity, len(saved))
	for _, value := range saved {
		pos := world.BlockPos{X: value.X, Y: value.Y, Z: value.Z}
		key := FurnaceKey{Dimension: value.Dimension, Position: pos}
		e.furnaces[key] = &inventory.FurnaceBlockEntity{
			Kind:              inventory.FurnaceKind(value.Kind),
			InputSlot:         inventory.ItemStack{ItemID: value.InputID, Count: value.InputCount, Damage: value.InputDamage},
			FuelSlot:          inventory.ItemStack{ItemID: value.FuelID, Count: value.FuelCount, Damage: value.FuelDamage},
			OutputSlot:        inventory.ItemStack{ItemID: value.OutputID, Count: value.OutputCount, Damage: value.OutputDamage},
			BurnTimeRemaining: value.BurnTimeRemaining, MaxBurnTime: value.MaxBurnTime,
			CookTimeProgress: value.CookTimeProgress, CookTimeTotal: value.CookTimeTotal,
		}
	}
	return nil
}

func (e *Engine) tickNaturalMobSpawningLocked() {
	// 1. Despawn distant mobs (> 128 blocks from all alive players)
	for id, m := range e.Mobs {
		if m == nil {
			delete(e.Mobs, id)
			continue
		}
		if m.Dimension != e.CurrentDimension {
			continue
		}
		if !m.IsAlive {
			e.markMobChunkDirtyLocked(m.Dimension, m.Position)
			delete(e.Mobs, id)
			continue
		}
		tooFar := true
		for _, p := range e.Players {
			if p != nil && p.IsAlive && m.Position.DistanceTo(p.Position) < 128.0 {
				tooFar = false
				break
			}
		}
		if tooFar {
			e.markMobChunkDirtyLocked(m.Dimension, m.Position)
			delete(e.Mobs, id)
		}
	}

	// 2. Count current mobs in dimension
	hostileCount := 0
	passiveCount := 0
	beeCount := 0
	ambientCount := 0
	for _, m := range e.Mobs {
		if m == nil || !m.IsAlive || m.Dimension != e.CurrentDimension {
			continue
		}
		switch m.Type {
		case MobZombie, MobHusk, MobZombieVillager, MobFrostbite, MobSkeleton, MobStray, MobCreeper, MobSpider, MobCaveSpider, MobEnderman, MobSilverfish, MobSlime:
			hostileCount++
		case MobBee:
			passiveCount++
			beeCount++
		case MobCow, MobMooshroom, MobPig, MobSheep, MobChicken, MobRabbit, MobTurtle:
			passiveCount++
		case MobBat:
			ambientCount++
		}
	}

	// Pick a player to spawn around
	var targetPlayer *PlayerEntity
	for _, p := range e.Players {
		if p != nil && p.IsAlive {
			targetPlayer = p
			break
		}
	}
	if targetPlayer == nil {
		return
	}

	pPos := targetPlayer.Position
	randAngle := float64(e.TickCount%360) * math.Pi / 180.0
	randDist := 28.0 + float64((e.TickCount*17)%20)
	sx := pPos.X + randDist*math.Cos(randAngle)
	sz := pPos.Z + randDist*math.Sin(randAngle)
	wx := int32(math.Floor(sx))
	wz := int32(math.Floor(sz))

	if e.CurrentDimension == 0 && ambientCount < 8 {
		if caveY, ok := e.findBatCaveSpawnYLocked(wx, wz); ok {
			e.spawnMobLocked(MobBat, Vec3{X: sx, Y: caveY, Z: sz})
			return
		}
	}

	// Find top surface block
	var surfY float64 = -999
	for y := int32(110); y >= -50; y-- {
		b := e.getBlockLocked(wx, y, wz)
		above := e.getBlockLocked(wx, y+1, wz)
		above2 := e.getBlockLocked(wx, y+2, wz)
		if IsSolidBlock(b) && (above == 0 || above == 31 || above == 37 || above == 38) && above2 == 0 {
			surfY = float64(y + 1)
			break
		}
	}
	if surfY < -60 {
		return
	}

	spawnPos := Vec3{X: sx, Y: surfY, Z: sz}
	daytime := e.WorldTime % 24000
	isNight := daytime >= 13000 && daytime <= 23000

	if e.CurrentDimension == 1 { // Nether
		if hostileCount < 20 {
			mobType := MobSkeleton
			if (e.TickCount % 3) == 0 {
				mobType = MobEnderman
			}
			e.spawnMobLocked(mobType, spawnPos)
		}
	} else if e.CurrentDimension == 2 { // The End
		if hostileCount < 25 {
			e.spawnMobLocked(MobEnderman, spawnPos)
		}
	} else { // Overworld
		if isNight && hostileCount < 25 {
			biome := gen.BiomePlains
			chunkPos := (world.BlockPos{X: wx, Y: int32(surfY), Z: wz}).ToChunkPos()
			if chunk := e.DimensionWorlds[0][chunkPos]; chunk != nil {
				biome = gen.BiomeType(chunk.GetBiome(wx, int32(surfY), wz))
			}
			mobTypes := naturalHostileMobTypesForBiome(biome)
			choice := mobTypes[(int(e.TickCount) % len(mobTypes))]
			e.spawnMobLocked(choice, spawnPos)
		} else if !isNight && passiveCount < 20 {
			ground := e.getBlockLocked(wx, int32(surfY-1), wz)
			if ground == 2 { // Grass block
				if beeCount < 6 && e.TickCount%300 == 0 && e.hasNearbyBeeFlowerLocked(wx, int32(surfY), wz) {
					e.spawnMobLocked(MobBee, spawnPos)
					return
				}
				animals := []MobType{MobCow, MobPig, MobSheep, MobChicken, MobRabbit}
				choice := animals[(int(e.TickCount) % len(animals))]
				e.spawnMobLocked(choice, spawnPos)
			}
		}
	}
}

func naturalHostileMobTypesForBiome(biome gen.BiomeType) []MobType {
	mobTypes := []MobType{MobZombie, MobSkeleton, MobSpider, MobCreeper, MobEnderman}
	if biome == gen.BiomeTaiga || biome == gen.BiomeMountains {
		mobTypes = append(mobTypes, MobFrostbite)
	}
	return mobTypes
}

func (e *Engine) hasNearbyBeeFlowerLocked(x, y, z int32) bool {
	for dy := int32(-1); dy <= 1; dy++ {
		for dz := int32(-6); dz <= 6; dz++ {
			for dx := int32(-6); dx <= 6; dx++ {
				if isBeeFlower(e.getBlockLocked(x+dx, y+dy, z+dz)) {
					return true
				}
			}
		}
	}
	return false
}

// findBatCaveSpawnYLocked finds a simple cave spawn position in the sampled
// column. Vanilla also checks local difficulty and block light; this project
// currently uses a roofed, two-block-high cavity below sea level as a proxy.
func (e *Engine) findBatCaveSpawnYLocked(x, z int32) (float64, bool) {
	for y := int32(62); y >= -50; y-- {
		if IsSolidBlock(e.getBlockLocked(x, y, z)) &&
			isBatSpawnSpace(e.getBlockLocked(x, y+1, z)) &&
			isBatSpawnSpace(e.getBlockLocked(x, y+2, z)) &&
			IsSolidBlock(e.getBlockLocked(x, y+3, z)) {
			return float64(y + 1), true
		}
	}
	return 0, false
}

func isBatSpawnSpace(block int32) bool {
	return block == 0 || block == 31 || block == 37 || block == 38
}

func (e *Engine) spawnMobLocked(mobType MobType, pos Vec3) *MobEntity {
	if !validMobType(mobType) || !validPlayerKinematics(pos, 0, 0) {
		return nil
	}
	id := e.nextMobID
	e.nextMobID++
	m := NewMobEntity(id, mobType, pos)
	if mobType == MobFrostbite {
		seed := e.nextRandomTickValueLocked()
		if seed%4 == 0 {
			m.IceBallAmmo = 1 + int32((seed>>2)%3)
		}
	}
	m.Dimension = e.CurrentDimension
	e.Mobs[id] = m
	e.markMobChunkDirtyLocked(m.Dimension, m.Position)
	return m
}

// ConsumeFood eats one unit of food from player's inventory, restoring hunger and saturation points.
func (e *Engine) ConsumeFood(playerID int32, slotIdx int) (bool, int) {
	e.mu.Lock()
	defer e.mu.Unlock()

	p, ok := e.Players[playerID]
	if !ok || !p.IsAlive || p.Inventory == nil {
		return false, 0
	}
	if slotIdx < 0 || slotIdx >= len(p.Inventory.Slots) {
		return false, 0
	}
	slot := &p.Inventory.Slots[slotIdx]
	if slot.IsEmpty() {
		return false, 0
	}
	food, isFood := inventory.FoodRegistry[slot.ItemID]
	if !isFood {
		return false, 0
	}
	if slot.ItemID == inventory.ItemSuspiciousStew {
		food.Effects = inventory.SuspiciousStewEffects(slot.Damage)
	}
	consumedItemID := slot.ItemID
	if p.Hunger >= 20 && !food.AlwaysEdible {
		return false, 0 // Full stomach
	}
	e.consumeFoodEffectsLocked(p, food)

	p.Hunger += food.HungerRestored
	if p.Hunger > 20 {
		p.Hunger = 20
	}
	p.Saturation += food.Saturation
	if p.Saturation > float32(p.Hunger) {
		p.Saturation = float32(p.Hunger)
	}

	slot.Count--
	if slot.Count <= 0 {
		*slot = inventory.ItemStack{}
	}
	if food.RemainderItemID != 0 {
		if slot.IsEmpty() {
			*slot = inventory.ItemStack{ItemID: food.RemainderItemID, Count: 1}
		} else if remainder := p.Inventory.AddItem(food.RemainderItemID, 1); remainder > 0 {
			e.spawnItemDropLocked(food.RemainderItemID, remainder, p.Position, Vec3{}, 0.3)
		}
	}

	select {
	case e.Events <- WorldEvent{
		Type:     "player_eat",
		PlayerID: playerID,
		BlockID:  consumedItemID,
	}:
	default:
	}

	return true, p.Hunger
}

// EatCakeSlice consumes one slice from a placed cake and restores its vanilla
// hunger and saturation. Cake remains usable when the hunger bar is full.
func (e *Engine) EatCakeSlice(playerID int32, pos world.BlockPos) bool {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) ||
		!e.IsChunkLoadedInDimension(e.GetDimension(), pos.ToChunkPos()) {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || !player.IsAlive || player.GameMode == 3 || player.Inventory == nil {
		return false
	}
	state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	bites, ok := inventory.CakeStateProperties(state)
	if !ok {
		return false
	}
	eye := player.Position.Add(Vec3{Y: 1.62})
	center := Vec3{X: float64(pos.X) + 0.5, Y: float64(pos.Y) + 0.45, Z: float64(pos.Z) + 0.5}
	toCake := center.Sub(eye)
	distance := toCake.Length()
	if distance > 5 || distance <= 1e-9 {
		return false
	}
	blockHit := RaycastBlocks(eye, toCake, distance+0.1, e.getBlockLocked)
	if blockHit.Hit && (blockHit.BlockX != pos.X || blockHit.BlockY != pos.Y || blockHit.BlockZ != pos.Z) {
		return false
	}
	if player.GameMode != 1 {
		player.Hunger += 2
		if player.Hunger > 20 {
			player.Hunger = 20
		}
		player.Saturation += 0.4
		if player.Saturation > float32(player.Hunger) {
			player.Saturation = float32(player.Hunger)
		}
	}
	if bites == 6 {
		e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.ItemAir)
	} else {
		e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.CakeBlockState(bites+1))
	}
	select {
	case e.Events <- WorldEvent{Type: "player_eat", PlayerID: playerID, BlockPos: pos, BlockID: inventory.ItemCake}:
	default:
	}
	return true
}

// SwitchDimension transitions the active simulation to another dimension (0: Overworld, 1: Nether, 2: The End).
func (e *Engine) SwitchDimension(dim int) {
	e.mobMu.Lock()
	defer e.mobMu.Unlock()
	e.mu.Lock()
	defer e.mu.Unlock()

	if dim < 0 || dim > 2 || dim == e.CurrentDimension {
		return
	}
	e.DimensionWorlds[e.CurrentDimension] = e.World
	e.CurrentDimension = dim
	if e.DimensionWorlds[dim] == nil {
		e.DimensionWorlds[dim] = make(map[world.ChunkPos]*world.Chunk)
	}
	e.World = e.DimensionWorlds[dim]
	e.Storage = e.DimensionStorage[dim]

	// If entering The End for the first time, spawn Ender Dragon and End Crystals
	if dim == 2 && e.EnderDragon == nil {
		e.spawnEndBossLocked()
	}

	select {
	case e.Events <- WorldEvent{
		Type:    "dimension_change",
		BlockID: int32(dim),
	}:
	default:
	}
}

// GetDimension returns current active dimension index (0: Overworld, 1: Nether, 2: End).
func (e *Engine) GetDimension() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.CurrentDimension
}

func (e *Engine) spawnEndBossLocked() {
	e.EnderDragon = &EnderDragon{
		Position:  Vec3{X: 0, Y: 75.0, Z: 0},
		Health:    200.0,
		MaxHealth: 200.0,
		IsAlive:   true,
		Phase:     0,
		TargetPos: Vec3{X: 0, Y: 75.0, Z: 0},
	}

	// 8 End Crystals atop obsidian towers
	pillarAngles := []float64{0, 45, 90, 135, 180, 225, 270, 315}
	pillarHeights := []int32{78, 86, 92, 82, 98, 84, 90, 80}

	for idx, angDeg := range pillarAngles {
		rad := angDeg * math.Pi / 180.0
		px := math.Round(42.0 * math.Cos(rad))
		pz := math.Round(42.0 * math.Sin(rad))
		topY := float64(pillarHeights[idx] + 2)

		cid := e.nextCrystalID
		e.nextCrystalID++
		e.EndCrystals[cid] = &EndCrystal{
			ID:       cid,
			Position: Vec3{X: px, Y: topY, Z: pz},
			IsAlive:  true,
		}
	}
}

// SpawnEndBoss publicly initializes the boss encounter in The End.
func (e *Engine) SpawnEndBoss() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.spawnEndBossLocked()
}

func (e *Engine) attackEndCrystalLocked(crystalID int32) bool {
	c, ok := e.EndCrystals[crystalID]
	if !ok || !c.IsAlive {
		return false
	}
	c.IsAlive = false

	// If dragon is tethered to this crystal, deal 10.0 HP damage to dragon!
	if e.EnderDragon != nil && e.EnderDragon.IsAlive && e.EnderDragon.HealingCrystalID == crystalID {
		e.EnderDragon.Health -= 10.0
		e.EnderDragon.HealingCrystalID = 0
		if e.EnderDragon.Health <= 0 {
			e.EnderDragon.Health = 0
			e.EnderDragon.IsDying = true
		}
	}

	// Detonate in 4.0 block radius
	for _, p := range e.Players {
		if p.IsAlive && p.Position.DistanceTo(c.Position) < 6.0 {
			e.applyPlayerDamageLocked(p, 8.0, "explosion")
		}
	}
	return true
}

// AttackEndCrystal detonates an active End Crystal when attacked.
func (e *Engine) AttackEndCrystal(crystalID int32) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.attackEndCrystalLocked(crystalID)
}

// SetDragonHealingCrystal sets the active healing tether crystal ID.
func (e *Engine) SetDragonHealingCrystal(crystalID int32) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.EnderDragon != nil {
		e.EnderDragon.HealingCrystalID = crystalID
	}
}

func (e *Engine) damageEnderDragonLocked(damage float32) bool {
	if !validDamageAmount(damage) || e.EnderDragon == nil || !e.EnderDragon.IsAlive || e.EnderDragon.IsDying {
		return false
	}
	e.EnderDragon.Health -= damage
	if e.EnderDragon.Health <= 0 {
		e.EnderDragon.Health = 0
		e.EnderDragon.IsDying = true
		return true
	}
	return false
}

// DamageEnderDragon inflicts direct damage on the boss.
func (e *Engine) DamageEnderDragon(damage float32) (killed bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.damageEnderDragonLocked(damage)
}

// GetEnderDragon returns snapshot of current Ender Dragon state.
func (e *Engine) GetEnderDragon() *EnderDragon {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.EnderDragon == nil {
		return nil
	}
	cp := *e.EnderDragon
	return &cp
}

// GetEndCrystals returns snapshot of active End Crystals.
func (e *Engine) GetEndCrystals() []EndCrystal {
	e.mu.RLock()
	defer e.mu.RUnlock()
	res := make([]EndCrystal, 0, len(e.EndCrystals))
	for _, c := range e.EndCrystals {
		res = append(res, *c)
	}
	return res
}

// tickEnderDragonLocked advances the dragon while Engine.mu is held by Tick.
func (e *Engine) tickEnderDragonLocked() {
	dragon := e.EnderDragon
	if dragon == nil {
		return
	}

	if dragon.IsDying {
		dragon.DeathTicks++
		if dragon.DeathTicks >= 100 {
			dragon.IsAlive = false
			dragon.IsDying = false
			// Spawn massive XP/celebration drops without deadlocking
			e.spawnItemDropLocked(264, 64, Vec3{X: 0, Y: 68, Z: 0}, Vec3{Y: 0.2}, 0.3)
		}
		return
	}

	if !dragon.IsAlive {
		return
	}

	// Flap wings
	dragon.WingAngle += 0.2
	if dragon.WingAngle > math.Pi*2 {
		dragon.WingAngle -= math.Pi * 2
	}

	// Healing tether: find closest alive End Crystal within 45 blocks
	dragon.HealingCrystalID = 0
	for _, c := range e.EndCrystals {
		if c.IsAlive && dragon.Position.DistanceTo(c.Position) < 45.0 {
			dragon.HealingCrystalID = c.ID
			dragon.Health = float32(math.Min(200.0, float64(dragon.Health+0.2))) // Regenerate
			break
		}
	}

	// Dragon AI Flight: Smooth 3D circular flight circling (0, 75, 0)
	flightAngle := float64(e.TickCount%1200) * (2.0 * math.Pi / 300.0)
	targetRadius := 40.0
	targetHeight := 75.0 + math.Sin(flightAngle*2.0)*6.0

	// Dive attack mode
	if dragon.DiveCooldown > 0 {
		dragon.DiveCooldown--
	} else if len(e.Players) > 0 {
		// Pick closest player to swoop down
		for _, p := range e.Players {
			if p.IsAlive {
				targetRadius = 8.0
				targetHeight = p.Position.Y + 2.0
				dist := dragon.Position.DistanceTo(p.Position)
				if dist < 4.0 {
					e.applyPlayerDamageLocked(p, 6.0, "ender_dragon")
					dragon.DiveCooldown = 300 // 15s between dives
				}
				break
			}
		}
	}

	destX := targetRadius * math.Cos(flightAngle)
	destZ := targetRadius * math.Sin(flightAngle)
	destPos := Vec3{X: destX, Y: targetHeight, Z: destZ}

	toDest := destPos.Sub(dragon.Position)
	distToDest := toDest.Length()
	if distToDest > 0.1 {
		dir := toDest.Scale(1.0 / distToDest)
		speed := 0.35
		dragon.Velocity = dir.Scale(speed)
		dragon.Position = dragon.Position.Add(dragon.Velocity)
		dragon.Yaw = float32(math.Atan2(-dir.X, dir.Z) * 180.0 / math.Pi)
		dragon.Pitch = float32(-math.Asin(dir.Y) * 180.0 / math.Pi)
	}
}
