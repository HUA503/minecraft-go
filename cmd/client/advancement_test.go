package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
	"github.com/HUA503/minecraft-go/pkg/world/gen"
)

func TestAdvancementProgressPersistsPerWorld(t *testing.T) {
	worldDir := t.TempDir()
	client := &Client{currentWorldDir: worldDir, advancements: make(map[string]bool)}
	client.UnlockAdvancement("minecraft:story/mine_diamond", "钻石！")
	path := filepath.Join(worldDir, "advancements.json")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("advancement progress was not saved: %v", err)
	}

	reloaded := &Client{currentWorldDir: worldDir, advancements: make(map[string]bool)}
	if err := reloaded.loadAdvancements(); err != nil {
		t.Fatalf("load advancement progress: %v", err)
	}
	if !reloaded.advancements["minecraft:story/mine_diamond"] {
		t.Fatalf("diamond advancement was not restored: %v", reloaded.advancements)
	}
}

func TestAdvancementProgressIgnoresUnknownIDs(t *testing.T) {
	worldDir := t.TempDir()
	data := []byte(`{"minecraft:story/mine_diamond":true,"minecraft:unknown/not_real":true}`)
	if err := os.WriteFile(filepath.Join(worldDir, "advancements.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	client := &Client{currentWorldDir: worldDir, advancements: make(map[string]bool)}
	if err := client.loadAdvancements(); err != nil {
		t.Fatalf("load advancement progress: %v", err)
	}
	if !client.advancements["minecraft:story/mine_diamond"] || client.advancements["minecraft:unknown/not_real"] {
		t.Fatalf("loaded advancement progress = %v", client.advancements)
	}
}

func TestAdvancementUnlockQueuesTimedToastWithTreeIcon(t *testing.T) {
	client := &Client{advancements: make(map[string]bool)}
	client.UnlockAdvancement("minecraft:story/mine_diamond", "钻石！")
	if client.advancementToast == nil {
		t.Fatal("first advancement did not start a toast")
	}
	if client.advancementToast.title != "钻石！" || client.advancementToast.iconItemID != inventory.ItemDiamond {
		t.Fatalf("toast = %+v, want title and advancement tree icon", client.advancementToast)
	}
	first := client.advancementToast.startedAt
	client.UnlockAdvancement("minecraft:story/mine_diamond", "钻石！")
	if len(client.advancementToastQueue) != 0 {
		t.Fatal("duplicate advancement queued another toast")
	}
	client.UnlockAdvancement("minecraft:story/smelt_iron", "来硬的")
	if len(client.advancementToastQueue) != 1 {
		t.Fatalf("queued toast count = %d, want 1", len(client.advancementToastQueue))
	}
	next := client.currentAdvancementToast(first.Add(5 * time.Second))
	if next == nil || next.title != "来硬的" || next.iconItemID != inventory.ItemIronIngot {
		t.Fatalf("toast after expiry = %+v, want queued smelt_iron toast", next)
	}
	if !next.startedAt.Equal(first.Add(5 * time.Second)) {
		t.Fatalf("next toast started at %v, want expiry time", next.startedAt)
	}
}

func TestIceBallFrostbiteKillUnlocksAdvancement(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("ice-ball advancement", [16]byte{63}, sim.Vec3{X: .5, Y: 64, Z: .5})
	client := &Client{isLocal: true, engine: engine, player: player, advancements: make(map[string]bool)}
	engine.Events <- sim.WorldEvent{Type: "ice_ball_hit", PlayerID: player.ID, MobType: sim.MobFrostbite, Killed: true}
	client.processLocalWorldEvents()
	if !client.advancements["minecraft:adventure/what_goes_around_comes_around"] {
		t.Fatal("ice ball frostbite kill did not unlock What Goes Around Comes Around")
	}
	if node := advancementNodeByID(client.advancementNodes(), "minecraft:adventure/what_goes_around_comes_around"); node.IconItemID != inventory.ItemIceBall {
		t.Fatalf("advancement icon item=%d, want ice ball %d", node.IconItemID, inventory.ItemIceBall)
	}
}

func advancementNodeByID(nodes []render.AdvancementNode, id string) render.AdvancementNode {
	for _, node := range nodes {
		if node.ID == id {
			return node
		}
	}
	return render.AdvancementNode{}
}

func TestAdvancementTreeUsesVanillaResourceLocations(t *testing.T) {
	client := &Client{advancements: make(map[string]bool)}
	for _, node := range client.advancementNodes() {
		if !strings.HasPrefix(node.ID, "minecraft:") {
			t.Errorf("non-vanilla advancement appears in the vanilla tree: %q", node.ID)
		}
	}
	if client.advancements["minecraft-go:story/place_crafting_table"] {
		t.Fatal("legacy custom workbench advancement should not be granted")
	}
}

func TestObtainingEnderEyeUnlocksFollowEnderEye(t *testing.T) {
	enderEyeID, ok := inventory.ItemIDByRegistryName("minecraft:ender_eye")
	if !ok {
		t.Fatal("ender eye is missing from the item catalog")
	}
	client := &Client{advancements: make(map[string]bool)}
	client.recordObtainedItem(enderEyeID)
	if !client.advancements["minecraft:story/follow_ender_eye"] {
		t.Fatal("obtaining an ender eye did not unlock Follow the Eye")
	}
	if node := advancementNodeByID(client.advancementNodes(), "minecraft:story/follow_ender_eye"); node.Title != "隔墙有眼" || !node.Unlocked {
		t.Fatalf("follow_ender_eye node = %+v", node)
	}
}

func TestEnchantedItemPickupUnlocksEnchantItemAdvancement(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("enchantment-advancement", [16]byte{31}, sim.Vec3{X: .5, Y: 64, Z: .5})
	client := &Client{isLocal: true, engine: engine, player: player, advancements: make(map[string]bool)}
	levels := nbt.NewCompound()
	component := nbt.NewCompound()
	component.Put("levels", levels)
	components := nbt.NewCompound()
	components.Put("minecraft:enchantments", component)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemDiamondSword, Count: 1, Components: components}

	engine.Events <- sim.WorldEvent{Type: "item_pickup", PlayerID: player.ID, BlockID: inventory.ItemDiamondSword}
	client.processLocalWorldEvents()
	if client.advancements["minecraft:story/enchant_item"] {
		t.Fatal("empty enchantment levels unlocked enchant_item")
	}

	levels.Put("minecraft:sharpness", &nbt.IntTag{Value: 1})
	engine.Events <- sim.WorldEvent{Type: "item_pickup", PlayerID: player.ID, BlockID: inventory.ItemDiamondSword}
	client.processLocalWorldEvents()
	if !client.advancements["minecraft:story/enchant_item"] {
		t.Fatal("picking up an enchanted item did not unlock enchant_item")
	}
}

func TestHusbandryAdvancementsUseVanillaRootParents(t *testing.T) {
	client := &Client{advancements: make(map[string]bool)}
	nodes := make(map[string]render.AdvancementNode)
	storyNodeCount := 0
	for _, node := range client.advancementNodes() {
		nodes[node.ID] = node
		if strings.HasPrefix(node.ID, "minecraft:story/") {
			storyNodeCount++
		}
	}
	if storyNodeCount != 16 {
		t.Errorf("26.4 Minecraft story tree has %d nodes, want 16", storyNodeCount)
	}
	root, ok := nodes["minecraft:husbandry/root"]
	if !ok || root.ParentID != "" || root.Column != 0 || root.Row != 0 {
		t.Fatalf("husbandry root node=%+v exists=%v", root, ok)
	}
	if root.Title != "农牧业" || root.Description != "这个世界充满朋友与美食" {
		t.Errorf("husbandry root title=%q", root.Title)
	}
	for id, wantParent := range map[string]string{
		"minecraft:husbandry/plant_seed":           "minecraft:husbandry/root",
		"minecraft:husbandry/breed_an_animal":      "minecraft:husbandry/root",
		"minecraft:husbandry/balanced_diet":        "minecraft:husbandry/plant_seed",
		"minecraft:husbandry/safely_harvest_honey": "minecraft:husbandry/root",
	} {
		if node, exists := nodes[id]; !exists || node.ParentID != wantParent {
			t.Errorf("advancement %s parent=%q exists=%v, want %q", id, node.ParentID, exists, wantParent)
		}
	}
}

func TestSafelyHarvestHoneyUnlocksBeeOurGuestAdvancement(t *testing.T) {
	for _, safe := range []bool{true, false} {
		t.Run(map[bool]string{true: "campfire-smoke", false: "no-smoke"}[safe], func(t *testing.T) {
			engine := sim.NewEngine()
			defer engine.CloseStorage()
			player := engine.AddPlayer("beekeeper", [16]byte{}, sim.Vec3{X: 2.5, Y: 64, Z: 2.5})
			pos := world.BlockPos{X: 3, Y: 64, Z: 3}
			engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.BeeHiveBlockState(inventory.ItemBeehive, 0, 5))
			if safe {
				engine.SetBlock(pos.X, pos.Y-1, pos.Z, inventory.CampfireBlockState(inventory.ItemCampfire, inventory.CampfireFacingNorth, true, false, false))
			}
			player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemGlassBottle, Count: 1}
			for len(engine.Events) > 0 {
				<-engine.Events
			}
			if targeted, harvested := engine.HarvestBeeHive(player.ID, pos); !targeted || !harvested {
				t.Fatalf("honey harvest result=(%v,%v)", targeted, harvested)
			}
			client := &Client{isLocal: true, engine: engine, player: player, advancements: make(map[string]bool)}
			client.processLocalWorldEvents()
			got := client.advancements["minecraft:husbandry/safely_harvest_honey"]
			if got != safe {
				t.Fatalf("safely_harvest_honey unlocked=%v, want %v", got, safe)
			}
			if safe {
				for _, node := range client.advancementNodes() {
					if node.ID == "minecraft:husbandry/safely_harvest_honey" {
						if node.ParentID != "minecraft:husbandry/root" || !node.Unlocked || node.IconItemID != inventory.ItemHoneyBottle {
							t.Fatalf("Bee Our Guest advancement node=%+v", node)
						}
						return
					}
				}
				t.Fatal("safely_harvest_honey is missing from the advancement tree")
			}
		})
	}
}

func TestAnimalBreedingEventUnlocksParrotsAndTheBats(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("breeder", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	client := &Client{isLocal: true, engine: engine, player: player, advancements: make(map[string]bool)}
	engine.Events <- sim.WorldEvent{Type: "animal_bred", PlayerID: player.ID}
	client.processLocalWorldEvents()
	if len(client.particles) == 0 {
		t.Fatal("animal_bred event did not show feedback particles")
	}
	if !client.advancements["minecraft:husbandry/breed_an_animal"] {
		t.Fatal("animal_bred event did not unlock breed_an_animal")
	}
	for _, node := range client.advancementNodes() {
		if node.ID == "minecraft:husbandry/breed_an_animal" {
			if node.ParentID != "minecraft:husbandry/root" || !node.Unlocked {
				t.Fatalf("breed_an_animal node=%+v", node)
			}
			return
		}
	}
	t.Fatal("breed_an_animal is absent from the advancement tree")
}

func TestStoryAdvancementsFollowObtainedItems(t *testing.T) {
	client := &Client{advancements: make(map[string]bool)}
	client.recordObtainedItem(1) // Breaking stone is not the inventory criterion.
	if client.advancements["minecraft:story/mine_stone"] {
		t.Fatal("mine_stone unlocked by a block ID instead of obtaining cobblestone")
	}
	client.recordObtainedItem(inventory.ItemCobblestone)
	if !client.advancements["minecraft:story/mine_stone"] {
		t.Fatal("mine_stone did not unlock after obtaining cobblestone")
	}

	client.recordObtainedItem(inventory.ItemStoneAxe)
	if client.advancements["minecraft:story/upgrade_tools"] {
		t.Fatal("upgrade_tools unlocked for a stone axe instead of a stone pickaxe")
	}
	client.recordObtainedItem(inventory.ItemStonePickaxe)
	if !client.advancements["minecraft:story/upgrade_tools"] {
		t.Fatal("upgrade_tools did not unlock after obtaining a stone pickaxe")
	}
	client.recordObtainedItem(inventory.ItemIronPickaxe)
	if !client.advancements["minecraft:story/iron_tools"] {
		t.Fatal("iron_tools did not unlock after obtaining an iron pickaxe")
	}

}

func TestInventoryChangedAdvancementsUnlockFromObtainedItems(t *testing.T) {
	client := &Client{advancements: make(map[string]bool)}
	for _, test := range []struct {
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
	} {
		client.recordObtainedItem(test.itemID)
		if !client.advancements[test.id] {
			t.Errorf("obtaining item %d did not unlock %s", test.itemID, test.id)
		}
	}

	ancientDebris, ok := inventory.ExtendedBlockByName("minecraft:ancient_debris")
	if !ok {
		t.Fatal("ancient debris item definition is missing")
	}
	client.recordObtainedItem(ancientDebris.RuntimeID)
	if !client.advancements["minecraft:nether/obtain_ancient_debris"] {
		t.Fatal("obtaining ancient debris did not unlock its advancement")
	}
	dragonEgg, ok := inventory.ItemIDByRegistryName("minecraft:dragon_egg")
	if !ok {
		t.Fatal("dragon egg item definition is missing")
	}
	client.recordObtainedItem(dragonEgg)
	if !client.advancements["minecraft:end/dragon_egg"] {
		t.Fatal("obtaining the dragon egg did not unlock its advancement")
	}
}

func TestNetheriteArmorAdvancementRequiresAllFourItemsInInventory(t *testing.T) {
	client := &Client{player: &sim.PlayerEntity{}, advancements: make(map[string]bool)}
	client.player.Inventory = inventory.NewPlayerInventory()
	set := [...]int32{inventory.ItemNetheriteHelmet, inventory.ItemNetheriteChestplate, inventory.ItemNetheriteLeggings, inventory.ItemNetheriteBoots}
	for index, itemID := range set {
		client.player.Inventory.Slots[index] = inventory.ItemStack{ItemID: itemID, Count: 1}
		client.recordObtainedItem(itemID)
		if index < len(set)-1 && client.advancements["minecraft:nether/netherite_armor"] {
			t.Fatalf("netherite armor advancement unlocked with only %d armor pieces", index+1)
		}
	}
	if !client.advancements["minecraft:nether/netherite_armor"] {
		t.Fatal("full netherite armor set did not unlock its advancement")
	}
}

func TestEarlyStoryAdvancementsUseVanillaItemCriteriaAndParents(t *testing.T) {
	client := &Client{advancements: make(map[string]bool)}
	for _, itemID := range []int32{inventory.ItemOakLog, inventory.ItemOakPlanks, inventory.ItemOakSlab, inventory.ItemWoodenPickaxe} {
		client.recordObtainedItem(itemID)
	}
	if len(client.advancements) != 0 {
		t.Fatalf("obsolete wood progression unlocked story advancements: %v", client.advancements)
	}
	client.recordObtainedItem(inventory.ItemCraftingTable)
	client.recordObtainedItem(inventory.ItemCobblestone)
	for _, name := range []string{"minecraft:blackstone", "minecraft:cobbled_deepslate"} {
		block, exists := inventory.ExtendedBlockByName(name)
		if !exists || !isStoneToolMaterialItem(block.RuntimeID) {
			t.Errorf("stone tool material %s was not recognized: %+v exists=%v", name, block, exists)
		}
	}
	client.recordObtainedItem(inventory.ItemStonePickaxe)
	client.recordObtainedItem(inventory.ItemIronIngot)
	client.recordObtainedItem(inventory.ItemIronPickaxe)
	client.recordObtainedItem(inventory.ItemDiamond)
	for _, id := range []string{
		"minecraft:story/root", "minecraft:story/mine_stone", "minecraft:story/upgrade_tools",
		"minecraft:story/smelt_iron", "minecraft:story/iron_tools", "minecraft:story/mine_diamond",
	} {
		if !client.advancements[id] {
			t.Errorf("vanilla item criterion did not unlock %s; state=%v", id, client.advancements)
		}
	}

	wantParents := map[string]string{
		"minecraft:story/mine_stone":           "minecraft:story/root",
		"minecraft:story/upgrade_tools":        "minecraft:story/mine_stone",
		"minecraft:story/smelt_iron":           "minecraft:story/upgrade_tools",
		"minecraft:story/iron_tools":           "minecraft:story/smelt_iron",
		"minecraft:story/mine_diamond":         "minecraft:story/iron_tools",
		"minecraft:story/lava_bucket":          "minecraft:story/smelt_iron",
		"minecraft:story/obtain_armor":         "minecraft:story/smelt_iron",
		"minecraft:story/enchant_item":         "minecraft:story/mine_diamond",
		"minecraft:story/form_obsidian":        "minecraft:story/lava_bucket",
		"minecraft:story/deflect_arrow":        "minecraft:story/obtain_armor",
		"minecraft:story/shiny_gear":           "minecraft:story/mine_diamond",
		"minecraft:story/enter_the_nether":     "minecraft:story/form_obsidian",
		"minecraft:story/cure_zombie_villager": "minecraft:story/enter_the_nether",
		"minecraft:story/follow_ender_eye":     "minecraft:story/enter_the_nether",
		"minecraft:story/enter_the_end":        "minecraft:story/follow_ender_eye",
	}
	nodes := make(map[string]render.AdvancementNode)
	for _, node := range client.advancementNodes() {
		nodes[node.ID] = node
	}
	for id, parent := range wantParents {
		if node, ok := nodes[id]; !ok || node.ParentID != parent {
			t.Errorf("story advancement %s=%+v exists=%v, want child of %s", id, node, ok, parent)
		}
	}
	for _, staleID := range []string{"minecraft:story/mine_wood", "minecraft:story/craft_planks", "minecraft:story/build_workbench", "minecraft:story/time_to_mine"} {
		if _, exists := nodes[staleID]; exists {
			t.Errorf("obsolete advancement %s is present in the 26.3 story tree", staleID)
		}
	}
}

func TestObsidianAndLavaBucketAdvancementsFollowObtainedItems(t *testing.T) {
	client := &Client{advancements: make(map[string]bool)}
	client.recordObtainedItem(inventory.ItemObsidian)
	client.recordObtainedItem(inventory.ItemLavaBucket)

	want := map[string]bool{
		"minecraft:story/form_obsidian": true,
		"minecraft:story/lava_bucket":   true,
	}
	for id := range want {
		if !client.advancements[id] {
			t.Errorf("obtaining the required item did not unlock %s", id)
		}
	}
	nodes := make(map[string]render.AdvancementNode)
	for _, node := range client.advancementNodes() {
		nodes[node.ID] = node
	}
	for id := range want {
		node, exists := nodes[id]
		if !exists || !node.Unlocked {
			t.Errorf("advancement screen node %s missing or locked: %+v", id, node)
		}
	}
}

func TestEnteringNetherUnlocksStoryAndDimensionAdvancements(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("nether-advancement", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	client := &Client{
		engine:       engine,
		player:       player,
		camera:       &render.Camera{},
		advancements: make(map[string]bool),
	}
	client.SwitchDimension(gen.DimensionNether)

	for _, id := range []string{"minecraft:story/enter_the_nether", "minecraft:nether/root"} {
		if !client.advancements[id] {
			t.Errorf("entering the Nether did not unlock %s", id)
		}
	}
	nodes := make(map[string]render.AdvancementNode)
	for _, node := range client.advancementNodes() {
		nodes[node.ID] = node
	}
	if node, exists := nodes["minecraft:story/enter_the_nether"]; !exists || !node.Unlocked {
		t.Errorf("story advancement node is missing or locked: %+v", node)
	}
}

func TestEnteringEndUnlocksRootButNotDragonAdvancement(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("end-root-advancement", [16]byte{}, sim.Vec3{X: .5, Y: 64, Z: .5})
	client := &Client{engine: engine, player: player, camera: &render.Camera{}, advancements: make(map[string]bool)}
	client.SwitchDimension(gen.DimensionEnd)
	if !client.advancements["minecraft:story/enter_the_end"] || !client.advancements["minecraft:end/root"] {
		t.Fatalf("End entry advancements=%v, want story and End root", client.advancements)
	}
	if client.advancements["minecraft:end/kill_dragon"] {
		t.Fatal("entering the End incorrectly unlocked killing the dragon")
	}
	nodes := make(map[string]render.AdvancementNode)
	for _, node := range client.advancementNodes() {
		nodes[node.ID] = node
	}
	root, rootExists := nodes["minecraft:end/root"]
	dragon, dragonExists := nodes["minecraft:end/kill_dragon"]
	if !rootExists || root.ParentID != "" || !root.Unlocked {
		t.Errorf("End root node=%+v exists=%v", root, rootExists)
	}
	if !dragonExists || dragon.ParentID != "minecraft:end/root" || dragon.Unlocked {
		t.Errorf("End dragon node=%+v exists=%v", dragon, dragonExists)
	}
}

func TestKillingEnderDragonWithPlayerAttackUnlocksAdvancement(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("dragon-advancement", [16]byte{}, sim.Vec3{})
	player.Inventory = inventory.NewPlayerInventory()
	engine.CurrentDimension = 2
	engine.EnderDragon = &sim.EnderDragon{
		Position: sim.Vec3{Z: 2}, Health: 2, MaxHealth: 200, IsAlive: true,
	}
	client := &Client{
		engine: engine, player: player, camera: render.NewCamera(0, 0, 0),
		advancements: make(map[string]bool),
	}

	if !client.AttackMob() {
		t.Fatal("player attack did not hit the Ender Dragon")
	}
	if client.advancements["minecraft:end/kill_dragon"] {
		t.Fatal("nonlethal dragon hit unlocked kill_dragon")
	}

	// A second ordinary fist hit is lethal after reducing the fixture's health.
	engine.EnderDragon.Health = 1
	if !client.AttackMob() {
		t.Fatal("lethal player attack did not hit the Ender Dragon")
	}
	for _, id := range []string{"minecraft:end/root", "minecraft:end/kill_dragon"} {
		if !client.advancements[id] {
			t.Errorf("lethal dragon attack did not unlock %s", id)
		}
	}
}

func TestPowderSnowWithLeatherBootsUnlocksAdventureAdvancement(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("powder-snow-advancement", [16]byte{}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	engine.SetBlock(8, 64, 8, inventory.ItemPowderSnow)
	player.OnGround = true
	client := &Client{engine: engine, player: player, isLocal: true, advancements: make(map[string]bool)}

	client.recordPowderSnowBootsAdvancement()
	if client.advancements["minecraft:adventure/walk_on_powder_snow_with_leather_boots"] {
		t.Fatal("powder snow advancement unlocked without leather boots")
	}
	player.Inventory.Armor[0] = inventory.ItemStack{ItemID: inventory.ItemLeatherBoots, Count: 1}
	client.recordPowderSnowBootsAdvancement()
	if !client.advancements["minecraft:adventure/root"] || !client.advancements["minecraft:adventure/walk_on_powder_snow_with_leather_boots"] {
		t.Fatalf("grounded leather-boot player on powder snow did not unlock advancement: %v", client.advancements)
	}

	unsupported := sim.NewEngine()
	other := unsupported.AddPlayer("not-powder-snow", [16]byte{}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	other.OnGround = true
	other.Inventory.Armor[0] = inventory.ItemStack{ItemID: inventory.ItemLeatherBoots, Count: 1}
	otherClient := &Client{engine: unsupported, player: other, isLocal: true, advancements: make(map[string]bool)}
	otherClient.recordPowderSnowBootsAdvancement()
	if len(otherClient.advancements) != 0 {
		t.Fatalf("leather boots on ordinary ground unlocked an advancement: %v", otherClient.advancements)
	}
}

func TestObtainingCryingObsidianUnlocksNetherAdvancement(t *testing.T) {
	cryingObsidian, ok := inventory.ExtendedBlockByName("minecraft:crying_obsidian")
	if !ok {
		t.Fatal("crying obsidian is missing from the block registry")
	}
	client := &Client{advancements: make(map[string]bool)}
	client.recordObtainedItem(cryingObsidian.RuntimeID)
	if !client.advancements["minecraft:nether/obtain_crying_obsidian"] {
		t.Fatalf("obtaining crying obsidian did not unlock its advancement: %v", client.advancements)
	}
}

func TestWindChargeUpliftUnlocksWhoNeedsRockets(t *testing.T) {
	engine := sim.NewEngine()
	engine.SetWorldTime(18000)
	engine.SetBlock(0, 65, 1, inventory.ItemStone)
	player := engine.AddPlayer("wind-charge-advancement", [16]byte{}, sim.Vec3{Y: 64})
	client := &Client{engine: engine, player: player, isLocal: true, advancements: make(map[string]bool)}
	if engine.SpawnWindChargeProjectile(player.ID, sim.Vec3{Y: 65}, sim.Vec3{Z: 2}) == nil {
		t.Fatal("wind charge projectile did not spawn")
	}
	engine.Tick()
	client.processLocalWorldEvents()
	if !client.windChargeLaunchActive {
		t.Fatal("local wind charge burst did not start uplift tracking")
	}
	startY := client.windChargeLaunchStartY
	player.Position.Y = startY + windChargeAdvancementHeight - 0.01
	client.recordWindChargeLaunchProgress()
	if client.advancements["minecraft:adventure/who_needs_rockets"] {
		t.Fatal("wind-charge uplift below eight blocks unlocked the advancement")
	}
	player.Position.Y = startY + windChargeAdvancementHeight
	client.recordWindChargeLaunchProgress()
	if !client.advancements["minecraft:adventure/who_needs_rockets"] || client.windChargeLaunchActive {
		t.Fatalf("eight-block wind-charge uplift did not unlock and finish tracking: advancements=%v active=%t", client.advancements, client.windChargeLaunchActive)
	}
}

func TestWindChargeUpliftTrackingExpires(t *testing.T) {
	player := &sim.PlayerEntity{Position: sim.Vec3{Y: 72}}
	client := &Client{
		player: player, isLocal: true, advancements: make(map[string]bool),
		windChargeLaunchActive: true, windChargeLaunchStartY: 64,
		windChargeLaunchPeakY: 64, windChargeLaunchStarted: time.Now().Add(-windChargeAdvancementWindow - time.Second),
	}
	client.recordWindChargeLaunchProgress()
	if client.advancements["minecraft:adventure/who_needs_rockets"] || client.windChargeLaunchActive {
		t.Fatalf("expired uplift tracking unlocked advancement or remained active: advancements=%v active=%t", client.advancements, client.windChargeLaunchActive)
	}
}

func TestSleepingInVanillaBedUnlocksAdventureAdvancement(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("sleep-advancement", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	foot := world.BlockPos{X: 10, Y: 64, Z: 10}
	bedID := inventory.FirstColoredBedItem
	footState := inventory.BedBlockState(bedID, 0, false)
	dx, dz, headState, ok := inventory.BedOtherHalf(footState)
	if !ok {
		t.Fatal("could not derive paired bed state")
	}
	engine.SetBlock(foot.X, foot.Y, foot.Z, footState)
	engine.SetBlock(foot.X+dx, foot.Y, foot.Z+dz, headState)
	engine.SetBlock(foot.X+1, foot.Y-1, foot.Z, inventory.ItemStone)
	client := &Client{
		engine: engine, player: player, isLocal: true, hasTarget: true,
		targetedPos: foot, advancements: make(map[string]bool),
	}

	engine.SetWorldTime(6000)
	client.UpdateRightClick(true, 0.05)
	if client.advancements["minecraft:adventure/sleep_in_bed"] {
		t.Fatal("using a bed during the day unlocked sleep_in_bed")
	}

	engine.SetWorldTime(18000)
	client.placeCooldown = 0
	client.UpdateRightClick(true, 0.05)
	for _, id := range []string{"minecraft:adventure/root", "minecraft:adventure/sleep_in_bed"} {
		if !client.advancements[id] {
			t.Errorf("successful vanilla bed sleep did not unlock %s", id)
		}
	}
	nodes := make(map[string]render.AdvancementNode)
	for _, node := range client.advancementNodes() {
		nodes[node.ID] = node
	}
	for _, id := range []string{"minecraft:adventure/root", "minecraft:adventure/sleep_in_bed"} {
		if node, exists := nodes[id]; !exists || !node.Unlocked {
			t.Errorf("advancement screen node %s missing or locked: %+v", id, node)
		}
	}
}

func TestStrawBedSleepDoesNotUnlockVanillaSleepAdvancement(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("straw-sleep-advancement", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	foot := world.BlockPos{X: 10, Y: 64, Z: 10}
	footState := inventory.StrawBedBlockState(inventory.ItemStrawBed, 0, false)
	dx, dz, headState, ok := inventory.StrawBedOtherHalf(footState)
	if !ok {
		t.Fatal("could not derive paired straw bed state")
	}
	engine.SetBlock(foot.X, foot.Y, foot.Z, footState)
	engine.SetBlock(foot.X+dx, foot.Y, foot.Z+dz, headState)
	engine.SetBlock(foot.X+1, foot.Y-1, foot.Z, inventory.ItemStone)
	engine.SetWorldTime(18000)
	client := &Client{
		engine: engine, player: player, isLocal: true, hasTarget: true,
		targetedPos: foot, advancements: make(map[string]bool),
	}

	client.UpdateRightClick(true, 0.05)
	if client.advancements["minecraft:adventure/sleep_in_bed"] || client.advancements["minecraft:adventure/root"] {
		t.Fatal("custom straw bed incorrectly unlocked vanilla adventure advancements")
	}
}

func TestDeflectArrowAdvancementRequiresBlockingSkeletonArrow(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("arrow-advancement", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	player.Inventory.Offhand = inventory.ItemStack{ItemID: inventory.ItemShield, Count: 1}
	engine.SetPlayerShieldBlocking(player.ID, true)
	client := &Client{isLocal: true, engine: engine, player: player, advancements: make(map[string]bool)}

	engine.DamagePlayerFrom(player.ID, 4, "skeleton_arrow", sim.Vec3{X: 0.5, Y: 64, Z: 2.5})
	client.processLocalWorldEvents()
	if !client.advancements["minecraft:story/deflect_arrow"] {
		t.Fatal("blocking a skeleton arrow with a shield did not unlock deflect_arrow")
	}

	otherEngine := sim.NewEngine()
	otherPlayer := otherEngine.AddPlayer("melee-advancement", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	otherPlayer.Inventory.Offhand = inventory.ItemStack{ItemID: inventory.ItemShield, Count: 1}
	otherEngine.SetPlayerShieldBlocking(otherPlayer.ID, true)
	otherClient := &Client{isLocal: true, engine: otherEngine, player: otherPlayer, advancements: make(map[string]bool)}
	otherEngine.DamagePlayerFrom(otherPlayer.ID, 3, "zombie", sim.Vec3{X: 0.5, Y: 64, Z: 2.5})
	otherClient.processLocalWorldEvents()
	if otherClient.advancements["minecraft:story/deflect_arrow"] {
		t.Fatal("blocking melee damage incorrectly unlocked deflect_arrow")
	}
}

func TestTotemUseUnlocksPostmortalForLocalPlayerOnly(t *testing.T) {
	t.Run("local player", func(t *testing.T) {
		engine := sim.NewEngine()
		player := engine.AddPlayer("local-totem", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
		player.Health = 1
		player.Inventory.Offhand = inventory.ItemStack{ItemID: inventory.ItemTotemOfUndying, Count: 1}
		client := &Client{isLocal: true, engine: engine, player: player, advancements: make(map[string]bool)}

		engine.DamagePlayer(player.ID, 100, "fall")
		client.processLocalWorldEvents()
		if !client.advancements["minecraft:adventure/totem_of_undying"] {
			t.Fatal("using a totem did not unlock Postmortal")
		}
		found := false
		for _, node := range client.advancementNodes() {
			if node.ID == "minecraft:adventure/totem_of_undying" {
				found = true
				if !node.Unlocked || node.ParentID != "minecraft:adventure/kill_a_mob" {
					t.Errorf("Postmortal node = %+v, want unlocked child of Kill a Mob", node)
				}
			}
		}
		if !found {
			t.Fatal("Postmortal is missing from the adventure tab")
		}
	})

	t.Run("other player", func(t *testing.T) {
		engine := sim.NewEngine()
		local := engine.AddPlayer("local", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
		remote := engine.AddPlayer("remote-totem", [16]byte{}, sim.Vec3{X: 2.5, Y: 64, Z: 0.5})
		remote.Health = 1
		remote.Inventory.Offhand = inventory.ItemStack{ItemID: inventory.ItemTotemOfUndying, Count: 1}
		client := &Client{isLocal: true, engine: engine, player: local, advancements: make(map[string]bool)}

		engine.DamagePlayer(remote.ID, 100, "fall")
		client.processLocalWorldEvents()
		if client.advancements["minecraft:adventure/totem_of_undying"] {
			t.Fatal("another player's totem use unlocked the local advancement")
		}
	})
}

func TestThrownTridentUnlocksAdvancementOnlyForThrower(t *testing.T) {
	newHit := func() (*sim.Engine, *sim.PlayerEntity) {
		engine := sim.NewEngine()
		player := engine.AddPlayer("trident-advancement", [16]byte{44}, sim.Vec3{X: .5, Y: 64, Z: .5})
		engine.SpawnMob(sim.MobZombie, sim.Vec3{Y: 64, Z: 3})
		engine.SpawnTridentProjectile(player.ID, inventory.ItemStack{ItemID: inventory.ItemTrident, Count: 1}, sim.Vec3{Y: 65}, sim.Vec3{Z: 3}, true)
		engine.Tick()
		return engine, player
	}

	engine, player := newHit()
	client := &Client{isLocal: true, engine: engine, player: player, advancements: make(map[string]bool)}
	client.processLocalWorldEvents()
	if !client.advancements["minecraft:adventure/throw_trident"] {
		t.Fatal("hitting a mob with a trident did not unlock throw_trident")
	}
	found := false
	for _, node := range client.advancementNodes() {
		if node.ID == "minecraft:adventure/throw_trident" {
			found = true
			if node.ParentID != "minecraft:adventure/kill_a_mob" || !node.Unlocked {
				t.Errorf("throw_trident node=%+v", node)
			}
		}
	}
	if !found {
		t.Fatal("throw_trident is absent from the advancement tree")
	}

	engine, player = newHit()
	other := &Client{isLocal: true, engine: engine, player: &sim.PlayerEntity{ID: player.ID + 1}, advancements: make(map[string]bool)}
	other.processLocalWorldEvents()
	if other.advancements["minecraft:adventure/throw_trident"] {
		t.Fatal("a different player's trident hit unlocked throw_trident")
	}
}

func TestAdvancementCatalogHasComplete26_4Trees(t *testing.T) {
	nodes := (&Client{advancements: make(map[string]bool)}).advancementNodes()
	wantCounts := map[string]int{"story": 16, "nether": 23, "end": 9, "adventure": 48, "husbandry": 31}
	counts := make(map[string]int, len(wantCounts))
	seen := make(map[string]bool, len(nodes))
	for _, node := range nodes {
		if seen[node.ID] {
			t.Errorf("duplicate advancement ID %q", node.ID)
		}
		seen[node.ID] = true
		counts[node.TabID]++
		if node.Title == "" || node.Description == "" || (node.IconItemID == 0 && node.IconTexture == "") {
			t.Errorf("incomplete advancement catalog entry: %+v", node)
		}
	}
	for tab, want := range wantCounts {
		if counts[tab] != want {
			t.Errorf("26.4 %s advancement count=%d, want %d", tab, counts[tab], want)
		}
	}
	for _, node := range nodes {
		if node.ParentID != "" && !seen[node.ParentID] {
			t.Errorf("advancement %s references missing parent %s", node.ID, node.ParentID)
		}
	}
}

func TestAdvancementCatalogIconsResolveToTheirItem(t *testing.T) {
	var entries []advancementCatalogEntry
	if err := json.Unmarshal(advancementCatalogJSON, &entries); err != nil {
		t.Fatal(err)
	}
	nodes := (&Client{}).advancementNodes()
	var missing []string
	for _, entry := range entries {
		node := advancementNodeByID(nodes, entry.ID)
		if _, ok := inventory.ItemIDByRegistryName(entry.Icon); ok {
			if node.IconItemID == 0 {
				missing = append(missing, entry.ID+" lost item icon "+entry.Icon)
			}
			continue
		}
		texture := strings.TrimPrefix(entry.Icon, "minecraft:")
		if node.IconTexture != texture {
			missing = append(missing, entry.ID+" -> "+entry.Icon)
			continue
		}
		if _, ok := render.GetOfficialTexture("item", node.IconTexture); !ok {
			missing = append(missing, entry.ID+" missing texture "+node.IconTexture)
		}
	}
	if len(missing) != 0 {
		t.Fatalf("advancement icons did not resolve to their vanilla item or texture: %s", strings.Join(missing, ", "))
	}
}

func TestAllPotionsAdvancementRequiresAllSeventeenEffects(t *testing.T) {
	client := &Client{advancements: make(map[string]bool)}
	client.player = &sim.PlayerEntity{}
	for index, id := range allPotionAdvancementEffects[:len(allPotionAdvancementEffects)-1] {
		client.player.ActiveEffects[index] = world.PlayerStatusEffect{ID: id, DurationTicks: 100}
	}
	client.player.EffectCount = len(allPotionAdvancementEffects) - 1
	client.recordAllPotionsAdvancement()
	if client.advancements["minecraft:nether/all_potions"] {
		t.Fatal("advancement unlocked without all 17 effects")
	}
	last := len(allPotionAdvancementEffects) - 1
	client.player.ActiveEffects[last] = world.PlayerStatusEffect{ID: allPotionAdvancementEffects[last], DurationTicks: 100}
	client.player.EffectCount++
	client.recordAllPotionsAdvancement()
	if !client.advancements["minecraft:nether/all_potions"] {
		t.Fatal("advancement did not unlock with all 17 effects")
	}
}

func TestMonsterHunterAdvancementOnlyTriggersForHostileMobs(t *testing.T) {
	for _, mobType := range []sim.MobType{
		sim.MobZombie, sim.MobSkeleton, sim.MobCreeper, sim.MobEnderman,
		sim.MobSpider, sim.MobSilverfish, sim.MobStray, sim.MobHusk,
		sim.MobZombieVillager, sim.MobCaveSpider,
	} {
		client := &Client{advancements: make(map[string]bool)}
		client.recordKilledMob(mobType)
		if !client.advancements["minecraft:adventure/kill_a_mob"] {
			t.Errorf("supported mob type %v did not unlock kill_a_mob", mobType)
		}
		if !client.advancements["minecraft:adventure/root"] {
			t.Errorf("hostile mob type %v did not unlock adventure root", mobType)
		}
	}

	for _, mobType := range []sim.MobType{sim.MobCow, sim.MobPig, sim.MobSheep, sim.MobChicken, sim.MobRabbit, sim.MobBat, sim.MobTurtle} {
		client := &Client{advancements: make(map[string]bool)}
		client.recordKilledMob(mobType)
		if client.advancements["minecraft:adventure/kill_a_mob"] {
			t.Errorf("passive mob type %v incorrectly unlocked kill_a_mob", mobType)
		}
		if !client.advancements["minecraft:adventure/root"] {
			t.Errorf("passive mob type %v did not unlock adventure root", mobType)
		}
	}

	for _, mobType := range []sim.MobType{sim.MobType(-1), sim.MobType(sim.MobBee + 1)} {
		client := &Client{advancements: make(map[string]bool)}
		client.recordKilledMob(mobType)
		if client.advancements["minecraft:adventure/root"] || client.advancements["minecraft:adventure/kill_a_mob"] {
			t.Errorf("unsupported mob type %v incorrectly unlocked an adventure advancement", mobType)
		}
	}
}

func TestSculkCatalystKillAdvancementUsesDeathLocation(t *testing.T) {
	engine := sim.NewEngine()
	engine.SetBlock(0, 64, 0, inventory.ItemSculkCatalyst)
	client := &Client{engine: engine, advancements: make(map[string]bool)}
	client.recordKilledMobAt(sim.MobCow, sim.Vec3{X: 0.5, Y: 64.5, Z: 0.5})
	if !client.advancements["minecraft:adventure/kill_mob_near_sculk_catalyst"] {
		t.Fatal("killing a mob at the catalyst did not unlock It Spreads")
	}
	if !client.advancements["minecraft:adventure/root"] {
		t.Fatal("catalyst kill did not unlock the adventure root")
	}

	outside := &Client{engine: engine, advancements: make(map[string]bool)}
	outside.recordKilledMobAt(sim.MobCow, sim.Vec3{X: 9, Y: 64.5, Z: 0.5})
	if outside.advancements["minecraft:adventure/kill_mob_near_sculk_catalyst"] {
		t.Fatal("distant mob kill unlocked It Spreads")
	}
}

func TestProjectileKillsNearSculkCatalystUnlockAdvancement(t *testing.T) {
	for _, projectile := range []string{"trident", "ice ball", "arrow"} {
		t.Run(projectile, func(t *testing.T) {
			engine := sim.NewEngine()
			engine.SetBlock(0, 64, 0, inventory.ItemSculkCatalyst)
			player := engine.AddPlayer("catalyst hunter", [16]byte{}, sim.Vec3{Y: 64})
			mob := engine.SpawnMob(sim.MobZombie, sim.Vec3{Y: 64, Z: 3})
			mob.Health = 8
			if projectile == "trident" {
				engine.SpawnTridentProjectile(player.ID, inventory.ItemStack{ItemID: inventory.ItemTrident, Count: 1}, sim.Vec3{Y: 65}, sim.Vec3{Z: 3}, true)
			} else if projectile == "ice ball" {
				mob.Health = 1
				engine.SpawnIceBallProjectile(player.ID, sim.Vec3{Y: 65}, sim.Vec3{Z: 3})
			} else {
				mob.Health = 1
				engine.SpawnArrowProjectile(player.ID, sim.Vec3{Y: 65}, sim.Vec3{Z: 3}, true)
			}
			client := &Client{isLocal: true, engine: engine, player: player, advancements: make(map[string]bool)}
			engine.Tick()
			client.processLocalWorldEvents()
			if !client.advancements["minecraft:adventure/kill_mob_near_sculk_catalyst"] {
				t.Fatalf("%s kill did not unlock It Spreads: %v", projectile, client.advancements)
			}
		})
	}
}

func TestHoneyBlockSlideUnlocksAdvancementFromRealMovement(t *testing.T) {
	engine := sim.NewEngine()
	engine.SetBlock(9, 65, 8, inventory.ItemHoneyBlock)
	player := engine.AddPlayer("honey slider", [16]byte{}, sim.Vec3{X: 8.7, Y: 65, Z: 8.5})
	client := &Client{isLocal: true, engine: engine, player: player, advancements: make(map[string]bool)}
	engine.MovePlayerRelative(player.ID, sim.Vec3{Y: -1}, 0, 0)
	client.processLocalWorldEvents()
	if !client.advancements["minecraft:adventure/honey_block_slide"] {
		t.Fatal("sliding down a honey-block wall did not unlock Sticky Situation")
	}
	client.advancements = make(map[string]bool)
	engine.MovePlayerRelative(player.ID, sim.Vec3{X: 1}, 0, 0)
	client.processLocalWorldEvents()
	if client.advancements["minecraft:adventure/honey_block_slide"] {
		t.Fatal("ordinary movement away from honey unlocked Sticky Situation")
	}
}

func TestPlantSeedAdvancementIsRecorded(t *testing.T) {
	client := &Client{advancements: make(map[string]bool)}
	client.recordCropPlanted(inventory.ItemWheatSeeds)
	if !client.advancements["minecraft:husbandry/plant_seed"] {
		t.Fatal("successful crop planting did not unlock plant_seed")
	}
	if client.advancements["minecraft:husbandry/plant_any_sniffer_seed"] {
		t.Fatal("ordinary crop planting unlocked plant_any_sniffer_seed")
	}
}

func TestPlantSnifferSeedAdvancementRequiresSnifferSeed(t *testing.T) {
	for _, itemID := range []int32{inventory.ItemTorchflowerSeeds, inventory.ItemPitcherPod} {
		client := &Client{advancements: make(map[string]bool)}
		client.recordCropPlanted(itemID)
		if !client.advancements["minecraft:husbandry/plant_seed"] || !client.advancements["minecraft:husbandry/plant_any_sniffer_seed"] {
			t.Errorf("planting sniffer seed %d did not unlock both seed advancements: %v", itemID, client.advancements)
		}
	}
}

func TestBalancedDietRequiresVanillasExactFoodSet(t *testing.T) {
	foodIDs := balancedDietFoodIDs()
	if len(foodIDs) != 40 {
		t.Fatalf("balanced-diet food count = %d, want vanilla's 40", len(foodIDs))
	}
	client := &Client{advancements: make(map[string]bool)}
	seen := make(map[int32]bool, len(foodIDs))
	for index, itemID := range foodIDs {
		if seen[itemID] {
			t.Fatalf("balanced-diet food %d is listed more than once", itemID)
		}
		seen[itemID] = true
		client.recordFoodEaten(itemID)
		if index < len(foodIDs)-1 && client.advancements["minecraft:husbandry/balanced_diet"] {
			t.Fatalf("balanced_diet unlocked after %d of %d required foods", index+1, len(foodIDs))
		}
	}
	if !client.advancements["minecraft:husbandry/balanced_diet"] {
		t.Fatal("eating every implemented edible item did not unlock balanced_diet")
	}
	for _, itemID := range foodIDs {
		if !client.advancements[balancedDietCriterionID(itemID)] {
			t.Errorf("criterion for food item %d was not retained", itemID)
		}
	}
	savedIDs := make(map[string]bool)
	for _, id := range client.advancementIDs() {
		savedIDs[id] = true
	}
	for _, itemID := range foodIDs {
		if !savedIDs[balancedDietCriterionID(itemID)] {
			t.Errorf("criterion for food item %d is missing from the save snapshot", itemID)
		}
	}
	if !seen[inventory.ItemSuspiciousStew] {
		t.Fatal("vanilla suspicious stew criterion is missing")
	}
}

func TestBalancedDietPartialCriteriaPersistAcrossReload(t *testing.T) {
	worldDir := t.TempDir()
	foodIDs := balancedDietFoodIDs()
	first := &Client{currentWorldDir: worldDir, advancements: make(map[string]bool)}
	first.recordFoodEaten(foodIDs[0])
	first.recordFoodEaten(foodIDs[1])

	reloaded := &Client{currentWorldDir: worldDir, advancements: make(map[string]bool)}
	if err := reloaded.loadAdvancements(); err != nil {
		t.Fatalf("load advancement progress: %v", err)
	}
	for _, itemID := range foodIDs[:2] {
		if !reloaded.advancements[balancedDietCriterionID(itemID)] {
			t.Errorf("balanced-diet criterion for item %d was not retained across reload", itemID)
		}
	}
	for _, itemID := range foodIDs[2:] {
		reloaded.recordFoodEaten(itemID)
	}
	if !reloaded.advancements["minecraft:husbandry/balanced_diet"] {
		t.Fatal("resuming the saved partial criteria did not complete balanced_diet")
	}
}

func TestHusbandryRootTracksConsumablesButBalancedDietIgnoresNonFoods(t *testing.T) {
	client := &Client{advancements: make(map[string]bool)}
	client.recordFoodEaten(inventory.ItemMilkBucket)
	client.recordFoodEaten(inventory.ItemGoldenDandelion)
	client.recordFoodEaten(inventory.ItemHoneycomb)
	if !client.advancements["minecraft:husbandry/root"] {
		t.Fatal("consuming milk did not unlock the husbandry root")
	}
	if client.advancements["minecraft:husbandry/balanced_diet"] {
		t.Fatal("milk or golden dandelion incorrectly counted toward balanced_diet")
	}
	if len(client.advancements) != 1 {
		t.Fatalf("unexpected advancement state after non-balanced consumables: %v", client.advancements)
	}
	cake := &Client{advancements: make(map[string]bool)}
	cake.recordFoodEaten(inventory.ItemCake)
	if len(cake.advancements) != 0 {
		t.Fatalf("cake should not unlock the husbandry root: %v", cake.advancements)
	}
	food := &Client{advancements: make(map[string]bool)}
	food.recordFoodEaten(inventory.ItemApple)
	if !food.advancements["minecraft:husbandry/root"] || food.advancements["minecraft:husbandry/balanced_diet"] {
		t.Fatalf("ordinary food advancement state=%v, want only husbandry root", food.advancements)
	}
}

func TestObtainArmorAdvancementRequiresIronArmor(t *testing.T) {
	for _, itemID := range []int32{
		inventory.ItemIronHelmet,
		inventory.ItemIronChestplate,
		inventory.ItemIronLeggings,
		inventory.ItemIronBoots,
	} {
		client := &Client{advancements: make(map[string]bool)}
		client.recordObtainedItem(itemID)
		if !client.advancements["minecraft:story/obtain_armor"] {
			t.Errorf("iron armor item %d did not unlock obtain_armor", itemID)
		}
	}
	for _, itemID := range []int32{
		inventory.ItemLeatherHelmet,
		302, // chainmail armor
		inventory.ItemCopperChestplate,
		inventory.ItemNetheriteHelmet,
		inventory.ItemTurtleHelmet,
		inventory.ItemDiamondHelmet,
	} {
		client := &Client{advancements: make(map[string]bool)}
		client.recordObtainedItem(itemID)
		if client.advancements["minecraft:story/obtain_armor"] {
			t.Errorf("non-iron armor item %d incorrectly unlocked obtain_armor", itemID)
		}
	}
}

func TestDiamondArmorUnlocksShinyGearButOtherArmorDoesNot(t *testing.T) {
	for _, itemID := range []int32{
		inventory.ItemDiamondHelmet,
		inventory.ItemDiamondChestplate,
		inventory.ItemDiamondLeggings,
		inventory.ItemDiamondBoots,
	} {
		client := &Client{advancements: make(map[string]bool)}
		client.recordObtainedItem(itemID)
		if client.advancements["minecraft:story/obtain_armor"] || !client.advancements["minecraft:story/shiny_gear"] {
			t.Errorf("diamond armor item %d advancement state=%v, want shiny_gear only", itemID, client.advancements)
		}
	}
	client := &Client{advancements: make(map[string]bool)}
	client.recordObtainedItem(inventory.ItemIronHelmet)
	if !client.advancements["minecraft:story/obtain_armor"] {
		t.Fatal("iron armor did not unlock obtain_armor")
	}
	if client.advancements["minecraft:story/shiny_gear"] {
		t.Fatal("iron armor incorrectly unlocked shiny_gear")
	}
	nodeFound := false
	for _, node := range client.advancementNodes() {
		if node.ID == "minecraft:story/shiny_gear" {
			nodeFound = true
			if node.Unlocked {
				t.Fatal("shiny_gear node unlocked in client without diamond armor")
			}
		}
	}
	if !nodeFound {
		t.Fatal("shiny_gear is missing from the story advancement tree")
	}
}

func TestPickupAdvancementUsesLocalPlayerItemEvent(t *testing.T) {
	engine := sim.NewEngine()
	client := &Client{
		isLocal:      true,
		engine:       engine,
		player:       &sim.PlayerEntity{ID: 7},
		advancements: make(map[string]bool),
	}
	engine.Events <- sim.WorldEvent{Type: "item_pickup", PlayerID: 7, BlockID: inventory.ItemCobblestone}
	engine.Events <- sim.WorldEvent{Type: "item_pickup", PlayerID: 8, BlockID: inventory.ItemDiamond}
	client.processLocalWorldEvents()
	if !client.advancements["minecraft:story/mine_stone"] {
		t.Fatal("local player's cobblestone pickup did not unlock mine_stone")
	}
	if client.advancements["minecraft:story/mine_diamond"] {
		t.Fatal("another player's diamond pickup unlocked a local advancement")
	}
}

func TestFurnaceOutputUnlocksAdvancementOnlyWhenCollected(t *testing.T) {
	engine := sim.NewEngine()
	client := &Client{engine: engine, advancements: make(map[string]bool)}
	pos := world.BlockPos{X: 1, Y: 64, Z: 1}
	engine.UpdateFurnace(pos, func(furnace inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
		furnace.OutputSlot = inventory.ItemStack{ItemID: inventory.ItemIronIngot, Count: 1}
		return furnace
	})

	if !client.collectFurnaceOutput(pos) {
		t.Fatal("expected empty cursor to collect furnace output")
	}
	if client.cursorItem.ItemID != inventory.ItemIronIngot || client.cursorItem.Count != 1 {
		t.Fatalf("collected cursor item = %+v, want one iron ingot", client.cursorItem)
	}
	if output := engine.FurnaceSnapshot(pos).OutputSlot; !output.IsEmpty() {
		t.Fatalf("furnace output was not cleared: %+v", output)
	}
	if !client.advancements["minecraft:story/smelt_iron"] {
		t.Fatal("collecting a smelted iron ingot did not unlock smelt_iron")
	}
}

func TestFurnaceOutputBlockedCursorDoesNotUnlockAdvancement(t *testing.T) {
	engine := sim.NewEngine()
	client := &Client{
		engine:       engine,
		cursorItem:   inventory.ItemStack{ItemID: inventory.ItemCoal, Count: 1},
		advancements: make(map[string]bool),
	}
	pos := world.BlockPos{X: 1, Y: 64, Z: 1}
	engine.UpdateFurnace(pos, func(furnace inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
		furnace.OutputSlot = inventory.ItemStack{ItemID: inventory.ItemIronIngot, Count: 1}
		return furnace
	})

	if client.collectFurnaceOutput(pos) {
		t.Fatal("collected furnace output into an incompatible cursor")
	}
	if client.advancements["minecraft:story/smelt_iron"] {
		t.Fatal("smelt_iron unlocked although the output was not collected")
	}
	if output := engine.FurnaceSnapshot(pos).OutputSlot; output.ItemID != inventory.ItemIronIngot || output.Count != 1 {
		t.Fatalf("blocked output was changed: %+v", output)
	}
}

func TestQuickCraftDoesNotConsumeIngredientsWhenOutputCannotFit(t *testing.T) {
	inv := &inventory.PlayerInventory{}
	for index := range inv.Slots {
		inv.Slots[index] = inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 64}
	}
	inv.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemOakPlanks, Count: 10}
	inv.Slots[1] = inventory.ItemStack{ItemID: 280, Count: 10}
	player := &sim.PlayerEntity{Inventory: inv}
	client := &Client{player: player, advancements: make(map[string]bool)}
	before := *inv

	if client.TryQuickCraft(4) {
		t.Fatal("quick craft succeeded although the output could not fit")
	}
	if *inv != before {
		t.Fatal("failed quick craft changed inventory or consumed ingredients")
	}
	if client.advancements["minecraft:story/upgrade_tools"] {
		t.Fatal("failed quick craft unlocked an advancement")
	}
}

func TestQuickCraftStonePickaxeRecordsObtainedItemAdvancement(t *testing.T) {
	inv := &inventory.PlayerInventory{}
	inv.AddItem(inventory.ItemCobblestone, 3)
	inv.AddItem(280, 2)
	client := &Client{
		player:       &sim.PlayerEntity{Inventory: inv},
		advancements: make(map[string]bool),
	}

	if !client.TryQuickCraft(6) {
		t.Fatal("quick craft failed with available ingredients and inventory space")
	}
	if !client.advancements["minecraft:story/upgrade_tools"] {
		t.Fatal("crafting a stone pickaxe did not record upgrade_tools")
	}
	found := false
	for _, stack := range inv.Slots {
		if stack.ItemID == inventory.ItemStonePickaxe && stack.Count > 0 {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("crafted stone pickaxe was not inserted into inventory")
	}
}

func TestArbalisticRequiresFiveDistinctKillsFromOneCrossbowShot(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("arbalistic", [16]byte{90}, sim.Vec3{})
	client := &Client{isLocal: true, engine: engine, player: player, advancements: make(map[string]bool), crossbowShotID: 17}
	for _, mobType := range []sim.MobType{sim.MobZombie, sim.MobSkeleton, sim.MobSpider, sim.MobCreeper} {
		engine.Events <- sim.WorldEvent{Type: "arrow_hit_entity", PlayerID: player.ID, MobType: mobType, Killed: true, ShotID: 17}
	}
	engine.Events <- sim.WorldEvent{Type: "arrow_hit_entity", PlayerID: player.ID, MobType: sim.MobCow, Killed: true, ShotID: 16}
	client.processLocalWorldEvents()
	if client.advancements["minecraft:adventure/arbalistic"] {
		t.Fatal("four kills plus a kill from another shot unlocked Arbalistic")
	}
	engine.Events <- sim.WorldEvent{Type: "arrow_hit_entity", PlayerID: player.ID, MobType: sim.MobCow, Killed: true, ShotID: 17}
	client.processLocalWorldEvents()
	if !client.advancements["minecraft:adventure/arbalistic"] {
		t.Fatal("five distinct kills from one crossbow shot did not unlock Arbalistic")
	}
}

func TestShootArrowAdvancementRequiresOwnedArrowHitButNotAKill(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("archer", [16]byte{91}, sim.Vec3{})
	other := engine.AddPlayer("other archer", [16]byte{92}, sim.Vec3{})
	client := &Client{isLocal: true, engine: engine, player: player, advancements: make(map[string]bool)}

	engine.Events <- sim.WorldEvent{Type: "trident_hit_entity", PlayerID: player.ID, Killed: false}
	engine.Events <- sim.WorldEvent{Type: "arrow_hit_entity", PlayerID: other.ID, Killed: false}
	client.processLocalWorldEvents()
	if client.advancements["minecraft:adventure/shoot_arrow"] {
		t.Fatal("unrelated projectile or another player's arrow unlocked Shoot Arrow")
	}

	engine.Events <- sim.WorldEvent{Type: "arrow_hit_entity", PlayerID: player.ID, MobType: sim.MobCow, Killed: false}
	client.processLocalWorldEvents()
	if !client.advancements["minecraft:adventure/shoot_arrow"] {
		t.Fatal("nonlethal arrow hit by the local player did not unlock Shoot Arrow")
	}
}
