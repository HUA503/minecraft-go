package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"math"
	"net"
	"os"
	"os/signal"
	"reflect"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/protocol"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

type Server struct {
	addr            string
	worldDir        string
	simEngine       *sim.Engine
	saveManager     *world.SaveManager
	levelData       *world.LevelData
	startupErr      error
	listener        net.Listener
	mu              sync.Mutex
	sessionWG       sync.WaitGroup
	writeWG         sync.WaitGroup
	mapUpdateWG     sync.WaitGroup
	autosaveMu      sync.Mutex
	autosaveWG      sync.WaitGroup
	autosaveStop    chan struct{}
	autosaveStarted bool
	stopReady       chan struct{}
	stopSaveMu      sync.Mutex
	playerSaveMu    sync.Mutex
	sessions        map[int32]*ClientSession
	nextSessID      int32
	modifiedBlocks  map[world.BlockPos]int32
	stopDone        chan struct{}
	running         bool
}

func createInitialSpawnChunk() *world.Chunk {
	chunk := world.NewChunk(world.ChunkPos{X: 0, Z: 0})
	for x := int32(0); x < world.ChunkWidth; x++ {
		for z := int32(0); z < world.ChunkWidth; z++ {
			chunk.SetBlock(x, -64, z, 1)
			for y := int32(-63); y <= 60; y++ {
				chunk.SetBlock(x, y, z, 1)
			}
			chunk.SetBlock(x, 61, z, 3)
			chunk.SetBlock(x, 62, z, 3)
			chunk.SetBlock(x, 63, z, 3)
			chunk.SetBlock(x, 64, z, 2)
		}
	}
	chunk.ModifiedBlocks = make(map[world.BlockPos]int32)
	chunk.IsDirty = false
	return chunk
}

func collectSpawnChunkChanges(chunk *world.Chunk) map[world.BlockPos]int32 {
	changes := make(map[world.BlockPos]int32)
	if chunk == nil {
		return changes
	}
	baseline := createInitialSpawnChunk()
	for x := int32(0); x < world.ChunkWidth; x++ {
		for z := int32(0); z < world.ChunkWidth; z++ {
			for y := int32(world.MinWorldY); y <= world.MaxWorldY; y++ {
				state := chunk.GetBlock(x, y, z)
				if state != baseline.GetBlock(x, y, z) {
					changes[world.BlockPos{X: x, Y: y, Z: z}] = state
				}
			}
		}
	}
	return changes
}

type ClientSession struct {
	ID                int32
	conn              net.Conn
	server            *Server
	state             protocol.ConnectionState
	username          string
	uuid              [16]byte
	playerID          int32
	inventoryMu       sync.Mutex
	cursorItem        inventory.ItemStack
	inventorySequence uint32
	closed            bool
	mu                sync.Mutex
	outbound          chan protocol.Packet
	done              chan struct{}
	doneOnce          sync.Once
}

func NewServer(addr, worldDir string) *Server {
	s := &Server{
		addr:           addr,
		worldDir:       worldDir,
		simEngine:      sim.NewEngine(),
		sessions:       make(map[int32]*ClientSession),
		modifiedBlocks: make(map[world.BlockPos]int32),
		stopDone:       make(chan struct{}),
		autosaveStop:   make(chan struct{}),
		stopReady:      make(chan struct{}),
		running:        true,
	}

	if worldDir != "" {
		sm, err := world.NewSaveManager(worldDir)
		if err == nil {
			if err := s.simEngine.SetStorage(sm); err != nil {
				s.startupErr = fmt.Errorf("initialize dimension storage: %w", err)
				log.Printf("[Server] Refusing to run without persistent world storage: %v", s.startupErr)
				_ = sm.Close()
			} else {
				s.saveManager = sm
				if level, loadErr := sm.LoadLevel(); loadErr == nil {
					s.levelData = level
					s.simEngine.MobGriefing = level.MobGriefing
					s.simEngine.SetWorldClock(level.Time, level.DayTime)
				} else if os.IsNotExist(loadErr) {
					s.levelData = &world.LevelData{Seed: 1, DayTime: 6000, SpawnY: 64, LevelName: "Minecraft-Go Server"}
				} else {
					s.startupErr = fmt.Errorf("load persistent level metadata: %w", loadErr)
					log.Printf("[Server] Refusing to start with unreadable level metadata: %v", s.startupErr)
				}
			}
		} else {
			s.startupErr = fmt.Errorf("initialize world storage: %w", err)
			log.Printf("[Server] Refusing to run without persistent world storage: %v", s.startupErr)
		}
	}

	// Try loading spawn chunk from save manager first
	spawnPos := world.ChunkPos{X: 0, Z: 0}
	var spawnChunk *world.Chunk
	if s.saveManager != nil {
		if loaded, err := s.saveManager.LoadChunk(spawnPos); err == nil && loaded != nil {
			spawnChunk = loaded
			s.modifiedBlocks = collectSpawnChunkChanges(spawnChunk)
			log.Printf("[Server] Loaded spawn chunk from persistent storage (%d blocks differ from the initial spawn terrain)", len(s.modifiedBlocks))
		} else if errors.Is(err, world.ErrChunkNotFound) {
			spawnChunk = createInitialSpawnChunk()
		} else if err != nil {
			s.startupErr = fmt.Errorf("load persistent spawn chunk: %w", err)
			log.Printf("[Server] Refusing to replace unreadable spawn chunk: %v", s.startupErr)
		} else {
			s.startupErr = errors.New("load persistent spawn chunk: storage returned no chunk and no error")
		}
	}

	if spawnChunk == nil && s.startupErr == nil {
		spawnChunk = createInitialSpawnChunk()
	}
	if spawnChunk != nil {
		s.simEngine.LoadChunk(spawnPos, spawnChunk)
	}

	return s
}

func (s *Server) Start() error {
	if s.startupErr != nil {
		return s.startupErr
	}
	var err error
	s.listener, err = net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	log.Printf("[Server] Minecraft-Go listening on %s (20 TPS Authoritative Loop)", s.addr)

	if s.saveManager != nil {
		s.startAutosaveLoop(time.Minute)
	}
	s.simEngine.StartTickLoop()
	go s.broadcastLoop()
	go s.itemDropReplicationLoop()
	s.mu.Lock()
	startMapUpdates := s.running
	if startMapUpdates {
		s.mapUpdateWG.Add(1)
	}
	s.mu.Unlock()
	if startMapUpdates {
		go s.mapUpdateLoop()
	}
	go func() {
		<-s.simEngine.TickLoopDone()
		s.mu.Lock()
		running := s.running
		s.mu.Unlock()
		if running {
			log.Printf("[Server] Simulation tick loop exited unexpectedly; stopping server and saving world")
			if err := s.Stop(); err != nil {
				log.Printf("[Server] Shutdown save failed; storage remains open for retry: %v", err)
			}
		}
	}()

	for {
		s.mu.Lock()
		running := s.running
		s.mu.Unlock()
		if !running {
			break
		}

		conn, err := s.listener.Accept()
		if err != nil {
			if !s.running {
				break
			}
			log.Printf("[Server] Accept error: %v", err)
			continue
		}
		s.mu.Lock()
		if !s.running {
			s.mu.Unlock()
			_ = conn.Close()
			break
		}
		s.sessionWG.Add(1)
		s.mu.Unlock()
		go func(conn net.Conn) {
			defer s.sessionWG.Done()
			s.handleConnection(conn)
		}(conn)
	}
	<-s.stopDone
	return nil
}

func (s *Server) Stop() error {
	s.mu.Lock()
	startShutdown := s.running
	var sessions []*ClientSession
	if startShutdown {
		s.running = false
		close(s.autosaveStop)
		if s.listener != nil {
			_ = s.listener.Close()
		}
		sessions = make([]*ClientSession, 0, len(s.sessions))
		for _, sess := range s.sessions {
			sessions = append(sessions, sess)
		}
	}
	s.mu.Unlock()

	if startShutdown {
		for _, sess := range sessions {
			sess.Close()
		}
		s.sessionWG.Wait()
		s.writeWG.Wait()
		s.mapUpdateWG.Wait()

		s.simEngine.Stop()
		// Synchronize with a concurrent Start call so no WaitGroup.Add can race
		// with the final Wait below after the stop channel has been closed.
		s.autosaveMu.Lock()
		s.autosaveMu.Unlock()
		s.autosaveWG.Wait()
		close(s.stopReady)
	} else {
		<-s.stopReady
	}

	// If a flush failed, keep storage open and leave stopDone unclosed. Start
	// remains blocked, and a later Stop call retries the dirty chunks/metadata.
	s.stopSaveMu.Lock()
	defer s.stopSaveMu.Unlock()
	select {
	case <-s.stopDone:
		return nil
	default:
	}
	log.Printf("[Server] Flushing world state to storage...")
	if err := s.saveWorldState(); err != nil {
		return fmt.Errorf("save world state during shutdown (storage left open for retry): %w", err)
	}
	closeErr := s.simEngine.CloseStorage()
	if closeErr != nil {
		log.Printf("[Server] Error closing world storage after successful save: %v", closeErr)
	}
	log.Printf("[Server] Server stopped successfully.")

	s.mu.Lock()
	select {
	case <-s.stopDone:
	default:
		close(s.stopDone)
	}
	s.mu.Unlock()
	return nil
}

func (s *Server) startAutosaveLoop(interval time.Duration) {
	if s == nil || s.simEngine == nil || s.saveManager == nil || interval <= 0 {
		return
	}
	s.autosaveMu.Lock()
	defer s.autosaveMu.Unlock()
	if s.autosaveStarted {
		return
	}
	select {
	case <-s.autosaveStop:
		return
	default:
	}
	s.autosaveStarted = true
	s.autosaveWG.Add(1)
	go func() {
		defer s.autosaveWG.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-s.autosaveStop:
				return
			case <-ticker.C:
				if err := s.saveWorldState(); err != nil {
					log.Printf("[Server] Periodic world autosave failed: %v", err)
				}
			}
		}
	}()
}

func (s *Server) saveWorldState() error {
	var saveErrors []error
	if s == nil || s.simEngine == nil {
		return nil
	}
	if s.startupErr != nil {
		return s.startupErr
	}
	if err := s.simEngine.SaveAll(); err != nil {
		saveErrors = append(saveErrors, fmt.Errorf("save chunks: %w", err))
	}
	for _, player := range s.simEngine.GetPlayerList() {
		if err := s.savePlayerState(player.ID, player.UUID); err != nil {
			saveErrors = append(saveErrors, fmt.Errorf("save player %q: %w", player.Username, err))
		}
	}
	if s.saveManager != nil && s.levelData != nil {
		ticks, dayTime := s.simEngine.GetWorldClock()
		level := *s.levelData
		level.Time = ticks
		level.DayTime = dayTime
		level.MobGriefing = s.simEngine.MobGriefing
		if err := s.saveManager.SaveLevel(&level); err != nil {
			saveErrors = append(saveErrors, fmt.Errorf("save level metadata: %w", err))
		}
	}
	return errors.Join(saveErrors...)
}

func (s *Server) savePlayerState(playerID int32, uuid [16]byte) error {
	if s == nil || s.simEngine == nil || s.saveManager == nil || playerID <= 0 {
		return nil
	}
	s.playerSaveMu.Lock()
	defer s.playerSaveMu.Unlock()
	player, ok, err := s.simEngine.SnapshotPlayerSaveData(playerID)
	if err != nil || !ok {
		return err
	}
	return s.saveManager.SavePlayer(uuid, player)
}

func (sess *ClientSession) canInteractWithBlock(pos world.BlockPos) bool {
	_, playerID, _, _ := sess.snapshot()
	for _, player := range sess.server.simEngine.GetPlayerList() {
		if player.ID != playerID {
			continue
		}
		dx := float64(pos.X) + .5 - player.Position.X
		dy := float64(pos.Y) + .5 - player.Position.Y
		dz := float64(pos.Z) + .5 - player.Position.Z
		return !math.IsNaN(dx) && !math.IsNaN(dy) && !math.IsNaN(dz) &&
			!math.IsInf(dx, 0) && !math.IsInf(dy, 0) && !math.IsInf(dz, 0) &&
			dx*dx+dy*dy+dz*dz <= 36
	}
	return false
}

func (sess *ClientSession) breakBlockAuthoritatively(pos world.BlockPos) {
	if sess == nil || sess.server == nil || sess.server.simEngine == nil ||
		!world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || !sess.canInteractWithBlock(pos) {
		return
	}
	before := sess.server.simEngine.GetBlock(pos.X, pos.Y, pos.Z)
	if before == inventory.ItemAir {
		return
	}
	_, playerID, _, _ := sess.snapshot()
	tool := sess.server.simEngine.PlayerSelectedItemStack(playerID)
	sess.server.simEngine.BreakBlockWithToolStack(playerID, pos, tool)
	after := sess.server.simEngine.GetBlock(pos.X, pos.Y, pos.Z)
	if after != before {
		sess.server.mu.Lock()
		sess.server.modifiedBlocks[pos] = after
		sess.server.mu.Unlock()
	}
}

func (sess *ClientSession) useBlockAuthoritatively(pos world.BlockPos, action protocol.BlockUseAction, faceIndex, slot uint8, faceX, faceY, faceZ int8) {
	if action == protocol.BlockUseCreateMap {
		if sess == nil || sess.server == nil || sess.server.simEngine == nil {
			return
		}
		_, playerID, _, _ := sess.snapshot()
		data, err := sess.server.simEngine.UseEmptyMap(playerID)
		if err != nil {
			return
		}
		if updateErr := sess.server.simEngine.UpdateMapFromLoadedWorld(data.ID); updateErr != nil {
			log.Printf("[Server] Could not initialize map %d after creation: %v", data.ID, updateErr)
		}
		if snapshot, exists, snapshotErr := sess.server.simEngine.MapSnapshot(data.ID); snapshotErr == nil && exists {
			sess.server.broadcastMapDataUpdate(snapshot)
		}
		if err := sess.sendAuthoritativeInventorySnapshot(); err != nil {
			log.Printf("[Server] Could not sync filled-map inventory to session %d: %v", sess.ID, err)
		}
		return
	}
	if sess == nil || sess.server == nil || sess.server.simEngine == nil ||
		!world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || !sess.canInteractWithBlock(pos) {
		return
	}
	engine := sess.server.simEngine
	_, playerID, _, _ := sess.snapshot()
	state := engine.GetBlock(pos.X, pos.Y, pos.Z)
	used := false
	modified := []world.BlockPos{pos}
	switch action {
	case protocol.BlockUseToggleLever:
		if inventory.IsLeverBlock(state) {
			used = engine.ToggleLever(pos)
		}
	case protocol.BlockUsePressButton:
		if inventory.IsButtonBlock(state) {
			used = engine.PressButton(pos)
		}
	case protocol.BlockUseToggleDoor:
		if _, _, open, _, _, ok := inventory.WoodDoorStateProperties(state); ok {
			used = engine.SetWoodDoorOpen(pos, !open)
		}
	case protocol.BlockUseToggleTrapdoor:
		if _, _, open, _, ok := inventory.WoodTrapdoorStateProperties(state); ok {
			used = engine.SetWoodTrapdoorOpen(pos, !open)
		}
	case protocol.BlockUseToggleFenceGate:
		if _, _, open, _, ok := inventory.FenceGateStateProperties(state); ok {
			used = engine.SetFenceGateOpen(pos, !open)
		}
	case protocol.BlockUseCycleRepeater:
		if inventory.IsRepeaterBlock(state) {
			used = engine.CycleRepeaterDelay(pos)
		}
	case protocol.BlockUseFlowerPot:
		if state == inventory.ItemFlowerPot || inventory.IsPottedPlantBlock(state) {
			_, used = engine.UseFlowerPot(playerID, pos)
		}
	case protocol.BlockUseComposter:
		if _, ok := inventory.ComposterStateProperties(state); ok {
			_, used = engine.UseComposter(playerID, pos)
		}
	case protocol.BlockUseCauldron:
		if state == inventory.ItemCauldron || inventory.IsCauldronBlockState(state) {
			_, used = engine.UseCauldronBucket(playerID, pos)
		}
	case protocol.BlockUseRespawnAnchor:
		if _, ok := inventory.RespawnAnchorStateProperties(state); ok {
			_, used = engine.ChargeRespawnAnchor(playerID, pos)
		}
	case protocol.BlockUseCampfire:
		if inventory.IsCampfireState(state) {
			used = engine.UseCampfire(playerID, pos)
			if !used {
				_, used = engine.ExtinguishCampfireWithWaterBucket(playerID, pos)
			}
			if !used {
				_, used = engine.ExtinguishCampfireWithShovel(playerID, pos)
			}
		}
	case protocol.BlockUseCaveVines:
		if inventory.IsCaveVines(state) {
			_, hasBerries, _ := inventory.CaveVinesStateProperties(state)
			if hasBerries {
				used = engine.HarvestCaveVineBerries(playerID, pos)
			} else if engine.PlayerSelectedItemID(playerID) == inventory.ItemGlowBerries {
				used = engine.ApplyGlowBerriesToCaveVine(playerID, pos)
			}
		}
	case protocol.BlockUsePlantCrop:
		if kind, ok := inventory.CropKindForPlantingItem(engine.PlayerSelectedItemID(playerID)); ok {
			used = engine.PlantCrop(playerID, pos, kind)
		}
	case protocol.BlockUseTillFarmland:
		used = engine.TillFarmland(playerID, pos)
	case protocol.BlockUseShovelPath:
		used = engine.UseShovelOnDirtPath(playerID, pos)
	case protocol.BlockUseBoneMeal:
		if positions, ok := engine.UseBoneMealOnSeaPickle(playerID, pos); ok {
			used, modified = true, positions
		} else if _, ok := engine.UseBoneMealOnCocoaPod(playerID, pos); ok {
			used = true
		} else if engine.UseBoneMealOnShelfMushroom(playerID, pos) {
			used = true
		} else if positions, ok := engine.UseBoneMealOnDripleaf(playerID, pos); ok {
			used, modified = true, positions
		} else if _, ok := engine.UseBoneMealOnRedShrub(playerID, pos); ok {
			used = true
		} else if _, _, ok := engine.UseBoneMealOnDryGrass(playerID, pos); ok {
			used = true
		} else if _, ok := engine.UseBoneMealOnCrop(playerID, pos); ok {
			used = true
		}
	case protocol.BlockUseToggleDaylightDetector:
		if inventory.IsDaylightDetectorBlock(state) {
			used = engine.ToggleDaylightDetector(pos)
		}
	case protocol.BlockUseCycleComparator:
		if inventory.IsComparatorBlock(state) {
			used = engine.CycleComparatorMode(pos)
		}
	case protocol.BlockUseCandle:
		used, _ = engine.UseCandle(playerID, pos)
	case protocol.BlockUseCopperInteraction:
		if inventory.IsCopperChestBlock(state) || inventory.IsCopperGolemStatueBlock(state) {
			used = engine.UseCopperBlock(playerID, pos)
		}
	case protocol.BlockUseCocoaBeans:
		faces := [...]world.BlockPos{{Z: -1}, {X: 1}, {Z: 1}, {X: -1}}
		face := faces[faceIndex]
		podPos := world.BlockPos{X: pos.X + face.X, Y: pos.Y + face.Y, Z: pos.Z + face.Z}
		_, used = engine.UseCocoaBeansOnLog(playerID, pos, face)
		if used {
			modified = []world.BlockPos{podPos}
		}
	case protocol.BlockUseVault:
		var err error
		used, err = engine.UseVault(playerID, pos)
		if err != nil {
			log.Printf("[Server] Could not process vault use at %v: %v", pos, err)
			used = false
		} else if used {
			if snapshot, ok := engine.VaultBlockEntitySnapshot(pos); ok {
				if payload, marshalErr := nbt.Marshal("", snapshot); marshalErr == nil {
					sess.server.broadcastVaultBlockEntity(&protocol.VaultBlockEntityPacket{X: pos.X, Y: pos.Y, Z: pos.Z, BlockEntity: payload}, engine.GetBlock(pos.X, pos.Y, pos.Z))
				} else {
					log.Printf("[Server] Could not encode vault state at %v: %v", pos, marshalErr)
				}
			}
		}
	case protocol.BlockUseChiseledBookshelf:
		if inventory.IsChiseledBookshelfBlock(state) {
			used = engine.UseChiseledBookshelfSlot(playerID, pos, int(slot))
			if used {
				if snapshot, snapshotErr := engine.ChestBlockEntitySnapshot(pos); snapshotErr == nil {
					if payload, marshalErr := nbt.Marshal("", snapshot); marshalErr == nil {
						sess.server.broadcastContainerBlockEntity(&protocol.ContainerBlockEntityPacket{X: pos.X, Y: pos.Y, Z: pos.Z, BlockEntity: payload}, engine.GetBlock(pos.X, pos.Y, pos.Z))
					} else {
						log.Printf("[Server] Could not encode bookshelf state at %v: %v", pos, marshalErr)
					}
				} else {
					log.Printf("[Server] Could not read bookshelf state at %v: %v", pos, snapshotErr)
				}
			}
		}
	case protocol.BlockUseJukebox:
		if state == inventory.ItemJukebox {
			var err error
			used, err = engine.UseJukebox(playerID, pos)
			if err != nil {
				log.Printf("[Server] Could not process jukebox use at %v: %v", pos, err)
				used = false
			} else if used {
				if snapshot, snapshotErr := engine.JukeboxBlockEntitySnapshot(pos); snapshotErr == nil {
					if payload, marshalErr := nbt.Marshal("", snapshot); marshalErr == nil {
						sess.server.broadcastContainerBlockEntity(&protocol.ContainerBlockEntityPacket{X: pos.X, Y: pos.Y, Z: pos.Z, BlockEntity: payload}, state)
					} else {
						log.Printf("[Server] Could not encode jukebox state at %v: %v", pos, marshalErr)
					}
				} else {
					log.Printf("[Server] Could not read jukebox state at %v: %v", pos, snapshotErr)
				}
			}
		}
	case protocol.BlockUsePowderSnowBucket:
		var changedPos world.BlockPos
		changedPos, used = engine.UsePowderSnowBucket(playerID, pos, world.BlockPos{
			X: int32(faceX), Y: int32(faceY), Z: int32(faceZ),
		})
		if used {
			modified = []world.BlockPos{changedPos}
		}
	case protocol.BlockUseSignGlowInk, protocol.BlockUseSignInk:
		if inventory.IsWoodSignBlock(state) {
			glowing := action == protocol.BlockUseSignGlowInk
			used = engine.UseSignInk(playerID, pos, faceIndex == 1, glowing)
			if used {
				sess.server.mu.Lock()
				sess.server.modifiedBlocks[pos] = engine.GetBlock(pos.X, pos.Y, pos.Z)
				sess.server.mu.Unlock()
				sess.server.broadcastSignGlowUpdate(&protocol.SignGlowUpdatePacket{X: pos.X, Y: pos.Y, Z: pos.Z, PlayerID: playerID, Back: faceIndex == 1, Glowing: glowing})
				if err := sess.sendAuthoritativeInventorySnapshot(); err != nil {
					log.Printf("[Server] Could not sync sign ink inventory to session %d: %v", sess.ID, err)
				}
			}
		}
	case protocol.BlockUseMapBannerMarker:
		if itemID, _, _, _, ok := inventory.ColoredBannerStateProperties(state); ok {
			if selectedMapID, isMap := inventory.FilledMapID(engine.PlayerSelectedItemStack(playerID)); isMap {
				if color, valid := inventory.ColoredBannerColorIndex(itemID); valid && color >= 0 && color < 16 {
					colors := [...]string{"white", "orange", "magenta", "light_blue", "yellow", "lime", "pink", "gray", "light_gray", "cyan", "purple", "blue", "brown", "green", "red", "black"}
					name, nameErr := engine.BannerCustomNameInDimension(engine.GetDimension(), pos)
					if nameErr == nil {
						_, err := engine.ToggleMapBannerMarker(selectedMapID, world.MapBannerMarker{X: pos.X, Y: pos.Y, Z: pos.Z, Color: colors[color], Name: name})
						if err == nil {
							if data, exists, mapErr := engine.MapSnapshot(selectedMapID); mapErr == nil && exists {
								sess.server.broadcastMapDataUpdate(data)
							}
						}
					}
				}
			}
		}
	default:
		return
	}
	if used {
		sess.server.mu.Lock()
		for _, changed := range modified {
			sess.server.modifiedBlocks[changed] = engine.GetBlock(changed.X, changed.Y, changed.Z)
		}
		sess.server.mu.Unlock()
	}
}

func (sess *ClientSession) handleInventoryClick(intent *protocol.InventoryClickIntentPacket) error {
	if sess == nil || sess.server == nil || sess.server.simEngine == nil || intent == nil {
		return nil
	}
	_, playerID, _, _ := sess.snapshot()
	sess.inventoryMu.Lock()
	if intent.Sequence == sess.inventorySequence+1 {
		sess.inventorySequence = intent.Sequence
		sess.server.simEngine.ApplyPlayerInventoryClick(playerID, &sess.cursorItem, intent.Slot, intent.Button, intent.Shift)
	}
	saved, exists, err := sess.server.simEngine.SnapshotPlayerSaveData(playerID)
	if err != nil {
		sess.inventoryMu.Unlock()
		return fmt.Errorf("snapshot player inventory after click: %w", err)
	}
	if !exists {
		sess.inventoryMu.Unlock()
		return fmt.Errorf("player %d is not active", playerID)
	}
	if !sess.cursorItem.IsEmpty() {
		cursor := sess.cursorItem
		saved.Inventory = append(saved.Inventory, world.SavedItemStack{
			Slot: -107, ItemID: cursor.ItemID, Count: cursor.Count, Damage: cursor.Damage,
			Components: cursor.Components, BundleContents: cursor.BundleContents,
			BundleContentCount: cursor.BundleContentCount,
		})
	}
	data, err := world.EncodePlayerSaveData(saved)
	if err != nil {
		sess.inventoryMu.Unlock()
		return fmt.Errorf("encode player inventory after click: %w", err)
	}
	sess.inventoryMu.Unlock()
	return sess.Send(&protocol.PlayerInventorySnapshotPacket{Sequence: intent.Sequence, Data: data})
}

func (sess *ClientSession) sendAuthoritativeInventorySnapshot() error {
	if sess == nil || sess.server == nil || sess.server.simEngine == nil {
		return nil
	}
	_, playerID, _, _ := sess.snapshot()
	sess.inventoryMu.Lock()
	defer sess.inventoryMu.Unlock()
	saved, exists, err := sess.server.simEngine.SnapshotPlayerSaveData(playerID)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("player %d is not active", playerID)
	}
	if !sess.cursorItem.IsEmpty() {
		cursor := sess.cursorItem
		saved.Inventory = append(saved.Inventory, world.SavedItemStack{Slot: -107, ItemID: cursor.ItemID, Count: cursor.Count, Damage: cursor.Damage, Components: cursor.Components, BundleContents: cursor.BundleContents, BundleContentCount: cursor.BundleContentCount})
	}
	data, err := world.EncodePlayerSaveData(saved)
	if err != nil {
		return err
	}
	return sess.Send(&protocol.PlayerInventorySnapshotPacket{Sequence: sess.inventorySequence, Data: data})
}

func (sess *ClientSession) handleCreativeCatalogPick(intent *protocol.CreativeCatalogPickIntentPacket) error {
	if sess == nil || sess.server == nil || sess.server.simEngine == nil || intent == nil {
		return nil
	}
	_, playerID, _, _ := sess.snapshot()
	sess.inventoryMu.Lock()
	if intent.Sequence == sess.inventorySequence+1 {
		sess.inventorySequence = intent.Sequence
		saved, exists, err := sess.server.simEngine.SnapshotPlayerSaveData(playerID)
		if err != nil {
			sess.inventoryMu.Unlock()
			return fmt.Errorf("snapshot player before creative catalog pick: %w", err)
		}
		if !exists {
			sess.inventoryMu.Unlock()
			return fmt.Errorf("player %d is not active", playerID)
		}
		if saved.GameMode == 1 {
			if _, registered := inventory.ItemRegistryName(intent.ItemID); registered {
				for _, item := range inventory.CreativeCatalogView(inventory.CreativeAll) {
					if item.ID != intent.ItemID {
						continue
					}
					stack := inventory.CreativeStackFromItem(item, int(intent.Button))
					if !stack.IsEmpty() {
						if intent.Shift {
							sess.server.simEngine.AddCreativeCatalogStack(playerID, stack)
						} else {
							sess.cursorItem = stack
						}
					}
					break
				}
			}
		}
	}
	saved, exists, err := sess.server.simEngine.SnapshotPlayerSaveData(playerID)
	if err != nil {
		sess.inventoryMu.Unlock()
		return fmt.Errorf("snapshot player inventory after creative catalog pick: %w", err)
	}
	if !exists {
		sess.inventoryMu.Unlock()
		return fmt.Errorf("player %d is not active", playerID)
	}
	if !sess.cursorItem.IsEmpty() {
		cursor := sess.cursorItem
		saved.Inventory = append(saved.Inventory, world.SavedItemStack{
			Slot: -107, ItemID: cursor.ItemID, Count: cursor.Count, Damage: cursor.Damage,
			Components: cursor.Components, BundleContents: cursor.BundleContents,
			BundleContentCount: cursor.BundleContentCount,
		})
	}
	data, err := world.EncodePlayerSaveData(saved)
	if err != nil {
		sess.inventoryMu.Unlock()
		return fmt.Errorf("encode player inventory after creative catalog pick: %w", err)
	}
	sess.inventoryMu.Unlock()
	return sess.Send(&protocol.PlayerInventorySnapshotPacket{Sequence: intent.Sequence, Data: data})
}

func (sess *ClientSession) handleDropHeldItem(intent *protocol.DropHeldItemIntentPacket) error {
	if sess == nil || sess.server == nil || sess.server.simEngine == nil || intent == nil {
		return nil
	}
	_, playerID, _, _ := sess.snapshot()
	var dropUpdate *protocol.ItemDropUpdatePacket
	sess.inventoryMu.Lock()
	if intent.Sequence == sess.inventorySequence+1 {
		sess.inventorySequence = intent.Sequence
		var player sim.PlayerEntity
		for _, candidate := range sess.server.simEngine.GetPlayerList() {
			if candidate.ID == playerID {
				player = candidate
				break
			}
		}
		if player.ID == playerID && player.IsAlive {
			yaw, pitch := float64(player.Yaw)*math.Pi/180, float64(player.Pitch)*math.Pi/180
			lx, ly, lz := -math.Sin(yaw)*math.Cos(pitch), -math.Sin(pitch), math.Cos(yaw)*math.Cos(pitch)
			pos := sim.Vec3{X: player.Position.X + lx*.5, Y: player.Position.Y + 1.52 + ly*.5, Z: player.Position.Z + lz*.5}
			vel := sim.Vec3{X: lx * .35, Y: ly*.35 + .18, Z: lz * .35}
			if drop, ok := sess.server.simEngine.DropSelectedItem(playerID, intent.Count == 0, pos, vel, 1.2); ok {
				data, err := sim.EncodeItemDropSnapshot(drop)
				if err != nil {
					sess.inventoryMu.Unlock()
					return fmt.Errorf("encode dropped item: %w", err)
				}
				dropUpdate = &protocol.ItemDropUpdatePacket{ID: drop.ID, Data: data}
			}
		}
	}
	saved, exists, err := sess.server.simEngine.SnapshotPlayerSaveData(playerID)
	if err != nil {
		sess.inventoryMu.Unlock()
		return fmt.Errorf("snapshot player inventory after drop: %w", err)
	}
	if !exists {
		sess.inventoryMu.Unlock()
		return fmt.Errorf("player %d is not active", playerID)
	}
	if !sess.cursorItem.IsEmpty() {
		cursor := sess.cursorItem
		saved.Inventory = append(saved.Inventory, world.SavedItemStack{Slot: -107, ItemID: cursor.ItemID, Count: cursor.Count, Damage: cursor.Damage, Components: cursor.Components, BundleContents: cursor.BundleContents, BundleContentCount: cursor.BundleContentCount})
	}
	data, err := world.EncodePlayerSaveData(saved)
	sess.inventoryMu.Unlock()
	if err != nil {
		return fmt.Errorf("encode inventory after drop: %w", err)
	}
	// Send may synchronously close a slow session, and Close reacquires
	// inventoryMu to return its cursor stack. Never broadcast while holding it.
	if dropUpdate != nil {
		if err := sess.server.broadcastItemDropUpdate(dropUpdate); err != nil {
			log.Printf("[Server] Could not broadcast item drop %d: %v", dropUpdate.ID, err)
		}
	}
	return sess.Send(&protocol.PlayerInventorySnapshotPacket{Sequence: intent.Sequence, Data: data})
}

func (s *Server) broadcastItemDropUpdate(packet *protocol.ItemDropUpdatePacket) error {
	if s == nil || packet == nil {
		return nil
	}
	s.mu.Lock()
	sessions := make([]*ClientSession, 0, len(s.sessions))
	for _, session := range s.sessions {
		state, _, _, _ := session.snapshot()
		if state == protocol.StatePlay {
			sessions = append(sessions, session)
		}
	}
	s.mu.Unlock()
	var firstErr error
	for _, session := range sessions {
		if err := session.Send(packet); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (s *Server) itemDropReplicationLoop() {
	if s == nil || s.simEngine == nil {
		return
	}
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	previous := make(map[int32]sim.ItemDrop)
	for {
		select {
		case <-s.simEngine.TickLoopDone():
			return
		case <-ticker.C:
			previous = s.replicateItemDrops(previous)
		}
	}
}

func (s *Server) mapUpdateLoop() {
	defer s.mapUpdateWG.Done()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-s.autosaveStop:
			return
		case <-ticker.C:
			for _, id := range s.simEngine.CarriedMapIDs() {
				before, exists, err := s.simEngine.MapSnapshot(id)
				if err != nil || !exists {
					continue
				}
				if err := s.simEngine.UpdateMapFromLoadedWorld(id); err != nil {
					continue
				}
				after, exists, err := s.simEngine.MapSnapshot(id)
				if err != nil || !exists || sameReplicatedMapData(before, after) {
					continue
				}
				s.broadcastMapDataUpdate(after)
			}
		}
	}
}

func sameReplicatedMapData(a, b world.MapData) bool {
	if a.ID != b.ID || a.Dimension != b.Dimension || a.CenterX != b.CenterX || a.CenterZ != b.CenterZ || a.Scale != b.Scale || a.Colors != b.Colors || len(a.Banners) != len(b.Banners) {
		return false
	}
	for index := range a.Banners {
		if a.Banners[index] != b.Banners[index] {
			return false
		}
	}
	return true
}

// replicateItemDrops sends changed authoritative item entity state and
// explicit removals. Clients can animate between snapshots, while pickup,
// merge, despawn and hopper collection converge to the server's state.
func (s *Server) replicateItemDrops(previous map[int32]sim.ItemDrop) map[int32]sim.ItemDrop {
	if s == nil || s.simEngine == nil {
		return previous
	}
	current := make(map[int32]sim.ItemDrop)
	for _, drop := range s.simEngine.GetItemDrops() {
		data, err := sim.EncodeItemDropSnapshot(drop)
		if err != nil {
			continue
		}
		current[drop.ID] = drop
		if old, exists := previous[drop.ID]; exists && sameReplicatedItemDropState(old, drop) {
			continue
		}
		if err := s.broadcastItemDropUpdate(&protocol.ItemDropUpdatePacket{ID: drop.ID, Data: data}); err != nil {
			log.Printf("[Server] Could not replicate item drop %d: %v", drop.ID, err)
		}
	}
	for id := range previous {
		if _, exists := current[id]; exists {
			continue
		}
		if err := s.broadcastItemDropUpdate(&protocol.ItemDropUpdatePacket{ID: id, Remove: true}); err != nil {
			log.Printf("[Server] Could not remove replicated item drop %d: %v", id, err)
		}
	}
	return current
}

func sameReplicatedItemDropState(a, b sim.ItemDrop) bool {
	return a.ID == b.ID && a.Dimension == b.Dimension && a.ItemID == b.ItemID && a.Count == b.Count &&
		a.Damage == b.Damage && a.BundleContents == b.BundleContents && a.BundleContentCount == b.BundleContentCount &&
		a.Position == b.Position && a.Velocity == b.Velocity && reflect.DeepEqual(a.Components, b.Components)
}

func (s *Server) sendCurrentItemDropSnapshots(session *ClientSession) error {
	if s == nil || s.simEngine == nil || session == nil {
		return nil
	}
	for _, drop := range s.simEngine.GetItemDrops() {
		data, err := sim.EncodeItemDropSnapshot(drop)
		if err != nil {
			return fmt.Errorf("encode item drop %d for joining player: %w", drop.ID, err)
		}
		if err := session.Send(&protocol.ItemDropUpdatePacket{ID: drop.ID, Data: data}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) broadcastSignTextUpdate(packet *protocol.SignTextUpdatePacket) {
	if s == nil || packet == nil {
		return
	}
	s.mu.Lock()
	sessions := make([]*ClientSession, 0, len(s.sessions))
	for _, session := range s.sessions {
		state, _, _, _ := session.snapshot()
		if state == protocol.StatePlay {
			sessions = append(sessions, session)
		}
	}
	s.mu.Unlock()
	for _, session := range sessions {
		if err := session.Send(packet); err != nil {
			log.Printf("[Server] Could not broadcast sign text to session %d: %v", session.ID, err)
		}
	}
}

func (s *Server) broadcastSignGlowUpdate(packet *protocol.SignGlowUpdatePacket) {
	if s == nil || packet == nil {
		return
	}
	s.mu.Lock()
	sessions := make([]*ClientSession, 0, len(s.sessions))
	for _, session := range s.sessions {
		state, _, _, _ := session.snapshot()
		if state == protocol.StatePlay {
			sessions = append(sessions, session)
		}
	}
	s.mu.Unlock()
	for _, session := range sessions {
		if err := session.Send(packet); err != nil {
			log.Printf("[Server] Could not broadcast sign glow to session %d: %v", session.ID, err)
		}
	}
}

func mapDataUpdatePacket(data world.MapData) *protocol.MapDataUpdatePacket {
	packet := &protocol.MapDataUpdatePacket{ID: data.ID, Dimension: uint8(data.Dimension), CenterX: data.CenterX, CenterZ: data.CenterZ, Scale: data.Scale, Colors: append([]byte(nil), data.Colors[:]...)}
	packet.Banners = make([]protocol.MapBannerMarkerUpdate, 0, len(data.Banners))
	for _, marker := range data.Banners {
		packet.Banners = append(packet.Banners, protocol.MapBannerMarkerUpdate{X: marker.X, Y: marker.Y, Z: marker.Z, Color: marker.Color, Name: marker.Name})
	}
	return packet
}

func (s *Server) broadcastMapDataUpdate(data world.MapData) {
	if s == nil {
		return
	}
	packet := mapDataUpdatePacket(data)
	s.mu.Lock()
	sessions := make([]*ClientSession, 0, len(s.sessions))
	for _, session := range s.sessions {
		state, _, _, _ := session.snapshot()
		if state == protocol.StatePlay {
			sessions = append(sessions, session)
		}
	}
	s.mu.Unlock()
	for _, session := range sessions {
		if err := session.Send(packet); err != nil {
			log.Printf("[Server] Could not broadcast map %d to session %d: %v", data.ID, session.ID, err)
		}
	}
}

func (s *Server) broadcastVaultBlockEntity(packet *protocol.VaultBlockEntityPacket, blockID int32) {
	if s == nil || packet == nil {
		return
	}
	s.mu.Lock()
	sessions := make([]*ClientSession, 0, len(s.sessions))
	for _, session := range s.sessions {
		state, _, _, _ := session.snapshot()
		if state == protocol.StatePlay {
			sessions = append(sessions, session)
		}
	}
	s.mu.Unlock()
	for _, session := range sessions {
		if err := session.Send(&protocol.BlockUpdatePacket{X: packet.X, Y: packet.Y, Z: packet.Z, BlockID: blockID}); err != nil {
			continue
		}
		if err := session.Send(packet); err != nil {
			log.Printf("[Server] Could not broadcast vault state to session %d: %v", session.ID, err)
		}
	}
}

func (s *Server) broadcastContainerBlockEntity(packet *protocol.ContainerBlockEntityPacket, blockID int32) {
	if s == nil || packet == nil {
		return
	}
	s.mu.Lock()
	sessions := make([]*ClientSession, 0, len(s.sessions))
	for _, session := range s.sessions {
		state, _, _, _ := session.snapshot()
		if state == protocol.StatePlay {
			sessions = append(sessions, session)
		}
	}
	s.mu.Unlock()
	for _, session := range sessions {
		if err := session.Send(&protocol.BlockUpdatePacket{X: packet.X, Y: packet.Y, Z: packet.Z, BlockID: blockID}); err != nil {
			log.Printf("[Server] Could not broadcast container block state to session %d: %v", session.ID, err)
			continue
		}
		if err := session.Send(packet); err != nil {
			log.Printf("[Server] Could not broadcast container state to session %d: %v", session.ID, err)
		}
	}
}

func validPlayerPosition(pos protocol.PlayerPositionPacket) bool {
	return !math.IsNaN(pos.X) && !math.IsNaN(pos.Y) && !math.IsNaN(pos.Z) &&
		!math.IsInf(pos.X, 0) && !math.IsInf(pos.Y, 0) && !math.IsInf(pos.Z, 0) &&
		math.Abs(pos.X) <= world.WorldBorderLimit && math.Abs(pos.Z) <= world.WorldBorderLimit &&
		pos.Y >= world.MinWorldY-64 && pos.Y <= world.MaxWorldY+64 &&
		!math.IsNaN(float64(pos.Yaw)) && !math.IsNaN(float64(pos.Pitch)) &&
		!math.IsInf(float64(pos.Yaw), 0) && !math.IsInf(float64(pos.Pitch), 0) &&
		pos.Pitch >= -90 && pos.Pitch <= 90
}

func (s *Server) broadcastLoop() {
	for ev := range s.simEngine.Events {
		s.mu.Lock()
		sessions := make([]*ClientSession, 0, len(s.sessions))
		for _, sess := range s.sessions {
			state, _, _, _ := sess.snapshot()
			if state == protocol.StatePlay {
				sessions = append(sessions, sess)
			}
		}
		s.mu.Unlock()

		switch ev.Type {
		case "bell_ring":
			s.broadcastBellRing(ev, sessions)
		case "block_update":
			s.mu.Lock()
			s.modifiedBlocks[ev.BlockPos] = ev.BlockID
			s.mu.Unlock()
			pkt := &protocol.BlockUpdatePacket{
				X:       ev.BlockPos.X,
				Y:       ev.BlockPos.Y,
				Z:       ev.BlockPos.Z,
				BlockID: ev.BlockID,
			}
			for _, sess := range sessions {
				sess.Send(pkt)
			}
		case "player_move":
			pkt := &protocol.PlayerPositionPacket{
				X:        ev.Position.X,
				Y:        ev.Position.Y,
				Z:        ev.Position.Z,
				Yaw:      ev.Yaw,
				Pitch:    ev.Pitch,
				OnGround: true,
			}
			for _, sess := range sessions {
				_, playerID, _, _ := sess.snapshot()
				if playerID != ev.PlayerID { // Broadcast to other players
					sess.Send(pkt)
				}
			}
		case "item_pickup":
			// The simulation owns item pickup. Return the resulting inventory to
			// the player so an online client does not retain a stale local copy.
			for _, sess := range sessions {
				_, playerID, _, _ := sess.snapshot()
				if playerID == ev.PlayerID {
					if err := sess.sendCurrentInventorySnapshot(); err != nil {
						log.Printf("[Server] Could not sync picked-up inventory for player %d: %v", playerID, err)
					}
					break
				}
			}
		}
	}
}

func (sess *ClientSession) sendCurrentInventorySnapshot() error {
	if sess == nil || sess.server == nil || sess.server.simEngine == nil {
		return nil
	}
	_, playerID, _, _ := sess.snapshot()
	sess.inventoryMu.Lock()
	saved, exists, err := sess.server.simEngine.SnapshotPlayerSaveData(playerID)
	if err != nil {
		sess.inventoryMu.Unlock()
		return fmt.Errorf("snapshot picked-up inventory: %w", err)
	}
	if !exists {
		sess.inventoryMu.Unlock()
		return fmt.Errorf("player %d is not active", playerID)
	}
	if !sess.cursorItem.IsEmpty() {
		cursor := sess.cursorItem
		saved.Inventory = append(saved.Inventory, world.SavedItemStack{
			Slot: -107, ItemID: cursor.ItemID, Count: cursor.Count, Damage: cursor.Damage,
			Components: cursor.Components, BundleContents: cursor.BundleContents,
			BundleContentCount: cursor.BundleContentCount,
		})
	}
	data, err := world.EncodePlayerSaveData(saved)
	sequence := sess.inventorySequence
	sess.inventoryMu.Unlock()
	if err != nil {
		return fmt.Errorf("encode picked-up inventory: %w", err)
	}
	return sess.Send(&protocol.PlayerInventorySnapshotPacket{Sequence: sequence, Data: data})
}

func (s *Server) broadcastBellRing(event sim.WorldEvent, sessions []*ClientSession) {
	pkt := &protocol.BellRingPacket{X: event.BlockPos.X, Y: event.BlockPos.Y, Z: event.BlockPos.Z}
	for _, sess := range sessions {
		// The triggering player also needs the authoritative ring event so its
		// client can play the sound and animate the bell.
		_ = sess.Send(pkt)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	s.mu.Lock()
	s.nextSessID++
	sess := &ClientSession{
		ID:       s.nextSessID,
		conn:     conn,
		server:   s,
		state:    protocol.StateHandshake,
		outbound: make(chan protocol.Packet, 256),
		done:     make(chan struct{}),
	}
	s.sessions[sess.ID] = sess
	s.mu.Unlock()

	defer func() {
		if r := recover(); r != nil {
			log.Printf("[Session %d] Recovered panic while handling connection: %v\n%s", sess.ID, r, debug.Stack())
		}
		sess.Close()
		s.mu.Lock()
		delete(s.sessions, sess.ID)
		s.mu.Unlock()
	}()

	s.writeWG.Add(1)
	go sess.runWriteLoop()
	sess.readLoop()
}

func (sess *ClientSession) Send(pkt protocol.Packet) error {
	sess.mu.Lock()
	if sess.closed {
		sess.mu.Unlock()
		return net.ErrClosed
	}
	outbound := sess.outbound
	done := sess.done
	sess.mu.Unlock()
	select {
	case <-done:
		return net.ErrClosed
	default:
	}
	select {
	case <-done:
		return net.ErrClosed
	case outbound <- pkt:
		return nil
	default:
		err := fmt.Errorf("session %d outbound queue is full", sess.ID)
		log.Printf("[Session %d] Disconnecting slow client: %v", sess.ID, err)
		sess.Close()
		return err
	}
}

func (sess *ClientSession) runWriteLoop() {
	defer sess.server.writeWG.Done()
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("[Session %d] Recovered panic in packet writer: %v\n%s", sess.ID, recovered, debug.Stack())
			// A broken writer must not leave its paired read loop blocked on the
			// socket or take down the server process.
			func() {
				defer func() { _ = recover() }()
				sess.Close()
			}()
		}
	}()
	sess.writeLoop()
}

func (sess *ClientSession) writeLoop() {
	for {
		select {
		case <-sess.done:
			return
		case pkt := <-sess.outbound:
			sess.mu.Lock()
			closed, conn := sess.closed, sess.conn
			sess.mu.Unlock()
			if closed {
				return
			}
			if err := conn.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
				log.Printf("[Session %d] Failed to set packet write deadline: %v", sess.ID, err)
				sess.Close()
				return
			}
			if err := protocol.SendPacket(conn, pkt); err != nil {
				log.Printf("[Session %d] Packet write failed: %v", sess.ID, err)
				sess.Close()
				return
			}
			if err := conn.SetWriteDeadline(time.Time{}); err != nil {
				log.Printf("[Session %d] Failed to clear packet write deadline: %v", sess.ID, err)
				sess.Close()
				return
			}
		}
	}
}

func (sess *ClientSession) Close() {
	sess.mu.Lock()
	if sess.closed {
		sess.mu.Unlock()
		return
	}
	sess.closed = true
	conn := sess.conn
	playerID := sess.playerID
	uuid := sess.uuid
	sess.mu.Unlock()
	sess.doneOnce.Do(func() { close(sess.done) })
	_ = conn.Close()
	if playerID > 0 {
		sess.inventoryMu.Lock()
		cursorReturned := sess.server.simEngine.ReturnPlayerInventoryCursor(playerID, sess.cursorItem)
		if cursorReturned {
			sess.cursorItem = inventory.ItemStack{}
		} else if !sess.cursorItem.IsEmpty() {
			log.Printf("[Session %d] Could not safely return carried cursor stack during disconnect", sess.ID)
		}
		sess.inventoryMu.Unlock()
		if err := sess.server.savePlayerState(playerID, uuid); err != nil {
			log.Printf("[Session %d] Failed to save player before disconnect: %v", sess.ID, err)
		}
		sess.server.simEngine.RemovePlayer(playerID)
	}
}

func (sess *ClientSession) snapshot() (protocol.ConnectionState, int32, string, [16]byte) {
	sess.mu.Lock()
	defer sess.mu.Unlock()
	return sess.state, sess.playerID, sess.username, sess.uuid
}

func (sess *ClientSession) setState(state protocol.ConnectionState) {
	sess.mu.Lock()
	sess.state = state
	sess.mu.Unlock()
}

func (sess *ClientSession) setIdentity(username string, uuid [16]byte) {
	sess.mu.Lock()
	sess.username = username
	sess.uuid = uuid
	sess.mu.Unlock()
}

func (sess *ClientSession) activatePlayer(playerID int32) {
	sess.mu.Lock()
	sess.playerID = playerID
	sess.state = protocol.StatePlay
	sess.mu.Unlock()
}

func (sess *ClientSession) readLoop() {
	for {
		raw, err := protocol.ReadRawPacket(sess.conn)
		if err != nil {
			return
		}

		if err := sess.handlePacket(raw); err != nil {
			state, _, _, _ := sess.snapshot()
			log.Printf("[Session %d] Error handling packet (state %v, id 0x%02X): %v",
				sess.ID, state, raw.ID, err)
			return
		}
	}
}

func (sess *ClientSession) handlePacket(raw *protocol.RawPacket) error {
	state, _, _, _ := sess.snapshot()
	switch state {
	case protocol.StateHandshake:
		if raw.ID == 0x00 {
			var hs protocol.HandshakePacket
			if err := hs.Decode(raw.Reader()); err != nil {
				return err
			}
			if hs.NextState == 1 {
				sess.setState(protocol.StateStatus)
			} else if hs.NextState == 2 {
				sess.setState(protocol.StateLogin)
			}
		}

	case protocol.StateStatus:
		if raw.ID == 0x00 { // StatusRequest
			sess.server.mu.Lock()
			onlineCount := 0
			for _, s := range sess.server.sessions {
				state, _, _, _ := s.snapshot()
				if state == protocol.StatePlay {
					onlineCount++
				}
			}
			sess.server.mu.Unlock()

			resp := map[string]interface{}{
				"version": map[string]interface{}{
					"name":     "Minecraft 26.4.1 (Go Horizon)",
					"protocol": protocol.ProtocolVersion,
				},
				"players": map[string]interface{}{
					"max":    50,
					"online": onlineCount,
				},
				"description": map[string]interface{}{
					"text": "Minecraft-Go Authoritative Server",
				},
			}
			data, _ := json.Marshal(resp)
			sess.Send(&protocol.StatusResponsePacket{JSONResponse: string(data)})
		} else if raw.ID == 0x01 { // Ping
			var ping protocol.PingPacket
			if err := ping.Decode(raw.Reader()); err != nil {
				return err
			}
			sess.Send(&protocol.PingPacket{Payload: ping.Payload})
		}

	case protocol.StateLogin:
		if raw.ID == 0x00 { // LoginStart
			var ls protocol.LoginStartPacket
			if err := ls.Decode(raw.Reader()); err != nil {
				return err
			}
			sess.setIdentity(ls.Username, ls.PlayerUUID)
			var savedPlayer *world.PlayerSaveData
			if sess.server.saveManager != nil {
				var loadErr error
				savedPlayer, loadErr = sess.server.saveManager.LoadPlayer(ls.PlayerUUID)
				if loadErr != nil {
					return fmt.Errorf("load player data for %q: %w", ls.Username, loadErr)
				}
			}

			// Send LoginSuccess
			if err := sess.Send(&protocol.LoginSuccessPacket{
				UUID:     ls.PlayerUUID,
				Username: ls.Username,
			}); err != nil {
				return err
			}

			// Add player to simulation engine at spawn (X=8, Y=65, Z=8)
			player := sess.server.simEngine.AddPlayer(ls.Username, ls.PlayerUUID, sim.Vec3{X: 8, Y: 65, Z: 8})
			if savedPlayer != nil {
				if err := sess.server.simEngine.RestorePlayerSaveData(player.ID, savedPlayer); err != nil {
					sess.server.simEngine.RemovePlayer(player.ID)
					return fmt.Errorf("restore player data for %q: %w", ls.Username, err)
				}
			} else {
				if !sess.server.simEngine.InitializePlayerStarterInventory(player.ID) {
					return fmt.Errorf("initialize starter inventory for %q", ls.Username)
				}
			}
			sess.activatePlayer(player.ID)
			playerSnapshot, exists, snapshotErr := sess.server.simEngine.SnapshotPlayerSaveData(player.ID)
			if snapshotErr != nil {
				return fmt.Errorf("snapshot player data for %q: %w", ls.Username, snapshotErr)
			}
			if !exists {
				return fmt.Errorf("snapshot player data for %q: player is not active", ls.Username)
			}
			encodedSnapshot, encodeErr := world.EncodePlayerSaveData(playerSnapshot)
			if encodeErr != nil {
				return fmt.Errorf("encode player snapshot for %q: %w", ls.Username, encodeErr)
			}
			if err := sess.Send(&protocol.PlayerSnapshotPacket{Data: encodedSnapshot}); err != nil {
				return fmt.Errorf("send player snapshot for %q: %w", ls.Username, err)
			}
			mapIDs := make(map[int32]struct{})
			for _, savedStack := range playerSnapshot.Inventory {
				mapID, filled := inventory.FilledMapID(inventory.ItemStack{ItemID: savedStack.ItemID, Count: savedStack.Count, Components: savedStack.Components})
				if !filled {
					continue
				}
				if _, alreadySent := mapIDs[mapID]; alreadySent {
					continue
				}
				data, exists, mapErr := sess.server.simEngine.MapSnapshot(mapID)
				if mapErr != nil {
					return fmt.Errorf("load map %d for player %q: %w", mapID, ls.Username, mapErr)
				}
				if exists {
					if err := sess.Send(mapDataUpdatePacket(data)); err != nil {
						return fmt.Errorf("send map %d for player %q: %w", mapID, ls.Username, err)
					}
					mapIDs[mapID] = struct{}{}
				}
			}

			// Snapshot shared state while locked, but never hold the global
			// session lock across socket writes to a newly connected client.
			sess.server.mu.Lock()
			modifiedBlocks := make(map[world.BlockPos]int32, len(sess.server.modifiedBlocks))
			for bpos, bid := range sess.server.modifiedBlocks {
				modifiedBlocks[bpos] = bid
			}

			others := make([]*ClientSession, 0, len(sess.server.sessions))
			for _, other := range sess.server.sessions {
				if other.ID != sess.ID {
					others = append(others, other)
				}
			}
			sess.server.mu.Unlock()
			for bpos, bid := range modifiedBlocks {
				_ = sess.Send(&protocol.BlockUpdatePacket{
					X:       bpos.X,
					Y:       bpos.Y,
					Z:       bpos.Z,
					BlockID: bid,
				})
			}
			for bpos, bid := range modifiedBlocks {
				if !inventory.IsWoodSignBlock(bid) {
					continue
				}
				for _, back := range []bool{false, true} {
					lines, textErr := sess.server.simEngine.SignTextInDimension(sess.server.simEngine.GetDimension(), bpos, back)
					if textErr != nil {
						continue
					}
					_ = sess.Send(&protocol.SignTextUpdatePacket{X: bpos.X, Y: bpos.Y, Z: bpos.Z, Back: back, Lines: lines})
				}
			}
			playersByID := make(map[int32]sim.PlayerEntity)
			for _, otherPlayer := range sess.server.simEngine.GetPlayerList() {
				playersByID[otherPlayer.ID] = otherPlayer
			}
			for _, other := range others {
				otherState, otherID, _, _ := other.snapshot()
				otherP, exists := playersByID[otherID]
				if otherState == protocol.StatePlay && exists {
					_ = sess.Send(&protocol.PlayerPositionPacket{
						X:        otherP.Position.X,
						Y:        otherP.Position.Y,
						Z:        otherP.Position.Z,
						Yaw:      otherP.Yaw,
						Pitch:    otherP.Pitch,
						OnGround: true,
					})
				}
			}
			if err := sess.server.sendCurrentItemDropSnapshots(sess); err != nil {
				log.Printf("[Server] Could not sync item drops for joining player %d: %v", player.ID, err)
			}

			log.Printf("[Server] Player joined: %s (UUID: %x, EntityID: %d)", ls.Username, ls.PlayerUUID, player.ID)
		}

	case protocol.StatePlay:
		switch raw.ID {
		case 0x2D: // HeldItemChangePacket
			var held protocol.HeldItemChangePacket
			if err := held.Decode(raw.Reader()); err != nil {
				return fmt.Errorf("invalid held item change: %w", err)
			}
			_, playerID, _, _ := sess.snapshot()
			if !sess.server.simEngine.SetPlayerSelectedHotbar(playerID, int(held.Slot)) {
				return fmt.Errorf("held item change for inactive player %d", playerID)
			}

		case 0x1A: // PlayerPosition
			var pos protocol.PlayerPositionPacket
			if err := pos.Decode(raw.Reader()); err != nil {
				return err
			}
			if !validPlayerPosition(pos) {
				_, _, username, _ := sess.snapshot()
				return fmt.Errorf("invalid player position from %q", username)
			}
			_, playerID, _, _ := sess.snapshot()
			sess.server.simEngine.MovePlayer(playerID, sim.Vec3{X: pos.X, Y: pos.Y, Z: pos.Z}, pos.Yaw, pos.Pitch, pos.OnGround)

		case 0x2F: // BlockBreakIntent
			var intent protocol.BlockBreakIntentPacket
			if err := intent.Decode(raw.Reader()); err != nil {
				return fmt.Errorf("invalid block break intent: %w", err)
			}
			sess.breakBlockAuthoritatively(world.BlockPos{X: intent.X, Y: intent.Y, Z: intent.Z})

		case 0x30: // BlockPlaceIntent
			var intent protocol.BlockPlaceIntentPacket
			if err := intent.Decode(raw.Reader()); err != nil {
				return fmt.Errorf("invalid block place intent: %w", err)
			}
			pos := world.BlockPos{X: intent.X, Y: intent.Y, Z: intent.Z}
			if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || !sess.canInteractWithBlock(pos) {
				return nil
			}
			itemID := inventory.BlockItemForState(intent.BlockState)
			_, playerID, _, _ := sess.snapshot()
			if !sess.server.simEngine.PlayerCanPlaceBlockItem(playerID, itemID) {
				return nil
			}
			if !sess.server.simEngine.PlaceBlockOnFace(playerID, pos, intent.BlockState, intent.FaceX, intent.FaceY, intent.FaceZ) {
				return nil
			}
			state := sess.server.simEngine.GetBlock(pos.X, pos.Y, pos.Z)
			sess.server.mu.Lock()
			sess.server.modifiedBlocks[pos] = state
			sess.server.mu.Unlock()

		case 0x31: // BedUseIntent
			var intent protocol.BedUseIntentPacket
			if err := intent.Decode(raw.Reader()); err != nil {
				return fmt.Errorf("invalid bed use intent: %w", err)
			}
			pos := world.BlockPos{X: intent.X, Y: intent.Y, Z: intent.Z}
			if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || !sess.canInteractWithBlock(pos) {
				return nil
			}
			blockID := sess.server.simEngine.GetBlock(pos.X, pos.Y, pos.Z)
			itemID := inventory.BlockItemForState(blockID)
			_, playerID, _, _ := sess.snapshot()
			if inventory.IsStrawBedItem(itemID) {
				sess.server.simEngine.UseStrawBed(playerID, pos)
			} else {
				_, _, _, isBed := inventory.BedStateProperties(blockID)
				if isBed {
					sess.server.simEngine.UseBed(playerID, pos)
				}
			}

		case 0x32: // BlockUseIntent
			var intent protocol.BlockUseIntentPacket
			if err := intent.Decode(raw.Reader()); err != nil {
				return fmt.Errorf("invalid block use intent: %w", err)
			}
			sess.useBlockAuthoritatively(world.BlockPos{X: intent.X, Y: intent.Y, Z: intent.Z}, intent.Action, intent.Face, intent.Slot, intent.FaceX, intent.FaceY, intent.FaceZ)

		case 0x34: // InventoryClickIntent
			var intent protocol.InventoryClickIntentPacket
			if err := intent.Decode(raw.Reader()); err != nil {
				return fmt.Errorf("invalid inventory click intent: %w", err)
			}
			if err := sess.handleInventoryClick(&intent); err != nil {
				return fmt.Errorf("process inventory click intent: %w", err)
			}

		case 0x36: // CreativeCatalogPickIntent
			var intent protocol.CreativeCatalogPickIntentPacket
			if err := intent.Decode(raw.Reader()); err != nil {
				return fmt.Errorf("invalid creative catalog pick intent: %w", err)
			}
			if err := sess.handleCreativeCatalogPick(&intent); err != nil {
				return fmt.Errorf("process creative catalog pick intent: %w", err)
			}

		case 0x37: // DropHeldItemIntent
			var intent protocol.DropHeldItemIntentPacket
			if err := intent.Decode(raw.Reader()); err != nil {
				return fmt.Errorf("invalid drop held item intent: %w", err)
			}
			if err := sess.handleDropHeldItem(&intent); err != nil {
				return fmt.Errorf("process drop held item intent: %w", err)
			}

		case 0x09: // Legacy BlockUpdate (break compatibility only)
			var bu protocol.BlockUpdatePacket
			if err := bu.Decode(raw.Reader()); err != nil {
				return err
			}
			if bu.BlockID == inventory.ItemAir {
				sess.breakBlockAuthoritatively(world.BlockPos{X: bu.X, Y: bu.Y, Z: bu.Z})
			}

		case 0x2B: // BellRingPacket
			var bell protocol.BellRingPacket
			if err := bell.Decode(raw.Reader()); err != nil {
				return fmt.Errorf("invalid bell ring request: %w", err)
			}
			pos := world.BlockPos{X: bell.X, Y: bell.Y, Z: bell.Z}
			if world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) && sess.canInteractWithBlock(pos) {
				_, playerID, _, _ := sess.snapshot()
				sess.server.simEngine.RingBell(playerID, pos)
			}

		case 0x2A: // SignTextUpdate
			var update protocol.SignTextUpdatePacket
			if err := update.Decode(raw.Reader()); err != nil {
				return fmt.Errorf("invalid sign text update: %w", err)
			}
			pos := world.BlockPos{X: update.X, Y: update.Y, Z: update.Z}
			if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) || !sess.canInteractWithBlock(pos) {
				return nil
			}
			if !inventory.IsWoodSignBlock(sess.server.simEngine.GetBlock(pos.X, pos.Y, pos.Z)) {
				return nil
			}
			lines := update.Lines[:]
			if err := sess.server.simEngine.SetSignText(pos, update.Back, lines); err != nil {
				return fmt.Errorf("save sign text at %v: %w", pos, err)
			}
			state := sess.server.simEngine.GetBlock(pos.X, pos.Y, pos.Z)
			sess.server.mu.Lock()
			sess.server.modifiedBlocks[pos] = state
			sess.server.mu.Unlock()
			sess.server.broadcastSignTextUpdate(&update)

		case 0x2C: // VaultBlockEntityPacket
			return fmt.Errorf("client sent serverbound-only vault block entity packet")

		case 0x26: // KeepAlive
			var ka protocol.KeepAlivePacket
			if err := ka.Decode(raw.Reader()); err != nil {
				return err
			}
			sess.Send(&ka)
		}
	}

	return nil
}

func main() {
	host := flag.String("host", "0.0.0.0", "Server listening address")
	port := flag.Int("port", 25565, "Server listening port")
	worldDir := flag.String("world", "world", "World storage directory")
	flag.Parse()

	addr := net.JoinHostPort(*host, strconv.Itoa(*port))
	srv := NewServer(addr, *worldDir)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		for range sigChan {
			log.Println("[Server] Shutting down...")
			if err := srv.Stop(); err != nil {
				log.Printf("[Server] Shutdown is waiting for a successful save; fix storage and retry with Ctrl+C or the stop command: %v", err)
				continue
			}
			return
		}
	}()

	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			cmd := strings.TrimSpace(scanner.Text())
			if cmd == "stop" || cmd == "exit" || cmd == "quit" {
				log.Println("[Server] Stop command received, shutting down...")
				if err := srv.Stop(); err != nil {
					log.Printf("[Server] Shutdown is waiting for a successful save; fix storage and retry with the stop command: %v", err)
					continue
				}
				return
			}
		}
	}()

	if err := srv.Start(); err != nil {
		log.Fatalf("[Server] Fatal error: %v", err)
	}
}
