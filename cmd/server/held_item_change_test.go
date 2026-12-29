package main

import (
	"bytes"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/protocol"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSessionAppliesValidatedHeldItemChange(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("held-slot", [16]byte{1}, sim.Vec3{X: 0, Y: 64, Z: 0})
	session := &ClientSession{
		server: &Server{simEngine: engine}, state: protocol.StatePlay, playerID: player.ID,
		outbound: make(chan protocol.Packet, 1), done: make(chan struct{}),
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x2D, Data: []byte{6}}); err != nil {
		t.Fatalf("handle held slot packet: %v", err)
	}
	if player.Inventory.SelectedHotbar != 6 {
		t.Fatalf("selected hotbar = %d, want 6", player.Inventory.SelectedHotbar)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x2D, Data: []byte{9}}); err == nil {
		t.Fatal("server accepted out-of-range held slot")
	}
	if player.Inventory.SelectedHotbar != 6 {
		t.Fatalf("invalid held slot changed selection to %d", player.Inventory.SelectedHotbar)
	}
}

func TestSessionBreakIntentUsesAuthoritativeSelectedTool(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("breaker", [16]byte{2}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	if !engine.InitializePlayerStarterInventory(player.ID) {
		t.Fatal("initialize starter inventory failed")
	}
	if !engine.SetPlayerSelectedHotbar(player.ID, 0) {
		t.Fatal("select starter pickaxe failed")
	}
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemStone) {
		t.Fatal("place test stone failed")
	}
	server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
	var payload bytes.Buffer
	if err := (&protocol.BlockBreakIntentPacket{X: pos.X, Y: pos.Y, Z: pos.Z}).Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x2F, Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle block break intent: %v", err)
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemAir {
		t.Fatalf("block after break = %d, want air", got)
	}
	if got := player.Inventory.Slots[0].Damage; got != 1 {
		t.Fatalf("authoritative pickaxe damage = %d, want 1", got)
	}
	if got, ok := server.modifiedBlocks[pos]; !ok || got != inventory.ItemAir {
		t.Fatalf("modified block snapshot = %d present=%v, want air present", got, ok)
	}
}

func TestSessionBreakIntentUsesAuthoritativeToolEnchantments(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("silk-touch-breaker", [16]byte{22}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	components := nbt.NewCompound()
	enchantments := nbt.NewCompound()
	levels := nbt.NewCompound()
	levels.Put("minecraft:silk_touch", &nbt.IntTag{Value: 1})
	enchantments.Put("levels", levels)
	components.Put("minecraft:enchantments", enchantments)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemDiamondPickaxe, Count: 1, Components: components}
	if !engine.SetPlayerSelectedHotbar(player.ID, 0) {
		t.Fatal("select Silk Touch pickaxe failed")
	}
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemBrittleIce) {
		t.Fatal("place brittle ice failed")
	}
	server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
	var payload bytes.Buffer
	if err := (&protocol.BlockBreakIntentPacket{X: pos.X, Y: pos.Y, Z: pos.Z}).Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x2F, Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle Silk Touch block break intent: %v", err)
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemAir {
		t.Fatalf("brittle ice after break = %d, want air", got)
	}
	drops := engine.GetItemDrops()
	if len(drops) != 1 || drops[0].ItemID != inventory.ItemBrittleIce || drops[0].Count != 1 {
		t.Fatalf("authoritative drops = %+v, want one brittle ice", drops)
	}
}

func TestSessionRejectsOutOfReachBlockBreakIntent(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("breaker", [16]byte{3}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	if !engine.SetBlockChecked(32, 64, 32, inventory.ItemStone) {
		t.Fatal("place test stone failed")
	}
	server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
	var payload bytes.Buffer
	if err := (&protocol.BlockBreakIntentPacket{X: 32, Y: 64, Z: 32}).Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x2F, Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle out-of-reach intent: %v", err)
	}
	if got := engine.GetBlock(32, 64, 32); got != inventory.ItemStone {
		t.Fatalf("out-of-reach block changed to %d", got)
	}
}

func TestLegacyAirUpdateUsesAuthoritativeBreakRules(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("legacy-breaker", [16]byte{4}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	if !engine.InitializePlayerStarterInventory(player.ID) || !engine.SetPlayerSelectedHotbar(player.ID, 0) {
		t.Fatal("initialize authoritative pickaxe failed")
	}
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemStone) {
		t.Fatal("place test stone failed")
	}
	server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
	var payload bytes.Buffer
	if err := (&protocol.BlockUpdatePacket{X: pos.X, Y: pos.Y, Z: pos.Z, BlockID: inventory.ItemAir}).Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x09, Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle legacy air update: %v", err)
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemAir {
		t.Fatalf("block after break = %d, want air", got)
	}
	if got := player.Inventory.Slots[0].Damage; got != 1 {
		t.Fatalf("authoritative pickaxe damage = %d, want 1", got)
	}
}

func TestLegacyBlockUpdateCannotSetNonAirState(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("legacy-client", [16]byte{20}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
	var payload bytes.Buffer
	if err := (&protocol.BlockUpdatePacket{X: pos.X, Y: pos.Y, Z: pos.Z, BlockID: inventory.ItemStone}).Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x09, Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle legacy block update: %v", err)
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemAir {
		t.Fatalf("legacy update set block state %d, want air", got)
	}
}

func TestSessionPlaceIntentConsumesOnlyAuthoritativeSelectedItem(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("builder", [16]byte{5}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	if !engine.InitializePlayerStarterInventory(player.ID) {
		t.Fatal("initialize starter inventory failed")
	}
	pos := world.BlockPos{X: 9, Y: 65, Z: 8}
	server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
	var payload bytes.Buffer
	intent := &protocol.BlockPlaceIntentPacket{X: pos.X, Y: pos.Y, Z: pos.Z, BlockState: inventory.ItemOakPlanks, FaceY: 1}
	if err := intent.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x30, Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle block place intent: %v", err)
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemOakPlanks {
		t.Fatalf("placed block = %d, want oak planks", got)
	}
	if got := player.Inventory.Slots[1].Count; got != 63 {
		t.Fatalf("authoritative oak plank count = %d, want 63", got)
	}
	if got, ok := server.modifiedBlocks[pos]; !ok || got != inventory.ItemOakPlanks {
		t.Fatalf("modified block snapshot = %d present=%v, want oak planks present", got, ok)
	}
}

func TestSessionRejectsPlacementWithoutMatchingSelectedItem(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("builder", [16]byte{6}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	if !engine.InitializePlayerStarterInventory(player.ID) {
		t.Fatal("initialize starter inventory failed")
	}
	pos := world.BlockPos{X: 9, Y: 65, Z: 8}
	server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
	var payload bytes.Buffer
	intent := &protocol.BlockPlaceIntentPacket{X: pos.X, Y: pos.Y, Z: pos.Z, BlockState: inventory.ItemDiamondBlock, FaceY: 1}
	if err := intent.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x30, Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle mismatched item intent: %v", err)
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemAir {
		t.Fatalf("mismatched item placed block %d", got)
	}
	if got := player.Inventory.Slots[1].Count; got != 64 {
		t.Fatalf("oak plank count changed to %d", got)
	}
}

func TestSessionBedUseRunsAuthoritativeDimensionBehavior(t *testing.T) {
	engine := sim.NewEngine()
	engine.SwitchDimension(1)
	player := engine.AddPlayer("bed-user", [16]byte{7}, sim.Vec3{X: 10.5, Y: 64, Z: 10.5})
	bed := world.BlockPos{X: 10, Y: 64, Z: 10}
	foot := inventory.BedBlockState(inventory.FirstColoredBedItem, 1, false)
	dx, dz, head, ok := inventory.BedOtherHalf(foot)
	if !ok {
		t.Fatal("build bed head state failed")
	}
	engine.SetBlock(bed.X, bed.Y, bed.Z, foot)
	engine.SetBlock(bed.X+dx, bed.Y, bed.Z+dz, head)
	engine.SetBlock(bed.X+1, bed.Y, bed.Z, inventory.ItemDirt)
	server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
	var payload bytes.Buffer
	if err := (&protocol.BedUseIntentPacket{X: bed.X, Y: bed.Y, Z: bed.Z}).Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x31, Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle bed use intent: %v", err)
	}
	if got := engine.GetBlock(bed.X, bed.Y, bed.Z); got != inventory.ItemAir {
		t.Fatalf("server did not simulate bed explosion, foot state=%d", got)
	}
	if player.Health >= 20 {
		t.Fatalf("server bed explosion left player at %.1f health", player.Health)
	}
}

func TestSessionBlockUseIntentComputesButtonAndLeverState(t *testing.T) {
	tests := []struct {
		name       string
		state      int32
		action     protocol.BlockUseAction
		isPowered  func(int32) bool
		wantActive bool
	}{
		{
			name:   "button",
			state:  inventory.ButtonBlockState(inventory.ItemOakButton, 0, false),
			action: protocol.BlockUsePressButton,
			isPowered: func(state int32) bool {
				_, _, powered, ok := inventory.ButtonStateProperties(state)
				return ok && powered
			},
			wantActive: true,
		},
		{
			name:   "lever",
			state:  inventory.LeverBlockState(inventory.LeverFaceFloor, 0, false),
			action: protocol.BlockUseToggleLever,
			isPowered: func(state int32) bool {
				_, _, powered, ok := inventory.LeverStateProperties(state)
				return ok && powered
			},
			wantActive: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			engine := sim.NewEngine()
			player := engine.AddPlayer("block-user", [16]byte{8}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
			pos := world.BlockPos{X: 8, Y: 64, Z: 8}
			if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, test.state) {
				t.Fatal("place test block failed")
			}
			server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
			session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
			var payload bytes.Buffer
			intent := &protocol.BlockUseIntentPacket{X: pos.X, Y: pos.Y, Z: pos.Z, Action: test.action}
			if err := intent.Encode(&payload); err != nil {
				t.Fatal(err)
			}
			if err := session.handlePacket(&protocol.RawPacket{ID: 0x32, Data: payload.Bytes()}); err != nil {
				t.Fatalf("handle block use intent: %v", err)
			}
			if active := test.isPowered(engine.GetBlock(pos.X, pos.Y, pos.Z)); active != test.wantActive {
				t.Fatalf("active state = %v, want %v", active, test.wantActive)
			}
		})
	}
}

func TestSessionBlockUseIntentAppliesInventoryInteractions(t *testing.T) {
	tests := []struct {
		name          string
		block         int32
		held          inventory.ItemStack
		action        protocol.BlockUseAction
		wantBlock     int32
		wantHeldItem  int32
		wantHeldCount int
	}{
		{
			name:          "flower pot consumes plant",
			block:         inventory.ItemFlowerPot,
			held:          inventory.ItemStack{ItemID: inventory.ItemDandelion, Count: 2},
			action:        protocol.BlockUseFlowerPot,
			wantBlock:     func() int32 { state, _ := inventory.PottedPlantBlockState(inventory.ItemDandelion); return state }(),
			wantHeldItem:  inventory.ItemDandelion,
			wantHeldCount: 1,
		},
		{
			name:          "composter consumes seed",
			block:         inventory.ComposterBlockState(0),
			held:          inventory.ItemStack{ItemID: inventory.ItemWheatSeeds, Count: 2},
			action:        protocol.BlockUseComposter,
			wantBlock:     inventory.ComposterBlockState(1),
			wantHeldItem:  inventory.ItemWheatSeeds,
			wantHeldCount: 1,
		},
		{
			name:          "cauldron fills from selected bucket",
			block:         inventory.ItemCauldron,
			held:          inventory.ItemStack{ItemID: inventory.ItemWaterBucket, Count: 1},
			action:        protocol.BlockUseCauldron,
			wantBlock:     inventory.CauldronBlockState(inventory.CauldronWater, 3),
			wantHeldItem:  inventory.ItemBucket,
			wantHeldCount: 1,
		},
		{
			name:          "respawn anchor consumes glowstone",
			block:         inventory.RespawnAnchorBlockState(0),
			held:          inventory.ItemStack{ItemID: inventory.ItemGlowstoneBlock, Count: 2},
			action:        protocol.BlockUseRespawnAnchor,
			wantBlock:     inventory.RespawnAnchorBlockState(1),
			wantHeldItem:  inventory.ItemGlowstoneBlock,
			wantHeldCount: 1,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			engine := sim.NewEngine()
			player := engine.AddPlayer("block-user", [16]byte{9}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
			player.Inventory.Slots[0] = test.held
			pos := world.BlockPos{X: 8, Y: 64, Z: 8}
			if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, test.block) {
				t.Fatal("place test block failed")
			}
			server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
			session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
			var payload bytes.Buffer
			intent := &protocol.BlockUseIntentPacket{X: pos.X, Y: pos.Y, Z: pos.Z, Action: test.action}
			if err := intent.Encode(&payload); err != nil {
				t.Fatal(err)
			}
			if err := session.handlePacket(&protocol.RawPacket{ID: 0x32, Data: payload.Bytes()}); err != nil {
				t.Fatalf("handle block use intent: %v", err)
			}
			if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != test.wantBlock {
				t.Fatalf("block state = %d, want %d", got, test.wantBlock)
			}
			if got := player.Inventory.Slots[0]; got.ItemID != test.wantHeldItem || got.Count != test.wantHeldCount {
				t.Fatalf("selected stack = %+v, want item %d count %d", got, test.wantHeldItem, test.wantHeldCount)
			}
		})
	}
}

func TestSessionBlockUseIntentHandlesCampfireAndCaveVines(t *testing.T) {
	tests := []struct {
		name      string
		block     int32
		held      inventory.ItemStack
		action    protocol.BlockUseAction
		wantBlock int32
		wantHeld  inventory.ItemStack
	}{
		{
			name:      "campfire accepts food",
			block:     inventory.CampfireBlockState(inventory.ItemCampfire, inventory.CampfireFacingNorth, true, false, false),
			held:      inventory.ItemStack{ItemID: inventory.ItemRawBeef, Count: 2},
			action:    protocol.BlockUseCampfire,
			wantBlock: inventory.CampfireBlockState(inventory.ItemCampfire, inventory.CampfireFacingNorth, true, false, false),
			wantHeld:  inventory.ItemStack{ItemID: inventory.ItemRawBeef, Count: 1},
		},
		{
			name:      "cave vines harvest berries",
			block:     inventory.CaveVinesState(true, true),
			held:      inventory.ItemStack{ItemID: inventory.ItemAir},
			action:    protocol.BlockUseCaveVines,
			wantBlock: inventory.CaveVinesState(true, false),
			wantHeld:  inventory.ItemStack{ItemID: inventory.ItemGlowBerries, Count: 1},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			engine := sim.NewEngine()
			player := engine.AddPlayer("block-user", [16]byte{10}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
			player.Inventory.Slots[0] = test.held
			pos := world.BlockPos{X: 8, Y: 64, Z: 8}
			if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, test.block) {
				t.Fatal("place test block failed")
			}
			server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
			session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
			var payload bytes.Buffer
			intent := &protocol.BlockUseIntentPacket{X: pos.X, Y: pos.Y, Z: pos.Z, Action: test.action}
			if err := intent.Encode(&payload); err != nil {
				t.Fatal(err)
			}
			if err := session.handlePacket(&protocol.RawPacket{ID: 0x32, Data: payload.Bytes()}); err != nil {
				t.Fatalf("handle block use intent: %v", err)
			}
			if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != test.wantBlock {
				t.Fatalf("block state = %d, want %d", got, test.wantBlock)
			}
			if got := player.Inventory.Slots[0]; got != test.wantHeld {
				t.Fatalf("selected stack = %+v, want %+v", got, test.wantHeld)
			}
		})
	}
}

func TestSessionBlockUseIntentPlantsCropFromSelectedItem(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("farmer", [16]byte{11}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWheatSeeds, Count: 2}
	soil := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(soil.X, soil.Y, soil.Z, inventory.FarmlandBlockState(7)) {
		t.Fatal("place farmland failed")
	}
	server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
	var payload bytes.Buffer
	intent := &protocol.BlockUseIntentPacket{X: soil.X, Y: soil.Y, Z: soil.Z, Action: protocol.BlockUsePlantCrop}
	if err := intent.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x32, Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle crop use intent: %v", err)
	}
	if got, want := engine.GetBlock(soil.X, soil.Y+1, soil.Z), inventory.CropBlockState(inventory.CropWheat, 0); got != want {
		t.Fatalf("crop state = %d, want %d", got, want)
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemWheatSeeds, Count: 1}) {
		t.Fatalf("selected stack = %+v, want one remaining wheat seed", got)
	}
}

func TestSessionBlockUseIntentAppliesBoneMealOnServer(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("farmer", [16]byte{12}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBoneMeal, Count: 3}
	soil := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(soil.X, soil.Y, soil.Z, inventory.FarmlandBlockState(7)) ||
		!engine.SetBlockChecked(soil.X, soil.Y+1, soil.Z, inventory.CropBlockState(inventory.CropWheat, 0)) {
		t.Fatal("place farmland and crop failed")
	}
	server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
	var payload bytes.Buffer
	intent := &protocol.BlockUseIntentPacket{X: soil.X, Y: soil.Y + 1, Z: soil.Z, Action: protocol.BlockUseBoneMeal}
	if err := intent.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x32, Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle bone meal intent: %v", err)
	}
	kind, age, ok := inventory.CropStateProperties(engine.GetBlock(soil.X, soil.Y+1, soil.Z))
	if !ok || kind != inventory.CropWheat || age == 0 {
		t.Fatalf("crop after bone meal = kind %d age %d valid %v", kind, age, ok)
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemBoneMeal, Count: 2}) {
		t.Fatalf("selected stack = %+v, want two bone meal", got)
	}
}

func TestSessionBlockUseIntentCyclesRedstoneControls(t *testing.T) {
	tests := []struct {
		name     string
		state    int32
		action   protocol.BlockUseAction
		isCycled func(int32) bool
	}{
		{
			name:   "daylight detector",
			state:  inventory.DaylightDetectorBlockState(8, false),
			action: protocol.BlockUseToggleDaylightDetector,
			isCycled: func(state int32) bool {
				_, inverted, ok := inventory.DaylightDetectorStateProperties(state)
				return ok && inverted
			},
		},
		{
			name:   "comparator",
			state:  inventory.ComparatorBlockState(2, false, false, 0),
			action: protocol.BlockUseCycleComparator,
			isCycled: func(state int32) bool {
				_, subtract, _, _, ok := inventory.ComparatorStateProperties(state)
				return ok && subtract
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			engine := sim.NewEngine()
			player := engine.AddPlayer("redstone-user", [16]byte{13}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
			pos := world.BlockPos{X: 8, Y: 64, Z: 8}
			if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, test.state) {
				t.Fatal("place test block failed")
			}
			server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
			session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
			var payload bytes.Buffer
			intent := &protocol.BlockUseIntentPacket{X: pos.X, Y: pos.Y, Z: pos.Z, Action: test.action}
			if err := intent.Encode(&payload); err != nil {
				t.Fatal(err)
			}
			if err := session.handlePacket(&protocol.RawPacket{ID: 0x32, Data: payload.Bytes()}); err != nil {
				t.Fatalf("handle redstone intent: %v", err)
			}
			if !test.isCycled(engine.GetBlock(pos.X, pos.Y, pos.Z)) {
				t.Fatal("server did not apply the expected redstone state")
			}
		})
	}
}

func TestSessionBlockUseIntentLightsCandleAndWearsTool(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("candle-user", [16]byte{14}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemFlintAndSteel, Count: 1}
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.CandleBlockState(inventory.FirstCandleItem, 1, false)) {
		t.Fatal("place candle failed")
	}
	server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
	var payload bytes.Buffer
	intent := &protocol.BlockUseIntentPacket{X: pos.X, Y: pos.Y, Z: pos.Z, Action: protocol.BlockUseCandle}
	if err := intent.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x32, Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle candle use intent: %v", err)
	}
	if _, _, lit, ok := inventory.CandleStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z)); !ok || !lit {
		t.Fatal("server did not light candle")
	}
}

func TestSessionBlockUseIntentWaxesCopperChestFromHoneycomb(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("copper-user", [16]byte{15}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemHoneycomb, Count: 2}
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	initial := inventory.CopperChestBlockState(inventory.CopperChestItem(1, false), inventory.CopperChestFacingEast, inventory.CopperChestTypeSingle, false, false)
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, initial) {
		t.Fatal("place copper chest failed")
	}
	server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
	var payload bytes.Buffer
	intent := &protocol.BlockUseIntentPacket{X: pos.X, Y: pos.Y, Z: pos.Z, Action: protocol.BlockUseCopperInteraction}
	if err := intent.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x32, Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle copper use intent: %v", err)
	}
	itemID, facing, chestType, open, waterlogged, ok := inventory.CopperChestStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
	if !ok || itemID != inventory.CopperChestItem(1, true) || facing != inventory.CopperChestFacingEast || chestType != inventory.CopperChestTypeSingle || open || waterlogged {
		t.Fatalf("copper chest after waxing = item %d facing %d type %d open %v waterlogged %v valid %v", itemID, facing, chestType, open, waterlogged, ok)
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemHoneycomb, Count: 1}) {
		t.Fatalf("selected stack = %+v, want one remaining honeycomb", got)
	}
}

func TestSessionBlockUseIntentPlacesCocoaOnServerComputedFace(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("farmer", [16]byte{16}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemCocoaBeans, Count: 2}
	logBlock, ok := inventory.ExtendedBlockByName("minecraft:jungle_log")
	if !ok {
		t.Fatal("jungle log block definition is missing")
	}
	logPos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(logPos.X, logPos.Y, logPos.Z, logBlock.RuntimeID) {
		t.Fatal("place jungle log failed")
	}
	server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
	var payload bytes.Buffer
	intent := &protocol.BlockUseIntentPacket{X: logPos.X, Y: logPos.Y, Z: logPos.Z, Action: protocol.BlockUseCocoaBeans, Face: 1}
	if err := intent.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x32, Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle cocoa use intent: %v", err)
	}
	podPos := world.BlockPos{X: logPos.X + 1, Y: logPos.Y, Z: logPos.Z}
	if facing, age, ok := inventory.CocoaPodStateProperties(engine.GetBlock(podPos.X, podPos.Y, podPos.Z)); !ok || facing != 1 || age != 0 {
		t.Fatalf("cocoa pod = facing %d age %d valid %v", facing, age, ok)
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemCocoaBeans, Count: 1}) {
		t.Fatalf("selected stack = %+v, want one remaining cocoa bean", got)
	}
}

func TestSessionBlockUseIntentRunsVaultRewardOnServer(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.VaultBlockState(inventory.VaultFacingEast, false, inventory.VaultStateInactive)) {
		t.Fatal("place vault failed")
	}
	player := engine.AddPlayer("vault-user", [16]byte{17}, sim.Vec3{X: 8.5, Y: 64.5, Z: 8.5})
	key, ok := inventory.ItemIDByRegistryName("minecraft:trial_key")
	if !ok {
		t.Fatal("trial key is not registered")
	}
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: key, Count: 2}
	server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
	var payload bytes.Buffer
	intent := &protocol.BlockUseIntentPacket{X: pos.X, Y: pos.Y, Z: pos.Z, Action: protocol.BlockUseVault}
	if err := intent.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x32, Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle vault use intent: %v", err)
	}
	if _, _, state, valid := inventory.VaultStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z)); !valid || state != inventory.VaultStateUnlocking {
		t.Fatalf("vault state = %d valid %v, want unlocking", state, valid)
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: key, Count: 1}) {
		t.Fatalf("selected stack = %+v, want one remaining trial key", got)
	}
	if _, ok := engine.VaultBlockEntitySnapshot(pos); !ok {
		t.Fatal("server did not create the authoritative vault reward state")
	}
}

func TestSessionBlockUseIntentStoresSelectedBookInChosenShelfSlot(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("book-user", [16]byte{18}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBook, Count: 2}
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ChiseledBookshelfBlockState(1, 0)) {
		t.Fatal("place chiseled bookshelf failed")
	}
	server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
	var payload bytes.Buffer
	intent := &protocol.BlockUseIntentPacket{X: pos.X, Y: pos.Y, Z: pos.Z, Action: protocol.BlockUseChiseledBookshelf, Slot: 4}
	if err := intent.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x32, Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle bookshelf use intent: %v", err)
	}
	_, occupied, ok := inventory.ChiseledBookshelfStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
	if !ok || occupied != 1<<4 {
		t.Fatalf("bookshelf occupied mask = %06b valid %v, want slot 4", occupied, ok)
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemBook, Count: 1}) {
		t.Fatalf("selected stack = %+v, want one remaining book", got)
	}
}

func TestSessionBlockUseIntentInsertsJukeboxRecordAuthoritatively(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("jukebox-user", [16]byte{19}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemMusicDiscPigstep, Count: 1}
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemJukebox) {
		t.Fatal("place jukebox failed")
	}
	server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
	var payload bytes.Buffer
	intent := &protocol.BlockUseIntentPacket{X: pos.X, Y: pos.Y, Z: pos.Z, Action: protocol.BlockUseJukebox}
	if err := intent.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x32, Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle jukebox use intent: %v", err)
	}
	if got := player.Inventory.Slots[0]; !got.IsEmpty() {
		t.Fatalf("selected stack after insert = %+v, want consumed disc", got)
	}
	snapshot, err := engine.JukeboxBlockEntitySnapshot(pos)
	if err != nil {
		t.Fatalf("read jukebox snapshot: %v", err)
	}
	record, ok := snapshot.Get("RecordItem").(*nbt.CompoundTag)
	if !ok || record == nil {
		t.Fatalf("jukebox RecordItem = %#v, want Pigstep", snapshot.Get("RecordItem"))
	}
	name, nameOK := record.Get("id").(*nbt.StringTag)
	if !nameOK || name.Value != "minecraft:music_disc_pigstep" {
		t.Fatalf("jukebox RecordItem = %#v, want Pigstep", snapshot.Get("RecordItem"))
	}
}

func TestSessionPowderSnowBucketIntentUsesAuthoritativeHeldItem(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("powder-snow-builder", [16]byte{42}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1}
	clicked := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(clicked.X, clicked.Y, clicked.Z, inventory.ItemStone) {
		t.Fatal("place clicked stone failed")
	}
	server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
	var payload bytes.Buffer
	intent := &protocol.BlockUseIntentPacket{
		X: clicked.X, Y: clicked.Y, Z: clicked.Z, Action: protocol.BlockUsePowderSnowBucket, FaceY: 1,
	}
	if err := intent.Encode(&payload); err != nil {
		t.Fatalf("encode powder-snow use intent: %v", err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x32, Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle powder-snow use intent: %v", err)
	}
	placed := world.BlockPos{X: clicked.X, Y: clicked.Y + 1, Z: clicked.Z}
	if got := engine.GetBlock(placed.X, placed.Y, placed.Z); got != inventory.ItemPowderSnow {
		t.Fatalf("server placed block = %d, want powder snow", got)
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}) {
		t.Fatalf("server selected stack after placement = %+v, want empty bucket", got)
	}
	if got, ok := server.modifiedBlocks[placed]; !ok || got != inventory.ItemPowderSnow {
		t.Fatalf("server modified block = %d present=%v, want powder snow", got, ok)
	}
}

func TestSessionPowderSnowBucketIntentCollectsPowderSnow(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("powder-snow-collector", [16]byte{43}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemPowderSnow) {
		t.Fatal("place powder-snow block failed")
	}
	server := &Server{simEngine: engine, modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
	var payload bytes.Buffer
	intent := &protocol.BlockUseIntentPacket{
		X: pos.X, Y: pos.Y, Z: pos.Z, Action: protocol.BlockUsePowderSnowBucket, FaceY: 1,
	}
	if err := intent.Encode(&payload); err != nil {
		t.Fatalf("encode powder-snow use intent: %v", err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x32, Data: payload.Bytes()}); err != nil {
		t.Fatalf("handle powder-snow use intent: %v", err)
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemAir {
		t.Fatalf("powder snow after collection = %d, want air", got)
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1}) {
		t.Fatalf("server selected stack after collection = %+v, want powder-snow bucket", got)
	}
}
