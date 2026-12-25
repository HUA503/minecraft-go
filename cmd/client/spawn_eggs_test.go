package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSpawnEggMobTypeMapsSupportedEntities(t *testing.T) {
	cases := []struct {
		name string
		want sim.MobType
	}{
		{"zombie", sim.MobZombie},
		{"skeleton", sim.MobSkeleton},
		{"creeper", sim.MobCreeper},
		{"cow", sim.MobCow},
		{"mooshroom", sim.MobMooshroom},
		{"bee", sim.MobBee},
		{"slime", sim.MobSlime},
		{"pig", sim.MobPig},
		{"sheep", sim.MobSheep},
		{"chicken", sim.MobChicken},
		{"enderman", sim.MobEnderman},
		{"spider", sim.MobSpider},
		{"cave_spider", sim.MobCaveSpider},
		{"rabbit", sim.MobRabbit},
		{"bat", sim.MobBat},
		{"turtle", sim.MobTurtle},
		{"silverfish", sim.MobSilverfish},
		{"stray", sim.MobStray},
		{"husk", sim.MobHusk},
		{"zombie_villager", sim.MobZombieVillager},
		{"frostbite", sim.MobFrostbite},
		{"sulfur_cube", sim.MobSulfurCube},
	}
	for _, tc := range cases {
		got, ok := spawnEggMobType(tc.name)
		if !ok || got != tc.want {
			t.Errorf("spawnEggMobType(%q) = (%v, %v), want (%v, true)", tc.name, got, ok, tc.want)
		}
	}
	if _, ok := spawnEggMobType("warden"); ok {
		t.Fatal("unsupported warden egg resolved to a simulated mob")
	}
}

func TestFrostbiteTextureLoads(t *testing.T) {
	image := frostbiteEntityTexture()
	if image == nil || image.Width != 64 || image.Height != 64 {
		t.Fatalf("frostbite composited texture = %v, want loaded 64x64 image", image)
	}
}

func TestZombieVillagerSpawnEggCreatesEntityAndConsumesInSurvival(t *testing.T) {
	var egg inventory.SpawnEggDefinition
	for _, definition := range inventory.SpawnEggDefinitions() {
		if definition.EntityName == "zombie_villager" {
			egg = definition
			break
		}
	}
	if egg.RuntimeID == 0 {
		t.Fatal("Java zombie villager spawn egg is missing from the catalog")
	}
	engine := sim.NewEngine()
	player := engine.AddPlayer("zombie villager test", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: egg.RuntimeID, Count: 2}
	client := &Client{engine: engine, player: player, isLocal: true, hasTarget: true, targetedPos: world.BlockPos{X: 0, Y: 63, Z: 0}}
	client.UpdateRightClick(true, 0.05)
	mobs := engine.GetMobs()
	if len(mobs) != 1 || mobs[0].Type != sim.MobZombieVillager {
		t.Fatalf("spawned mobs = %+v, want one zombie villager", mobs)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("zombie villager egg count = %d, want 1", got)
	}
}

func TestCaveSpiderSpawnEggCreatesEntityAndConsumesInSurvival(t *testing.T) {
	var egg inventory.SpawnEggDefinition
	for _, definition := range inventory.SpawnEggDefinitions() {
		if definition.EntityName == "cave_spider" {
			egg = definition
			break
		}
	}
	if egg.RuntimeID == 0 {
		t.Fatal("Java cave spider spawn egg is missing from the catalog")
	}
	engine := sim.NewEngine()
	player := engine.AddPlayer("cave spider test", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: egg.RuntimeID, Count: 2}
	client := &Client{engine: engine, player: player, isLocal: true, hasTarget: true, targetedPos: world.BlockPos{X: 0, Y: 63, Z: 0}}
	client.UpdateRightClick(true, 0.05)
	mobs := engine.GetMobs()
	if len(mobs) != 1 || mobs[0].Type != sim.MobCaveSpider {
		t.Fatalf("spawned mobs = %+v, want one cave spider", mobs)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("cave spider egg count = %d, want 1", got)
	}
}

func TestMooshroomSpawnEggCreatesEntityAndConsumesInSurvival(t *testing.T) {
	var egg inventory.SpawnEggDefinition
	for _, definition := range inventory.SpawnEggDefinitions() {
		if definition.EntityName == "mooshroom" {
			egg = definition
			break
		}
	}
	if egg.RuntimeID == 0 {
		t.Fatal("Java mooshroom spawn egg is missing from the catalog")
	}
	engine := sim.NewEngine()
	defer engine.CloseStorage()
	player := engine.AddPlayer("mooshroom test", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: egg.RuntimeID, Count: 2}
	client := &Client{engine: engine, player: player, isLocal: true, hasTarget: true, targetedPos: world.BlockPos{X: 0, Y: 63, Z: 0}}
	client.UpdateRightClick(true, 0.05)
	mobs := engine.GetMobs()
	if len(mobs) != 1 || mobs[0].Type != sim.MobMooshroom {
		t.Fatalf("spawned mobs=%+v, want one mooshroom", mobs)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("mooshroom egg count=%d, want 1", got)
	}
}

func TestBeeSpawnEggCreatesEntityAndConsumesInSurvival(t *testing.T) {
	var egg inventory.SpawnEggDefinition
	for _, definition := range inventory.SpawnEggDefinitions() {
		if definition.EntityName == "bee" {
			egg = definition
			break
		}
	}
	if egg.RuntimeID == 0 {
		t.Fatal("Java bee spawn egg is missing from the catalog")
	}
	engine := sim.NewEngine()
	defer engine.CloseStorage()
	player := engine.AddPlayer("bee test", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: egg.RuntimeID, Count: 2}
	client := &Client{engine: engine, player: player, isLocal: true, hasTarget: true, targetedPos: world.BlockPos{X: 0, Y: 63, Z: 0}}
	client.UpdateRightClick(true, 0.05)
	mobs := engine.GetMobs()
	if len(mobs) != 1 || mobs[0].Type != sim.MobBee {
		t.Fatalf("spawned mobs=%+v, want one bee", mobs)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("bee egg count=%d, want 1", got)
	}
}

func TestSlimeSpawnEggCreatesEntityAndConsumesInSurvival(t *testing.T) {
	var egg inventory.SpawnEggDefinition
	for _, definition := range inventory.SpawnEggDefinitions() {
		if definition.EntityName == "slime" {
			egg = definition
			break
		}
	}
	if egg.RuntimeID == 0 {
		t.Fatal("Java slime spawn egg is missing from the catalog")
	}
	engine := sim.NewEngine()
	defer engine.CloseStorage()
	player := engine.AddPlayer("slime test", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: egg.RuntimeID, Count: 2}
	client := &Client{engine: engine, player: player, isLocal: true, hasTarget: true, targetedPos: world.BlockPos{X: 0, Y: 63, Z: 0}}
	client.UpdateRightClick(true, 0.05)
	mobs := engine.GetMobs()
	if len(mobs) != 1 || mobs[0].Type != sim.MobSlime || mobs[0].SlimeSize != 4 {
		t.Fatalf("spawned mobs=%+v, want one size-four slime", mobs)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("slime egg count=%d, want 1", got)
	}
}

func TestSulfurCubeSpawnEggCreatesEntityAndConsumesInSurvival(t *testing.T) {
	var egg inventory.SpawnEggDefinition
	for _, definition := range inventory.SpawnEggDefinitions() {
		if definition.EntityName == "sulfur_cube" {
			egg = definition
			break
		}
	}
	if egg.RuntimeID == 0 {
		t.Fatal("Java sulfur cube spawn egg is missing from the catalog")
	}
	engine := sim.NewEngine()
	defer engine.CloseStorage()
	player := engine.AddPlayer("sulfur cube spawn egg test", [16]byte{}, sim.Vec3{X: .5, Y: 64, Z: .5})
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: egg.RuntimeID, Count: 2}
	client := &Client{engine: engine, player: player, isLocal: true, hasTarget: true, targetedPos: world.BlockPos{X: 0, Y: 63, Z: 0}}
	client.UpdateRightClick(true, .05)
	mobs := engine.GetMobs()
	if len(mobs) != 1 || mobs[0].Type != sim.MobSulfurCube || mobs[0].SulfurCubeSize != 2 {
		t.Fatalf("spawned mobs=%+v, want one large sulfur cube", mobs)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("sulfur cube egg count=%d, want 1", got)
	}
}

func TestSulfurCubeEntityTexturesLoad(t *testing.T) {
	for _, path := range []string{
		"entity/sulfur_cube/sulfur_cube_inner.png",
		"entity/sulfur_cube/sulfur_cube_outer.png",
		"entity/sulfur_cube/sulfur_cube_inner_small.png",
		"entity/sulfur_cube/sulfur_cube_outer_small.png",
	} {
		image, ok := render.GetOfficialImage(path)
		if !ok || image == nil || image.Width == 0 || image.Height == 0 {
			t.Errorf("sulfur cube texture %q = %v, loaded=%t", path, image, ok)
		}
	}
}

func TestSulfurCubeBucketInputCapturesAndReleasesEntity(t *testing.T) {
	engine := sim.NewEngine()
	defer engine.CloseStorage()
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	engine.SetBlock(0, 63, 4, inventory.ItemStone)
	player := engine.AddPlayer("sulfur bucket input test", [16]byte{}, sim.Vec3{X: .5, Y: 64, Z: .5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}
	if engine.SpawnMob(sim.MobSulfurCube, sim.Vec3{X: .5, Y: 65, Z: 3.5}) == nil {
		t.Fatal("spawn sulfur cube for input test")
	}
	client := &Client{
		engine: engine, player: player, isLocal: true, camera: &render.Camera{X: .5, Y: 65.25, Z: .5},
		hasTarget: true, targetedPos: world.BlockPos{X: 0, Y: 63, Z: 0}, targetedHitPos: sim.Vec3{X: .5, Y: 65.25, Z: 3.5},
	}
	client.UpdateRightClick(true, .05)
	if got := player.Inventory.Slots[0]; got.ItemID != inventory.ItemSulfurCubeBucket || got.Count != 1 {
		t.Fatalf("captured bucket input result=%+v", got)
	}
	if len(engine.GetMobs()) != 0 {
		t.Fatal("bucket input did not remove captured entity")
	}
	client.placeCooldown = 0
	client.hasTarget = true
	client.targetedPos = world.BlockPos{X: 0, Y: 63, Z: 4}
	client.targetedFace = world.BlockPos{Y: 1}
	client.targetedHitPos = sim.Vec3{X: .5, Y: 64, Z: 4.5}
	client.UpdateRightClick(true, .05)
	mobs := engine.GetMobs()
	if len(mobs) != 1 || mobs[0].Type != sim.MobSulfurCube {
		t.Fatalf("released bucket input mobs=%+v", mobs)
	}
	if got := player.Inventory.Slots[0]; got.ItemID != inventory.ItemBucket || got.Count != 1 {
		t.Fatalf("released bucket input result=%+v, want empty bucket", got)
	}
}

func TestStrayUsesBundledVanillaTexture(t *testing.T) {
	if image, ok := render.GetOfficialImage("entity/skeleton/stray.png"); !ok || image == nil || image.Width != 64 || image.Height != 32 {
		t.Fatalf("stray texture=%v exists=%v, want bundled 64x32 image", image, ok)
	}
}

func TestHuskUsesBundledVanillaTexture(t *testing.T) {
	if image, ok := render.GetOfficialImage("entity/zombie/husk.png"); !ok || image == nil {
		t.Fatal("bundled vanilla husk texture is missing or unreadable")
	}
}

func TestCaveSpiderUsesBundledVanillaTexture(t *testing.T) {
	if image, ok := render.GetOfficialImage("entity/spider/cave_spider.png"); !ok || image == nil || image.Width != 64 || image.Height != 32 {
		t.Fatalf("cave spider texture=%v exists=%v, want bundled 64x32 image", image, ok)
	}
}

func TestUndeadVariantTexturesAreEmbeddedInCleanBuild(t *testing.T) {
	assets := []struct {
		path   string
		width  int
		height int
	}{
		{"assets/textures/entity/skeleton/stray.png", 64, 32},
		{"assets/textures/entity/zombie/husk.png", 64, 64},
		{"assets/textures/entity/zombie_villager/zombie_villager.png", 64, 64},
		{"assets/textures/entity/spider/cave_spider.png", 64, 32},
	}
	for _, asset := range assets {
		data, err := render.EmbeddedTextures.ReadFile(asset.path)
		if err != nil {
			t.Errorf("embedded texture %s: %v", asset.path, err)
			continue
		}
		image, err := render.LoadRawImage(bytes.NewReader(data))
		if err != nil || image == nil || image.Width != asset.width || image.Height != asset.height {
			t.Errorf("embedded texture %s decoded as %v, %v; want %dx%d", asset.path, image, err, asset.width, asset.height)
		}
	}
}

func TestStraySpawnEggCreatesEntityAndConsumesInSurvival(t *testing.T) {
	var strayEgg inventory.SpawnEggDefinition
	for _, egg := range inventory.SpawnEggDefinitions() {
		if egg.EntityName == "stray" {
			strayEgg = egg
			break
		}
	}
	if strayEgg.RuntimeID == 0 {
		t.Fatal("Java stray spawn egg is missing from the catalog")
	}
	engine := sim.NewEngine()
	player := engine.AddPlayer("stray test", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: strayEgg.RuntimeID, Count: 2}
	client := &Client{engine: engine, player: player, isLocal: true, hasTarget: true, targetedPos: world.BlockPos{X: 0, Y: 63, Z: 0}}
	client.UpdateRightClick(true, 0.05)

	mobs := engine.GetMobs()
	if len(mobs) != 1 || mobs[0].Type != sim.MobStray {
		t.Fatalf("spawned mobs = %+v, want one stray", mobs)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("stray egg count = %d, want 1", got)
	}
}

func TestHuskSpawnEggCreatesEntityAndConsumesInSurvival(t *testing.T) {
	var huskEgg inventory.SpawnEggDefinition
	for _, egg := range inventory.SpawnEggDefinitions() {
		if egg.EntityName == "husk" {
			huskEgg = egg
			break
		}
	}
	if huskEgg.RuntimeID == 0 {
		t.Fatal("Java husk spawn egg is missing from the catalog")
	}
	engine := sim.NewEngine()
	player := engine.AddPlayer("husk test", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: huskEgg.RuntimeID, Count: 2}
	client := &Client{engine: engine, player: player, isLocal: true, hasTarget: true, targetedPos: world.BlockPos{X: 0, Y: 63, Z: 0}}
	client.UpdateRightClick(true, 0.05)

	mobs := engine.GetMobs()
	if len(mobs) != 1 || mobs[0].Type != sim.MobHusk {
		t.Fatalf("spawned mobs = %+v, want one husk", mobs)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("husk egg count = %d, want 1", got)
	}
}

func TestBatSpawnEggSpawnsBatAndConsumesInSurvival(t *testing.T) {
	var batEgg inventory.SpawnEggDefinition
	for _, egg := range inventory.SpawnEggDefinitions() {
		if egg.EntityName == "bat" {
			batEgg = egg
			break
		}
	}
	if batEgg.RuntimeID == 0 {
		t.Fatal("Java bat spawn egg is missing from the catalog")
	}
	engine := sim.NewEngine()
	player := engine.AddPlayer("bat test", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: batEgg.RuntimeID, Count: 2}
	client := &Client{engine: engine, player: player, isLocal: true, hasTarget: true, targetedPos: world.BlockPos{X: 0, Y: 63, Z: 0}}
	client.UpdateRightClick(true, 0.05)

	mobs := engine.GetMobs()
	if len(mobs) != 1 || mobs[0].Type != sim.MobBat {
		t.Fatalf("spawned mobs = %+v, want one bat", mobs)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("bat egg count = %d, want 1", got)
	}
	if texture, ok := render.GetOfficialImage("entity/bat/bat.png"); !ok || texture == nil {
		t.Fatal("official Java 26.3 bat texture is missing or unreadable")
	}
}

func TestTurtleSpawnEggSpawnsTurtleAndConsumesInSurvival(t *testing.T) {
	var turtleEgg inventory.SpawnEggDefinition
	for _, egg := range inventory.SpawnEggDefinitions() {
		if egg.EntityName == "turtle" {
			turtleEgg = egg
			break
		}
	}
	if turtleEgg.RuntimeID == 0 {
		t.Fatal("Java turtle spawn egg is missing from the catalog")
	}
	engine := sim.NewEngine()
	player := engine.AddPlayer("turtle test", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: turtleEgg.RuntimeID, Count: 2}
	client := &Client{engine: engine, player: player, isLocal: true, hasTarget: true, targetedPos: world.BlockPos{X: 0, Y: 63, Z: 0}}
	client.UpdateRightClick(true, 0.05)

	mobs := engine.GetMobs()
	if len(mobs) != 1 || mobs[0].Type != sim.MobTurtle {
		t.Fatalf("spawned mobs = %+v, want one turtle", mobs)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("turtle egg count = %d, want 1", got)
	}
}

func TestRabbitSpawnEggSpawnsRabbitAndConsumesInSurvival(t *testing.T) {
	var rabbitEgg inventory.SpawnEggDefinition
	for _, egg := range inventory.SpawnEggDefinitions() {
		if egg.EntityName == "rabbit" {
			rabbitEgg = egg
			break
		}
	}
	if rabbitEgg.RuntimeID == 0 {
		t.Fatal("Java rabbit spawn egg is missing from the catalog")
	}
	engine := sim.NewEngine()
	player := engine.AddPlayer("rabbit test", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: rabbitEgg.RuntimeID, Count: 2}
	client := &Client{engine: engine, player: player, isLocal: true, hasTarget: true, targetedPos: world.BlockPos{X: 0, Y: 63, Z: 0}}
	client.UpdateRightClick(true, 0.05)

	mobs := engine.GetMobs()
	if len(mobs) != 1 || mobs[0].Type != sim.MobRabbit {
		t.Fatalf("spawned mobs = %+v, want one rabbit", mobs)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("rabbit egg count = %d, want 1", got)
	}
	for variant := sim.RabbitBrown; variant < 7; variant++ {
		path := rabbitTexturePath(variant)
		if texture, ok := render.GetOfficialImage(path); !ok || texture == nil {
			t.Errorf("official Java 26.3 rabbit texture %q is missing or unreadable", path)
		}
	}
}

func TestSpawnEggUseCreatesMobAndConsumesOnlyInSurvival(t *testing.T) {
	for _, tc := range []struct {
		name      string
		creative  bool
		wantCount int
	}{
		{"creative", true, 2},
		{"survival", false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := sim.NewEngine()
			player := engine.AddPlayer("test", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
			engine.SetBlock(0, 63, 0, 1)
			player.Inventory.Slots[0] = inventory.ItemStack{ItemID: 11003, Count: 2} // Cow egg
			client := &Client{
				engine:      engine,
				player:      player,
				isLocal:     true,
				hasTarget:   true,
				targetedPos: world.BlockPos{X: 0, Y: 63, Z: 0},
				isCreative:  tc.creative,
			}

			client.UpdateRightClick(true, 0.05)

			mobs := engine.GetMobs()
			if len(mobs) != 1 || mobs[0].Type != sim.MobCow {
				t.Fatalf("spawned mobs = %+v, want one cow", mobs)
			}
			if got := player.Inventory.Slots[0].Count; got != tc.wantCount {
				t.Fatalf("egg count = %d, want %d", got, tc.wantCount)
			}
		})
	}
}

func TestSpawnEggUseRejectsBlockedSpawnSpace(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("test", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	engine.SetBlock(0, 63, 0, 1)
	engine.SetBlock(0, 64, 0, 1)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: 11003, Count: 2}
	client := &Client{
		engine:      engine,
		player:      player,
		isLocal:     true,
		hasTarget:   true,
		targetedPos: world.BlockPos{X: 0, Y: 63, Z: 0},
		isCreative:  false,
	}

	client.UpdateRightClick(true, 0.05)
	if got := len(engine.GetMobs()); got != 0 {
		t.Fatalf("spawned %d mobs into a blocked space", got)
	}
	if got := player.Inventory.Slots[0].Count; got != 2 {
		t.Fatalf("blocked spawn consumed an egg: count=%d", got)
	}
}

func TestUnsupportedSpawnEggIsVisibleButNotConsumed(t *testing.T) {
	var wardenEgg inventory.SpawnEggDefinition
	for _, egg := range inventory.SpawnEggDefinitions() {
		if egg.EntityName == "warden" {
			wardenEgg = egg
			break
		}
	}
	if wardenEgg.RuntimeID == 0 {
		t.Fatal("Java warden spawn egg is missing from the creative catalog")
	}
	engine := sim.NewEngine()
	player := engine.AddPlayer("test", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: wardenEgg.RuntimeID, Count: 2}
	client := &Client{engine: engine, player: player, isLocal: true, hasTarget: true, targetedPos: world.BlockPos{X: 0, Y: 63, Z: 0}}
	client.UpdateRightClick(true, .05)
	if player.Inventory.Slots[0].Count != 2 || len(engine.GetMobs()) != 0 {
		t.Fatalf("unsupported egg changed inventory or spawned an entity: stack=%+v mobs=%+v", player.Inventory.Slots[0], engine.GetMobs())
	}
	if len(client.chatMessages) == 0 || !strings.Contains(client.chatMessages[len(client.chatMessages)-1].Text, "尚未实现") {
		t.Fatalf("unsupported egg did not report its limitation: %v", client.chatMessages)
	}
}
