package main

import (
	"bufio"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"math"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"runtime/debug"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/protocol"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/sound"
	"github.com/HUA503/minecraft-go/pkg/world"
	"github.com/HUA503/minecraft-go/pkg/world/gen"
)

type RemotePlayer struct {
	Pos   sim.Vec3
	Yaw   float32
	Pitch float32
}

type sectionMeshJob struct {
	key        [3]int32
	generation uint64
	revision   uint64
	priority   int64
	engine     *sim.Engine
}

type chunkStreamJob struct {
	pos        world.ChunkPos
	generation uint64
	dimension  int
	priority   int64
	engine     *sim.Engine
	generator  *gen.Generator
	unload     bool
}

type chunkStreamKey struct {
	dimension int
	pos       world.ChunkPos
}

type chunkStreamFailureKey struct {
	dimension int
	pos       world.ChunkPos
	unload    bool
}

type chunkStreamFailure struct {
	generation uint64
	retryAfter time.Time
}

type ClientScreenState int

type translucentTriangle struct {
	v0, v1, v2 render.ScreenVertex
}

type visibleRenderSection struct {
	mesh            *render.Mesh
	chunkPos        world.ChunkPos
	distanceSquared float64
	sectionY        int32
}

var crashLogMu sync.Mutex

const (
	ScreenTitle ClientScreenState = iota
	ScreenWorldSelect
	ScreenNewWorld
	ScreenOptions
	ScreenMultiplayer
	ScreenServerEntry
	ScreenPlaying
)

type Client struct {
	wndRef                   *render.Window
	screenState              ClientScreenState
	saveMgr                  *world.SaveManager
	currentWorldDir          string
	currentWorldName         string
	availableWorlds          []render.WorldInfo
	worldScanResult          chan []render.WorldInfo
	worldScanPending         bool
	selectedWorldIdx         int
	newWorldName             string
	newWorldMode             int // 0: Survival, 1: Creative
	newWorldAllowCommands    bool
	newWorldSeedText         string
	newWorldActiveBox        int // 0: Name, 1: Seed
	titleSpBtn               [4]int
	titleMpBtn               [4]int
	titleQuitBtn             [4]int
	titleOptionsBtn          [4]int
	optionsScaleBtn          [4]int
	optionsOperatorItemsBtn  [4]int
	optionsDoneBtn           [4]int
	guiScaleChoice           int
	operatorItemsTab         bool
	multiplayerServers       []render.ServerListEntry
	selectedServerIdx        int
	serverListButtons        render.MultiplayerScreenButtons
	serverEntryTitle         string
	serverEntryName          string
	serverEntryAddress       string
	serverEntryStatus        string
	serverEntryActiveField   int
	serverEntryNameRect      [4]int
	serverEntryAddressRect   [4]int
	serverEntryPrimary       [4]int
	serverEntryCancel        [4]int
	serverScreenStatus       string
	connectResult            chan error
	connecting               bool
	wsPlayBtn                [4]int
	wsNewBtn                 [4]int
	wsBackBtn                [4]int
	wsRects                  [][4]int
	nwCreateBtn              [4]int
	nwCancelBtn              [4]int
	nwModeBtn                [4]int
	nwCommandsBtn            [4]int
	nwNameBox                [4]int
	nwSeedBox                [4]int
	cursorItem               inventory.ItemStack
	craftGrid                [9]inventory.ItemStack
	craftResult              inventory.ItemStack
	isCraftingTableOpen      bool
	isLoomOpen               bool
	loomInputs               [3]inventory.ItemStack
	loomResult               inventory.ItemStack
	loomPatternIndex         int
	isGrindstoneOpen         bool
	grindstoneInputs         [2]inventory.ItemStack
	grindstoneResult         inventory.ItemStack
	isCartographyOpen        bool
	cartographyInputs        [2]inventory.ItemStack
	cartographyResult        inventory.ItemStack
	cartographyOperation     inventory.CartographyOperation
	isFurnaceOpen            bool
	currentFurnacePos        world.BlockPos
	isBrewingStandOpen       bool
	currentBrewingStandPos   world.BlockPos
	isHopperOpen             bool
	currentHopperPos         world.BlockPos
	isCrafterOpen            bool
	currentCrafterPos        world.BlockPos
	crafterIsDispenser       bool
	isChestOpen              bool
	isEnderChestOpen         bool
	enderChestInventory      inventory.ChestBlockEntity
	currentChestPos          world.BlockPos
	currentChestTitle        string
	currentChestPartner      world.BlockPos
	hasCurrentChestPartner   bool
	serverAddr               string
	username                 string
	uuid                     [16]byte
	conn                     net.Conn
	networkDone              chan struct{}
	networkSendQueue         chan protocol.Packet
	networkSendDone          chan struct{}
	networkSendStop          chan struct{}
	networkSendStopOnce      sync.Once
	networkInventoryUpdates  chan protocol.PlayerInventorySnapshotPacket
	networkItemDropUpdates   chan protocol.ItemDropUpdatePacket
	serverDropIDs            map[int32]int32
	networkInventorySequence atomic.Uint32
	creativePickSeq          uint32
	creativePickCursor       inventory.ItemStack
	networkDisconnected      atomic.Bool
	lastNetworkPositionSend  time.Time
	state                    protocol.ConnectionState
	framebuf                 *render.Framebuffer
	renderPanicCount         int
	quitSaving               atomic.Bool
	quitSaveFailed           atomic.Bool
	autosaveFailed           atomic.Bool
	simulationTickFailed     atomic.Bool
	chunkStreamFailed        atomic.Bool
	quitSaveDone             chan struct{}
	worldStarting            atomic.Bool
	worldStartFailed         atomic.Bool
	worldStartCapturePending atomic.Bool
	worldStartDone           chan struct{}
	camera                   *render.Camera
	engine                   *sim.Engine
	tickAccumulator          float64
	player                   *sim.PlayerEntity
	craftingMgr              *inventory.CraftingManager
	isLocal                  bool
	allowCommands            bool
	meshCache                map[[3]int32]*render.Mesh
	meshCacheRevisions       map[[3]int32]uint64
	translucentScratch       []translucentTriangle  // RenderFrame-owned; reused to avoid per-frame sort-buffer allocation.
	visibleSectionScratch    []visibleRenderSection // RenderFrame-owned; retains the visible section list between frames.
	visibleChunkScratch      []world.ChunkPos       // RenderFrame-owned; reused for block-entity snapshot lookup.
	meshGeneration           uint64
	meshRevisions            map[[3]int32]uint64
	meshMu                   sync.RWMutex
	meshJobsMu               sync.Mutex
	meshJobsPending          map[[3]int32]sectionMeshJob
	meshJobsRunning          map[[3]int32]sectionMeshJob
	meshJobsWake             chan struct{}
	meshWorkerStopped        bool // protected by meshJobsMu
	meshWorkerRestartCount   int  // protected by meshJobsMu
	meshWorkerOnce           sync.Once
	bellSwingMu              sync.Mutex
	bellSwingStarted         map[world.BlockPos]time.Time
	autosaveWG               sync.WaitGroup
	autosaveRunning          atomic.Bool
	streamJobsMu             sync.Mutex
	streamJobsPending        map[chunkStreamKey]chunkStreamJob
	streamJobsRunning        map[chunkStreamKey]chunkStreamJob
	streamJobsFailed         map[chunkStreamFailureKey]chunkStreamFailure
	streamJobsPrunedAt       time.Time
	streamJobsWake           chan struct{}
	streamJobsIdle           chan struct{}
	streamJobsActive         int
	streamWorkerStopped      bool // protected by streamJobsMu
	streamWorkerRestartCount int  // protected by streamJobsMu
	streamWorkerOnce         sync.Once
	chunkStreamDrainTimeout  time.Duration
	streamCenterChunkX       atomic.Int32
	streamCenterChunkZ       atomic.Int32
	streamRadius             atomic.Int32
	remoteMu                 sync.RWMutex
	remotePlayers            map[string]*RemotePlayer
	lastRemotePos            sim.Vec3
	targetedPos              world.BlockPos
	targetedFace             world.BlockPos
	targetedHitPos           sim.Vec3
	hasTarget                bool
	targetedFrame            sim.ItemFrameEntity
	hasTargetedFrame         bool
	frameBreakLatch          bool
	walkCycle                float64
	isMoving                 bool
	isSprinting              bool
	isSneaking               bool
	wasSpaceDown             bool
	genOverworld             *gen.Generator
	genNether                *gen.Generator
	genEnd                   *gen.Generator
	currentDim               gen.Dimension
	portalStandTime          float64
	loadedChunks             map[world.ChunkPos]bool
	lastChunkX               int32
	lastChunkZ               int32
	lastChunkStreamTime      time.Time
	// Authentic Minecraft Mining State
	isMining                bool
	breakProgress           float64 // 0.0 to 1.0
	miningPos               world.BlockPos
	hasMiningBlock          bool
	swingProgress           float64 // 0.0 to 1.0
	isSwinging              bool
	isUsingSpyglass         bool
	spearNextAttack         time.Time
	spearChargeStarted      time.Time
	spearChargeItem         int32
	tridentUseStarted       time.Time
	tridentUseItem          int32
	bowUseStarted           time.Time
	bowUseItem              int32
	crossbowUseStarted      time.Time
	crossbowShotID          int32
	crossbowShotKills       map[sim.MobType]bool
	windChargeCooldown      float64
	windChargeLaunchActive  bool
	windChargeLaunchStartY  float64
	windChargeLaunchPeakY   float64
	windChargeLaunchStarted time.Time
	iceBallCooldown         float64
	lastHitSoundTime        time.Time
	placeCooldown           float64
	mapRefreshCooldown      float64
	mapBannerClickLatched   bool
	campfireSmokeTimer      float64
	particles               []render.Particle
	showInventoryGUI        bool
	lecternBookOpen         bool
	lecternBookPos          world.BlockPos
	lecternBookPages        []string
	lecternBookPage         int
	creativeTab             inventory.CreativeCategory
	creativeKeyboardFocus   render.GUISlotHit
	creativeSearch          string
	creativeSearchCursor    int
	creativeSearchAnchor    int
	creativeSearchActive    bool
	creativeSearchDragging  bool
	creativeScrollRow       int
	creativeScrollDrag      bool
	creativeScrollOffset    int
	creativeWheelRemainder  int
	creativeDrag            creativeInventoryDrag
	creativeHotbars         inventory.CreativeHotbarPresets
	showAdvancementsGUI     bool
	advancementsFromPause   bool
	optionsFromPause        bool
	advancementTab          int
	advancementScroll       int
	advancementToast        *advancementToast
	advancementToastQueue   []advancementToast
	showPauseMenu           bool
	backBtnRect             [4]int
	advancementsBtnRect     [4]int
	pauseOptionsBtnRect     [4]int
	quitBtnRect             [4]int
	isEating                bool
	eatTimer                float64
	lastMunchSound          time.Time
	showDebugF3             bool
	lastStepTime            time.Time
	fpsCounter              int
	currentFPS              int
	fpsTimer                time.Time
	lastFrameDuration       float64
	isChatOpen              bool
	chatInput               string
	chatMessages            []render.ChatMessage
	isSignEditorOpen        bool
	currentSignPos          world.BlockPos
	signEditorLines         [4]string
	signEditorActiveLine    int
	signEditorBack          bool
	advancements            map[string]bool
	isCreative              bool
	isFlying                bool
	perspectiveMode         int // 0: 1st person, 1: 3rd person back, 2: 3rd person front
	lastPlayerHealth        float32
	hurtFlashTimer          float64
	currentEyeHeight        float64
	targetFov               float64
	equipProgress           float64
	lastSelectedSlot        int
	respawnBtnRect          [4]int
	deathTitleBtnRect       [4]int
}

type advancementToast struct {
	title      string
	iconItemID int32
	startedAt  time.Time
}

func buildSectionMeshSafely(engine *sim.Engine, key [3]int32) (mesh *render.Mesh, buildErr error) {
	return buildSectionMeshWithPanicFallback(key, func() *render.Mesh {
		originX, originY, originZ := key[0]*16, key[1]*16, key[2]*16
		if engine.SectionIsEmpty(originX, originY, originZ) {
			return &render.Mesh{}
		}
		blocks := engine.SnapshotSectionBlocks(originX, originY, originZ)
		return render.BuildSectionMeshAtOriginWithLocalData(blocks.GetBlockLocal, blocks.BannerPatternsAtLocal, blocks.GetBiomeLocal, originX, originY, originZ)
	})
}

func buildSectionMeshWithPanicFallback(key [3]int32, build func() *render.Mesh) (mesh *render.Mesh, buildErr error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			stack := debug.Stack()
			msg := fmt.Sprintf("CLIENT SECTION MESH BUILD PANIC at section %v: %v\n\nStack:\n%s", key, recovered, stack)
			log.Print(msg)
			writeCrashLog(msg)
			// Keep the failed section empty so other chunks remain renderable, and
			// return the failure so the client can show its recovery warning.
			mesh = &render.Mesh{}
			buildErr = fmt.Errorf("build section mesh %v: %v", key, recovered)
		}
	}()
	mesh = build()
	if err := validateSectionMesh(mesh); err != nil {
		return &render.Mesh{}, fmt.Errorf("build section mesh %v: %w", key, err)
	}
	return mesh, nil
}

func validateSectionMesh(mesh *render.Mesh) error {
	if mesh == nil {
		return fmt.Errorf("mesh is nil")
	}
	if len(mesh.Indices)%3 != 0 {
		return fmt.Errorf("index count %d is not a triangle list", len(mesh.Indices))
	}
	if mesh.OpaqueIndexCount < 0 || mesh.OpaqueIndexCount > len(mesh.Indices) || mesh.OpaqueIndexCount%3 != 0 {
		return fmt.Errorf("opaque index count %d is invalid for %d indices", mesh.OpaqueIndexCount, len(mesh.Indices))
	}
	for i, vertexIndex := range mesh.Indices {
		if uint64(vertexIndex) >= uint64(len(mesh.Vertices)) {
			return fmt.Errorf("index %d references vertex %d outside %d vertices", i, vertexIndex, len(mesh.Vertices))
		}
	}
	for i, vertex := range mesh.Vertices {
		for component, value := range [...]float32{vertex.X, vertex.Y, vertex.Z, vertex.U, vertex.V} {
			if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
				return fmt.Errorf("vertex %d contains non-finite component %d", i, component)
			}
		}
		if vertex.FaceIndex > 6 {
			return fmt.Errorf("vertex %d has invalid face index %d", i, vertex.FaceIndex)
		}
	}
	return nil
}

func meshTriangleUnchecked(mesh *render.Mesh, index int) (render.Vertex, render.Vertex, render.Vertex) {
	return mesh.Vertices[mesh.Indices[index]], mesh.Vertices[mesh.Indices[index+1]], mesh.Vertices[mesh.Indices[index+2]]
}

// findSafeSpawnPoint discovers an authentic, randomized safe surface spawn location in the procedural world.
// Evaluates terrain elevation across random coordinates within the spawn region, ensuring the player
// is placed firmly on a solid walkable surface (grass, dirt, sand, stone) strictly above sea level (>= 62),
// completely clear of water or lava hazards, and with unobstructed headroom.
func findSafeSpawnPoint(generator *gen.Generator, engine *sim.Engine) sim.Vec3 {
	// Search nearby chunks in expanding rings. This keeps startup work local and
	// ensures each candidate chunk is generated or loaded at most once.
	for radius := int32(0); radius <= 3; radius++ {
		for dx := -radius; dx <= radius; dx++ {
			for dz := -radius; dz <= radius; dz++ {
				if radius > 0 && max(absInt32(dx), absInt32(dz)) != radius {
					continue
				}
				cp := world.ChunkPos{X: dx, Z: dz}
				dimension := int(generator.Dimension)
				chunk, err := engine.GetChunkInDimensionWithError(dimension, cp)
				if err != nil {
					log.Printf("[Client] Skipping unreadable spawn chunk %v in dimension %d: %v", cp, dimension, err)
					continue
				}
				if chunk == nil {
					chunk = generateChunkSafely(generator, cp)
					if chunk == nil {
						continue
					}
					engine.LoadGeneratedChunkInDimension(dimension, cp, chunk)
				}
				for localX := int32(0); localX < world.ChunkWidth; localX++ {
					for localZ := int32(0); localZ < world.ChunkWidth; localZ++ {
						wx := cp.X*world.ChunkWidth + localX
						wz := cp.Z*world.ChunkWidth + localZ
						for y := int32(110); y >= 62; y-- {
							b := chunk.GetBlock(wx, y, wz)
							if b == gen.BlockGrass || b == gen.BlockSand || b == gen.BlockDirt || b == gen.BlockStone {
								above1 := chunk.GetBlock(wx, y+1, wz)
								above2 := chunk.GetBlock(wx, y+2, wz)
								if !sim.IsSolidBlock(above1) && !sim.IsSolidBlock(above2) &&
									above1 != 8 && above1 != 9 && above1 != 10 && above1 != 11 &&
									above2 != 8 && above2 != 9 && above2 != 10 && above2 != 11 {
									return sim.Vec3{X: float64(wx) + 0.5, Y: float64(y + 1), Z: float64(wz) + 0.5}
								}
								break
							}
							if b == gen.BlockWater || b == gen.BlockFlowingWater {
								break
							}
						}
					}
				}
			}
		}
	}
	return sim.Vec3{X: 8.5, Y: 66.0, Z: 8.5}
}

func absInt32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

func handleSlotLeftClick(cursor *inventory.ItemStack, slot *inventory.ItemStack) {
	inventory.HandleSlotLeftClick(cursor, slot)
}

func handleSlotRightClick(cursor *inventory.ItemStack, slot *inventory.ItemStack) {
	inventory.HandleSlotRightClick(cursor, slot)
}

func (c *Client) clickHopperSlot(pos world.BlockPos, slot, button int) bool {
	if c == nil || c.engine == nil || slot < 0 || slot >= 5 || (button != 1 && button != 2) {
		return false
	}
	cursorBefore := c.cursorItem
	committed := c.engine.UpdateHopper(pos, func(hopper inventory.HopperBlockEntity) inventory.HopperBlockEntity {
		if button == 2 {
			handleSlotRightClick(&c.cursorItem, &hopper.Slots[slot])
		} else {
			handleSlotLeftClick(&c.cursorItem, &hopper.Slots[slot])
		}
		return hopper
	})
	if !committed {
		c.cursorItem = cursorBefore
	}
	return committed
}

func (c *Client) clickChestSlot(pos world.BlockPos, slot, button int) bool {
	if c == nil || c.engine == nil || slot < 0 || slot >= 27 || (button != 1 && button != 2) {
		return false
	}
	cursorBefore := c.cursorItem
	committed := c.engine.UpdateChest(pos, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		if button == 2 {
			handleSlotRightClick(&c.cursorItem, &chest.Slots[slot])
		} else {
			handleSlotLeftClick(&c.cursorItem, &chest.Slots[slot])
		}
		return chest
	})
	if !committed {
		c.cursorItem = cursorBefore
	}
	return committed
}

func (c *Client) openChest(pos world.BlockPos) {
	c.closeChest()
	c.currentChestPos = pos
	c.currentChestTitle = "箱子"
	c.isEnderChestOpen = false
	c.currentChestPartner, c.hasCurrentChestPartner = world.BlockPos{}, false
	if c.engine != nil {
		blockID := c.engine.GetBlockIfLoaded(pos.X, pos.Y, pos.Z)
		if inventory.BlockItemForState(blockID) == inventory.ItemEnderChest {
			c.currentChestTitle = "末影箱"
			c.isEnderChestOpen = true
		} else if facing, _, waterlogged, ok := inventory.BarrelWaterloggedStateProperties(blockID); ok {
			c.currentChestTitle = "木桶"
			c.engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.BarrelBlockState(facing, true, waterlogged))
		} else if itemID, facing, chestType, _, waterlogged, ok := inventory.CopperChestStateProperties(blockID); ok {
			c.currentChestTitle = inventory.CreativeItemDisplayName(itemID)
			c.engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.CopperChestBlockState(itemID, facing, chestType, true, waterlogged))
		} else if inventory.BlockItemForState(blockID) == inventory.ItemTrappedChest {
			c.currentChestTitle = "陷阱箱"
		} else if inventory.IsShulkerBoxBlock(blockID) {
			c.currentChestTitle = inventory.CreativeItemDisplayName(inventory.BlockItemForState(blockID))
		}
		c.currentChestPartner, c.hasCurrentChestPartner = c.engine.ChestPartner(pos)
		if c.player != nil && inventory.BlockItemForState(blockID) == inventory.ItemTrappedChest {
			c.engine.SetTrappedChestViewer(pos, c.player.ID, true)
		}
	}
	c.showInventoryGUI = false
	c.isCraftingTableOpen = false
	c.isLoomOpen = false
	c.isGrindstoneOpen = false
	c.isCartographyOpen = false
	c.isFurnaceOpen = false
	c.isBrewingStandOpen = false
	c.isHopperOpen = false
	c.isCrafterOpen = false
	c.isChestOpen = true
}

func (c *Client) closeChest() {
	if c == nil {
		return
	}
	if c.isChestOpen && c.engine != nil {
		pos := c.currentChestPos
		if c.player != nil {
			c.engine.SetTrappedChestViewer(pos, c.player.ID, false)
		}
		if facing, _, waterlogged, ok := inventory.BarrelWaterloggedStateProperties(c.engine.GetBlockIfLoaded(pos.X, pos.Y, pos.Z)); ok {
			c.engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.BarrelBlockState(facing, false, waterlogged))
		} else if itemID, facing, chestType, _, waterlogged, ok := inventory.CopperChestStateProperties(c.engine.GetBlockIfLoaded(pos.X, pos.Y, pos.Z)); ok {
			c.engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.CopperChestBlockState(itemID, facing, chestType, false, waterlogged))
		}
	}
	c.isChestOpen = false
	c.isEnderChestOpen = false
	c.currentChestTitle = ""
}

func (c *Client) clickEnderChestSlot(slot, button int) bool {
	if c == nil || c.player == nil || c.player.Inventory == nil || slot < 0 || slot >= len(c.enderChestInventory.Slots) || (button != 1 && button != 2) {
		return false
	}
	if button == 2 {
		handleSlotRightClick(&c.cursorItem, &c.enderChestInventory.Slots[slot])
	} else {
		handleSlotLeftClick(&c.cursorItem, &c.enderChestInventory.Slots[slot])
	}
	return true
}

func chestSlotCount(double bool) int {
	if double {
		return 54
	}
	return 27
}

func chestContainerPositions(primary, partner world.BlockPos, hasPartner bool) []world.BlockPos {
	if hasPartner {
		return []world.BlockPos{primary, partner}
	}
	return []world.BlockPos{primary}
}

func chestSlotLocation(primary, partner world.BlockPos, hasPartner bool, index int) (world.BlockPos, int, bool) {
	if index < 0 || index >= chestSlotCount(hasPartner) {
		return world.BlockPos{}, -1, false
	}
	if index >= 27 {
		return partner, index - 27, true
	}
	return primary, index, true
}

func consumeCraftingInput(slot *inventory.ItemStack, remainderID int32) int32 {
	if slot == nil || slot.IsEmpty() {
		return 0
	}
	inputID := slot.ItemID
	slot.Count--
	if remainderID == inputID && remainderID != 0 {
		slot.Count++
		return 0
	}
	if slot.Count <= 0 {
		if remainderID == 0 {
			*slot = inventory.ItemStack{}
		} else {
			*slot = inventory.ItemStack{ItemID: remainderID, Count: 1}
		}
		return 0
	}
	return remainderID
}

func (c *Client) updateCraftResult() {
	if c.craftingMgr == nil {
		return
	}
	if c.isCraftingTableOpen {
		grid := make([]inventory.ItemStack, 9)
		for i := 0; i < 9; i++ {
			grid[i] = c.craftGrid[i]
		}
		out, _, ok := c.craftingMgr.MatchCraftingStacksWithRemainders(grid, 3)
		if ok {
			c.craftResult = out
		} else {
			c.craftResult = inventory.ItemStack{}
		}
	} else {
		grid := make([]inventory.ItemStack, 4)
		for i := 0; i < 4; i++ {
			grid[i] = c.craftGrid[i]
		}
		out, _, ok := c.craftingMgr.MatchCraftingStacksWithRemainders(grid, 2)
		if ok {
			c.craftResult = out
		} else {
			c.craftResult = inventory.ItemStack{}
		}
	}
}

func (c *Client) CloseCurrentGUI() {
	for _, stack := range c.pendingItems() {
		c.returnPendingStack(stack)
	}
	c.clearPendingItems()

	c.showInventoryGUI = false
	c.isCraftingTableOpen = false
	c.isLoomOpen = false
	c.isGrindstoneOpen = false
	c.isCartographyOpen = false
	c.isFurnaceOpen = false
	c.isBrewingStandOpen = false
	c.isHopperOpen = false
	c.isCrafterOpen = false
	c.closeChest()
	if c.wndRef != nil {
		c.wndRef.SetMouseCaptured(true)
	}
}

// worldInputBlocked keeps UI callbacks from touching player/world state while
// an asynchronous start or save-and-quit task is replacing those objects.
func (c *Client) worldInputBlocked() bool {
	return c.quitSaving.Load() || c.worldStarting.Load()
}

func (c *Client) scanSavedWorlds() {
	c.availableWorlds = nil
	if c.worldScanPending {
		return
	}
	result := make(chan []render.WorldInfo, 1)
	c.worldScanResult = result
	c.worldScanPending = true
	go func() {
		var worlds []render.WorldInfo
		_ = runClientTaskWithPanicLog("saved world scan", func() {
			worlds = loadSavedWorlds()
		})
		result <- worlds
	}()
}

func (c *Client) pollSavedWorldScan() {
	if !c.worldScanPending || c.worldScanResult == nil {
		return
	}
	select {
	case worlds := <-c.worldScanResult:
		c.availableWorlds = worlds
		c.worldScanResult = nil
		c.worldScanPending = false
		if len(worlds) == 0 {
			c.selectedWorldIdx = -1
		} else if c.selectedWorldIdx < 0 || c.selectedWorldIdx >= len(worlds) {
			c.selectedWorldIdx = 0
		}
	default:
	}
}

func loadSavedWorlds() []render.WorldInfo {
	var worlds []render.WorldInfo
	savesDir := "saves"
	_ = os.MkdirAll(savesDir, 0755)
	entries, err := os.ReadDir(savesDir)
	if err != nil {
		return worlds
	}
	for _, entry := range entries {
		if entry.IsDir() {
			dirPath := filepath.Join(savesDir, entry.Name())
			datPath := filepath.Join(dirPath, "level.dat")
			if fi, err := os.Stat(datPath); err == nil {
				wInfo := render.WorldInfo{
					DirName:   entry.Name(),
					LevelName: entry.Name(),
					LastTime:  fi.ModTime(),
				}
				sm, err := world.NewSaveManager(dirPath)
				if err == nil {
					lvl, err := sm.LoadLevel()
					if err == nil && lvl != nil {
						if lvl.LevelName != "" {
							wInfo.LevelName = lvl.LevelName
						}
						wInfo.GameMode = lvl.GameMode
					}
					_ = sm.Close()
				}
				worlds = append(worlds, wInfo)
			}
		}
	}
	return worlds
}

func validSavedPlayerPosition(pos sim.Vec3) bool {
	return !math.IsNaN(pos.X) && !math.IsInf(pos.X, 0) && math.Abs(pos.X) <= 29_999_984 &&
		!math.IsNaN(pos.Y) && !math.IsInf(pos.Y, 0) && pos.Y >= -2048 && pos.Y <= 2048 &&
		!math.IsNaN(pos.Z) && !math.IsInf(pos.Z, 0) && math.Abs(pos.Z) <= 29_999_984
}

func savedWorldSpawn(player *sim.PlayerEntity) sim.Vec3 {
	validSpawn := func(pos sim.Vec3) bool {
		return validSavedPlayerPosition(pos) && pos.Y >= float64(world.MinWorldY) && pos.Y <= float64(world.MaxWorldY) &&
			(pos.X != 0 || pos.Y != 0 || pos.Z != 0)
	}
	if player != nil && validSpawn(player.SpawnPos) {
		return player.SpawnPos
	}
	if player != nil && validSpawn(player.Position) {
		return player.Position
	}
	return sim.Vec3{X: 8.5, Y: 66, Z: 8.5}
}

func validRemotePlayerPosition(pos protocol.PlayerPositionPacket) bool {
	return !math.IsNaN(pos.X) && !math.IsInf(pos.X, 0) && math.Abs(pos.X) <= world.WorldBorderLimit &&
		!math.IsNaN(pos.Y) && !math.IsInf(pos.Y, 0) && pos.Y >= float64(world.MinWorldY-64) && pos.Y <= float64(world.MaxWorldY+64) &&
		!math.IsNaN(pos.Z) && !math.IsInf(pos.Z, 0) && math.Abs(pos.Z) <= world.WorldBorderLimit &&
		!math.IsNaN(float64(pos.Yaw)) && !math.IsInf(float64(pos.Yaw), 0) &&
		!math.IsNaN(float64(pos.Pitch)) && !math.IsInf(float64(pos.Pitch), 0) && pos.Pitch >= -90 && pos.Pitch <= 90
}

func restoreSavedInventory(target *inventory.PlayerInventory, saved []world.SavedItemStack) {
	if target == nil {
		return
	}
	for _, item := range saved {
		if inventory.IsBundleItem(item.ItemID) {
			if !inventory.ValidateBundleContents(item.ItemID, item.Count, item.BundleContents, item.BundleContentCount) {
				continue
			}
		} else {
			hasBundleData := item.BundleContentCount != 0
			if !hasBundleData {
				for _, content := range item.BundleContents {
					if content != (inventory.BundleContentStack{}) {
						hasBundleData = true
						break
					}
				}
			}
			if hasBundleData {
				continue
			}
		}
		if item.Slot == world.PlayerOffhandInventorySlot {
			if target.Offhand.IsEmpty() && item.ItemID > 0 && item.Count > 0 {
				count := min(item.Count, inventory.GetMaxStackSize(item.ItemID))
				target.Offhand = inventory.ItemStack{ItemID: item.ItemID, Count: count, Damage: max(0, item.Damage), Components: item.Components, BundleContents: item.BundleContents, BundleContentCount: item.BundleContentCount}
			}
			continue
		}
		if item.Slot < 0 || item.Slot >= len(target.Slots) || item.ItemID <= 0 || item.Count <= 0 {
			continue
		}
		if !target.Slots[item.Slot].IsEmpty() {
			continue
		}
		count := item.Count
		if max := inventory.GetMaxStackSize(item.ItemID); count > max {
			count = max
		}
		damage := item.Damage
		if damage < 0 {
			damage = 0
		}
		if props, ok := inventory.GetToolProperties(item.ItemID); ok && props.MaxDurability > 0 && damage >= props.MaxDurability {
			continue
		}
		target.Slots[item.Slot] = inventory.ItemStack{ItemID: item.ItemID, Count: count, Damage: damage, Components: item.Components, BundleContents: item.BundleContents, BundleContentCount: item.BundleContentCount}
	}
}

func restoreSavedArmor(target *inventory.PlayerInventory, saved []world.SavedItemStack) {
	if target == nil {
		return
	}
	for _, item := range saved {
		if item.Slot < 0 || item.Slot >= len(target.Armor) || item.ItemID <= 0 || item.Count <= 0 || !inventory.CanEquipArmor(item.Slot, item.ItemID) {
			continue
		}
		if target.Armor[item.Slot].IsEmpty() {
			damage := max(0, item.Damage)
			target.Armor[item.Slot] = inventory.ItemStack{ItemID: item.ItemID, Count: 1, Damage: damage, Components: item.Components}
		}
	}
}

func savedArmorStacks(inv *inventory.PlayerInventory) []world.SavedItemStack {
	if inv == nil {
		return nil
	}
	saved := make([]world.SavedItemStack, 0, len(inv.Armor))
	for slot, item := range inv.Armor {
		if !item.IsEmpty() {
			saved = append(saved, world.SavedItemStack{Slot: slot, ItemID: item.ItemID, Count: 1, Damage: item.Damage, Components: item.Components})
		}
	}
	return saved
}

func (c *Client) syncPlayerArmorProtection() {
	if c == nil || c.engine == nil || c.player == nil || c.player.Inventory == nil {
		return
	}
	c.engine.SetPlayerArmorProtection(c.player.ID, inventory.CalculateArmorProtection(c.player.Inventory.Armor))
}

func createUniqueWorldDirectory(dirName string) (string, error) {
	name := filepath.Base(filepath.Clean(dirName))
	if name == "." || name == string(filepath.Separator) || name == "" {
		return "", fmt.Errorf("invalid world directory name %q", dirName)
	}
	root := "saves"
	if err := os.MkdirAll(root, 0755); err != nil {
		return "", err
	}
	for suffix := 0; suffix < 1000; suffix++ {
		candidate := name
		if suffix > 0 {
			candidate = fmt.Sprintf("%s_%d", name, suffix)
		}
		path := filepath.Join(root, candidate)
		if err := os.Mkdir(path, 0755); err == nil {
			return path, nil
		} else if !os.IsExist(err) {
			return "", err
		}
	}
	return "", fmt.Errorf("could not allocate a unique directory for world %q", dirName)
}

func (c *Client) StartSingleplayerWorld(worldDirName string, isNew bool, newSeed int64, newLevelName string, newGameMode int) {
	c.StartSingleplayerWorldWithCommands(worldDirName, isNew, newSeed, newLevelName, newGameMode, isNew && c.newWorldAllowCommands)
}

func (c *Client) StartSingleplayerWorldWithCommands(worldDirName string, isNew bool, newSeed int64, newLevelName string, newGameMode int, allowCommands bool) {
	if newGameMode != 1 {
		newGameMode = 0
	}
	worldPath := filepath.Join("saves", worldDirName)
	if isNew {
		var err error
		worldPath, err = createUniqueWorldDirectory(worldDirName)
		if err != nil {
			log.Printf("[Client] Failed to create world directory: %v", err)
			return
		}
	} else if info, err := os.Stat(worldPath); err != nil || !info.IsDir() {
		if err == nil {
			err = fmt.Errorf("path is not a directory")
		}
		log.Printf("[Client] Failed to open world directory %q: %v", worldPath, err)
		return
	}

	sm, err := world.NewSaveManager(worldPath)
	if err != nil {
		log.Printf("[Client] Failed to open save manager: %v\n", err)
		c.saveMgr = nil
		return
	}
	c.saveMgr = sm
	c.isLocal = true
	c.allowCommands = false
	c.currentWorldDir = worldPath
	c.currentWorldName = newLevelName
	if c.currentWorldName == "" {
		c.currentWorldName = worldDirName
	}

	c.engine = sim.NewEngine()
	c.simulationTickFailed.Store(false)
	c.advancements = make(map[string]bool)
	if err := c.loadAdvancements(); err != nil {
		log.Printf("[Client] Failed to load advancement progress: %v", err)
	}
	if sm != nil {
		if err := c.engine.SetStorage(sm); err != nil {
			log.Printf("[Client] Failed to initialize dimension storage: %v", err)
			_ = sm.Close()
			c.saveMgr = nil
			c.engine = nil
			c.clearPendingItems()
			c.player = nil
			c.currentWorldDir = ""
			c.currentWorldName = ""
			return
		}
	}

	var seed int64
	var spawnPos sim.Vec3
	var savedPlayer *world.PlayerSaveData

	if isNew {
		if newSeed == 0 {
			seed = time.Now().UnixNano()
		} else {
			seed = newSeed
		}
		c.genOverworld = gen.NewGenerator(seed, gen.DimensionOverworld)
		c.genNether = gen.NewGenerator(seed, gen.DimensionNether)
		c.genEnd = gen.NewGenerator(seed, gen.DimensionEnd)
		c.currentDim = gen.DimensionOverworld

		spawnPos = findSafeSpawnPoint(c.genOverworld, c.engine)
		c.player = c.engine.AddPlayer(c.username, c.uuid, spawnPos)
		c.engine.SetPlayerClientDriven(c.player.ID, true)
		c.player.GameMode = newGameMode
		c.player.Air = 300
		c.isCreative = (newGameMode == 1)
		c.allowCommands = allowCommands
		if c.isCreative {
			c.isFlying = true
		}

		// Initial level.dat save
		lvlData := &world.LevelData{
			Seed:          seed,
			DayTime:       c.engine.GetWorldTime(),
			SpawnX:        int32(spawnPos.X),
			SpawnY:        int32(spawnPos.Y),
			SpawnZ:        int32(spawnPos.Z),
			LevelName:     c.currentWorldName,
			GameMode:      newGameMode,
			AllowCommands: allowCommands,
			MobGriefing:   c.engine.MobGriefing,
		}
		if sm != nil {
			if err := sm.SaveLevel(lvlData); err != nil {
				log.Printf("[Client] Failed to save initial level data: %v", err)
				if closeErr := c.engine.CloseStorage(); closeErr != nil {
					log.Printf("[Client] Failed to close storage after initial save failure: %v", closeErr)
				}
				c.saveMgr = nil
				c.engine = nil
				c.clearPendingItems()
				c.player = nil
				c.currentWorldDir = ""
				c.currentWorldName = ""
				return
			}
		}

		// Spawn authentic natural herds and flocks around meadow
		spawnMobOnSurface := func(mobType sim.MobType, ox, oz float64) {
			mx := spawnPos.X + ox
			mz := spawnPos.Z + oz
			wx := int32(math.Floor(mx))
			wz := int32(math.Floor(mz))
			cp := world.BlockPos{X: wx, Y: 0, Z: wz}.ToChunkPos()
			chk, loadErr := c.engine.GetChunkInDimensionWithError(int(gen.DimensionOverworld), cp)
			if loadErr != nil {
				log.Printf("[Client] Skipping mob spawn near unreadable chunk %v: %v", cp, loadErr)
				return
			}
			if chk == nil {
				chk = generateChunkSafely(c.genOverworld, cp)
				if chk == nil {
					return
				}
				c.engine.LoadGeneratedChunkInDimension(int(gen.DimensionOverworld), cp, chk)
			}
			surfY := spawnPos.Y
			for y := int32(110); y >= 55; y-- {
				b := chk.GetBlock(wx, y, wz)
				if sim.IsSolidBlock(b) {
					surfY = float64(y + 1)
					break
				}
			}
			c.engine.SpawnMob(mobType, sim.Vec3{X: mx, Y: surfY, Z: mz})
		}

		spawnMobOnSurface(sim.MobCow, -6.5, 5.0)
		spawnMobOnSurface(sim.MobCow, -8.0, 7.0)
		spawnMobOnSurface(sim.MobPig, 6.0, 4.5)
		spawnMobOnSurface(sim.MobPig, 8.0, 6.0)
		spawnMobOnSurface(sim.MobSheep, -12.0, -8.0)
		spawnMobOnSurface(sim.MobSheep, -10.5, -10.0)
		spawnMobOnSurface(sim.MobChicken, 9.0, -7.0)
		spawnMobOnSurface(sim.MobChicken, 11.0, -8.5)
		// Hostile mobs (Zombies, Skeletons, Creepers) spawn naturally in dark caves or night per vanilla rules
	} else {
		lvlData, err := sm.LoadLevel()
		if err == nil && lvlData != nil {
			c.engine.MobGriefing = lvlData.MobGriefing
			c.allowCommands = lvlData.AllowCommands
			if err := c.engine.RestoreFurnaces(lvlData.Furnaces); err != nil {
				log.Printf("[Client] Refusing to load world %q because furnace data is invalid: %v", worldDirName, err)
				_ = c.engine.CloseStorage()
				c.saveMgr = nil
				c.engine = nil
				return
			}
			if err := c.engine.RestoreBrewingStands(lvlData.BrewingStands); err != nil {
				log.Printf("[Client] Refusing to load world %q because brewing stand data is invalid: %v", worldDirName, err)
				_ = c.engine.CloseStorage()
				c.saveMgr = nil
				c.engine = nil
				return
			}
			if lvlData.Time != 0 || lvlData.DayTime != 0 {
				c.engine.SetWorldClock(lvlData.Time, lvlData.DayTime)
			} else {
				// Older saves omitted the clock fields; preserve the established noon default.
				c.engine.SetWorldClock(0, 6000)
			}
			seed = lvlData.Seed
			newGameMode = 0
			if lvlData.GameMode == 1 {
				newGameMode = 1
			}
			if lvlData.LevelName != "" {
				c.currentWorldName = lvlData.LevelName
			}
			savedPlayer = lvlData.Player
			spawnPos = sim.Vec3{X: float64(lvlData.SpawnX), Y: float64(lvlData.SpawnY), Z: float64(lvlData.SpawnZ)}
		} else {
			log.Printf("[Client] Refusing to load world %q because level.dat could not be read: %v", worldDirName, err)
			if closeErr := sm.Close(); closeErr != nil {
				log.Printf("[Client] Failed to close save manager after load failure: %v", closeErr)
			}
			c.saveMgr = nil
			c.engine = nil
			return
		}

		c.genOverworld = gen.NewGenerator(seed, gen.DimensionOverworld)
		c.genNether = gen.NewGenerator(seed, gen.DimensionNether)
		c.genEnd = gen.NewGenerator(seed, gen.DimensionEnd)
		c.currentDim = gen.DimensionOverworld
		if (spawnPos.X == 0 && spawnPos.Y == 0 && spawnPos.Z == 0) || spawnPos.Y < float64(world.MinWorldY) || spawnPos.Y > float64(world.MaxWorldY) || math.Abs(spawnPos.X) > 29_999_984 || math.Abs(spawnPos.Z) > 29_999_984 {
			spawnPos = findSafeSpawnPoint(c.genOverworld, c.engine)
		}

		posToSpawn := spawnPos
		if savedPlayer != nil {
			savedPos := sim.Vec3{X: savedPlayer.X, Y: savedPlayer.Y, Z: savedPlayer.Z}
			if validSavedPlayerPosition(savedPos) && (savedPos.X != 0 || savedPos.Y != 0 || savedPos.Z != 0) {
				posToSpawn = savedPos
			}
		}
		c.player = c.engine.AddPlayer(c.username, c.uuid, posToSpawn)
		c.engine.SetPlayerClientDriven(c.player.ID, true)
		c.player.GameMode = newGameMode
		c.isCreative = (newGameMode == 1)
		if c.isCreative {
			c.isFlying = true
		}

		if savedPlayer != nil {
			c.player.Level = savedPlayer.ExperienceLevel
			c.player.ExpTotal = savedPlayer.ExperiencePoints
			c.player.ExperienceTotal = savedPlayer.ExperienceTotal
			c.player.ExpProgress = float32(c.player.ExpTotal) / float32(c.player.ExpBarCap())
			for _, id := range savedPlayer.Advancements {
				c.advancements[id] = true
			}
			if math.IsNaN(float64(savedPlayer.Health)) || math.IsInf(float64(savedPlayer.Health), 0) {
				c.player.Health = 20
			} else {
				c.player.Health = float32(math.Max(0, math.Min(20, float64(savedPlayer.Health))))
			}
			c.player.Air = max(-20, min(300, savedPlayer.Air))
			c.player.Hunger = max(0, min(20, savedPlayer.Hunger))
			if !math.IsNaN(float64(savedPlayer.Saturation)) && !math.IsInf(float64(savedPlayer.Saturation), 0) {
				c.player.Saturation = float32(math.Max(0, math.Min(float64(c.player.Hunger), float64(savedPlayer.Saturation))))
			}
			if !math.IsNaN(float64(savedPlayer.Absorption)) && !math.IsInf(float64(savedPlayer.Absorption), 0) {
				c.player.Absorption = float32(math.Max(0, math.Min(20, float64(savedPlayer.Absorption))))
			}
			c.player.FreezingTicks = max(0, min(140, savedPlayer.FreezingTicks))
			c.player.FreezingDamageTicks = max(0, min(39, savedPlayer.FreezingDamageTicks))
			for _, effect := range savedPlayer.Effects {
				if c.player.EffectCount >= len(c.player.ActiveEffects) || effect.ID == "" || effect.DurationTicks <= 0 || effect.Amplifier < 0 {
					continue
				}
				c.player.ActiveEffects[c.player.EffectCount] = effect
				c.player.EffectCount++
			}
			if !math.IsNaN(float64(savedPlayer.Yaw)) && !math.IsInf(float64(savedPlayer.Yaw), 0) {
				c.camera.Yaw = float64(savedPlayer.Yaw)
			}
			if !math.IsNaN(float64(savedPlayer.Pitch)) && !math.IsInf(float64(savedPlayer.Pitch), 0) {
				c.camera.Pitch = math.Max(-90, math.Min(90, float64(savedPlayer.Pitch)))
			}
			if err := c.restorePlayerItems(savedPlayer.Inventory); err != nil {
				msg := fmt.Sprintf("CLIENT PLAYER ITEM RESTORE FAILED: %v", err)
				log.Print(msg)
				writeCrashLog(msg)
				if closeErr := c.discardFailedWorldStart(); closeErr != nil {
					log.Printf("[Client] Cleanup after item recovery failed: %v", closeErr)
				}
				return
			}
			c.enderChestInventory = restoreSavedEnderChestItems(savedPlayer.EnderItems)
			restoreSavedArmor(c.player.Inventory, savedPlayer.Armor)
			c.syncPlayerArmorProtection()
		}
	}

	c.publishPlayerSnapshot()
	c.camera.X = c.player.Position.X
	c.camera.Y = c.player.Position.Y + 1.62
	c.camera.Z = c.player.Position.Z

	c.resetMeshCache(true)

	// Prime only the nearby chunks here; the normal simulation loop streams the
	// remaining chunks progressively so world creation does not block the window callback.
	c.EnsureChunksAroundPlayer(c.player.Position.X, c.player.Position.Z, 3)

	c.screenState = ScreenPlaying
}

func (c *Client) beginSingleplayerWorldStart(worldDirName string, isNew bool, newSeed int64, newLevelName string, newGameMode int) {
	c.beginSingleplayerWorldStartWithCommands(worldDirName, isNew, newSeed, newLevelName, newGameMode, isNew && c.newWorldAllowCommands)
}

func (c *Client) beginSingleplayerWorldStartWithCommands(worldDirName string, isNew bool, newSeed int64, newLevelName string, newGameMode int, allowCommands bool) {
	if c.quitSaving.Load() || !c.worldStarting.CompareAndSwap(false, true) {
		return
	}
	c.worldStartFailed.Store(false)
	c.worldStartCapturePending.Store(false)
	done := make(chan struct{})
	c.worldStartDone = done
	go func() {
		defer close(done)
		defer func() {
			if recovered := recover(); recovered != nil {
				msg := fmt.Sprintf("CLIENT WORLD START PANIC: %v\n\nStack:\n%s", recovered, debug.Stack())
				log.Print(msg)
				writeCrashLog(msg)
				c.worldStartFailed.Store(true)
				func() {
					defer func() {
						if cleanupPanic := recover(); cleanupPanic != nil {
							log.Printf("[Client] Cleanup after world-start panic also failed: %v", cleanupPanic)
						}
					}()
					if err := c.discardFailedWorldStart(); err != nil {
						log.Printf("[Client] Cleanup after world-start panic had close errors: %v", err)
					}
				}()
			}
			c.worldStarting.Store(false)
		}()
		c.StartSingleplayerWorldWithCommands(worldDirName, isNew, newSeed, newLevelName, newGameMode, allowCommands)
		if c.screenState == ScreenPlaying {
			c.worldStartCapturePending.Store(true)
		} else {
			c.worldStartFailed.Store(true)
		}
	}()
}

// discardFailedWorldStart closes a partially initialized world without
// writing its in-memory state. A panic during load/generation can leave player,
// chunk, or metadata state incomplete; saving here could replace a valid save
// with that partial state.
func (c *Client) discardFailedWorldStart() error {
	var closeErrors []error
	if c.engine != nil {
		c.resetMeshCache(true)
		if err := c.waitForChunkStreamBeforeStorageClose(); err != nil {
			return fmt.Errorf("preserve partially started world while chunk tasks remain active: %w", err)
		}
		c.engine.Stop()
		if err := c.engine.CloseStorage(); err != nil {
			closeErrors = append(closeErrors, fmt.Errorf("close failed-start world storage: %w", err))
		}
		c.engine = nil
	} else if c.saveMgr != nil {
		if err := c.saveMgr.Close(); err != nil {
			closeErrors = append(closeErrors, fmt.Errorf("close failed-start save manager: %w", err))
		}
	}
	c.saveMgr = nil
	c.clearPendingItems()
	c.player = nil
	c.currentWorldDir = ""
	c.currentWorldName = ""
	c.resetMeshCache(true)
	c.showPauseMenu = false
	c.showInventoryGUI = false
	c.isCraftingTableOpen = false
	c.isLoomOpen = false
	c.isGrindstoneOpen = false
	c.isCartographyOpen = false
	c.isFurnaceOpen = false
	c.isBrewingStandOpen = false
	c.isHopperOpen = false
	c.isCrafterOpen = false
	c.closeChest()
	c.screenState = ScreenTitle
	if len(closeErrors) > 0 {
		return errors.Join(closeErrors...)
	}
	return nil
}

func (c *Client) shutdownWorldAfterWindow() error {
	// The login worker publishes the socket, engine and player before sending
	// its result. Join it before deciding which world needs cleanup.
	if c.connecting && c.connectResult != nil {
		<-c.connectResult
		c.connecting = false
	}
	if c.simulationTickFailed.Load() {
		return c.discardFailedWorldToTitle()
	}
	if c.worldStartFailed.Load() {
		return c.discardFailedWorldStart()
	}
	return c.SaveAndQuitToTitle()
}

// RespawnLocalPlayer resurrects the local player at a safe spawn location, resets vital stats, and reloads surrounding chunks.
func (c *Client) RespawnLocalPlayer() {
	if c.player == nil || c.engine == nil {
		return
	}
	spawnPos := savedWorldSpawn(c.player)
	c.engine.RespawnPlayer(c.player.ID, spawnPos)
	c.player.Health = 20.0
	c.player.Hunger = 20
	c.player.Saturation = 5.0
	c.player.Exhaustion = 0
	c.player.IsAlive = true
	c.player.Position = spawnPos
	c.player.Velocity = sim.Vec3{}
	c.player.FallDistance = 0
	c.player.OnGround = true

	c.camera.X = spawnPos.X
	c.camera.Y = spawnPos.Y + 1.62
	c.camera.Z = spawnPos.Z
	c.hurtFlashTimer = 0

	c.resetMeshCache(false)

	c.EnsureChunksAroundPlayer(spawnPos.X, spawnPos.Z, 3)
}

func (c *Client) SaveAndQuitToTitle() error {
	var closeErrors []error
	c.closeChest()
	// Do not close region files while a periodic save still uses them.
	c.autosaveWG.Wait()
	c.closeNetworkSession()
	if c.engine != nil {
		// Invalidate and drain in-flight chunk reads/generation/saves before the
		// final world flush, or a late worker could install data after SaveAll.
		c.resetMeshCache(true)
		if err := c.waitForChunkStreamBeforeStorageClose(); err != nil {
			return c.retainWorldAfterSaveFailure(err)
		}
		if err := c.waitForMeshJobsBeforeStorageClose(); err != nil {
			return c.retainWorldAfterSaveFailure(err)
		}
		c.engine.Stop()
		if err := c.engine.SaveAll(); err != nil {
			return c.retainWorldAfterSaveFailure(fmt.Errorf("save chunks: %w", err))
		}

		if c.saveMgr != nil && c.player != nil {
			savedInv := c.inventoryForSave()
			savedArmor := savedArmorStacks(c.player.Inventory)
			savedInv, savedArmor, err := world.ClonePlayerItemStacks(savedInv, savedArmor)
			if err != nil {
				return c.retainWorldAfterSaveFailure(fmt.Errorf("snapshot player items: %w", err))
			}
			savedEnderItems, _, err := world.ClonePlayerItemStacks(savedEnderChestItems(&c.enderChestInventory), nil)
			if err != nil {
				return c.retainWorldAfterSaveFailure(fmt.Errorf("snapshot ender chest items: %w", err))
			}
			gm := 0
			if c.isCreative {
				gm = 1
			}
			seed := int64(1)
			if c.genOverworld != nil {
				seed = c.genOverworld.Seed
			}
			saveHealth := c.player.Health
			saveX, saveY, saveZ := c.player.Position.X, c.player.Position.Y, c.player.Position.Z
			if saveHealth <= 0 {
				saveHealth = 20.0
				sp := savedWorldSpawn(c.player)
				saveX, saveY, saveZ = sp.X, sp.Y, sp.Z
			}
			spawnPos := savedWorldSpawn(c.player)
			ticks, dayTime := c.engine.GetWorldClock()
			lvl := &world.LevelData{
				Seed:          seed,
				Time:          ticks,
				DayTime:       dayTime,
				SpawnX:        int32(spawnPos.X),
				SpawnY:        int32(spawnPos.Y),
				SpawnZ:        int32(spawnPos.Z),
				LevelName:     c.currentWorldName,
				GameMode:      gm,
				AllowCommands: c.allowCommands,
				Furnaces:      c.engine.SavedFurnaces(), BrewingStands: c.engine.SavedBrewingStands(),
				Player: &world.PlayerSaveData{
					X:                   saveX,
					Y:                   saveY,
					Z:                   saveZ,
					Yaw:                 float32(c.camera.Yaw),
					Pitch:               float32(c.camera.Pitch),
					Health:              saveHealth,
					Air:                 c.player.Air,
					Hunger:              c.player.Hunger,
					Saturation:          c.player.Saturation,
					Absorption:          c.player.Absorption,
					FreezingTicks:       c.player.FreezingTicks,
					FreezingDamageTicks: c.player.FreezingDamageTicks,
					ExperienceLevel:     c.player.Level,
					ExperiencePoints:    c.player.ExpTotal,
					ExperienceTotal:     c.player.ExperienceTotal,
					Effects:             append([]world.PlayerStatusEffect(nil), c.player.ActiveEffects[:c.player.EffectCount]...),
					GameMode:            gm,
					Inventory:           savedInv,
					EnderItems:          savedEnderItems,
					Armor:               savedArmor,
					Advancements:        c.advancementIDs(),
				},
			}
			if err := c.saveMgr.SaveLevel(lvl); err != nil {
				return c.retainWorldAfterSaveFailure(fmt.Errorf("save level data: %w", err))
			}
			c.saveMgr = nil
		}
		if err := c.engine.CloseStorage(); err != nil {
			log.Printf("[Client] Failed to close world save files: %v", err)
			closeErrors = append(closeErrors, fmt.Errorf("close world storage: %w", err))
		}

		c.engine = nil
		c.clearPendingItems()
		c.player = nil
	} else if c.saveMgr != nil {
		if err := c.saveMgr.Close(); err != nil {
			log.Printf("[Client] Failed to close partially initialized save manager: %v", err)
			closeErrors = append(closeErrors, fmt.Errorf("close partial save manager: %w", err))
		}
		c.saveMgr = nil
	}

	c.resetMeshCache(true)

	c.showPauseMenu = false
	c.showInventoryGUI = false
	c.isCraftingTableOpen = false
	c.isLoomOpen = false
	c.isGrindstoneOpen = false
	c.isCartographyOpen = false
	c.isFurnaceOpen = false
	c.isBrewingStandOpen = false
	c.isHopperOpen = false
	c.isCrafterOpen = false
	c.closeChest()
	c.screenState = ScreenTitle
	if len(closeErrors) > 0 {
		closeErr := errors.Join(closeErrors...)
		msg := fmt.Sprintf("WORLD SAVE CLOSE FAILED: %v", closeErr)
		log.Print(msg)
		writeCrashLog(msg)
		c.quitSaveFailed.Store(true)
		return closeErr
	}
	c.quitSaveFailed.Store(false)
	c.autosaveFailed.Store(false)
	return nil
}

// retainWorldAfterSaveFailure leaves the world and its storage handles alive so
// the player can fix a disk error and retry instead of silently discarding
// dirty chunks or unsaved player metadata.
func (c *Client) retainWorldAfterSaveFailure(err error) error {
	if err == nil {
		return nil
	}
	msg := fmt.Sprintf("WORLD SAVE FAILED; world retained for retry: %v", err)
	log.Print(msg)
	writeCrashLog(msg)
	c.quitSaveFailed.Store(true)
	return err
}

// beginSaveAndQuitToTitle keeps the native message loop responsive while the
// current world is flushed to disk. The main loop stops touching world state
// until quitSaving is cleared after SaveAndQuitToTitle finishes.
func (c *Client) beginSaveAndQuitToTitle(wnd *render.Window) {
	if !c.quitSaving.CompareAndSwap(false, true) {
		return
	}
	c.quitSaveFailed.Store(false)
	if c.engine != nil {
		c.engine.SetPaused(true)
	}
	if wnd != nil {
		wnd.SetMouseCaptured(false)
	}
	done := make(chan struct{})
	c.quitSaveDone = done
	go func() {
		c.runSaveAndQuitTask(done, c.SaveAndQuitToTitle)
	}()
}

func (c *Client) beginDiscardFailedWorldToTitle(wnd *render.Window) {
	if !c.simulationTickFailed.Load() || !c.quitSaving.CompareAndSwap(false, true) {
		return
	}
	c.quitSaveFailed.Store(false)
	if c.engine != nil {
		c.engine.SetPaused(true)
	}
	if wnd != nil {
		wnd.SetMouseCaptured(false)
	}
	done := make(chan struct{})
	c.quitSaveDone = done
	go c.runDiscardFailedWorldTask(done)
}

func (c *Client) runDiscardFailedWorldTask(done chan struct{}) {
	defer close(done)
	defer c.quitSaving.Store(false)
	defer func() {
		if recovered := recover(); recovered != nil {
			msg := fmt.Sprintf("CLIENT FAILED-WORLD DISCARD PANIC: %v\n\nStack:\n%s", recovered, debug.Stack())
			log.Print(msg)
			writeCrashLog(msg)
			c.quitSaveFailed.Store(true)
		}
	}()
	if err := c.discardFailedWorldToTitle(); err != nil {
		msg := fmt.Sprintf("FAILED-WORLD DISCARD FAILED: %v", err)
		log.Print(msg)
		writeCrashLog(msg)
		c.quitSaveFailed.Store(true)
	}
}

// discardFailedWorldToTitle closes the failed in-memory world without writing
// it, preserving the last complete autosave for the next launch.
func (c *Client) discardFailedWorldToTitle() error {
	if !c.simulationTickFailed.Load() {
		return errors.New("refusing to discard a world without a simulation tick failure")
	}
	c.autosaveWG.Wait()
	c.closeNetworkSession()
	var closeErrors []error
	if c.engine != nil {
		c.resetMeshCache(true)
		if err := c.waitForChunkStreamBeforeStorageClose(); err != nil {
			return fmt.Errorf("preserve failed world while chunk tasks remain active: %w", err)
		}
		c.engine.Stop()
		if err := c.engine.CloseStorage(); err != nil {
			closeErrors = append(closeErrors, fmt.Errorf("close discarded world storage: %w", err))
		}
		c.engine = nil
		c.clearPendingItems()
		c.player = nil
	} else if c.saveMgr != nil {
		if err := c.saveMgr.Close(); err != nil {
			closeErrors = append(closeErrors, fmt.Errorf("close discarded partial world storage: %w", err))
		}
	}
	c.saveMgr = nil
	c.resetMeshCache(true)
	c.showPauseMenu = false
	c.showInventoryGUI = false
	c.isCraftingTableOpen = false
	c.isLoomOpen = false
	c.isGrindstoneOpen = false
	c.isCartographyOpen = false
	c.isFurnaceOpen = false
	c.isBrewingStandOpen = false
	c.isHopperOpen = false
	c.isCrafterOpen = false
	c.closeChest()
	c.screenState = ScreenTitle
	c.simulationTickFailed.Store(false)
	c.autosaveFailed.Store(false)
	if len(closeErrors) > 0 {
		return errors.Join(closeErrors...)
	}
	return nil
}

func (c *Client) runSaveAndQuitTask(done chan struct{}, save func() error) {
	defer close(done)
	defer c.quitSaving.Store(false)
	defer func() {
		if recovered := recover(); recovered != nil {
			msg := fmt.Sprintf("CLIENT SAVE-AND-QUIT PANIC: %v\n\nStack:\n%s", recovered, debug.Stack())
			log.Print(msg)
			writeCrashLog(msg)
			c.quitSaveFailed.Store(true)
		}
	}()
	if err := save(); err != nil {
		log.Printf("[Client] World save finished with errors: %v", err)
	}
}

// snapshotLevelData copies main-thread-owned player state before a background
// autosave starts. Chunk data is snapshotted separately by Engine.SaveAll.
func (c *Client) snapshotLevelData() (*world.LevelData, error) {
	if c.engine == nil || c.player == nil || c.camera == nil {
		return nil, nil
	}
	gm := 0
	if c.isCreative {
		gm = 1
	}
	seed := int64(1)
	if c.genOverworld != nil {
		seed = c.genOverworld.Seed
	}
	inventory := c.inventoryForSave()
	armor := savedArmorStacks(c.player.Inventory)
	inventory, armor, err := world.ClonePlayerItemStacks(inventory, armor)
	if err != nil {
		return nil, err
	}
	enderItems, _, err := world.ClonePlayerItemStacks(savedEnderChestItems(&c.enderChestInventory), nil)
	if err != nil {
		return nil, err
	}
	ticks, dayTime := c.engine.GetWorldClock()
	position := c.player.Position
	spawnPos := savedWorldSpawn(c.player)
	return &world.LevelData{
		Seed: seed, Time: ticks, DayTime: dayTime,
		SpawnX: int32(spawnPos.X), SpawnY: int32(spawnPos.Y), SpawnZ: int32(spawnPos.Z),
		LevelName: c.currentWorldName, GameMode: gm, AllowCommands: c.allowCommands, MobGriefing: c.engine.MobGriefing, Furnaces: c.engine.SavedFurnaces(), BrewingStands: c.engine.SavedBrewingStands(),
		Player: &world.PlayerSaveData{
			X: position.X, Y: position.Y, Z: position.Z,
			Yaw: float32(c.camera.Yaw), Pitch: float32(c.camera.Pitch),
			Health: c.player.Health, Hunger: c.player.Hunger, GameMode: gm,
			Air:        c.player.Air,
			Saturation: c.player.Saturation, Absorption: c.player.Absorption,
			FreezingTicks:       c.player.FreezingTicks,
			FreezingDamageTicks: c.player.FreezingDamageTicks,
			ExperienceLevel:     c.player.Level, ExperiencePoints: c.player.ExpTotal, ExperienceTotal: c.player.ExperienceTotal,
			Effects:   append([]world.PlayerStatusEffect(nil), c.player.ActiveEffects[:c.player.EffectCount]...),
			Inventory: inventory, Advancements: c.advancementIDs(),
			EnderItems: enderItems,
			Armor:      armor,
		},
	}, nil
}

func savedInventoryStacks(inv *inventory.PlayerInventory) []world.SavedItemStack {
	if inv == nil {
		return nil
	}
	saved := make([]world.SavedItemStack, 0, len(inv.Slots)+1)
	for slot, stack := range inv.Slots {
		if stack.IsEmpty() {
			continue
		}
		saved = append(saved, world.SavedItemStack{Slot: slot, ItemID: stack.ItemID, Count: stack.Count, Damage: stack.Damage, Components: stack.Components, BundleContents: stack.BundleContents, BundleContentCount: stack.BundleContentCount})
	}
	if stack := inv.Offhand; !stack.IsEmpty() {
		saved = append(saved, world.SavedItemStack{Slot: world.PlayerOffhandInventorySlot, ItemID: stack.ItemID, Count: stack.Count, Damage: stack.Damage, Components: stack.Components, BundleContents: stack.BundleContents, BundleContentCount: stack.BundleContentCount})
	}
	return saved
}

func savedEnderChestItems(chest *inventory.ChestBlockEntity) []world.SavedItemStack {
	if chest == nil {
		return nil
	}
	saved := make([]world.SavedItemStack, 0, len(chest.Slots))
	for slot, stack := range chest.Slots {
		if stack.IsEmpty() {
			continue
		}
		saved = append(saved, world.SavedItemStack{Slot: slot, ItemID: stack.ItemID, Count: stack.Count, Damage: stack.Damage, Components: stack.Components, BundleContents: stack.BundleContents, BundleContentCount: stack.BundleContentCount})
	}
	return saved
}

func restoreSavedEnderChestItems(saved []world.SavedItemStack) inventory.ChestBlockEntity {
	chest := inventory.ChestBlockEntity{LastInteractedSlot: -1}
	for _, stack := range saved {
		if stack.Slot < 0 || stack.Slot >= len(chest.Slots) || stack.Count <= 0 || stack.ItemID <= inventory.ItemAir {
			continue
		}
		chest.Slots[stack.Slot] = inventory.ItemStack{ItemID: stack.ItemID, Count: stack.Count, Damage: stack.Damage, Components: stack.Components, BundleContents: stack.BundleContents, BundleContentCount: stack.BundleContentCount}
	}
	return chest
}

func (c *Client) recordAutosaveResult(saveErrors []error) {
	if len(saveErrors) == 0 {
		c.autosaveFailed.Store(false)
		return
	}
	saveErr := errors.Join(saveErrors...)
	msg := fmt.Sprintf("PERIODIC AUTOSAVE FAILED: %v", saveErr)
	log.Print(msg)
	writeCrashLog(msg)
	c.autosaveFailed.Store(true)
}

// persistAutosave writes level metadata only after every dirty chunk has been
// committed. A partial chunk flush must not advance the saved player/time state.
func persistAutosave(saveChunks func() error, simulationFailed func() bool, commitLevel func(func() error) error, saveLevel func() error) []error {
	if err := saveChunks(); err != nil {
		return []error{fmt.Errorf("save chunks: %w", err)}
	}
	if simulationFailed() {
		return []error{sim.ErrSimulationTickPanicked}
	}
	if err := commitLevel(saveLevel); err != nil {
		if errors.Is(err, sim.ErrSimulationTickPanicked) {
			return []error{sim.ErrSimulationTickPanicked}
		}
		return []error{fmt.Errorf("save level data: %w", err)}
	}
	return nil
}

func (c *Client) recordAutosavePanic(panicValue any) {
	msg := fmt.Sprintf("PERIODIC AUTOSAVE PANIC: %v\n\nStack:\n%s", panicValue, debug.Stack())
	log.Print(msg)
	writeCrashLog(msg)
	c.autosaveFailed.Store(true)
}

func NewClient(serverAddr, username string, isSingleplayer bool, width, height int) *Client {
	var u [16]byte
	rand.Read(u[:])

	cli := &Client{
		serverAddr:            serverAddr,
		username:              username,
		uuid:                  u,
		state:                 protocol.StateHandshake,
		framebuf:              render.NewFramebuffer(width, height),
		camera:                render.NewCamera(8.0, 66.62, 8.0),
		craftingMgr:           inventory.NewCraftingManager(),
		isLocal:               isSingleplayer,
		meshCache:             make(map[[3]int32]*render.Mesh),
		meshCacheRevisions:    make(map[[3]int32]uint64),
		bellSwingStarted:      make(map[world.BlockPos]time.Time),
		meshRevisions:         make(map[[3]int32]uint64),
		meshJobsPending:       make(map[[3]int32]sectionMeshJob),
		meshJobsRunning:       make(map[[3]int32]sectionMeshJob),
		meshJobsWake:          make(chan struct{}, 1),
		streamJobsPending:     make(map[chunkStreamKey]chunkStreamJob),
		streamJobsRunning:     make(map[chunkStreamKey]chunkStreamJob),
		streamJobsWake:        make(chan struct{}, 1),
		streamJobsIdle:        make(chan struct{}, 1),
		loadedChunks:          make(map[world.ChunkPos]bool),
		remotePlayers:         make(map[string]*RemotePlayer),
		lastChunkX:            -999,
		lastChunkZ:            -999,
		currentEyeHeight:      1.62,
		targetFov:             70.0,
		equipProgress:         1.0,
		lastSelectedSlot:      1,
		creativeTab:           inventory.CreativeAll,
		creativeHotbars:       loadCreativeHotbarPresets(),
		guiScaleChoice:        loadClientGUIScaleChoice(),
		operatorItemsTab:      loadClientOperatorItemsTab(),
		multiplayerServers:    loadClientServers(),
		selectedServerIdx:     -1,
		screenState:           ScreenTitle,
		newWorldName:          "新世界",
		newWorldMode:          0,
		newWorldAllowCommands: false,
	}
	render.SetGUIScaleOverride(cli.guiScaleChoice)

	if isSingleplayer && serverAddr == "" {
		cli.scanSavedWorlds()
	} else if serverAddr != "" {
		cli.screenState = ScreenPlaying
	}

	return cli
}

func clientOptionsPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "minecraft-go", "options.json"), nil
}

func loadClientGUIScaleChoice() int {
	options := loadClientOptions()
	return options.GUIScale
}

func loadClientOperatorItemsTab() bool {
	return loadClientOptions().OperatorItemsTab
}

type clientOptions struct {
	GUIScale         int  `json:"guiScale"`
	OperatorItemsTab bool `json:"operatorItemsTab"`
}

func loadClientOptions() clientOptions {
	options := clientOptions{}
	path, err := clientOptionsPath()
	if err != nil {
		return options
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return options
	}
	if json.Unmarshal(data, &options) != nil {
		return clientOptions{}
	}
	if options.GUIScale < 0 || options.GUIScale > 8 {
		options.GUIScale = 0
	}
	return options
}

func saveClientGUIScaleChoice(choice int) error {
	return saveClientOptions(clientOptions{GUIScale: choice, OperatorItemsTab: loadClientOperatorItemsTab()})
}

func saveClientOperatorItemsTab(enabled bool) error {
	options := loadClientOptions()
	options.OperatorItemsTab = enabled
	return saveClientOptions(options)
}

func saveClientOptions(options clientOptions) error {
	if options.GUIScale < 0 || options.GUIScale > 8 {
		return fmt.Errorf("GUI scale %d is outside 0..8", options.GUIScale)
	}
	path, err := clientOptionsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(options, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

func clientServersPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "minecraft-go", "servers.json"), nil
}

func loadClientServers() []render.ServerListEntry {
	path, err := clientServersPath()
	if err != nil {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) > 1<<20 {
		return nil
	}
	var servers []render.ServerListEntry
	if json.Unmarshal(data, &servers) != nil || len(servers) > 256 {
		return nil
	}
	valid := servers[:0]
	for _, server := range servers {
		server.Name = strings.TrimSpace(server.Name)
		server.Address = strings.TrimSpace(server.Address)
		if server.Name != "" && server.Address != "" && len(server.Name) <= 128 && len(server.Address) <= 255 {
			valid = append(valid, server)
		}
	}
	return valid
}

func saveClientServers(servers []render.ServerListEntry) error {
	path, err := clientServersPath()
	if err != nil {
		return err
	}
	if len(servers) > 256 {
		return fmt.Errorf("too many saved servers")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(servers, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

func (c *Client) openServerEntry(title, name, address string) {
	c.serverEntryTitle = title
	c.serverEntryName = name
	c.serverEntryAddress = address
	c.serverEntryStatus = ""
	c.serverEntryActiveField = 1
	if title != "直接连接" {
		c.serverEntryActiveField = 0
	}
	c.screenState = ScreenServerEntry
}

func (c *Client) beginServerConnect(address string) {
	address = strings.TrimSpace(address)
	if address == "" || c.connecting {
		return
	}
	c.serverAddr = address
	c.serverScreenStatus = "正在连接 " + address + "…"
	c.connecting = true
	c.connectResult = make(chan error, 1)
	result := c.connectResult
	go func() {
		var connectErr error
		panicErr := runClientTaskWithPanicLog("server connect", func() {
			connectErr = c.Connect()
		})
		if panicErr != nil {
			connectErr = panicErr
		}
		result <- connectErr
	}()
}

func (c *Client) saveServerEntry() {
	name, address := strings.TrimSpace(c.serverEntryName), strings.TrimSpace(c.serverEntryAddress)
	if name == "" || address == "" || len([]rune(name)) > 64 || len(address) > 255 {
		c.serverEntryStatus = "请填写有效的服务器名称和地址"
		return
	}
	entry := render.ServerListEntry{Name: name, Address: address}
	if c.serverEntryTitle == "编辑服务器信息" && c.selectedServerIdx >= 0 && c.selectedServerIdx < len(c.multiplayerServers) {
		c.multiplayerServers[c.selectedServerIdx] = entry
	} else {
		c.multiplayerServers = append(c.multiplayerServers, entry)
		c.selectedServerIdx = len(c.multiplayerServers) - 1
	}
	if err := saveClientServers(c.multiplayerServers); err != nil {
		c.serverEntryStatus = "保存失败：" + err.Error()
		return
	}
	c.serverEntryStatus = ""
	c.screenState = ScreenMultiplayer
}

func pointInRect(x, y int, r [4]int) bool {
	return r[2] > 0 && r[3] > 0 && x >= r[0] && x < r[0]+r[2] && y >= r[1] && y < r[1]+r[3]
}

func creativeHotbarPresetPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "minecraft-go", "hotbar-presets.json"), nil
}

func loadCreativeHotbarPresets() inventory.CreativeHotbarPresets {
	var presets inventory.CreativeHotbarPresets
	path, err := creativeHotbarPresetPath()
	if err != nil {
		return presets
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return presets
	}
	if err := json.Unmarshal(data, &presets); err != nil {
		log.Printf("[Creative] Ignoring invalid hotbar presets at %q: %v", path, err)
		return inventory.CreativeHotbarPresets{}
	}
	return presets
}

func saveCreativeHotbarPresets(presets inventory.CreativeHotbarPresets) error {
	path, err := creativeHotbarPresetPath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(presets, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "hotbar-presets-*.json")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return world.ReplaceFile(tmpName, path)
}

func (c *Client) getGenerator() *gen.Generator {
	switch c.currentDim {
	case gen.DimensionNether:
		return c.genNether
	case gen.DimensionEnd:
		return c.genEnd
	default:
		return c.genOverworld
	}
}

// SwitchDimension transitions client world and chunks to target dimension.
func (c *Client) SwitchDimension(dim gen.Dimension) {
	if c.engine == nil || c.player == nil || c.currentDim == dim {
		return
	}
	oldDimension := int(c.currentDim)
	engine := c.engine
	oldChunks := c.switchDimensionAndTakeChunks(engine, int(dim))
	c.meshMu.RLock()
	streamGeneration := c.meshGeneration
	c.meshMu.RUnlock()
	unloadJobs := make([]chunkStreamJob, 0, len(oldChunks))
	for _, cp := range oldChunks {
		unloadJobs = append(unloadJobs, chunkStreamJob{pos: cp, generation: streamGeneration, dimension: oldDimension, engine: engine, unload: true})
	}
	c.enqueueChunkStreamJobs(unloadJobs)

	var newPos sim.Vec3
	switch dim {
	case gen.DimensionNether:
		c.UnlockAdvancement("minecraft:story/enter_the_nether", "我们需要再深入些")
		c.UnlockAdvancement("minecraft:nether/root", "进入下界")
		newPos = sim.Vec3{X: 0.5, Y: 66.0, Z: 0.5}
		c.AddChatMessage("[Dimension] Entered the Nether. Beware the lava seas!")
	case gen.DimensionEnd:
		c.UnlockAdvancement("minecraft:story/enter_the_end", "进入末地")
		c.UnlockAdvancement("minecraft:end/root", "末地？")
		newPos = sim.Vec3{X: 0.5, Y: 62.0, Z: 0.5}
		c.AddChatMessage("[Dimension] Entered The End. Slay the Ender Dragon to open the exit portal!")
	default:
		newPos = c.player.SpawnPos
		if newPos.X == 0 && newPos.Y == 0 && newPos.Z == 0 {
			newPos = sim.Vec3{X: 8.5, Y: 66.0, Z: 8.5}
		}
		c.AddChatMessage("[Dimension] Returned to the Overworld.")
	}

	c.player.Position = newPos
	c.player.Velocity = sim.Vec3{}
	c.publishPlayerSnapshot()
	c.camera.X = newPos.X
	c.camera.Y = newPos.Y + 1.62
	c.camera.Z = newPos.Z

	// Let the regular loop progressively stream the rest of the destination dimension.
	c.EnsureChunksAroundPlayer(newPos.X, newPos.Z, 3)
}

func (c *Client) switchDimensionAndTakeChunks(engine *sim.Engine, dimension int) []world.ChunkPos {
	c.meshMu.Lock()
	defer c.meshMu.Unlock()
	chunks := make([]world.ChunkPos, 0, len(c.loadedChunks))
	for pos := range c.loadedChunks {
		chunks = append(chunks, pos)
	}
	engine.SwitchDimension(dimension)
	c.currentDim = gen.Dimension(dimension)
	c.meshGeneration++
	c.meshCache = make(map[[3]int32]*render.Mesh)
	c.meshCacheRevisions = make(map[[3]int32]uint64)
	c.meshRevisions = make(map[[3]int32]uint64)
	c.loadedChunks = make(map[world.ChunkPos]bool)
	return chunks
}

func (c *Client) chunkStreamPending(pos world.ChunkPos, dimension int, generation uint64) bool {
	c.streamJobsMu.Lock()
	defer c.streamJobsMu.Unlock()
	now := time.Now()
	c.pruneChunkStreamFailuresLocked(now, generation)
	key := chunkStreamKey{dimension: dimension, pos: pos}
	failureKey := chunkStreamFailureKey{dimension: dimension, pos: pos}
	if failure, exists := c.streamJobsFailed[failureKey]; exists {
		if failure.generation == generation && now.Before(failure.retryAfter) {
			return true
		}
		delete(c.streamJobsFailed, failureKey)
	}
	if job, exists := c.streamJobsPending[key]; exists && job.generation == generation {
		return true
	}
	job, exists := c.streamJobsRunning[key]
	return exists && job.generation == generation
}

// pruneChunkStreamFailuresLocked bounds failure state and drops entries that
// can no longer suppress work in the active streaming generation.
func (c *Client) pruneChunkStreamFailuresLocked(now time.Time, generation uint64) {
	if c.streamJobsFailed == nil {
		return
	}
	if c.streamJobsPrunedAt.IsZero() || now.Sub(c.streamJobsPrunedAt) >= 10*time.Second {
		for key, failure := range c.streamJobsFailed {
			if failure.generation != generation || !now.Before(failure.retryAfter) {
				delete(c.streamJobsFailed, key)
			}
		}
		c.streamJobsPrunedAt = now
	}
}

func (c *Client) enqueueChunkStreamJobs(jobs []chunkStreamJob) {
	if len(jobs) == 0 {
		return
	}
	c.streamWorkerOnce.Do(func() {
		if c.streamJobsPending == nil {
			c.streamJobsPending = make(map[chunkStreamKey]chunkStreamJob)
		}
		if c.streamJobsRunning == nil {
			c.streamJobsRunning = make(map[chunkStreamKey]chunkStreamJob)
		}
		if c.streamJobsWake == nil {
			c.streamJobsWake = make(chan struct{}, 1)
		}
		if c.streamJobsIdle == nil {
			c.streamJobsIdle = make(chan struct{}, 1)
		}
		go c.runChunkStreamWorker(c.chunkStreamLoop)
	})
	c.meshMu.RLock()
	currentGeneration := c.meshGeneration
	c.meshMu.RUnlock()
	c.streamJobsMu.Lock()
	if c.streamWorkerStopped {
		c.streamJobsMu.Unlock()
		return
	}
	now := time.Now()
	c.pruneChunkStreamFailuresLocked(now, currentGeneration)
	loadCount := 0
	for key, pending := range c.streamJobsPending {
		if pending.generation != currentGeneration || pending.engine == nil {
			delete(c.streamJobsPending, key)
			continue
		}
		if !pending.unload {
			loadCount++
		}
	}
	for _, job := range jobs {
		// The generation changes on world/dimension invalidation. Stale work must
		// not evict a newer request for the same column or block it in the queue.
		if job.generation != currentGeneration || job.engine == nil {
			continue
		}
		key := chunkStreamKey{dimension: job.dimension, pos: job.pos}
		failureKey := chunkStreamFailureKey{dimension: job.dimension, pos: job.pos, unload: job.unload}
		if failure, exists := c.streamJobsFailed[failureKey]; exists {
			if failure.generation == job.generation && now.Before(failure.retryAfter) {
				continue
			}
		}
		if pending, ok := c.streamJobsPending[key]; ok {
			if pending.generation > job.generation {
				continue
			}
			if pending.generation == job.generation && pending.unload == job.unload {
				// Refresh priority for a repeated load request, while avoiding a
				// second queued copy of the same operation.
				if !job.unload && job.priority < pending.priority {
					c.streamJobsPending[key] = job
				}
				continue
			}
			if pending.unload && !job.unload && loadCount >= 24 {
				// Preserve the unload if the replacement load would exceed the
				// queue bound.
				continue
			}
			if !pending.unload {
				loadCount--
			}
			delete(c.streamJobsPending, key)
		}
		if running, ok := c.streamJobsRunning[key]; ok && running.generation == job.generation && running.unload == job.unload {
			// Do not repeatedly queue an operation already represented by the
			// active batch. Reverse operations remain queueable and run afterward.
			continue
		}
		if !job.unload {
			if loadCount >= 24 {
				continue
			}
			loadCount++
		}
		c.streamJobsPending[key] = job
	}
	c.streamJobsMu.Unlock()
	select {
	case c.streamJobsWake <- struct{}{}:
	default:
	}
}

func (c *Client) chunkStreamLoop() {
	for range c.streamJobsWake {
		for {
			batch := func() []chunkStreamJob {
				c.streamJobsMu.Lock()
				defer c.streamJobsMu.Unlock()
				batch := make([]chunkStreamJob, 0, len(c.streamJobsPending))
				for key, job := range c.streamJobsPending {
					batch = append(batch, job)
					c.streamJobsRunning[key] = job
					delete(c.streamJobsPending, key)
				}
				c.streamJobsActive += len(batch)
				return batch
			}()
			if len(batch) == 0 {
				break
			}
			sort.Slice(batch, func(i, j int) bool {
				if batch[i].unload != batch[j].unload {
					return !batch[i].unload
				}
				if batch[i].priority != batch[j].priority {
					return batch[i].priority < batch[j].priority
				}
				if batch[i].pos.X != batch[j].pos.X {
					return batch[i].pos.X < batch[j].pos.X
				}
				return batch[i].pos.Z < batch[j].pos.Z
			})
			for _, job := range batch {
				c.processChunkStreamJob(job)
				c.streamJobsMu.Lock()
				func() {
					defer c.streamJobsMu.Unlock()
					c.streamJobsActive--
					key := chunkStreamKey{dimension: job.dimension, pos: job.pos}
					if running, exists := c.streamJobsRunning[key]; exists && running.generation == job.generation && running.unload == job.unload {
						delete(c.streamJobsRunning, key)
					}
					if c.streamJobsActive == 0 && len(c.streamJobsPending) == 0 {
						select {
						case c.streamJobsIdle <- struct{}{}:
						default:
						}
					}
				}()
			}
		}
	}
}

// runChunkStreamWorker is the final panic boundary around the worker goroutine.
// Queue-level panics recover a bounded number of times and restore current
// generation work so transient dispatch failures do not strand nearby chunks.
func (c *Client) runChunkStreamWorker(worker func()) {
	if err := runClientTaskWithPanicLog("chunk stream worker", worker); err != nil {
		c.meshMu.RLock()
		currentGeneration := c.meshGeneration
		c.streamJobsMu.Lock()
		stranded := make(map[chunkStreamKey]chunkStreamJob, len(c.streamJobsPending)+len(c.streamJobsRunning))
		for key, job := range c.streamJobsRunning {
			if job.generation == currentGeneration && job.engine != nil {
				stranded[key] = job
			}
		}
		for key, job := range c.streamJobsPending {
			if job.generation == currentGeneration && job.engine != nil {
				stranded[key] = job // Preserve queued reverse operations after the active batch.
			}
		}
		c.streamJobsPending = make(map[chunkStreamKey]chunkStreamJob)
		c.streamJobsRunning = make(map[chunkStreamKey]chunkStreamJob)
		c.streamJobsActive = 0
		jobs := make([]chunkStreamJob, 0, len(stranded))
		for _, job := range stranded {
			jobs = append(jobs, job)
		}
		sort.Slice(jobs, func(i, j int) bool {
			if jobs[i].unload != jobs[j].unload {
				return !jobs[i].unload
			}
			if jobs[i].priority != jobs[j].priority {
				return jobs[i].priority < jobs[j].priority
			}
			if jobs[i].pos.X != jobs[j].pos.X {
				return jobs[i].pos.X < jobs[j].pos.X
			}
			if jobs[i].pos.Z != jobs[j].pos.Z {
				return jobs[i].pos.Z < jobs[j].pos.Z
			}
			return jobs[i].dimension < jobs[j].dimension
		})
		restart := c.streamWorkerRestartCount < maxChunkStreamWorkerRestarts && c.streamJobsWake != nil
		if restart {
			loadCount := 0
			for _, job := range jobs {
				if job.unload {
					c.streamJobsPending[chunkStreamKey{dimension: job.dimension, pos: job.pos}] = job
					continue
				}
				if loadCount >= 24 {
					continue
				}
				c.streamJobsPending[chunkStreamKey{dimension: job.dimension, pos: job.pos}] = job
				loadCount++
			}
			c.streamWorkerRestartCount++
			c.streamWorkerStopped = false
		} else {
			c.streamWorkerStopped = true
		}
		wake := c.streamJobsWake
		c.meshMu.RUnlock()
		if !restart {
			select {
			case c.streamJobsIdle <- struct{}{}:
			default:
			}
		}
		c.streamJobsMu.Unlock()
		c.chunkStreamFailed.Store(true)
		if restart {
			go c.runChunkStreamWorker(worker)
			select {
			case wake <- struct{}{}:
			default:
			}
		}
	}
}

func (c *Client) processChunkStreamJob(job chunkStreamJob) {
	defer func() {
		if recovered := recover(); recovered != nil {
			c.suppressChunkStreamRetry(job)
			stack := debug.Stack()
			msg := fmt.Sprintf("CLIENT CHUNK STREAM PANIC at %v (dimension %d): %v\n\nStack:\n%s", job.pos, job.dimension, recovered, stack)
			log.Print(msg)
			writeCrashLog(msg)
			c.chunkStreamFailed.Store(true)
		}
	}()
	if job.engine == nil {
		return
	}
	if job.unload {
		if job.engine.GetDimension() == job.dimension && c.chunkWithinCurrentRadius(job.pos, 2) {
			c.clearChunkStreamFailure(job)
			return
		}
		if err := job.engine.UnloadChunkInDimension(job.dimension, job.pos); err != nil {
			log.Printf("[Client] Failed to save chunk %v while unloading; retaining it in memory: %v", job.pos, err)
			c.suppressChunkStreamRetry(job)
			return
		}
		c.clearChunkStreamFailure(job)
		c.meshMu.Lock()
		if c.meshGeneration == job.generation && job.engine.GetDimension() == job.dimension {
			delete(c.loadedChunks, job.pos)
			c.invalidateChunkMeshNeighborhoodLocked(job.pos)
		}
		c.meshMu.Unlock()
		c.pruneMeshRevisions()
		return
	}
	if !c.meshGenerationIs(job.generation) || !c.chunkWithinCurrentRadius(job.pos, 1) {
		return
	}

	chunk, loadErr := job.engine.GetChunkInDimensionWithError(job.dimension, job.pos)
	if loadErr != nil {
		c.suppressChunkStreamRetry(job)
		msg := fmt.Sprintf("CHUNK DATA LOAD FAILED at %v (dimension %d); original region data was preserved: %v", job.pos, job.dimension, loadErr)
		log.Printf("[Client] %s", msg)
		writeCrashLog(msg)
		c.chunkStreamFailed.Store(true)
		return
	}
	if !c.meshGenerationIs(job.generation) || !c.chunkWithinCurrentRadius(job.pos, 1) {
		if job.engine.GetDimension() != job.dimension || !c.chunkWithinCurrentRadius(job.pos, 1) {
			if err := job.engine.UnloadChunkInDimension(job.dimension, job.pos); err != nil {
				log.Printf("[Client] Failed to save stale chunk %v in dimension %d: %v", job.pos, job.dimension, err)
			}
		}
		return
	}
	if chunk == nil {
		if job.generator == nil {
			return
		}
		chunk = generateChunkSafely(job.generator, job.pos)
		if chunk == nil {
			c.suppressChunkStreamRetry(job)
			c.chunkStreamFailed.Store(true)
			return
		}
		if !c.meshGenerationIs(job.generation) || !c.chunkWithinCurrentRadius(job.pos, 1) {
			return
		}
		job.engine.LoadGeneratedChunkInDimension(job.dimension, job.pos, chunk)
	}
	if !c.meshGenerationIs(job.generation) || !c.chunkWithinCurrentRadius(job.pos, 1) {
		if err := job.engine.UnloadChunkInDimension(job.dimension, job.pos); err != nil {
			log.Printf("[Client] Failed to save stale chunk %v in dimension %d: %v", job.pos, job.dimension, err)
		}
		return
	}
	c.clearChunkStreamFailure(job)
	c.meshMu.Lock()
	if c.meshGeneration == job.generation && job.engine.GetDimension() == job.dimension {
		if c.loadedChunks == nil {
			c.loadedChunks = make(map[world.ChunkPos]bool)
		}
		c.loadedChunks[job.pos] = true
		c.invalidateChunkMeshNeighborhoodLocked(job.pos)
	}
	c.meshMu.Unlock()
}

func (c *Client) suppressChunkStreamRetry(job chunkStreamJob) {
	c.streamJobsMu.Lock()
	if c.streamJobsFailed == nil {
		c.streamJobsFailed = make(map[chunkStreamFailureKey]chunkStreamFailure)
	}
	c.streamJobsFailed[chunkStreamFailureKey{dimension: job.dimension, pos: job.pos, unload: job.unload}] = chunkStreamFailure{
		generation: job.generation,
		retryAfter: time.Now().Add(30 * time.Second),
	}
	c.streamJobsMu.Unlock()
}

func (c *Client) clearChunkStreamFailure(job chunkStreamJob) {
	c.streamJobsMu.Lock()
	key := chunkStreamFailureKey{dimension: job.dimension, pos: job.pos, unload: job.unload}
	if failure, exists := c.streamJobsFailed[key]; exists && failure.generation == job.generation {
		delete(c.streamJobsFailed, key)
	}
	c.streamJobsMu.Unlock()
}

func (c *Client) waitForChunkStreamIdle() {
	for {
		c.streamJobsMu.Lock()
		idle := c.streamJobsActive == 0 && len(c.streamJobsPending) == 0
		c.streamJobsMu.Unlock()
		if idle {
			return
		}
		select {
		case <-c.streamJobsIdle:
		case <-time.After(25 * time.Millisecond):
		}
	}
}

func (c *Client) waitForChunkStreamIdleUntil(deadline time.Time) bool {
	for {
		c.streamJobsMu.Lock()
		idle := c.streamJobsActive == 0 && len(c.streamJobsPending) == 0
		c.streamJobsMu.Unlock()
		if idle {
			return true
		}
		if !time.Now().Before(deadline) {
			return false
		}
		select {
		case <-c.streamJobsIdle:
		case <-time.After(min(25*time.Millisecond, time.Until(deadline))):
		}
	}
}

const chunkStreamShutdownTimeout = 30 * time.Second
const maxChunkStreamWorkerRestarts = 3

// waitForChunkStreamBeforeStorageClose gives in-flight chunk reads and writes
// time to finish. On timeout the caller must keep the engine and save handles
// alive so a late worker cannot use a closed region file.
func (c *Client) waitForChunkStreamBeforeStorageClose() error {
	timeout := c.chunkStreamDrainTimeout
	if timeout <= 0 {
		timeout = chunkStreamShutdownTimeout
	}
	deadline := time.Now().Add(timeout)
	if c.waitForChunkStreamIdleUntil(deadline) {
		return nil
	}
	return fmt.Errorf("chunk stream did not become idle within %s; world storage remains open", timeout)
}

func (c *Client) waitForMeshJobsIdleUntil(deadline time.Time) bool {
	for {
		c.meshJobsMu.Lock()
		idle := len(c.meshJobsPending) == 0 && len(c.meshJobsRunning) == 0
		stopped := c.meshWorkerStopped
		c.meshJobsMu.Unlock()
		if idle {
			return true
		}
		if stopped || !time.Now().Before(deadline) {
			return false
		}
		time.Sleep(min(time.Millisecond, time.Until(deadline)))
	}
}

// waitForMeshJobsBeforeStorageClose prevents an in-flight section build from
// performing lazy chunk reads after the final world save or storage close.
// The cache generation is invalidated before this wait, so queued work exits
// without installing stale meshes. On timeout the world remains open for retry.
func (c *Client) waitForMeshJobsBeforeStorageClose() error {
	timeout := c.chunkStreamDrainTimeout
	if timeout <= 0 {
		timeout = chunkStreamShutdownTimeout
	}
	if c.waitForMeshJobsIdleUntil(time.Now().Add(timeout)) {
		return nil
	}
	return fmt.Errorf("section mesh jobs did not become idle within %s; world storage remains open", timeout)
}

func (c *Client) benchmarkSceneStats(radius int32) (bool, int, int, error) {
	if c == nil || c.engine == nil || c.player == nil {
		return false, 0, 0, errors.New("benchmark world is not initialized")
	}
	centerX := int32(math.Floor(c.player.Position.X / 16))
	centerZ := int32(math.Floor(c.player.Position.Z / 16))
	dimension := c.engine.GetDimension()
	sections, triangles := 0, 0
	for _, cp := range nearbyChunkPositions(centerX, centerZ, radius) {
		c.meshMu.RLock()
		loaded := c.loadedChunks[cp]
		c.meshMu.RUnlock()
		if !loaded {
			return false, sections, triangles, nil
		}
		nonEmpty, resident := c.engine.NonEmptyLoadedChunkSectionsInDimension(dimension, cp)
		if !resident {
			return false, sections, triangles, nil
		}
		for sectionIndex, nonEmptySection := range nonEmpty {
			if !nonEmptySection {
				continue
			}
			key := [3]int32{cp.X, int32(sectionIndex) + world.MinSectionY, cp.Z}
			c.meshMu.RLock()
			mesh, exists := c.meshCache[key]
			c.meshMu.RUnlock()
			if !exists || mesh == nil {
				return false, sections, triangles, nil
			}
			sections++
			triangles += len(mesh.Indices) / 3
		}
	}
	return true, sections, triangles, nil
}

func (c *Client) warmBenchmarkScene(radius int32, timeout time.Duration) (int, int, error) {
	if timeout <= 0 {
		return 0, 0, errors.New("benchmark scene timeout must be positive")
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		c.EnsureChunksAroundPlayer(c.player.Position.X, c.player.Position.Z, radius)
		if !c.waitForChunkStreamIdleUntil(deadline) {
			return 0, 0, fmt.Errorf("benchmark chunk streaming did not become idle within %s", timeout)
		}
		if !c.waitForMeshJobsIdleUntil(deadline) {
			return 0, 0, fmt.Errorf("benchmark section meshing did not become idle within %s", timeout)
		}
		ready, sections, triangles, err := c.benchmarkSceneStats(radius)
		if err != nil {
			return 0, 0, err
		}
		if ready {
			if triangles == 0 {
				return 0, 0, errors.New("benchmark scene contains no rendered triangles")
			}
			return sections, triangles, nil
		}
		if c.chunkStreamFailed.Load() {
			return 0, 0, errors.New("chunk streaming failed while preparing benchmark scene")
		}
	}
	return 0, 0, fmt.Errorf("benchmark scene did not finish preparing within %s", timeout)
}

func generateChunkSafely(generator *gen.Generator, pos world.ChunkPos) (chunk *world.Chunk) {
	defer func() {
		if recovered := recover(); recovered != nil {
			stack := debug.Stack()
			msg := fmt.Sprintf("CLIENT CHUNK GENERATION PANIC at %v: %v\n\nStack:\n%s", pos, recovered, stack)
			log.Print(msg)
			writeCrashLog(msg)
			chunk = nil
		}
	}()
	return generator.GenerateChunk(pos)
}

func (c *Client) meshGenerationIs(generation uint64) bool {
	c.meshMu.RLock()
	defer c.meshMu.RUnlock()
	return c.meshGeneration == generation
}

func (c *Client) chunkWithinCurrentRadius(pos world.ChunkPos, extra int32) bool {
	radius := c.streamRadius.Load() + extra
	if radius < 0 {
		return false
	}
	dx := int64(pos.X) - int64(c.streamCenterChunkX.Load())
	dz := int64(pos.Z) - int64(c.streamCenterChunkZ.Load())
	if dx < 0 {
		dx = -dx
	}
	if dz < 0 {
		dz = -dz
	}
	return dx <= int64(radius) && dz <= int64(radius)
}

func (c *Client) meshJobWithinCurrentRadius(key [3]int32) bool {
	return c.chunkWithinCurrentRadius(world.ChunkPos{X: key[0], Z: key[2]}, 0)
}

func (c *Client) meshJobPending(key [3]int32, generation, revision uint64) bool {
	c.meshJobsMu.Lock()
	defer c.meshJobsMu.Unlock()
	if job, exists := c.meshJobsPending[key]; exists && job.generation == generation && job.revision == revision {
		return true
	}
	job, exists := c.meshJobsRunning[key]
	return exists && job.generation == generation && job.revision == revision
}

// EnsureChunksAroundPlayer schedules world streaming and progressively meshes sections around the player.
func (c *Client) EnsureChunksAroundPlayer(playerX, playerZ float64, radius int32) {
	generator := c.getGenerator()
	if generator == nil || c.engine == nil {
		return
	}
	pcx := int32(math.Floor(playerX / 16.0))
	pcz := int32(math.Floor(playerZ / 16.0))
	c.streamCenterChunkX.Store(pcx)
	c.streamCenterChunkZ.Store(pcz)
	c.streamRadius.Store(max(int32(0), radius))
	engine := c.engine
	dimension := engine.GetDimension()

	// Pass 0: Prune distant meshes and chunks beyond the active streaming radius.
	c.meshMu.Lock()
	for key := range c.meshCache {
		diffX := key[0] - pcx
		if diffX < 0 {
			diffX = -diffX
		}
		diffZ := key[2] - pcz
		if diffZ < 0 {
			diffZ = -diffZ
		}
		if diffX > radius+1 || diffZ > radius+1 {
			delete(c.meshCache, key)
			delete(c.meshCacheRevisions, key)
		}
	}
	var distantChunks []world.ChunkPos
	for cp := range c.loadedChunks {
		diffX := cp.X - pcx
		if diffX < 0 {
			diffX = -diffX
		}
		diffZ := cp.Z - pcz
		if diffZ < 0 {
			diffZ = -diffZ
		}
		if diffX > radius+2 || diffZ > radius+2 {
			distantChunks = append(distantChunks, cp)
		}
	}
	c.meshMu.Unlock()
	streamJobs := make([]chunkStreamJob, 0, len(distantChunks)+2)
	c.meshMu.RLock()
	generation := c.meshGeneration
	c.meshMu.RUnlock()
	for _, cp := range distantChunks {
		streamJobs = append(streamJobs, chunkStreamJob{pos: cp, generation: generation, dimension: dimension, engine: engine, unload: true})
	}

	// Pass 1: Queue at most two missing chunks per call; disk reads, generation,
	// and save-on-unload all run away from the window/event thread.
	queuedCount := 0
	for _, cp := range nearbyChunkPositions(pcx, pcz, radius+1) {
		c.meshMu.Lock()
		alreadyLoaded := c.loadedChunks[cp]
		c.meshMu.Unlock()
		if alreadyLoaded || c.chunkStreamPending(cp, dimension, generation) {
			continue
		}
		dx, dz := int64(cp.X-pcx), int64(cp.Z-pcz)
		streamJobs = append(streamJobs, chunkStreamJob{pos: cp, generation: generation, dimension: dimension, priority: dx*dx + dz*dz, engine: engine, generator: generator})
		queuedCount++
		if queuedCount >= 2 {
			break
		}
	}
	c.enqueueChunkStreamJobs(streamJobs)

	// Pass 2: Progressive section meshing (build at most 2 sections per frame)
	// Prioritize sections closest to player camera (covering Y=-64 up to Y=256)
	camSY := int32(math.Floor(c.camera.Y / 16.0))
	unmeshed := make([]sectionMeshJob, 0, 2)
	orderedSY := sectionBuildOrder(camSY)

	for _, cp := range nearbyChunkPositions(pcx, pcz, radius) {
		c.meshMu.RLock()
		loaded := c.loadedChunks[cp]
		generation := c.meshGeneration
		var revisions [world.NumSections]uint64
		for sectionIndex := range revisions {
			key := [3]int32{cp.X, int32(sectionIndex) + world.MinSectionY, cp.Z}
			revisions[sectionIndex] = c.meshRevisions[key]
		}
		c.meshMu.RUnlock()
		if !loaded {
			continue
		}
		nonEmptySections, resident := engine.NonEmptyLoadedChunkSectionsInDimension(dimension, cp)
		if !resident {
			continue
		}
		c.meshMu.Lock()
		if c.meshGeneration != generation || c.engine != engine {
			c.meshMu.Unlock()
			continue
		}
		if c.meshCache == nil {
			c.meshCache = make(map[[3]int32]*render.Mesh)
		}
		if c.meshCacheRevisions == nil {
			c.meshCacheRevisions = make(map[[3]int32]uint64)
		}
		dx, dz := int64(cp.X-pcx), int64(cp.Z-pcz)
		horizontalPriority := (dx*dx + dz*dz) * int64(world.NumSections+1)
		for verticalPriority, sy := range orderedSY {
			key := [3]int32{cp.X, sy, cp.Z}
			if !sectionMeshNeedsRebuild(c.meshCache[key], c.meshCacheRevisions[key], c.meshRevisions[key]) {
				continue
			}
			sectionIndex := int(sy - world.MinSectionY)
			if c.meshRevisions[key] != revisions[sectionIndex] {
				continue
			}
			if !nonEmptySections[sectionIndex] {
				c.meshCache[key] = &render.Mesh{}
				c.meshCacheRevisions[key] = c.meshRevisions[key]
				continue
			}
			job := sectionMeshJob{
				key:        key,
				generation: generation,
				revision:   revisions[sectionIndex],
				priority:   horizontalPriority + int64(verticalPriority),
				engine:     engine,
			}
			if !c.meshJobPending(key, job.generation, job.revision) {
				unmeshed = append(unmeshed, job)
				if len(unmeshed) == cap(unmeshed) {
					c.meshMu.Unlock()
					goto meshesSelected
				}
			}
		}
		c.meshMu.Unlock()
	}

meshesSelected:
	if len(unmeshed) == 0 {
		return
	}

	c.enqueueMeshJobs(unmeshed)
}

func sectionMeshNeedsRebuild(mesh *render.Mesh, cachedRevision, currentRevision uint64) bool {
	return mesh == nil || cachedRevision != currentRevision
}

// nearbyChunkPositions returns a deterministic nearest-first square around the
// player so nearby terrain is available before distant chunks in the same batch.
func nearbyChunkPositions(centerX, centerZ, radius int32) []world.ChunkPos {
	if radius < 0 {
		return nil
	}
	positions := make([]world.ChunkPos, 0, (2*int(radius)+1)*(2*int(radius)+1))
	for dx := -radius; dx <= radius; dx++ {
		for dz := -radius; dz <= radius; dz++ {
			positions = append(positions, world.ChunkPos{X: centerX + dx, Z: centerZ + dz})
		}
	}
	sort.Slice(positions, func(i, j int) bool {
		dxi, dzi := int64(positions[i].X-centerX), int64(positions[i].Z-centerZ)
		dxj, dzj := int64(positions[j].X-centerX), int64(positions[j].Z-centerZ)
		di, dj := dxi*dxi+dzi*dzi, dxj*dxj+dzj*dzj
		if di != dj {
			return di < dj
		}
		if positions[i].X != positions[j].X {
			return positions[i].X < positions[j].X
		}
		return positions[i].Z < positions[j].Z
	})
	return positions
}

func sectionBuildOrder(cameraSectionY int32) []int32 {
	const priorityRadius = 4
	ordered := make([]int32, 0, world.NumSections)
	seen := make(map[int32]struct{}, world.NumSections)
	appendSection := func(sectionY int32) {
		if sectionY < world.MinSectionY || sectionY > world.MaxSectionY {
			return
		}
		if _, exists := seen[sectionY]; exists {
			return
		}
		seen[sectionY] = struct{}{}
		ordered = append(ordered, sectionY)
	}

	appendSection(cameraSectionY)
	for distance := int32(1); distance <= priorityRadius; distance++ {
		appendSection(cameraSectionY + distance)
		appendSection(cameraSectionY - distance)
	}
	for sectionY := int32(world.MinSectionY); sectionY <= world.MaxSectionY; sectionY++ {
		appendSection(sectionY)
	}
	return ordered
}

// InvalidateBlockMesh purges cached section mesh containing pos and affected neighbor boundary sections.
func (c *Client) InvalidateBlockMesh(pos world.BlockPos) {
	c.meshMu.Lock()
	defer c.meshMu.Unlock()
	if c.meshRevisions == nil {
		c.meshRevisions = make(map[[3]int32]uint64)
	}
	for _, key := range affectedMeshSections(pos) {
		c.meshRevisions[key]++
		delete(c.meshCache, key)
		delete(c.meshCacheRevisions, key)
	}
}

// RebuildAffectedMeshes queues the affected sections for background rebuild.
func (c *Client) RebuildAffectedMeshes(pos world.BlockPos) {
	if c.engine == nil {
		return
	}
	engine := c.engine
	keys := affectedMeshSections(pos)
	jobs := make([]sectionMeshJob, len(keys))
	c.meshMu.Lock()
	if c.meshCache == nil {
		c.meshCache = make(map[[3]int32]*render.Mesh)
	}
	if c.meshRevisions == nil {
		c.meshRevisions = make(map[[3]int32]uint64)
	}
	for i, key := range keys {
		c.meshRevisions[key]++
		jobs[i] = sectionMeshJob{key: key, generation: c.meshGeneration, revision: c.meshRevisions[key], engine: engine}
	}
	c.meshMu.Unlock()
	c.enqueueMeshJobs(jobs)
}

func (c *Client) enqueueMeshJobs(jobs []sectionMeshJob) {
	if len(jobs) == 0 {
		return
	}
	c.meshWorkerOnce.Do(func() {
		if c.meshJobsPending == nil {
			c.meshJobsPending = make(map[[3]int32]sectionMeshJob)
		}
		if c.meshJobsRunning == nil {
			c.meshJobsRunning = make(map[[3]int32]sectionMeshJob)
		}
		if c.meshJobsWake == nil {
			c.meshJobsWake = make(chan struct{}, 1)
		}
		go c.runMeshUpdateWorker(c.meshUpdateLoop)
	})
	c.meshJobsMu.Lock()
	if c.meshWorkerStopped {
		c.meshJobsMu.Unlock()
		return
	}
	for _, job := range jobs {
		queuePrioritizedSectionMeshJob(c.meshJobsPending, job, maxPendingSectionMeshJobs)
	}
	c.meshJobsMu.Unlock()
	select {
	case c.meshJobsWake <- struct{}{}:
	default:
	}
}

const maxPendingSectionMeshJobs = 128
const maxMeshWorkerRestarts = 3

// queuePrioritizedSectionMeshJob keeps the bounded queue biased toward sections
// nearest the camera. A full queue must not let distant stale work exclude a
// newly invalidated section beside the player.
func queuePrioritizedSectionMeshJob(pending map[[3]int32]sectionMeshJob, job sectionMeshJob, limit int) bool {
	if pending == nil || limit <= 0 {
		return false
	}
	if current, exists := pending[job.key]; exists {
		if job.generation < current.generation ||
			(job.generation == current.generation && job.revision < current.revision) {
			return true // A newer version of this section is already queued.
		}
		if job.generation == current.generation && job.revision == current.revision && job.priority > current.priority {
			return true // Keep the better camera priority for the same mesh version.
		}
		pending[job.key] = job
		return true
	}
	if len(pending) < limit {
		pending[job.key] = job
		return true
	}
	var worstKey [3]int32
	var worst sectionMeshJob
	first := true
	for key, queued := range pending {
		if first || sectionMeshJobLess(worst, queued) {
			worstKey, worst, first = key, queued, false
		}
	}
	if first || !sectionMeshJobLess(job, worst) {
		return false
	}
	delete(pending, worstKey)
	pending[job.key] = job
	return true
}

func sectionMeshJobLess(a, b sectionMeshJob) bool {
	if a.priority != b.priority {
		return a.priority < b.priority
	}
	if a.key[1] != b.key[1] {
		return a.key[1] < b.key[1]
	}
	if a.key[2] != b.key[2] {
		return a.key[2] < b.key[2]
	}
	return a.key[0] < b.key[0]
}

func (c *Client) meshUpdateLoop() {
	for range c.meshJobsWake {
		for {
			batch := func() []sectionMeshJob {
				c.meshJobsMu.Lock()
				defer c.meshJobsMu.Unlock()
				batch := make([]sectionMeshJob, 0, len(c.meshJobsPending))
				for key, job := range c.meshJobsPending {
					batch = append(batch, job)
					c.meshJobsRunning[key] = job
					delete(c.meshJobsPending, key)
				}
				return batch
			}()
			if len(batch) == 0 {
				break
			}
			sort.Slice(batch, func(i, j int) bool {
				if batch[i].priority != batch[j].priority {
					return batch[i].priority < batch[j].priority
				}
				if batch[i].key[1] != batch[j].key[1] {
					return batch[i].key[1] < batch[j].key[1]
				}
				if batch[i].key[2] != batch[j].key[2] {
					return batch[i].key[2] < batch[j].key[2]
				}
				return batch[i].key[0] < batch[j].key[0]
			})
			runSectionMeshBatch(batch, meshBuildWorkerCount(), c.processMeshJobSafely)
		}
	}
}

const maxConcurrentMeshBuilds = 4

func meshBuildWorkerCount() int {
	workers := runtime.GOMAXPROCS(0) - 1 // Leave one logical processor for the simulation and UI.
	if workers < 1 {
		workers = 1
	}
	if workers > maxConcurrentMeshBuilds {
		workers = maxConcurrentMeshBuilds
	}
	return workers
}

// runSectionMeshBatch builds the already priority-sorted batch with bounded
// parallelism. Block snapshots and mesh caches are synchronized independently,
// so CPU-heavy geometry work can progress without holding world or mesh locks.
func runSectionMeshBatch(batch []sectionMeshJob, workers int, process func(sectionMeshJob)) {
	if len(batch) == 0 {
		return
	}
	if workers < 1 {
		workers = 1
	}
	if workers > len(batch) {
		workers = len(batch)
	}
	if workers == 1 {
		for _, job := range batch {
			process(job)
		}
		return
	}
	var next atomic.Int64
	var wait sync.WaitGroup
	wait.Add(workers)
	for worker := 0; worker < workers; worker++ {
		go func() {
			defer wait.Done()
			for {
				index := int(next.Add(1) - 1)
				if index >= len(batch) {
					return
				}
				process(batch[index])
			}
		}()
	}
	wait.Wait()
}

func (c *Client) processMeshJobSafely(job sectionMeshJob) {
	if err := runClientTaskWithPanicLog("section mesh job", func() { c.processMeshJob(job) }); err != nil {
		c.meshJobsMu.Lock()
		if running, exists := c.meshJobsRunning[job.key]; exists && running.generation == job.generation && running.revision == job.revision {
			delete(c.meshJobsRunning, job.key)
		}
		c.meshJobsMu.Unlock()
		c.chunkStreamFailed.Store(true)
	}
}

// runMeshUpdateWorker contains unexpected queue/dispatch panics that occur
// outside processMeshJob's per-job recovery boundary.
func (c *Client) runMeshUpdateWorker(worker func()) {
	if err := runClientTaskWithPanicLog("mesh update worker", worker); err != nil {
		c.meshJobsMu.Lock()
		c.meshWorkerStopped = true
		stranded := make(map[[3]int32]sectionMeshJob, len(c.meshJobsPending)+len(c.meshJobsRunning))
		for key, job := range c.meshJobsPending {
			if job.key == ([3]int32{}) {
				job.key = key
			}
			stranded[job.key] = job
		}
		for key, job := range c.meshJobsRunning {
			if job.key == ([3]int32{}) {
				job.key = key
			}
			if previous, exists := stranded[job.key]; !exists || job.generation > previous.generation ||
				(job.generation == previous.generation && job.revision > previous.revision) {
				stranded[job.key] = job
			}
		}
		c.meshJobsPending = make(map[[3]int32]sectionMeshJob)
		c.meshJobsRunning = make(map[[3]int32]sectionMeshJob)
		jobs := make([]sectionMeshJob, 0, len(stranded))
		for _, job := range stranded {
			jobs = append(jobs, job)
		}
		sort.Slice(jobs, func(i, j int) bool { return sectionMeshJobLess(jobs[i], jobs[j]) })
		for _, job := range jobs {
			queuePrioritizedSectionMeshJob(c.meshJobsPending, job, maxPendingSectionMeshJobs)
		}
		restart := c.meshWorkerRestartCount < maxMeshWorkerRestarts && c.meshJobsWake != nil
		if restart {
			c.meshWorkerRestartCount++
			c.meshWorkerStopped = false
		}
		wake := c.meshJobsWake
		c.meshJobsMu.Unlock()
		c.chunkStreamFailed.Store(true)
		if restart {
			go c.runMeshUpdateWorker(worker)
			if len(jobs) > 0 {
				select {
				case wake <- struct{}{}:
				default:
				}
			}
		}
	}
}

func (c *Client) processMeshJob(job sectionMeshJob) {
	defer func() {
		c.meshJobsMu.Lock()
		if running, exists := c.meshJobsRunning[job.key]; exists && running.generation == job.generation && running.revision == job.revision {
			delete(c.meshJobsRunning, job.key)
		}
		c.meshJobsMu.Unlock()
		c.pruneMeshRevisions()
	}()
	c.meshMu.RLock()
	current := c.meshGeneration == job.generation && c.meshRevisions[job.key] == job.revision
	c.meshMu.RUnlock()
	if !current || job.engine == nil || !c.meshJobWithinCurrentRadius(job.key) {
		return
	}
	cp := world.ChunkPos{X: job.key[0], Z: job.key[2]}
	empty, err := job.engine.IsChunkSectionEmptyInDimension(job.engine.GetDimension(), cp, int(job.key[1]-world.MinSectionY))
	if err != nil {
		log.Printf("[Client] Could not inspect chunk section %v for meshing: %v", job.key, err)
		return
	}
	if empty {
		if !c.meshGenerationIs(job.generation) || !c.meshJobWithinCurrentRadius(job.key) {
			return
		}
		c.meshMu.Lock()
		if c.meshGeneration == job.generation && c.meshRevisions[job.key] == job.revision {
			if c.meshCacheRevisions == nil {
				c.meshCacheRevisions = make(map[[3]int32]uint64)
			}
			c.meshCache[job.key] = &render.Mesh{}
			c.meshCacheRevisions[job.key] = job.revision
		}
		c.meshMu.Unlock()
		return
	}
	mesh, buildErr := buildSectionMeshSafely(job.engine, job.key)
	if buildErr != nil {
		c.chunkStreamFailed.Store(true)
	}
	if !c.meshJobWithinCurrentRadius(job.key) {
		return
	}
	c.meshMu.Lock()
	if c.meshGeneration == job.generation && c.meshRevisions[job.key] == job.revision {
		if c.meshCacheRevisions == nil {
			c.meshCacheRevisions = make(map[[3]int32]uint64)
		}
		c.meshCache[job.key] = mesh
		c.meshCacheRevisions[job.key] = job.revision
	}
	c.meshMu.Unlock()
}

// pruneMeshRevisions keeps section version metadata bounded to loaded chunks
// and jobs that still need an invalidation token.
func (c *Client) pruneMeshRevisions() {
	c.meshMu.Lock()
	defer c.meshMu.Unlock()
	c.meshJobsMu.Lock()
	defer c.meshJobsMu.Unlock()
	for key := range c.meshRevisions {
		pos := world.ChunkPos{X: key[0], Z: key[2]}
		if c.loadedChunks[pos] {
			continue
		}
		if _, pending := c.meshJobsPending[key]; pending {
			continue
		}
		if _, running := c.meshJobsRunning[key]; running {
			continue
		}
		delete(c.meshRevisions, key)
		delete(c.meshCache, key)
		delete(c.meshCacheRevisions, key)
	}
}

// invalidateChunkMeshNeighborhoodLocked invalidates the loaded chunk column and
// all eight horizontal neighbors. Ambient occlusion samples diagonal blocks,
// so a cardinal-only invalidation leaves stale corner shading at chunk seams.
// The caller must hold meshMu.
func (c *Client) invalidateChunkMeshNeighborhoodLocked(pos world.ChunkPos) {
	if c.meshRevisions == nil {
		c.meshRevisions = make(map[[3]int32]uint64)
	}
	for dz := int32(-1); dz <= 1; dz++ {
		for dx := int32(-1); dx <= 1; dx++ {
			for sy := int32(world.MinSectionY); sy <= world.MaxSectionY; sy++ {
				key := [3]int32{pos.X + dx, sy, pos.Z + dz}
				c.meshRevisions[key]++
				delete(c.meshCache, key)
				delete(c.meshCacheRevisions, key)
			}
		}
	}
}

func affectedMeshSections(pos world.BlockPos) [][3]int32 {
	secX := int32(math.Floor(float64(pos.X) / 16.0))
	secY := int32(math.Floor(float64(pos.Y) / 16.0))
	secZ := int32(math.Floor(float64(pos.Z) / 16.0))
	remX := ((pos.X % 16) + 16) % 16
	remY := ((pos.Y % 16) + 16) % 16
	remZ := ((pos.Z % 16) + 16) % 16
	xSections := []int32{secX}
	ySections := []int32{secY}
	zSections := []int32{secZ}
	if remX == 0 {
		xSections = append(xSections, secX-1)
	} else if remX == 15 {
		xSections = append(xSections, secX+1)
	}
	if remY == 0 {
		ySections = append(ySections, secY-1)
	} else if remY == 15 {
		ySections = append(ySections, secY+1)
	}
	if remZ == 0 {
		zSections = append(zSections, secZ-1)
	} else if remZ == 15 {
		zSections = append(zSections, secZ+1)
	}
	keys := make([][3]int32, 0, len(xSections)*len(ySections)*len(zSections))
	for _, x := range xSections {
		for _, y := range ySections {
			for _, z := range zSections {
				keys = append(keys, [3]int32{x, y, z})
			}
		}
	}
	return keys
}

func (c *Client) resetMeshCache(resetLoadedChunks bool) {
	c.meshMu.Lock()
	c.meshGeneration++
	c.meshCache = make(map[[3]int32]*render.Mesh)
	c.meshCacheRevisions = make(map[[3]int32]uint64)
	c.meshRevisions = make(map[[3]int32]uint64)
	if resetLoadedChunks {
		c.loadedChunks = make(map[world.ChunkPos]bool)
		c.chunkStreamFailed.Store(false)
	}
	c.meshMu.Unlock()
	c.streamJobsMu.Lock()
	clear(c.streamJobsFailed)
	c.streamJobsPrunedAt = time.Time{}
	c.streamJobsMu.Unlock()
}

func (c *Client) RebuildMeshes() {
	if c.player != nil {
		c.resetMeshCache(false)

		c.lastChunkX = -999
		c.EnsureChunksAroundPlayer(c.player.Position.X, c.player.Position.Z, 3)
	}
}

func (c *Client) Connect() error {
	if c.conn != nil {
		return errors.New("network session already active")
	}
	c.chunkStreamFailed.Store(false)
	var err error
	c.conn, err = net.DialTimeout("tcp", c.serverAddr, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %w", c.serverAddr, err)
	}
	connected := false
	defer func() {
		if !connected && c.conn != nil {
			_ = c.conn.Close()
			c.conn = nil
			c.state = protocol.StateHandshake
		}
	}()
	if err := c.conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		_ = c.conn.Close()
		return fmt.Errorf("set login deadline: %w", err)
	}
	log.Printf("[Client] Connected to server at %s", c.serverAddr)

	hs := &protocol.HandshakePacket{
		ProtocolVersion: protocol.ProtocolVersion,
		ServerAddress:   "localhost",
		ServerPort:      25565,
		NextState:       2,
	}
	if err := protocol.SendPacket(c.conn, hs); err != nil {
		return err
	}

	c.state = protocol.StateLogin
	ls := &protocol.LoginStartPacket{
		Username:   c.username,
		PlayerUUID: c.uuid,
	}
	if err := protocol.SendPacket(c.conn, ls); err != nil {
		return err
	}

	raw, err := protocol.ReadRawPacket(c.conn)
	if err != nil {
		return err
	}
	var succ protocol.LoginSuccessPacket
	if err := succ.Decode(raw.Reader()); err != nil {
		return err
	}
	raw, err = protocol.ReadRawPacket(c.conn)
	if err != nil {
		return fmt.Errorf("read authoritative player snapshot: %w", err)
	}
	if raw.ID != 0x2E {
		return fmt.Errorf("expected player snapshot packet 0x2E after login success, got 0x%X", raw.ID)
	}
	var snapshotPacket protocol.PlayerSnapshotPacket
	if err := snapshotPacket.Decode(raw.Reader()); err != nil {
		return fmt.Errorf("decode player snapshot packet: %w", err)
	}
	playerSnapshot, err := world.DecodePlayerSaveData(snapshotPacket.Data)
	if err != nil {
		return fmt.Errorf("decode authoritative player state: %w", err)
	}
	if err := c.conn.SetDeadline(time.Time{}); err != nil {
		_ = c.conn.Close()
		return fmt.Errorf("clear login deadline: %w", err)
	}
	c.state = protocol.StatePlay
	log.Printf("[Client] Logged in successfully as %s", succ.Username)

	// Initialize local client world replica and authoritative player entity
	c.engine = sim.NewEngine()
	spawnPos := world.ChunkPos{X: 0, Z: 0}
	spawnChunk := world.NewChunk(spawnPos)
	for x := int32(0); x < 16; x++ {
		for z := int32(0); z < 16; z++ {
			spawnChunk.SetBlock(x, -64, z, 1)
			for y := int32(-63); y <= 60; y++ {
				spawnChunk.SetBlock(x, y, z, 1)
			}
			spawnChunk.SetBlock(x, 61, z, 3)
			spawnChunk.SetBlock(x, 62, z, 3)
			spawnChunk.SetBlock(x, 63, z, 3)
			spawnChunk.SetBlock(x, 64, z, 2)
		}
	}
	c.engine.LoadChunk(spawnPos, spawnChunk)

	spawnVec := sim.Vec3{X: 8.5, Y: 65.0, Z: 8.5}
	c.player = c.engine.AddPlayer(c.username, c.uuid, spawnVec)

	// Classic starter items in hotbar
	c.player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWoodenPickaxe, Count: 1}
	c.player.Inventory.Slots[1] = inventory.ItemStack{ItemID: inventory.ItemOakPlanks, Count: 64}
	c.player.Inventory.Slots[2] = inventory.ItemStack{ItemID: inventory.ItemCobblestone, Count: 64}
	c.player.Inventory.Slots[3] = inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 64}
	c.player.Inventory.Slots[4] = inventory.ItemStack{ItemID: 268, Count: 1} // Wooden Sword
	c.player.Inventory.Slots[5] = inventory.ItemStack{ItemID: 271, Count: 1} // Wooden Axe
	c.player.Inventory.Slots[6] = inventory.ItemStack{ItemID: 269, Count: 1} // Wooden Shovel
	c.player.Inventory.Slots[7] = inventory.ItemStack{ItemID: inventory.ItemCookedPorkchop, Count: 16}
	c.player.Inventory.Slots[8] = inventory.ItemStack{ItemID: inventory.ItemApple, Count: 16}
	c.player.Inventory.SelectedHotbar = 1
	// Reapply the server snapshot after the local fallback kit initialization so
	// restored UUID-scoped state is the source of truth for the client replica.
	if err := c.engine.RestorePlayerSaveData(c.player.ID, playerSnapshot); err != nil {
		return fmt.Errorf("reapply authoritative player state: %w", err)
	}
	c.engine.SetPlayerClientDriven(c.player.ID, true)
	c.camera.X = playerSnapshot.X
	c.camera.Y = playerSnapshot.Y + 1.62
	c.camera.Z = playerSnapshot.Z

	c.isLocal = false
	c.worldStartFailed.Store(false)
	if c.remotePlayers == nil {
		c.remotePlayers = make(map[string]*RemotePlayer)
	}
	// Launch background network receive loop
	c.networkDone = make(chan struct{})
	c.networkSendQueue = make(chan protocol.Packet, 256)
	c.networkInventoryUpdates = make(chan protocol.PlayerInventorySnapshotPacket, 256)
	c.networkItemDropUpdates = make(chan protocol.ItemDropUpdatePacket, 256)
	c.serverDropIDs = make(map[int32]int32)
	c.networkInventorySequence.Store(0)
	c.networkSendDone = make(chan struct{})
	c.networkSendStop = make(chan struct{})
	c.lastSelectedSlot = -1 // Send the initial authoritative held slot on the first rendered frame.
	go c.networkSendLoop()
	go c.networkReceiveLoop()
	connected = true

	return nil
}

func (c *Client) networkReceiveLoop() {
	done := c.networkDone
	if done != nil {
		defer close(done)
	}
	defer func() {
		if r := recover(); r != nil {
			stack := debug.Stack()
			msg := fmt.Sprintf("FATAL NETWORK RECEIVE PANIC: %v\n\nStack:\n%s\n", r, string(stack))
			log.Println(msg)
			writeCrashLog(msg)
			c.networkDisconnected.Store(true)
			c.stopNetworkSender()
		}
	}()
	for {
		if c.conn == nil {
			return
		}
		raw, err := protocol.ReadRawPacket(c.conn)
		if err != nil {
			log.Printf("[Client] Network connection closed: %v", err)
			if !c.quitSaving.Load() {
				c.networkDisconnected.Store(true)
			}
			c.stopNetworkSender()
			return
		}

		switch raw.ID {
		case 0x09: // BlockUpdatePacket
			var bu protocol.BlockUpdatePacket
			if err := bu.Decode(raw.Reader()); err == nil && world.ValidBlockCoordinates(bu.X, bu.Y, bu.Z) && bu.BlockID >= 0 {
				if c.engine != nil {
					if c.engine.SetBlockChecked(bu.X, bu.Y, bu.Z, bu.BlockID) {
						c.RebuildAffectedMeshes(world.BlockPos{X: bu.X, Y: bu.Y, Z: bu.Z})
					}
				}
			}
		case 0x2A: // SignTextUpdatePacket
			var update protocol.SignTextUpdatePacket
			if err := update.Decode(raw.Reader()); err != nil {
				log.Printf("[Client] Invalid sign text update: %v", err)
				c.networkDisconnected.Store(true)
				c.stopNetworkSender()
				return
			}
			pos := world.BlockPos{X: update.X, Y: update.Y, Z: update.Z}
			if c.engine != nil && world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
				if err := c.engine.SetSignTextInDimension(c.engine.GetDimension(), pos, update.Back, update.Lines[:]); err != nil {
					log.Printf("[Client] Ignoring sign text update at %v: %v", pos, err)
				}
			}
		case 0x37: // SignGlowUpdatePacket
			var update protocol.SignGlowUpdatePacket
			if err := update.Decode(raw.Reader()); err != nil {
				log.Printf("[Client] Invalid sign glow update: %v", err)
				c.networkDisconnected.Store(true)
				c.stopNetworkSender()
				return
			}
			pos := world.BlockPos{X: update.X, Y: update.Y, Z: update.Z}
			if c.engine != nil && world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) && inventory.IsWoodSignBlock(c.engine.GetBlockIfLoaded(pos.X, pos.Y, pos.Z)) {
				if err := c.engine.SetSignGlowingInDimension(c.engine.GetDimension(), pos, update.Back, update.Glowing); err == nil && update.Glowing && c.player != nil && c.player.ID == update.PlayerID {
					c.UnlockAdvancement("minecraft:husbandry/make_a_sign_glow", "眼前一亮！")
				}
			}
		case 0x2B: // BellRingPacket
			var bell protocol.BellRingPacket
			if err := bell.Decode(raw.Reader()); err != nil {
				log.Printf("[Client] Invalid bell event: %v", err)
				c.networkDisconnected.Store(true)
				c.stopNetworkSender()
				return
			}
			if c.engine != nil && world.ValidBlockCoordinates(bell.X, bell.Y, bell.Z) {
				if _, _, _, ok := inventory.BellStateProperties(c.engine.GetBlockIfLoaded(bell.X, bell.Y, bell.Z)); ok {
					c.startBellSwing(world.BlockPos{X: bell.X, Y: bell.Y, Z: bell.Z})
					sound.PlayHardwareFeedback("minecraft:block.bell.use")
				}
			}
		case 0x2C: // VaultBlockEntityPacket
			var update protocol.VaultBlockEntityPacket
			if err := update.Decode(raw.Reader()); err != nil {
				log.Printf("[Client] Invalid vault block entity packet: %v", err)
				c.networkDisconnected.Store(true)
				c.stopNetworkSender()
				return
			}
			_, snapshot, err := nbt.Unmarshal(update.BlockEntity)
			if err != nil || snapshot == nil {
				log.Printf("[Client] Invalid vault block entity NBT at %d %d %d: %v", update.X, update.Y, update.Z, err)
				c.networkDisconnected.Store(true)
				c.stopNetworkSender()
				return
			}
			pos := world.BlockPos{X: update.X, Y: update.Y, Z: update.Z}
			if c.engine != nil && world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
				if err := c.engine.ApplyVaultBlockEntitySnapshot(pos, snapshot); err != nil {
					log.Printf("[Client] Ignoring vault block entity update at %v: %v", pos, err)
				}
			}
		case 0x33: // ContainerBlockEntityPacket
			var update protocol.ContainerBlockEntityPacket
			if err := update.Decode(raw.Reader()); err != nil {
				log.Printf("[Client] Invalid container block entity packet: %v", err)
				c.networkDisconnected.Store(true)
				c.stopNetworkSender()
				return
			}
			_, snapshot, err := nbt.Unmarshal(update.BlockEntity)
			if err != nil || snapshot == nil {
				log.Printf("[Client] Invalid container block entity NBT at %d %d %d: %v", update.X, update.Y, update.Z, err)
				c.networkDisconnected.Store(true)
				c.stopNetworkSender()
				return
			}
			pos := world.BlockPos{X: update.X, Y: update.Y, Z: update.Z}
			if c.engine != nil && world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
				var applyErr error
				if c.engine.GetBlockIfLoaded(pos.X, pos.Y, pos.Z) == inventory.ItemJukebox {
					applyErr = c.engine.ApplyJukeboxBlockEntitySnapshot(pos, snapshot)
				} else {
					applyErr = c.engine.ApplyChestBlockEntitySnapshot(pos, snapshot)
				}
				if applyErr != nil {
					log.Printf("[Client] Ignoring container block entity update at %v: %v", pos, applyErr)
				}
			}
		case 0x39: // MapDataUpdatePacket
			var update protocol.MapDataUpdatePacket
			if err := update.Decode(raw.Reader()); err != nil {
				log.Printf("[Client] Invalid map snapshot: %v", err)
				c.networkDisconnected.Store(true)
				c.stopNetworkSender()
				return
			}
			if c.engine != nil {
				data := world.MapData{ID: update.ID, Dimension: world.MapDimension(update.Dimension), CenterX: update.CenterX, CenterZ: update.CenterZ, Scale: update.Scale}
				copy(data.Colors[:], update.Colors)
				data.Banners = make([]world.MapBannerMarker, 0, len(update.Banners))
				for _, marker := range update.Banners {
					data.Banners = append(data.Banners, world.MapBannerMarker{X: marker.X, Y: marker.Y, Z: marker.Z, Color: marker.Color, Name: marker.Name})
				}
				if err := c.engine.ApplyMapSnapshot(data); err != nil {
					log.Printf("[Client] Could not apply map snapshot %d: %v", update.ID, err)
				}
			}
		case 0x35: // PlayerInventorySnapshotPacket
			var snapshot protocol.PlayerInventorySnapshotPacket
			if err := snapshot.Decode(raw.Reader()); err != nil {
				log.Printf("[Client] Invalid player inventory snapshot: %v", err)
				c.networkDisconnected.Store(true)
				c.stopNetworkSender()
				return
			}
			if c.networkInventoryUpdates != nil {
				select {
				case c.networkInventoryUpdates <- snapshot:
				default:
					log.Printf("[Client] Player inventory snapshot queue is full")
					c.networkDisconnected.Store(true)
					c.stopNetworkSender()
					return
				}
			}
		case 0x38: // ItemDropUpdatePacket
			var update protocol.ItemDropUpdatePacket
			if err := update.Decode(raw.Reader()); err != nil {
				log.Printf("[Client] Invalid item drop update: %v", err)
				c.networkDisconnected.Store(true)
				c.stopNetworkSender()
				return
			}
			if c.networkItemDropUpdates != nil {
				select {
				case c.networkItemDropUpdates <- update:
				default:
					log.Printf("[Client] Item drop update queue is full")
					c.networkDisconnected.Store(true)
					c.stopNetworkSender()
					return
				}
			}
		case 0x1A: // PlayerPositionPacket
			var pos protocol.PlayerPositionPacket
			if err := pos.Decode(raw.Reader()); err != nil {
				log.Printf("[Client] Invalid remote player position packet: %v", err)
				c.networkDisconnected.Store(true)
				c.stopNetworkSender()
				return
			}
			if !validRemotePlayerPosition(pos) {
				log.Printf("[Client] Closing connection after invalid remote player position: %+v", pos)
				c.networkDisconnected.Store(true)
				c.stopNetworkSender()
				return
			}
			c.remoteMu.Lock()
			c.lastRemotePos = sim.Vec3{X: pos.X, Y: pos.Y, Z: pos.Z}
			c.remotePlayers["Remote"] = &RemotePlayer{
				Pos:   c.lastRemotePos,
				Yaw:   pos.Yaw,
				Pitch: pos.Pitch,
			}
			c.remoteMu.Unlock()
		case 0x26: // KeepAlivePacket
			var ka protocol.KeepAlivePacket
			if err := ka.Decode(raw.Reader()); err == nil {
				_ = c.sendPacket(&ka)
			}
		}
	}
}

// sendPacket queues gameplay traffic so a slow or stalled server cannot block
// the graphical thread while it writes to the socket.
func (c *Client) sendPacket(pkt protocol.Packet) error {
	if c.networkSendQueue == nil || c.networkSendStop == nil {
		return net.ErrClosed
	}
	select {
	case <-c.networkSendStop:
		return net.ErrClosed
	default:
	}
	select {
	case <-c.networkSendStop:
		return net.ErrClosed
	case c.networkSendQueue <- pkt:
		return nil
	default:
		err := fmt.Errorf("client outbound packet queue is full")
		log.Printf("[Client] Disconnecting after outbound queue overflow")
		c.networkDisconnected.Store(true)
		c.stopNetworkSender()
		return err
	}
}

func (c *Client) sendPlayerInventoryClick(slot int, button uint8, shift bool) {
	if c == nil || c.conn == nil || c.isCraftingTableOpen || !c.showInventoryGUI || slot < 0 || slot > 40 || (button != 1 && button != 2) {
		return
	}
	sequence := c.networkInventorySequence.Add(1)
	_ = c.sendPacket(&protocol.InventoryClickIntentPacket{
		Sequence: sequence,
		Slot:     uint8(slot),
		Button:   button,
		Shift:    shift,
	})
}

func (c *Client) clickPlayerInventorySlot(slot int, button uint8, shift bool) bool {
	if c == nil || c.engine == nil || c.player == nil || c.player.Inventory == nil || slot < 0 || slot >= len(c.player.Inventory.Slots) || (button != 1 && button != 2) {
		return false
	}
	if c.conn != nil {
		applied := c.engine.ApplyPlayerInventoryClick(c.player.ID, &c.cursorItem, uint8(slot), button, shift)
		c.sendPlayerInventoryClick(slot, button, shift)
		return applied
	}
	if shift {
		return c.engine.ApplyPlayerInventoryClick(c.player.ID, &c.cursorItem, uint8(slot), button, true)
	}
	if button == 1 {
		handleSlotLeftClick(&c.cursorItem, &c.player.Inventory.Slots[slot])
	} else {
		handleSlotRightClick(&c.cursorItem, &c.player.Inventory.Slots[slot])
	}
	return true
}

func (c *Client) pickCreativeCatalogItem(item inventory.CreativeItem, button int, shiftClick ...bool) bool {
	if c == nil || (button != 1 && button != 2) {
		return false
	}
	shift := len(shiftClick) > 0 && shiftClick[0]
	stack := inventory.CreativeStackFromItem(item, button)
	if stack.IsEmpty() {
		return false
	}
	if shift {
		if c.player == nil || c.player.Inventory == nil {
			return false
		}
		trial := *c.player.Inventory
		if trial.AddItemStack(stack) == stack.Count {
			return false
		}
	}
	if c.conn != nil {
		sequence := c.networkInventorySequence.Add(1)
		c.creativePickCursor = c.cursorItem
		if err := c.sendPacket(&protocol.CreativeCatalogPickIntentPacket{
			Sequence: sequence,
			ItemID:   item.ID,
			Button:   uint8(button),
			Shift:    shift,
		}); err != nil {
			return false
		}
		c.creativePickSeq = sequence
	}
	if shift {
		c.player.Inventory.AddItemStack(stack)
	} else {
		c.cursorItem = stack
	}
	return true
}

// applyNetworkInventorySnapshots runs on the UI thread so the cursor stack
// stays main-thread owned. If several replies accumulated, only the newest
// authoritative state is needed because the server sends them in TCP order.
func (c *Client) applyNetworkInventorySnapshots() {
	if c == nil || c.networkInventoryUpdates == nil || c.engine == nil || c.player == nil {
		return
	}
	var latest protocol.PlayerInventorySnapshotPacket
	haveSnapshot := false
	for {
		select {
		case snapshot := <-c.networkInventoryUpdates:
			if !haveSnapshot || snapshot.Sequence >= latest.Sequence {
				latest = snapshot
				haveSnapshot = true
			}
		default:
			if !haveSnapshot {
				return
			}
			if c.creativePickSeq != 0 {
				if latest.Sequence < c.creativePickSeq {
					return
				}
				saved, err := world.DecodePlayerSaveData(latest.Data)
				if err != nil {
					log.Printf("[Client] Could not decode creative catalog pick snapshot: %v", err)
					c.networkDisconnected.Store(true)
					return
				}
				var cursor inventory.ItemStack
				for _, stack := range saved.Inventory {
					if stack.Slot == -107 {
						cursor = inventory.ItemStack{
							ItemID: stack.ItemID, Count: stack.Count, Damage: stack.Damage,
							Components: stack.Components, BundleContents: stack.BundleContents,
							BundleContentCount: stack.BundleContentCount,
						}
						break
					}
				}
				// Inventory slots can have newer local edits while this pick is in
				// flight. Reconcile only the cursor to avoid rolling those back.
				if reflect.DeepEqual(c.cursorItem, c.creativePickCursor) {
					c.cursorItem = cursor
				}
				c.creativePickSeq = 0
				c.creativePickCursor = inventory.ItemStack{}
				return
			}
			saved, err := world.DecodePlayerSaveData(latest.Data)
			if err != nil {
				log.Printf("[Client] Could not decode authoritative inventory snapshot: %v", err)
				c.networkDisconnected.Store(true)
				return
			}
			cursor, err := c.engine.ApplyPlayerInventorySnapshot(c.player.ID, saved)
			if err != nil {
				log.Printf("[Client] Could not apply authoritative inventory snapshot: %v", err)
				c.networkDisconnected.Store(true)
				return
			}
			c.cursorItem = cursor
			c.syncPlayerArmorProtection()
			return
		}
	}
}

// applyNetworkItemDrops maps authoritative server IDs onto replica-local IDs,
// keeping any locally predicted drop IDs intact. This first stage only syncs
// spawned entities; movement, pickup and despawn replication remain pending.
func (c *Client) applyNetworkItemDropUpdates() {
	if c == nil || c.networkItemDropUpdates == nil || c.engine == nil {
		return
	}
	for {
		select {
		case update := <-c.networkItemDropUpdates:
			if update.Remove {
				if localID, ok := c.serverDropIDs[update.ID]; ok {
					c.engine.RemoveItemDrop(localID)
					delete(c.serverDropIDs, update.ID)
				}
				continue
			}
			drop, err := sim.DecodeItemDropSnapshot(update.Data)
			if err != nil || drop.ID != update.ID {
				log.Printf("[Client] Ignoring invalid item drop entity %d: %v", update.ID, err)
				continue
			}
			if localID, exists := c.serverDropIDs[update.ID]; exists {
				drop.ID = localID
				c.engine.ApplyItemDropSnapshot(drop)
			} else if localID, ok := c.engine.ApplyRemoteItemDropSnapshot(drop); ok {
				c.serverDropIDs[update.ID] = localID
			}
		default:
			return
		}
	}
}

func (c *Client) networkSendLoop() {
	defer close(c.networkSendDone)
	defer func() {
		if recovered := recover(); recovered != nil {
			msg := fmt.Sprintf("FATAL NETWORK SEND PANIC: %v\n\nStack:\n%s", recovered, debug.Stack())
			log.Print(msg)
			writeCrashLog(msg)
			c.networkDisconnected.Store(true)
			c.stopNetworkSender()
		}
	}()
	for {
		select {
		case <-c.networkSendStop:
			return
		case pkt := <-c.networkSendQueue:
			if err := c.conn.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
				log.Printf("[Client] Failed to set network write deadline: %v", err)
				c.networkDisconnected.Store(true)
				c.stopNetworkSender()
				return
			}
			if err := protocol.SendPacket(c.conn, pkt); err != nil {
				log.Printf("[Client] Network packet write failed: %v", err)
				writeCrashLog(fmt.Sprintf("NETWORK SEND FAILED: %v", err))
				c.networkDisconnected.Store(true)
				c.stopNetworkSender()
				return
			}
			if err := c.conn.SetWriteDeadline(time.Time{}); err != nil {
				log.Printf("[Client] Failed to clear network write deadline: %v", err)
				c.networkDisconnected.Store(true)
				c.stopNetworkSender()
				return
			}
		}
	}
}

// Only the session owner may release connection state. Both workers can
// still enter stopNetworkSender until their completion channels close.
func (c *Client) closeNetworkSession() {
	if c.conn == nil {
		return
	}
	c.stopNetworkSender()
	if c.networkDone != nil {
		<-c.networkDone
	}
	if c.networkSendDone != nil {
		<-c.networkSendDone
	}
	c.conn = nil
	c.networkDone = nil
	c.networkSendDone = nil
	c.networkSendStop = nil
	c.networkSendQueue = nil
	c.networkInventoryUpdates = nil
	c.networkItemDropUpdates = nil
	c.serverDropIDs = nil
	c.networkSendStopOnce = sync.Once{}
	c.networkDisconnected.Store(false)
	c.state = protocol.StateHandshake
	c.remoteMu.Lock()
	clear(c.remotePlayers)
	c.lastRemotePos = sim.Vec3{}
	c.remoteMu.Unlock()
}

func (c *Client) stopNetworkSender() {
	c.networkSendStopOnce.Do(func() {
		if c.networkSendStop != nil {
			close(c.networkSendStop)
		}
		if c.conn != nil {
			_ = c.conn.Close()
		}
	})
}

// checkWaterState examines the player's bounding volume to determine if they are in water,
// and whether they are positioned near the water surface.
func (c *Client) checkWaterState() (inWater bool, atSurface bool) {
	if c.player == nil || c.engine == nil {
		return false, false
	}
	px := c.player.Position.X
	py := c.player.Position.Y
	pz := c.player.Position.Z

	isWater := func(b int32) bool {
		return inventory.IsWaterBlock(b)
	}

	bx := int32(math.Floor(px))
	bz := int32(math.Floor(pz))

	feetY := int32(math.Floor(py + 0.1))
	torsoY := int32(math.Floor(py + 0.8))
	belowY := int32(math.Floor(py - 0.2))
	headY := int32(math.Floor(py + 1.6))

	bFeet := c.engine.GetBlockIfLoaded(bx, feetY, bz)
	bTorso := c.engine.GetBlockIfLoaded(bx, torsoY, bz)
	bBelow := c.engine.GetBlockIfLoaded(bx, belowY, bz)
	bHead := c.engine.GetBlockIfLoaded(bx, headY, bz)

	waterFeet := isWater(bFeet)
	waterTorso := isWater(bTorso)
	waterBelow := isWater(bBelow) && (py-math.Floor(py)) < 0.35

	// Check 4 horizontal corners at feet level
	cornerWater := false
	for _, dx := range []float64{-0.25, 0.25} {
		for _, dz := range []float64{-0.25, 0.25} {
			cb := c.engine.GetBlockIfLoaded(int32(math.Floor(px+dx)), feetY, int32(math.Floor(pz+dz)))
			if isWater(cb) {
				cornerWater = true
				break
			}
		}
		if cornerWater {
			break
		}
	}

	inWater = waterFeet || waterTorso || cornerWater || waterBelow
	atSurface = inWater && !isWater(bHead)
	return inWater, atSurface
}

// PhysicsStep executes one delta-time scaled physics step with authentic Minecraft Java Edition physics.
func (c *Client) PhysicsStep(fwdInput, strafeInput float64, jumpRequested bool, dt float64) {
	if c.player == nil || c.player.Health <= 0 {
		return
	}

	// 0. Creative Flight Handling
	if c.isFlying {
		speed := 9.0
		var fwd, strafe float64
		lenInput := math.Hypot(fwdInput, strafeInput)
		if lenInput > 0 {
			fwd = (fwdInput / lenInput) * speed * dt
			strafe = (strafeInput / lenInput) * speed * dt
		}
		radYaw := c.camera.Yaw * math.Pi / 180.0
		dx := math.Sin(radYaw)*fwd + math.Cos(radYaw)*strafe
		dz := math.Cos(radYaw)*fwd - math.Sin(radYaw)*strafe
		dy := 0.0
		if jumpRequested {
			dy = speed * dt // Fly upward smoothly while holding space
		} else if c.isSneaking {
			dy = -speed * dt // Fly downward
		}
		c.player.Position.X += dx
		c.player.Position.Y += dy
		c.player.Position.Z += dz
		c.player.Velocity = sim.Vec3{X: 0, Y: 0, Z: 0}
		c.player.OnGround = false
		c.camera.X = c.player.Position.X
		c.camera.Y = c.player.Position.Y + 1.62
		c.camera.Z = c.player.Position.Z
		c.EnsureChunksAroundPlayer(c.player.Position.X, c.player.Position.Z, 3)
		return
	}

	// Ladders and vines are climbable surfaces in Java Edition.
	onLadder := false
	if c.engine != nil {
		bx := int32(math.Floor(c.player.Position.X))
		by := int32(math.Floor(c.player.Position.Y))
		bz := int32(math.Floor(c.player.Position.Z))
		onLadder = inventory.IsClimbableBlock(c.engine.GetBlockIfLoaded(bx, by, bz)) || inventory.IsClimbableBlock(c.engine.GetBlockIfLoaded(bx, by+1, bz))
	}

	// 1. Water Detection & Aquatic Physics vs Air Gravity
	inWater, atSurface := c.checkWaterState()

	if onLadder {
		c.player.FallDistance = 0
		if jumpRequested || fwdInput > 0 {
			c.player.Velocity.Y = 3.0
		} else if c.isSneaking {
			c.player.Velocity.Y = 0 // Cling stationary to ladder when sneaking
		} else {
			c.player.Velocity.Y = -2.0 // Slow steady slide down ladder
		}
	} else if inWater {
		c.player.FallDistance = 0 // No fall damage in water
		if jumpRequested {
			// Swimming upward in water: continuous upward propulsion while holding Space
			if atSurface {
				// Surface breach: authentic Minecraft leap out of water onto riverbanks / land
				if c.player.Velocity.Y < 4.5 {
					c.player.Velocity.Y = 6.2
				}
			} else {
				// Submerged: steady continuous swim ascent (~4.2 m/s vanilla equilibrium)
				c.player.Velocity.Y += 24.0 * dt
				if c.player.Velocity.Y > 4.2 {
					c.player.Velocity.Y = 4.2
				}
				if c.player.Velocity.Y < 1.5 {
					c.player.Velocity.Y = 1.5
				}
			}
			c.player.OnGround = false
		} else if c.isSneaking {
			// Fast dive downward in water (Sneak / Shift)
			c.player.Velocity.Y = -4.0
		} else {
			// Gentle sinking drift in water (vanilla water buoyancy)
			c.player.Velocity.Y -= 6.0 * dt
			if c.player.Velocity.Y < -3.0 {
				c.player.Velocity.Y = -3.0
			}
		}
	} else {
		// 2. Air / Land Physics
		// Jumping: Authentic Minecraft initial upward impulse of 8.4 m/s (0.42 blocks/tick * 20)
		if jumpRequested && c.player.OnGround {
			c.player.Velocity.Y = playerJumpVelocity(c.player)
			c.player.OnGround = false
			if c.isSprinting {
				c.player.Exhaustion += 0.2
			} else {
				c.player.Exhaustion += 0.05
			}
		} else {
			// Air Gravity: Authentic Minecraft 32.0 m/s^2 (0.08 blocks/tick^2 * 400), terminal velocity -78.4 m/s
			gravity, terminalVelocity := 32.0, -78.4
			if c.player.Velocity.Y <= 0 && clientEffectIndex(c.player, inventory.EffectSlowFalling) >= 0 {
				gravity, terminalVelocity = 4.0, -2.5
			}
			c.player.Velocity.Y -= gravity * dt
			if c.player.Velocity.Y < terminalVelocity {
				c.player.Velocity.Y = terminalVelocity
			}
		}
	}

	// 3. Horizontal Speeds: Walk 4.317 m/s, Sprint 5.612 m/s, Sneak/Eat 1.295 m/s, Swimming 2.2 m/s, Sprint-Swimming 3.6 m/s
	speed := 4.317
	if inWater {
		if c.isSprinting {
			speed = 3.6
		} else {
			speed = 2.2
		}
	} else if c.isSneaking || c.isEating {
		speed = 1.295
	} else if c.isSprinting {
		speed = 5.612
	}

	var fwd, strafe float64
	lenInput := math.Hypot(fwdInput, strafeInput)
	if lenInput > 0 {
		fwd = (fwdInput / lenInput) * speed * dt
		strafe = (strafeInput / lenInput) * speed * dt
	}

	radYaw := c.camera.Yaw * math.Pi / 180.0
	// Authentic Minecraft forward & right vectors:
	// Forward = (sin(Yaw), 0, cos(Yaw))
	// Right = (cos(Yaw), 0, -sin(Yaw))
	dx := math.Sin(radYaw)*fwd + math.Cos(radYaw)*strafe
	dz := math.Cos(radYaw)*fwd - math.Sin(radYaw)*strafe
	dy := c.player.Velocity.Y * dt

	// Sneak Cliff Edge Safeguard: prevent stepping off ledges when sneaking on ground
	if c.isSneaking && c.player.OnGround {
		checkGroundAt := func(px, pz float64) bool {
			feetY := int32(math.Floor(c.player.Position.Y - 0.5))
			minBX := int32(math.Floor(px - 0.25))
			maxBX := int32(math.Floor(px + 0.25))
			minBZ := int32(math.Floor(pz - 0.25))
			maxBZ := int32(math.Floor(pz + 0.25))
			for bx := minBX; bx <= maxBX; bx++ {
				for bz := minBZ; bz <= maxBZ; bz++ {
					if c.engine.GetBlockIfLoaded(bx, feetY, bz) != 0 {
						return true
					}
				}
			}
			return false
		}
		if !checkGroundAt(c.player.Position.X+dx, c.player.Position.Z) {
			dx = 0
		}
		if !checkGroundAt(c.player.Position.X, c.player.Position.Z+dz) {
			dz = 0
		}
	}

	delta := sim.Vec3{X: dx, Y: dy, Z: dz}
	resolvedPos, onGround, hitCeiling := c.engine.MovePlayerRelativeWithSneakingLoaded(c.player.ID, delta, float32(c.camera.Yaw), float32(c.camera.Pitch), c.isSneaking)

	c.player.OnGround = onGround
	if onGround {
		if !inWater || !jumpRequested {
			c.player.Velocity.Y = 0
		}
	} else if hitCeiling && c.player.Velocity.Y > 0 {
		// Hit ceiling! Stop upward vertical momentum immediately
		c.player.Velocity.Y = 0
	}
	c.player.Position = resolvedPos

	// 4. Update Camera & Bobbing
	c.isMoving = (lenInput > 0)
	if c.isMoving && onGround {
		if c.isSprinting {
			c.player.Exhaustion += float32(0.1 * dt * 5.6)
		}
		c.walkCycle += 10.0 * dt // Authentic Minecraft walk cycle speed

		// Authentic Minecraft Footstep Sound Feedback
		stepInterval := 380 * time.Millisecond
		if c.isSprinting {
			stepInterval = 270 * time.Millisecond
		} else if c.isSneaking {
			stepInterval = 550 * time.Millisecond
		}
		if time.Since(c.lastStepTime) > stepInterval {
			c.lastStepTime = time.Now()
			bx := int32(math.Floor(resolvedPos.X))
			by := int32(math.Floor(resolvedPos.Y - 0.2))
			bz := int32(math.Floor(resolvedPos.Z))
			underBlock := c.engine.GetBlockIfLoaded(bx, by, bz)
			switch underBlock {
			case 1, 4: // Stone, Cobblestone
				sound.PlayHardwareFeedback(sound.SoundBlockStoneStep)
			case 5, 17: // Planks, Log
				sound.PlayHardwareFeedback(sound.SoundBlockWoodStep)
			default: // Grass, Dirt, etc.
				sound.PlayHardwareFeedback(sound.SoundBlockGrassStep)
			}
		}
	} else if onGround {
		c.walkCycle = 0
	}

	bobY := 0.0
	bobX := 0.0
	if onGround && c.isMoving {
		bobY = math.Sin(c.walkCycle) * 0.035
		bobX = math.Cos(c.walkCycle*0.5) * 0.02
	}

	// Dynamic Sneak Eye-Height transition (1.62m walking -> 1.27m sneaking)
	targetEye := 1.62
	if c.isSneaking {
		targetEye = 1.27
	}
	c.currentEyeHeight += (targetEye - c.currentEyeHeight) * math.Min(1.0, dt*14.0)

	eyeX := resolvedPos.X + bobX
	eyeY := resolvedPos.Y + c.currentEyeHeight + bobY
	eyeZ := resolvedPos.Z

	// Dynamic FOV for sprint speed rush feel
	c.targetFov = targetPlayerFOV(c.isUsingSpyglass, c.isSprinting, c.isMoving, onGround)
	c.camera.Fov += (c.targetFov - c.camera.Fov) * math.Min(1.0, dt*8.0)

	// Perspective camera positioning with obstacle raycast clipping (F5)
	lx, ly, lz := c.camera.GetLookVector()
	switch c.perspectiveMode {
	case 1: // Third-person back: 3.5 blocks behind with obstacle raycast clipping
		camDist := 3.5
		ray := sim.Raycast(sim.Vec3{X: eyeX, Y: eyeY, Z: eyeZ}, sim.Vec3{X: -lx, Y: -ly, Z: -lz}, 3.5, func(x, y, z int32) bool {
			return sim.IsSolidBlock(c.engine.GetBlockIfLoaded(x, y, z))
		})
		if ray.Hit {
			camDist = math.Max(0.25, ray.Distance-0.25)
		}
		c.camera.X = eyeX - lx*camDist
		c.camera.Y = eyeY - ly*camDist
		c.camera.Z = eyeZ - lz*camDist
	case 2: // Third-person front: 3.5 blocks in front with obstacle raycast clipping
		camDist := 3.5
		ray := sim.Raycast(sim.Vec3{X: eyeX, Y: eyeY, Z: eyeZ}, sim.Vec3{X: lx, Y: ly, Z: lz}, 3.5, func(x, y, z int32) bool {
			return sim.IsSolidBlock(c.engine.GetBlockIfLoaded(x, y, z))
		})
		if ray.Hit {
			camDist = math.Max(0.25, ray.Distance-0.25)
		}
		c.camera.X = eyeX + lx*camDist
		c.camera.Y = eyeY + ly*camDist
		c.camera.Z = eyeZ + lz*camDist
	default: // First-person
		c.camera.X = eyeX
		c.camera.Y = eyeY
		c.camera.Z = eyeZ
	}

	// Hurt flash & sound detection
	if c.player.Health < c.lastPlayerHealth && c.lastPlayerHealth > 0 {
		sound.PlayHardwareFeedback(sound.SoundPlayerHurt)
		c.hurtFlashTimer = 0.4
	}
	c.lastPlayerHealth = c.player.Health
	if c.hurtFlashTimer > 0 {
		c.hurtFlashTimer -= dt
	}

	// Portal immersion & dimension transition check
	if c.engine != nil {
		bx := int32(math.Floor(resolvedPos.X))
		by := int32(math.Floor(resolvedPos.Y))
		bz := int32(math.Floor(resolvedPos.Z))
		curBlock := c.engine.GetBlockIfLoaded(bx, by, bz)
		headBlock := c.engine.GetBlockIfLoaded(bx, by+1, bz)
		inNetherPortal := (curBlock == 90 || headBlock == 90)
		inEndPortal := (curBlock == 119 || headBlock == 119)

		if inEndPortal {
			if c.currentDim == gen.DimensionEnd {
				c.SwitchDimension(gen.DimensionOverworld)
			} else {
				c.SwitchDimension(gen.DimensionEnd)
			}
		} else if inNetherPortal {
			c.portalStandTime += dt
			if c.portalStandTime >= 1.5 {
				c.portalStandTime = 0
				if c.currentDim == gen.DimensionNether {
					c.SwitchDimension(gen.DimensionOverworld)
				} else {
					c.SwitchDimension(gen.DimensionNether)
				}
			}
		} else {
			c.portalStandTime = math.Max(0, c.portalStandTime-dt*2.0)
		}
	}
	// Stream chunks throttled (only when crossing chunk boundaries or periodically every 120ms)
	pcx := int32(math.Floor(resolvedPos.X / 16.0))
	pcz := int32(math.Floor(resolvedPos.Z / 16.0))
	nowTime := time.Now()
	if pcx != c.lastChunkX || pcz != c.lastChunkZ || nowTime.Sub(c.lastChunkStreamTime) > 120*time.Millisecond {
		c.lastChunkX = pcx
		c.lastChunkZ = pcz
		c.lastChunkStreamTime = nowTime
		c.EnsureChunksAroundPlayer(resolvedPos.X, resolvedPos.Z, 3)
	}

	// Send authoritative position update to multiplayer server
	if c.conn != nil && c.player != nil {
		posPkt := &protocol.PlayerPositionPacket{
			X:        resolvedPos.X,
			Y:        resolvedPos.Y,
			Z:        resolvedPos.Z,
			Yaw:      float32(c.camera.Yaw),
			Pitch:    float32(c.camera.Pitch),
			OnGround: c.player.OnGround,
		}
		if nowTime.Sub(c.lastNetworkPositionSend) >= 50*time.Millisecond {
			c.lastNetworkPositionSend = nowTime
			_ = c.sendPacket(posPkt)
		}
	}
}

func (c *Client) MoveRelative(forward, strafe float64) {
	c.PhysicsStep(forward, strafe, false, 0.05)
	c.publishPlayerSnapshot()
}

func (c *Client) Jump() {
	if c.player == nil {
		return
	}
	inWater, atSurface := c.checkWaterState()
	if inWater {
		if atSurface {
			c.player.Velocity.Y = 6.2
		} else {
			c.player.Velocity.Y = 4.2
		}
		c.player.OnGround = false
	} else if c.player.OnGround {
		c.player.Velocity.Y = 8.4
		c.player.OnGround = false
	}
}

func (c *Client) RotateView(dYaw, dPitch float64) {
	c.camera.Yaw += dYaw
	c.camera.Pitch += dPitch
	if c.camera.Pitch > 89.0 {
		c.camera.Pitch = 89.0
	}
	if c.camera.Pitch < -89.0 {
		c.camera.Pitch = -89.0
	}
}

func (c *Client) UpdateRaycastTarget() {
	if c.player == nil || c.engine == nil {
		c.hasTarget = false
		c.hasTargetedFrame = false
		return
	}
	origin := sim.Vec3{X: c.camera.X, Y: c.camera.Y, Z: c.camera.Z}
	lx, ly, lz := c.camera.GetLookVector()
	dir := sim.Vec3{X: lx, Y: ly, Z: lz}

	getTargetBlock := func(x, y, z int32) int32 {
		b := c.engine.GetBlockIfLoaded(x, y, z)
		if _, _, isFluid := inventory.FluidStateProperties(b); isFluid {
			return 0
		}
		return b
	}

	res := sim.RaycastBlocks(origin, dir, 5.0, getTargetBlock)
	blockDistance := 5.0
	if res.Hit {
		c.hasTarget = true
		c.targetedPos = world.BlockPos{X: res.BlockX, Y: res.BlockY, Z: res.BlockZ}
		c.targetedFace = world.BlockPos{X: res.FaceX, Y: res.FaceY, Z: res.FaceZ}
		c.targetedHitPos = res.HitPos
		blockDistance = origin.DistanceTo(res.HitPos)
	} else {
		c.hasTarget = false
	}
	c.targetedFrame, c.hasTargetedFrame = c.raycastItemFrame(origin, dir, blockDistance)
}

func (c *Client) raycastItemFrame(origin, direction sim.Vec3, maxDistance float64) (sim.ItemFrameEntity, bool) {
	if c == nil || c.engine == nil || maxDistance <= 0 {
		return sim.ItemFrameEntity{}, false
	}
	closest := maxDistance
	var hit sim.ItemFrameEntity
	found := false
	for _, frame := range c.engine.GetItemFrames() {
		center := sim.Vec3{X: float64(frame.Position.X) + .5, Y: float64(frame.Position.Y) + .5, Z: float64(frame.Position.Z) + .5}
		yaw, pitch := itemFrameFacingAngles(frame.Facing)
		yawRad, pitchRad := yaw*math.Pi/180, pitch*math.Pi/180
		sinY, cosY := math.Sin(yawRad), math.Cos(yawRad)
		sinP, cosP := math.Sin(pitchRad), math.Cos(pitchRad)
		normal := sim.Vec3{X: cosP * sinY, Y: -sinP, Z: cosP * cosY}
		denom := direction.X*normal.X + direction.Y*normal.Y + direction.Z*normal.Z
		if denom >= -1e-9 {
			continue
		}
		plane := center.Add(normal.Scale(.025))
		distance := ((plane.X-origin.X)*normal.X + (plane.Y-origin.Y)*normal.Y + (plane.Z-origin.Z)*normal.Z) / denom
		if distance < 0 || distance >= closest {
			continue
		}
		point := origin.Add(direction.Scale(distance)).Sub(plane)
		right := sim.Vec3{X: cosY, Z: -sinY}
		up := sim.Vec3{X: sinY * sinP, Y: cosP, Z: cosY * sinP}
		localX := point.X*right.X + point.Y*right.Y + point.Z*right.Z
		localY := point.X*up.X + point.Y*up.Y + point.Z*up.Z
		if math.Abs(localX) > .47 || math.Abs(localY) > .40 {
			continue
		}
		closest = distance
		hit = frame
		found = true
	}
	return hit, found
}

func (c *Client) UpdateMining(isLeftMouseDown bool, dt float64) {
	if c.player == nil || c.engine == nil || c.player.Inventory == nil {
		return
	}

	// Update block place cooldown
	if c.placeCooldown > 0 {
		c.placeCooldown -= dt
	}
	if c.windChargeCooldown > 0 {
		c.windChargeCooldown = max(0, c.windChargeCooldown-dt)
	}
	if c.iceBallCooldown > 0 {
		c.iceBallCooldown = max(0, c.iceBallCooldown-dt)
	}

	// Update active debris particles
	var activeParticles []render.Particle
	for i := range c.particles {
		p := &c.particles[i]
		p.Life -= dt
		if p.Life > 0 {
			p.X += p.Vx * dt
			p.Y += p.Vy * dt
			p.Z += p.Vz * dt
			if !p.NoGravity {
				p.Vy -= 12.0 * dt // Particle gravity
			}
			activeParticles = append(activeParticles, *p)
		}
	}
	c.particles = activeParticles
	c.updateCampfireSmoke(dt)
	if !isLeftMouseDown {
		c.frameBreakLatch = false
	} else if c.frameBreakLatch {
		return
	}
	if isLeftMouseDown && c.isLocal && c.hasTargetedFrame &&
		c.engine.BreakItemFrame(c.player.ID, c.targetedFrame.Position, c.targetedFrame.Facing) {
		c.frameBreakLatch = true
		c.breakProgress = 0
		c.hasMiningBlock = false
		c.isMining = false
		c.isSwinging = true
		c.swingProgress = 0
		return
	}

	// A spear's primary action is a jab, not block mining. Keep the arm swing
	// animation but clear any block-breaking state while the spear is selected.
	selected := c.player.Inventory.GetSelectedItem()
	if _, isSpear := inventory.GetSpearProperties(selected.ItemID); isSpear {
		c.breakProgress = 0
		c.hasMiningBlock = false
		c.isMining = false
		if !isLeftMouseDown && c.isSwinging {
			c.swingProgress += dt * 4.0
			if c.swingProgress >= 1.0 {
				c.isSwinging = false
				c.swingProgress = 0
			}
		}
		return
	}

	// Arm swing animation decay when not actively mining
	if !isLeftMouseDown {
		c.breakProgress = 0.0
		c.hasMiningBlock = false
		c.isMining = false
		if c.isSwinging {
			c.swingProgress += dt * 4.0
			if c.swingProgress >= 1.0 {
				c.isSwinging = false
				c.swingProgress = 0.0
			}
		}
		return
	}

	// Left click is held down: start or continue swinging arm
	c.isSwinging = true
	c.swingProgress += dt * 4.0 // Authentic rhythmic arm swing (4 swings per second)
	if c.swingProgress >= 1.0 {
		c.swingProgress -= 1.0
	}

	// Mining target resolution with authentic target-lock:
	// If already mining a block, stay locked to it as long as it remains within reach (~5.5 blocks)
	var activePos world.BlockPos
	if c.hasMiningBlock {
		blockPosVec := sim.Vec3{X: float64(c.miningPos.X) + 0.5, Y: float64(c.miningPos.Y) + 0.5, Z: float64(c.miningPos.Z) + 0.5}
		camPosVec := sim.Vec3{X: c.camera.X, Y: c.camera.Y, Z: c.camera.Z}
		dist := camPosVec.DistanceTo(blockPosVec)
		blockID := c.engine.GetBlockIfLoaded(c.miningPos.X, c.miningPos.Y, c.miningPos.Z)
		if dist <= 5.5 && blockID != 0 && blockID != 7 {
			activePos = c.miningPos
		} else {
			c.hasMiningBlock = false
			c.breakProgress = 0.0
		}
	}

	if !c.hasMiningBlock {
		if !c.hasTarget {
			c.breakProgress = 0.0
			c.isMining = false
			return
		}
		blockID := c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)
		if blockID == 0 || blockID == 7 { // Air or Bedrock
			c.breakProgress = 0.0
			c.isMining = false
			return
		}
		activePos = c.targetedPos
		c.miningPos = activePos
		c.hasMiningBlock = true
		c.breakProgress = 0.0
	}

	blockID := c.engine.GetBlockIfLoaded(activePos.X, activePos.Y, activePos.Z)
	if blockID == 0 || blockID == 7 {
		c.breakProgress = 0.0
		c.hasMiningBlock = false
		c.isMining = false
		return
	}

	c.isMining = true
	heldToolID := int32(0)
	heldTool := c.player.Inventory.GetSelectedItem()
	if !heldTool.IsEmpty() {
		heldToolID = heldTool.ItemID
	}

	dps := inventory.CalculateBlockDamagePerSecond(heldToolID, blockID)
	if index := clientEffectIndex(c.player, inventory.EffectConduitPower); index >= 0 {
		dps *= 1 + 0.2*float64(c.player.ActiveEffects[index].Amplifier+1)
	}
	if c.isCreative {
		c.breakProgress = 1.0 // Instant block destruction in Creative Mode
	} else {
		c.breakProgress += dps * dt
	}

	// Periodically emit hitting sounds and small debris particles
	if time.Since(c.lastHitSoundTime) > 220*time.Millisecond {
		c.lastHitSoundTime = time.Now()
		sound.PlayHardwareFeedback("minecraft:block.hit")
		c.spawnBlockDebris(activePos, blockID, 3)
	}

	// Block breaking completion threshold (100% progress)
	if c.breakProgress >= 1.0 {
		minedPos := activePos
		c.engine.BreakBlockWithToolStack(c.player.ID, minedPos, heldTool)
		c.spawnBlockDebris(minedPos, blockID, 24) // Explosion of particles
		sound.PlayHardwareFeedback(sound.GetBlockBreakSound(blockID))

		c.breakProgress = 0.0
		c.hasMiningBlock = false
		c.isMining = false
		c.RebuildAffectedMeshes(minedPos)
	}
}

func (c *Client) updateCampfireSmoke(dt float64) {
	if c == nil || c.engine == nil || c.player == nil {
		return
	}
	c.campfireSmokeTimer -= dt
	if c.campfireSmokeTimer > 0 {
		return
	}
	c.campfireSmokeTimer = .18
	for _, campfire := range c.engine.LoadedCampfiresNear(c.player.Position.X, c.player.Position.Y, c.player.Position.Z, 20) {
		base := campfire.Position
		life, riseSpeed := 2.6+randFloat()*.4, 3.2+randFloat()*.5
		if campfire.SignalFire {
			life, riseSpeed = 4.7+randFloat()*.6, 4.5+randFloat()*.6
		}
		shade := uint32(0x73 + randFloat()*0x24)
		if campfire.ItemID == inventory.ItemSoulCampfire {
			c.particles = append(c.particles, render.Particle{
				X:  float64(base.X) + .5 + (randFloat()-.5)*.18,
				Y:  float64(base.Y) + .72,
				Z:  float64(base.Z) + .5 + (randFloat()-.5)*.18,
				Vx: (randFloat() - .5) * .18, Vy: riseSpeed, Vz: (randFloat() - .5) * .18,
				Color: 0x60889CAD, Life: life, MaxLife: life,
				NoGravity: true, Translucent: true,
			})
			continue
		}
		c.particles = append(c.particles, render.Particle{
			X:  float64(base.X) + .5 + (randFloat()-.5)*.18,
			Y:  float64(base.Y) + .72,
			Z:  float64(base.Z) + .5 + (randFloat()-.5)*.18,
			Vx: (randFloat() - .5) * .18, Vy: riseSpeed, Vz: (randFloat() - .5) * .18,
			Color: 0x60808080 | shade<<16 | shade<<8 | shade, Life: life, MaxLife: life,
			NoGravity: true, Translucent: true,
		})
	}
}

func (c *Client) spawnBlockDebris(pos world.BlockPos, blockID int32, count int) {
	col := render.SampleBlockColor(blockID, 2, 0.5, 0.5, 1.0)
	for i := 0; i < count; i++ {
		rx := (randFloat() - 0.5) * 0.8
		ry := (randFloat() - 0.5) * 0.8
		rz := (randFloat() - 0.5) * 0.8
		vx := (randFloat() - 0.5) * 3.5
		vy := randFloat()*3.0 + 1.2
		vz := (randFloat() - 0.5) * 3.5
		c.particles = append(c.particles, render.Particle{
			X:       float64(pos.X) + 0.5 + rx,
			Y:       float64(pos.Y) + 0.5 + ry,
			Z:       float64(pos.Z) + 0.5 + rz,
			Vx:      vx,
			Vy:      vy,
			Vz:      vz,
			Color:   col,
			Life:    0.4 + randFloat()*0.3,
			MaxLife: 0.7,
		})
	}
}

func randFloat() float64 {
	var b [1]byte
	rand.Read(b[:])
	return float64(b[0]) / 255.0
}

// AddChatMessage appends a new message to the client's in-game chat history.
func (c *Client) AddChatMessage(text string) {
	c.chatMessages = append(c.chatMessages, render.ChatMessage{
		Text:      text,
		Timestamp: time.Now(),
	})
	if len(c.chatMessages) > 50 {
		c.chatMessages = c.chatMessages[len(c.chatMessages)-50:]
	}
}

func (c *Client) UnlockAdvancement(id, title string) {
	if c.advancements == nil {
		c.advancements = make(map[string]bool)
	}
	if c.advancements[id] {
		return
	}
	c.advancements[id] = true
	if err := c.saveAdvancements(); err != nil {
		log.Printf("[Client] Failed to save advancement %q: %v", id, err)
	}
	iconItemID := int32(0)
	for _, node := range c.advancementNodes() {
		if node.ID == id {
			iconItemID = node.IconItemID
			if node.Title != "" {
				title = node.Title
			}
			break
		}
	}
	// Catalog names are versioned with the tree and stay correct even when an
	// older gameplay trigger still passes its historical toast label.
	c.AddChatMessage("[进度已达成] " + title)
	c.enqueueAdvancementToast(advancementToast{title: title, iconItemID: iconItemID})
}

func (c *Client) advancementProgressPath() string {
	if c == nil || c.currentWorldDir == "" {
		return ""
	}
	return filepath.Join(c.currentWorldDir, "advancements.json")
}

func (c *Client) loadAdvancements() error {
	path := c.advancementProgressPath()
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var stored map[string]bool
	if err := json.Unmarshal(data, &stored); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	known := make(map[string]struct{})
	for _, node := range c.advancementNodes() {
		known[node.ID] = struct{}{}
	}
	if c.advancements == nil {
		c.advancements = make(map[string]bool)
	}
	for id, unlocked := range stored {
		if _, ok := known[id]; (ok || isBalancedDietCriterionID(id)) && unlocked {
			c.advancements[id] = true
		}
	}
	return nil
}

func isBalancedDietCriterionID(id string) bool {
	for _, itemID := range balancedDietFoodIDs() {
		if id == balancedDietCriterionID(itemID) {
			return true
		}
	}
	return false
}

func (c *Client) saveAdvancements() error {
	path := c.advancementProgressPath()
	if path == "" {
		return nil
	}
	progress := make(map[string]bool, len(c.advancements))
	for id, unlocked := range c.advancements {
		if unlocked {
			progress[id] = true
		}
	}
	data, err := json.MarshalIndent(progress, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(c.currentWorldDir, ".advancements-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	return nil
}

func (c *Client) enqueueAdvancementToast(toast advancementToast) {
	if c.advancementToast == nil {
		toast.startedAt = time.Now()
		c.advancementToast = &toast
		return
	}
	c.advancementToastQueue = append(c.advancementToastQueue, toast)
}

func (c *Client) currentAdvancementToast(now time.Time) *advancementToast {
	if c.advancementToast == nil && len(c.advancementToastQueue) > 0 {
		toast := c.advancementToastQueue[0]
		c.advancementToastQueue = c.advancementToastQueue[1:]
		toast.startedAt = now
		c.advancementToast = &toast
	}
	if c.advancementToast != nil && now.Sub(c.advancementToast.startedAt) >= 5*time.Second {
		c.advancementToast = nil
		if len(c.advancementToastQueue) > 0 {
			toast := c.advancementToastQueue[0]
			c.advancementToastQueue = c.advancementToastQueue[1:]
			toast.startedAt = now
			c.advancementToast = &toast
		}
	}
	return c.advancementToast
}

func (c *Client) recordKilledMob(mobType sim.MobType) {
	if mobType < sim.MobZombie || (mobType > sim.MobBee && mobType != sim.MobFrostbite && mobType != sim.MobSulfurCube) {
		return
	}
	c.UnlockAdvancement("minecraft:adventure/root", "冒险")
	if mobCountsForMonsterHunter(mobType) {
		c.UnlockAdvancement("minecraft:adventure/kill_a_mob", "怪物猎人")
	}
}

func (c *Client) recordKilledMobAt(mobType sim.MobType, position sim.Vec3) {
	if c == nil || c.engine == nil || mobType < sim.MobZombie ||
		(mobType > sim.MobBee && mobType != sim.MobFrostbite && mobType != sim.MobSulfurCube) {
		return
	}
	c.recordKilledMob(mobType)
	if c.engine.MobKilledNearSculkCatalyst(position) {
		c.UnlockAdvancement("minecraft:adventure/kill_mob_near_sculk_catalyst", "它蔓延了")
	}
}

func mobCountsForMonsterHunter(mobType sim.MobType) bool {
	switch mobType {
	case sim.MobZombie, sim.MobSkeleton, sim.MobCreeper, sim.MobEnderman,
		sim.MobSpider, sim.MobSilverfish, sim.MobStray, sim.MobHusk,
		sim.MobZombieVillager, sim.MobCaveSpider, sim.MobSlime:
		return true
	case sim.MobFrostbite:
		return true
	default:
		return false
	}
}

func (c *Client) recordBedSleep(itemID int32) {
	if !inventory.IsColoredBedItem(itemID) {
		return
	}
	c.UnlockAdvancement("minecraft:adventure/root", "冒险")
	c.UnlockAdvancement("minecraft:adventure/sleep_in_bed", "甜蜜的梦")
}

func (c *Client) recordCropPlanted(itemID int32) {
	c.UnlockAdvancement("minecraft:husbandry/plant_seed", "一粒种子")
	if itemID == inventory.ItemTorchflowerSeeds || itemID == inventory.ItemPitcherPod {
		c.UnlockAdvancement("minecraft:husbandry/plant_any_sniffer_seed", "种下往昔")
	}
}

func balancedDietCriterionID(itemID int32) string {
	return "minecraft-go:husbandry/balanced_diet/" + strconv.FormatInt(int64(itemID), 10)
}

func balancedDietFoodIDs() []int32 {
	// Vanilla's balanced_diet advancement checks these exact 40 items. Do not
	// derive this from FoodRegistry: that would unlock it early when an item is
	// still missing from the local item catalog, or count future custom foods.
	ids := []int32{
		inventory.ItemApple,
		inventory.ItemBakedPotato,
		inventory.ItemBeetroot,
		inventory.ItemBeetrootSoup,
		inventory.ItemBread,
		inventory.ItemCarrot,
		inventory.ItemChorusFruit,
		inventory.ItemCookedChicken,
		inventory.ItemCookedCod,
		inventory.ItemCookedMutton,
		inventory.ItemCookedPorkchop,
		inventory.ItemCookedRabbit,
		inventory.ItemCookedSalmon,
		inventory.ItemCookie,
		inventory.ItemDriedKelp,
		inventory.ItemEnchantedGoldenApple,
		inventory.ItemGlowBerries,
		inventory.ItemGoldenApple,
		inventory.ItemGoldenCarrot,
		inventory.ItemHoneyBottle,
		inventory.ItemMelonSlice,
		inventory.ItemMushroomStew,
		inventory.ItemPoisonousPotato,
		inventory.ItemPotato,
		inventory.ItemPufferfish,
		inventory.ItemPumpkinPie,
		inventory.ItemRabbitStew,
		inventory.ItemRawBeef,
		inventory.ItemRawChicken,
		inventory.ItemCod,
		inventory.ItemRawMutton,
		inventory.ItemRawPorkchop,
		inventory.ItemRabbit,
		inventory.ItemSalmon,
		inventory.ItemRottenFlesh,
		inventory.ItemSpiderEye,
		inventory.ItemSteak,
		inventory.ItemSuspiciousStew,
		inventory.ItemSweetBerries,
		inventory.ItemTropicalFish,
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func (c *Client) recordFoodEaten(itemID int32) {
	if _, consumable := inventory.FoodRegistry[itemID]; consumable {
		c.UnlockAdvancement("minecraft:husbandry/root", "世界充满朋友和食物")
	}
	if !slices.Contains(balancedDietFoodIDs(), itemID) {
		return
	}
	if c.advancements == nil {
		c.advancements = make(map[string]bool)
	}
	criterionID := balancedDietCriterionID(itemID)
	if !c.advancements[criterionID] {
		c.advancements[criterionID] = true
		if err := c.saveAdvancements(); err != nil {
			log.Printf("[Client] Failed to save advancement criterion for item %d: %v", itemID, err)
		}
	}
	for _, requiredID := range balancedDietFoodIDs() {
		if !c.advancements[balancedDietCriterionID(requiredID)] {
			return
		}
	}
	c.UnlockAdvancement("minecraft:husbandry/balanced_diet", "均衡饮食")
}

func (c *Client) advancementIDs() []string {
	ids := make([]string, 0, len(c.advancements))
	for id := range c.advancements {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// closeAdvancementsGUI returns to the pause menu when the advancements screen
// was opened from there, without resuming the world simulation.
func (c *Client) closeAdvancementsGUI() {
	if c == nil {
		return
	}
	c.showAdvancementsGUI = false
	if c.advancementsFromPause {
		c.showPauseMenu = true
		c.advancementsFromPause = false
	}
}

func (c *Client) closeOptionsScreen() {
	if c == nil {
		return
	}
	if c.optionsFromPause {
		c.screenState = ScreenPlaying
		c.showPauseMenu = true
		c.optionsFromPause = false
		return
	}
	c.screenState = ScreenTitle
}

func (c *Client) publishPlayerSnapshot() {
	if c.engine == nil || c.player == nil {
		return
	}
	mode := 0
	if c.isCreative {
		mode = 1
	}
	c.engine.UpdateClientPlayerSnapshot(c.player.ID, c.player.Position, mode)
}

// AdvanceSimulation runs client-owned world simulation on the render thread.
// Keeping entity ticks and rendering on one thread avoids races on mutable world state.
func (c *Client) AdvanceSimulation(dt float64) {
	if c.engine == nil || c.screenState != ScreenPlaying || dt <= 0 || math.IsNaN(dt) || math.IsInf(dt, 0) || c.simulationTickFailed.Load() {
		return
	}
	// Never let a stale or malformed frame delta turn recovery into an
	// unbounded catch-up loop. The graphical loop normally caps dt at 50 ms;
	// this guard also protects other callers and keeps resume/debug pauses finite.
	const maxSimulationCatchUp = 0.25
	if dt > maxSimulationCatchUp {
		dt = maxSimulationCatchUp
	}
	c.tickAccumulator += dt
	const tickDuration = 0.05
	for c.tickAccumulator >= tickDuration {
		if !c.runSimulationTick(c.engine.Tick) {
			c.tickAccumulator = 0
			return
		}
		c.tickAccumulator -= tickDuration
	}
}

func (c *Client) runSimulationTick(tick func()) bool {
	if c == nil || c.simulationTickFailed.Load() {
		return false
	}
	if err := runClientTaskWithPanicLog("singleplayer simulation tick", tick); err != nil {
		c.simulationTickFailed.Store(true)
		c.showPauseMenu = true
		if c.wndRef != nil {
			c.wndRef.SetMouseCaptured(false)
		}
		if c.engine != nil {
			c.engine.SetPaused(true)
		}
		return false
	}
	return true
}

func (c *Client) advancementNodes() []render.AdvancementNode {
	return advancementNodesForClient(c.advancements)

}

// ExecuteCommand parses and executes in-game commands or sends player chat.
func (c *Client) ExecuteCommand(input string) {
	input = strings.TrimSpace(input)
	if input == "" {
		return
	}

	if !strings.HasPrefix(input, "/") {
		// Normal player chat
		c.AddChatMessage("<" + c.username + "> " + input)
		return
	}
	if !c.allowCommands {
		c.AddChatMessage("此世界未启用命令")
		return
	}

	parts := strings.Fields(input)
	cmd := strings.ToLower(parts[0])

	switch cmd {
	case "/help":
		c.AddChatMessage("Commands: /gamemode <c|s>, /fly, /time set <day|noon|night|midnight>, /give <item> [n], /tp <x> <y> <z>, /clear")

	case "/gamemode":
		if len(parts) < 2 {
			c.AddChatMessage("Usage: /gamemode <creative|survival|c|s|1|0>")
			return
		}
		mode := strings.ToLower(parts[1])
		if mode == "creative" || mode == "c" || mode == "1" {
			c.isCreative = true
			c.AddChatMessage("[GameMode] Set own game mode to Creative Mode")
		} else if mode == "survival" || mode == "s" || mode == "0" {
			c.isCreative = false
			c.isFlying = false
			c.AddChatMessage("[GameMode] Set own game mode to Survival Mode")
		} else {
			c.AddChatMessage("Unknown game mode: " + parts[1])
		}

	case "/fly":
		if !c.isCreative {
			c.isCreative = true
		}
		c.isFlying = !c.isFlying
		if c.isFlying {
			c.AddChatMessage("[Flight] Creative flight enabled (Space=Up, Shift=Down)")
		} else {
			c.AddChatMessage("[Flight] Creative flight disabled")
		}

	case "/time":
		if len(parts) >= 3 && strings.ToLower(parts[1]) == "set" {
			val := strings.ToLower(parts[2])
			if c.engine != nil {
				switch val {
				case "day":
					c.engine.SetWorldTime(1000)
					c.AddChatMessage("[Time] Set the time to 1000 (Day)")
				case "noon":
					c.engine.SetWorldTime(6000)
					c.AddChatMessage("[Time] Set the time to 6000 (Noon)")
				case "sunset":
					c.engine.SetWorldTime(12000)
					c.AddChatMessage("[Time] Set the time to 12000 (Sunset)")
				case "night":
					c.engine.SetWorldTime(13000)
					c.AddChatMessage("[Time] Set the time to 13000 (Night)")
				case "midnight":
					c.engine.SetWorldTime(18000)
					c.AddChatMessage("[Time] Set the time to 18000 (Midnight)")
				default:
					if t, err := strconv.ParseInt(val, 10, 64); err == nil {
						c.engine.SetWorldTime(t)
						c.AddChatMessage(fmt.Sprintf("[Time] Set the time to %d", t))
					} else {
						c.AddChatMessage("Usage: /time set <day|noon|sunset|night|midnight|<ticks>>")
					}
				}
			}
			return
		} else {
			c.AddChatMessage("Usage: /time set <day|noon|sunset|night|midnight|<ticks>>")
		}

	case "/give":
		if len(parts) < 2 {
			c.AddChatMessage("Usage: /give <item> [count]")
			return
		}
		itemStr := strings.ToLower(parts[1])
		count := 1
		if len(parts) >= 3 {
			if n, err := strconv.Atoi(parts[2]); err == nil && n > 0 {
				count = n
			}
		}

		var itemID int32
		switch itemStr {
		case "stone":
			itemID = 1
		case "grass", "grass_block":
			itemID = 2
		case "dirt":
			itemID = 3
		case "cobblestone", "cobble":
			itemID = 4
		case "planks", "wood_planks", "oak_planks":
			itemID = 5
		case "log", "oak_log", "wood":
			itemID = 17
		case "leaves", "oak_leaves":
			itemID = 18
		case "diamond":
			itemID = 264
		case "iron", "iron_ingot":
			itemID = 265
		case "gold", "gold_ingot":
			itemID = 266
		case "apple":
			itemID = inventory.ItemApple
		case "bread":
			itemID = inventory.ItemBread
		case "porkchop", "cooked_porkchop":
			itemID = inventory.ItemCookedPorkchop
		case "beef", "cooked_beef", "steak":
			itemID = inventory.ItemSteak
		case "pickaxe", "diamond_pickaxe":
			itemID = inventory.ItemDiamondPickaxe
		case "sword", "diamond_sword":
			itemID = 276
		case "crafting_table", "workbench":
			itemID = 58
		case "furnace":
			itemID = 61
		default:
			if id, err := strconv.ParseInt(itemStr, 10, 32); err == nil && id > 0 {
				itemID = int32(id)
			} else {
				c.AddChatMessage("Unknown item: " + itemStr)
				return
			}
		}

		if c.player != nil && c.player.Inventory != nil {
			remaining := c.player.Inventory.AddItem(itemID, count)
			inserted := count - remaining
			if inserted > 0 {
				c.AddChatMessage(fmt.Sprintf("[Give] Gave %d [%s] to %s", inserted, itemStr, c.username))
				sound.PlayHardwareFeedback("minecraft:item.pickup")
			}
			if remaining > 0 {
				c.AddChatMessage(fmt.Sprintf("[Give] Inventory full; %d [%s] did not fit", remaining, itemStr))
			}
		}

	case "/tp":
		if len(parts) < 4 {
			c.AddChatMessage("Usage: /tp <x> <y> <z>")
			return
		}
		x, err1 := strconv.ParseFloat(parts[1], 64)
		y, err2 := strconv.ParseFloat(parts[2], 64)
		z, err3 := strconv.ParseFloat(parts[3], 64)
		if err1 == nil && err2 == nil && err3 == nil && c.player != nil && c.camera != nil &&
			validSavedPlayerPosition(sim.Vec3{X: x, Y: y, Z: z}) {
			c.player.Position = sim.Vec3{X: x, Y: y, Z: z}
			c.camera.X = x
			c.camera.Y = y + 1.62
			c.camera.Z = z
			c.publishPlayerSnapshot()
			c.EnsureChunksAroundPlayer(x, z, 3)
			c.AddChatMessage(fmt.Sprintf("[Teleport] Teleported %s to (%.1f, %.1f, %.1f)", c.username, x, y, z))
		} else {
			c.AddChatMessage("Invalid teleport coordinates")
		}

	case "/dimension":
		if len(parts) < 2 {
			c.AddChatMessage("Usage: /dimension <overworld|nether|end>")
			return
		}
		target := strings.ToLower(parts[1])
		switch target {
		case "overworld", "0":
			c.SwitchDimension(gen.DimensionOverworld)
		case "nether", "1":
			c.SwitchDimension(gen.DimensionNether)
		case "end", "2":
			c.SwitchDimension(gen.DimensionEnd)
		default:
			c.AddChatMessage("Unknown dimension: " + parts[1])
		}

	case "/kill":
		if len(parts) >= 2 && (parts[1] == "@e[type=ender_dragon]" || parts[1] == "dragon") {
			if c.engine != nil && c.engine.GetEnderDragon() != nil {
				c.engine.DamageEnderDragon(200.0)
				c.AddChatMessage("[Kill] Slew Ender Dragon!")
				if dragon := c.engine.GetEnderDragon(); dragon != nil && !dragon.IsAlive {
					c.UnlockAdvancement("minecraft:end/kill_dragon", "解放末地")
				}
			}
			return
		}
		if c.player != nil {
			c.engine.DamagePlayer(c.player.ID, 100.0, "command")
			c.AddChatMessage("[Kill] Ouch! That looks like it hurt.")
		}

	case "/clear":
		if c.player != nil && c.player.Inventory != nil {
			for i := range c.player.Inventory.Slots {
				c.player.Inventory.Slots[i] = inventory.ItemStack{}
			}
			c.AddChatMessage("[Inventory] Cleared player inventory")
		}

	default:
		c.AddChatMessage("Unknown command. Type /help for help.")
	}
}

func (c *Client) blockTargetChunkLoaded() bool {
	if c == nil || c.engine == nil || !c.hasTarget {
		return false
	}
	chunkPos := c.targetedPos.ToChunkPos()
	return c.engine.IsChunkLoadedInDimension(c.engine.GetDimension(), chunkPos)
}

// blockNeighborhoodLoaded prevents client-side block actions from falling
// through simulation APIs that lazily read adjacent chunks from disk.
func (c *Client) blockNeighborhoodLoaded(pos world.BlockPos) bool {
	if c == nil || c.engine == nil {
		return false
	}
	dimension := c.engine.GetDimension()
	center := pos.ToChunkPos()
	for dx := int32(-1); dx <= 1; dx++ {
		for dz := int32(-1); dz <= 1; dz++ {
			if !c.engine.IsChunkLoadedInDimension(dimension, world.ChunkPos{X: center.X + dx, Z: center.Z + dz}) {
				return false
			}
		}
	}
	return true
}

func (c *Client) MineTargetedBlock() (int32, bool) {
	if !c.blockTargetChunkLoaded() || !c.blockNeighborhoodLoaded(c.targetedPos) || c.player == nil || c.player.Inventory == nil {
		return 0, false
	}
	heldTool := c.player.Inventory.GetSelectedItem()
	targetPos := c.targetedPos
	blockID := c.engine.GetBlockIfLoaded(targetPos.X, targetPos.Y, targetPos.Z)
	drop, _ := c.engine.BreakBlockWithToolStack(c.player.ID, targetPos, heldTool)
	broken := c.engine.GetBlockIfLoaded(targetPos.X, targetPos.Y, targetPos.Z) != blockID
	c.spawnBlockDebris(targetPos, blockID, 20)
	sound.PlayHardwareFeedback(sound.GetBlockBreakSound(blockID))
	c.RebuildAffectedMeshes(targetPos)
	if broken && c.conn != nil {
		_ = c.sendPacket(&protocol.BlockBreakIntentPacket{X: targetPos.X, Y: targetPos.Y, Z: targetPos.Z})
	}
	return drop, broken
}

func (c *Client) PlaceBlockInFront() bool {
	if !c.blockTargetChunkLoaded() || c.player == nil || c.player.Inventory == nil {
		return false
	}
	selected := c.player.Inventory.GetSelectedItem()
	if selected.IsEmpty() {
		return false
	}
	if selected.ItemID == inventory.ItemArmorStand {
		return c.placeArmorStandInFront()
	}
	if selected.ItemID == inventory.ItemFrame || selected.ItemID == inventory.ItemGlowItemFrame {
		return c.placeItemFrameInFront()
	}
	if selected.ItemID == inventory.ItemPainting {
		return c.placePaintingInFront()
	}
	if !inventory.IsPlaceableBlock(selected.ItemID) {
		return false
	}

	origin := sim.Vec3{X: c.camera.X, Y: c.camera.Y, Z: c.camera.Z}
	lx, ly, lz := c.camera.GetLookVector()
	dir := sim.Vec3{X: lx, Y: ly, Z: lz}

	getTargetBlock := func(x, y, z int32) int32 {
		b := c.engine.GetBlockIfLoaded(x, y, z)
		if _, _, isFluid := inventory.FluidStateProperties(b); isFluid && selected.ItemID != inventory.ItemFrogspawn && selected.ItemID != inventory.ItemBarrel {
			return 0
		}
		return b
	}
	res := sim.RaycastBlocks(origin, dir, 5.0, getTargetBlock)
	if !res.Hit {
		return false
	}

	hitBlockID := c.engine.GetBlockIfLoaded(res.BlockX, res.BlockY, res.BlockZ)
	var targetPos world.BlockPos
	placeFaceX, placeFaceY, placeFaceZ := res.FaceX, res.FaceY, res.FaceZ
	placedBlockID := selected.ItemID
	if state := inventory.PistonPlacementState(selected.ItemID, c.camera.Yaw, c.camera.Pitch); state != 0 {
		placedBlockID = state
	}
	if state := inventory.ObserverPlacementState(c.camera.Yaw, c.camera.Pitch); selected.ItemID == inventory.ItemObserver && state != 0 {
		placedBlockID = state
	}
	if state := inventory.DispenserPlacementState(c.camera.Yaw, c.camera.Pitch); selected.ItemID == inventory.ItemDispenser && state != 0 {
		placedBlockID = state
	}
	if state := inventory.CrafterPlacementState(c.camera.Yaw, c.camera.Pitch); selected.ItemID == inventory.ItemCrafter && state != 0 {
		placedBlockID = state
	}
	if furnaceState, ok := inventory.FurnacePlacementState(selected.ItemID, c.camera.Yaw); ok {
		placedBlockID = furnaceState
	}
	if selected.ItemID == inventory.ItemLectern {
		placedBlockID = inventory.LecternPlacementState(c.camera.Yaw)
	}
	if selected.ItemID == inventory.ItemHopper {
		placedBlockID = inventory.HopperPlacementState(res.FaceX, res.FaceY, res.FaceZ)
	}
	if selected.ItemID == inventory.ItemBarrel {
		placedBlockID = inventory.BarrelPlacementState(res.FaceX, res.FaceY, res.FaceZ, c.camera.Yaw)
		if placedBlockID == 0 {
			return false
		}
		facing, _, _ := inventory.BarrelStateProperties(placedBlockID)
		placedBlockID = inventory.BarrelBlockState(facing, false, inventory.IsWaterBlock(hitBlockID))
	}
	if selected.ItemID == inventory.ItemEnderChest {
		placedBlockID = inventory.EnderChestPlacementState(c.camera.Yaw, inventory.IsWaterBlock(hitBlockID))
	}
	if inventory.IsCopperChestItem(selected.ItemID) {
		placedBlockID = inventory.CopperChestPlacementState(selected.ItemID, c.camera.Yaw, inventory.IsWaterBlock(hitBlockID))
		if placedBlockID == 0 {
			return false
		}
	}
	if selected.ItemID == inventory.ItemBell {
		placedBlockID = inventory.BellPlacementState(res.FaceX, res.FaceY, res.FaceZ, c.camera.Yaw)
		if placedBlockID == 0 {
			return false
		}
	}
	if _, isSkull := inventory.SkullDefinitionByItem(selected.ItemID); isSkull {
		state, ok := inventory.SkullPlacementState(selected.ItemID, res.FaceX, res.FaceY, res.FaceZ, c.camera.Yaw)
		if !ok {
			return false
		}
		placedBlockID = state
	}
	if _, isStatue := inventory.CopperGolemStatueDefinitionByItem(selected.ItemID); isStatue {
		state, ok := inventory.CopperGolemStatuePlacementState(selected.ItemID, res.FaceY, c.camera.Yaw)
		if !ok {
			return false
		}
		placedBlockID = state
	}
	if inventory.IsWoodShelfItem(selected.ItemID) {
		placedBlockID = inventory.WoodShelfPlacementState(selected.ItemID, c.camera.Yaw)
	}
	if inventory.IsAmethystBudItem(selected.ItemID) {
		if state, ok := inventory.AmethystBudPlacementState(selected.ItemID, res.FaceX, res.FaceY, res.FaceZ, false); ok {
			placedBlockID = state
		}
	}
	if state, ok := inventory.IceCrystalPlacementState(res.FaceX, res.FaceY, res.FaceZ); selected.ItemID == inventory.ItemIceCrystal && ok {
		placedBlockID = state
	}
	localHitY := res.HitPos.Y - math.Floor(res.HitPos.Y)
	mergeSlab := false
	stackCandle := false
	stackSnow := false
	placeFrogspawn := selected.ItemID == inventory.ItemFrogspawn
	if placeFrogspawn && (res.FaceY != 1 || !inventory.IsWaterBlock(hitBlockID)) {
		return false
	}
	if itemID, count, _, isCandle := inventory.CandleStateProperties(hitBlockID); isCandle && itemID == selected.ItemID && count < 4 {
		targetPos = world.BlockPos{X: res.BlockX, Y: res.BlockY, Z: res.BlockZ}
		stackCandle = true
	}
	if slabState, isSlab := inventory.SlabPlacementState(selected.ItemID, res.FaceY, localHitY); isSlab {
		placedBlockID = slabState
		if doubleState, merge := inventory.SlabMergeState(hitBlockID, selected.ItemID, res.FaceY, localHitY); merge {
			targetPos = world.BlockPos{X: res.BlockX, Y: res.BlockY, Z: res.BlockZ}
			placedBlockID = doubleState
			mergeSlab = true
		}
	}
	if stairState, isStair := inventory.StairPlacementState(selected.ItemID, c.camera.Yaw, res.FaceY, localHitY); isStair {
		placedBlockID = stairState
	}
	if gateState, isGate := inventory.FenceGatePlacementState(selected.ItemID, c.camera.Yaw); isGate {
		placedBlockID = gateState
	}
	if doorState, isDoor := inventory.WoodDoorPlacementState(selected.ItemID, c.camera.Yaw); isDoor {
		placedBlockID = doorState
	}
	if trapdoorState, isTrapdoor := inventory.WoodTrapdoorPlacementState(selected.ItemID, c.camera.Yaw, res.FaceY, localHitY); isTrapdoor {
		placedBlockID = trapdoorState
	}
	if inventory.IsIronTrapdoorItem(selected.ItemID) {
		placedBlockID = inventory.IronTrapdoorPlacementState(c.camera.Yaw, res.FaceY, localHitY)
	}
	if chainState, isChain := inventory.IronChainPlacementState(selected.ItemID, res.FaceX, res.FaceY, res.FaceZ); isChain {
		placedBlockID = chainState
	}
	if chainState, isChain := inventory.CopperChainPlacementState(selected.ItemID, res.FaceX, res.FaceY, res.FaceZ); isChain {
		placedBlockID = chainState
	}
	if rodState, isEndRod := inventory.EndRodPlacementState(selected.ItemID, res.FaceX, res.FaceY, res.FaceZ); isEndRod {
		placedBlockID = rodState
	}
	if rodState, isLightningRod := inventory.LightningRodPlacementState(selected.ItemID, res.FaceX, res.FaceY, res.FaceZ); isLightningRod {
		placedBlockID = rodState
	}
	if inventory.IsGlowLichenItem(selected.ItemID) {
		if face, valid := inventory.GlowLichenPlacementFace(res.FaceX, res.FaceY, res.FaceZ); valid {
			placedBlockID = inventory.GlowLichenBlockState(face, false)
		}
	}
	if selected.ItemID == inventory.ItemSculkVein {
		if face, valid := inventory.SculkVeinPlacementFace(res.FaceX, res.FaceY, res.FaceZ); valid {
			placedBlockID = inventory.SculkVeinBlockState(face, false)
		}
	}
	if selected.ItemID == inventory.ItemSnowLayer {
		placedBlockID = inventory.SnowLayerBlockState(1)
		if inventory.IsSnowLayerBlock(hitBlockID) && res.FaceY > 0 {
			targetPos = world.BlockPos{X: res.BlockX, Y: res.BlockY, Z: res.BlockZ}
			stackSnow = true
		}
	}
	if inventory.IsVineItem(selected.ItemID) {
		if face, valid := inventory.VinePlacementFace(res.FaceX, res.FaceY, res.FaceZ); valid {
			placedBlockID = inventory.VineBlockState(face)
		}
	}
	if inventory.IsPressurePlateItem(selected.ItemID) {
		if res.FaceY != 1 {
			return false
		}
		placedBlockID, _ = inventory.PressurePlatePlacementState(selected.ItemID)
	}
	if buttonState, isButton := inventory.ButtonPlacementState(selected.ItemID, res.FaceX, res.FaceY, res.FaceZ); isButton {
		placedBlockID = buttonState
	}
	if selected.ItemID == inventory.ItemLever {
		placedBlockID = inventory.LeverPlacementState(res.FaceX, res.FaceY, res.FaceZ, c.camera.Yaw)
	}
	if selected.ItemID == inventory.ItemRepeater {
		if res.FaceY != 1 {
			return false
		}
		placedBlockID = inventory.RepeaterPlacementState(c.camera.Yaw)
	}
	if selected.ItemID == inventory.ItemComparator {
		if res.FaceY != 1 {
			return false
		}
		placedBlockID = inventory.ComparatorPlacementState(c.camera.Yaw)
	}
	if inventory.IsWoodSignItem(selected.ItemID) || inventory.IsWoodHangingSignItem(selected.ItemID) {
		signPos := world.BlockPos{X: res.BlockX + res.FaceX, Y: res.BlockY + res.FaceY, Z: res.BlockZ + res.FaceZ}
		waterlogged := inventory.IsWaterBlock(c.engine.GetBlockIfLoaded(signPos.X, signPos.Y, signPos.Z))
		if inventory.IsWoodHangingSignItem(selected.ItemID) {
			if res.FaceY == -1 {
				attached := !c.isSneaking && !inventory.HangingSignSupportUsesVChains(hitBlockID)
				placedBlockID = inventory.HangingSignPlacementState(selected.ItemID, c.camera.Yaw, attached, waterlogged)
			} else {
				placedBlockID = inventory.SignPlacementState(selected.ItemID, c.camera.Yaw, res.FaceX, res.FaceY, res.FaceZ, waterlogged)
			}
		} else {
			placedBlockID = inventory.SignPlacementState(selected.ItemID, c.camera.Yaw, res.FaceX, res.FaceY, res.FaceZ, waterlogged)
		}
		if placedBlockID == 0 {
			return false
		}
	}
	if inventory.IsColoredBannerItem(selected.ItemID) {
		placedBlockID = inventory.ColoredBannerPlacementState(selected.ItemID, c.camera.Yaw, res.FaceX, res.FaceY, res.FaceZ)
		if placedBlockID == 0 {
			return false
		}
	}
	if bedState, isBed := inventory.BedPlacementState(selected.ItemID, float64(c.camera.Yaw)); isBed {
		placedBlockID = bedState
	}
	if shelfState, isShelfMushroom := inventory.ShelfMushroomPlacementState(selected.ItemID, res.FaceX, res.FaceY, res.FaceZ); isShelfMushroom {
		placedBlockID = shelfState
	}
	if selected.ItemID == inventory.ItemBarrel && inventory.IsWaterBlock(hitBlockID) {
		// Waterlogged blocks replace the source water they are placed into.
		targetPos = world.BlockPos{X: res.BlockX, Y: res.BlockY, Z: res.BlockZ}
	} else if placeFrogspawn {
		// Frogspawn occupies the air block immediately above the targeted water surface.
		targetPos = world.BlockPos{X: res.BlockX, Y: res.BlockY + 1, Z: res.BlockZ}
	} else if stackCandle {
		// The engine adds one matching candle to the clicked cluster.
	} else if stackSnow {
		// The engine adds one snow layer to the clicked top surface.
	} else if mergeSlab {
		// The engine replaces the clicked half slab with a matching double slab.
	} else if inventory.IsReplaceableBlock(hitBlockID) {
		// Replaceable grass/flowers are directly replaced at their position
		targetPos = world.BlockPos{X: res.BlockX, Y: res.BlockY, Z: res.BlockZ}
		if sim.IsSolidBlock(placedBlockID) {
			pBox := sim.NewPlayerAABB(c.player.Position)
			intersects := false
			for _, bBox := range sim.BlockCollisionAABBsAt(placedBlockID, targetPos.X, targetPos.Y, targetPos.Z, c.engine.GetBlockIfLoaded) {
				if sim.PlacementIntersects(pBox, bBox) {
					intersects = true
					break
				}
			}
			if intersects {
				// Player is standing in this foliage! Pass through foliage to hit the solid block underneath/behind
				solidRes := sim.RaycastBlocks(origin, dir, 5.0, func(x, y, z int32) int32 {
					b := c.engine.GetBlockIfLoaded(x, y, z)
					if sim.IsSolidBlock(b) {
						return b
					}
					return 0
				})
				if solidRes.Hit {
					placeFaceX, placeFaceY, placeFaceZ = solidRes.FaceX, solidRes.FaceY, solidRes.FaceZ
					targetPos = world.BlockPos{
						X: solidRes.BlockX + solidRes.FaceX,
						Y: solidRes.BlockY + solidRes.FaceY,
						Z: solidRes.BlockZ + solidRes.FaceZ,
					}
				}
			}
		}
	} else {
		// Solid block: place against exposed face
		targetPos = world.BlockPos{
			X: res.BlockX + res.FaceX,
			Y: res.BlockY + res.FaceY,
			Z: res.BlockZ + res.FaceZ,
		}
	}

	if !c.blockNeighborhoodLoaded(targetPos) {
		return false
	}
	ok := c.engine.PlaceBlockOnFace(c.player.ID, targetPos, placedBlockID, placeFaceX, placeFaceY, placeFaceZ)
	if ok {
		if inventory.IsColoredBannerItem(selected.ItemID) && selected.Components != nil {
			if err := c.engine.SetBannerPatterns(targetPos, selected.Components); err != nil {
				log.Printf("[Banner] Failed to transfer item patterns to placed banner at %v: %v", targetPos, err)
			}
		}
		sound.PlayHardwareFeedback(sound.GetBlockPlaceSound(selected.ItemID))
		c.RebuildAffectedMeshes(targetPos)
		c.isSwinging = true
		c.swingProgress = 0.0
		placedState := c.engine.GetBlock(targetPos.X, targetPos.Y, targetPos.Z)
		if dx, dz, _, isBed := inventory.BedOtherHalf(placedState); isBed {
			bedHeadPos := world.BlockPos{X: targetPos.X + dx, Y: targetPos.Y, Z: targetPos.Z + dz}
			c.RebuildAffectedMeshes(bedHeadPos)
		}
		if c.conn != nil {
			_ = c.sendPacket(&protocol.BlockPlaceIntentPacket{
				X: targetPos.X, Y: targetPos.Y, Z: targetPos.Z,
				BlockState: placedState, FaceX: placeFaceX, FaceY: placeFaceY, FaceZ: placeFaceZ,
			})
		}
	}
	return ok
}

func (c *Client) placeArmorStandInFront() bool {
	if c == nil || !c.isLocal || c.camera == nil || c.engine == nil || c.player == nil || c.player.Inventory == nil || !c.blockTargetChunkLoaded() {
		return false
	}
	origin := sim.Vec3{X: c.camera.X, Y: c.camera.Y, Z: c.camera.Z}
	lx, ly, lz := c.camera.GetLookVector()
	result := sim.RaycastBlocks(origin, sim.Vec3{X: lx, Y: ly, Z: lz}, 5.0, c.engine.GetBlockIfLoaded)
	if !result.Hit || result.FaceY != 1 {
		return false
	}
	position := world.BlockPos{X: result.BlockX, Y: result.BlockY + 1, Z: result.BlockZ}
	if !c.blockNeighborhoodLoaded(position) || !sim.IsSolidBlock(c.engine.GetBlockIfLoaded(result.BlockX, result.BlockY, result.BlockZ)) {
		return false
	}
	if !inventory.IsReplaceableBlock(c.engine.GetBlockIfLoaded(position.X, position.Y, position.Z)) ||
		!inventory.IsReplaceableBlock(c.engine.GetBlockIfLoaded(position.X, position.Y+1, position.Z)) {
		return false
	}
	stand := c.engine.SpawnMob(sim.MobArmorStand, sim.Vec3{X: float64(position.X) + .5, Y: float64(position.Y), Z: float64(position.Z) + .5})
	if stand == nil {
		return false
	}
	stand.Yaw = float32(c.camera.Yaw)
	if !c.isCreative {
		_ = c.player.Inventory.RemoveItem(c.player.Inventory.SelectedHotbar, 1)
	}
	c.isSwinging = true
	c.swingProgress = 0
	sound.PlayHardwareFeedback(sound.GetBlockPlaceSound(inventory.ItemArmorStand))
	return true
}

func (c *Client) placeItemFrameInFront() bool {
	if c == nil || !c.isLocal || c.engine == nil || c.player == nil || c.camera == nil || !c.blockTargetChunkLoaded() {
		return false
	}
	origin := sim.Vec3{X: c.camera.X, Y: c.camera.Y, Z: c.camera.Z}
	lx, ly, lz := c.camera.GetLookVector()
	result := sim.RaycastBlocks(origin, sim.Vec3{X: lx, Y: ly, Z: lz}, 5.0, c.engine.GetBlockIfLoaded)
	if !result.Hit {
		return false
	}
	facing, ok := sim.ItemFrameFacingFromNormal(result.FaceX, result.FaceY, result.FaceZ)
	if !ok {
		return false
	}
	position := world.BlockPos{
		X: result.BlockX + result.FaceX,
		Y: result.BlockY + result.FaceY,
		Z: result.BlockZ + result.FaceZ,
	}
	if !world.ValidBlockCoordinates(position.X, position.Y, position.Z) || !c.blockNeighborhoodLoaded(position) || !c.engine.PlaceItemFrame(c.player.ID, position, facing) {
		return false
	}
	c.isSwinging = true
	c.swingProgress = 0
	return true
}

func (c *Client) placePaintingInFront() bool {
	if c == nil || !c.isLocal || c.engine == nil || c.player == nil || c.camera == nil || !c.blockTargetChunkLoaded() {
		return false
	}
	origin := sim.Vec3{X: c.camera.X, Y: c.camera.Y, Z: c.camera.Z}
	lx, ly, lz := c.camera.GetLookVector()
	result := sim.RaycastBlocks(origin, sim.Vec3{X: lx, Y: ly, Z: lz}, 5.0, c.engine.GetBlockIfLoaded)
	if !result.Hit {
		return false
	}
	facing, ok := sim.ItemFrameFacingFromNormal(result.FaceX, result.FaceY, result.FaceZ)
	if !ok || facing >= 4 {
		return false
	}
	position := world.BlockPos{
		X: result.BlockX + result.FaceX,
		Y: result.BlockY + result.FaceY,
		Z: result.BlockZ + result.FaceZ,
	}
	if !world.ValidBlockCoordinates(position.X, position.Y, position.Z) || !c.blockNeighborhoodLoaded(position) || !c.engine.PlacePainting(c.player.ID, position, facing) {
		return false
	}
	c.isSwinging = true
	c.swingProgress = 0
	return true
}

// UpdateRightClick handles eating food and placing blocks/interacting with blocks.
func signFrontSideAtPlayer(state int32, pos world.BlockPos, player sim.Vec3) bool {
	normal, ok := render.SignTextNormal(state, true)
	if !ok {
		return true
	}
	dx := player.X - (float64(pos.X) + .5)
	dz := player.Z - (float64(pos.Z) + .5)
	return dx*normal[0]+dz*normal[2] >= 0
}

func (c *Client) UpdateRightClick(isRightDown bool, dt float64) {
	if c.player == nil || c.engine == nil || c.player.Inventory == nil {
		return
	}
	if c.isLocal {
		selected := c.player.Inventory.GetSelectedItem()
		if mapID, filled := inventory.FilledMapID(selected); filled {
			if !isRightDown {
				c.mapBannerClickLatched = false
			}
			if isRightDown && !c.mapBannerClickLatched && c.placeCooldown <= 0 && c.blockTargetChunkLoaded() {
				if itemID, _, _, _, ok := inventory.ColoredBannerStateProperties(c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)); ok {
					if color, valid := inventory.ColoredBannerColorIndex(itemID); valid && color >= 0 && color < 16 {
						bannerColors := [...]string{"white", "orange", "magenta", "light_blue", "yellow", "lime", "pink", "gray", "light_gray", "cyan", "purple", "blue", "brown", "green", "red", "black"}
						if c.conn != nil {
							_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseMapBannerMarker})
						} else {
							name, _ := c.engine.BannerCustomNameInDimension(c.engine.GetDimension(), c.targetedPos)
							_, _ = c.engine.ToggleMapBannerMarker(mapID, world.MapBannerMarker{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Color: bannerColors[color], Name: name})
						}
						c.mapBannerClickLatched = true
					}
				}
			}
			if c.conn == nil {
				c.mapRefreshCooldown -= max(dt, 0)
				if c.mapRefreshCooldown <= 0 {
					if err := c.engine.UpdateMapFromLoadedWorld(mapID); err == nil {
						c.mapRefreshCooldown = 0.05
					} else {
						c.mapRefreshCooldown = 0.25
					}
				}
			}
			if isRightDown && c.placeCooldown <= 0 {
				c.placeCooldown = 0.3
				c.isSwinging = true
				c.swingProgress = 0
			}
			return
		}
		if selected.ItemID == inventory.ItemMap && selected.Count > 0 && isRightDown && c.placeCooldown <= 0 {
			if c.conn != nil {
				_ = c.sendPacket(&protocol.BlockUseIntentPacket{Action: protocol.BlockUseCreateMap})
				c.placeCooldown = 0.3
				c.isSwinging = true
				c.swingProgress = 0
			} else {
				c.useEmptyMap()
			}
			return
		}
		if c.conn == nil {
			c.mapRefreshCooldown = 0
		}
	}
	if c.isSignEditorOpen {
		return
	}
	targetLoaded := c.blockTargetChunkLoaded()
	if isRightDown && c.placeCooldown <= 0 && targetLoaded {
		selected := c.player.Inventory.GetSelectedItem()
		if selected.Count > 0 && (selected.ItemID == inventory.ItemBucket || selected.ItemID == inventory.ItemPowderSnowBucket) {
			changed, used := c.engine.UsePowderSnowBucket(c.player.ID, c.targetedPos, c.targetedFace)
			if used {
				c.RebuildAffectedMeshes(changed)
				if c.conn != nil {
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{
						X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z,
						Action: protocol.BlockUsePowderSnowBucket,
						FaceX:  int8(c.targetedFace.X), FaceY: int8(c.targetedFace.Y), FaceZ: int8(c.targetedFace.Z),
					})
				}
				if selected.ItemID == inventory.ItemBucket {
					sound.PlayHardwareFeedback("minecraft:item.bucket.fill")
				} else {
					sound.PlayHardwareFeedback("minecraft:item.bucket.empty")
				}
				c.placeCooldown = 0.3
				c.isSwinging = true
				c.swingProgress = 0
				return
			}
		}
	}
	if isRightDown && c.isLocal && c.placeCooldown <= 0 && targetLoaded {
		state := c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)
		if inventory.IsWoodSignBlock(state) {
			selected := c.player.Inventory.GetSelectedItem()
			glowInkID, hasGlowInk := inventory.ItemIDByRegistryName("minecraft:glow_ink_sac")
			inkID, hasInk := inventory.ItemIDByRegistryName("minecraft:ink_sac")
			if selected.Count > 0 && ((hasGlowInk && selected.ItemID == glowInkID) || (hasInk && selected.ItemID == inkID)) {
				glowing := hasGlowInk && selected.ItemID == glowInkID
				back := !signFrontSideAtPlayer(state, c.targetedPos, c.player.Position)
				wasGlowing := false
				if signs, err := c.engine.SignSnapshotsInChunks(c.engine.GetDimension(), []world.ChunkPos{c.targetedPos.ToChunkPos()}); err == nil {
					for _, sign := range signs {
						if sign.Position == c.targetedPos {
							if back {
								wasGlowing = sign.BackGlowing
							} else {
								wasGlowing = sign.FrontGlowing
							}
							break
						}
					}
				}
				if wasGlowing != glowing && c.conn != nil {
					action := protocol.BlockUseSignInk
					if glowing {
						action = protocol.BlockUseSignGlowInk
					}
					face := uint8(0)
					if back {
						face = 1
					}
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: action, Face: face})
				} else if wasGlowing != glowing && c.engine.SetSignGlowingInDimension(c.engine.GetDimension(), c.targetedPos, back, glowing) == nil {
					if c.player.GameMode != 1 {
						_ = c.player.Inventory.RemoveItem(c.player.Inventory.SelectedHotbar, 1)
					}
					if glowing {
						c.UnlockAdvancement("minecraft:husbandry/make_a_sign_glow", "眼前一亮！")
					}
				}
				c.placeCooldown = .3
				c.isSwinging = true
				c.swingProgress = 0
				return
			}
			c.openSignEditor(c.targetedPos)
			c.placeCooldown = .3
			return
		}
		if _, _, _, isBell := inventory.BellStateProperties(state); isBell && c.engine.RingBell(c.player.ID, c.targetedPos) {
			if c.conn != nil {
				_ = c.sendPacket(&protocol.BellRingPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z})
			}
			c.placeCooldown = .3
			c.isSwinging = true
			c.swingProgress = 0
			return
		}
	}
	if c.updateShieldUse(isRightDown) {
		return
	}
	if c.updateSpearCharge(isRightDown) {
		return
	}
	if c.updateSpyglass(isRightDown) {
		return
	}
	if c.updateCrossbowUse(isRightDown) {
		return
	}
	if c.updateBowUse(isRightDown) {
		return
	}
	if c.updateTridentUse(isRightDown) {
		return
	}
	if c.updateWindChargeUse(isRightDown) {
		return
	}
	if c.updateIceBallUse(isRightDown) {
		return
	}
	if c.updateThrownPotionUse(isRightDown) {
		return
	}
	if isRightDown && c.isLocal && c.placeCooldown <= 0 && c.hasTargetedFrame {
		if c.targetedFrame.Item.IsEmpty() {
			if selected := c.player.Inventory.GetSelectedItem(); !selected.IsEmpty() {
				if !c.engine.PutSelectedItemInFrame(c.player.ID, c.targetedFrame.Position, c.targetedFrame.Facing) {
					return
				}
			}
		} else if !c.engine.RotateItemFrame(c.targetedFrame.Position, c.targetedFrame.Facing) {
			return
		}
		c.placeCooldown = .3
		c.isSwinging = true
		c.swingProgress = 0
		return
	}
	if isRightDown && c.isLocal && c.camera != nil && c.placeCooldown <= 0 {
		if targetLoaded {
			state := c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)
			if _, _, _, isBeeHive := inventory.BeeHiveStateProperties(state); isBeeHive {
				targeted, harvested := c.engine.HarvestBeeHive(c.player.ID, c.targetedPos)
				if targeted {
					if harvested {
						c.isSwinging = true
						c.swingProgress = 0
					}
					c.placeCooldown = 0.3
					return
				}
			}
		}
		origin := sim.Vec3{X: c.camera.X, Y: c.camera.Y, Z: c.camera.Z}
		lx, ly, lz := c.camera.GetLookVector()
		reach := 5.0
		if c.hasTarget {
			reach = origin.DistanceTo(c.targetedHitPos)
		}
		if selected := c.player.Inventory.GetSelectedItem(); selected.ItemID == inventory.ItemBucket && selected.Count > 0 {
			targeted, captured := c.engine.CaptureSulfurCubeInFront(c.player.ID, origin, sim.Vec3{X: lx, Y: ly, Z: lz}, reach)
			if targeted {
				if captured {
					sound.PlayHardwareFeedback("minecraft:item.bucket.fill_fish")
					c.isSwinging = true
					c.swingProgress = 0
				}
				c.placeCooldown = 0.3
				return
			}
		}
		if selected := c.player.Inventory.GetSelectedItem(); selected.ItemID == inventory.ItemSulfurCubeBucket && selected.Count > 0 && targetLoaded {
			spawnPos := sim.Vec3{
				X: float64(c.targetedPos.X+c.targetedFace.X) + 0.5,
				Y: float64(c.targetedPos.Y + c.targetedFace.Y),
				Z: float64(c.targetedPos.Z+c.targetedFace.Z) + 0.5,
			}
			if c.engine.ReleaseSulfurCubeFromBucket(c.player.ID, spawnPos) {
				sound.PlayHardwareFeedback("minecraft:item.bucket.empty_fish")
				c.placeCooldown = 0.3
				c.isSwinging = true
				c.swingProgress = 0
				return
			}
		}
		_, usedMooshroom := c.engine.UseMooshroomInFront(c.player.ID, origin, sim.Vec3{X: lx, Y: ly, Z: lz}, reach)
		if usedMooshroom {
			c.isSwinging = true
			c.swingProgress = 0
			c.placeCooldown = 0.3
			return
		}
		_, _, sheared := c.engine.ShearMobInFront(c.player.ID, origin, sim.Vec3{X: lx, Y: ly, Z: lz}, reach)
		if sheared {
			c.isSwinging = true
			c.swingProgress = 0
			c.placeCooldown = 0.3
			return
		}
		_, targeted, fed := c.engine.FeedMobInFront(c.player.ID, origin, sim.Vec3{X: lx, Y: ly, Z: lz}, reach)
		if targeted {
			if fed {
				c.isSwinging = true
				c.swingProgress = 0
				c.placeCooldown = 0.3
			}
			return
		}
	}
	if isRightDown && c.isLocal && c.placeCooldown <= 0 && targetLoaded {
		bedState := c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)
		if _, _, _, isBed := inventory.BedStateProperties(bedState); isBed {
			sx, sz, _, _ := inventory.BedOtherHalf(bedState)
			otherPos := world.BlockPos{X: c.targetedPos.X + sx, Y: c.targetedPos.Y, Z: c.targetedPos.Z + sz}
			itemID, _, _, _ := inventory.BedStateProperties(bedState)
			slept, destroyed := false, false
			if inventory.IsStrawBedItem(itemID) {
				slept, destroyed = c.engine.UseStrawBed(c.player.ID, c.targetedPos)
			} else {
				slept, destroyed = c.engine.UseBed(c.player.ID, c.targetedPos)
			}
			if slept {
				c.recordBedSleep(itemID)
			}
			if destroyed {
				c.RebuildAffectedMeshes(c.targetedPos)
				c.RebuildAffectedMeshes(otherPos)
				if slept {
					if inventory.IsStrawBedItem(itemID) {
						sound.PlayHardwareFeedback("minecraft:block.straw_bed.use")
					} else {
						sound.PlayHardwareFeedback("minecraft:block.bed.use")
					}
				} else if destroyed && inventory.IsColoredBedItem(itemID) {
					sound.PlayHardwareFeedback("minecraft:block.bed.explode")
				}
				c.placeCooldown = 0.3
			} else if slept {
				sound.PlayHardwareFeedback("minecraft:block.bed.use")
				c.placeCooldown = 0.3
			}
			if (slept || destroyed) && c.conn != nil {
				_ = c.sendPacket(&protocol.BedUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z})
			}
			return
		}
	}

	sel := c.player.Inventory.GetSelectedItem()
	if isRightDown && c.isLocal && c.placeCooldown <= 0 && targetLoaded &&
		c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z) == inventory.ItemJukebox {
		handled, err := c.engine.UseJukebox(c.player.ID, c.targetedPos)
		if err != nil {
			log.Printf("[Client] Could not use jukebox at %v: %v", c.targetedPos, err)
		}
		if handled {
			if c.conn != nil {
				_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseJukebox})
			}
			c.placeCooldown = 0.3
			c.isSwinging = true
			c.swingProgress = 0
			return
		}
	}
	if isRightDown && c.isLocal && c.placeCooldown <= 0 && targetLoaded &&
		inventory.IsVaultBlock(c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)) {
		handled, err := c.engine.UseVault(c.player.ID, c.targetedPos)
		if err != nil {
			log.Printf("[Client] Could not use vault at %v: %v", c.targetedPos, err)
		}
		if handled {
			c.RebuildAffectedMeshes(c.targetedPos)
			if c.conn != nil {
				_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseVault})
			}
			c.placeCooldown = 0.3
			c.isSwinging = true
			c.swingProgress = 0
		}
		return
	}
	if isRightDown && c.isLocal && c.placeCooldown <= 0 && targetLoaded {
		oldState := c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)
		if inventory.IsChiseledBookshelfBlock(oldState) {
			c.useChiseledBookshelf()
			return
		}
		if inventory.IsLecternBlock(oldState) {
			if c.interactWithLectern(c.targetedPos) {
				c.placeCooldown = 0.3
				c.isSwinging = true
				c.swingProgress = 0
			}
			return
		}
		if inventory.IsWoodShelfBlock(oldState) {
			c.useWoodShelf()
			return
		}
		if oldState == inventory.ItemFlowerPot || inventory.IsPottedPlantBlock(oldState) {
			_, plantCanBePotted := inventory.PottedPlantBlockState(sel.ItemID)
			if inventory.IsPottedPlantBlock(oldState) || plantCanBePotted {
				_, used := c.engine.UseFlowerPot(c.player.ID, c.targetedPos)
				if used {
					c.RebuildAffectedMeshes(c.targetedPos)
					if c.conn != nil {
						_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseFlowerPot})
					}
					c.placeCooldown = 0.3
					c.isSwinging = true
					c.swingProgress = 0
				}
				return
			}
		}
		if _, isComposter := inventory.ComposterStateProperties(oldState); isComposter {
			newState, used := c.engine.UseComposter(c.player.ID, c.targetedPos)
			if used {
				if oldState != newState {
					c.RebuildAffectedMeshes(c.targetedPos)
				}
				if c.conn != nil {
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseComposter})
				}
				if level, valid := inventory.ComposterStateProperties(newState); oldState != inventory.ComposterBlockState(8) && valid && level > 0 {
					sound.PlayHardwareFeedback("minecraft:block.composter.fill")
				} else {
					sound.PlayHardwareFeedback("minecraft:block.composter.empty")
				}
				c.placeCooldown = 0.3
			}
			return
		}
		if inventory.IsCampfireState(oldState) {
			if c.engine.UseCampfire(c.player.ID, c.targetedPos) {
				if c.conn != nil {
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseCampfire})
				}
				sound.PlayHardwareFeedback("minecraft:block.campfire.add_food")
				c.placeCooldown = 0.3
				return
			}
			if _, extinguished := c.engine.ExtinguishCampfireWithWaterBucket(c.player.ID, c.targetedPos); extinguished {
				c.RebuildAffectedMeshes(c.targetedPos)
				if c.conn != nil {
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseCampfire})
				}
				sound.PlayHardwareFeedback("minecraft:block.fire.extinguish")
				c.placeCooldown = 0.3
				return
			}
			if _, extinguished := c.engine.ExtinguishCampfireWithShovel(c.player.ID, c.targetedPos); extinguished {
				c.RebuildAffectedMeshes(c.targetedPos)
				if c.conn != nil {
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseCampfire})
				}
				sound.PlayHardwareFeedback("minecraft:block.campfire.extinguish")
				c.placeCooldown = 0.3
			}
			return
		}
		if inventory.IsCauldronBlockState(oldState) || oldState == inventory.ItemCauldron {
			if _, used := c.engine.UseCauldronBucket(c.player.ID, c.targetedPos); used {
				c.RebuildAffectedMeshes(c.targetedPos)
				if c.conn != nil {
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseCauldron})
				}
				sound.PlayHardwareFeedback("minecraft:item.bucket.fill")
				c.placeCooldown = 0.3
			}
			return
		}
		if _, isRespawnAnchor := inventory.RespawnAnchorStateProperties(oldState); isRespawnAnchor && sel.ItemID == inventory.ItemGlowstoneBlock {
			if state, used := c.engine.ChargeRespawnAnchor(c.player.ID, c.targetedPos); used {
				c.RebuildAffectedMeshes(c.targetedPos)
				if c.conn != nil {
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseRespawnAnchor})
				}
				if charges, valid := inventory.RespawnAnchorStateProperties(state); valid && charges == inventory.RespawnAnchorMaxCharge {
					c.UnlockAdvancement("minecraft:nether/charge_respawn_anchor", "锚没有九条命")
				}
				sound.PlayHardwareFeedback("minecraft:block.respawn_anchor.charge")
				c.placeCooldown = 0.3
				c.isSwinging = true
				c.swingProgress = 0
			}
			return
		}
	}
	if isRightDown && c.isLocal && c.placeCooldown <= 0 && targetLoaded &&
		inventory.IsCaveVines(c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)) {
		state := c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)
		_, hasBerries, _ := inventory.CaveVinesStateProperties(state)
		changed := false
		if hasBerries {
			changed = c.engine.HarvestCaveVineBerries(c.player.ID, c.targetedPos)
		} else if sel.ItemID == inventory.ItemGlowBerries {
			changed = c.engine.ApplyGlowBerriesToCaveVine(c.player.ID, c.targetedPos)
		}
		if changed {
			c.RebuildAffectedMeshes(c.targetedPos)
			if c.conn != nil {
				_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseCaveVines})
			}
			sound.PlayHardwareFeedback("minecraft:block.cave_vines.pick_berries")
			c.placeCooldown = 0.3
		}
		return
	}
	if sel.ItemID == inventory.ItemCocoaBeans {
		if isRightDown && c.isLocal && c.placeCooldown <= 0 && targetLoaded {
			podPos, placed := c.engine.UseCocoaBeansOnLog(c.player.ID, c.targetedPos, c.targetedFace)
			if placed {
				c.RebuildAffectedMeshes(podPos)
				if c.conn != nil {
					faces := map[world.BlockPos]uint8{{Z: -1}: 0, {X: 1}: 1, {Z: 1}: 2, {X: -1}: 3}
					if face, valid := faces[c.targetedFace]; valid {
						_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseCocoaBeans, Face: face})
					}
				}
				sound.PlayHardwareFeedback("minecraft:block.cocoa.place")
				c.placeCooldown = 0.3
			}
		}
		return
	}
	if props, isShovel := inventory.GetToolProperties(sel.ItemID); isShovel && props.Type == inventory.ToolShovel {
		if isRightDown && c.isLocal && c.placeCooldown <= 0 && targetLoaded && c.engine.UseShovelOnDirtPath(c.player.ID, c.targetedPos) {
			c.RebuildAffectedMeshes(c.targetedPos)
			if c.conn != nil {
				_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseShovelPath})
			}
			sound.PlayHardwareFeedback("minecraft:item.shovel.flatten")
			c.placeCooldown = 0.3
		}
		return
	}
	if cropKind, isCropItem := inventory.CropKindForPlantingItem(sel.ItemID); isCropItem {
		if isRightDown && c.isLocal && c.placeCooldown <= 0 && targetLoaded &&
			c.engine.PlantCrop(c.player.ID, c.targetedPos, cropKind) {
			c.recordCropPlanted(sel.ItemID)
			cropPos := world.BlockPos{X: c.targetedPos.X, Y: c.targetedPos.Y + 1, Z: c.targetedPos.Z}
			c.RebuildAffectedMeshes(cropPos)
			if c.conn != nil {
				_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUsePlantCrop})
			}
			sound.PlayHardwareFeedback("minecraft:item.crop.plant")
			c.placeCooldown = 0.3
		}
		return
	}
	if props, isHoe := inventory.GetToolProperties(sel.ItemID); isHoe && props.Type == inventory.ToolHoe {
		if isRightDown && c.isLocal && c.placeCooldown <= 0 && targetLoaded && c.engine.TillFarmland(c.player.ID, c.targetedPos) {
			c.RebuildAffectedMeshes(c.targetedPos)
			if c.conn != nil {
				_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseTillFarmland})
			}
			sound.PlayHardwareFeedback("minecraft:item.hoe.till")
			c.placeCooldown = 0.3
		}
		return
	}
	if egg, ok := inventory.SpawnEggByID(sel.ItemID); ok {
		if isRightDown && c.isLocal && c.placeCooldown <= 0 && targetLoaded {
			ground := c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)
			spawnY := c.targetedPos.Y + 1
			feet := c.engine.GetBlockIfLoaded(c.targetedPos.X, spawnY, c.targetedPos.Z)
			head := c.engine.GetBlockIfLoaded(c.targetedPos.X, spawnY+1, c.targetedPos.Z)
			if world.ValidBlockCoordinates(c.targetedPos.X, spawnY+1, c.targetedPos.Z) &&
				sim.IsSolidBlock(ground) && !sim.IsSolidBlock(feet) && !sim.IsSolidBlock(head) {
				if mobType, supported := spawnEggMobType(egg.EntityName); supported {
					c.engine.SpawnMob(mobType, sim.Vec3{
						X: float64(c.targetedPos.X) + 0.5,
						Y: float64(spawnY),
						Z: float64(c.targetedPos.Z) + 0.5,
					})
					if !c.isCreative {
						slot := &c.player.Inventory.Slots[c.player.Inventory.SelectedHotbar]
						slot.Count--
						if slot.Count <= 0 {
							*slot = inventory.ItemStack{}
						}
					}
					c.placeCooldown = 0.3
				} else {
					c.AddChatMessage("该刷怪蛋已加入物品目录，但对应生物尚未实现")
					c.placeCooldown = 0.3
				}
			}
		}
		return
	}
	if sel.ItemID == inventory.ItemBoneMeal {
		if isRightDown && c.isLocal && c.placeCooldown <= 0 && targetLoaded {
			sendBoneMealIntent := func() {
				if c.conn != nil {
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseBoneMeal})
				}
			}
			if positions, ok := c.engine.UseBoneMealOnSeaPickle(c.player.ID, c.targetedPos); ok {
				for _, changed := range positions {
					c.RebuildAffectedMeshes(changed)
					state := c.engine.GetBlock(changed.X, changed.Y, changed.Z)
					c.spawnBlockDebris(changed, state, 6)
				}
				sendBoneMealIntent()
				sound.PlayHardwareFeedback("minecraft:item.bone_meal.use")
				c.placeCooldown = 0.3
			} else if newState, ok := c.engine.UseBoneMealOnCocoaPod(c.player.ID, c.targetedPos); ok {
				c.RebuildAffectedMeshes(c.targetedPos)
				c.spawnBlockDebris(c.targetedPos, newState, 6)
				sendBoneMealIntent()
				sound.PlayHardwareFeedback("minecraft:item.bone_meal.use")
				c.placeCooldown = 0.3
			} else if c.engine.UseBoneMealOnShelfMushroom(c.player.ID, c.targetedPos) {
				c.RebuildAffectedMeshes(c.targetedPos)
				c.spawnBlockDebris(c.targetedPos, inventory.ItemShelfMushroom, 6)
				sendBoneMealIntent()
				sound.PlayHardwareFeedback("minecraft:item.bone_meal.use")
				c.placeCooldown = 0.3
			} else if positions, ok := c.engine.UseBoneMealOnDripleaf(c.player.ID, c.targetedPos); ok {
				for _, changed := range positions {
					c.RebuildAffectedMeshes(changed)
					state := c.engine.GetBlock(changed.X, changed.Y, changed.Z)
					c.spawnBlockDebris(changed, state, 6)
				}
				sendBoneMealIntent()
				sound.PlayHardwareFeedback("minecraft:item.bone_meal.use")
				c.placeCooldown = 0.3
			} else if grown, ok := c.engine.UseBoneMealOnRedShrub(c.player.ID, c.targetedPos); ok {
				c.RebuildAffectedMeshes(grown)
				c.spawnBlockDebris(grown, 10100, 6)
				sendBoneMealIntent()
				sound.PlayHardwareFeedback("minecraft:item.bone_meal.use")
				c.placeCooldown = 0.3
			} else if grown, newState, ok := c.engine.UseBoneMealOnDryGrass(c.player.ID, c.targetedPos); ok {
				c.RebuildAffectedMeshes(grown)
				c.spawnBlockDebris(grown, newState, 6)
				sendBoneMealIntent()
				sound.PlayHardwareFeedback("minecraft:item.bone_meal.use")
				c.placeCooldown = 0.3
			} else if newState, ok := c.engine.UseBoneMealOnCrop(c.player.ID, c.targetedPos); ok {
				c.RebuildAffectedMeshes(c.targetedPos)
				c.spawnBlockDebris(c.targetedPos, newState, 6)
				sendBoneMealIntent()
				sound.PlayHardwareFeedback("minecraft:item.bone_meal.use")
				c.placeCooldown = 0.3
			}
		}
		return
	}
	if isRightDown && c.isLocal && c.placeCooldown <= 0 && targetLoaded {
		targetState := c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)
		if inventory.IsDaylightDetectorBlock(targetState) {
			if c.engine.ToggleDaylightDetector(c.targetedPos) {
				c.RebuildAffectedMeshes(c.targetedPos)
				if c.conn != nil {
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseToggleDaylightDetector})
				}
				sound.PlayHardwareFeedback("minecraft:block.daylight_detector.click")
				c.placeCooldown = 0.3
			}
			return
		}
		if inventory.IsComparatorBlock(targetState) {
			if c.engine.CycleComparatorMode(c.targetedPos) {
				c.RebuildAffectedMeshes(c.targetedPos)
				if c.conn != nil {
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseCycleComparator})
				}
				sound.PlayHardwareFeedback("minecraft:block.comparator.click")
				c.placeCooldown = 0.3
			}
			return
		}
		if inventory.IsRepeaterBlock(targetState) {
			if c.engine.CycleRepeaterDelay(c.targetedPos) {
				c.RebuildAffectedMeshes(c.targetedPos)
				if c.conn != nil {
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseCycleRepeater})
				}
				sound.PlayHardwareFeedback("minecraft:block.repeater.click")
				c.placeCooldown = 0.3
			}
			return
		}
		if inventory.IsLeverBlock(targetState) {
			if c.engine.ToggleLever(c.targetedPos) {
				c.RebuildAffectedMeshes(c.targetedPos)
				if c.conn != nil {
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseToggleLever})
				}
				sound.PlayHardwareFeedback("minecraft:block.lever.click")
				c.placeCooldown = 0.3
			}
			return
		}
		if inventory.IsButtonBlock(c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)) {
			if c.engine.PressButton(c.targetedPos) {
				c.RebuildAffectedMeshes(c.targetedPos)
				blockID := c.engine.GetBlock(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)
				if c.conn != nil {
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUsePressButton})
				}
				soundName := "minecraft:block.wooden_button.click_on"
				if itemID, _, _, ok := inventory.ButtonStateProperties(blockID); ok && (itemID == inventory.ItemStoneButton || itemID == inventory.ItemPolishedBlackstoneButton) {
					soundName = "minecraft:block.stone_button.click_on"
				}
				sound.PlayHardwareFeedback(soundName)
				c.placeCooldown = 0.3
			}
			return
		}
		if _, _, open, _, _, isDoor := inventory.WoodDoorStateProperties(c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)); isDoor {
			if c.engine.SetWoodDoorOpen(c.targetedPos, !open) {
				c.RebuildAffectedMeshes(c.targetedPos)
				if c.conn != nil {
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseToggleDoor})
				}
				if open {
					sound.PlayHardwareFeedback("minecraft:block.wooden_door.close")
				} else {
					sound.PlayHardwareFeedback("minecraft:block.wooden_door.open")
				}
				c.placeCooldown = 0.3
			}
			return
		}
		if _, _, open, _, isTrapdoor := inventory.WoodTrapdoorStateProperties(c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)); isTrapdoor {
			if c.engine.SetWoodTrapdoorOpen(c.targetedPos, !open) {
				c.RebuildAffectedMeshes(c.targetedPos)
				if c.conn != nil {
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseToggleTrapdoor})
				}
				if open {
					sound.PlayHardwareFeedback("minecraft:block.wooden_trapdoor.close")
				} else {
					sound.PlayHardwareFeedback("minecraft:block.wooden_trapdoor.open")
				}
				c.placeCooldown = 0.3
			}
			return
		}
		if _, _, open, _, isGate := inventory.FenceGateStateProperties(c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)); isGate {
			if c.engine.SetFenceGateOpen(c.targetedPos, !open) {
				c.RebuildAffectedMeshes(c.targetedPos)
				if open {
					sound.PlayHardwareFeedback("minecraft:block.fence_gate.close")
				} else {
					sound.PlayHardwareFeedback("minecraft:block.fence_gate.open")
				}
				if c.conn != nil {
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseToggleFenceGate})
				}
				c.placeCooldown = 0.3
			}
			return
		}
		if _, _, lit, isCandle := inventory.CandleStateProperties(c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)); isCandle {
			changeToLit := sel.ItemID == inventory.ItemFlintAndSteel && !lit
			changeToUnlit := sel.IsEmpty() && lit
			if (changeToLit || changeToUnlit) && c.engine.SetCandleLit(c.targetedPos, changeToLit) {
				if changeToLit && !c.isCreative {
					slot := &c.player.Inventory.Slots[c.player.Inventory.SelectedHotbar]
					inventory.ApplyToolWear(slot)
				}
				c.RebuildAffectedMeshes(c.targetedPos)
				if changeToLit {
					sound.PlayHardwareFeedback("minecraft:item.flintandsteel.use")
				} else {
					sound.PlayHardwareFeedback("minecraft:block.candle.extinguish")
				}
				if c.conn != nil {
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseCandle})
				}
				c.placeCooldown = 0.3
			}
			return
		}
	}
	if isRightDown && c.isLocal && c.placeCooldown <= 0 && targetLoaded {
		statueState := c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)
		if inventory.IsCopperBulbState(statueState) {
			if props, ok := inventory.GetToolProperties(sel.ItemID); ok && props.Type == inventory.ToolAxe {
				if c.scrapeCopperBulbAt(c.targetedPos) {
					c.RebuildAffectedMeshes(c.targetedPos)
					if c.conn != nil {
						_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseCopperInteraction})
					}
					sound.PlayHardwareFeedback("minecraft:item.axe.scrape")
					c.placeCooldown = 0.3
					c.isSwinging = true
					c.swingProgress = 0
				}
				return
			}
		}
		if inventory.IsCopperChestBlock(statueState) && sel.ItemID == inventory.ItemHoneycomb {
			nextState, changed := inventory.CopperChestWax(statueState)
			if changed && c.engine.SetBlockChecked(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z, nextState) {
				if !c.isCreative {
					slot := &c.player.Inventory.Slots[c.player.Inventory.SelectedHotbar]
					slot.Count--
					if slot.Count <= 0 {
						*slot = inventory.ItemStack{}
					}
				}
				c.UnlockAdvancement("minecraft:husbandry/wax_on", "涂蜡")
				c.RebuildAffectedMeshes(c.targetedPos)
				if c.conn != nil {
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseCopperInteraction})
				}
				sound.PlayHardwareFeedback("minecraft:item.honeycomb.wax_on")
				c.placeCooldown = 0.3
				c.isSwinging = true
				c.swingProgress = 0
			}
			return
		}
		if inventory.IsCopperChestBlock(statueState) {
			if props, ok := inventory.GetToolProperties(sel.ItemID); ok && props.Type == inventory.ToolAxe {
				chestItem, _, _, _, _, chestOK := inventory.CopperChestStateProperties(statueState)
				_, wasWaxed, _ := inventory.CopperChestItemProperties(chestItem)
				nextState, changed := inventory.CopperChestAxe(statueState)
				if changed && c.engine.SetBlockChecked(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z, nextState) {
					if !c.isCreative {
						inventory.ApplyToolWear(&c.player.Inventory.Slots[c.player.Inventory.SelectedHotbar])
					}
					if chestOK && wasWaxed {
						c.UnlockAdvancement("minecraft:husbandry/wax_off", "脱蜡")
					}
					c.RebuildAffectedMeshes(c.targetedPos)
					if c.conn != nil {
						_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseCopperInteraction})
					}
					sound.PlayHardwareFeedback("minecraft:item.axe.strip")
					c.placeCooldown = 0.3
					c.isSwinging = true
					c.swingProgress = 0
				}
				return
			}
		}
		if inventory.IsCopperGolemStatueBlock(statueState) && sel.ItemID == inventory.ItemHoneycomb {
			nextState, changed := inventory.CopperGolemStatueWax(statueState)
			if changed && c.engine.SetBlockChecked(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z, nextState) {
				if !c.isCreative {
					slot := &c.player.Inventory.Slots[c.player.Inventory.SelectedHotbar]
					slot.Count--
					if slot.Count <= 0 {
						*slot = inventory.ItemStack{}
					}
				}
				c.UnlockAdvancement("minecraft:husbandry/wax_on", "涂蜡")
				c.RebuildAffectedMeshes(c.targetedPos)
				if c.conn != nil {
					_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseCopperInteraction})
				}
				sound.PlayHardwareFeedback("minecraft:item.honeycomb.wax_on")
				c.placeCooldown = 0.3
				c.isSwinging = true
				c.swingProgress = 0
			}
			return
		}
		if inventory.IsCopperGolemStatueBlock(statueState) {
			if props, ok := inventory.GetToolProperties(sel.ItemID); ok && props.Type == inventory.ToolAxe {
				statueItem, _, _, _, statueOK := inventory.CopperGolemStatueStateProperties(statueState)
				statueDefinition, statueDefinitionOK := inventory.CopperGolemStatueDefinitionByItem(statueItem)
				wasWaxed := statueDefinitionOK && statueDefinition.Waxed
				nextState, changed := inventory.CopperGolemStatueAxe(statueState)
				if changed && c.engine.SetBlockChecked(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z, nextState) {
					if !c.isCreative {
						inventory.ApplyToolWear(&c.player.Inventory.Slots[c.player.Inventory.SelectedHotbar])
					}
					if statueOK && wasWaxed {
						c.UnlockAdvancement("minecraft:husbandry/wax_off", "脱蜡")
					}
					c.RebuildAffectedMeshes(c.targetedPos)
					if c.conn != nil {
						_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseCopperInteraction})
					}
					sound.PlayHardwareFeedback("minecraft:item.axe.strip")
					c.placeCooldown = 0.3
					c.isSwinging = true
					c.swingProgress = 0
				}
				return
			}
		}
		if props, ok := inventory.GetToolProperties(sel.ItemID); ok && props.Type == inventory.ToolAxe {
			blockID := c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)
			if strippedID, canStrip := inventory.StrippedWoodBlockVariant(blockID); canStrip &&
				c.engine.SetBlockChecked(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z, strippedID) {
				if !c.isCreative {
					slot := &c.player.Inventory.Slots[c.player.Inventory.SelectedHotbar]
					inventory.ApplyToolWear(slot)
				}
				c.RebuildAffectedMeshes(c.targetedPos)
				c.placeCooldown = 0.3
				return
			}
		}
	}

	// 1. Food Consumption
	if !sel.IsEmpty() && canConsumeSelectedFood(sel.ItemID, c.player.Hunger) {
		if isRightDown {
			c.isEating = true
			c.eatTimer += dt

			// Periodic munching crunch sound (every 0.22s)
			if time.Since(c.lastMunchSound) > 220*time.Millisecond {
				c.lastMunchSound = time.Now()
				sound.PlayHardwareFeedback("minecraft:player.eat")
				c.spawnBlockDebris(world.BlockPos{
					X: int32(math.Floor(c.camera.X)),
					Y: int32(math.Floor(c.camera.Y)),
					Z: int32(math.Floor(c.camera.Z)),
				}, sel.ItemID, 2)
			}

			// Eat complete (1.6s canonical Minecraft duration)
			if c.eatTimer >= 1.6 {
				consumed, _ := c.engine.ConsumeFood(c.player.ID, c.player.Inventory.SelectedHotbar)
				if !consumed {
					consumed = c.engine.ConsumePotion(c.player.ID, c.player.Inventory.SelectedHotbar)
				}
				if consumed {
					c.recordFoodEaten(sel.ItemID)
					sound.PlayHardwareFeedback("minecraft:player.burp")
				}
				c.isEating = false
				c.eatTimer = 0.0
			}
			return
		} else {
			c.isEating = false
			c.eatTimer = 0.0
		}
	} else {
		c.isEating = false
		c.eatTimer = 0.0
	}

	// 2. Block Placement or Interactive Block Clicking (when Right Click is held)
	if isRightDown {
		if c.placeCooldown <= 0 {
			if c.useGoldenDandelionOnMob() {
				return
			}
			// Check if clicking on Crafting Table or Furnace
			if targetLoaded {
				targetID := c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)
				if nextState, isStatue := inventory.CopperGolemStatueCyclePose(targetID); isStatue {
					if c.engine.SetBlockChecked(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z, nextState) {
						c.RebuildAffectedMeshes(c.targetedPos)
						if c.conn != nil {
							_ = c.sendPacket(&protocol.BlockUseIntentPacket{X: c.targetedPos.X, Y: c.targetedPos.Y, Z: c.targetedPos.Z, Action: protocol.BlockUseCopperInteraction})
						}
						c.placeCooldown = 0.3
					}
					return
				}
				if inventory.BlockItemForState(targetID) == inventory.ItemCartographyTable {
					c.showInventoryGUI = true
					c.isCraftingTableOpen = false
					c.isLoomOpen = false
					c.isGrindstoneOpen = false
					c.isCartographyOpen = false
					c.isCartographyOpen = true
					c.isFurnaceOpen = false
					c.isBrewingStandOpen = false
					c.isHopperOpen = false
					c.isCrafterOpen = false
					c.closeChest()
					c.updateCartographyResult()
					if c.wndRef != nil {
						c.wndRef.SetMouseCaptured(false)
					}
					c.placeCooldown = 0.3
					return
				}
				if _, _, isGrindstone := inventory.GrindstoneStateProperties(targetID); isGrindstone {
					c.showInventoryGUI = true
					c.isCraftingTableOpen = false
					c.isLoomOpen = false
					c.isGrindstoneOpen = true
					c.isFurnaceOpen = false
					c.isBrewingStandOpen = false
					c.isHopperOpen = false
					c.isCrafterOpen = false
					c.closeChest()
					c.updateGrindstoneResult()
					if c.wndRef != nil {
						c.wndRef.SetMouseCaptured(false)
					}
					c.placeCooldown = 0.3
					return
				}
				if _, isLoom := inventory.LoomStateProperties(targetID); isLoom {
					c.showInventoryGUI = true
					c.isCraftingTableOpen = false
					c.isLoomOpen = true
					c.isFurnaceOpen = false
					c.isBrewingStandOpen = false
					c.isHopperOpen = false
					c.isCrafterOpen = false
					c.closeChest()
					c.updateLoomResult()
					if c.wndRef != nil {
						c.wndRef.SetMouseCaptured(false)
					}
					c.placeCooldown = 0.3
					return
				}
				if _, isCake := inventory.CakeStateProperties(targetID); isCake {
					if c.engine.EatCakeSlice(c.player.ID, c.targetedPos) {
						c.recordFoodEaten(inventory.ItemCake)
						sound.PlayHardwareFeedback("minecraft:player.eat")
						c.placeCooldown = 0.05
					}
					return
				}
				if targetID == 58 { // Crafting Table
					c.showInventoryGUI = true
					c.isCraftingTableOpen = true
					c.isFurnaceOpen = false
					c.isBrewingStandOpen = false
					c.isHopperOpen = false
					c.isCrafterOpen = false
					c.closeChest()
					if c.wndRef != nil {
						c.wndRef.SetMouseCaptured(false)
					}
					c.placeCooldown = 0.3
					return
				}
				if inventory.IsFurnaceBlock(targetID) {
					c.showInventoryGUI = false
					c.isCraftingTableOpen = false
					c.isFurnaceOpen = true
					c.isCrafterOpen = false
					c.isHopperOpen = false
					c.closeChest()
					c.currentFurnacePos = c.targetedPos
					if c.wndRef != nil {
						c.wndRef.SetMouseCaptured(false)
					}
					c.placeCooldown = 0.3
					return
				}
				if targetID == inventory.ItemBrewingStand {
					c.showInventoryGUI = false
					c.isCraftingTableOpen = false
					c.isFurnaceOpen = false
					c.isBrewingStandOpen = true
					c.isCrafterOpen = false
					c.isHopperOpen = false
					c.closeChest()
					c.currentBrewingStandPos = c.targetedPos
					if c.wndRef != nil {
						c.wndRef.SetMouseCaptured(false)
					}
					c.placeCooldown = 0.3
					return
				}
				if inventory.IsHopperState(targetID) {
					c.showInventoryGUI = false
					c.isCraftingTableOpen = false
					c.isFurnaceOpen = false
					c.isBrewingStandOpen = false
					c.isHopperOpen = true
					c.isCrafterOpen = false
					c.closeChest()
					c.currentHopperPos = c.targetedPos
					if c.wndRef != nil {
						c.wndRef.SetMouseCaptured(false)
					}
					c.placeCooldown = 0.3
					return
				}
				if _, _, isCrafter := inventory.CrafterStateProperties(targetID); isCrafter || inventory.IsDispenserBlock(targetID) {
					c.showInventoryGUI = false
					c.isCraftingTableOpen = false
					c.isLoomOpen = false
					c.isGrindstoneOpen = false
					c.isCartographyOpen = false
					c.isFurnaceOpen = false
					c.isBrewingStandOpen = false
					c.isHopperOpen = false
					c.isCrafterOpen = true
					c.closeChest()
					c.currentCrafterPos = c.targetedPos
					c.crafterIsDispenser = inventory.IsDispenserBlock(targetID)
					if c.wndRef != nil {
						c.wndRef.SetMouseCaptured(false)
					}
					c.placeCooldown = 0.3
					return
				}
				if inventory.IsContainerBlock(targetID) || inventory.BlockItemForState(targetID) == inventory.ItemEnderChest {
					c.openChest(c.targetedPos)
					if c.wndRef != nil {
						c.wndRef.SetMouseCaptured(false)
					}
					c.placeCooldown = 0.3
					return
				}
			}

			if c.PlaceBlockInFront() {
				c.placeCooldown = 0.25
				sound.PlayHardwareFeedback(sound.GetBlockPlaceSound(sel.ItemID))
			}
		}
	}
}

func (c *Client) useEmptyMap() bool {
	if c == nil || c.engine == nil || c.player == nil || c.player.Inventory == nil {
		return false
	}
	selectedSlot := c.player.Inventory.SelectedHotbar
	if selectedSlot < 0 || selectedSlot >= len(c.player.Inventory.Slots) {
		return false
	}
	selected := c.player.Inventory.Slots[selectedSlot]
	if selected.ItemID != inventory.ItemMap || selected.Count < 1 {
		return false
	}
	creative := c.player.GameMode == 1
	outputSlot := -1
	if creative || selected.Count > 1 {
		for i, slot := range c.player.Inventory.Slots {
			if i != selectedSlot && slot.IsEmpty() {
				outputSlot = i
				break
			}
		}
		if outputSlot < 0 {
			return false
		}
	}
	data, err := c.engine.CreateMapForPlayer(c.player.ID, 0)
	if err != nil {
		return false
	}
	_ = c.engine.UpdateMapFromLoadedWorld(data.ID)
	filled, ok := inventory.FilledMapStack(data.ID)
	if !ok {
		return false
	}
	if creative || selected.Count > 1 {
		if !creative {
			c.player.Inventory.Slots[selectedSlot].Count--
		}
		c.player.Inventory.Slots[outputSlot] = filled
	} else {
		c.player.Inventory.Slots[selectedSlot] = filled
	}
	c.placeCooldown = 0.3
	c.isSwinging = true
	c.swingProgress = 0
	return true
}

func canConsumeSelectedFood(itemID int32, hunger int) bool {
	if inventory.IsPotionItem(itemID) {
		return true
	}
	food, ok := inventory.FoodRegistry[itemID]
	return ok && (hunger < 20 || food.AlwaysEdible)
}

func spawnEggMobType(entityName string) (sim.MobType, bool) {
	switch entityName {
	case "zombie":
		return sim.MobZombie, true
	case "skeleton":
		return sim.MobSkeleton, true
	case "creeper":
		return sim.MobCreeper, true
	case "cow":
		return sim.MobCow, true
	case "mooshroom":
		return sim.MobMooshroom, true
	case "bee":
		return sim.MobBee, true
	case "slime":
		return sim.MobSlime, true
	case "pig":
		return sim.MobPig, true
	case "sheep":
		return sim.MobSheep, true
	case "chicken":
		return sim.MobChicken, true
	case "enderman":
		return sim.MobEnderman, true
	case "spider":
		return sim.MobSpider, true
	case "cave_spider":
		return sim.MobCaveSpider, true
	case "rabbit":
		return sim.MobRabbit, true
	case "bat":
		return sim.MobBat, true
	case "turtle":
		return sim.MobTurtle, true
	case "silverfish":
		return sim.MobSilverfish, true
	case "stray":
		return sim.MobStray, true
	case "husk":
		return sim.MobHusk, true
	case "zombie_villager":
		return sim.MobZombieVillager, true
	case "frostbite":
		return sim.MobFrostbite, true
	case "sulfur_cube":
		return sim.MobSulfurCube, true
	default:
		return 0, false
	}
}

func rabbitTexturePath(variant sim.RabbitVariant) string {
	textures := [...]string{
		"entity/rabbit/rabbit_brown.png",
		"entity/rabbit/rabbit_white.png",
		"entity/rabbit/rabbit_black.png",
		"entity/rabbit/rabbit_gold.png",
		"entity/rabbit/rabbit_salt.png",
		"entity/rabbit/rabbit_white_splotched.png",
		"entity/rabbit/rabbit_toast.png",
	}
	if int(variant) >= len(textures) {
		return textures[sim.RabbitBrown]
	}
	return textures[variant]
}

// renderFrameSafely keeps a transient renderer panic from immediately terminating the native client.
func (c *Client) renderFrameSafely() bool {
	defer func() {
		if recovered := recover(); recovered != nil {
			c.renderPanicCount++
			msg := fmt.Sprintf("CLIENT RENDER PANIC (%d consecutive frame failures): %v\n\nStack:\n%s", c.renderPanicCount, recovered, debug.Stack())
			log.Print(msg)
			if c.renderPanicCount == 1 || c.renderPanicCount == 3 {
				writeCrashLog(msg)
			}
			if c.renderPanicCount == 3 && c.wndRef != nil {
				log.Printf("[Client] Closing the window after repeated render failures; save shutdown will run.")
				func() {
					defer func() { _ = recover() }()
					c.wndRef.Close()
				}()
			}
		}
	}()
	c.RenderFrame()
	c.drawStatusWarnings()
	c.renderPanicCount = 0
	return true
}

func (c *Client) drawStatusWarnings() {
	if c == nil || c.framebuf == nil {
		return
	}
	warningY := 10
	if c.networkDisconnected.Load() {
		msg := "服务器连接已断开"
		textWidth := render.MeasureText5x7(msg, 2)
		c.framebuf.DrawText5x7((c.framebuf.Width-textWidth)/2, warningY, msg, 0xFFFF7777, 2)
		warningY += 18
	}
	if c.autosaveFailed.Load() {
		msg := "自动保存失败，世界数据可能未写入，请先退出保存"
		textWidth := render.MeasureText5x7(msg, 1)
		c.framebuf.DrawText5x7((c.framebuf.Width-textWidth)/2, warningY, msg, 0xFFFF7777, 1)
		warningY += 10
	}
	if c.chunkStreamFailed.Load() && c.screenState == ScreenPlaying {
		msg := "区块处理异常，详情见 crash.log"
		textWidth := render.MeasureText5x7(msg, 1)
		c.framebuf.DrawText5x7((c.framebuf.Width-textWidth)/2, warningY, msg, 0xFFFF7777, 1)
		warningY += 10
	}
	if c.simulationTickFailed.Load() && c.screenState == ScreenPlaying {
		msg := "模拟更新异常，世界已暂停，请退出并检查 crash.log"
		textWidth := render.MeasureText5x7(msg, 1)
		c.framebuf.DrawText5x7((c.framebuf.Width-textWidth)/2, warningY, msg, 0xFFFF7777, 1)
	}
}

func renderFailureError(consecutivePanics int) error {
	if consecutivePanics < 3 {
		return nil
	}
	return fmt.Errorf("renderer panicked for %d consecutive frames", consecutivePanics)
}

// RenderFrame renders Minecraft sky, perspective-correct textured voxels, block outline, animated hand, and HUD.
func (c *Client) RenderFrame() {
	c.syncCreativeOperatorTabVisibility()
	c.recordAllPotionsAdvancement()
	c.processLocalWorldEvents()
	c.UpdateRaycastTarget()

	// Hotbar equip animation trigger on slot change
	if c.player != nil && c.player.Inventory != nil {
		if c.player.Inventory.SelectedHotbar != c.lastSelectedSlot {
			c.lastSelectedSlot = c.player.Inventory.SelectedHotbar
			c.equipProgress = 0.0
			if c.conn != nil {
				if err := c.sendPacket(&protocol.HeldItemChangePacket{Slot: int32(c.lastSelectedSlot)}); err != nil {
					log.Printf("[Client] Failed to send selected hotbar slot: %v", err)
				}
			}
		}
	}

	// 1. Sky gradient background with dynamic day/night celestial simulation & distance fog
	worldTime := int64(6000)
	if c.engine != nil {
		worldTime = c.engine.GetWorldTime()
	}
	render.SetFluidAnimationTick(worldTime)
	terrainSkyLight := render.TerrainSkyLightMultiplier(worldTime)
	fogStart, fogEnd := render.TerrainFogRangeForChunkRadius(c.streamRadius.Load())
	c.framebuf.SetTerrainFogRange(fogStart, fogEnd)
	c.framebuf.ClearSkyWithCamera(worldTime, c.camera)
	c.framebuf.DrawCelestialBodies(c.camera, worldTime)
	c.framebuf.DrawClouds(c.camera, worldTime)

	// 2. Render cached 3D chunk meshes in opaque and sorted translucent passes.
	cameraTransform := render.NewCameraTransform(c.camera, c.framebuf.Width, c.framebuf.Height)
	frameTime := time.Now()
	bellSwings := c.bellSwingSnapshot(frameTime)
	c.meshMu.RLock()
	camX, camY, camZ := c.camera.X, c.camera.Y, c.camera.Z

	visibleSections := c.visibleSectionScratch[:0]
	for key, mesh := range c.meshCache {
		if mesh == nil {
			continue
		}

		// Conservatively reject sections outside the camera frustum before walking
		// their triangle indices; the sphere encloses the full 16x16x16 section.
		scx := float64(key[0]*16 + 8)
		scy := float64(key[1]*16 + 8)
		scz := float64(key[2]*16 + 8)
		if !c.camera.SphereInFrustum(scx, scy, scz, 13.856406460551018, c.framebuf.Width, c.framebuf.Height, 0.10) {
			continue
		}
		dx, dy, dz := scx-camX, scy-camY, scz-camZ
		visibleSections = append(visibleSections, visibleRenderSection{
			mesh: mesh, chunkPos: world.ChunkPos{X: key[0], Z: key[2]},
			distanceSquared: dx*dx + dy*dy + dz*dz, sectionY: key[1],
		})
	}
	if cap(visibleSections) > 1<<15 {
		c.visibleSectionScratch = nil
	} else {
		c.visibleSectionScratch = visibleSections
	}
	c.meshMu.RUnlock()
	// Opaque sections can be drawn front-to-back because depth testing makes
	// their final pixels order independent. This lets near terrain populate the
	// z-buffer first and avoids shading hidden fragments in farther sections.
	sort.Slice(visibleSections, func(i, j int) bool {
		a, b := visibleSections[i], visibleSections[j]
		if a.distanceSquared != b.distanceSquared {
			return a.distanceSquared < b.distanceSquared
		}
		if a.sectionY != b.sectionY {
			return a.sectionY < b.sectionY
		}
		if a.chunkPos.Z != b.chunkPos.Z {
			return a.chunkPos.Z < b.chunkPos.Z
		}
		return a.chunkPos.X < b.chunkPos.X
	})
	var visibleSigns []sim.SignSnapshot
	if c.engine != nil {
		chunks := c.visibleChunkScratch[:0]
		for _, section := range visibleSections {
			chunks = append(chunks, section.chunkPos)
		}
		if cap(chunks) > 1<<15 {
			c.visibleChunkScratch = nil
		} else {
			c.visibleChunkScratch = chunks
		}
		visibleSigns, _ = c.engine.SignSnapshotsInChunks(c.engine.GetDimension(), chunks)
	}

	// Pass 1: Render opaque and alpha-cutout terrain before translucent blocks.
	for _, sec := range visibleSections {
		mesh := sec.mesh
		for i := 0; i+2 < mesh.OpaqueIndexCount; i += 3 {
			v0, v1, v2 := meshTriangleUnchecked(mesh, i)
			wx0, wy0, wz0 := mesh.WorldPosition(v0)
			wx1, wy1, wz1 := mesh.WorldPosition(v1)
			wx2, wy2, wz2 := mesh.WorldPosition(v2)
			animated0, animated1, animated2 := false, false, false
			if len(bellSwings) > 0 {
				wx0, wy0, wz0, animated0 = animateBellBodyPoint(wx0, wy0, wz0, v0.BlockID, bellSwings, frameTime)
				wx1, wy1, wz1, animated1 = animateBellBodyPoint(wx1, wy1, wz1, v1.BlockID, bellSwings, frameTime)
				wx2, wy2, wz2, animated2 = animateBellBodyPoint(wx2, wy2, wz2, v2.BlockID, bellSwings, frameTime)
			}

			// World-space exact normal culling for planar voxel face
			if !animated0 && !animated1 && !animated2 {
				switch v0.FaceIndex {
				case 0: // +X face (visible only if camX > v0.X)
					if camX <= wx0 {
						continue
					}
				case 1: // -X face (visible only if camX < v0.X)
					if camX >= wx0 {
						continue
					}
				case 2: // +Y face (top, visible only if camY > v0.Y)
					if camY <= wy0 {
						continue
					}
				case 3: // -Y face (bottom, visible only if camY < v0.Y)
					if camY >= wy0 {
						continue
					}
				case 4: // +Z face (visible only if camZ > v0.Z)
					if camZ <= wz0 {
						continue
					}
				case 5: // -Z face (visible only if camZ < v0.Z)
					if camZ >= wz0 {
						continue
					}
				}
			}

			vx0, vy0, vz0 := cameraTransform.ToViewSpace(wx0, wy0, wz0)
			vx1, vy1, vz1 := cameraTransform.ToViewSpace(wx1, wy1, wz1)
			vx2, vy2, vz2 := cameraTransform.ToViewSpace(wx2, wy2, wz2)

			vv0 := render.ViewVertex{X: vx0, Y: vy0, Z: vz0, U: v0.U, V: v0.V, BlockID: v0.BlockID, FaceIndex: int(v0.FaceIndex), LightingMult: render.DecodeLightingMultiplier(v0.LightingMult) * terrainSkyLight}
			vv1 := render.ViewVertex{X: vx1, Y: vy1, Z: vz1, U: v1.U, V: v1.V, BlockID: v1.BlockID, FaceIndex: int(v1.FaceIndex), LightingMult: render.DecodeLightingMultiplier(v1.LightingMult) * terrainSkyLight}
			vv2 := render.ViewVertex{X: vx2, Y: vy2, Z: vz2, U: v2.U, V: v2.V, BlockID: v2.BlockID, FaceIndex: int(v2.FaceIndex), LightingMult: render.DecodeLightingMultiplier(v2.LightingMult) * terrainSkyLight}

			clipped, count := render.ClipTriangleNear(vv0, vv1, vv2, 0.10)
			for ci := 0; ci < count; ci++ {
				tri := clipped[ci]
				p0 := cameraTransform.ProjectViewToScreen(tri.V0.X, tri.V0.Y, tri.V0.Z)
				p1 := cameraTransform.ProjectViewToScreen(tri.V1.X, tri.V1.Y, tri.V1.Z)
				p2 := cameraTransform.ProjectViewToScreen(tri.V2.X, tri.V2.Y, tri.V2.Z)

				sv0 := render.NewScreenVertex(p0, tri.V0.U, tri.V0.V, tri.V0.BlockID, tri.V0.FaceIndex, tri.V0.LightingMult)
				sv1 := render.NewScreenVertex(p1, tri.V1.U, tri.V1.V, tri.V1.BlockID, tri.V1.FaceIndex, tri.V1.LightingMult)
				sv2 := render.NewScreenVertex(p2, tri.V2.U, tri.V2.V, tri.V2.BlockID, tri.V2.FaceIndex, tri.V2.LightingMult)

				c.framebuf.DrawVoxelTrianglePerspective(sv0, sv1, sv2)
			}
		}
	}

	// 3. Draw targeted block wireframe outline and progressive destruction cracks
	if c.hasTarget {
		blockID := c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)
		c.framebuf.DrawBlockStateOutlineAt(c.camera, c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z, blockID, c.engine.GetBlockIfLoaded)
		if c.isMining && c.breakProgress > 0 {
			stage := int(c.breakProgress * 10)
			if stage > 9 {
				stage = 9
			}
			c.framebuf.DrawBlockDamage(c.camera, c.miningPos.X, c.miningPos.Y, c.miningPos.Z, stage)
		}
	}

	// 3.5 Render 3D physical debris particles
	if len(c.particles) > 0 {
		c.framebuf.DrawParticles(c.camera, c.particles)
	}

	// 3.6 Render floating 3D item drops in the world
	if c.engine != nil {
		drops := c.engine.GetItemDrops()
		for _, drop := range drops {
			c.drawItemDrop(drop)
		}
		for _, frame := range c.engine.GetItemFrames() {
			c.drawItemFrame(frame)
		}
		for _, shelf := range c.engine.GetWoodShelfDisplays() {
			c.drawWoodShelfDisplay(shelf)
		}
		for _, projectile := range c.engine.GetTridentProjectiles() {
			c.drawTridentProjectile(projectile)
		}
		for _, projectile := range c.engine.GetArrowProjectiles() {
			c.drawArrowProjectile(projectile)
		}
		for _, projectile := range c.engine.GetWindChargeProjectiles() {
			c.drawWindChargeProjectile(projectile)
		}
		for _, projectile := range c.engine.GetIceBallProjectiles() {
			c.drawIceBallProjectile(projectile)
		}
		for _, projectile := range c.engine.GetSplashPotionProjectiles() {
			c.drawSplashPotionProjectile(projectile)
		}
		for _, cloud := range c.engine.GetLingeringPotionClouds() {
			c.drawLingeringPotionCloud(cloud)
		}
	}

	// 3.7 Render 3D living mobs (Zombies, Creepers, Cows, Pigs, Skeletons, Endermen, Spiders)
	if c.engine != nil {
		mobs := c.engine.GetMobs()
		for i := range mobs {
			c.drawMob(&mobs[i])
		}
		if c.currentDim == gen.DimensionEnd {
			c.drawEndEntities()
		}
	}
	for _, sign := range visibleSigns {
		frontNormal, ok := render.SignTextNormal(sign.State, true)
		if !ok {
			continue
		}
		toCameraX := c.camera.X - (float64(sign.Position.X) + .5)
		toCameraZ := c.camera.Z - (float64(sign.Position.Z) + .5)
		front := toCameraX*frontNormal[0]+toCameraZ*frontNormal[2] >= 0
		lines := sign.Front
		colorName, glowing := sign.FrontColor, sign.FrontGlowing
		if !front {
			lines = sign.Back
			colorName, glowing = sign.BackColor, sign.BackGlowing
		}
		c.framebuf.DrawWorldSignText(cameraTransform, sign.Position, sign.State, lines, front, colorName, glowing)
	}

	// 3.8 Pass 2: collect transparent faces. The framebuffer resolves fragments
	// per pixel, so intersecting water and glass do not depend on triangle order.
	translucent := c.translucentScratch[:0]
	for _, sec := range visibleSections {
		mesh := sec.mesh
		for i := mesh.OpaqueIndexCount; i+2 < len(mesh.Indices); i += 3 {
			v0, v1, v2 := meshTriangleUnchecked(mesh, i)
			wx0, wy0, wz0 := mesh.WorldPosition(v0)
			wx1, wy1, wz1 := mesh.WorldPosition(v1)
			wx2, wy2, wz2 := mesh.WorldPosition(v2)

			// Exact face normal culling for translucent block faces.
			switch v0.FaceIndex {
			case 0: // +X face (visible only if camX > v0.X)
				if camX <= wx0 {
					continue
				}
			case 1: // -X face (visible only if camX < v0.X)
				if camX >= wx0 {
					continue
				}
			case 2: // +Y face (top, visible only if camY > v0.Y)
				if camY <= wy0 {
					continue
				}
			case 3: // -Y face (bottom, visible only if camY < v0.Y)
				if camY >= wy0 {
					continue
				}
			case 4: // +Z face (visible only if camZ > v0.Z)
				if camZ <= wz0 {
					continue
				}
			case 5: // -Z face (visible only if camZ < v0.Z)
				if camZ >= wz0 {
					continue
				}
			}

			vx0, vy0, vz0 := cameraTransform.ToViewSpace(wx0, wy0, wz0)
			vx1, vy1, vz1 := cameraTransform.ToViewSpace(wx1, wy1, wz1)
			vx2, vy2, vz2 := cameraTransform.ToViewSpace(wx2, wy2, wz2)

			vv0 := render.ViewVertex{X: vx0, Y: vy0, Z: vz0, U: v0.U, V: v0.V, BlockID: v0.BlockID, FaceIndex: int(v0.FaceIndex), LightingMult: render.DecodeLightingMultiplier(v0.LightingMult) * terrainSkyLight}
			vv1 := render.ViewVertex{X: vx1, Y: vy1, Z: vz1, U: v1.U, V: v1.V, BlockID: v1.BlockID, FaceIndex: int(v1.FaceIndex), LightingMult: render.DecodeLightingMultiplier(v1.LightingMult) * terrainSkyLight}
			vv2 := render.ViewVertex{X: vx2, Y: vy2, Z: vz2, U: v2.U, V: v2.V, BlockID: v2.BlockID, FaceIndex: int(v2.FaceIndex), LightingMult: render.DecodeLightingMultiplier(v2.LightingMult) * terrainSkyLight}

			clipped, count := render.ClipTriangleNear(vv0, vv1, vv2, 0.10)
			for ci := 0; ci < count; ci++ {
				tri := clipped[ci]
				p0 := cameraTransform.ProjectViewToScreen(tri.V0.X, tri.V0.Y, tri.V0.Z)
				p1 := cameraTransform.ProjectViewToScreen(tri.V1.X, tri.V1.Y, tri.V1.Z)
				p2 := cameraTransform.ProjectViewToScreen(tri.V2.X, tri.V2.Y, tri.V2.Z)

				sv0 := render.NewScreenVertex(p0, tri.V0.U, tri.V0.V, tri.V0.BlockID, tri.V0.FaceIndex, tri.V0.LightingMult)
				sv1 := render.NewScreenVertex(p1, tri.V1.U, tri.V1.V, tri.V1.BlockID, tri.V1.FaceIndex, tri.V1.LightingMult)
				sv2 := render.NewScreenVertex(p2, tri.V2.U, tri.V2.V, tri.V2.BlockID, tri.V2.FaceIndex, tri.V2.LightingMult)
				translucent = append(translucent, translucentTriangle{v0: sv0, v1: sv1, v2: sv2})
			}
		}
	}
	c.framebuf.BeginTranslucentPass()
	for _, tri := range translucent {
		c.framebuf.DrawTranslucentVoxelTrianglePerspective(tri.v0, tri.v1, tri.v2)
	}
	c.framebuf.ResolveTranslucentPass()
	if cap(translucent) > 1<<17 {
		// Avoid pinning an unusually large scene's temporary triangle buffer for
		// the rest of the client session.
		c.translucentScratch = nil
	} else {
		c.translucentScratch = translucent[:0]
	}

	// 4. Draw player model in third person or held item in first person
	if c.perspectiveMode != 0 {
		c.drawPlayerModel()
	} else {
		c.drawHeldItem()
	}

	// 4.5 Draw hurt vignette if recently damaged
	if c.hurtFlashTimer > 0 {
		c.framebuf.DrawHurtVignette(float32(c.hurtFlashTimer * 2.5))
	}

	// 4.6 Draw underwater aquatic blue overlay only when camera is truly submerged under water
	if c.engine != nil {
		bx := int32(math.Floor(c.camera.X))
		by := int32(math.Floor(c.camera.Y))
		bz := int32(math.Floor(c.camera.Z))
		camEyeBlock := c.engine.GetBlockIfLoaded(bx, by, bz)
		aboveEyeBlock := c.engine.GetBlockIfLoaded(bx, by+1, bz)
		// Truly submerged: block at eye is water AND block above eye is water, or eye is deeply submerged (not skimming air surface)
		if inventory.IsWaterBlock(camEyeBlock) && (inventory.IsWaterBlock(aboveEyeBlock) || c.camera.Y-float64(by) < 0.75) {
			c.framebuf.DrawUnderwaterOverlay()
		}
	}
	c.drawStatusEffectOverlays()
	if c.isUsingSpyglass {
		c.framebuf.DrawSpyglassScope()
	}

	// 4.7 Death Screen
	if c.player != nil && c.player.Health <= 0 {
		mx, my := -1, -1
		if c.wndRef != nil {
			mx, my = c.wndRef.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
		}
		score := 0
		if c.player != nil {
			score = c.player.Level*100 + int(c.player.ExpProgress*100)
		}
		c.respawnBtnRect, c.deathTitleBtnRect = c.framebuf.DrawDeathScreen(score, mx, my)
		return
	}

	// 5. Draw 2D HUD (Centered crosshair, conditional 20 HP hearts, 20 hunger drumsticks, experience bar, level, hotbar)
	gameMode := 0
	health := float32(20.0)
	hunger := 20
	air := 300
	underwater := false
	expProgress := float32(0.0)
	level := 0
	selectedSlot := 0
	var hotbarSlots [9]inventory.ItemStack
	activeEffects := playerEffectsForHUD(c.player)
	if c.player != nil && c.player.Inventory != nil {
		gameMode = c.player.GameMode
		health = c.player.Health
		hunger = c.player.Hunger
		air = c.player.Air
		inWater, atSurface := c.checkWaterState()
		underwater = inWater && !atSurface
		expProgress = c.player.ExpProgress
		level = c.player.Level
		selectedSlot = c.player.Inventory.SelectedHotbar
		for i := 0; i < 9; i++ {
			hotbarSlots[i] = c.player.Inventory.Slots[i]
		}
	}
	c.framebuf.DrawFullHUDWithAir(gameMode, health, hunger, air, underwater, expProgress, level, selectedSlot, hotbarSlots)
	c.framebuf.DrawStatusEffectsHUD(activeEffects)

	// 5.5 Render Ender Dragon Boss Bar if in The End
	if c.currentDim == gen.DimensionEnd && c.engine != nil {
		dragon := c.engine.GetEnderDragon()
		if dragon != nil && (dragon.IsAlive || dragon.IsDying) {
			c.framebuf.DrawBossBar("Ender Dragon", dragon.Health, dragon.MaxHealth)
		}
	}

	// 5.6 Render Nether Portal Swirling Effect
	if c.portalStandTime > 0 {
		c.framebuf.DrawNetherPortalOverlay(float32(c.portalStandTime / 1.5))
	}

	// 6. Draw 2D Inventory, Crafting Table, or Furnace GUI if toggled
	if c.showInventoryGUI && c.player != nil && c.player.Inventory != nil {
		mx, my := -1, -1
		if c.wndRef != nil {
			mx, my = c.wndRef.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
		}
		if c.isCartographyOpen {
			c.framebuf.DrawCartographyGUI(c.player.Inventory, c.cartographyInputs, c.cartographyResult, c.cursorItem, mx, my)
		} else if c.isGrindstoneOpen {
			c.framebuf.DrawGrindstoneGUI(c.player.Inventory, c.grindstoneInputs, c.grindstoneResult, c.cursorItem, mx, my)
		} else if c.isLoomOpen {
			pattern := ""
			options := inventory.LoomPatternOptions(c.loomInputs[2].ItemID)
			if len(options) > 0 && c.loomPatternIndex >= 0 && c.loomPatternIndex < len(options) {
				pattern = options[c.loomPatternIndex]
			}
			c.framebuf.DrawLoomGUI(c.player.Inventory, c.loomInputs, c.loomResult, pattern, c.cursorItem, mx, my)
		} else if c.isCreative && !c.isCraftingTableOpen {
			if x, y, focused := render.CreativeInventoryFocusCursorPosition(c.framebuf.Width, c.framebuf.Height, c.creativeKeyboardFocus, c.creativeTab, c.creativeSearch, c.creativeScrollRow, c.creativeHotbars); focused {
				mx, my = x, y
			}
			c.framebuf.DrawCreativeInventoryGUIWithEffects(c.player.Inventory, c.cursorItem, c.creativeTab, c.creativeSearch, c.creativeScrollRow, mx, my, c.creativeSearchCursor, c.creativeSearchAnchor, c.creativeSearchActive, c.creativeHotbars, activeEffects)
		} else {
			c.framebuf.DrawCraftingGUIWithEffects(c.player.Inventory, c.craftGrid[:], c.craftResult, c.isCraftingTableOpen, c.cursorItem, mx, my, activeEffects)
		}
	} else if c.isBrewingStandOpen && c.player != nil && c.player.Inventory != nil && c.engine != nil {
		mx, my := -1, -1
		if c.wndRef != nil {
			mx, my = c.wndRef.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
		}
		stand := c.engine.BrewingStandSnapshot(c.currentBrewingStandPos)
		c.framebuf.DrawBrewingStandGUI(&stand, c.player.Inventory, c.cursorItem, mx, my)
	} else if c.isFurnaceOpen && c.player != nil && c.player.Inventory != nil && c.engine != nil {
		mx, my := -1, -1
		if c.wndRef != nil {
			mx, my = c.wndRef.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
		}
		furnace := c.engine.FurnaceSnapshot(c.currentFurnacePos)
		c.framebuf.DrawFurnaceGUI(&furnace, c.player.Inventory, c.cursorItem, mx, my)
	} else if c.isHopperOpen && c.player != nil && c.player.Inventory != nil && c.engine != nil {
		mx, my := -1, -1
		if c.wndRef != nil {
			mx, my = c.wndRef.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
		}
		hopper := c.engine.HopperSnapshot(c.currentHopperPos)
		c.framebuf.DrawHopperGUI(&hopper, c.player.Inventory, c.cursorItem, mx, my)
	} else if c.isCrafterOpen && c.player != nil && c.player.Inventory != nil && c.engine != nil {
		mx, my := -1, -1
		if c.wndRef != nil {
			mx, my = c.wndRef.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
		}
		if c.crafterIsDispenser {
			dispenser := c.engine.DispenserSnapshot(c.currentCrafterPos)
			c.framebuf.DrawDispenserGUI(&dispenser, c.player.Inventory, c.cursorItem, mx, my)
		} else {
			crafter := c.engine.CrafterSnapshot(c.currentCrafterPos)
			c.framebuf.DrawCrafterGUI(&crafter, c.player.Inventory, c.cursorItem, mx, my)
		}
	} else if c.isChestOpen && c.player != nil && c.player.Inventory != nil && c.engine != nil {
		mx, my := -1, -1
		if c.wndRef != nil {
			mx, my = c.wndRef.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
		}
		if c.isEnderChestOpen {
			c.framebuf.DrawContainerGUI(c.currentChestTitle, &c.enderChestInventory, c.player.Inventory, c.cursorItem, mx, my)
		} else if c.hasCurrentChestPartner {
			chest := c.engine.ChestSnapshot(c.currentChestPos)
			partner := c.engine.ChestSnapshot(c.currentChestPartner)
			c.framebuf.DrawDoubleChestGUI(&chest, &partner, c.player.Inventory, c.cursorItem, mx, my)
		} else {
			chest := c.engine.ChestSnapshot(c.currentChestPos)
			c.framebuf.DrawContainerGUI(c.currentChestTitle, &chest, c.player.Inventory, c.cursorItem, mx, my)
		}
	}

	// 7. Draw F3 Debug Screen overlay if toggled (F3 key)
	if c.showDebugF3 && c.player != nil {
		c.fpsCounter++
		if time.Since(c.fpsTimer) >= 1*time.Second {
			c.currentFPS = c.fpsCounter
			c.fpsCounter = 0
			c.fpsTimer = time.Now()
		}

		yawNorm := math.Mod(c.camera.Yaw, 360.0)
		if yawNorm < 0 {
			yawNorm += 360.0
		}
		facing := "south (towards +Z)"
		if yawNorm >= 45.0 && yawNorm < 135.0 {
			facing = "west (towards -X)"
		} else if yawNorm >= 135.0 && yawNorm < 225.0 {
			facing = "north (towards -Z)"
		} else if yawNorm >= 225.0 && yawNorm < 315.0 {
			facing = "east (towards +X)"
		}

		bx := int32(math.Floor(c.player.Position.X))
		by := int32(math.Floor(c.player.Position.Y))
		bz := int32(math.Floor(c.player.Position.Z))
		cx := int32(math.Floor(float64(bx) / 16.0))
		cz := int32(math.Floor(float64(bz) / 16.0))

		targetName := "minecraft:air"
		if c.hasTarget && c.engine != nil {
			tID := c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)
			switch tID {
			case 1:
				targetName = "minecraft:stone"
			case 2:
				targetName = "minecraft:grass_block"
			case 3:
				targetName = "minecraft:dirt"
			case 4:
				targetName = "minecraft:cobblestone"
			case 5:
				targetName = "minecraft:oak_planks"
			case 7:
				targetName = "minecraft:bedrock"
			case 12:
				targetName = "minecraft:sand"
			case 13:
				targetName = "minecraft:gravel"
			case 14:
				targetName = "minecraft:gold_ore"
			case 15:
				targetName = "minecraft:iron_ore"
			case 16:
				targetName = "minecraft:coal_ore"
			case 17:
				targetName = "minecraft:oak_log"
			case 18:
				targetName = "minecraft:oak_leaves"
			case 56:
				targetName = "minecraft:diamond_ore"
			case 58:
				targetName = "minecraft:crafting_table"
			case 61:
				targetName = "minecraft:furnace"
			default:
				targetName = "minecraft:block"
			}
		}

		fpsDisp := c.currentFPS
		if fpsDisp <= 0 {
			fpsDisp = 60
		}
		ftMs := 1000.0 / float64(fpsDisp)

		dInfo := render.DebugInfo{
			FPS:           fpsDisp,
			FrameTimeMs:   ftMs,
			X:             c.player.Position.X,
			Y:             c.player.Position.Y,
			Z:             c.player.Position.Z,
			BlockX:        bx,
			BlockY:        by,
			BlockZ:        bz,
			ChunkX:        cx,
			ChunkZ:        cz,
			Facing:        facing,
			Yaw:           c.camera.Yaw,
			Pitch:         c.camera.Pitch,
			TimeOfDay:     worldTime,
			TargetedBlock: targetName,
			HasTarget:     c.hasTarget,
			TargetPos:     [3]int32{c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z},
		}
		c.framebuf.DrawDebugScreen(dInfo)
	}

	// 8. Draw in-game chat log & command input bar
	c.framebuf.DrawChatOverlay(c.chatMessages, c.isChatOpen, c.chatInput)
	if toast := c.currentAdvancementToast(time.Now()); toast != nil {
		c.framebuf.DrawAdvancementToast(toast.title, toast.iconItemID)
	}
}

func (c *Client) syncCreativeOperatorTabVisibility() {
	if c == nil {
		return
	}
	render.SetCreativeOperatorTabEnabled(c.operatorItemsTab && c.isLocal && c.allowCommands && c.isCreative && c.screenState == ScreenPlaying)
}

func (c *Client) processLocalWorldEvents() {
	if !c.isLocal || c.engine == nil || c.player == nil {
		return
	}
	for {
		select {
		case event := <-c.engine.Events:
			if event.Type == "wind_charge_burst" && event.PlayerID == c.player.ID {
				c.beginWindChargeLaunchTracking(event.Position.Y)
			}
			if event.Type == "mooshroom_milked" && event.PlayerID == c.player.ID {
				sound.PlayHardwareFeedback("minecraft:entity.mooshroom.milk")
			}
			if event.Type == "mooshroom_sheared" && event.PlayerID == c.player.ID {
				sound.PlayHardwareFeedback("minecraft:entity.mooshroom.shear")
			}
			if event.Type == "mob_sheared" && event.PlayerID == c.player.ID {
				sound.PlayHardwareFeedback("minecraft:entity.sheep.shear")
			}
			if (event.Type == "animal_fed" || event.Type == "animal_grown") && event.PlayerID == c.player.ID {
				c.spawnLoveParticles(event.Position, 5)
			}
			if event.Type == "animal_bred" && event.PlayerID == c.player.ID {
				c.UnlockAdvancement("minecraft:husbandry/breed_an_animal", "鹦鹉和蝙蝠")
				c.spawnLoveParticles(event.Position, 8)
			}
			if event.Type == "bee_honey_bottled_safely" && event.PlayerID == c.player.ID {
				c.UnlockAdvancement("minecraft:husbandry/safely_harvest_honey", "宾至如归")
			}
			if event.Type == "bell_ring" {
				c.startBellSwing(event.BlockPos)
				sound.PlayHardwareFeedback("minecraft:block.bell.use")
			}
			if event.Type == "player_totem_used" && event.PlayerID == c.player.ID {
				c.UnlockAdvancement("minecraft:adventure/totem_of_undying", "死而复生")
			}
			if event.Type == "player_honey_slide" && event.PlayerID == c.player.ID {
				c.UnlockAdvancement("minecraft:adventure/honey_block_slide", "胶着状态")
			}
			if event.Type == "shield_blocked_arrow" && event.PlayerID == c.player.ID {
				c.UnlockAdvancement("minecraft:story/deflect_arrow", "今天不行，谢谢")
			}
			if event.Type == "trident_hit_entity" && event.PlayerID == c.player.ID {
				c.UnlockAdvancement("minecraft:adventure/throw_trident", "抖包袱")
				if event.Killed {
					c.recordKilledMobAt(event.MobType, event.Position)
				}
			}
			if event.Type == "arrow_hit_entity" && event.PlayerID == c.player.ID {
				c.UnlockAdvancement("minecraft:adventure/shoot_arrow", "用弓箭射点什么")
				if event.Killed {
					c.recordKilledMobAt(event.MobType, event.Position)
					if event.ShotID != 0 && event.ShotID == c.crossbowShotID {
						if c.crossbowShotKills == nil {
							c.crossbowShotKills = make(map[sim.MobType]bool)
						}
						c.crossbowShotKills[event.MobType] = true
						if len(c.crossbowShotKills) >= 5 {
							c.UnlockAdvancement("minecraft:adventure/arbalistic", "劲弩手")
							c.crossbowShotKills = nil
						}
					}
				}
			}
			if event.Type == "ice_ball_hit" && event.PlayerID == c.player.ID && event.Killed {
				c.recordKilledMobAt(event.MobType, event.Position)
				if event.MobType == sim.MobFrostbite {
					c.UnlockAdvancement("minecraft:adventure/what_goes_around_comes_around", "还掷其身")
				}
			}
			if event.Type == "player_teleport" && event.PlayerID == c.player.ID {
				c.camera.X = event.Position.X
				c.camera.Y = event.Position.Y + 1.62
				c.camera.Z = event.Position.Z
				c.publishPlayerSnapshot()
			}
			if event.Type == "item_pickup" && event.PlayerID == c.player.ID {
				c.recordObtainedItem(event.BlockID)
				c.recordEnchantedItemInInventory()
			}
		default:
			return
		}
	}
}

func (c *Client) spawnLoveParticles(position sim.Vec3, count int) {
	if c == nil || count <= 0 {
		return
	}
	for i := 0; i < count; i++ {
		c.particles = append(c.particles, render.Particle{
			X:  position.X + (randFloat()-.5)*.7,
			Y:  position.Y + .8 + randFloat()*.55,
			Z:  position.Z + (randFloat()-.5)*.7,
			Vx: (randFloat() - .5) * .45, Vy: .5 + randFloat()*.7, Vz: (randFloat() - .5) * .45,
			Color: 0xFFFF6688, Life: .7, MaxLife: .7,
		})
	}
}

func (c *Client) recordObtainedItem(itemID int32) {
	c.recordInventoryAdvancementsFor(itemID)
	if cryingObsidian, ok := inventory.ExtendedBlockByName("minecraft:crying_obsidian"); ok && itemID == cryingObsidian.RuntimeID {
		c.UnlockAdvancement("minecraft:nether/obtain_crying_obsidian", "谁在切洋葱？")
		return
	}
	if enderEyeID, ok := inventory.ItemIDByRegistryName("minecraft:ender_eye"); ok && itemID == enderEyeID {
		c.UnlockAdvancement("minecraft:story/follow_ender_eye", "追随末影之眼")
		return
	}
	switch itemID {
	case inventory.ItemCraftingTable:
		c.UnlockAdvancement("minecraft:story/root", "Minecraft")
	case inventory.ItemCobblestone:
		c.UnlockAdvancement("minecraft:story/mine_stone", "石器时代")
	case inventory.ItemStonePickaxe:
		c.UnlockAdvancement("minecraft:story/upgrade_tools", "装配升级")
	case inventory.ItemIronPickaxe:
		c.UnlockAdvancement("minecraft:story/iron_tools", "不再是木镐")
	case inventory.ItemDiamond:
		c.UnlockAdvancement("minecraft:story/mine_diamond", "钻石！")
	case inventory.ItemObsidian:
		c.UnlockAdvancement("minecraft:story/form_obsidian", "冰桶挑战")
	case inventory.ItemLavaBucket:
		c.UnlockAdvancement("minecraft:story/lava_bucket", "热腾腾的膏药")
	case inventory.ItemIronIngot:
		c.UnlockAdvancement("minecraft:story/smelt_iron", "来硬的")
	case inventory.ItemBlazeRod:
		c.UnlockAdvancement("minecraft:nether/obtain_blaze_rod", "与火共舞")
	default:
		if isIronArmorItem(itemID) {
			c.UnlockAdvancement("minecraft:story/obtain_armor", "穿上盔甲")
		} else if isDiamondArmorItem(itemID) {
			c.UnlockAdvancement("minecraft:story/shiny_gear", "钻石护体")
		} else if isStoneToolMaterialItem(itemID) {
			c.UnlockAdvancement("minecraft:story/mine_stone", "石器时代")
		}
	}
}

// recordInventoryAdvancementsFor handles vanilla inventory_changed criteria.
// Keep these separate from the older story triggers so inventory-based
// criteria are evaluated against the item the player just obtained.
func (c *Client) recordInventoryAdvancementsFor(itemID int32) {
	if c == nil {
		return
	}
	itemCriteria := []struct {
		itemID int32
		id     string
	}{
		{inventory.ItemWitherSkeletonSkull, "minecraft:nether/get_wither_skull"},
		{inventory.ItemNetheriteHoe, "minecraft:husbandry/obtain_netherite_hoe"},
		{inventory.ItemElytra, "minecraft:end/elytra"},
		{inventory.ItemDragonBreath, "minecraft:end/dragon_breath"},
		{inventory.ItemAxolotlBucket, "minecraft:husbandry/axolotl_in_a_bucket"},
		{inventory.ItemTadpoleBucket, "minecraft:husbandry/tadpole_in_a_bucket"},
		{inventory.ItemSnifferEgg, "minecraft:husbandry/obtain_sniffer_egg"},
	}
	for _, criterion := range itemCriteria {
		if itemID == criterion.itemID {
			c.UnlockAdvancement(criterion.id, "")
		}
	}
	if ancientDebris, ok := inventory.ExtendedBlockByName("minecraft:ancient_debris"); ok && itemID == ancientDebris.RuntimeID {
		c.UnlockAdvancement("minecraft:nether/obtain_ancient_debris", "")
	}
	if dragonEgg, ok := inventory.ItemIDByRegistryName("minecraft:dragon_egg"); ok && itemID == dragonEgg {
		c.UnlockAdvancement("minecraft:end/dragon_egg", "")
	}
	if c.player == nil || c.player.Inventory == nil {
		return
	}
	needed := [...]int32{inventory.ItemNetheriteHelmet, inventory.ItemNetheriteChestplate, inventory.ItemNetheriteLeggings, inventory.ItemNetheriteBoots}
	for _, required := range needed {
		if !playerInventoryHasItem(c.player.Inventory, required) {
			return
		}
	}
	c.UnlockAdvancement("minecraft:nether/netherite_armor", "")
}

func playerInventoryHasItem(playerInventory *inventory.PlayerInventory, itemID int32) bool {
	if playerInventory == nil || itemID <= 0 {
		return false
	}
	for _, stack := range playerInventory.Slots {
		if stack.ItemID == itemID && stack.Count > 0 {
			return true
		}
	}
	for _, stack := range playerInventory.Armor {
		if stack.ItemID == itemID && stack.Count > 0 {
			return true
		}
	}
	stack := playerInventory.Offhand
	return stack.ItemID == itemID && stack.Count > 0
}

func (c *Client) recordEnchantedItemInInventory() {
	if c == nil || c.player == nil || c.player.Inventory == nil {
		return
	}
	inventory := c.player.Inventory
	for _, stack := range inventory.Slots {
		if stackHasEnchantmentComponent(stack) {
			c.UnlockAdvancement("minecraft:story/enchant_item", "附魔师")
			return
		}
	}
	for _, stack := range inventory.Armor {
		if stackHasEnchantmentComponent(stack) {
			c.UnlockAdvancement("minecraft:story/enchant_item", "附魔师")
			return
		}
	}
	if stackHasEnchantmentComponent(inventory.Offhand) {
		c.UnlockAdvancement("minecraft:story/enchant_item", "附魔师")
	}
}

func stackHasEnchantmentComponent(stack inventory.ItemStack) bool {
	if stack.IsEmpty() || stack.Components == nil {
		return false
	}
	for _, key := range []string{"minecraft:enchantments", "minecraft:stored_enchantments"} {
		component, ok := stack.Components.Get(key).(*nbt.CompoundTag)
		if !ok {
			continue
		}
		levels, ok := component.Get("levels").(*nbt.CompoundTag)
		if ok && len(levels.Value) > 0 {
			return true
		}
	}
	return false
}

func isStoneToolMaterialItem(itemID int32) bool {
	if itemID == inventory.ItemCobblestone {
		return true
	}
	block, ok := inventory.ExtendedBlockByID(itemID)
	return ok && (block.Name == "minecraft:blackstone" || block.Name == "minecraft:cobbled_deepslate")
}

func isIronArmorItem(itemID int32) bool {
	switch itemID {
	case inventory.ItemIronHelmet, inventory.ItemIronChestplate, inventory.ItemIronLeggings, inventory.ItemIronBoots:
		return true
	default:
		return false
	}
}

func isDiamondArmorItem(itemID int32) bool {
	switch itemID {
	case inventory.ItemDiamondHelmet, inventory.ItemDiamondChestplate, inventory.ItemDiamondLeggings, inventory.ItemDiamondBoots:
		return true
	default:
		return false
	}
}

// collectFurnaceOutput transfers a completed smelting result to the cursor and
// records inventory-based advancement criteria only when that transfer succeeds.
func (c *Client) collectFurnaceOutput(pos world.BlockPos) bool {
	if c.engine == nil {
		return false
	}
	collected := false
	var itemID int32
	c.engine.UpdateFurnace(pos, func(furnace inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
		if furnace.OutputSlot.IsEmpty() {
			return furnace
		}
		itemID = furnace.OutputSlot.ItemID
		if c.cursorItem.IsEmpty() {
			c.cursorItem = furnace.OutputSlot
		} else if c.cursorItem.ItemID == itemID && c.cursorItem.Count+furnace.OutputSlot.Count <= inventory.GetMaxStackSize(itemID) {
			c.cursorItem.Count += furnace.OutputSlot.Count
		} else {
			return furnace
		}
		furnace.OutputSlot = inventory.ItemStack{}
		collected = true
		return furnace
	})
	if collected {
		c.recordObtainedItem(itemID)
	}
	return collected
}

var (
	frostbiteTextureOnce  sync.Once
	frostbiteTextureImage *render.RawImage
)

func frostbiteEntityTexture() *render.RawImage {
	frostbiteTextureOnce.Do(func() {
		base, baseOK := render.GetOfficialImage("entity/zombie/frostbite.png")
		layer, layerOK := render.GetOfficialImage("entity/zombie/frostbite_outer_layer.png")
		if baseOK && layerOK {
			frostbiteTextureImage = render.CompositeTextureLayer(base, layer)
		}
		if frostbiteTextureImage == nil && baseOK {
			frostbiteTextureImage = base
		}
	})
	return frostbiteTextureImage
}

func sulfurCubeOuterTexture(size int32) string {
	if size <= 1 {
		return "entity/sulfur_cube/sulfur_cube_outer_small.png"
	}
	return "entity/sulfur_cube/sulfur_cube_outer.png"
}

func sulfurCubeInnerTexture(size int32) string {
	if size <= 1 {
		return "entity/sulfur_cube/sulfur_cube_inner_small.png"
	}
	return "entity/sulfur_cube/sulfur_cube_inner.png"
}

func (c *Client) drawMob(m *sim.MobEntity) {
	pos := m.Position
	dist := math.Hypot(math.Hypot(c.camera.X-pos.X, c.camera.Y-pos.Y), c.camera.Z-pos.Z)
	if dist > 64.0 {
		return
	}

	yaw := float64(m.Yaw)
	pitch := float64(m.Pitch)
	hurtFlash := m.IsHurt()

	// Leg-swing animation: pitch angle in degrees alternating dynamically
	walkSwing := 0.0
	if m.IsMoving || math.Hypot(m.Velocity.X, m.Velocity.Z) > 0.005 {
		walkSwing = math.Sin(float64(m.WalkDistance)*2.6) * 32.0
	}

	radY := yaw * math.Pi / 180.0
	cosY, sinY := math.Cos(radY), math.Sin(radY)

	var mobTex *render.RawImage
	switch m.Type {
	case sim.MobZombie:
		mobTex, _ = render.GetOfficialImage("entity/zombie/zombie.png")
	case sim.MobHusk:
		mobTex, _ = render.GetOfficialImage("entity/zombie/husk.png")
	case sim.MobZombieVillager:
		mobTex, _ = render.GetOfficialImage("entity/zombie/zombie_villager.png")
		if mobTex == nil {
			// Keep the entity textured when the matching variant asset is not bundled.
			mobTex, _ = render.GetOfficialImage("entity/zombie/zombie.png")
		}
	case sim.MobFrostbite:
		mobTex = frostbiteEntityTexture()
	case sim.MobSulfurCube:
		mobTex, _ = render.GetOfficialImage(sulfurCubeOuterTexture(m.SulfurCubeSize))
	case sim.MobSkeleton:
		mobTex, _ = render.GetOfficialImage("entity/skeleton/skeleton.png")
	case sim.MobStray:
		mobTex, _ = render.GetOfficialImage("entity/skeleton/stray.png")
	case sim.MobCreeper:
		mobTex, _ = render.GetOfficialImage("entity/creeper/creeper.png")
	case sim.MobCow, sim.MobMooshroom:
		mobTex, _ = render.GetOfficialImage("entity/cow/cow.png")
	case sim.MobSlime:
		mobTex = nil
	case sim.MobPig:
		mobTex, _ = render.GetOfficialImage("entity/pig/pig.png")
	case sim.MobSheep:
		mobTex, _ = render.GetOfficialImage("entity/sheep/sheep.png")
	case sim.MobChicken:
		mobTex, _ = render.GetOfficialImage("entity/chicken/chicken.png")
	case sim.MobEnderman:
		mobTex, _ = render.GetOfficialImage("entity/enderman/enderman.png")
	case sim.MobSpider:
		mobTex, _ = render.GetOfficialImage("entity/spider/spider.png")
	case sim.MobCaveSpider:
		mobTex, _ = render.GetOfficialImage("entity/spider/cave_spider.png")
	case sim.MobSilverfish:
		mobTex, _ = render.GetOfficialImage("entity/silverfish/silverfish.png")
	case sim.MobRabbit:
		mobTex, _ = render.GetOfficialImage(rabbitTexturePath(m.RabbitVariant))
	case sim.MobBat:
		mobTex, _ = render.GetOfficialImage("entity/bat/bat.png")
	case sim.MobTurtle:
		mobTex, _ = render.GetOfficialImage("entity/turtle/turtle.png")
	case sim.MobBee:
		path := "entity/bee/bee.png"
		if m.BeeAngry {
			path = "entity/bee/bee_angry.png"
		}
		if m.BeeHasNectar {
			if m.BeeAngry {
				path = "entity/bee/bee_angry_nectar.png"
			} else {
				path = "entity/bee/bee_nectar.png"
			}
		}
		mobTex, _ = render.GetOfficialImage(path)
	}

	tint := uint32(0)
	if hurtFlash {
		tint = 0xFFFF2222
	} else if m.GlowingTicks > 0 {
		tint = 0xFF79F6FF
	}

	switch m.Type {
	case sim.MobArmorStand:
		c.drawArmorStandModel(pos.X, pos.Y, pos.Z, yaw)
	case sim.MobSlime:
		side := 0.51 * float64(m.SlimeSize)
		c.render3DBox(pos.X, pos.Y+side/2, pos.Z, side/2, side/2, side/2, yaw, 0, 0xFF75C936, 0xFF3F8A1E, 0xFF5EB52B)
		frontX, frontZ := 0.51*side*sinY, 0.51*side*cosY
		eyeSize := 0.045 * float64(m.SlimeSize)
		eyeY := pos.Y + side*0.68
		for _, offset := range []float64{-side * 0.2, side * 0.2} {
			c.render3DBox(pos.X+frontX+offset*cosY, eyeY, pos.Z+frontZ-offset*sinY, eyeSize, eyeSize, eyeSize/2, yaw, 0, 0xFF102A09, 0xFF102A09, 0xFF102A09)
		}
	case sim.MobSulfurCube:
		size := 0.245 * float64(m.SulfurCubeSize)
		inner, _ := render.GetOfficialImage(sulfurCubeInnerTexture(m.SulfurCubeSize))
		outer := mobTex
		if inner != nil && inner.Width > 0 && inner.Height > 0 {
			uv := makeUniformFaceUV(float32(inner.Width), float32(inner.Height), 0, 0, float32(inner.Width), float32(inner.Height))
			c.renderTextured3DBox(pos.X, pos.Y+size, pos.Z, size, size, size, yaw, 0, inner, uv, [6]uint32{0xFFB3A37C, 0xFF6F6047, 0xFFE2D0A1, 0xFF918061, 0xFFBEAF8C, 0xFF897A5B}, tint)
		}
		if outer != nil && outer.Width > 0 && outer.Height > 0 {
			uv := makeUniformFaceUV(float32(outer.Width), float32(outer.Height), 0, 0, float32(outer.Width), float32(outer.Height))
			c.renderTextured3DBox(pos.X, pos.Y+size, pos.Z, size, size, size, yaw, 0, outer, uv, [6]uint32{0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF}, tint)
		}
	case sim.MobZombie, sim.MobHusk, sim.MobZombieVillager, sim.MobFrostbite:
		headUV := makeBoxFaceUVs(64, 64, [4]float32{8, 0, 16, 8}, [4]float32{16, 0, 24, 8}, [4]float32{24, 8, 32, 16}, [4]float32{8, 8, 16, 16}, [4]float32{16, 8, 24, 16}, [4]float32{0, 8, 8, 16})
		fbHead := [6]uint32{0xFF325424, 0xFF325424, 0xFF325424, 0xFF4C7838, 0xFF4C7838, 0xFF4C7838}
		c.renderTextured3DBox(pos.X, pos.Y+1.45, pos.Z, 0.22, 0.22, 0.22, yaw, pitch, mobTex, headUV, fbHead, tint)
		if m.Type == sim.MobZombieVillager {
			noseUV := makeUniformFaceUV(64, 64, 24, 0, 28, 4)
			noseX, noseZ := 0.24*sinY, 0.24*cosY
			c.renderTextured3DBox(pos.X+noseX, pos.Y+1.40, pos.Z+noseZ, 0.0625, 0.125, 0.0625, yaw, pitch, mobTex, noseUV, fbHead, tint)
		}

		torsoUV := makeBoxFaceUVs(64, 64, [4]float32{20, 16, 28, 20}, [4]float32{28, 16, 36, 20}, [4]float32{32, 20, 40, 32}, [4]float32{20, 20, 28, 32}, [4]float32{16, 20, 20, 32}, [4]float32{28, 20, 32, 32})
		fbTorso := [6]uint32{0xFF2E8690, 0xFF2E8690, 0xFF2E8690, 0xFF2E8690, 0xFF2E8690, 0xFF2E8690}
		c.renderTextured3DBox(pos.X, pos.Y+0.88, pos.Z, 0.24, 0.35, 0.12, yaw, 0, mobTex, torsoUV, fbTorso, tint)

		armOffX := 0.35 * cosY
		armOffZ := -0.35 * sinY
		forwardX := 0.25 * sinY
		forwardZ := 0.25 * cosY
		armBob := math.Sin(float64(m.WalkDistance)*1.3) * 5.0
		armUV := makeUniformFaceUV(64, 64, 44, 20, 48, 32)
		fbArm := [6]uint32{0xFF2E8690, 0xFF4C7838, 0xFF2E8690, 0xFF4C7838, 0xFF2E8690, 0xFF2E8690}
		c.renderTextured3DBox(pos.X-armOffX+forwardX, pos.Y+0.88, pos.Z-armOffZ+forwardZ, 0.11, 0.12, 0.35, yaw, armBob, mobTex, armUV, fbArm, tint)
		c.renderTextured3DBox(pos.X+armOffX+forwardX, pos.Y+0.88, pos.Z+armOffZ+forwardZ, 0.11, 0.12, 0.35, yaw, -armBob, mobTex, armUV, fbArm, tint)

		legOffX := 0.12 * cosY
		legOffZ := -0.12 * sinY
		legUV := makeUniformFaceUV(64, 64, 4, 20, 8, 32)
		fbLeg := [6]uint32{0xFF2A3663, 0xFF2A3663, 0xFF2A3663, 0xFF2A3663, 0xFF2A3663, 0xFF2A3663}
		c.renderTextured3DBox(pos.X-legOffX, pos.Y+0.36, pos.Z-legOffZ, 0.11, 0.35, 0.12, yaw, -walkSwing, mobTex, legUV, fbLeg, tint)
		c.renderTextured3DBox(pos.X+legOffX, pos.Y+0.36, pos.Z+legOffZ, 0.11, 0.35, 0.12, yaw, walkSwing, mobTex, legUV, fbLeg, tint)
		if m.Type == sim.MobFrostbite && m.IceBallAmmo > 0 {
			if iceBallTex, ok := render.GetOfficialImage("item/snowball.png"); ok && iceBallTex != nil && iceBallTex.Width > 0 && iceBallTex.Height > 0 {
				ballUV := makeUniformFaceUV(float32(iceBallTex.Width), float32(iceBallTex.Height), 0, 0, float32(iceBallTex.Width), float32(iceBallTex.Height))
				c.renderTextured3DBox(pos.X+armOffX+forwardX, pos.Y+0.82, pos.Z+armOffZ+forwardZ, 0.075, 0.075, 0.075, yaw, 0, iceBallTex, ballUV, [6]uint32{0xFFD5F5FF, 0xFF8ACBE8, 0xFFD5F5FF, 0xFFD5F5FF, 0xFFD5F5FF, 0xFFD5F5FF}, tint)
			}
		}

	case sim.MobSkeleton, sim.MobStray:
		headUV := makeBoxFaceUVs(64, 32, [4]float32{8, 0, 16, 8}, [4]float32{16, 0, 24, 8}, [4]float32{24, 8, 32, 16}, [4]float32{8, 8, 16, 16}, [4]float32{16, 8, 24, 16}, [4]float32{0, 8, 8, 16})
		fbBone := [6]uint32{0xFFE8E8E8, 0xFFE8E8E8, 0xFFE8E8E8, 0xFFE8E8E8, 0xFFE8E8E8, 0xFFE8E8E8}
		c.renderTextured3DBox(pos.X, pos.Y+1.45, pos.Z, 0.20, 0.20, 0.20, yaw, pitch, mobTex, headUV, fbBone, tint)

		torsoUV := makeBoxFaceUVs(64, 32, [4]float32{20, 16, 28, 20}, [4]float32{28, 16, 36, 20}, [4]float32{32, 20, 40, 32}, [4]float32{20, 20, 28, 32}, [4]float32{16, 20, 20, 32}, [4]float32{28, 20, 32, 32})
		c.renderTextured3DBox(pos.X, pos.Y+0.88, pos.Z, 0.20, 0.35, 0.10, yaw, 0, mobTex, torsoUV, fbBone, tint)

		armOffX := 0.30 * cosY
		armOffZ := -0.30 * sinY
		forwardX := 0.20 * sinY
		forwardZ := 0.20 * cosY
		limbUV := makeUniformFaceUV(64, 32, 0, 20, 4, 32)
		c.renderTextured3DBox(pos.X-armOffX+forwardX, pos.Y+0.88, pos.Z-armOffZ+forwardZ, 0.08, 0.08, 0.35, yaw, 0, mobTex, limbUV, fbBone, tint)
		c.renderTextured3DBox(pos.X+armOffX+forwardX, pos.Y+0.88, pos.Z+armOffZ+forwardZ, 0.08, 0.08, 0.35, yaw, 0, mobTex, limbUV, fbBone, tint)

		legOffX := 0.10 * cosY
		legOffZ := -0.10 * sinY
		c.renderTextured3DBox(pos.X-legOffX, pos.Y+0.36, pos.Z-legOffZ, 0.08, 0.35, 0.08, yaw, -walkSwing, mobTex, limbUV, fbBone, tint)
		c.renderTextured3DBox(pos.X+legOffX, pos.Y+0.36, pos.Z+legOffZ, 0.08, 0.35, 0.08, yaw, walkSwing, mobTex, limbUV, fbBone, tint)

	case sim.MobCreeper:
		creeperTint := tint
		if m.FuseTicks > 0 && (m.FuseTicks%4 < 2) {
			creeperTint = 0xFFFFFFFF
		}
		headUV := makeBoxFaceUVs(64, 32, [4]float32{8, 0, 16, 8}, [4]float32{16, 0, 24, 8}, [4]float32{24, 8, 32, 16}, [4]float32{8, 8, 16, 16}, [4]float32{16, 8, 24, 16}, [4]float32{0, 8, 8, 16})
		fbCreeperHead := [6]uint32{0xFF48B33B, 0xFF48B33B, 0xFF48B33B, 0xFF48B33B, 0xFF48B33B, 0xFF48B33B}
		c.renderTextured3DBox(pos.X, pos.Y+1.35, pos.Z, 0.22, 0.22, 0.22, yaw, pitch, mobTex, headUV, fbCreeperHead, creeperTint)

		bodyUV := makeUniformFaceUV(64, 32, 20, 20, 24, 32)
		fbCreeperBody := [6]uint32{0xFF3DA330, 0xFF3DA330, 0xFF3DA330, 0xFF3DA330, 0xFF3DA330, 0xFF3DA330}
		c.renderTextured3DBox(pos.X, pos.Y+0.75, pos.Z, 0.20, 0.38, 0.12, yaw, 0, mobTex, bodyUV, fbCreeperBody, creeperTint)

		footUV := makeUniformFaceUV(64, 32, 4, 20, 8, 26)
		fbFoot := [6]uint32{0xFF359428, 0xFF359428, 0xFF359428, 0xFF359428, 0xFF359428, 0xFF359428}
		for i, f := range [][2]float64{{-0.12, 0.12}, {0.12, 0.12}, {-0.12, -0.12}, {0.12, -0.12}} {
			fx := f[0]*cosY + f[1]*sinY
			fz := -f[0]*sinY + f[1]*cosY
			legPitch := walkSwing
			if i%2 == 1 {
				legPitch = -walkSwing
			}
			c.renderTextured3DBox(pos.X+fx, pos.Y+0.18, pos.Z+fz, 0.08, 0.18, 0.08, yaw, legPitch, mobTex, footUV, fbFoot, creeperTint)
		}

	case sim.MobPig:
		bodyUV := makeBoxFaceUVs(64, 64, [4]float32{36, 16, 46, 32}, [4]float32{54, 16, 64, 32}, [4]float32{36, 8, 46, 16}, [4]float32{46, 8, 56, 16}, [4]float32{28, 16, 36, 32}, [4]float32{46, 16, 54, 32})
		fbPigBody := [6]uint32{0xFFF0A0A0, 0xFFF0A0A0, 0xFFF0A0A0, 0xFFF0A0A0, 0xFFF0A0A0, 0xFFF0A0A0}
		c.renderTextured3DBox(pos.X, pos.Y+0.625, pos.Z, 0.3125, 0.25, 0.50, yaw, 0, mobTex, bodyUV, fbPigBody, tint)

		frontX := 0.60 * sinY
		frontZ := 0.60 * cosY
		headUV := makeBoxFaceUVs(64, 64, [4]float32{8, 0, 16, 8}, [4]float32{16, 0, 24, 8}, [4]float32{24, 8, 32, 16}, [4]float32{8, 8, 16, 16}, [4]float32{0, 8, 8, 16}, [4]float32{16, 8, 24, 16})
		fbPigHead := [6]uint32{0xFFF0A0A0, 0xFFF0A0A0, 0xFFF0A0A0, 0xFFF0A0A0, 0xFFF0A0A0, 0xFFF0A0A0}
		c.renderTextured3DBox(pos.X+frontX, pos.Y+0.625, pos.Z+frontZ, 0.25, 0.25, 0.25, yaw, pitch, mobTex, headUV, fbPigHead, tint)

		snoutX := 0.86 * sinY
		snoutZ := 0.86 * cosY
		snoutUV := makeBoxFaceUVs(64, 64, [4]float32{17, 16, 21, 17}, [4]float32{21, 16, 25, 17}, [4]float32{22, 17, 26, 20}, [4]float32{17, 17, 21, 20}, [4]float32{16, 17, 17, 20}, [4]float32{21, 17, 22, 20})
		fbSnout := [6]uint32{0xFFD06868, 0xFFE88A8A, 0xFFE88A8A, 0xFFD06868, 0xFFE88A8A, 0xFFE88A8A}
		c.renderTextured3DBox(pos.X+snoutX, pos.Y+0.54, pos.Z+snoutZ, 0.125, 0.09375, 0.03125, yaw, pitch, mobTex, snoutUV, fbSnout, tint)

		tailX := 0.50 * sinY
		tailZ := 0.50 * cosY
		c.render3DBox(pos.X-tailX, pos.Y+0.68, pos.Z-tailZ, 0.04, 0.06, 0.04, yaw, 30.0, 0xFFE88A8A, 0xFFE88A8A, 0xFFE88A8A)

		legs := [][2]float64{
			{-0.18, 0.30},
			{0.18, 0.30},
			{-0.18, -0.30},
			{0.18, -0.30},
		}
		legUV := makeBoxFaceUVs(64, 64, [4]float32{4, 16, 8, 20}, [4]float32{8, 16, 12, 20}, [4]float32{12, 20, 16, 26}, [4]float32{4, 20, 8, 26}, [4]float32{0, 20, 4, 26}, [4]float32{8, 20, 12, 26})
		fbPigLeg := [6]uint32{0xFFE08E8E, 0xFFE08E8E, 0xFFE08E8E, 0xFFE08E8E, 0xFFE08E8E, 0xFFE08E8E}
		for i, f := range legs {
			lx := f[0]*cosY + f[1]*sinY
			lz := -f[0]*sinY + f[1]*cosY
			legPitch := walkSwing
			if i == 1 || i == 2 {
				legPitch = -walkSwing
			}
			c.renderTextured3DBox(pos.X+lx, pos.Y+0.1875, pos.Z+lz, 0.125, 0.1875, 0.125, yaw, legPitch, mobTex, legUV, fbPigLeg, tint)
		}

	case sim.MobCow, sim.MobMooshroom:
		bodyUV := makeBoxFaceUVs(64, 64, [4]float32{28, 14, 40, 32}, [4]float32{50, 14, 62, 32}, [4]float32{28, 4, 40, 14}, [4]float32{40, 4, 52, 14}, [4]float32{18, 14, 28, 32}, [4]float32{40, 14, 50, 32})
		fbCowBody := [6]uint32{0xFF5A4432, 0xFFE5E5E5, 0xFF5A4432, 0xFF5A4432, 0xFF5A4432, 0xFF5A4432}
		c.renderTextured3DBox(pos.X, pos.Y+1.0625, pos.Z, 0.375, 0.3125, 0.5625, yaw, 0, mobTex, bodyUV, fbCowBody, tint)

		udderZ := -0.28 * cosY
		udderX := 0.28 * sinY
		c.render3DBox(pos.X-udderX, pos.Y+0.78, pos.Z-udderZ, 0.12, 0.08, 0.12, yaw, 0, 0xFFECA0A0, 0xFFECA0A0, 0xFFECA0A0)

		frontX := 0.74 * sinY
		frontZ := 0.74 * cosY
		headUV := makeBoxFaceUVs(64, 64, [4]float32{6, 0, 14, 6}, [4]float32{14, 0, 22, 6}, [4]float32{20, 6, 28, 14}, [4]float32{6, 6, 14, 14}, [4]float32{0, 6, 6, 14}, [4]float32{14, 6, 20, 14})
		fbCowHead := [6]uint32{0xFF5A4432, 0xFF5A4432, 0xFF5A4432, 0xFF5A4432, 0xFF5A4432, 0xFF5A4432}
		c.renderTextured3DBox(pos.X+frontX, pos.Y+1.18, pos.Z+frontZ, 0.25, 0.25, 0.1875, yaw, pitch, mobTex, headUV, fbCowHead, tint)

		muzzleX := 0.98 * sinY
		muzzleZ := 0.98 * cosY
		muzzleUV := makeBoxFaceUVs(64, 64, [4]float32{1, 0, 5, 2}, [4]float32{5, 0, 9, 2}, [4]float32{1, 2, 5, 5}, [4]float32{1, 2, 5, 5}, [4]float32{0, 2, 1, 5}, [4]float32{5, 2, 6, 5})
		fbMuzzle := [6]uint32{0xFF7D7D7D, 0xFF7D7D7D, 0xFF7D7D7D, 0xFF7D7D7D, 0xFF7D7D7D, 0xFF7D7D7D}
		c.renderTextured3DBox(pos.X+muzzleX, pos.Y+1.05, pos.Z+muzzleZ, 0.16, 0.10, 0.06, yaw, pitch, mobTex, muzzleUV, fbMuzzle, tint)

		c.render3DBox(pos.X+frontX-0.22*cosY, pos.Y+1.43, pos.Z+frontZ+0.22*sinY, 0.03, 0.08, 0.03, yaw, 0, 0xFFCCCCCC, 0xFFCCCCCC, 0xFFCCCCCC)
		c.render3DBox(pos.X+frontX+0.22*cosY, pos.Y+1.43, pos.Z+frontZ-0.22*sinY, 0.03, 0.08, 0.03, yaw, 0, 0xFFCCCCCC, 0xFFCCCCCC, 0xFFCCCCCC)

		legs := [][2]float64{
			{-0.24, 0.34},
			{0.24, 0.34},
			{-0.24, -0.36},
			{0.24, -0.36},
		}
		legUV := makeBoxFaceUVs(64, 64, [4]float32{4, 16, 8, 20}, [4]float32{8, 16, 12, 20}, [4]float32{12, 20, 16, 32}, [4]float32{4, 20, 8, 32}, [4]float32{0, 20, 4, 32}, [4]float32{8, 20, 12, 32})
		fbCowLeg := [6]uint32{0xFF423225, 0xFF221810, 0xFF423225, 0xFF423225, 0xFF423225, 0xFF423225}
		for i, f := range legs {
			lx := f[0]*cosY + f[1]*sinY
			lz := -f[0]*sinY + f[1]*cosY
			legPitch := walkSwing
			if i == 1 || i == 2 {
				legPitch = -walkSwing
			}
			c.renderTextured3DBox(pos.X+lx, pos.Y+0.375, pos.Z+lz, 0.125, 0.375, 0.125, yaw, legPitch, mobTex, legUV, fbCowLeg, tint)
		}
		if m.Type == sim.MobMooshroom {
			cap := uint32(0xFFB52F2F)
			stem := uint32(0xFFE8D7B8)
			for _, mushroom := range [][2]float64{{-0.18, 0}, {0.18, 0}, {0, -0.20}} {
				c.render3DBox(pos.X+mushroom[0], pos.Y+1.35, pos.Z+mushroom[1], 0.10, 0.08, 0.10, yaw, 0, cap, cap, cap)
				c.render3DBox(pos.X+mushroom[0], pos.Y+1.29, pos.Z+mushroom[1], 0.035, 0.08, 0.035, yaw, 0, stem, stem, stem)
			}
		}

	case sim.MobSheep:
		woolUV := makeBoxFaceUVs(64, 32, [4]float32{28, 16, 40, 28}, [4]float32{40, 16, 52, 28}, [4]float32{40, 28, 52, 32}, [4]float32{28, 28, 40, 32}, [4]float32{22, 28, 28, 32}, [4]float32{52, 28, 58, 32})
		fbSheepBody := [6]uint32{0xFFEFEFEF, 0xFFD6D6D6, 0xFFEFEFEF, 0xFFEFEFEF, 0xFFEFEFEF, 0xFFEFEFEF}
		bodyWidth, bodyHeight, bodyLength := 0.30, 0.26, 0.42
		if m.Sheared {
			bodyWidth, bodyHeight, bodyLength = 0.24, 0.18, 0.36
			fbSheepBody = [6]uint32{0xFFC6A48C, 0xFFB9937A, 0xFFC6A48C, 0xFFC6A48C, 0xFFC6A48C, 0xFFC6A48C}
		}
		c.renderTextured3DBox(pos.X, pos.Y+0.65, pos.Z, bodyWidth, bodyHeight, bodyLength, yaw, 0, mobTex, woolUV, fbSheepBody, tint)

		frontX := 0.58 * sinY
		frontZ := 0.58 * cosY
		headUV := makeBoxFaceUVs(64, 32, [4]float32{6, 0, 12, 6}, [4]float32{12, 0, 18, 6}, [4]float32{18, 6, 24, 12}, [4]float32{6, 6, 12, 12}, [4]float32{0, 6, 6, 12}, [4]float32{12, 6, 18, 12})
		fbSheepHead := [6]uint32{0xFFD8C0A8, 0xFFD8C0A8, 0xFFD8C0A8, 0xFFD8C0A8, 0xFFD8C0A8, 0xFFD8C0A8}
		c.renderTextured3DBox(pos.X+frontX, pos.Y+0.90, pos.Z+frontZ, 0.16, 0.16, 0.16, yaw, pitch, mobTex, headUV, fbSheepHead, tint)
		c.render3DBox(pos.X+frontX, pos.Y+1.02, pos.Z+frontZ, 0.17, 0.06, 0.15, yaw, pitch, 0xFFEFEFEF, 0xFFEFEFEF, 0xFFEFEFEF)

		legs := [][2]float64{
			{-0.15, 0.24},
			{0.15, 0.24},
			{-0.15, -0.24},
			{0.15, -0.24},
		}
		legUV := makeUniformFaceUV(64, 32, 0, 16, 4, 26)
		fbSheepLeg := [6]uint32{0xFFBBA088, 0xFF4A3828, 0xFFBBA088, 0xFFBBA088, 0xFFBBA088, 0xFFBBA088}
		for i, f := range legs {
			lx := f[0]*cosY + f[1]*sinY
			lz := -f[0]*sinY + f[1]*cosY
			legPitch := walkSwing
			if i == 1 || i == 2 {
				legPitch = -walkSwing
			}
			c.renderTextured3DBox(pos.X+lx, pos.Y+0.20, pos.Z+lz, 0.07, 0.20, 0.07, yaw, legPitch, mobTex, legUV, fbSheepLeg, tint)
		}

	case sim.MobChicken:
		bodyUV := makeBoxFaceUVs(64, 32, [4]float32{16, 9, 22, 17}, [4]float32{22, 9, 28, 17}, [4]float32{22, 17, 28, 22}, [4]float32{16, 17, 22, 22}, [4]float32{10, 17, 16, 22}, [4]float32{28, 17, 34, 22})
		fbChickenBody := [6]uint32{0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF}
		c.renderTextured3DBox(pos.X, pos.Y+0.28, pos.Z, 0.14, 0.12, 0.18, yaw, 0, mobTex, bodyUV, fbChickenBody, tint)

		wingFlap := 0.0
		if walkSwing != 0 || m.Velocity.Y != 0 {
			wingFlap = math.Sin(float64(m.WalkDistance)*4.5) * 22.0
		}
		wingUV := makeUniformFaceUV(64, 32, 24, 13, 26, 17)
		fbWing := [6]uint32{0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF}
		c.renderTextured3DBox(pos.X-0.16*cosY, pos.Y+0.30, pos.Z+0.16*sinY, 0.03, 0.10, 0.14, yaw, wingFlap, mobTex, wingUV, fbWing, tint)
		c.renderTextured3DBox(pos.X+0.16*cosY, pos.Y+0.30, pos.Z-0.16*sinY, 0.03, 0.10, 0.14, yaw, -wingFlap, mobTex, wingUV, fbWing, tint)

		frontX := 0.18 * sinY
		frontZ := 0.18 * cosY
		headUV := makeBoxFaceUVs(64, 32, [4]float32{3, 0, 6, 3}, [4]float32{6, 0, 9, 3}, [4]float32{9, 3, 12, 9}, [4]float32{3, 3, 6, 9}, [4]float32{0, 3, 3, 9}, [4]float32{6, 3, 9, 9})
		fbChickenHead := [6]uint32{0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF}
		c.renderTextured3DBox(pos.X+frontX, pos.Y+0.44, pos.Z+frontZ, 0.08, 0.14, 0.08, yaw, pitch, mobTex, headUV, fbChickenHead, tint)

		c.render3DBox(pos.X+frontX, pos.Y+0.56, pos.Z+frontZ, 0.03, 0.05, 0.06, yaw, pitch, 0xFFFF2020, 0xFFFF2020, 0xFFFF2020)

		beakX := 0.26 * sinY
		beakZ := 0.26 * cosY
		beakUV := makeBoxFaceUVs(64, 32, [4]float32{15, 0, 19, 2}, [4]float32{19, 0, 23, 2}, [4]float32{15, 2, 19, 4}, [4]float32{15, 2, 19, 4}, [4]float32{14, 2, 15, 4}, [4]float32{19, 2, 20, 4})
		fbBeak := [6]uint32{0xFFFFB010, 0xFFFFB010, 0xFFFFB010, 0xFFFFB010, 0xFFFFB010, 0xFFFFB010}
		c.renderTextured3DBox(pos.X+beakX, pos.Y+0.44, pos.Z+beakZ, 0.06, 0.04, 0.04, yaw, pitch, mobTex, beakUV, fbBeak, tint)
		c.render3DBox(pos.X+beakX, pos.Y+0.38, pos.Z+beakZ, 0.03, 0.04, 0.03, yaw, pitch, 0xFFFF2020, 0xFFFF2020, 0xFFFF2020)

		legOffX := 0.06 * cosY
		legOffZ := -0.06 * sinY
		legUV := makeUniformFaceUV(64, 32, 26, 0, 28, 4)
		fbLeg := [6]uint32{0xFFFFB010, 0xFFFFB010, 0xFFFFB010, 0xFFFFB010, 0xFFFFB010, 0xFFFFB010}
		c.renderTextured3DBox(pos.X-legOffX, pos.Y+0.08, pos.Z-legOffZ, 0.02, 0.08, 0.03, yaw, -walkSwing*1.4, mobTex, legUV, fbLeg, tint)
		c.renderTextured3DBox(pos.X+legOffX, pos.Y+0.08, pos.Z+legOffZ, 0.02, 0.08, 0.03, yaw, walkSwing*1.4, mobTex, legUV, fbLeg, tint)

	case sim.MobEnderman:
		headUV := makeBoxFaceUVs(64, 32, [4]float32{8, 0, 16, 8}, [4]float32{16, 0, 24, 8}, [4]float32{24, 8, 32, 16}, [4]float32{8, 8, 16, 16}, [4]float32{0, 8, 8, 16}, [4]float32{16, 8, 24, 16})
		fbEnder := [6]uint32{0xFF161616, 0xFF101010, 0xFF141414, 0xFF141414, 0xFF141414, 0xFF141414}
		c.renderTextured3DBox(pos.X, pos.Y+2.50, pos.Z, 0.16, 0.16, 0.16, yaw, pitch, mobTex, headUV, fbEnder, tint)

		// Glowing purple eyes
		eyeOffX := 0.06 * cosY
		eyeOffZ := -0.06 * sinY
		eyeFwdX := 0.17 * sinY
		eyeFwdZ := 0.17 * cosY
		c.render3DBox(pos.X-eyeOffX+eyeFwdX, pos.Y+2.50, pos.Z-eyeOffZ+eyeFwdZ, 0.03, 0.02, 0.02, yaw, pitch, 0xFFCC22DD, 0xFFCC22DD, 0xFFCC22DD)
		c.render3DBox(pos.X+eyeOffX+eyeFwdX, pos.Y+2.50, pos.Z+eyeOffZ+eyeFwdZ, 0.03, 0.02, 0.02, yaw, pitch, 0xFFCC22DD, 0xFFCC22DD, 0xFFCC22DD)

		torsoUV := makeUniformFaceUV(64, 32, 20, 16, 28, 28)
		c.renderTextured3DBox(pos.X, pos.Y+1.85, pos.Z, 0.16, 0.45, 0.10, yaw, 0, mobTex, torsoUV, fbEnder, tint)

		armOffX := 0.22 * cosY
		armOffZ := -0.22 * sinY
		armBob := math.Sin(float64(m.WalkDistance)*1.2) * 15.0
		limbUV := makeUniformFaceUV(64, 32, 56, 0, 60, 30)
		c.renderTextured3DBox(pos.X-armOffX, pos.Y+1.60, pos.Z-armOffZ, 0.05, 0.65, 0.05, yaw, -armBob, mobTex, limbUV, fbEnder, tint)
		c.renderTextured3DBox(pos.X+armOffX, pos.Y+1.60, pos.Z+armOffZ, 0.05, 0.65, 0.05, yaw, armBob, mobTex, limbUV, fbEnder, tint)

		legOffX := 0.08 * cosY
		legOffZ := -0.08 * sinY
		c.renderTextured3DBox(pos.X-legOffX, pos.Y+0.75, pos.Z-legOffZ, 0.05, 0.75, 0.05, yaw, -walkSwing*0.8, mobTex, limbUV, fbEnder, tint)
		c.renderTextured3DBox(pos.X+legOffX, pos.Y+0.75, pos.Z+legOffZ, 0.05, 0.75, 0.05, yaw, walkSwing*0.8, mobTex, limbUV, fbEnder, tint)

	case sim.MobSpider, sim.MobCaveSpider:
		fbSpider := [6]uint32{0xFF242020, 0xFF1C1818, 0xFF221E1E, 0xFF221E1E, 0xFF221E1E, 0xFF221E1E}
		spiderScale := 1.0
		if m.Type == sim.MobCaveSpider {
			spiderScale = 0.6
		}
		// Thorax (central body)
		bodyUV := makeUniformFaceUV(64, 32, 0, 0, 16, 12)
		c.renderTextured3DBox(pos.X, pos.Y+0.35*spiderScale, pos.Z, 0.18*spiderScale, 0.16*spiderScale, 0.18*spiderScale, yaw, 0, mobTex, bodyUV, fbSpider, tint)

		// Head (front)
		headX := 0.32 * spiderScale * sinY
		headZ := 0.32 * spiderScale * cosY
		headUV := makeUniformFaceUV(64, 32, 32, 4, 48, 16)
		c.renderTextured3DBox(pos.X+headX, pos.Y+0.35*spiderScale, pos.Z+headZ, 0.16*spiderScale, 0.14*spiderScale, 0.16*spiderScale, yaw, pitch, mobTex, headUV, fbSpider, tint)

		// Red Spider Eyes
		eyeOffX := 0.06 * spiderScale * cosY
		eyeOffZ := -0.06 * spiderScale * sinY
		eyeFwdX := 0.47 * spiderScale * sinY
		eyeFwdZ := 0.47 * spiderScale * cosY
		c.render3DBox(pos.X-eyeOffX+eyeFwdX, pos.Y+0.37*spiderScale, pos.Z-eyeOffZ+eyeFwdZ, 0.03*spiderScale, 0.02*spiderScale, 0.02*spiderScale, yaw, pitch, 0xFFFF1515, 0xFFFF1515, 0xFFFF1515)
		c.render3DBox(pos.X+eyeOffX+eyeFwdX, pos.Y+0.37*spiderScale, pos.Z+eyeOffZ+eyeFwdZ, 0.03*spiderScale, 0.02*spiderScale, 0.02*spiderScale, yaw, pitch, 0xFFFF1515, 0xFFFF1515, 0xFFFF1515)

		// Abdomen (rear)
		abX := -0.36 * spiderScale * sinY
		abZ := -0.36 * spiderScale * cosY
		abUV := makeUniformFaceUV(64, 32, 0, 12, 24, 32)
		c.renderTextured3DBox(pos.X+abX, pos.Y+0.42*spiderScale, pos.Z+abZ, 0.28*spiderScale, 0.22*spiderScale, 0.34*spiderScale, yaw, 0, mobTex, abUV, fbSpider, tint)

		// 8 Angled Legs (4 per side)
		legUV := makeUniformFaceUV(64, 32, 18, 0, 24, 16)
		legSpacings := []float64{-0.18, -0.06, 0.06, 0.18}
		for i, off := range legSpacings {
			sideYaw := 55.0 - float64(i)*22.0
			legSwing := math.Sin(float64(m.WalkDistance)*2.5+float64(i)*0.8) * 16.0

			// Left leg
			lx := (-0.28*cosY + off*sinY) * spiderScale
			lz := (0.28*sinY + off*cosY) * spiderScale
			c.renderTextured3DBox(pos.X+lx, pos.Y+0.28*spiderScale, pos.Z+lz, 0.20*spiderScale, 0.04*spiderScale, 0.04*spiderScale, yaw+sideYaw, legSwing, mobTex, legUV, fbSpider, tint)

			// Right leg
			rx := (0.28*cosY + off*sinY) * spiderScale
			rz := (-0.28*sinY + off*cosY) * spiderScale
			c.renderTextured3DBox(pos.X+rx, pos.Y+0.28*spiderScale, pos.Z+rz, 0.20*spiderScale, 0.04*spiderScale, 0.04*spiderScale, yaw-sideYaw, -legSwing, mobTex, legUV, fbSpider, tint)
		}

	case sim.MobSilverfish:
		segmentUV := makeUniformFaceUV(64, 32, 0, 0, 8, 8)
		segmentColors := [6]uint32{0xFF8A8A84, 0xFF696963, 0xFF9A9A92, 0xFF85857D, 0xFF85857D, 0xFF85857D}
		for index, offset := range []float64{-0.13, 0, 0.13} {
			forward := 0.10 - offset
			x := pos.X + forward*sinY
			z := pos.Z + forward*cosY
			size := 0.08
			if index == 0 {
				size = 0.10
			}
			c.renderTextured3DBox(x, pos.Y+0.15, z, size, 0.08, 0.08, yaw, pitch, mobTex, segmentUV, segmentColors, tint)
		}
		legSwing := math.Sin(float64(m.WalkDistance)*2.8) * 5
		for i := 0; i < 3; i++ {
			forward := (float64(i) - 1) * 0.09
			for side := -1.0; side <= 1.0; side += 2 {
				x := pos.X + forward*sinY + side*0.08*cosY
				z := pos.Z + forward*cosY - side*0.08*sinY
				c.renderTextured3DBox(x, pos.Y+0.09, z, 0.07, 0.025, 0.025, yaw+side*legSwing, 0, mobTex, segmentUV, segmentColors, tint)
			}
		}

	case sim.MobRabbit:
		fur := [6]uint32{0xFF9A6540, 0xFF805132, 0xFF9A6540, 0xFF9A6540, 0xFF9A6540, 0xFF9A6540}
		headUV := makeUniformFaceUV(64, 32, 0, 0, 16, 12)
		bodyUV := makeUniformFaceUV(64, 32, 24, 0, 16, 12)
		legUV := makeUniformFaceUV(64, 32, 0, 20, 8, 10)
		earUV := makeUniformFaceUV(64, 32, 16, 0, 4, 12)
		frontX, frontZ := 0.27*sinY, 0.27*cosY
		c.renderTextured3DBox(pos.X, pos.Y+0.31, pos.Z, 0.14, 0.13, 0.23, yaw, 0, mobTex, bodyUV, fur, tint)
		c.renderTextured3DBox(pos.X+frontX, pos.Y+0.48, pos.Z+frontZ, 0.15, 0.14, 0.14, yaw, pitch, mobTex, headUV, fur, tint)
		for side := -1.0; side <= 1.0; side += 2.0 {
			earX := pos.X + frontX + side*0.065*cosY
			earZ := pos.Z + frontZ - side*0.065*sinY
			c.renderTextured3DBox(earX, pos.Y+0.72, earZ, 0.035, 0.12, 0.035, yaw, pitch, mobTex, earUV, fur, tint)
		}
		legSwing := walkSwing * 0.45
		for i, leg := range [][2]float64{{-0.10, 0.16}, {0.10, 0.16}, {-0.10, -0.16}, {0.10, -0.16}} {
			lx := leg[0]*cosY + leg[1]*sinY
			lz := -leg[0]*sinY + leg[1]*cosY
			angle := legSwing
			if i%2 == 1 {
				angle = -angle
			}
			c.renderTextured3DBox(pos.X+lx, pos.Y+0.10, pos.Z+lz, 0.045, 0.10, 0.045, yaw, angle, mobTex, legUV, fur, tint)
		}
		tailX, tailZ := -0.25*sinY, -0.25*cosY
		c.render3DBox(pos.X+tailX, pos.Y+0.34, pos.Z+tailZ, 0.055, 0.055, 0.055, yaw, 0, 0xFFE8D9C9, 0xFFE8D9C9, 0xFFE8D9C9)

	case sim.MobBee:
		bodyUV := makeUniformFaceUV(64, 64, 0, 0, 12, 8)
		wingUV := makeUniformFaceUV(64, 64, 0, 16, 8, 8)
		legsUV := makeUniformFaceUV(64, 64, 0, 32, 8, 4)
		gold := [6]uint32{0xFFFFD83D, 0xFFDBA91E, 0xFFFFD83D, 0xFFFFD83D, 0xFFFFD83D, 0xFFFFD83D}
		frontX, frontZ := 0.15*sinY, 0.15*cosY
		c.renderTextured3DBox(pos.X, pos.Y+0.30, pos.Z, 0.12, 0.10, 0.20, yaw, pitch, mobTex, bodyUV, gold, tint)
		c.renderTextured3DBox(pos.X+frontX, pos.Y+0.31, pos.Z+frontZ, 0.08, 0.08, 0.08, yaw, pitch, mobTex, bodyUV, gold, tint)
		flap := math.Sin(float64(m.WalkDistance)*5) * 28
		for _, side := range []float64{-1, 1} {
			c.renderTextured3DBox(pos.X+side*0.13*cosY, pos.Y+0.40, pos.Z-side*0.13*sinY, 0.10, 0.015, 0.06, yaw+side*flap, 0, mobTex, wingUV, [6]uint32{0xAADDFFFF, 0x88C8E8F4, 0xAADDFFFF, 0xAADDFFFF, 0xAADDFFFF, 0xAADDFFFF}, tint)
			c.renderTextured3DBox(pos.X+side*0.035*cosY, pos.Y+0.19, pos.Z-side*0.035*sinY, 0.012, 0.07, 0.012, yaw, walkSwing, mobTex, legsUV, gold, tint)
		}
	case sim.MobBat:
		batPitch := pitch
		if m.IsHanging {
			batPitch += 180
		}
		batTint := tint
		batBodyUV := makeUniformFaceUV(64, 64, 0, 0, 8, 8)
		batHeadUV := makeUniformFaceUV(64, 64, 16, 0, 8, 8)
		batWingUV := makeUniformFaceUV(64, 64, 0, 16, 16, 16)
		batFur := [6]uint32{0xFF493A32, 0xFF342922, 0xFF493A32, 0xFF493A32, 0xFF493A32, 0xFF493A32}
		wingFlap := 0.0
		if m.IsMoving {
			wingFlap = math.Sin(float64(m.WalkDistance)*3.2) * 24
		}
		c.renderTextured3DBox(pos.X, pos.Y+0.30, pos.Z, 0.08, 0.12, 0.07, yaw, batPitch, mobTex, batBodyUV, batFur, batTint)
		c.renderTextured3DBox(pos.X, pos.Y+0.43, pos.Z+0.07*cosY, 0.10, 0.09, 0.09, yaw, batPitch, mobTex, batHeadUV, batFur, batTint)
		c.renderTextured3DBox(pos.X-0.30*cosY, pos.Y+0.31, pos.Z+0.30*sinY, 0.23, 0.025, 0.11, yaw, wingFlap, mobTex, batWingUV, batFur, batTint)
		c.renderTextured3DBox(pos.X+0.30*cosY, pos.Y+0.31, pos.Z-0.30*sinY, 0.23, 0.025, 0.11, yaw, -wingFlap, mobTex, batWingUV, batFur, batTint)
		c.render3DBox(pos.X-0.035*cosY+0.14*sinY, pos.Y+0.44, pos.Z+0.035*sinY+0.14*cosY, 0.012, 0.01, 0.01, yaw, batPitch, 0xFFFF2525, 0xFFFF2525, 0xFFFF2525)
		c.render3DBox(pos.X+0.035*cosY+0.14*sinY, pos.Y+0.44, pos.Z-0.035*sinY+0.14*cosY, 0.012, 0.01, 0.01, yaw, batPitch, 0xFFFF2525, 0xFFFF2525, 0xFFFF2525)

	case sim.MobTurtle:
		scale := 1.0
		if m.IsBaby {
			scale = 0.5
		}
		shellUV := makeUniformFaceUV(128, 64, 0, 0, 14, 10)
		bodyUV := makeUniformFaceUV(128, 64, 30, 0, 10, 8)
		flipperUV := makeUniformFaceUV(128, 64, 0, 20, 10, 8)
		shell := [6]uint32{0xFF4A743C, 0xFF344C2E, 0xFF4A743C, 0xFF4A743C, 0xFF4A743C, 0xFF4A743C}
		body := [6]uint32{0xFF6E9A58, 0xFF547642, 0xFF6E9A58, 0xFF6E9A58, 0xFF6E9A58, 0xFF6E9A58}
		frontX, frontZ := 0.44*sinY*scale, 0.44*cosY*scale
		c.renderTextured3DBox(pos.X, pos.Y+0.23*scale, pos.Z, 0.30*scale, 0.15*scale, 0.40*scale, yaw, 0, mobTex, shellUV, shell, tint)
		c.renderTextured3DBox(pos.X, pos.Y+0.13*scale, pos.Z, 0.24*scale, 0.09*scale, 0.33*scale, yaw, 0, mobTex, bodyUV, body, tint)
		c.renderTextured3DBox(pos.X+frontX, pos.Y+0.17*scale, pos.Z+frontZ, 0.10*scale, 0.09*scale, 0.13*scale, yaw, 0, mobTex, bodyUV, body, tint)
		for side := -1.0; side <= 1.0; side += 2.0 {
			for _, forward := range []float64{-1.0, 1.0} {
				offsetX := (side*0.28*cosY + forward*0.18*sinY) * scale
				offsetZ := (-side*0.28*sinY + forward*0.18*cosY) * scale
				flipperYaw := yaw + side*32
				c.renderTextured3DBox(pos.X+offsetX, pos.Y+0.08*scale, pos.Z+offsetZ, 0.18*scale, 0.045*scale, 0.10*scale, flipperYaw, 0, mobTex, flipperUV, body, tint)
			}
		}
	}

	// Health bar above mob if damaged
	if m.Health < m.MaxHealth {
		headH := 1.9
		if m.Type == sim.MobEnderman {
			headH = 3.1
		} else if m.Type == sim.MobSpider {
			headH = 1.0
		} else if m.Type == sim.MobCaveSpider {
			headH = 0.6
		} else if m.Type == sim.MobChicken {
			headH = 0.9
		} else if m.Type == sim.MobRabbit {
			headH = 0.85
		} else if m.Type == sim.MobBat {
			headH = 0.75
		} else if m.Type == sim.MobTurtle {
			headH = 0.55
		} else if m.Type == sim.MobSilverfish {
			headH = 0.4
		}
		sp, ok := c.camera.ProjectToScreen(pos.X, pos.Y+headH, pos.Z, c.framebuf.Width, c.framebuf.Height)
		if ok && sp.Depth > 0.2 {
			barW := 36
			barH := 3
			barX := int(sp.X) - barW/2
			barY := int(sp.Y)
			c.framebuf.DrawRect(barX, barY, barW, barH, 0xFF000000)
			hpFrac := m.Health / m.MaxHealth
			if hpFrac < 0 {
				hpFrac = 0
			}
			fillW := int(float32(barW-2) * hpFrac)
			c.framebuf.DrawRect(barX+1, barY+1, fillW, barH-2, 0xFF00FF00)
		}
	}
}

func (c *Client) drawEndEntities() {
	if c.engine == nil {
		return
	}

	crystals := c.engine.GetEndCrystals()
	dragon := c.engine.GetEnderDragon()

	// 1. Draw End Crystals atop obsidian pillars
	crystalTex, _ := render.GetOfficialImage("entity/end_crystal/end_crystal.png")
	t := float64(time.Now().UnixNano()%10000000000) / 1e9
	spinYaw := t * 90.0

	for _, cry := range crystals {
		if !cry.IsAlive {
			continue
		}
		cPos := cry.Position
		// Base plate (bedrock/obsidian slab)
		c.render3DBox(cPos.X, cPos.Y-0.1, cPos.Z, 0.40, 0.08, 0.40, 0, 0, 0xFF2A2A2A, 0xFF181818, 0xFF222222)

		// Inner luminous white core
		c.render3DBox(cPos.X, cPos.Y+0.6, cPos.Z, 0.15, 0.15, 0.15, -spinYaw*1.5, 20, 0xFFFFFFFF, 0xFFFFFFFF, 0xFFEEEEEE)

		// Outer rotating crystal cube
		cryUV := makeUniformFaceUV(64, 64, 0, 0, 32, 32)
		fbCry := [6]uint32{0xFFDA70D6, 0xFF8A2BE2, 0xFFBA55D3, 0xFFBA55D3, 0xFF9932CC, 0xFF9932CC}
		c.renderTextured3DBox(cPos.X, cPos.Y+0.6, cPos.Z, 0.28, 0.28, 0.28, spinYaw, 15, crystalTex, cryUV, fbCry, 0)

		// Healing beam to dragon if tethered
		if dragon != nil && (dragon.IsAlive || dragon.IsDying) && dragon.HealingCrystalID == cry.ID {
			c.drawHealingBeam(cPos, dragon.Position)
		}
	}

	// 2. Draw Ender Dragon
	if dragon != nil && (dragon.IsAlive || dragon.IsDying) {
		c.drawEnderDragon(dragon)
	}
}

func (c *Client) drawHealingBeam(start, end sim.Vec3) {
	dx := end.X - start.X
	dy := end.Y - start.Y
	dz := end.Z - start.Z
	steps := 12
	for i := 0; i <= steps; i++ {
		frac := float64(i) / float64(steps)
		bx := start.X + dx*frac
		by := start.Y + dy*frac + 0.6
		bz := start.Z + dz*frac
		c.render3DBox(bx, by, bz, 0.08, 0.08, 0.08, 0, 0, 0xFFE050FF, 0xFFD030EE, 0xFFE050FF)
	}
}

func (c *Client) drawEnderDragon(dragon *sim.EnderDragon) {
	pos := dragon.Position
	yaw := float64(dragon.Yaw)
	pitch := float64(dragon.Pitch)

	radY := yaw * math.Pi / 180.0
	cosY, sinY := math.Cos(radY), math.Sin(radY)

	dragonTex, _ := render.GetOfficialImage("entity/enderdragon/dragon.png")
	tint := uint32(0)
	if dragon.IsDying {
		tint = 0xFFFFAAAA
	}

	// 1. Torso / Main Body
	torsoUV := makeUniformFaceUV(256, 256, 0, 0, 64, 64)
	fbDragon := [6]uint32{0xFF1A1A1A, 0xFF141414, 0xFF181818, 0xFF181818, 0xFF181818, 0xFF181818}
	c.renderTextured3DBox(pos.X, pos.Y, pos.Z, 0.75, 0.65, 1.25, yaw, pitch, dragonTex, torsoUV, fbDragon, tint)

	// Dorsal Spine plates on Torso
	c.render3DBox(pos.X, pos.Y+0.75, pos.Z, 0.12, 0.20, 1.10, yaw, pitch, 0xFF353535, 0xFF2A2A2A, 0xFF2F2F2F)

	// 2. Neck & Head extending forward (+Z in local coords -> +sinY, +cosY in world)
	for i := 1; i <= 4; i++ {
		dist := float64(i) * 0.75
		nx := pos.X + dist*sinY
		ny := pos.Y + float64(i)*0.25 - math.Sin(pitch*math.Pi/180.0)*dist*0.4
		nz := pos.Z + dist*cosY
		c.renderTextured3DBox(nx, ny, nz, 0.30, 0.30, 0.35, yaw, pitch*0.7, dragonTex, torsoUV, fbDragon, tint)
		c.render3DBox(nx, ny+0.35, nz, 0.08, 0.12, 0.25, yaw, pitch*0.7, 0xFF353535, 0xFF2A2A2A, 0xFF2F2F2F)
	}

	// Head at tip of neck
	headDist := 3.6
	hx := pos.X + headDist*sinY
	hy := pos.Y + 1.1 - math.Sin(pitch*math.Pi/180.0)*headDist*0.4
	hz := pos.Z + headDist*cosY
	headUV := makeUniformFaceUV(256, 256, 112, 30, 144, 62)
	c.renderTextured3DBox(hx, hy, hz, 0.45, 0.40, 0.55, yaw, pitch, dragonTex, headUV, fbDragon, tint)

	// Snout & Jaw
	snoutDist := headDist + 0.60
	c.render3DBox(pos.X+snoutDist*sinY, hy-0.10, pos.Z+snoutDist*cosY, 0.30, 0.20, 0.35, yaw, pitch, 0xFF141414, 0xFF141414, 0xFF141414)

	// Purple Glowing Eyes
	eyeOff := 0.32
	c.render3DBox(hx-eyeOff*cosY+0.25*sinY, hy+0.12, hz+eyeOff*sinY+0.25*cosY, 0.08, 0.08, 0.08, yaw, pitch, 0xFFCC22DD, 0xFFCC22DD, 0xFFCC22DD)
	c.render3DBox(hx+eyeOff*cosY+0.25*sinY, hy+0.12, hz-eyeOff*sinY+0.25*cosY, 0.08, 0.08, 0.08, yaw, pitch, 0xFFCC22DD, 0xFFCC22DD, 0xFFCC22DD)

	// 3. Tail extending backwards (-Z local)
	for i := 1; i <= 5; i++ {
		dist := float64(i) * 0.85
		tx := pos.X - dist*sinY
		ty := pos.Y - float64(i)*0.15
		tz := pos.Z - dist*cosY
		w := 0.40 - float64(i)*0.05
		c.renderTextured3DBox(tx, ty, tz, w, w, 0.42, yaw, 0, dragonTex, torsoUV, fbDragon, tint)
		c.render3DBox(tx, ty+w+0.08, tz, 0.06, 0.12, 0.30, yaw, 0, 0xFF353535, 0xFF2A2A2A, 0xFF2F2F2F)
	}

	// 4. Wings flapping dynamically
	wingFlap := math.Sin(float64(dragon.WingAngle)) * 36.0
	// Left wing
	lwOffX := -1.3 * cosY
	lwOffZ := 1.3 * sinY
	c.renderTextured3DBox(pos.X+lwOffX, pos.Y+0.3, pos.Z+lwOffZ, 1.10, 0.08, 0.70, yaw-15.0, wingFlap, dragonTex, torsoUV, fbDragon, tint)
	// Right wing
	rwOffX := 1.3 * cosY
	rwOffZ := -1.3 * sinY
	c.renderTextured3DBox(pos.X+rwOffX, pos.Y+0.3, pos.Z+rwOffZ, 1.10, 0.08, 0.70, yaw+15.0, -wingFlap, dragonTex, torsoUV, fbDragon, tint)
}

// BoxFaceUV stores the UV bounds for one face of a 3D box.
type BoxFaceUV struct {
	U0, V0, U1, V1 float32
}

func makeBoxFaceUVs(texW, texH float32, top, btm, north, south, west, east [4]float32) [6]BoxFaceUV {
	uv := func(r [4]float32) BoxFaceUV {
		return BoxFaceUV{
			U0: r[0] / texW,
			V0: r[1] / texH,
			U1: r[2] / texW,
			V1: r[3] / texH,
		}
	}
	return [6]BoxFaceUV{
		uv(top),   // 0: +Y (Top)
		uv(btm),   // 1: -Y (Bottom)
		uv(north), // 2: -Z (North/Back)
		uv(south), // 3: +Z (South/Front)
		uv(west),  // 4: -X (West/Right)
		uv(east),  // 5: +X (East/Left)
	}
}

func makeUniformFaceUV(texW, texH float32, x0, y0, x1, y1 float32) [6]BoxFaceUV {
	r := [4]float32{x0, y0, x1, y1}
	return makeBoxFaceUVs(texW, texH, r, r, r, r, r, r)
}

// renderTextured3DBox renders a volumetric 3D cuboid with authentic UV texture mapping, lighting and depth testing.
func (c *Client) renderTextured3DBox(
	cx, cy, cz, hx, hy, hz, yawDeg, pitchDeg float64,
	tex *render.RawImage,
	faceUVs [6]BoxFaceUV,
	fallbackCols [6]uint32,
	tint uint32,
) {
	radY := yawDeg * math.Pi / 180.0
	radP := pitchDeg * math.Pi / 180.0
	cosY, sinY := math.Cos(radY), math.Sin(radY)
	cosP, sinP := math.Cos(radP), math.Sin(radP)

	rot := func(lx, ly, lz float64) (float64, float64, float64) {
		ry := ly*cosP - lz*sinP
		rz := ly*sinP + lz*cosP
		rx := lx*cosY + rz*sinY
		rz2 := -lx*sinY + rz*cosY
		return cx + rx, cy + ry, cz + rz2
	}

	rotNormal := func(nx, ny, nz float64) (float64, float64, float64) {
		ry := ny*cosP - nz*sinP
		rz := ny*sinP + nz*cosP
		rx := nx*cosY + rz*sinY
		rz2 := -nx*sinY + rz*cosY
		return rx, ry, rz2
	}

	corners := [8][3]float64{
		{-hx, -hy, -hz}, // 0: -X, -Y, -Z
		{hx, -hy, -hz},  // 1: +X, -Y, -Z
		{hx, hy, -hz},   // 2: +X, +Y, -Z
		{-hx, hy, -hz},  // 3: -X, +Y, -Z
		{-hx, -hy, hz},  // 4: -X, -Y, +Z
		{hx, -hy, hz},   // 5: +X, -Y, +Z
		{hx, hy, hz},    // 6: +X, +Y, +Z
		{-hx, hy, hz},   // 7: -X, +Y, +Z
	}

	var screenPts [8]render.ScreenPoint
	var valid [8]bool
	for i := 0; i < 8; i++ {
		wx, wy, wz := rot(corners[i][0], corners[i][1], corners[i][2])
		screenPts[i], valid[i] = c.camera.ProjectToScreen(wx, wy, wz, c.framebuf.Width, c.framebuf.Height)
	}

	type boxFaceDef struct {
		indices [4]int
		normal  [3]float64
		center  [3]float64
	}

	// 6 Box faces with canonical Minecraft UV corner alignment:
	// p0: Top-Left (U0, V0), p1: Top-Right (U1, V0), p2: Bottom-Right (U1, V1), p3: Bottom-Left (U0, V1)
	faces := [6]boxFaceDef{
		{indices: [4]int{3, 2, 6, 7}, normal: [3]float64{0, 1, 0}, center: [3]float64{0, hy, 0}},   // 0: Top (+Y)
		{indices: [4]int{4, 5, 1, 0}, normal: [3]float64{0, -1, 0}, center: [3]float64{0, -hy, 0}}, // 1: Bottom (-Y)
		{indices: [4]int{2, 3, 0, 1}, normal: [3]float64{0, 0, -1}, center: [3]float64{0, 0, -hz}}, // 2: North (-Z, Back)
		{indices: [4]int{7, 6, 5, 4}, normal: [3]float64{0, 0, 1}, center: [3]float64{0, 0, hz}},   // 3: South (+Z, Front / Face)
		{indices: [4]int{3, 7, 4, 0}, normal: [3]float64{-1, 0, 0}, center: [3]float64{-hx, 0, 0}}, // 4: West (-X, Right)
		{indices: [4]int{6, 2, 1, 5}, normal: [3]float64{1, 0, 0}, center: [3]float64{hx, 0, 0}},   // 5: East (+X, Left)
	}

	for fIdx, f := range faces {
		if !valid[f.indices[0]] || !valid[f.indices[1]] || !valid[f.indices[2]] || !valid[f.indices[3]] {
			continue
		}

		// 3D back-face normal culling: test if face normal points towards camera
		rnx, rny, rnz := rotNormal(f.normal[0], f.normal[1], f.normal[2])
		fcx, fcy, fcz := rot(f.center[0], f.center[1], f.center[2])
		vx := fcx - c.camera.X
		vy := fcy - c.camera.Y
		vz := fcz - c.camera.Z
		if rnx*vx+rny*vy+rnz*vz >= 0 {
			continue // Points away from camera -> culled
		}

		p0 := screenPts[f.indices[0]]
		p1 := screenPts[f.indices[1]]
		p2 := screenPts[f.indices[2]]
		p3 := screenPts[f.indices[3]]

		uv := faceUVs[fIdx]
		if tex != nil && (uv.U1 > uv.U0 && uv.V1 > uv.V0) {
			c.framebuf.DrawTexturedTriangle(p0, p1, p2, uv.U0, uv.V0, uv.U1, uv.V0, uv.U1, uv.V1, tex, tint)
			c.framebuf.DrawTexturedTriangle(p0, p2, p3, uv.U0, uv.V0, uv.U1, uv.V1, uv.U0, uv.V1, tex, tint)
		} else {
			col := fallbackCols[fIdx]
			if tint != 0 {
				col = tint
			}
			c.framebuf.DrawTriangle(p0, p1, p2, col)
			c.framebuf.DrawTriangle(p0, p2, p3, col)
		}
	}
}

// render3DBox renders a volumetric 3D cuboid transformed by position, yaw, and pitch with depth testing.
func (c *Client) render3DBox(cx, cy, cz, hx, hy, hz, yawDeg, pitchDeg float64, colTop, colBottom, colSide uint32) {
	c.renderTextured3DBox(cx, cy, cz, hx, hy, hz, yawDeg, pitchDeg, nil, [6]BoxFaceUV{}, [6]uint32{colTop, colBottom, render.ApplyLighting(colSide, 0.85), render.ApplyLighting(colSide, 0.85), render.ApplyLighting(colSide, 0.70), render.ApplyLighting(colSide, 0.70)}, 0)
}

// drawPlayerModel renders the authentic volumetric 3D Steve character in third-person view.
func (c *Client) drawPlayerModel() {
	if c.player == nil {
		return
	}
	pos := c.player.Position

	// Steve color palette
	headSkin := uint32(0xFFD6A07E)
	headHair := uint32(0xFF4D3B26)
	torsoCol := uint32(0xFF2E8690) // Classic Cyan shirt
	pantsCol := uint32(0xFF2A3663) // Indigo pants
	shoesCol := uint32(0xFF555555) // Gray shoes

	if c.hurtFlashTimer > 0 {
		headSkin = 0xFFFF4444
		headHair = 0xFFFF2222
		torsoCol = 0xFFFF3333
		pantsCol = 0xFFFF2222
	}

	yaw := c.camera.Yaw
	pitch := c.camera.Pitch

	walkSwing := 0.0
	if c.isMoving && c.player.OnGround {
		walkSwing = math.Sin(c.walkCycle) * 28.0
	}

	armSwing := 0.0
	if c.isSwinging {
		armSwing = math.Sin(math.Sqrt(c.swingProgress)*math.Pi) * 65.0
	}

	yOffset := 0.0
	torsoPitch := 0.0
	if c.isSneaking {
		yOffset = -0.20
		torsoPitch = 12.0
	}

	// 1. Head (rotates with camera yaw & pitch; 0.5x0.5x0.5m Minecraft Java scale)
	c.render3DBox(pos.X, pos.Y+1.67+yOffset, pos.Z, 0.25, 0.25, 0.25, yaw, pitch, headHair, headSkin, headSkin)

	// 2. Torso (0.5m wide x 0.75m tall x 0.25m deep; rotates with body yaw & sneak pitch)
	c.render3DBox(pos.X, pos.Y+1.125+yOffset, pos.Z, 0.25, 0.375, 0.125, yaw, torsoPitch, torsoCol, torsoCol, torsoCol)

	// Compute shoulder offsets relative to body yaw (0.375m center-to-arm)
	radY := yaw * math.Pi / 180.0
	cosY, sinY := math.Cos(radY), math.Sin(radY)
	armOffX := 0.375 * cosY
	armOffZ := -0.375 * sinY

	// 3. Left Arm (0.25x0.75x0.25m; swings opposite)
	c.render3DBox(pos.X-armOffX, pos.Y+1.125+yOffset, pos.Z-armOffZ, 0.125, 0.375, 0.125, yaw, walkSwing, torsoCol, headSkin, torsoCol)

	// 4. Right Arm (0.25x0.75x0.25m; swings with walk cycle + chopping attack arc)
	c.render3DBox(pos.X+armOffX, pos.Y+1.125+yOffset, pos.Z+armOffZ, 0.125, 0.375, 0.125, yaw, -walkSwing+armSwing, torsoCol, headSkin, torsoCol)

	// Hip offsets relative to body yaw (0.125m center-to-leg)
	legOffX := 0.125 * cosY
	legOffZ := -0.125 * sinY

	// 5. Left Leg (0.25x0.75x0.25m; swings forward/backward)
	c.render3DBox(pos.X-legOffX, pos.Y+0.375, pos.Z-legOffZ, 0.125, 0.375, 0.125, yaw, -walkSwing, pantsCol, shoesCol, pantsCol)

	// 6. Right Leg (0.25x0.75x0.25m; swings opposite)
	c.render3DBox(pos.X+legOffX, pos.Y+0.375, pos.Z+legOffZ, 0.125, 0.375, 0.125, yaw, walkSwing, pantsCol, shoesCol, pantsCol)

	// 7. Render Held Item/Block in Steve's right hand in 3D
	if c.player.Inventory != nil {
		sel := c.player.Inventory.GetSelectedItem()
		if !sel.IsEmpty() {
			rightArmPitch := (-walkSwing + armSwing) * math.Pi / 180.0
			handForward := math.Sin(rightArmPitch) * 0.375
			handDown := math.Cos(rightArmPitch) * 0.375

			hx := pos.X + armOffX + math.Sin(radY)*handForward
			hy := pos.Y + 1.125 + yOffset - handDown
			hz := pos.Z + armOffZ + math.Cos(radY)*handForward

			if inventory.IsPlaceableBlock(sel.ItemID) {
				blockCol := render.SampleBlockColor(sel.ItemID, 2, 0.5, 0.5, 1.0)
				c.render3DBox(hx, hy, hz, 0.14, 0.14, 0.14, yaw, 0, blockCol, blockCol, blockCol)
			} else {
				toolCol := uint32(0xFFB8945F)
				if props, ok := inventory.GetToolProperties(sel.ItemID); ok {
					switch props.Tier {
					case inventory.TierStone:
						toolCol = 0xFF7D7D7D
					case inventory.TierIron:
						toolCol = 0xFFD8D8D8
					case inventory.TierDiamond:
						toolCol = 0xFF2CCCCC
					}
				}
				c.render3DBox(hx, hy, hz, 0.08, 0.20, 0.08, yaw, -walkSwing+armSwing, toolCol, 0xFF6F4F37, toolCol)
			}
		}
	}
}

func (c *Client) drawArmorStandModel(x, y, z, yaw float64) {
	wood := uint32(0xFF9C7448)
	darkWood := uint32(0xFF6F4C2C)
	lightWood := uint32(0xFFB78A55)
	c.render3DBox(x, y+0.018, z, .125, .018, .125, yaw, 0, darkWood, darkWood, darkWood)
	c.render3DBox(x, y+.58, z, .018, .57, .018, yaw, 0, wood, wood, wood)
	c.render3DBox(x, y+.47, z, .13, .025, .025, yaw, 0, lightWood, lightWood, lightWood)
	c.render3DBox(x, y+.82, z, .11, .22, .045, yaw, 0, wood, lightWood, wood)
	c.render3DBox(x, y+1.08, z, .22, .025, .025, yaw, 0, lightWood, lightWood, lightWood)
	c.render3DBox(x-.155, y+.91, z, .025, .16, .025, yaw, 18, wood, wood, wood)
	c.render3DBox(x+.155, y+.91, z, .025, .16, .025, yaw, -18, wood, wood, wood)
	c.render3DBox(x-.075, y+.23, z, .025, .22, .025, yaw, -4, wood, wood, wood)
	c.render3DBox(x+.075, y+.23, z, .025, .22, .025, yaw, 4, wood, wood, wood)
	c.render3DBox(x, y+1.38, z, .125, .125, .125, yaw, 0, lightWood, lightWood, lightWood)
}

// DropHeldItem throws 1 item (or full stack if dropAll is true) from active hotbar slot into the world.
func (c *Client) DropHeldItem(dropAll bool) {
	if c.player == nil || c.engine == nil || c.player.Inventory == nil {
		return
	}
	if c.conn != nil {
		count := uint8(1)
		if dropAll {
			count = 0
		}
		sequence := c.networkInventorySequence.Add(1)
		if err := c.sendPacket(&protocol.DropHeldItemIntentPacket{Sequence: sequence, Count: count}); err != nil {
			log.Printf("[Client] Could not request authoritative item drop: %v", err)
		}
		return
	}
	sel := c.player.Inventory.GetSelectedItem()
	if sel.IsEmpty() {
		return
	}

	dropCount := 1
	if dropAll || sel.Count <= 1 {
		dropCount = sel.Count
	}

	_ = c.player.Inventory.RemoveItem(c.player.Inventory.SelectedHotbar, dropCount)

	lx, ly, lz := c.camera.GetLookVector()
	spawnPos := sim.Vec3{
		X: c.camera.X + lx*0.5,
		Y: c.camera.Y + ly*0.5 - 0.1,
		Z: c.camera.Z + lz*0.5,
	}
	vel := sim.Vec3{
		X: lx * 0.35,
		Y: ly*0.35 + 0.18,
		Z: lz * 0.35,
	}

	c.engine.SpawnItemDropWithDelay(sel.ItemID, dropCount, spawnPos, vel, 1.2)
	sound.PlayHardwareFeedback(sound.SoundBlockWoodStep)
	c.isSwinging = true
	c.swingProgress = 0.0
}

func playerEffectsForHUD(player *sim.PlayerEntity) []world.PlayerStatusEffect {
	if player == nil {
		return nil
	}
	count := min(max(player.EffectCount, 0), len(player.ActiveEffects))
	return player.ActiveEffects[:count]
}

func (c *Client) drawStatusEffectOverlays() {
	if c == nil || c.player == nil || c.framebuf == nil {
		return
	}
	effectActive := func(id string) bool { return clientEffectIndex(c.player, id) >= 0 }
	if effectActive(inventory.EffectBlindness) {
		c.framebuf.DrawBlindnessOverlay()
	} else if effectActive(inventory.EffectNightVision) || effectActive(inventory.EffectConduitPower) {
		c.framebuf.DrawNightVisionOverlay()
	}
	if effectActive(inventory.EffectNausea) {
		c.framebuf.DrawNauseaOverlay(float64(time.Now().UnixNano()) * 1e-9)
	}
}

func clientEffectIndex(player *sim.PlayerEntity, effectID string) int {
	if player == nil || effectID == "" {
		return -1
	}
	for index := 0; index < player.EffectCount && index < len(player.ActiveEffects); index++ {
		if player.ActiveEffects[index].ID == effectID && player.ActiveEffects[index].DurationTicks > 0 {
			return index
		}
	}
	return -1
}

func applyWeaknessDamage(player *sim.PlayerEntity, damage float32) float32 {
	if index := clientEffectIndex(player, inventory.EffectWeakness); index >= 0 {
		damage -= 4 * float32(player.ActiveEffects[index].Amplifier+1)
	}
	return max(0, damage)
}

func applyStrengthDamage(player *sim.PlayerEntity, damage float32) float32 {
	if index := clientEffectIndex(player, inventory.EffectStrength); index >= 0 {
		damage += 3 * float32(player.ActiveEffects[index].Amplifier+1)
	}
	return damage
}

func playerJumpVelocity(player *sim.PlayerEntity) float64 {
	velocity := 8.4
	if index := clientEffectIndex(player, inventory.EffectJumpBoost); index >= 0 {
		velocity += 2 * float64(player.ActiveEffects[index].Amplifier+1)
	}
	return velocity
}

func (c *Client) AttackMob() bool {
	if c.player == nil || c.engine == nil || c.player.Inventory == nil {
		return false
	}
	dmg := float32(1.0) // Bare fist base damage
	sel := c.player.Inventory.GetSelectedItem()
	if spear, ok := inventory.GetSpearProperties(sel.ItemID); ok {
		if c.camera == nil {
			return false
		}
		now := time.Now()
		if now.Before(c.spearNextAttack) {
			return false
		}
		c.spearNextAttack = now.Add(time.Duration(spear.JabCooldownTicks) * time.Second / 20)
		if tool, ok := inventory.GetToolProperties(sel.ItemID); ok {
			dmg = tool.AttackDamage
		}
		dmg = applyWeaknessDamage(c.player, applyStrengthDamage(c.player, dmg))
		camPos := sim.Vec3{X: c.camera.X, Y: c.camera.Y, Z: c.camera.Z}
		lx, ly, lz := c.camera.GetLookVector()
		look := sim.Vec3{X: lx, Y: ly, Z: lz}
		maxReach := spear.MaxAttackReach
		if c.isCreative {
			maxReach = spear.CreativeMaxReach
		}
		hits := c.engine.AttackMobsAlongRay(camPos, look, spear.MinAttackReach, maxReach, spear.HitboxMargin, dmg)
		if len(hits) == 0 {
			return false
		}
		applyAttackItemDurability(c.player.Inventory, c.isCreative)
		c.isSwinging = true
		c.swingProgress = 0
		for _, hit := range hits {
			if hit.Killed {
				c.recordKilledMobAt(hit.Type, hit.Position)
			}
			sound.PlayHardwareFeedback("minecraft:entity.generic.hurt")
			for i := 0; i < 6; i++ {
				c.particles = append(c.particles, render.Particle{
					X:     hit.Position.X + (randFloat()-0.5)*0.45,
					Y:     hit.Position.Y + 0.9 + randFloat()*0.45,
					Z:     hit.Position.Z + (randFloat()-0.5)*0.45,
					Vx:    (randFloat() - 0.5) * 1.2,
					Vy:    randFloat()*1.2 + 0.2,
					Vz:    (randFloat() - 0.5) * 1.2,
					Color: 0xFFFF2222, Life: 0.25, MaxLife: 0.25,
				})
			}
			if hit.Killed {
				sound.PlayHardwareFeedback("minecraft:entity.generic.death")
			}
		}
		return true
	}
	if !sel.IsEmpty() {
		if props, ok := inventory.GetToolProperties(sel.ItemID); ok {
			dmg = props.AttackDamage
		}
	}
	smashBonus := float32(0)
	if sel.ItemID == inventory.ItemMace {
		smashBonus = maceSmashBonus(c.player.FallDistance, c.player.OnGround)
		dmg += smashBonus
	}
	dmg = applyWeaknessDamage(c.player, applyStrengthDamage(c.player, dmg))

	camPos := sim.Vec3{X: c.camera.X, Y: c.camera.Y, Z: c.camera.Z}
	lx, ly, lz := c.camera.GetLookVector()
	look := sim.Vec3{X: lx, Y: ly, Z: lz}

	mobID, killed, hit, mobPosition, mobType := c.engine.AttackMobInFront(camPos, look, 3.5, dmg)
	if hit {
		if smashBonus > 0 {
			c.player.FallDistance = 0
			c.player.Velocity.Y = 0
			c.engine.ApplyMaceSmashKnockback(mobID, mobPosition, 4.0, 1.2)
		}
		applyAttackItemDurability(c.player.Inventory, c.isCreative)
		c.isSwinging = true
		c.swingProgress = 0.0
		sound.PlayHardwareFeedback("minecraft:entity.generic.hurt")

		// Emit red blood / strike particles
		for i := 0; i < 8; i++ {
			rx := (randFloat() - 0.5) * 0.5
			ry := (randFloat() - 0.5) * 0.5
			rz := (randFloat() - 0.5) * 0.5
			c.particles = append(c.particles, render.Particle{
				X:       c.camera.X + lx*2.0 + rx,
				Y:       c.camera.Y + ly*2.0 + ry,
				Z:       c.camera.Z + lz*2.0 + rz,
				Vx:      (randFloat() - 0.5) * 2.0,
				Vy:      randFloat()*2.0 + 1.0,
				Vz:      (randFloat() - 0.5) * 2.0,
				Color:   0xFFFF2222,
				Life:    0.3,
				MaxLife: 0.3,
			})
		}

		if killed {
			if mobID == sim.EnderDragonAttackTargetID {
				c.UnlockAdvancement("minecraft:end/root", "末地")
				c.UnlockAdvancement("minecraft:end/kill_dragon", "解放末地")
			} else {
				c.recordKilledMobAt(mobType, mobPosition)
			}
			sound.PlayHardwareFeedback("minecraft:entity.generic.death")
			// Mob death puff particles
			for i := 0; i < 16; i++ {
				rx := (randFloat() - 0.5) * 0.8
				ry := (randFloat() - 0.5) * 0.8
				rz := (randFloat() - 0.5) * 0.8
				c.particles = append(c.particles, render.Particle{
					X:       c.camera.X + lx*2.0 + rx,
					Y:       c.camera.Y + ly*2.0 + ry,
					Z:       c.camera.Z + lz*2.0 + rz,
					Vx:      (randFloat() - 0.5) * 3.0,
					Vy:      randFloat()*3.0 + 1.0,
					Vz:      (randFloat() - 0.5) * 3.0,
					Color:   0xFFEEEEEE, // Smoke white
					Life:    0.5,
					MaxLife: 0.5,
				})
			}
			log.Printf("[Combat] Slew mob #%d!", mobID)
		}
		return true
	}
	return false
}

func (c *Client) useGoldenDandelionOnMob() bool {
	if c == nil || c.player == nil || c.player.Inventory == nil || c.engine == nil || c.camera == nil ||
		c.player.Inventory.GetSelectedItem().ItemID != inventory.ItemGoldenDandelion {
		return false
	}
	lx, ly, lz := c.camera.GetLookVector()
	id, used := c.engine.UseGoldenDandelionInFront(
		c.player.ID,
		sim.Vec3{X: c.camera.X, Y: c.camera.Y, Z: c.camera.Z},
		sim.Vec3{X: lx, Y: ly, Z: lz},
		4.5,
	)
	if !used {
		return false
	}
	for _, mob := range c.engine.GetMobs() {
		if mob.ID != id {
			continue
		}
		for i := 0; i < 6; i++ {
			c.particles = append(c.particles, render.Particle{
				X:  mob.Position.X + (randFloat()-0.5)*0.35,
				Y:  mob.Position.Y + 0.45 + randFloat()*0.25,
				Z:  mob.Position.Z + (randFloat()-0.5)*0.35,
				Vx: (randFloat() - 0.5) * 0.25, Vy: 0.5 + randFloat()*0.35, Vz: (randFloat() - 0.5) * 0.25,
				Color: 0xFF55DD55, Life: 0.7, MaxLife: 0.7,
			})
		}
		break
	}
	sound.PlayHardwareFeedback("minecraft:entity.item.pickup")
	c.placeCooldown = 0.25
	return true
}

func (c *Client) TryQuickCraft(recipeIndex int) bool {
	if c.player == nil || c.player.Inventory == nil {
		return false
	}
	inv := c.player.Inventory
	type ingredient struct {
		slot  int
		count int
	}
	craft := func(outputID int32, inputs ...ingredient) bool {
		// Apply the transaction to a copy first. AddItem can partially insert an
		// output stack, so consuming ingredients on the live inventory first can
		// silently destroy the remainder when every slot is occupied.
		candidate := *inv
		for _, input := range inputs {
			if err := candidate.RemoveItem(input.slot, input.count); err != nil {
				return false
			}
		}
		if overflow := candidate.AddItem(outputID, 1); overflow != 0 {
			return false
		}
		*inv = candidate
		c.recordObtainedItem(outputID)
		sound.PlayHardwareFeedback("minecraft:item.craft")
		return true
	}

	findItem := func(id int32, minCount int) int {
		for i, s := range inv.Slots {
			if s.ItemID == id && s.Count >= minCount {
				return i
			}
		}
		return -1
	}

	switch recipeIndex {
	case 1: // 1 Log -> 4 Planks
		slot := findItem(inventory.ItemOakLog, 1)
		if slot >= 0 {
			// This shortcut recipe produces four planks; keep it separate from
			// the one-item transaction helper.
			candidate := *inv
			if err := candidate.RemoveItem(slot, 1); err != nil || candidate.AddItem(inventory.ItemOakPlanks, 4) != 0 {
				return false
			}
			*inv = candidate
			c.recordObtainedItem(inventory.ItemOakPlanks)
			sound.PlayHardwareFeedback("minecraft:item.craft")
			return true
		}
	case 2: // 2 Planks -> 4 Sticks (ID 280)
		slot := findItem(inventory.ItemOakPlanks, 2)
		if slot >= 0 {
			candidate := *inv
			if err := candidate.RemoveItem(slot, 2); err != nil || candidate.AddItem(280, 4) != 0 {
				return false
			}
			*inv = candidate
			c.recordObtainedItem(280)
			sound.PlayHardwareFeedback("minecraft:item.craft")
			return true
		}
	case 3: // 4 Planks -> Crafting Table
		slot := findItem(inventory.ItemOakPlanks, 4)
		if slot >= 0 {
			return craft(inventory.ItemCraftingTable, ingredient{slot, 4})
		}
	case 4: // 3 Planks + 2 Sticks -> Wooden Pickaxe
		pSlot := findItem(inventory.ItemOakPlanks, 3)
		sSlot := findItem(280, 2)
		if pSlot >= 0 && sSlot >= 0 {
			return craft(inventory.ItemWoodenPickaxe, ingredient{pSlot, 3}, ingredient{sSlot, 2})
		}
	case 5: // 2 Planks + 1 Stick -> Wooden Sword
		pSlot := findItem(inventory.ItemOakPlanks, 2)
		sSlot := findItem(280, 1)
		if pSlot >= 0 && sSlot >= 0 {
			return craft(268, ingredient{pSlot, 2}, ingredient{sSlot, 1})
		}
	case 6: // 3 Cobble + 2 Sticks -> Stone Pickaxe
		cSlot := findItem(inventory.ItemCobblestone, 3)
		sSlot := findItem(280, 2)
		if cSlot >= 0 && sSlot >= 0 {
			return craft(inventory.ItemStonePickaxe, ingredient{cSlot, 3}, ingredient{sSlot, 2})
		}
	case 7: // 8 Cobble -> Furnace
		cSlot := findItem(inventory.ItemCobblestone, 8)
		if cSlot >= 0 {
			return craft(inventory.ItemFurnace, ingredient{cSlot, 8})
		}
	}
	return false
}

// drawItemDrop renders a rotating, bobbing 3D voxel item entity floating in the world.
func (c *Client) drawItemDrop(drop sim.ItemDrop) {
	bobY := math.Sin(drop.Age*3.5) * 0.08
	cx, cy, cz := drop.Position.X, drop.Position.Y+bobY+0.20, drop.Position.Z
	if drop.ItemID == inventory.ItemTrident {
		c.render3DBox(cx, cy, cz, 0.025, 0.025, 0.16, drop.Age*90, 58, 0xFF43B7A0, 0xFFBFC8C7, 0xFF91A8A3)
		c.render3DBox(cx, cy+0.02, cz+0.14, 0.045, 0.045, 0.055, drop.Age*90, 58, 0xFFC5D1CF, 0xFF6C817D, 0xFF9DB3AE)
		return
	}
	topCol := render.SampleBlockColor(drop.ItemID, 2, 0.5, 0.5, 1.0)
	sideCol := render.SampleBlockColor(drop.ItemID, 0, 0.5, 0.5, 0.80)
	darkCol := render.SampleBlockColor(drop.ItemID, 1, 0.5, 0.5, 0.60)

	// Authentic Minecraft item rotation: continuous 90 deg/s around Y axis
	spinYaw := drop.Age * 90.0
	c.render3DBox(cx, cy, cz, 0.12, 0.12, 0.12, spinYaw, 15.0, topCol, darkCol, sideCol)
}

func (c *Client) drawItemFrame(frame sim.ItemFrameEntity) {
	center := sim.Vec3{
		X: float64(frame.Position.X) + .5,
		Y: float64(frame.Position.Y) + .5,
		Z: float64(frame.Position.Z) + .5,
	}
	if math.Hypot(math.Hypot(c.camera.X-center.X, c.camera.Y-center.Y), c.camera.Z-center.Z) > 48 {
		return
	}
	yaw, pitch := itemFrameFacingAngles(frame.Facing)
	if frame.Painting {
		border := uint32(0xFF6F4B2B)
		c.render3DBox(center.X, center.Y, center.Z, .46, .46, .035, yaw, pitch, 0xFF95653C, border, border)
		if image, ok := render.GetOfficialItemImage(inventory.ItemPainting); ok {
			c.renderItemFrameSprite(center.X, center.Y, center.Z, .40, .40, yaw, pitch, 0, image)
		}
		return
	}
	wood := uint32(0xFF754B2B)
	highlight := uint32(0xFFA6764E)
	frameTextureName := "item_frame"
	if frame.Glow {
		wood = 0xFFB9E6D7
		highlight = 0xFFE4FFF4
		frameTextureName = "glow_item_frame"
	}
	frameTexture, _ := render.GetOfficialImage("block/" + frameTextureName)
	frameUV := [6]BoxFaceUV{}
	if frameTexture != nil {
		frameUV = makeUniformFaceUV(float32(frameTexture.Width), float32(frameTexture.Height), 0, 0, float32(frameTexture.Width), float32(frameTexture.Height))
	}
	placeBar := func(dx, dy, dz, hx, hy, hz float64, top, bottom, side uint32) {
		yawRad, pitchRad := yaw*math.Pi/180, pitch*math.Pi/180
		rotX := dx*math.Cos(yawRad) + dz*math.Sin(yawRad)
		rotZ := -dx*math.Sin(yawRad) + dz*math.Cos(yawRad)
		rotY := dy*math.Cos(pitchRad) - rotZ*math.Sin(pitchRad)
		rotZ = dy*math.Sin(pitchRad) + rotZ*math.Cos(pitchRad)
		if frameTexture != nil {
			c.renderTextured3DBox(center.X+rotX, center.Y+rotY, center.Z+rotZ, hx, hy, hz, yaw, pitch,
				frameTexture, frameUV, [6]uint32{top, bottom, side, side, side, side}, 0)
			return
		}
		c.render3DBox(center.X+rotX, center.Y+rotY, center.Z+rotZ, hx, hy, hz, yaw, pitch, top, bottom, side)
	}
	// Four wood rails leave a central opening for the displayed item. The
	// geometry is deliberately isolated from block meshes because frames are
	// hanging entities and can share a block cell with other frame orientations.
	placeBar(0, .365, 0, .43, .045, .04, highlight, wood, wood)
	placeBar(0, -.365, 0, .43, .045, .04, wood, wood, wood)
	placeBar(-.385, 0, 0, .045, .32, .04, highlight, wood, wood)
	placeBar(.385, 0, 0, .045, .32, .04, wood, wood, wood)
	if !frame.Item.IsEmpty() {
		if image := c.itemFrameDisplayImage(frame.Item); image != nil {
			c.renderItemFrameSprite(center.X, center.Y, center.Z, .18, .18, yaw, pitch, frame.Rotation, image)
		} else {
			top := render.SampleBlockColor(frame.Item.ItemID, 2, .5, .5, 1)
			side := render.SampleBlockColor(frame.Item.ItemID, 0, .5, .5, .8)
			bottom := render.SampleBlockColor(frame.Item.ItemID, 1, .5, .5, .6)
			c.render3DBox(center.X, center.Y, center.Z, .18, .18, .018,
				float64(frame.Rotation)*45, 0, top, bottom, side)
		}
	}
}

func (c *Client) itemFrameDisplayImage(stack inventory.ItemStack) *render.RawImage {
	if c != nil && c.engine != nil {
		if mapID, filled := inventory.FilledMapID(stack); filled {
			if data, ok, err := c.engine.MapSnapshot(mapID); err == nil && ok {
				return c.mapDataImage(data)
			}
		}
	}
	image, _ := render.GetOfficialItemImage(stack.ItemID)
	return image
}

func (c *Client) mapDataImage(data world.MapData) *render.RawImage {
	if c != nil && c.engine != nil && c.engine.GetDimension() == int(data.Dimension) {
		players := c.engine.MapPlayerMarkers(data.ID)
		markers := make([]render.MapPlayerMarker, 0, len(players))
		for _, player := range players {
			markers = append(markers, render.MapPlayerMarker{X: player.X, Z: player.Z, Yaw: player.Yaw})
		}
		return render.MapDataImageWithPlayers(data, markers)
	}
	return render.MapDataImage(data)
}

func itemFrameFacingAngles(facing uint8) (yaw, pitch float64) {
	switch facing {
	case 1:
		yaw = -90
	case 2:
		yaw = 180
	case 3:
		yaw = 90
	case 4:
		pitch = -90
	case 5:
		pitch = 90
	}
	return yaw, pitch
}

// renderItemFrameSprite rotates the displayed icon in the frame's own plane.
// Item-frame rotation is a roll around the hanging entity's facing normal,
// which differs from rotating the icon around the world's vertical axis.
func (c *Client) renderItemFrameSprite(cx, cy, cz, halfWidth, halfHeight, yawDeg, pitchDeg float64, rotation uint8, image *render.RawImage) {
	if c == nil || c.framebuf == nil || c.camera == nil || image == nil || image.Width <= 0 || image.Height <= 0 {
		return
	}
	yawRad := yawDeg * math.Pi / 180
	pitchRad := pitchDeg * math.Pi / 180
	rollRad := float64(rotation%8) * math.Pi / 4
	cosY, sinY := math.Cos(yawRad), math.Sin(yawRad)
	cosP, sinP := math.Cos(pitchRad), math.Sin(pitchRad)
	cosR, sinR := math.Cos(rollRad), math.Sin(rollRad)
	transform := func(x, y, z float64) (float64, float64, float64) {
		rx := x*cosR - y*sinR
		ry := x*sinR + y*cosR
		py := ry*cosP - z*sinP
		pz := ry*sinP + z*cosP
		px := rx*cosY + pz*sinY
		pz = -rx*sinY + pz*cosY
		return cx + px, cy + py, cz + pz
	}

	// Cull the back of the card using its facing normal. The card is a single
	// textured surface, so drawing its reverse side would mirror the icon.
	normalX, normalY, normalZ := cosP*sinY, -sinP, cosP*cosY
	if normalX*(cx-c.camera.X)+normalY*(cy-c.camera.Y)+normalZ*(cz-c.camera.Z) >= 0 {
		return
	}
	local := [4][3]float64{
		{-halfWidth, halfHeight, .025},
		{halfWidth, halfHeight, .025},
		{halfWidth, -halfHeight, .025},
		{-halfWidth, -halfHeight, .025},
	}
	uv := [4][2]float32{{0, 0}, {1, 0}, {1, 1}, {0, 1}}
	var points [4]render.ScreenPoint
	for i, corner := range local {
		wx, wy, wz := transform(corner[0], corner[1], corner[2])
		point, ok := c.camera.ProjectToScreen(wx, wy, wz, c.framebuf.Width, c.framebuf.Height)
		if !ok {
			return
		}
		points[i] = point
	}
	c.framebuf.DrawTexturedTriangle(points[0], points[1], points[2], uv[0][0], uv[0][1], uv[1][0], uv[1][1], uv[2][0], uv[2][1], image, 0)
	c.framebuf.DrawTexturedTriangle(points[0], points[2], points[3], uv[0][0], uv[0][1], uv[2][0], uv[2][1], uv[3][0], uv[3][1], image, 0)
}

func (c *Client) drawTridentProjectile(projectile sim.TridentProjectile) {
	velocity := projectile.Velocity
	speed := velocity.Length()
	if speed <= 1e-9 {
		return
	}
	yaw := math.Atan2(velocity.X, velocity.Z) * 180 / math.Pi
	pitch := math.Asin(max(-1.0, min(1.0, velocity.Y/speed))) * 180 / math.Pi
	position := projectile.Position
	shaft := [6]uint32{0xFF459F91, 0xFF274E4A, 0xFF62D0B6, 0xFF459F91, 0xFF376A63, 0xFF4C9589}
	tip := [6]uint32{0xFFD7E1DF, 0xFF687875, 0xFFADBDBA, 0xFFC5D3D0, 0xFF7F918E, 0xFFB4C3C0}
	c.render3DBox(position.X, position.Y, position.Z, 0.025, 0.025, 0.34, yaw, pitch, shaft[0], shaft[1], shaft[2])
	forward := velocity.Scale(0.15 / speed)
	c.render3DBox(position.X+forward.X, position.Y+forward.Y, position.Z+forward.Z, 0.045, 0.045, 0.06, yaw, pitch, tip[0], tip[1], tip[2])
}

func (c *Client) drawArrowProjectile(projectile sim.ArrowProjectile) {
	v := projectile.Velocity
	speed := v.Length()
	if speed <= 1e-9 {
		return
	}
	yaw := math.Atan2(v.X, v.Z) * 180 / math.Pi
	pitch := math.Asin(max(-1.0, min(1.0, v.Y/speed))) * 180 / math.Pi
	p := projectile.Position
	shaft := [3]uint32{0xFF79543A, 0xFF493323, 0xFF9B724D}
	tip := [3]uint32{0xFFC8C8C8, 0xFF777777, 0xFFE4E4E4}
	if projectile.Stack.ItemID == inventory.ItemSpectralArrow {
		shaft = [3]uint32{0xFFE0CF70, 0xFF958642, 0xFFFFEA8A}
		tip = [3]uint32{0xFFFFFFB0, 0xFFC7B852, 0xFFFFFFD6}
	} else if projectile.Stack.ItemID == inventory.ItemTippedArrow {
		shaft = [3]uint32{0xFF82639B, 0xFF4C365F, 0xFFAD8DCA}
		tip = [3]uint32{0xFFD7B8F2, 0xFF8661B3, 0xFFE9D5FF}
	}
	c.render3DBox(p.X, p.Y, p.Z, .012, .012, .3, yaw, pitch, shaft[0], shaft[1], shaft[2])
	front := v.Scale(.14 / speed)
	c.render3DBox(p.X+front.X, p.Y+front.Y, p.Z+front.Z, .025, .025, .045, yaw, pitch, tip[0], tip[1], tip[2])
}

func (c *Client) drawWindChargeProjectile(projectile sim.WindChargeProjectile) {
	position := projectile.Position
	// The renderer currently has no emissive sprite pipeline for projectiles.
	c.render3DBox(position.X, position.Y, position.Z, 0.11, 0.11, 0.11, 0, 0,
		0xFFB9F7FF, 0xFF397DA8, 0xFF69C8EB)
}

func (c *Client) drawIceBallProjectile(projectile sim.IceBallProjectile) {
	position := projectile.Position
	c.render3DBox(position.X, position.Y, position.Z, .075, .075, .075, 0, 0,
		0xFFEAFBFF, 0xFF8BC7E8, 0xFFC2E9FA)
}

func (c *Client) drawSplashPotionProjectile(projectile sim.SplashPotionProjectile) {
	position := projectile.Position
	c.render3DBox(position.X, position.Y, position.Z, 0.085, 0.085, 0.085, 0, 0,
		0xFF8CCBFF, 0xFF315B9A, 0xFF558CD5)
}

func (c *Client) drawLingeringPotionCloud(cloud sim.LingeringPotionCloud) {
	c.render3DBox(cloud.Position.X, cloud.Position.Y+.025, cloud.Position.Z, cloud.Radius, .025, cloud.Radius, 0, 0,
		0x704E70D8, 0x702B3978, 0x707A60C0)
}

func darkenColor(c uint32, factor float32) uint32 {
	a := (c >> 24) & 0xFF
	r := uint32(float32((c>>16)&0xFF) * factor)
	g := uint32(float32((c>>8)&0xFF) * factor)
	b := uint32(float32(c&0xFF) * factor)
	return (a << 24) | (r << 16) | (g << 8) | b
}

func getToolSprite16x16(toolType inventory.ToolType, tier inventory.ToolTier) [16][16]uint32 {
	var s [16][16]uint32
	stickCol := uint32(0xFF8F6849)
	stickShade := uint32(0xFF5C3E28)

	headCol := uint32(0xFFB8945F) // Wood
	shineCol := uint32(0xFFD4B07B)
	darkCol := uint32(0xFF8A6B3A)
	switch tier {
	case inventory.TierStone:
		headCol = 0xFF7D7D7D
		shineCol = 0xFF9E9E9E
		darkCol = 0xFF545454
	case inventory.TierIron:
		headCol = 0xFFD8D8D8
		shineCol = 0xFFFFFFFF
		darkCol = 0xFFA0A0A0
	case inventory.TierDiamond:
		headCol = 0xFF4AEDD7
		shineCol = 0xFF8CFFEE
		darkCol = 0xFF28A896
	}

	// Stick handle from (2, 2) to (9, 9)
	for d := 1; d <= 9; d++ {
		s[d][d] = stickCol
		if d > 1 {
			s[d-1][d] = stickShade
		}
	}

	switch toolType {
	case inventory.ToolPickaxe:
		// Pickaxe head arched from (6, 13) through (10, 10) to (13, 6)
		s[10][10] = darkCol
		s[11][10] = headCol
		s[10][11] = headCol
		s[11][11] = shineCol
		s[12][9] = headCol
		s[13][8] = headCol
		s[14][7] = headCol
		s[14][6] = shineCol
		s[15][5] = headCol
		s[9][12] = headCol
		s[8][13] = headCol
		s[7][14] = headCol
		s[6][14] = shineCol
		s[5][15] = headCol
		s[11][12] = shineCol
		s[12][11] = shineCol
	case inventory.ToolSword:
		// Double-edged blade from (5, 5) to (14, 14)
		s[1][1] = headCol // Pommel
		s[2][2] = stickCol
		s[3][3] = stickCol
		// Crossguard
		s[3][5] = darkCol
		s[4][4] = darkCol
		s[5][3] = darkCol
		s[4][5] = headCol
		s[5][4] = headCol
		s[2][5] = darkCol
		s[5][2] = darkCol
		// Blade
		for d := 5; d <= 13; d++ {
			s[d][d] = headCol
			s[d+1][d] = shineCol
			s[d][d+1] = darkCol
		}
		s[14][14] = shineCol // Blade tip
	case inventory.ToolAxe:
		// Broad axe blade
		s[10][10] = darkCol
		s[10][11] = headCol
		s[11][11] = shineCol
		s[11][12] = shineCol
		s[12][12] = headCol
		s[12][13] = shineCol
		s[13][13] = headCol
		s[10][12] = headCol
		s[9][12] = headCol
		s[9][11] = darkCol
		s[13][12] = headCol
		s[13][11] = darkCol
		s[12][10] = darkCol
	case inventory.ToolShovel:
		// Spade scoop
		s[10][10] = darkCol
		s[11][11] = headCol
		s[12][12] = shineCol
		s[13][13] = shineCol
		s[12][11] = headCol
		s[11][12] = headCol
		s[13][12] = shineCol
		s[12][13] = headCol
		s[14][13] = shineCol
		s[13][14] = shineCol
	}
	return s
}

func getTorchSprite16x16() [16][16]uint32 {
	var s [16][16]uint32
	// Handle: columns 7 and 8, rows 1 to 9
	for y := 1; y <= 9; y++ {
		s[y][7] = 0xFF6F4F37
		s[y][8] = 0xFF8F6849
	}
	s[10][7] = 0xFF352B20 // Burnt top
	s[10][8] = 0xFF453628
	// Flame head
	s[11][7] = 0xFFFF6600
	s[11][8] = 0xFFFF8800
	s[12][6] = 0xFFFF6600
	s[12][7] = 0xFFFFEE55 // Hot core
	s[12][8] = 0xFFFFEE55
	s[12][9] = 0xFFFF8800
	s[13][7] = 0xFFFFFFFF // White hot tip
	s[13][8] = 0xFFFFEE55
	s[14][7] = 0xFFFF8800
	return s
}

func getFoodSprite16x16(itemID int32) [16][16]uint32 {
	var s [16][16]uint32
	switch itemID {
	case inventory.ItemApple:
		// Iconic Red Apple
		for y := 3; y <= 11; y++ {
			for x := 4; x <= 12; x++ {
				s[y][x] = 0xFFD82020
			}
		}
		s[3][4] = 0
		s[3][12] = 0
		s[11][4] = 0
		s[11][12] = 0
		s[11][8] = 0
		s[3][8] = 0
		// Glint
		s[9][5] = 0xFFFFA090
		s[8][5] = 0xFFFFA090
		s[9][6] = 0xFFFFA090
		// Stem & Leaf
		s[12][8] = 0xFF5C3A21
		s[13][8] = 0xFF5C3A21
		s[13][9] = 0xFF4E9333
		s[14][10] = 0xFF69BD46
	case inventory.ItemBread:
		// Golden Bread Loaf
		for y := 4; y <= 11; y++ {
			for x := 2; x <= 13; x++ {
				s[y][x] = 0xFFC99742
			}
		}
		s[4][2] = 0
		s[4][13] = 0
		s[11][2] = 0
		s[11][13] = 0
		for x := 4; x <= 11; x++ {
			s[11][x] = 0xFFE0B058
		}
		// Crust score lines
		s[7][5] = 0xFF8A5D20
		s[8][5] = 0xFF8A5D20
		s[7][8] = 0xFF8A5D20
		s[8][8] = 0xFF8A5D20
		s[7][11] = 0xFF8A5D20
		s[8][11] = 0xFF8A5D20
	default: // Cooked Porkchop / Steak
		for y := 4; y <= 12; y++ {
			for x := 3; x <= 12; x++ {
				s[y][x] = 0xFF9E432C
			}
		}
		s[4][3] = 0
		s[4][12] = 0
		s[12][3] = 0
		s[12][12] = 0
		for y := 6; y <= 10; y++ {
			for x := 5; x <= 10; x++ {
				s[y][x] = 0xFFB35238
			}
		}
		// Bone
		s[11][12] = 0xFFECE7E2
		s[12][13] = 0xFFECE7E2
		s[10][13] = 0xFFECE7E2
	}
	return s
}

func (c *Client) drawHeldItem() {
	if c.player == nil || c.player.Inventory == nil {
		return
	}
	selected := c.player.Inventory.GetSelectedItem()

	// Walking sway calculation
	swayX := int(math.Cos(c.walkCycle*0.5) * 8.0)
	swayY := int(math.Abs(math.Sin(c.walkCycle)) * 6.0)

	// Arm / Tool swing animation trajectory using authentic Minecraft Java curve
	swingOffset := 0
	swingDrop := 0
	if c.isSwinging {
		f1 := math.Sin(math.Sqrt(c.swingProgress) * math.Pi)
		f2 := math.Sin(c.swingProgress * math.Pi)
		swingOffset = int(f1 * 75.0)
		swingDrop = int(f2 * 45.0)
	}

	// Hotbar equip raise/lower animation
	equipDrop := int((1.0 - c.equipProgress) * 60.0)

	hx := c.framebuf.Width - 150 + swayX - swingOffset
	hy := c.framebuf.Height - 165 + swayY + swingDrop + equipDrop

	skinTone := uint32(0xFFD6A07E)   // Tan skin
	skinShade := uint32(0xFFB57C5E)  // Shading
	sleeveTone := uint32(0xFF2E8690) // Classic Cyan shirt sleeve
	cuffTone := uint32(0xFF1B5960)   // Cuff border

	if selected.IsEmpty() {
		// Steve's authentic first-person player arm / fist (prominent 3D angled limb)
		c.framebuf.DrawRect(hx+20, hy+40, 75, 120, sleeveTone)
		c.framebuf.DrawRect(hx+15, hy+32, 80, 8, cuffTone)
		// Forearm & wrist
		c.framebuf.DrawRect(hx+22, hy-4, 65, 36, skinTone)
		c.framebuf.DrawRect(hx+18, hy-20, 70, 20, skinShade)
		// Knuckles & thumb details
		c.framebuf.DrawRect(hx+16, hy-20, 22, 16, skinTone)
		c.framebuf.DrawRect(hx+36, hy-26, 15, 10, skinTone)
		c.framebuf.DrawRect(hx+54, hy-26, 15, 10, skinTone)
		return
	}

	if mapID, filled := inventory.FilledMapID(selected); filled && c.engine != nil {
		if data, ok, err := c.engine.MapSnapshot(mapID); err == nil && ok {
			mapX, mapY := hx-105, hy-145
			c.framebuf.DrawRect(mapX-8, mapY-8, 272, 272, 0xFF604522)
			c.framebuf.DrawRect(mapX-4, mapY-4, 264, 264, 0xFFB99B61)
			c.framebuf.DrawRawImageScaled(mapX, mapY, 2, c.mapDataImage(data))
			c.framebuf.DrawRect(mapX+76, mapY+254, 48, 20, skinTone)
			c.framebuf.DrawRect(mapX+75, mapY+270, 56, 10, cuffTone)
			c.framebuf.DrawRect(mapX+78, mapY+278, 62, 46, sleeveTone)
			return
		}
	}

	// 1. Food Eating Hand & Jitter
	if inventory.IsFood(selected.ItemID) {
		fx := hx + 5
		fy := hy - 15
		if c.isEating {
			fy -= 18 + int(math.Sin(c.eatTimer*40.0)*5.0)
			fx -= 12 + int(math.Cos(c.eatTimer*40.0)*3.0)
		}
		foodScale := 5
		sprite := render.GetItemSprite16x16(selected.ItemID)
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				col := sprite[y][x]
				if (col >> 24) == 0 {
					continue
				}
				sx := fx + x*foodScale
				sy := fy + y*foodScale
				c.framebuf.DrawRect(sx+1, sy+1, foodScale, foodScale, darkenColor(col, 0.60))
				c.framebuf.DrawRect(sx, sy, foodScale, foodScale, col)
			}
		}
		// Steve's grasping hand holding bottom of food item
		c.framebuf.DrawRect(fx+16, fy+56, 36, 24, skinTone)
		c.framebuf.DrawRect(fx+24, fy+76, 44, 8, cuffTone)
		c.framebuf.DrawRect(fx+28, fy+84, 54, 75, sleeveTone)
		return
	}

	// 2. Torch (ID 50)
	if selected.ItemID == 50 {
		tx := hx + 15
		ty := hy - 35
		torchScale := 5
		sprite := render.GetItemSprite16x16(selected.ItemID)
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				col := sprite[y][x]
				if (col >> 24) == 0 {
					continue
				}
				sx := tx + x*torchScale
				sy := ty + y*torchScale
				c.framebuf.DrawRect(sx+1, sy+1, torchScale, torchScale, darkenColor(col, 0.60))
				c.framebuf.DrawRect(sx, sy, torchScale, torchScale, col)
			}
		}
		// Hand grasping lower post
		c.framebuf.DrawRect(tx+20, ty+52, 32, 24, skinTone)
		c.framebuf.DrawRect(tx+28, ty+72, 42, 8, cuffTone)
		c.framebuf.DrawRect(tx+30, ty+80, 52, 75, sleeveTone)
		return
	}

	// 3. Tools (Pickaxe, Sword, Axe, Shovel, Hoe) - authentic hero scale
	props, isTool := inventory.GetToolProperties(selected.ItemID)
	if isTool {
		_ = props
		sprite := render.GetItemSprite16x16(selected.ItemID)
		toolScale := 5 // 5px per texel gives authentic ~80x80px weapon
		toolX := hx - 10
		toolY := hy - 35
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				col := sprite[y][x]
				if (col >> 24) == 0 {
					continue
				}
				sx := toolX + x*toolScale
				sy := toolY + y*toolScale
				c.framebuf.DrawRect(sx+1, sy+1, toolScale, toolScale, darkenColor(col, 0.60))
				c.framebuf.DrawRect(sx, sy, toolScale, toolScale, col)
			}
		}
		// Steve's fist and forearm grasping the lower handle
		handBaseX := toolX + 2*toolScale
		handBaseY := toolY + 10*toolScale
		c.framebuf.DrawRect(handBaseX-6, handBaseY-4, 32, 28, skinTone)
		c.framebuf.DrawRect(handBaseX-4, handBaseY-10, 16, 10, skinShade)
		c.framebuf.DrawRect(handBaseX+12, handBaseY-8, 12, 8, skinTone)
		c.framebuf.DrawRect(handBaseX+10, handBaseY+20, 48, 32, skinTone)
		c.framebuf.DrawRect(handBaseX+22, handBaseY+46, 46, 8, cuffTone)
		c.framebuf.DrawRect(handBaseX+26, handBaseY+54, 56, 80, sleeveTone)
		return
	}

	// 4. Non-block item materials (Diamond, Ingot, Coal, Redstone, Stick, Bone, etc.)
	if !inventory.IsPlaceableBlock(selected.ItemID) {
		ix := hx + 5
		iy := hy - 25
		itemScale := 5
		sprite := render.GetItemSprite16x16(selected.ItemID)
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				col := sprite[y][x]
				if (col >> 24) == 0 {
					continue
				}
				sx := ix + x*itemScale
				sy := iy + y*itemScale
				c.framebuf.DrawRect(sx+1, sy+1, itemScale, itemScale, darkenColor(col, 0.60))
				c.framebuf.DrawRect(sx, sy, itemScale, itemScale, col)
			}
		}
		c.framebuf.DrawRect(ix+16, iy+54, 34, 24, skinTone)
		c.framebuf.DrawRect(ix+24, iy+74, 44, 8, cuffTone)
		c.framebuf.DrawRect(ix+28, iy+82, 54, 75, sleeveTone)
		return
	}

	// 5. Authentic 3D Isometric Textured Voxel Block (Held in palm)
	cx := hx + 10
	cy := hy - 5
	blockScale := 2 // 2px per texel gives authentic ~64px isometric block

	// Top Face (Diamond quad, Face 2, 1.0 full light)
	for ty := 0; ty < 16; ty++ {
		for tx := 0; tx < 16; tx++ {
			u := float32(tx) / 16.0
			v := float32(ty) / 16.0
			col := render.SampleBlockColor(selected.ItemID, 2, u, v, 1.0)
			sx := cx + (tx-ty)*blockScale
			sy := cy - 12 + (tx+ty)*blockScale/2
			c.framebuf.DrawRect(sx, sy, blockScale, (blockScale+1)/2, col)
		}
	}

	// Left Face (Parallelogram, Face 1, 0.8 directional shade)
	for ty := 0; ty < 16; ty++ {
		for tx := 0; tx < 16; tx++ {
			u := float32(tx) / 16.0
			v := float32(ty) / 16.0
			col := render.SampleBlockColor(selected.ItemID, 1, u, v, 0.80)
			sx := cx - 16*blockScale + tx*blockScale
			sy := cy + (tx+ty*2)*blockScale/2
			c.framebuf.DrawRect(sx, sy, blockScale, blockScale, col)
		}
	}

	// Right Face (Parallelogram, Face 0, 0.6 directional shade)
	for ty := 0; ty < 16; ty++ {
		for tx := 0; tx < 16; tx++ {
			u := float32(tx) / 16.0
			v := float32(ty) / 16.0
			col := render.SampleBlockColor(selected.ItemID, 0, u, v, 0.60)
			sx := cx + tx*blockScale
			sy := cy + 16 - (tx-ty*2)*blockScale/2
			c.framebuf.DrawRect(sx, sy, blockScale, blockScale, col)
		}
	}

	// Steve's hand supporting and grasping the bottom of the block
	c.framebuf.DrawRect(cx-8, cy+20, 32, 20, skinTone)
	c.framebuf.DrawRect(cx+4, cy+36, 36, 6, cuffTone)
	c.framebuf.DrawRect(cx+8, cy+42, 44, 60, sleeveTone)
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			stack := debug.Stack()
			msg := fmt.Sprintf("FATAL CLIENT PANIC: %v\n\nStack:\n%s\n", r, string(stack))
			log.Println(msg)
			writeCrashLog(msg)
			os.Exit(1)
		}
	}()
	if err := configureRuntimeCrashOutput(); err != nil {
		log.Printf("[Client] Could not configure runtime crash output: %v", err)
	}
	log.Printf("[Client] Build: %s", clientBuildFingerprint())

	singleplayer := flag.Bool("singleplayer", true, "Run singleplayer embedded server with procedural world")
	serverAddr := flag.String("server", "", "Multiplayer server address (e.g. 127.0.0.1:25565)")
	username := flag.String("username", "Steve", "Player username")
	benchmark := flag.Bool("benchmark", false, "Run client rendering benchmark")
	cliMode := flag.Bool("cli", false, "Run in terminal CLI mode instead of GUI window")
	width := flag.Int("width", 800, "Window width")
	height := flag.Int("height", 600, "Window height")
	flag.Parse()

	isSP := *singleplayer
	if *serverAddr != "" {
		isSP = false
	}
	writeCrashLog("CLIENT MODE: " + clientModeDescription(isSP, *cliMode, *benchmark) + "\n" + clientLaunchPaths())

	client := NewClient(*serverAddr, *username, isSP, *width, *height)
	if configDir, err := os.UserConfigDir(); err == nil {
		log.Printf("[Client] Crash log path: %s", filepath.Join(configDir, "minecraft-go", "crash.log"))
	}

	if *benchmark {
		const frames = 1000
		log.Printf("[Client] Preparing terrain and running rendering benchmark (%d frames)...", frames)
		sections, triangles, elapsed, err := runClientRenderingBenchmark(client, frames)
		if err != nil {
			log.Printf("[Benchmark] Failed: %v", err)
			os.Exit(1)
		}
		fps := float64(frames) / elapsed.Seconds()
		mspt := elapsed.Seconds() * 1000.0 / float64(frames)
		log.Printf("[Benchmark] Completed: %.2f FPS, %.3f ms/frame, %d terrain sections, %d triangles", fps, mspt, sections, triangles)
		recordClientNormalExit()
		return
	}

	if !isSP {
		if err := client.Connect(); err != nil {
			log.Fatalf("[Client] Connection error: %v", err)
		}
	}

	log.Printf("==================================================")
	log.Printf("   Minecraft-Go (experimental voxel sandbox)     ")
	log.Printf("   Player: %s | Mode: %s                        ", *username, map[bool]string{true: "Singleplayer (Embedded)", false: "Multiplayer"}[isSP])
	log.Printf("==================================================")

	if *cliMode {
		if isSP && client.engine == nil {
			client.StartSingleplayerWorld("cli_world", true, 12345, "CLI World", 0)
		}
		runInteractiveLoop(client)
		recordClientNormalExit()
		return
	}

	if err := runGraphicalWindow(client, *width, *height); err != nil {
		log.Printf("[Client] Graphical client stopped: %v", err)
		os.Exit(1)
	}
	recordClientNormalExit()
}

func runClientRenderingBenchmark(c *Client, frames int) (sections, triangles int, elapsed time.Duration, err error) {
	if c == nil {
		return 0, 0, 0, errors.New("benchmark client is nil")
	}
	if frames <= 0 {
		return 0, 0, 0, errors.New("benchmark frame count must be positive")
	}
	defer func() {
		if c.engine == nil && c.saveMgr == nil {
			return
		}
		if saveErr := c.SaveAndQuitToTitle(); saveErr != nil {
			if err == nil {
				err = fmt.Errorf("close benchmark world: %w", saveErr)
			} else {
				err = errors.Join(err, fmt.Errorf("close benchmark world: %w", saveErr))
			}
			if c.engine != nil {
				if closeErr := c.discardFailedWorldStart(); closeErr != nil {
					err = errors.Join(err, fmt.Errorf("discard benchmark world after save failure: %w", closeErr))
				}
			}
		}
	}()

	c.StartSingleplayerWorld("benchmark_world", true, 12345, "Benchmark", 1)
	if c.engine == nil || c.saveMgr == nil || c.player == nil {
		return 0, 0, 0, errors.New("benchmark world failed to start")
	}
	sections, triangles, err = c.warmBenchmarkScene(1, 90*time.Second)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("prepare benchmark terrain: %w", err)
	}
	start := time.Now()
	for i := 0; i < frames; i++ {
		c.RenderFrame()
	}
	elapsed = time.Since(start)
	return sections, triangles, elapsed, nil
}

func recordClientNormalExit() {
	writeCrashLog("CLIENT SHUTDOWN (normal)")
}

func clientModeDescription(singleplayer, cliMode, benchmark bool) string {
	if benchmark {
		return "benchmark"
	}
	mode := "multiplayer"
	if singleplayer {
		mode = "singleplayer"
	}
	interfaceMode := "graphical"
	if cliMode {
		interfaceMode = "cli"
	}
	return interfaceMode + " " + mode
}

// clientLaunchPaths records the resolved executable and working directory so
// crash reports can distinguish the installed launcher binary from a stale
// build or a binary started from another checkout.
func clientLaunchPaths() string {
	var details strings.Builder
	if executable, err := os.Executable(); err == nil {
		fmt.Fprintf(&details, "CLIENT EXECUTABLE: %s\n", executable)
	} else {
		fmt.Fprintf(&details, "CLIENT EXECUTABLE: unavailable (%v)\n", err)
	}
	if workingDirectory, err := os.Getwd(); err == nil {
		fmt.Fprintf(&details, "CLIENT WORKING DIRECTORY: %s", workingDirectory)
	} else {
		fmt.Fprintf(&details, "CLIENT WORKING DIRECTORY: unavailable (%v)", err)
	}
	return details.String()
}

// configureRuntimeCrashOutput mirrors otherwise-unhandled runtime panics and
// fatal errors to the same persistent log used by the client panic handlers.
// A recover in main cannot observe a panic from a different goroutine, so this
// keeps those process-ending stacks available after the client exits.
func configureRuntimeCrashOutput() error {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("locate user config directory: %w", err)
	}
	logDir := filepath.Join(configDir, "minecraft-go")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("create crash log directory %q: %w", logDir, err)
	}
	logPath := filepath.Join(logDir, "crash.log")
	file, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("open crash log %q: %w", logPath, err)
	}
	if err := debug.SetCrashOutput(file, debug.CrashOptions{}); err != nil {
		_ = file.Close()
		return fmt.Errorf("configure runtime crash output %q: %w", logPath, err)
	}
	if err := file.Close(); err != nil { // SetCrashOutput owns a duplicated descriptor after success.
		log.Printf("[Client] Could not close crash log setup handle %q: %v", logPath, err)
	}
	log.Printf("[Client] Runtime crash output path: %s", logPath)
	writeCrashLog("CLIENT STARTUP")
	return nil
}

func clientBuildFingerprint() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info == nil {
		return "go=unknown revision=unknown time=unknown modified=unknown"
	}
	settings := make(map[string]string, len(info.Settings))
	for _, setting := range info.Settings {
		settings[setting.Key] = setting.Value
	}
	value := func(key string) string {
		if result := settings[key]; result != "" {
			return result
		}
		return "unknown"
	}
	return fmt.Sprintf("go=%s revision=%s time=%s modified=%s",
		info.GoVersion, value("vcs.revision"), value("vcs.time"), value("vcs.modified"))
}

func stopClientStallWatchdog(done chan<- struct{}, stopped <-chan struct{}) {
	close(done)
	<-stopped
}

const (
	uiStallWatchdogInterval = 250 * time.Millisecond
	uiStallReportAfter      = 1500 * time.Millisecond
	uiStallStackInitialSize = 1 << 20
	uiStallStackMaxSize     = 16 << 20
)

func captureAllGoroutineStacks() []byte {
	return captureGoroutineStacks(runtime.Stack, uiStallStackInitialSize, uiStallStackMaxSize)
}

func captureGoroutineStacks(stack func([]byte, bool) int, initialSize, maxSize int) []byte {
	if initialSize < 1 {
		initialSize = 1
	}
	if maxSize < initialSize {
		maxSize = initialSize
	}
	for size := initialSize; ; {
		buffer := make([]byte, size)
		n := stack(buffer, true)
		if n < 0 {
			n = 0
		} else if n > len(buffer) {
			n = len(buffer)
		}
		if n < len(buffer) {
			return buffer[:n]
		}
		if size == maxSize {
			return append(buffer[:n], []byte("\n[goroutine stack capture reached its size limit; output may be truncated]\n")...)
		}
		size *= 2
		if size > maxSize {
			size = maxSize
		}
	}
}

func runClientTaskWithPanicLog(taskName string, task func()) (taskErr error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			stack := debug.Stack()
			msg := fmt.Sprintf("CLIENT BACKGROUND TASK PANIC (%s): %v\n\nStack:\n%s", taskName, recovered, stack)
			log.Print(msg)
			writeCrashLog(msg)
			taskErr = fmt.Errorf("%s failed after an unexpected panic: %v", taskName, recovered)
		}
	}()
	task()
	return nil
}

func writeCrashLog(contents string) {
	crashLogMu.Lock()
	defer crashLogMu.Unlock()
	configDir, err := os.UserConfigDir()
	if err != nil {
		log.Printf("[Client] Could not locate user config directory for crash log: %v", err)
		return
	}
	logDir := filepath.Join(configDir, "minecraft-go")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		log.Printf("[Client] Could not create crash log directory %q: %v", logDir, err)
		return
	}
	logPath := filepath.Join(logDir, "crash.log")
	file, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Printf("[Client] Could not write crash log %q: %v", logPath, err)
		return
	}
	_, writeErr := fmt.Fprintf(file, "\n===== %s =====\nProcess: pid=%d\nBuild: %s\n%s\n",
		time.Now().Format(time.RFC3339Nano), os.Getpid(), clientBuildFingerprint(), contents)
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		if writeErr != nil {
			log.Printf("[Client] Could not append crash details to %q: %v", logPath, writeErr)
		}
		if closeErr != nil {
			log.Printf("[Client] Could not close crash log %q: %v", logPath, closeErr)
		}
		return
	}
	log.Printf("[Client] Crash details saved to %s", logPath)
}

func runGraphicalWindow(c *Client, w, h int) (panicErr error) {
	return runGraphicalWindowWithFactory(c, w, h, render.NewNativeWindow)
}

func finishWindowWorldShutdown(previousErr error, shutdown func() error) error {
	if shutdown == nil {
		return previousErr
	}
	if err := shutdown(); err != nil {
		return errors.Join(previousErr, fmt.Errorf("save world during window shutdown: %w", err))
	}
	return previousErr
}

func runGraphicalWindowWithFactory(c *Client, w, h int, createWindow func(string, int, int) (*render.Window, error)) (panicErr error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer func() {
		if r := recover(); r != nil {
			stack := debug.Stack()
			msg := fmt.Sprintf("FATAL GRAPHICAL WINDOW PANIC: %v\n\nStack:\n%s\n", r, string(stack))
			log.Println(msg)
			writeCrashLog(msg)
			panicErr = fmt.Errorf("graphical window panic: %v", r)
		}
	}()

	var loopHeartbeat atomic.Int64
	loopHeartbeat.Store(time.Now().UnixNano())
	var phase atomic.Value
	phase.Store("native window creation")
	var hangReported atomic.Bool
	watchdogDone := make(chan struct{})
	watchdogStopped := make(chan struct{})
	go func() {
		defer close(watchdogStopped)
		_ = runClientTaskWithPanicLog("UI stall watchdog", func() {
			ticker := time.NewTicker(uiStallWatchdogInterval)
			defer ticker.Stop()
			for {
				select {
				case <-watchdogDone:
					return
				case <-ticker.C:
					lastProgress := time.Unix(0, loopHeartbeat.Load())
					stalledFor := time.Since(lastProgress)
					// Capture the blocked phase and goroutine stacks before Windows
					// terminates an unresponsive native window without diagnostics.
					if stalledFor < uiStallReportAfter {
						hangReported.Store(false)
						continue
					}
					if !hangReported.CompareAndSwap(false, true) {
						continue
					}
					stacks := captureAllGoroutineStacks()
					msg := fmt.Sprintf("CLIENT UI STALL: phase=%s; no main-loop progress for %s\n\nGoroutine stacks:\n%s", phase.Load(), stalledFor.Round(time.Second), stacks)
					log.Print(msg)
					writeCrashLog(msg)
				}
			}
		})
	}()
	var stopWatchdogOnce sync.Once
	stopWatchdog := func() {
		stopWatchdogOnce.Do(func() {
			stopClientStallWatchdog(watchdogDone, watchdogStopped)
		})
	}
	// The early defer also stops the monitor if native window construction fails.
	defer stopWatchdog()

	title := fmt.Sprintf("Minecraft-Go - %s", c.username)
	wnd, err := createWindow(title, w, h)
	if err != nil {
		failure := fmt.Errorf("open native graphical window: %w", err)
		log.Printf("[Client] %v", failure)
		writeCrashLog("GRAPHICAL WINDOW INITIALIZATION FAILED: " + failure.Error())
		return failure
	}
	phase.Store("native window setup")
	loopHeartbeat.Store(time.Now().UnixNano())
	c.wndRef = wnd
	wnd.SetPanicHandler(func(message string, recovered any, stack []byte) {
		msg := fmt.Sprintf("CLIENT WINDOW CALLBACK PANIC (%s): %v\n\nStack:\n%s", message, recovered, stack)
		log.Print(msg)
		writeCrashLog(msg)
	})
	presentErrors := make(chan error, 1)
	wnd.SetPresentErrorHandler(func(err error) {
		select {
		case presentErrors <- err:
		default:
		}
	})
	defer func() {
		if c.worldStartDone != nil {
			<-c.worldStartDone
		}
		if c.quitSaveDone != nil {
			<-c.quitSaveDone
		}
		c.wndRef = nil
		panicErr = finishWindowWorldShutdown(panicErr, c.shutdownWorldAfterWindow)
		if panicErr != nil {
			log.Printf("[Client] Graphical window cleanup reported an error: %v", panicErr)
		}
	}()
	// Destroy the native window before the potentially slow final disk flush.
	// This keeps Windows from treating an intentionally saving process as a
	// window that stopped responding.
	defer wnd.Close()
	// Stop and join the monitor before destroying the window or performing the
	// potentially slow final save. Otherwise a normal multi-second flush can be
	// misreported as a frozen UI and pollute the crash log with a false alarm.
	defer stopWatchdog()

	if c.screenState == ScreenTitle {
		wnd.SetMouseCaptured(false)
	}

	log.Printf("[Client] Native 3D game window opened (%dx%d)! Controls: WASD to move, Space to jump, Mouse rotates camera directly, Left-click to mine, Right-click to place, 1-9 to select hotbar.", w, h)
	enterUIPhase := func(name string) func() {
		phase.Store(name)
		return func() { phase.Store("main UI loop") }
	}

	// Single key-press actions
	wnd.OnKeyClick = func(vkCode int) {
		defer enterUIPhase("keyboard input callback")()
		c.syncCreativeOperatorTabVisibility()
		if c.worldInputBlocked() {
			return
		}
		// Global hotkeys (Fullscreen F11 and Alt+Enter work on any screen)
		if vkCode == 0x7A || (vkCode == 0x0D && wnd.IsKeyDown(0x12)) {
			wnd.ToggleFullscreen()
			return
		}

		if c.screenState == ScreenTitle {
			if vkCode == 0x1B || vkCode == 0x51 { // Esc or Q: quit
				wnd.RequestClose()
				return
			}
			return
		}
		if c.screenState == ScreenMultiplayer {
			if vkCode == 0x1B {
				c.screenState = ScreenTitle
				c.serverScreenStatus = ""
			}
			return
		}
		if c.screenState == ScreenServerEntry {
			if vkCode == 0x1B {
				c.screenState = ScreenMultiplayer
				c.serverEntryStatus = ""
			}
			return
		}
		if c.screenState == ScreenOptions {
			if vkCode == 0x1B {
				c.closeOptionsScreen()
			}
			return
		}
		if c.screenState == ScreenWorldSelect {
			if vkCode == 0x1B { // Esc: return to title
				c.screenState = ScreenTitle
			}
			return
		}
		if c.screenState == ScreenNewWorld {
			if vkCode == 0x1B { // Esc: return to world select
				c.screenState = ScreenWorldSelect
			}
			return
		}

		if c.isSignEditorOpen {
			switch vkCode {
			case 0x1B: // Escape confirms and closes the sign editor.
				c.closeSignEditor(true)
			case 0x09: // Tab toggles between the two written faces.
				c.setSignEditorSide(!c.signEditorBack)
			case 0x0D: // Enter advances to the next line.
				if c.signEditorActiveLine < 3 {
					c.signEditorActiveLine++
				} else {
					c.closeSignEditor(true)
				}
			case 0x26: // Up arrow.
				c.signEditorActiveLine = max(0, c.signEditorActiveLine-1)
			case 0x28: // Down arrow.
				c.signEditorActiveLine = min(3, c.signEditorActiveLine+1)
			}
			return
		}
		if c.player != nil && c.player.Health <= 0 {
			return
		}
		if c.lecternBookOpen {
			switch vkCode {
			case 0x1B:
				c.closeLecternBook()
			case 0x25:
				c.stepLecternBookPage(-2)
			case 0x27, 0x0D:
				c.stepLecternBookPage(2)
			}
			return
		}

		if c.isChatOpen {
			if vkCode == 0x1B { // Escape: cancel chat
				c.isChatOpen = false
				c.chatInput = ""
				wnd.SetMouseCaptured(true)
			}
			return
		}
		if c.isCreative && c.showInventoryGUI && !c.isCraftingTableOpen && !c.isLoomOpen && !c.isGrindstoneOpen && c.creativeTab == inventory.CreativeHotbar && vkCode >= 0x31 && vkCode <= 0x39 && c.player != nil && c.player.Inventory != nil {
			preset := vkCode - 0x31
			if wnd.IsKeyDown(0x11) { // Ctrl+1..9 saves the current hotbar preset.
				copy(c.creativeHotbars[preset][:], c.player.Inventory.Slots[:9])
				if err := saveCreativeHotbarPresets(c.creativeHotbars); err != nil {
					log.Printf("[Creative] Failed to save hotbar presets: %v", err)
				}
				return
			}
			if wnd.IsKeyDown(0x10) { // Shift+1..9 loads a saved preset.
				copy(c.player.Inventory.Slots[:9], c.creativeHotbars[preset][:])
				return
			}
		}
		if c.isCreative && c.showInventoryGUI && !c.isCraftingTableOpen && !c.isLoomOpen && !c.isGrindstoneOpen &&
			vkCode >= 0x31 && vkCode <= 0x39 && c.player != nil && c.player.Inventory != nil && c.framebuf != nil {
			mx, my := wnd.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
			hit := render.HitTestCreativeInventory(c.framebuf.Width, c.framebuf.Height, c.creativeTab, c.creativeSearch, c.creativeScrollRow, mx, my, c.creativeHotbars)
			items := inventory.SearchCreativeCatalogView(c.creativeTab, c.creativeSearch)
			if c.creativeTab == inventory.CreativeHotbar {
				if applyCreativeHotbarKey(c.player.Inventory, hit, items, vkCode-0x31, c.creativeHotbars) {
					return
				}
			} else if applyCreativeHotbarKey(c.player.Inventory, hit, items, vkCode-0x31) {
				return
			}
		}
		if c.showAdvancementsGUI && (vkCode == 0x1B || vkCode == 0x4C) {
			c.closeAdvancementsGUI()
			wnd.SetMouseCaptured(!c.showPauseMenu)
			return
		}
		if c.showAdvancementsGUI && (vkCode == 0x25 || vkCode == 0x27) {
			const tabCount = 5
			if vkCode == 0x25 {
				c.advancementTab = (c.advancementTab + tabCount - 1) % tabCount
			} else {
				c.advancementTab = (c.advancementTab + 1) % tabCount
			}
			c.advancementScroll = 0
			return
		}
		if c.isCreative && c.showInventoryGUI && !c.isLoomOpen && !c.isGrindstoneOpen && c.creativeSearchActive {
			if wnd.IsKeyDown(0x11) {
				switch vkCode {
				case 0x41: // Ctrl+A
					c.creativeSearchAnchor = 0
					c.creativeSearchCursor = len([]rune(c.creativeSearch))
					return
				case 0x43: // Ctrl+C
					start, end := min(c.creativeSearchCursor, c.creativeSearchAnchor), max(c.creativeSearchCursor, c.creativeSearchAnchor)
					runes := []rune(c.creativeSearch)
					if start != end {
						render.WriteClipboardText(string(runes[start:end]))
					}
					return
				case 0x58: // Ctrl+X
					start, end := min(c.creativeSearchCursor, c.creativeSearchAnchor), max(c.creativeSearchCursor, c.creativeSearchAnchor)
					runes := []rune(c.creativeSearch)
					if start != end && render.WriteClipboardText(string(runes[start:end])) {
						c.creativeSearch, c.creativeSearchCursor, c.creativeSearchAnchor, _ = replaceCreativeSearchSelection(c.creativeSearch, c.creativeSearchCursor, c.creativeSearchAnchor, "", 64)
						c.creativeScrollRow = 0
					}
					return
				case 0x56: // Ctrl+V
					if paste, ok := render.ReadClipboardText(); ok {
						if query, cursor, anchor, changed := replaceCreativeSearchSelection(c.creativeSearch, c.creativeSearchCursor, c.creativeSearchAnchor, paste, 64); changed {
							c.creativeSearch, c.creativeSearchCursor, c.creativeSearchAnchor = query, cursor, anchor
							c.creativeScrollRow = 0
						}
					}
					return
				}
			}
			if query, cursor, anchor, handled := editCreativeSearchKey(c.creativeSearch, c.creativeSearchCursor, c.creativeSearchAnchor, vkCode, wnd.IsKeyDown(0x10)); handled {
				if query != c.creativeSearch {
					c.creativeScrollRow = 0
				}
				c.creativeSearch, c.creativeSearchCursor, c.creativeSearchAnchor = query, cursor, anchor
				return
			}
			switch vkCode {
			case 0x09: // Tab leaves the search field and focuses its category tab.
				c.creativeSearchActive = false
				c.creativeKeyboardFocus = render.GUISlotHit{Type: render.SlotCreativeTab, Index: int(c.creativeTab)}
				return
			case 0x0D: // Enter ends search editing
				c.creativeSearchActive = false
				c.creativeKeyboardFocus = render.GUISlotHit{Type: render.SlotCreativeItem, Index: 0}
				return
			case 0x1B, 0x45: // Escape or E closes the inventory below
				c.creativeSearchActive = false
			default:
				return
			}
		}
		if c.isCreative && c.showInventoryGUI && !c.isCraftingTableOpen && !c.isLoomOpen && !c.isGrindstoneOpen && !c.creativeSearchActive {
			if focus, category, scroll, handled := moveCreativeKeyboardFocus(c.creativeKeyboardFocus, vkCode, wnd.IsKeyDown(0x10), c.creativeTab, c.creativeSearch, c.creativeScrollRow, c.creativeHotbars); handled {
				c.creativeKeyboardFocus, c.creativeTab, c.creativeScrollRow = focus, category, scroll
				if focus.Type == render.SlotCreativeTab && (vkCode == 0x0D || vkCode == 0x20) {
					c.creativeTab = inventory.CreativeCategory(focus.Index)
					c.creativeSearch = ""
					c.creativeScrollRow = 0
					c.creativeSearchActive = c.creativeTab == inventory.CreativeAll
					if c.creativeSearchActive {
						c.creativeSearchCursor, c.creativeSearchAnchor = 0, 0
					} else if c.creativeTab == inventory.CreativeInventory {
						c.creativeKeyboardFocus = render.GUISlotHit{Type: render.SlotInventory, Index: 9}
					}
				}
				if focus.Type == render.SlotCreativeItem && (vkCode == 0x0D || vkCode == 0x20) {
					items := inventory.SearchCreativeCatalogView(c.creativeTab, c.creativeSearch)
					if c.creativeTab == inventory.CreativeHotbar {
						items = render.CreativeHotbarCatalog(c.creativeHotbars)
					}
					if focus.Index >= 0 && focus.Index < len(items) {
						if c.creativeTab == inventory.CreativeHotbar {
							if applyCreativeHotbarPresetClick(&c.creativeHotbars, &c.cursorItem, focus.Index, 1) {
								if err := saveCreativeHotbarPresets(c.creativeHotbars); err != nil {
									log.Printf("[Creative] Failed to save hotbar presets: %v", err)
								}
							}
						} else {
							button := 1
							if wnd.IsKeyDown(0x11) {
								button = 2
							}
							c.pickCreativeCatalogItem(items[focus.Index], button, wnd.IsKeyDown(0x10))
						}
					}
				}
				if focus.Type == render.SlotInventory && (vkCode == 0x0D || vkCode == 0x20) && c.player != nil && c.player.Inventory != nil {
					button := 1
					if wnd.IsKeyDown(0x11) {
						button = 2
					}
					applyCreativeInventoryKeyboardSlot(c.player.Inventory, &c.cursorItem, focus.Index, button, wnd.IsKeyDown(0x10))
				}
				if focus.Type == render.SlotCreativeArmor && (vkCode == 0x0D || vkCode == 0x20) && c.player != nil && c.player.Inventory != nil {
					button := 1
					if wnd.IsKeyDown(0x11) {
						button = 2
					}
					if applyCreativeArmorKeyboardSlot(c.player.Inventory, &c.cursorItem, focus.Index, button, wnd.IsKeyDown(0x10)) {
						c.syncPlayerArmorProtection()
					}
				}
				if focus.Type == render.SlotOffhand && (vkCode == 0x0D || vkCode == 0x20) && c.player != nil && c.player.Inventory != nil {
					button := 1
					if wnd.IsKeyDown(0x11) {
						button = 2
					}
					applyCreativeOffhandClick(c.player.Inventory, &c.cursorItem, button, wnd.IsKeyDown(0x10))
				}
				if focus.Type == render.SlotCreativeTrash && (vkCode == 0x0D || vkCode == 0x20) && c.player != nil && c.player.Inventory != nil {
					if wnd.IsKeyDown(0x10) {
						for i := range c.player.Inventory.Slots {
							c.player.Inventory.Slots[i] = inventory.ItemStack{}
						}
						for i := range c.player.Inventory.Armor {
							c.player.Inventory.Armor[i] = inventory.ItemStack{}
						}
						c.player.Inventory.Offhand = inventory.ItemStack{}
						c.syncPlayerArmorProtection()
					}
					c.cursorItem = inventory.ItemStack{}
				}
				return
			}
		}
		switch vkCode {
		case 0x46: // F: Swap main hand and offhand
			if c.screenState == ScreenPlaying && !c.showPauseMenu && !c.showInventoryGUI && !c.isFurnaceOpen && !c.isBrewingStandOpen && !c.isHopperOpen && !c.isCrafterOpen && !c.isChestOpen && c.player != nil && c.player.Inventory != nil {
				c.player.Inventory.SwapSelectedWithOffhand()
			}
		case 0x52: // R: Place
			c.PlaceBlockInFront()
		case 0x45: // E: Toggle Inventory & Crafting GUI
			if !c.showPauseMenu {
				if c.showInventoryGUI || c.isFurnaceOpen || c.isBrewingStandOpen || c.isHopperOpen || c.isCrafterOpen || c.isChestOpen {
					c.CloseCurrentGUI()
				} else {
					c.showInventoryGUI = true
					c.isCraftingTableOpen = false
					c.isFurnaceOpen = false
					c.isBrewingStandOpen = false
					c.isHopperOpen = false
					c.isCrafterOpen = false
					c.closeChest()
					c.creativeSearch = ""
					c.creativeSearchCursor = 0
					c.creativeSearchAnchor = 0
					c.creativeKeyboardFocus = render.GUISlotHit{Type: render.SlotNone, Index: -1}
					if c.isCreative {
						// Java 26.4 opens the creative inventory on the Search tab
						// with its query field ready for typing.
						c.creativeTab = inventory.CreativeAll
						c.creativeSearchActive = true
					} else {
						c.creativeSearchActive = false
					}
					wnd.SetMouseCaptured(false)
				}
			}
		case 0x4C: // L: Advancements
			if !c.showPauseMenu && !c.showInventoryGUI && !c.isFurnaceOpen && !c.isBrewingStandOpen && !c.isHopperOpen && !c.isCrafterOpen && !c.isChestOpen && !c.isChatOpen {
				c.showAdvancementsGUI = !c.showAdvancementsGUI
				if c.showAdvancementsGUI {
					c.advancementsFromPause = false
				}
				wnd.SetMouseCaptured(!c.showAdvancementsGUI)
			}
		case 0x54: // T: Open Chat
			if !c.showPauseMenu && !c.showInventoryGUI && !c.isFurnaceOpen && !c.isBrewingStandOpen && !c.isHopperOpen && !c.isCrafterOpen && !c.isChestOpen {
				c.isChatOpen = true
				c.chatInput = ""
				wnd.SetMouseCaptured(false)
			}
		case 0xBF: // / (Slash): Open Command Line
			if !c.showPauseMenu && !c.showInventoryGUI && !c.isFurnaceOpen && !c.isBrewingStandOpen && !c.isHopperOpen && !c.isCrafterOpen && !c.isChestOpen {
				c.isChatOpen = true
				c.chatInput = "/"
				wnd.SetMouseCaptured(false)
			}
		case 0x1B: // Escape: Close GUI or toggle Pause Menu
			if c.simulationTickFailed.Load() {
				return
			} else if c.showInventoryGUI || c.isFurnaceOpen || c.isBrewingStandOpen || c.isHopperOpen || c.isCrafterOpen || c.isChestOpen {
				c.CloseCurrentGUI()
			} else if c.showAdvancementsGUI {
				c.closeAdvancementsGUI()
				wnd.SetMouseCaptured(!c.showPauseMenu)
			} else {
				c.showPauseMenu = !c.showPauseMenu
				if c.engine != nil {
					c.engine.SetPaused(c.showPauseMenu)
				}
				wnd.SetMouseCaptured(!c.showPauseMenu)
			}
		case 0x72: // F3: Toggle Debug Screen
			c.showDebugF3 = !c.showDebugF3
		case 0x74: // F5: Toggle Perspective (First-Person, Third-Person Back, Third-Person Front)
			c.perspectiveMode = (c.perspectiveMode + 1) % 3
		case 0x7A: // F11: Toggle Fullscreen
			wnd.ToggleFullscreen()
		case 0x0D: // Enter: Alt+Enter toggles fullscreen
			if wnd.IsKeyDown(0x12) { // VK_MENU (Alt)
				wnd.ToggleFullscreen()
			}
		case 0x51: // Q: Quit immediately if in pause menu, or throw/drop held item in game
			if c.showPauseMenu {
				if c.simulationTickFailed.Load() {
					c.beginDiscardFailedWorldToTitle(wnd)
				} else {
					c.beginSaveAndQuitToTitle(wnd)
				}
			} else if !c.showInventoryGUI && !c.isFurnaceOpen && !c.isBrewingStandOpen && !c.isHopperOpen && !c.isCrafterOpen && !c.isChestOpen && !c.isChatOpen {
				c.DropHeldItem(wnd.IsKeyDown(0x11)) // Ctrl+Q drops full stack
			}
		case 0x31, 0x32, 0x33, 0x34, 0x35, 0x36, 0x37, 0x38, 0x39: // 1-9
			idx := vkCode - 0x31 + 1
			if c.player != nil && c.player.Inventory != nil && !c.showPauseMenu && !c.showInventoryGUI && !c.isFurnaceOpen && !c.isBrewingStandOpen && !c.isHopperOpen && !c.isCrafterOpen && !c.isChestOpen {
				c.player.Inventory.SelectedHotbar = idx - 1
			}
		}
	}

	// Mouse wheel hotbar switching
	wnd.OnMouseWheel = func(delta int) {
		defer enterUIPhase("mouse wheel callback")()
		if c.worldInputBlocked() {
			return
		}
		if c.showInventoryGUI && c.isCreative && !c.isCraftingTableOpen && !c.isLoomOpen && !c.isGrindstoneOpen {
			maxScroll := creativeCatalogMaxScroll(c.creativeTab, c.creativeSearch)
			c.creativeScrollRow, c.creativeWheelRemainder = scrollCreativeCatalog(c.creativeScrollRow, delta, maxScroll, c.creativeWheelRemainder)
			return
		}
		if c.showAdvancementsGUI {
			if delta > 0 {
				c.advancementScroll = max(0, c.advancementScroll-1)
			} else if delta < 0 {
				c.advancementScroll++
			}
			return
		}
		if c.screenState != ScreenPlaying || c.showPauseMenu || c.showInventoryGUI || c.showAdvancementsGUI || c.isFurnaceOpen || c.isBrewingStandOpen || c.isHopperOpen || c.isCrafterOpen || c.isChestOpen || c.isChatOpen || c.player == nil || c.player.Inventory == nil {
			return
		}
		if delta > 0 {
			c.player.Inventory.SelectedHotbar = (c.player.Inventory.SelectedHotbar + 8) % 9
		} else if delta < 0 {
			c.player.Inventory.SelectedHotbar = (c.player.Inventory.SelectedHotbar + 1) % 9
		}
	}
	wnd.OnMouseMove = func() {
		defer enterUIPhase("mouse move callback")()
		if c.worldInputBlocked() {
			c.creativeDrag.reset()
			c.creativeScrollDrag = false
			c.creativeSearchDragging = false
			return
		}
		if c.creativeSearchDragging {
			if !wnd.IsMouseDown(1) || !c.showInventoryGUI || !c.isCreative || c.creativeTab != inventory.CreativeAll || c.framebuf == nil {
				c.creativeSearchDragging = false
			} else {
				mx, _ := wnd.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
				c.creativeSearchCursor = render.CreativeSearchCursorAt(c.framebuf.Width, c.framebuf.Height, c.creativeSearch, mx, c.creativeSearchCursor)
			}
		}
		if c.creativeDrag.Active {
			if !c.showInventoryGUI || !c.isCreative || c.isCraftingTableOpen || c.framebuf == nil {
				c.creativeDrag.reset()
			} else {
				mx, my := wnd.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
				hit := render.HitTestCreativeInventory(c.framebuf.Width, c.framebuf.Height, c.creativeTab, c.creativeSearch, c.creativeScrollRow, mx, my, c.creativeHotbars)
				if hit.Type == render.SlotInventory {
					c.creativeDrag.addTarget(hit.Index)
				} else if c.creativeTab == inventory.CreativeHotbar && hit.Type == render.SlotCreativeItem {
					c.creativeDrag.addPresetTarget(hit.Index)
				}
			}
		}
		if !c.creativeScrollDrag {
			return
		}
		if !wnd.IsMouseDown(1) || !c.showInventoryGUI || !c.isCreative || c.isCraftingTableOpen || c.framebuf == nil {
			c.creativeScrollDrag = false
			return
		}
		maxScroll := creativeCatalogMaxScroll(c.creativeTab, c.creativeSearch)
		_, my := wnd.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
		c.creativeScrollRow = render.CreativeScrollRowAtPointer(c.framebuf.Width, c.framebuf.Height, my, maxScroll, c.creativeScrollOffset)
	}
	wnd.OnMouseCancel = func() {
		defer enterUIPhase("mouse cancel callback")()
		c.creativeDrag.reset()
		c.creativeScrollDrag = false
		c.creativeSearchDragging = false
	}

	// Character input
	wnd.OnCharInput = func(ch rune) {
		defer enterUIPhase("character input callback")()
		if c.worldInputBlocked() {
			return
		}
		if c.isSignEditorOpen {
			c.handleSignEditorRune(ch)
			return
		}
		if c.screenState == ScreenServerEntry {
			if ch == '\r' || ch == '\n' {
				if c.serverEntryTitle == "直接连接" {
					c.beginServerConnect(c.serverEntryAddress)
					if !c.connecting {
						c.serverEntryStatus = "请输入服务器地址"
					}
				} else {
					c.saveServerEntry()
				}
				return
			}
			if ch == '\t' && c.serverEntryTitle != "直接连接" {
				c.serverEntryActiveField = 1 - c.serverEntryActiveField
				return
			}
			if ch == '\b' {
				if c.serverEntryActiveField == 0 {
					r := []rune(c.serverEntryName)
					if len(r) > 0 {
						c.serverEntryName = string(r[:len(r)-1])
					}
				} else {
					r := []rune(c.serverEntryAddress)
					if len(r) > 0 {
						c.serverEntryAddress = string(r[:len(r)-1])
					}
				}
				return
			}
			if ch >= 32 && ch != 127 {
				if c.serverEntryActiveField == 0 && len([]rune(c.serverEntryName)) < 64 {
					c.serverEntryName += string(ch)
				} else if c.serverEntryActiveField == 1 && len([]rune(c.serverEntryAddress)) < 255 {
					c.serverEntryAddress += string(ch)
				}
			}
			return
		}
		if c.screenState == ScreenNewWorld {
			if ch == '\r' || ch == '\n' { // Enter: create world
				dirName := fmt.Sprintf("world_%d", time.Now().Unix())
				var seed int64
				if c.newWorldSeedText != "" {
					if sVal, err := strconv.ParseInt(c.newWorldSeedText, 10, 64); err == nil {
						seed = sVal
					}
				}
				c.beginSingleplayerWorldStart(dirName, true, seed, c.newWorldName, c.newWorldMode)
				return
			}
			if ch == 27 { // Escape: cancel
				c.screenState = ScreenWorldSelect
				return
			}
			if ch == '\t' { // Tab: toggle between name and seed input
				c.newWorldActiveBox = 1 - c.newWorldActiveBox
				return
			}
			if ch == '\b' { // Backspace
				if c.newWorldActiveBox == 0 {
					if len(c.newWorldName) > 0 {
						r := []rune(c.newWorldName)
						c.newWorldName = string(r[:len(r)-1])
					}
				} else {
					if len(c.newWorldSeedText) > 0 {
						r := []rune(c.newWorldSeedText)
						c.newWorldSeedText = string(r[:len(r)-1])
					}
				}
				return
			}
			if ch >= 32 {
				if c.newWorldActiveBox == 0 {
					c.newWorldName += string(ch)
				} else {
					c.newWorldSeedText += string(ch)
				}
			}
			return
		}
		if c.isCreative && c.showInventoryGUI && !c.isCraftingTableOpen && !c.isLoomOpen && !c.isGrindstoneOpen && c.creativeSearchActive {
			if ch >= 32 && ch != 127 {
				if query, cursor, anchor, changed := insertCreativeSearchRune(c.creativeSearch, c.creativeSearchCursor, c.creativeSearchAnchor, ch, 64); changed {
					c.creativeSearch, c.creativeSearchCursor, c.creativeSearchAnchor = query, cursor, anchor
					c.creativeScrollRow = 0
				}
			}
			return
		}

		if !c.isChatOpen {
			return
		}
		if ch == '\r' || ch == '\n' { // Enter: execute
			cmdToRun := c.chatInput
			c.chatInput = ""
			c.isChatOpen = false
			wnd.SetMouseCaptured(true)
			c.ExecuteCommand(cmdToRun)
			return
		}
		if ch == '\b' { // Backspace
			if len(c.chatInput) > 0 {
				runes := []rune(c.chatInput)
				c.chatInput = string(runes[:len(runes)-1])
			}
			return
		}
		if ch == 27 { // Escape: cancel
			c.isChatOpen = false
			c.chatInput = ""
			wnd.SetMouseCaptured(true)
			return
		}
		if ch >= 32 { // Printable characters
			c.chatInput += string(ch)
		}
	}

	// Mouse button clicks
	wnd.OnMouseClick = func(btn int) {
		defer enterUIPhase("mouse click callback")()
		c.syncCreativeOperatorTabVisibility()
		if btn == 1 {
			c.creativeScrollDrag = false
		}
		if c.worldInputBlocked() {
			return
		}
		mx, my := wnd.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
		if c.lecternBookOpen {
			if btn == 1 {
				previous, next := render.LecternBookButtonRects(c.framebuf.Width, c.framebuf.Height)
				if pointInRect(mx, my, previous) {
					c.stepLecternBookPage(-2)
				} else if pointInRect(mx, my, next) {
					c.stepLecternBookPage(2)
				}
			}
			return
		}

		if c.screenState == ScreenTitle {
			if btn == 1 {
				// Singleplayer button
				if mx >= c.titleSpBtn[0] && mx <= c.titleSpBtn[0]+c.titleSpBtn[2] && my >= c.titleSpBtn[1] && my <= c.titleSpBtn[1]+c.titleSpBtn[3] {
					c.scanSavedWorlds()
					c.screenState = ScreenWorldSelect
					return
				}
				// Multiplayer button
				if mx >= c.titleMpBtn[0] && mx <= c.titleMpBtn[0]+c.titleMpBtn[2] && my >= c.titleMpBtn[1] && my <= c.titleMpBtn[1]+c.titleMpBtn[3] {
					c.serverScreenStatus = ""
					c.selectedServerIdx = -1
					c.screenState = ScreenMultiplayer
					return
				}
				// Quit button
				if mx >= c.titleQuitBtn[0] && mx <= c.titleQuitBtn[0]+c.titleQuitBtn[2] && my >= c.titleQuitBtn[1] && my <= c.titleQuitBtn[1]+c.titleQuitBtn[3] {
					wnd.RequestClose()
					return
				}
				if mx >= c.titleOptionsBtn[0] && mx <= c.titleOptionsBtn[0]+c.titleOptionsBtn[2] && my >= c.titleOptionsBtn[1] && my <= c.titleOptionsBtn[1]+c.titleOptionsBtn[3] {
					c.optionsFromPause = false
					c.screenState = ScreenOptions
					return
				}
			}
			return
		}
		if c.screenState == ScreenMultiplayer {
			if btn != 1 {
				return
			}
			for i, row := range c.serverListButtons.Rows {
				if i < len(c.multiplayerServers) && pointInRect(mx, my, row) {
					c.selectedServerIdx = i
					return
				}
			}
			selected := c.selectedServerIdx >= 0 && c.selectedServerIdx < len(c.multiplayerServers)
			switch {
			case pointInRect(mx, my, c.serverListButtons.Join) && selected:
				c.beginServerConnect(c.multiplayerServers[c.selectedServerIdx].Address)
			case pointInRect(mx, my, c.serverListButtons.Direct):
				c.openServerEntry("直接连接", "", "")
			case pointInRect(mx, my, c.serverListButtons.Add):
				c.openServerEntry("添加服务器", "", "")
			case pointInRect(mx, my, c.serverListButtons.Edit) && selected:
				server := c.multiplayerServers[c.selectedServerIdx]
				c.openServerEntry("编辑服务器信息", server.Name, server.Address)
			case pointInRect(mx, my, c.serverListButtons.Delete) && selected:
				c.multiplayerServers = append(c.multiplayerServers[:c.selectedServerIdx], c.multiplayerServers[c.selectedServerIdx+1:]...)
				if len(c.multiplayerServers) == 0 {
					c.selectedServerIdx = -1
				} else if c.selectedServerIdx >= len(c.multiplayerServers) {
					c.selectedServerIdx = len(c.multiplayerServers) - 1
				}
				if err := saveClientServers(c.multiplayerServers); err != nil {
					c.serverScreenStatus = "保存失败：" + err.Error()
				}
			case pointInRect(mx, my, c.serverListButtons.Done):
				c.screenState = ScreenTitle
			}
			return
		}
		if c.screenState == ScreenServerEntry {
			if btn != 1 {
				return
			}
			if pointInRect(mx, my, c.serverEntryNameRect) && c.serverEntryTitle != "直接连接" {
				c.serverEntryActiveField = 0
				return
			}
			if pointInRect(mx, my, c.serverEntryAddressRect) {
				c.serverEntryActiveField = 1
				return
			}
			if pointInRect(mx, my, c.serverEntryCancel) {
				c.serverEntryStatus = ""
				c.screenState = ScreenMultiplayer
				return
			}
			if pointInRect(mx, my, c.serverEntryPrimary) {
				if c.serverEntryTitle == "直接连接" {
					c.beginServerConnect(c.serverEntryAddress)
					if !c.connecting {
						c.serverEntryStatus = "请输入服务器地址"
					}
				} else {
					c.saveServerEntry()
				}
			}
			return
		}
		if c.screenState == ScreenOptions {
			if btn != 1 {
				return
			}
			if mx >= c.optionsDoneBtn[0] && mx <= c.optionsDoneBtn[0]+c.optionsDoneBtn[2] && my >= c.optionsDoneBtn[1] && my <= c.optionsDoneBtn[1]+c.optionsDoneBtn[3] {
				c.closeOptionsScreen()
				return
			}
			if mx >= c.optionsScaleBtn[0] && mx <= c.optionsScaleBtn[0]+c.optionsScaleBtn[2] && my >= c.optionsScaleBtn[1] && my <= c.optionsScaleBtn[1]+c.optionsScaleBtn[3] {
				maximum := render.MaximumGUIScaleFromDimensions(c.framebuf.Width, c.framebuf.Height)
				c.guiScaleChoice = (c.guiScaleChoice + 1) % (maximum + 1)
				render.SetGUIScaleOverride(c.guiScaleChoice)
				if err := saveClientGUIScaleChoice(c.guiScaleChoice); err != nil {
					log.Printf("[Client] Could not save GUI scale: %v", err)
				}
				return
			}
			if mx >= c.optionsOperatorItemsBtn[0] && mx <= c.optionsOperatorItemsBtn[0]+c.optionsOperatorItemsBtn[2] && my >= c.optionsOperatorItemsBtn[1] && my <= c.optionsOperatorItemsBtn[1]+c.optionsOperatorItemsBtn[3] {
				c.operatorItemsTab = !c.operatorItemsTab
				if err := saveClientOperatorItemsTab(c.operatorItemsTab); err != nil {
					log.Printf("[Client] Could not save operator items tab setting: %v", err)
				}
			}
			return
		}

		if c.screenState == ScreenWorldSelect {
			if btn == 1 {
				for i, r := range c.wsRects {
					if mx >= r[0] && mx <= r[0]+r[2] && my >= r[1] && my <= r[1]+r[3] {
						c.selectedWorldIdx = i
						return
					}
				}
				if mx >= c.wsPlayBtn[0] && mx <= c.wsPlayBtn[0]+c.wsPlayBtn[2] && my >= c.wsPlayBtn[1] && my <= c.wsPlayBtn[1]+c.wsPlayBtn[3] {
					if c.selectedWorldIdx >= 0 && c.selectedWorldIdx < len(c.availableWorlds) {
						target := c.availableWorlds[c.selectedWorldIdx]
						c.beginSingleplayerWorldStart(target.DirName, false, 0, target.LevelName, target.GameMode)
					}
					return
				}
				if mx >= c.wsNewBtn[0] && mx <= c.wsNewBtn[0]+c.wsNewBtn[2] && my >= c.wsNewBtn[1] && my <= c.wsNewBtn[1]+c.wsNewBtn[3] {
					c.newWorldName = "新世界"
					c.newWorldMode = 0
					c.newWorldAllowCommands = false
					c.newWorldSeedText = ""
					c.newWorldActiveBox = 0
					c.screenState = ScreenNewWorld
					return
				}
				if mx >= c.wsBackBtn[0] && mx <= c.wsBackBtn[0]+c.wsBackBtn[2] && my >= c.wsBackBtn[1] && my <= c.wsBackBtn[1]+c.wsBackBtn[3] {
					c.screenState = ScreenTitle
					return
				}
			}
			return
		}

		if c.screenState == ScreenNewWorld {
			if btn == 1 {
				if mx >= c.nwNameBox[0] && mx <= c.nwNameBox[0]+c.nwNameBox[2] && my >= c.nwNameBox[1] && my <= c.nwNameBox[1]+c.nwNameBox[3] {
					c.newWorldActiveBox = 0
					return
				}
				if mx >= c.nwSeedBox[0] && mx <= c.nwSeedBox[0]+c.nwSeedBox[2] && my >= c.nwSeedBox[1] && my <= c.nwSeedBox[1]+c.nwSeedBox[3] {
					c.newWorldActiveBox = 1
					return
				}
				if mx >= c.nwModeBtn[0] && mx <= c.nwModeBtn[0]+c.nwModeBtn[2] && my >= c.nwModeBtn[1] && my <= c.nwModeBtn[1]+c.nwModeBtn[3] {
					c.newWorldMode = 1 - c.newWorldMode
					return
				}
				if mx >= c.nwCommandsBtn[0] && mx <= c.nwCommandsBtn[0]+c.nwCommandsBtn[2] && my >= c.nwCommandsBtn[1] && my <= c.nwCommandsBtn[1]+c.nwCommandsBtn[3] {
					c.newWorldAllowCommands = !c.newWorldAllowCommands
					return
				}
				if mx >= c.nwCreateBtn[0] && mx <= c.nwCreateBtn[0]+c.nwCreateBtn[2] && my >= c.nwCreateBtn[1] && my <= c.nwCreateBtn[1]+c.nwCreateBtn[3] {
					dirName := fmt.Sprintf("world_%d", time.Now().Unix())
					var seed int64
					if c.newWorldSeedText != "" {
						if sVal, err := strconv.ParseInt(c.newWorldSeedText, 10, 64); err == nil {
							seed = sVal
						}
					}
					c.beginSingleplayerWorldStartWithCommands(dirName, true, seed, c.newWorldName, c.newWorldMode, c.newWorldAllowCommands)
					return
				}
				if mx >= c.nwCancelBtn[0] && mx <= c.nwCancelBtn[0]+c.nwCancelBtn[2] && my >= c.nwCancelBtn[1] && my <= c.nwCancelBtn[1]+c.nwCancelBtn[3] {
					c.screenState = ScreenWorldSelect
					return
				}
			}
			return
		}

		if c.isChatOpen {
			return
		}

		if c.player != nil && c.player.Health <= 0 {
			if btn == 1 {
				r := c.respawnBtnRect
				if mx >= r[0] && mx <= r[0]+r[2] && my >= r[1] && my <= r[1]+r[3] {
					c.RespawnLocalPlayer()
					wnd.SetMouseCaptured(true)
					return
				}
				d := c.deathTitleBtnRect
				if mx >= d[0] && mx <= d[0]+d[2] && my >= d[1] && my <= d[1]+d[3] {
					c.beginSaveAndQuitToTitle(wnd)
					return
				}
			}
			return
		}

		if c.showPauseMenu {
			if btn == 1 {
				b := c.backBtnRect
				if b[2] > 0 && mx >= b[0] && mx <= b[0]+b[2] && my >= b[1] && my <= b[1]+b[3] {
					c.showPauseMenu = false
					if c.engine != nil {
						c.engine.SetPaused(false)
					}
					wnd.SetMouseCaptured(true)
					return
				}
				a := c.advancementsBtnRect
				if !c.simulationTickFailed.Load() && a[2] > 0 && mx >= a[0] && mx <= a[0]+a[2] && my >= a[1] && my <= a[1]+a[3] {
					c.showPauseMenu = false
					c.showAdvancementsGUI = true
					c.advancementsFromPause = true
					wnd.SetMouseCaptured(false)
					return
				}
				o := c.pauseOptionsBtnRect
				if !c.simulationTickFailed.Load() && o[2] > 0 && mx >= o[0] && mx <= o[0]+o[2] && my >= o[1] && my <= o[1]+o[3] {
					c.showPauseMenu = false
					c.optionsFromPause = true
					c.screenState = ScreenOptions
					return
				}
				q := c.quitBtnRect
				if mx >= q[0] && mx <= q[0]+q[2] && my >= q[1] && my <= q[1]+q[3] {
					if c.simulationTickFailed.Load() {
						c.beginDiscardFailedWorldToTitle(wnd)
					} else {
						c.beginSaveAndQuitToTitle(wnd)
					}
					return
				}
			}
			return
		}

		if c.showInventoryGUI && c.player != nil && c.player.Inventory != nil {
			if c.isCreative && !c.isCraftingTableOpen && !c.isLoomOpen && !c.isGrindstoneOpen {
				c.creativeKeyboardFocus = render.GUISlotHit{Type: render.SlotNone, Index: -1}
				hit := render.HitTestCreativeInventory(c.framebuf.Width, c.framebuf.Height, c.creativeTab, c.creativeSearch, c.creativeScrollRow, mx, my, c.creativeHotbars)
				switch hit.Type {
				case render.SlotCreativeSearch:
					c.creativeSearchActive = true
					c.creativeSearchCursor = render.CreativeSearchCursorAt(c.framebuf.Width, c.framebuf.Height, c.creativeSearch, mx, c.creativeSearchCursor)
					c.creativeSearchAnchor = c.creativeSearchCursor
					c.creativeSearchDragging = btn == 1
				case render.SlotCreativeTab:
					previousTab := c.creativeTab
					c.creativeTab = inventory.CreativeCategory(hit.Index)
					if previousTab != c.creativeTab {
						c.creativeSearch = ""
					}
					c.creativeSearchActive = c.creativeTab == inventory.CreativeAll
					if c.creativeSearchActive {
						c.creativeSearchCursor = len([]rune(c.creativeSearch))
						c.creativeSearchAnchor = c.creativeSearchCursor
					}
					c.creativeScrollRow = 0
				case render.SlotCreativeScroll:
					c.creativeSearchActive = false
					maxScroll := creativeCatalogMaxScroll(c.creativeTab, c.creativeSearch)
					if maxScroll > 0 {
						thumbY := render.CreativeScrollThumbY(c.framebuf.Width, c.framebuf.Height, c.creativeScrollRow, maxScroll)
						scale := render.CalculateGUIScaleFromDimensions(c.framebuf.Width, c.framebuf.Height)
						thumbHeight := 15 * scale
						if my >= thumbY && my < thumbY+thumbHeight {
							c.creativeScrollOffset = my - thumbY
						} else {
							c.creativeScrollOffset = thumbHeight / 2
						}
						c.creativeScrollRow = render.CreativeScrollRowAtPointer(c.framebuf.Width, c.framebuf.Height, my, maxScroll, c.creativeScrollOffset)
						c.creativeScrollDrag = true
					}
				case render.SlotCreativeItem:
					c.creativeSearchActive = false
					items := inventory.SearchCreativeCatalogView(c.creativeTab, c.creativeSearch)
					if c.creativeTab == inventory.CreativeHotbar {
						if hit.Index < 0 || hit.Index >= 81 || (btn != 1 && btn != 2) {
							break
						}
						if c.cursorItem.IsEmpty() {
							if applyCreativeHotbarPresetClick(&c.creativeHotbars, &c.cursorItem, hit.Index, btn) {
								if err := saveCreativeHotbarPresets(c.creativeHotbars); err != nil {
									log.Printf("[Creative] Failed to save hotbar presets: %v", err)
								}
								c.creativeDrag = creativeInventoryDrag{Active: true, Button: btn, StartIndex: -1, SourcePresetIndex: hit.Index, SourceIsPreset: true}
							}
						} else {
							c.creativeDrag = creativeInventoryDrag{Active: true, Button: btn, StartIndex: -1, TargetPresetSlots: []int{hit.Index}}
						}
						break
					}
					if hit.Index >= 0 && hit.Index < len(items) {
						item := items[hit.Index]
						if c.pickCreativeCatalogItem(item, btn, wnd.IsKeyDown(0x10)) {
							c.creativeDrag = creativeInventoryDrag{Active: true, Button: btn, StartIndex: -1}
						}
					}
				case render.SlotInventory:
					if hit.Index >= 0 && hit.Index < len(c.player.Inventory.Slots) {
						if (btn == 1 || btn == 2) && !c.cursorItem.IsEmpty() && !wnd.IsKeyDown(0x10) {
							c.creativeDrag = creativeInventoryDrag{Active: true, Button: btn, StartIndex: hit.Index, TargetSlots: []int{hit.Index}}
							return
						}
						slot := &c.player.Inventory.Slots[hit.Index]
						if btn == 1 && wnd.IsKeyDown(0x10) && !slot.IsEmpty() {
							dstStart, dstEnd := 0, 9
							if hit.Index < 9 {
								dstStart, dstEnd = 9, 36
							}
							for dst := dstStart; dst < dstEnd; dst++ {
								if c.player.Inventory.Slots[dst].IsEmpty() {
									c.player.Inventory.Slots[dst] = *slot
									*slot = inventory.ItemStack{}
									break
								}
							}
						} else if btn == 1 {
							c.clickPlayerInventorySlot(hit.Index, 1, false)
						} else if btn == 2 {
							c.clickPlayerInventorySlot(hit.Index, 2, false)
						} else if btn == 3 && !slot.IsEmpty() {
							c.cursorItem = inventory.CreativeItemStack(slot.ItemID, 3)
						}
					}
				case render.SlotCreativeTrash:
					if btn == 1 {
						c.cursorItem = inventory.ItemStack{}
						if wnd.IsKeyDown(0x10) {
							for i := range c.player.Inventory.Slots {
								c.player.Inventory.Slots[i] = inventory.ItemStack{}
							}
							for i := range c.player.Inventory.Armor {
								c.player.Inventory.Armor[i] = inventory.ItemStack{}
							}
							c.player.Inventory.Offhand = inventory.ItemStack{}
							c.syncPlayerArmorProtection()
						}
					}
				case render.SlotCreativeArmor:
					if hit.Index >= 0 && hit.Index < len(c.player.Inventory.Armor) {
						slot := &c.player.Inventory.Armor[hit.Index]
						if btn == 1 && wnd.IsKeyDown(0x10) && !slot.IsEmpty() {
							for dst := range c.player.Inventory.Slots {
								if c.player.Inventory.Slots[dst].IsEmpty() {
									c.player.Inventory.Slots[dst] = *slot
									*slot = inventory.ItemStack{}
									break
								}
							}
						} else {
							inventory.HandleArmorSlotClick(&c.cursorItem, slot, hit.Index, btn)
						}
						c.syncPlayerArmorProtection()
					}
				case render.SlotOffhand:
					applyCreativeOffhandClick(c.player.Inventory, &c.cursorItem, btn, wnd.IsKeyDown(0x10))
				case render.SlotNone:
					if btn == 1 || btn == 2 {
						c.cursorItem = inventory.ItemStack{}
					}
				}
				return
			}
			if c.isCartographyOpen {
				hit := render.HitTestCartographyGUI(c.framebuf.Width, c.framebuf.Height, mx, my)
				switch hit.Type {
				case render.SlotCartographyInput:
					c.clickCartographyInput(hit.Index, btn)
				case render.SlotCartographyOutput:
					c.takeCartographyOutput()
				case render.SlotInventory:
					if hit.Index >= 0 && hit.Index < len(c.player.Inventory.Slots) {
						slot := &c.player.Inventory.Slots[hit.Index]
						if btn == 1 {
							handleSlotLeftClick(&c.cursorItem, slot)
						} else if btn == 2 {
							handleSlotRightClick(&c.cursorItem, slot)
						}
					}
				}
				return
			}
			if c.isGrindstoneOpen {
				hit := render.HitTestGrindstoneGUI(c.framebuf.Width, c.framebuf.Height, mx, my)
				switch hit.Type {
				case render.SlotGrindstoneInput:
					c.clickGrindstoneInput(hit.Index, btn)
				case render.SlotGrindstoneOutput:
					c.takeGrindstoneOutput()
				case render.SlotInventory:
					if hit.Index >= 0 && hit.Index < len(c.player.Inventory.Slots) {
						slot := &c.player.Inventory.Slots[hit.Index]
						if btn == 1 {
							handleSlotLeftClick(&c.cursorItem, slot)
						} else if btn == 2 {
							handleSlotRightClick(&c.cursorItem, slot)
						}
					}
				}
				return
			}
			if c.isLoomOpen {
				hit := render.HitTestLoomGUI(c.framebuf.Width, c.framebuf.Height, mx, my)
				switch hit.Type {
				case render.SlotLoomInput:
					c.clickLoomInput(hit.Index, btn)
				case render.SlotLoomOutput:
					c.takeLoomOutput()
				case render.SlotLoomPatternPrev:
					if btn == 1 {
						c.moveLoomPattern(-1)
					}
				case render.SlotLoomPatternNext:
					if btn == 1 {
						c.moveLoomPattern(1)
					}
				case render.SlotInventory:
					if hit.Index >= 0 && hit.Index < len(c.player.Inventory.Slots) {
						slot := &c.player.Inventory.Slots[hit.Index]
						if btn == 1 {
							handleSlotLeftClick(&c.cursorItem, slot)
						} else if btn == 2 {
							handleSlotRightClick(&c.cursorItem, slot)
						}
					}
				}
				return
			}
			hit := render.HitTestCraftingGUI(c.framebuf.Width, c.framebuf.Height, mx, my, c.isCraftingTableOpen)
			if hit.Type == render.SlotNone {
				return
			}
			if btn == 1 { // Left click
				if hit.Type == render.SlotCraftResult {
					if !c.craftResult.IsEmpty() {
						canCraft := false
						if c.cursorItem.IsEmpty() {
							canCraft = true
						} else if c.cursorItem.ItemID == c.craftResult.ItemID && c.cursorItem.Count+c.craftResult.Count <= 64 {
							canCraft = true
						}
						if canCraft {
							gridSize := 4
							gridWidth := 2
							if c.isCraftingTableOpen {
								gridSize = 9
								gridWidth = 3
							}
							grid := make([]inventory.ItemStack, gridSize)
							for i := range grid {
								grid[i] = c.craftGrid[i]
							}
							_, remainders, matched := c.craftingMgr.MatchCraftingStacksWithRemainders(grid, gridWidth)
							craftedItemID := c.craftResult.ItemID
							if c.cursorItem.IsEmpty() {
								c.cursorItem = c.craftResult
							} else {
								c.cursorItem.Count += c.craftResult.Count
							}
							c.recordObtainedItem(craftedItemID)
							sound.PlayHardwareFeedback("minecraft:item.craft")
							for i := 0; i < gridSize; i++ {
								if c.craftGrid[i].Count > 0 {
									remainderID := int32(0)
									if matched && i < len(remainders) {
										remainderID = remainders[i]
									}
									if remainderID := consumeCraftingInput(&c.craftGrid[i], remainderID); remainderID != 0 {
										leftover := c.player.Inventory.AddItem(remainderID, 1)
										if leftover > 0 && c.engine != nil {
											c.engine.SpawnItemDrop(remainderID, leftover, c.player.Position.Add(sim.Vec3{X: 0, Y: 1.0, Z: 0}), sim.Vec3{})
										}
									}
								}
							}
							c.updateCraftResult()
						}
					}
					return
				}
				if hit.Type == render.SlotCraftGrid {
					if hit.Index >= 0 && hit.Index < len(c.craftGrid) {
						handleSlotLeftClick(&c.cursorItem, &c.craftGrid[hit.Index])
						c.updateCraftResult()
					}
					return
				}
				if hit.Type == render.SlotInventory {
					if hit.Index >= 0 && hit.Index < len(c.player.Inventory.Slots) {
						shift := wnd.IsKeyDown(0x10)
						c.engine.ApplyPlayerInventoryClick(c.player.ID, &c.cursorItem, uint8(hit.Index), 1, shift)
						c.sendPlayerInventoryClick(hit.Index, 1, shift)
						c.syncPlayerArmorProtection()
					}
					return
				}
				if hit.Type == render.SlotCreativeArmor && hit.Index >= 0 && hit.Index < len(c.player.Inventory.Armor) {
					shift := wnd.IsKeyDown(0x10)
					c.engine.ApplyPlayerInventoryClick(c.player.ID, &c.cursorItem, uint8(36+hit.Index), 1, shift)
					c.sendPlayerInventoryClick(36+hit.Index, 1, shift)
					c.syncPlayerArmorProtection()
					return
				}
				if hit.Type == render.SlotOffhand {
					shift := wnd.IsKeyDown(0x10)
					c.engine.ApplyPlayerInventoryClick(c.player.ID, &c.cursorItem, 40, 1, shift)
					c.sendPlayerInventoryClick(40, 1, shift)
					return
				}
			} else if btn == 2 { // Right click
				if hit.Type == render.SlotCraftGrid {
					if hit.Index >= 0 && hit.Index < len(c.craftGrid) {
						handleSlotRightClick(&c.cursorItem, &c.craftGrid[hit.Index])
						c.updateCraftResult()
					}
					return
				}
				if hit.Type == render.SlotInventory {
					if hit.Index >= 0 && hit.Index < len(c.player.Inventory.Slots) {
						c.engine.ApplyPlayerInventoryClick(c.player.ID, &c.cursorItem, uint8(hit.Index), 2, false)
						c.sendPlayerInventoryClick(hit.Index, 2, false)
					}
					return
				}
				if hit.Type == render.SlotCreativeArmor && hit.Index >= 0 && hit.Index < len(c.player.Inventory.Armor) {
					c.engine.ApplyPlayerInventoryClick(c.player.ID, &c.cursorItem, uint8(36+hit.Index), 2, false)
					c.sendPlayerInventoryClick(36+hit.Index, 2, false)
					c.syncPlayerArmorProtection()
					return
				}
				if hit.Type == render.SlotOffhand {
					c.engine.ApplyPlayerInventoryClick(c.player.ID, &c.cursorItem, 40, 2, false)
					c.sendPlayerInventoryClick(40, 2, false)
					return
				}
			}
			return
		}

		if c.isBrewingStandOpen && c.engine != nil && c.player != nil && c.player.Inventory != nil {
			pos := c.currentBrewingStandPos
			hit := render.HitTestBrewingStandGUI(c.framebuf.Width, c.framebuf.Height, mx, my)
			if hit.Type == render.SlotNone {
				return
			}
			if hit.Type == render.SlotBrewingBottle {
				c.clickBrewingBottleSlot(pos, hit.Index, btn)
				return
			}
			update := func(stand inventory.BrewingStandBlockEntity) inventory.BrewingStandBlockEntity {
				switch hit.Type {
				case render.SlotBrewingIngredient:
					if c.cursorItem.IsEmpty() {
						handleSlotLeftClick(&c.cursorItem, &stand.Ingredient)
					} else if stand.InsertIngredientOne(c.cursorItem) {
						c.cursorItem.Count--
						if c.cursorItem.Count <= 0 {
							c.cursorItem = inventory.ItemStack{}
						}
					}
				case render.SlotBrewingFuel:
					if !c.cursorItem.IsEmpty() && stand.InsertFuelOne(c.cursorItem) {
						c.cursorItem.Count--
						if c.cursorItem.Count <= 0 {
							c.cursorItem = inventory.ItemStack{}
						}
					}
				case render.SlotInventory:
					if hit.Index >= 0 && hit.Index < len(c.player.Inventory.Slots) {
						if btn == 2 {
							handleSlotRightClick(&c.cursorItem, &c.player.Inventory.Slots[hit.Index])
						} else {
							handleSlotLeftClick(&c.cursorItem, &c.player.Inventory.Slots[hit.Index])
						}
					}
				}
				return stand
			}
			c.engine.UpdateBrewingStand(pos, update)
			return
		}

		if c.isFurnaceOpen && c.engine != nil && c.player != nil && c.player.Inventory != nil {
			furnacePos := c.currentFurnacePos
			hit := render.HitTestFurnaceGUI(c.framebuf.Width, c.framebuf.Height, mx, my)
			if hit.Type == render.SlotNone {
				return
			}
			if btn == 1 { // Left click
				if hit.Type == render.SlotFurnaceOutput {
					c.collectFurnaceOutput(furnacePos)
					return
				}
				if hit.Type == render.SlotFurnaceInput {
					c.engine.UpdateFurnace(furnacePos, func(furnace inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
						handleSlotLeftClick(&c.cursorItem, &furnace.InputSlot)
						return furnace
					})
					return
				}
				if hit.Type == render.SlotFurnaceFuel {
					c.engine.UpdateFurnace(furnacePos, func(furnace inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
						handleSlotLeftClick(&c.cursorItem, &furnace.FuelSlot)
						return furnace
					})
					return
				}
				if hit.Type == render.SlotInventory {
					if hit.Index >= 0 && hit.Index < len(c.player.Inventory.Slots) {
						handleSlotLeftClick(&c.cursorItem, &c.player.Inventory.Slots[hit.Index])
					}
					return
				}
			} else if btn == 2 { // Right click
				if hit.Type == render.SlotFurnaceInput {
					c.engine.UpdateFurnace(furnacePos, func(furnace inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
						handleSlotRightClick(&c.cursorItem, &furnace.InputSlot)
						return furnace
					})
					return
				}
				if hit.Type == render.SlotFurnaceFuel {
					c.engine.UpdateFurnace(furnacePos, func(furnace inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
						handleSlotRightClick(&c.cursorItem, &furnace.FuelSlot)
						return furnace
					})
					return
				}
				if hit.Type == render.SlotInventory {
					if hit.Index >= 0 && hit.Index < len(c.player.Inventory.Slots) {
						handleSlotRightClick(&c.cursorItem, &c.player.Inventory.Slots[hit.Index])
					}
					return
				}
			}
			return
		}

		if c.isCrafterOpen && c.engine != nil && c.player != nil && c.player.Inventory != nil {
			crafterPos := c.currentCrafterPos
			hit := render.HitTestCrafterGUI(c.framebuf.Width, c.framebuf.Height, mx, my)
			if hit.Type == render.SlotNone {
				return
			}
			if wnd.IsKeyDown(0x10) {
				if c.crafterIsDispenser {
					c.quickMoveDispenserSlot(crafterPos, hit.Type, hit.Index)
				} else {
					c.quickMoveCrafterSlot(crafterPos, hit.Type, hit.Index)
				}
				return
			}
			if hit.Type == render.SlotCrafterItem {
				if c.crafterIsDispenser {
					c.clickDispenserSlot(crafterPos, hit.Index, btn)
				} else {
					c.clickCrafterSlot(crafterPos, hit.Index, btn)
				}
				return
			}
			if hit.Type == render.SlotInventory && hit.Index >= 0 && hit.Index < len(c.player.Inventory.Slots) {
				if btn == 2 {
					handleSlotRightClick(&c.cursorItem, &c.player.Inventory.Slots[hit.Index])
				} else {
					handleSlotLeftClick(&c.cursorItem, &c.player.Inventory.Slots[hit.Index])
				}
				return
			}
			return
		}

		if c.isHopperOpen && c.engine != nil && c.player != nil && c.player.Inventory != nil {
			hopperPos := c.currentHopperPos
			hit := render.HitTestHopperGUI(c.framebuf.Width, c.framebuf.Height, mx, my)
			if hit.Type == render.SlotNone {
				return
			}
			if wnd.IsKeyDown(0x10) { // Shift-click quick-move, as in vanilla containers.
				if hit.Type == render.SlotHopperItem && hit.Index >= 0 && hit.Index < 5 {
					c.engine.UpdateHopper(hopperPos, func(hopper inventory.HopperBlockEntity) inventory.HopperBlockEntity {
						hopper.QuickMoveToPlayer(hit.Index, c.player.Inventory)
						return hopper
					})
					return
				}
				if hit.Type == render.SlotInventory && hit.Index >= 0 && hit.Index < len(c.player.Inventory.Slots) {
					c.engine.UpdateHopper(hopperPos, func(hopper inventory.HopperBlockEntity) inventory.HopperBlockEntity {
						hopper.QuickMoveToHopper(&c.player.Inventory.Slots[hit.Index])
						return hopper
					})
					return
				}
				return
			}
			updateSlot := func(slot *inventory.ItemStack, right bool) {
				if right {
					handleSlotRightClick(&c.cursorItem, slot)
				} else {
					handleSlotLeftClick(&c.cursorItem, slot)
				}
			}
			if hit.Type == render.SlotHopperItem && hit.Index >= 0 && hit.Index < 5 {
				c.clickHopperSlot(hopperPos, hit.Index, btn)
				return
			}
			if hit.Type == render.SlotInventory && hit.Index >= 0 && hit.Index < len(c.player.Inventory.Slots) {
				updateSlot(&c.player.Inventory.Slots[hit.Index], btn == 2)
				return
			}
			return
		}

		if c.isChestOpen && c.engine != nil && c.player != nil && c.player.Inventory != nil {
			chestPos := c.currentChestPos
			var hit render.GUISlotHit
			if c.hasCurrentChestPartner {
				hit = render.HitTestDoubleChestGUI(c.framebuf.Width, c.framebuf.Height, mx, my)
			} else {
				hit = render.HitTestChestGUI(c.framebuf.Width, c.framebuf.Height, mx, my)
			}
			if hit.Type == render.SlotNone {
				return
			}
			if c.isEnderChestOpen {
				if wnd.IsKeyDown(0x10) {
					if hit.Type == render.SlotChestItem && hit.Index >= 0 && hit.Index < len(c.enderChestInventory.Slots) {
						c.enderChestInventory.QuickMoveToPlayer(hit.Index, c.player.Inventory)
					} else if hit.Type == render.SlotInventory && hit.Index >= 0 && hit.Index < len(c.player.Inventory.Slots) {
						c.enderChestInventory.QuickMoveToChest(&c.player.Inventory.Slots[hit.Index])
					}
					return
				}
				if hit.Type == render.SlotChestItem {
					c.clickEnderChestSlot(hit.Index, btn)
				} else if hit.Type == render.SlotInventory && hit.Index >= 0 && hit.Index < len(c.player.Inventory.Slots) {
					if btn == 2 {
						handleSlotRightClick(&c.cursorItem, &c.player.Inventory.Slots[hit.Index])
					} else {
						handleSlotLeftClick(&c.cursorItem, &c.player.Inventory.Slots[hit.Index])
					}
				}
				return
			}
			if wnd.IsKeyDown(0x10) { // Shift-click quick-move, as in vanilla containers.
				if hit.Type == render.SlotChestItem {
					var slot int
					var valid bool
					chestPos, slot, valid = chestSlotLocation(c.currentChestPos, c.currentChestPartner, c.hasCurrentChestPartner, hit.Index)
					if !valid {
						return
					}
					c.engine.UpdateChest(chestPos, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
						chest.QuickMoveToPlayer(slot, c.player.Inventory)
						return chest
					})
					return
				}
				if hit.Type == render.SlotInventory && hit.Index >= 0 && hit.Index < len(c.player.Inventory.Slots) {
					for _, targetPos := range chestContainerPositions(chestPos, c.currentChestPartner, c.hasCurrentChestPartner) {
						if c.player.Inventory.Slots[hit.Index].IsEmpty() {
							break
						}
						c.engine.UpdateChest(targetPos, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
							chest.QuickMoveToChest(&c.player.Inventory.Slots[hit.Index])
							return chest
						})
					}
					return
				}
				return
			}
			if hit.Type == render.SlotChestItem {
				var slot int
				var valid bool
				chestPos, slot, valid = chestSlotLocation(c.currentChestPos, c.currentChestPartner, c.hasCurrentChestPartner, hit.Index)
				if !valid {
					return
				}
				c.clickChestSlot(chestPos, slot, btn)
				return
			}
			if hit.Type == render.SlotInventory && hit.Index >= 0 && hit.Index < len(c.player.Inventory.Slots) {
				if btn == 2 {
					handleSlotRightClick(&c.cursorItem, &c.player.Inventory.Slots[hit.Index])
				} else {
					handleSlotLeftClick(&c.cursorItem, &c.player.Inventory.Slots[hit.Index])
				}
				return
			}
			return
		}

		if !wnd.MouseCaptured {
			wnd.SetMouseCaptured(true)
		}
		if btn == 1 {
			if c.AttackMob() {
				return
			}
			if !c.isSwinging {
				c.isSwinging = true
				c.swingProgress = 0.0
			}
		} else if btn == 2 {
			if c.useGoldenDandelionOnMob() {
				return
			}
			if c.hasTarget && c.engine != nil {
				targetID := c.engine.GetBlockIfLoaded(c.targetedPos.X, c.targetedPos.Y, c.targetedPos.Z)
				if inventory.IsLecternBlock(targetID) {
					_ = c.interactWithLectern(c.targetedPos)
					return
				}
				if inventory.IsChiseledBookshelfBlock(targetID) {
					c.useChiseledBookshelf()
					return
				}
				if targetID == 58 { // Crafting Table
					c.showInventoryGUI = true
					c.isCraftingTableOpen = true
					c.isFurnaceOpen = false
					c.isBrewingStandOpen = false
					c.isHopperOpen = false
					c.isCrafterOpen = false
					c.closeChest()
					wnd.SetMouseCaptured(false)
					return
				}
				if inventory.IsFurnaceBlock(targetID) {
					c.showInventoryGUI = false
					c.isCraftingTableOpen = false
					c.isFurnaceOpen = true
					c.isCrafterOpen = false
					c.isHopperOpen = false
					c.closeChest()
					c.currentFurnacePos = c.targetedPos
					wnd.SetMouseCaptured(false)
					return
				}
				if inventory.IsHopperState(targetID) {
					c.showInventoryGUI = false
					c.isCraftingTableOpen = false
					c.isFurnaceOpen = false
					c.isBrewingStandOpen = false
					c.isHopperOpen = true
					c.isCrafterOpen = false
					c.closeChest()
					c.currentHopperPos = c.targetedPos
					wnd.SetMouseCaptured(false)
					return
				}
				if _, _, isCrafter := inventory.CrafterStateProperties(targetID); isCrafter || inventory.IsDispenserBlock(targetID) {
					c.showInventoryGUI = false
					c.isCraftingTableOpen = false
					c.isLoomOpen = false
					c.isGrindstoneOpen = false
					c.isCartographyOpen = false
					c.isFurnaceOpen = false
					c.isBrewingStandOpen = false
					c.isHopperOpen = false
					c.isCrafterOpen = true
					c.closeChest()
					c.currentCrafterPos = c.targetedPos
					c.crafterIsDispenser = inventory.IsDispenserBlock(targetID)
					wnd.SetMouseCaptured(false)
					return
				}
				if inventory.IsContainerBlock(targetID) {
					c.openChest(c.targetedPos)
					wnd.SetMouseCaptured(false)
					return
				}
			}
			if c.placeCooldown <= 0 {
				c.UpdateRaycastTarget()
				if c.PlaceBlockInFront() {
					c.placeCooldown = 0.25
				}
			}
		}
	}
	wnd.OnMouseRelease = func(btn int) {
		defer enterUIPhase("mouse release callback")()
		if c.worldInputBlocked() {
			c.creativeDrag.reset()
			c.creativeScrollDrag = false
			c.creativeSearchDragging = false
			return
		}
		if btn == 1 {
			c.creativeScrollDrag = false
			c.creativeSearchDragging = false
		}
		if !c.creativeDrag.Active || btn != c.creativeDrag.Button {
			return
		}
		drag := c.creativeDrag
		c.creativeDrag.reset()
		if c.player == nil || c.player.Inventory == nil || c.framebuf == nil || !c.showInventoryGUI || !c.isCreative || c.isCraftingTableOpen {
			return
		}
		if drag.StartIndex < 0 && len(drag.TargetSlots) == 0 && len(drag.TargetPresetSlots) == 0 {
			return
		}
		mx, my := wnd.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
		hit := render.HitTestCreativeInventory(c.framebuf.Width, c.framebuf.Height, c.creativeTab, c.creativeSearch, c.creativeScrollRow, mx, my, c.creativeHotbars)
		if hit.Type == render.SlotInventory {
			drag.addTarget(hit.Index)
		} else if c.creativeTab == inventory.CreativeHotbar && hit.Type == render.SlotCreativeItem {
			drag.addPresetTarget(hit.Index)
		}
		if len(drag.TargetPresetSlots) >= 2 {
			if distributeCreativePresetCursor(&c.creativeHotbars, &c.cursorItem, drag.TargetPresetSlots, btn) > 0 {
				if err := saveCreativeHotbarPresets(c.creativeHotbars); err != nil {
					log.Printf("[Creative] Failed to save hotbar presets: %v", err)
				}
			}
			return
		}
		if len(drag.TargetPresetSlots) == 1 {
			if applyCreativeHotbarPresetClick(&c.creativeHotbars, &c.cursorItem, drag.TargetPresetSlots[0], btn) {
				if err := saveCreativeHotbarPresets(c.creativeHotbars); err != nil {
					log.Printf("[Creative] Failed to save hotbar presets: %v", err)
				}
			}
			return
		}
		if len(drag.TargetSlots) >= 2 && distributeCreativeCursor(c.player.Inventory, &c.cursorItem, drag.TargetSlots, btn) > 0 {
			return
		}
		index := drag.StartIndex
		if len(drag.TargetSlots) == 1 {
			index = drag.TargetSlots[0]
		}
		if index < 0 || index >= len(c.player.Inventory.Slots) {
			return
		}
		if btn == 1 {
			c.clickPlayerInventorySlot(index, 1, false)
		} else if btn == 2 {
			c.clickPlayerInventorySlot(index, 2, false)
		}
	}

	// High-FPS precision delta-time game loop
	mouseSensitivity := 0.15
	lastTime := time.Now()
	lastAutosave := lastTime
	phase.Store("main UI loop")
	renderFrame := func() bool {
		phase.Store("software frame rendering")
		ok := c.renderFrameSafely()
		phase.Store("main UI loop")
		return ok
	}
	presentFrame := func() {
		phase.Store("native framebuffer presentation")
		wnd.Present(c.framebuf)
		phase.Store("main UI loop")
	}

	for {
		loopHeartbeat.Store(time.Now().UnixNano())
		select {
		case err := <-presentErrors:
			failure := fmt.Errorf("present framebuffer: %w", err)
			log.Printf("[Client] %v", failure)
			writeCrashLog("FRAME PRESENT FAILED: " + failure.Error())
			return failure
		default:
		}
		phase.Store("native event polling")
		polling := wnd.PollEvents()
		phase.Store("main UI loop")
		if !polling {
			break
		}
		phase.Store("network inventory snapshot application")
		c.applyNetworkInventorySnapshots()
		phase.Store("network item drop application")
		c.applyNetworkItemDropUpdates()
		phase.Store("main UI loop")
		if c.connecting {
			select {
			case err := <-c.connectResult:
				c.connecting = false
				if err != nil {
					c.serverScreenStatus = err.Error()
					c.serverEntryStatus = err.Error()
				} else {
					c.serverScreenStatus = ""
					c.screenState = ScreenPlaying
					wnd.SetMouseCaptured(true)
				}
			default:
			}
		}
		if c.worldStarting.Load() {
			c.framebuf.Clear(0xFF171717)
			text := "正在加载世界，请稍候..."
			textWidth := render.MeasureText5x7(text, 1)
			c.framebuf.DrawText5x7((c.framebuf.Width-textWidth)/2, c.framebuf.Height/2, text, 0xFFFFFFFF, 1)
			presentFrame()
			time.Sleep(16 * time.Millisecond)
			continue
		}
		if c.quitSaving.Load() {
			c.framebuf.Clear(0xFF171717)
			text := "正在保存世界，请稍候..."
			if c.quitSaveFailed.Load() {
				text = "保存过程异常，请关闭窗口重试并检查 crash.log"
			}
			textWidth := render.MeasureText5x7(text, 1)
			c.framebuf.DrawText5x7((c.framebuf.Width-textWidth)/2, c.framebuf.Height/2, text, 0xFFFFFFFF, 1)
			presentFrame()
			time.Sleep(16 * time.Millisecond)
			continue
		}
		if c.worldStartCapturePending.Swap(false) {
			wnd.SetMouseCaptured(true)
		}
		phase.Store("saved-world scan update")
		c.pollSavedWorldScan()
		phase.Store("main UI loop")
		// Detect window resize (Fullscreen toggle or maximize) and clamp internal software rasterizer resolution
		// Internal CPU rasterizer target is optimized to max 960x540 (or 800x600 for 4:3), preserving exact window aspect ratio.
		// Windows GDI's StretchDIBits hardware-upscales seamlessly to full 1080p/2K/4K display with zero CPU overhead.
		phase.Store("framebuffer resize check")
		if wnd.Width > 0 && wnd.Height > 0 {
			targetW := wnd.Width
			targetH := wnd.Height
			const maxRenderW = 960
			const maxRenderH = 540
			if targetW > maxRenderW || targetH > maxRenderH {
				aspect := float64(targetW) / float64(targetH)
				if aspect >= float64(maxRenderW)/float64(maxRenderH) {
					targetW = maxRenderW
					targetH = int(float64(maxRenderW) / aspect)
				} else {
					targetH = maxRenderH
					targetW = int(float64(maxRenderH) * aspect)
				}
			}
			if targetW < 400 {
				targetW = 400
			}
			if targetH < 300 {
				targetH = 300
			}
			c.framebuf.Resize(targetW, targetH)
		}
		phase.Store("main UI loop")

		now := time.Now()
		dt := now.Sub(lastTime).Seconds()
		if dt <= 0 {
			dt = 0.001
		}
		if dt > 0.05 {
			dt = 0.05
		}
		lastTime = now
		if !c.connecting {
			phase.Store("simulation update")
			c.AdvanceSimulation(dt)
			phase.Store("main UI loop")
		}
		if !c.connecting && !c.quitSaving.Load() && !c.worldStarting.Load() && !c.simulationTickFailed.Load() && c.isLocal && c.screenState == ScreenPlaying && c.engine != nil && c.saveMgr != nil &&
			c.player != nil && c.player.Health > 0 && now.Sub(lastAutosave) >= time.Minute &&
			c.autosaveRunning.CompareAndSwap(false, true) {
			lastAutosave = now
			engine, storage := c.engine, c.saveMgr
			phase.Store("autosave level snapshot")
			level, snapshotErr := c.snapshotLevelData()
			phase.Store("main UI loop")
			if level != nil {
				c.autosaveWG.Add(1)
				go func() {
					defer c.autosaveWG.Done()
					defer c.autosaveRunning.Store(false)
					defer func() {
						if recovered := recover(); recovered != nil {
							c.recordAutosavePanic(recovered)
						}
					}()
					saveErrors := persistAutosave(engine.SaveAll, engine.SimulationTickFailed, engine.WithHealthySimulation, func() error {
						return storage.SaveLevel(level)
					})
					c.recordAutosaveResult(saveErrors)
				}()
			} else {
				if snapshotErr != nil {
					c.recordAutosaveResult([]error{fmt.Errorf("snapshot level data: %w", snapshotErr)})
				}
				c.autosaveRunning.Store(false)
			}
		}

		// Update item equip animation progress
		if c.equipProgress < 1.0 {
			c.equipProgress += dt * 5.0
			if c.equipProgress > 1.0 {
				c.equipProgress = 1.0
			}
		}

		if c.screenState == ScreenMultiplayer {
			time.Sleep(16 * time.Millisecond)
			mx, my := wnd.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
			phase.Store("multiplayer screen rendering")
			c.serverListButtons = c.framebuf.DrawMultiplayerScreen(c.multiplayerServers, c.selectedServerIdx, c.serverScreenStatus, mx, my)
			presentFrame()
			continue
		}
		if c.screenState == ScreenServerEntry {
			time.Sleep(16 * time.Millisecond)
			mx, my := wnd.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
			status := c.serverEntryStatus
			if c.connecting {
				status = c.serverScreenStatus
			}
			phase.Store("server entry screen rendering")
			c.serverEntryNameRect, c.serverEntryAddressRect, c.serverEntryPrimary, c.serverEntryCancel = c.framebuf.DrawServerEntryScreen(c.serverEntryTitle, c.serverEntryName, c.serverEntryAddress, status, c.serverEntryActiveField, mx, my)
			presentFrame()
			continue
		}
		if c.screenState == ScreenTitle {
			time.Sleep(16 * time.Millisecond)
			mx, my := wnd.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
			phase.Store("title screen rendering")
			titleButtons := c.framebuf.DrawTitleScreenWithActions(mx, my)
			c.titleSpBtn, c.titleMpBtn, c.titleQuitBtn = titleButtons.Singleplayer, titleButtons.Multiplayer, titleButtons.Quit
			c.titleOptionsBtn = titleButtons.Options
			if c.quitSaveFailed.Load() || c.autosaveFailed.Load() || c.worldStartFailed.Load() || c.networkDisconnected.Load() {
				msg := "操作失败，请查看 crash.log"
				if c.networkDisconnected.Load() {
					msg = "服务器连接已断开"
				} else if c.quitSaveFailed.Load() {
					msg = "存档保存失败，详情见 crash.log"
				} else if c.autosaveFailed.Load() {
					msg = "自动保存失败，详情见 crash.log"
				}
				textWidth := render.MeasureText5x7(msg, 1)
				c.framebuf.DrawText5x7((c.framebuf.Width-textWidth)/2, c.framebuf.Height-60, msg, 0xFFFF7777, 1)
			}
			presentFrame()
			continue
		}
		if c.screenState == ScreenOptions {
			time.Sleep(16 * time.Millisecond)
			mx, my := wnd.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
			phase.Store("options screen rendering")
			c.optionsScaleBtn, c.optionsOperatorItemsBtn, c.optionsDoneBtn = c.framebuf.DrawOptionsScreenWithOperatorItems(c.guiScaleChoice, c.operatorItemsTab, mx, my)
			presentFrame()
			continue
		}

		if c.screenState == ScreenWorldSelect {
			time.Sleep(16 * time.Millisecond)
			mx, my := wnd.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
			phase.Store("world selection screen rendering")
			c.wsPlayBtn, c.wsNewBtn, c.wsBackBtn, c.wsRects = c.framebuf.DrawWorldSelectScreenWithLoading(c.availableWorlds, c.selectedWorldIdx, c.worldScanPending, mx, my)
			if c.worldStartFailed.Load() {
				msg := "世界加载失败，请检查日志"
				textWidth := render.MeasureText5x7(msg, 1)
				c.framebuf.DrawText5x7((c.framebuf.Width-textWidth)/2, c.framebuf.Height-60, msg, 0xFFFF7777, 1)
			}
			presentFrame()
			continue
		}

		if c.screenState == ScreenNewWorld {
			time.Sleep(16 * time.Millisecond)
			mx, my := wnd.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
			phase.Store("new world screen rendering")
			c.nwCreateBtn, c.nwCancelBtn, c.nwModeBtn, c.nwCommandsBtn, c.nwNameBox, c.nwSeedBox = c.framebuf.DrawNewWorldScreenWithCommands(c.newWorldName, c.newWorldMode, c.newWorldAllowCommands, c.newWorldSeedText, c.newWorldActiveBox, mx, my)
			if c.worldStartFailed.Load() {
				msg := "世界创建失败，请检查日志"
				textWidth := render.MeasureText5x7(msg, 1)
				c.framebuf.DrawText5x7((c.framebuf.Width-textWidth)/2, c.framebuf.Height-18, msg, 0xFFFF7777, 1)
			}
			presentFrame()
			continue
		}

		// If Player is Dead, release mouse capture, show Death Screen, and halt world controls
		if c.player != nil && c.player.Health <= 0 {
			wnd.SetMouseCaptured(false)
			time.Sleep(16 * time.Millisecond)
			if !renderFrame() {
				if c.renderPanicCount >= 3 {
					break
				}
				continue
			}
			presentFrame()
			continue
		}

		// If Pause Menu is open, freeze world controls and display interactive Pause Menu
		if c.showPauseMenu {
			time.Sleep(16 * time.Millisecond)
			if !renderFrame() {
				if c.renderPanicCount >= 3 {
					break
				}
				continue
			}
			mx, my := wnd.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
			if c.simulationTickFailed.Load() {
				phase.Store("simulation failure pause menu rendering")
				c.backBtnRect, c.quitBtnRect = c.framebuf.DrawSimulationFailurePauseMenu(mx, my)
			} else {
				phase.Store("pause menu rendering")
				c.backBtnRect, c.advancementsBtnRect, c.pauseOptionsBtnRect, c.quitBtnRect = c.framebuf.DrawPauseMenuWithActions(mx, my)
			}
			if c.quitSaveFailed.Load() {
				msg := "存档失败，世界仍保留；检查磁盘后重试退出"
				textWidth := render.MeasureText5x7(msg, 1)
				c.framebuf.DrawText5x7((c.framebuf.Width-textWidth)/2, c.framebuf.Height-42, msg, 0xFFFF7777, 1)
			}
			presentFrame()
			continue
		}

		if c.showAdvancementsGUI {
			time.Sleep(16 * time.Millisecond)
			if !renderFrame() {
				if c.renderPanicCount >= 3 {
					break
				}
				continue
			}
			mouseX, mouseY := wnd.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
			c.framebuf.DrawAdvancementScreen(c.advancementNodes(), c.advancementTab, c.advancementScroll, mouseX, mouseY)
			presentFrame()
			continue
		}

		if c.lecternBookOpen {
			time.Sleep(16 * time.Millisecond)
			if !renderFrame() {
				if c.renderPanicCount >= 3 {
					break
				}
				continue
			}
			mouseX, mouseY := -1, -1
			if c.wndRef != nil {
				mouseX, mouseY = c.wndRef.GetCursorClientPos(c.framebuf.Width, c.framebuf.Height)
			}
			c.framebuf.DrawLecternBookGUI(c.lecternBookPages, c.lecternBookPage, mouseX, mouseY)
			presentFrame()
			continue
		}

		if c.isSignEditorOpen {
			time.Sleep(16 * time.Millisecond)
			if !renderFrame() {
				if c.renderPanicCount >= 3 {
					break
				}
				continue
			}
			drawSignEditor(c.framebuf, c.signEditorLines, c.signEditorActiveLine, c.signEditorBack)
			presentFrame()
			continue
		}

		// If an inventory or container GUI is open
		if c.showInventoryGUI || c.isFurnaceOpen || c.isBrewingStandOpen || c.isHopperOpen || c.isCrafterOpen || c.isChestOpen {
			time.Sleep(16 * time.Millisecond)
			if !renderFrame() {
				if c.renderPanicCount >= 3 {
					break
				}
				continue
			}
			presentFrame()
			continue
		}

		// If Chat / Command input is open, freeze world controls and display chat overlay
		if c.isChatOpen {
			time.Sleep(16 * time.Millisecond)
			if !renderFrame() {
				if c.renderPanicCount >= 3 {
					break
				}
				continue
			}
			presentFrame()
			continue
		}

		// 1. Spacebar Jump & Swim input (Authentic Minecraft: continuous hold for water swimming, flight ascent & bunny hop)
		spaceDown := wnd.IsKeyDown(0x20)
		c.wasSpaceDown = spaceDown

		// 2. Sprint & Sneak modifiers
		c.isSneaking = wnd.IsKeyDown(0x10)  // Shift
		c.isSprinting = wnd.IsKeyDown(0x11) // Ctrl
		if c.player != nil && c.player.Hunger <= 6 {
			c.isSprinting = false
		}

		// 3. Movement input polling
		var fwdInput, strafeInput float64
		if wnd.IsKeyDown(0x57) { // W
			fwdInput += 1.0
		}
		if wnd.IsKeyDown(0x53) { // S
			fwdInput -= 1.0
		}
		if wnd.IsKeyDown(0x41) { // A
			strafeInput -= 1.0
		}
		if wnd.IsKeyDown(0x44) { // D
			strafeInput += 1.0
		}

		c.PhysicsStep(fwdInput, strafeInput, spaceDown, dt)
		c.recordWindChargeLaunchProgress()
		c.recordPowderSnowBootsAdvancement()
		c.publishPlayerSnapshot()

		// Synchronize crosshair raycast target with current position & orientation
		c.UpdateRaycastTarget()

		// 4. Authentic Minecraft Mining: Hold Left Mouse to mine with cracking & tool times
		isLeftDown := wnd.IsMouseDown(1)
		c.UpdateMining(isLeftDown, dt)

		// 5. Placing Blocks or Consuming Food: Hold Right Mouse Button
		isRightDown := wnd.IsMouseDown(2)
		c.UpdateRightClick(isRightDown, dt)

		// Keyboard arrow view look fallback (smooth dt scaled)
		if wnd.IsKeyDown(0x25) { // Left (turn left)
			c.RotateView(-120.0*dt, 0)
		}
		if wnd.IsKeyDown(0x27) { // Right (turn right)
			c.RotateView(120.0*dt, 0)
		}
		if wnd.IsKeyDown(0x26) { // Up (look up)
			c.RotateView(0, 120.0*dt)
		}
		if wnd.IsKeyDown(0x28) { // Down (look down)
			c.RotateView(0, -120.0*dt)
		}

		// 2. Hardware 1:1 Mouse delta polling (Horizon & Minecraft standard centering)
		// Standard FPS mouse look: +mdx turns yaw right, -mdy pitches camera up
		mdx, mdy := wnd.PollMouseDelta()
		if mdx != 0 || mdy != 0 {
			c.RotateView(mdx*mouseSensitivity, -mdy*mouseSensitivity)
		}

		// 3. Render frame and present directly to native window
		if !renderFrame() {
			if c.renderPanicCount >= 3 {
				break
			}
			continue
		}
		presentFrame()

		// Brief yield to avoid pegging 100% CPU while delivering maximum smoothness
		time.Sleep(1 * time.Millisecond)
	}

	log.Println("[Client] Game window closed.")
	return renderFailureError(c.renderPanicCount)
}

// creativeCatalogMaxScroll mirrors the items displayed by the creative picker.
// Saved hotbars contain nine presets with nine slots each, but are not part of
// the normal inventory creative catalog.
func creativeCatalogMaxScroll(category inventory.CreativeCategory, query string) int {
	if category == inventory.CreativeHotbar {
		var presets inventory.CreativeHotbarPresets
		return render.CreativeCatalogMaxScroll(len(presets) * len(presets[0]))
	}
	return render.CreativeCatalogMaxScroll(len(inventory.SearchCreativeCatalogView(category, query)))
}

func runInteractiveLoop(c *Client) {
	defer c.SaveAndQuitToTitle()

	fmt.Println("\nCommands:")
	fmt.Println("  w / s / a / d   : Move player")
	fmt.Println("  goto <x> <y> <z>: Teleport/move to coordinates")
	fmt.Println("  look <yaw> <pitch> : Rotate camera view")
	fmt.Println("  mine            : Mine targeted block in crosshair")
	fmt.Println("  place           : Place active hotbar block")
	fmt.Println("  block <x> <y> <z> : Query block ID at coordinates")
	fmt.Println("  place_at <x> <y> <z> <id> : Place specific block ID at coordinates")
	fmt.Println("  mine_at <x> <y> <z>       : Mine block at coordinates")
	fmt.Println("  slot <1-9>      : Switch active hotbar slot")
	fmt.Println("  inv             : View inventory")
	fmt.Println("  craft <recipe>  : Craft items")
	fmt.Println("  status          : View health, hunger, XYZ position")
	fmt.Println("  render          : Render a full 3D frame and HUD")
	fmt.Println("  quit            : Exit game")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("minecraft> ")
		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}
		c.AdvanceSimulation(0.05)

		parts := strings.Fields(input)
		cmd := strings.ToLower(parts[0])

		switch cmd {
		case "w":
			if c.player != nil {
				c.MoveRelative(1.0, 0)
				fmt.Printf("Moved forward. Position: (%.2f, %.2f, %.2f)\n", c.player.Position.X, c.player.Position.Y, c.player.Position.Z)
			} else {
				fmt.Println("Player entity not initialized.")
			}
		case "s":
			if c.player != nil {
				c.MoveRelative(-1.0, 0)
				fmt.Printf("Moved backward. Position: (%.2f, %.2f, %.2f)\n", c.player.Position.X, c.player.Position.Y, c.player.Position.Z)
			} else {
				fmt.Println("Player entity not initialized.")
			}
		case "a":
			if c.player != nil {
				c.MoveRelative(0, -1.0)
				fmt.Printf("Strafed left. Position: (%.2f, %.2f, %.2f)\n", c.player.Position.X, c.player.Position.Y, c.player.Position.Z)
			} else {
				fmt.Println("Player entity not initialized.")
			}
		case "d":
			if c.player != nil {
				c.MoveRelative(0, 1.0)
				fmt.Printf("Strafed right. Position: (%.2f, %.2f, %.2f)\n", c.player.Position.X, c.player.Position.Y, c.player.Position.Z)
			} else {
				fmt.Println("Player entity not initialized.")
			}
		case "goto":
			if len(parts) >= 4 {
				gx, _ := strconv.ParseFloat(parts[1], 64)
				gy, _ := strconv.ParseFloat(parts[2], 64)
				gz, _ := strconv.ParseFloat(parts[3], 64)
				if c.player != nil {
					c.player.Position = sim.Vec3{X: gx, Y: gy, Z: gz}
					c.camera.X = gx
					c.camera.Y = gy + 1.62
					c.camera.Z = gz
				}
				if c.conn != nil {
					_ = c.sendPacket(&protocol.PlayerPositionPacket{
						X:        gx,
						Y:        gy,
						Z:        gz,
						Yaw:      float32(c.camera.Yaw),
						Pitch:    float32(c.camera.Pitch),
						OnGround: true,
					})
				}
				fmt.Printf("Moved to (%.2f, %.2f, %.2f)\n", gx, gy, gz)
			}
		case "look":
			if len(parts) >= 3 {
				yaw, _ := strconv.ParseFloat(parts[1], 64)
				pitch, _ := strconv.ParseFloat(parts[2], 64)
				c.camera.Yaw = yaw
				c.camera.Pitch = pitch
				fmt.Printf("Camera rotated: Yaw=%.1f, Pitch=%.1f\n", yaw, pitch)
			}
		case "block":
			if len(parts) >= 4 {
				bx, _ := strconv.Atoi(parts[1])
				by, _ := strconv.Atoi(parts[2])
				bz, _ := strconv.Atoi(parts[3])
				bid := int32(0)
				if c.engine != nil {
					bid = c.engine.GetBlock(int32(bx), int32(by), int32(bz))
				}
				fmt.Printf("Block at (%d, %d, %d): ID=%d\n", bx, by, bz, bid)
			}
		case "place_at":
			if len(parts) >= 5 {
				bx, _ := strconv.Atoi(parts[1])
				by, _ := strconv.Atoi(parts[2])
				bz, _ := strconv.Atoi(parts[3])
				bid, _ := strconv.Atoi(parts[4])
				pos := world.BlockPos{X: int32(bx), Y: int32(by), Z: int32(bz)}
				state := int32(bid)
				applied := false
				if c.engine != nil && c.player != nil && c.player.Inventory != nil {
					selected := c.player.Inventory.GetSelectedItem()
					if inventory.BlockItemForState(state) == selected.ItemID {
						applied = c.engine.PlaceBlockOnFace(c.player.ID, pos, state, 0, 1, 0)
					}
				}
				if applied {
					c.RebuildAffectedMeshes(pos)
				}
				if applied && c.conn != nil {
					_ = c.sendPacket(&protocol.BlockPlaceIntentPacket{
						X: pos.X, Y: pos.Y, Z: pos.Z,
						BlockState: c.engine.GetBlock(pos.X, pos.Y, pos.Z), FaceY: 1,
					})
				}
				if applied {
					fmt.Printf("Placed block ID %d at (%d, %d, %d)\n", bid, bx, by, bz)
				} else {
					fmt.Printf("Could not update block at (%d, %d, %d)\n", bx, by, bz)
				}
			}
		case "mine_at":
			if len(parts) >= 4 {
				bx, _ := strconv.Atoi(parts[1])
				by, _ := strconv.Atoi(parts[2])
				bz, _ := strconv.Atoi(parts[3])
				pos := world.BlockPos{X: int32(bx), Y: int32(by), Z: int32(bz)}
				before := int32(0)
				tool := inventory.ItemStack{ItemID: inventory.ItemAir}
				if c.engine != nil {
					before = c.engine.GetBlock(pos.X, pos.Y, pos.Z)
				}
				if c.player != nil && c.player.Inventory != nil {
					tool = c.player.Inventory.GetSelectedItem()
				}
				if c.engine != nil && c.player != nil && before != inventory.ItemAir {
					c.engine.BreakBlockWithToolStack(c.player.ID, pos, tool)
				}
				applied := c.engine != nil && c.player != nil && before != inventory.ItemAir && c.engine.GetBlock(pos.X, pos.Y, pos.Z) != before
				if applied {
					c.RebuildAffectedMeshes(pos)
				}
				if applied && c.conn != nil {
					_ = c.sendPacket(&protocol.BlockBreakIntentPacket{X: pos.X, Y: pos.Y, Z: pos.Z})
				}
				if applied {
					fmt.Printf("Mined block at (%d, %d, %d)\n", bx, by, bz)
				} else {
					fmt.Printf("Could not update block at (%d, %d, %d)\n", bx, by, bz)
				}
			}
		case "mine":
			drop, ok := c.MineTargetedBlock()
			if ok {
				fmt.Printf("Mined block! Gained item ID: %d in inventory.\n", drop)
			}
		case "place":
			ok := c.PlaceBlockInFront()
			if ok {
				fmt.Println("Placed block successfully!")
			}
		case "slot":
			if len(parts) >= 2 && c.player != nil && c.player.Inventory != nil {
				s, _ := strconv.Atoi(parts[1])
				if s >= 1 && s <= 9 {
					c.player.Inventory.SelectedHotbar = s - 1
					fmt.Printf("Active hotbar slot switched to: %d (%+v)\n", s, c.player.Inventory.GetSelectedItem())
				}
			}
		case "inv":
			if c.player != nil && c.player.Inventory != nil {
				fmt.Println("=== Player Hotbar ===")
				for i := 0; i < 9; i++ {
					marker := " "
					if i == c.player.Inventory.SelectedHotbar {
						marker = "*"
					}
					slot := c.player.Inventory.Slots[i]
					fmt.Printf("[%sSlot %d] ID: %d, Count: %d\n", marker, i+1, slot.ItemID, slot.Count)
				}
			}
		case "craft":
			if len(parts) >= 2 && c.player != nil && c.player.Inventory != nil {
				target := strings.ToLower(parts[1])
				switch target {
				case "planks":
					if err := c.player.Inventory.RemoveItem(0, 1); err == nil {
						c.player.Inventory.AddItem(inventory.ItemOakPlanks, 4)
						fmt.Println("Crafted 4 Oak Planks!")
					}
				case "table":
					if err := c.player.Inventory.RemoveItem(0, 4); err == nil {
						c.player.Inventory.AddItem(inventory.ItemCraftingTable, 1)
						fmt.Println("Crafted 1 Crafting Table!")
					}
				case "pickaxe":
					c.player.Inventory.AddItem(inventory.ItemWoodenPickaxe, 1)
					fmt.Println("Crafted 1 Wooden Pickaxe!")
				}
			}
		case "status":
			if c.player != nil {
				fmt.Printf("Player: %s | Health: %.1f/20 | Hunger: %d/20 | Pos: (%.2f, %.2f, %.2f)\n",
					c.player.Username, c.player.Health, c.player.Hunger, c.player.Position.X, c.player.Position.Y, c.player.Position.Z)
			} else {
				fmt.Println("Player entity not initialized.")
			}
			c.remoteMu.RLock()
			for name, rp := range c.remotePlayers {
				fmt.Printf("  Remote Player %s: Pos: (%.2f, %.2f, %.2f)\n", name, rp.Pos.X, rp.Pos.Y, rp.Pos.Z)
			}
			c.remoteMu.RUnlock()
		case "render":
			if c.player != nil {
				c.RenderFrame()
				fmt.Printf("Rendered 640x480 frame with 3D terrain and HUD. Active Slot: %d\n", c.player.Inventory.SelectedHotbar+1)
			}
		case "quit", "exit":
			fmt.Println("Goodbye!")
			return
		}
	}
}
