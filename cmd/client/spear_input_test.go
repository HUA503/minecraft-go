package main

import (
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSpearPrimaryActionDoesNotMineBlocks(t *testing.T) {
	engine := sim.NewEngine()
	engine.SetBlock(2, 64, 2, inventory.ItemStone)
	inv := inventory.NewPlayerInventory()
	inv.Slots[inv.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemIronSpear, Count: 1}
	client := &Client{
		player:         &sim.PlayerEntity{Inventory: inv},
		engine:         engine,
		hasTarget:      true,
		targetedPos:    world.BlockPos{X: 2, Y: 64, Z: 2},
		hasMiningBlock: true,
		miningPos:      world.BlockPos{X: 2, Y: 64, Z: 2},
		breakProgress:  0.75,
		isMining:       true,
	}

	client.UpdateMining(true, 1)
	if got := engine.GetBlockIfLoaded(2, 64, 2); got != inventory.ItemStone {
		t.Fatalf("left-click with a spear broke the target block: %d", got)
	}
	if client.hasMiningBlock || client.isMining || client.breakProgress != 0 {
		t.Fatalf("spear left a block-breaking state active: %+v", client)
	}
}

func TestSpearChargeReleaseWithoutCameraClearsState(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[inv.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemIronSpear, Count: 1}
	client := &Client{
		player:             &sim.PlayerEntity{Inventory: inv},
		engine:             sim.NewEngine(),
		isLocal:            true,
		spearChargeItem:    inventory.ItemIronSpear,
		spearChargeStarted: time.Now().Add(-time.Second),
	}
	if !client.updateSpearCharge(false) {
		t.Fatal("spear release was not consumed")
	}
	if client.spearChargeItem != 0 || !client.spearChargeStarted.IsZero() {
		t.Fatalf("release left spear charge active: item=%d started=%v", client.spearChargeItem, client.spearChargeStarted)
	}
}

func TestSpyglassHeldUseConsumesRightClickAndStopsOnRelease(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[inv.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemSpyglass, Count: 1}
	client := &Client{player: &sim.PlayerEntity{Inventory: inv}, isLocal: true}
	if !client.updateSpyglass(true) || !client.isUsingSpyglass {
		t.Fatal("holding right-click with a spyglass did not start scope use")
	}
	if !client.updateSpyglass(false) || client.isUsingSpyglass {
		t.Fatal("releasing right-click did not stop scope use")
	}
	inv.Slots[inv.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 1}
	client.isUsingSpyglass = true
	if client.updateSpyglass(true) || client.isUsingSpyglass {
		t.Fatal("changing away from the spyglass left scope use active")
	}
}

func TestSpyglassFOVOverridesSprintAndRestoresNormalFOV(t *testing.T) {
	if got := targetPlayerFOV(true, true, true, true); got != 7 {
		t.Fatalf("spyglass sprint FOV = %.1f, want 7", got)
	}
	if got := targetPlayerFOV(false, true, true, true); got != 82 {
		t.Fatalf("sprint FOV = %.1f, want 82", got)
	}
	if got := targetPlayerFOV(false, false, false, true); got != 70 {
		t.Fatalf("normal FOV = %.1f, want 70", got)
	}
}

func TestTridentChargeReleaseLaunchesAndWearsRecoverableItem(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[inv.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemTrident, Count: 1}
	engine := sim.NewEngine()
	client := &Client{
		player:            &sim.PlayerEntity{ID: 1, Inventory: inv},
		engine:            engine,
		camera:            render.NewCamera(0, 65, 0),
		isLocal:           true,
		tridentUseItem:    inventory.ItemTrident,
		tridentUseStarted: time.Now().Add(-time.Second),
	}
	if !client.updateTridentUse(false) {
		t.Fatal("trident release was not consumed")
	}
	if got := inv.Slots[inv.SelectedHotbar]; got.Damage != 1 || got.ItemID != inventory.ItemTrident {
		t.Fatalf("thrown trident inventory stack = %+v, want one durability used", got)
	}
	projectiles := engine.GetTridentProjectiles()
	if len(projectiles) != 1 || projectiles[0].Stack.Damage != 1 || projectiles[0].OwnerID != 1 {
		t.Fatalf("launched trident projectile = %+v", projectiles)
	}
}

func TestBowChargeReleaseLaunchesArrowConsumesAmmoAndWearsBow(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[inv.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemBow, Count: 1}
	inv.Slots[inv.SelectedHotbar+1] = inventory.ItemStack{ItemID: inventory.ItemArrow, Count: 2}
	engine := sim.NewEngine()
	client := &Client{player: &sim.PlayerEntity{ID: 1, Inventory: inv}, engine: engine, camera: render.NewCamera(0, 65, 0), isLocal: true, bowUseStarted: time.Now().Add(-time.Second), bowUseItem: inventory.ItemBow}
	if !client.updateBowUse(false) {
		t.Fatal("bow release was not consumed")
	}
	if got := inv.Slots[inv.SelectedHotbar]; got.Damage != 1 {
		t.Fatalf("bow stack = %+v, want one durability used", got)
	}
	if got := inv.Slots[inv.SelectedHotbar+1].Count; got != 1 {
		t.Fatalf("arrow count = %d, want 1", got)
	}
	if got := engine.GetArrowProjectiles(); len(got) != 1 || got[0].OwnerID != 1 {
		t.Fatalf("arrow projectiles = %+v", got)
	}
	if !client.advancements["minecraft:adventure/shoot_arrow"] {
		t.Fatal("firing bow did not unlock shoot arrow advancement")
	}
}

func TestBowNeedsChargeAndArrow(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[inv.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemBow, Count: 1}
	engine := sim.NewEngine()
	client := &Client{player: &sim.PlayerEntity{Inventory: inv}, engine: engine, camera: render.NewCamera(0, 65, 0), isLocal: true, bowUseStarted: time.Now().Add(-20 * time.Millisecond), bowUseItem: inventory.ItemBow}
	if !client.updateBowUse(false) || len(engine.GetArrowProjectiles()) != 0 {
		t.Fatal("unloaded bow should not fire")
	}
	client.bowUseStarted = time.Now().Add(-time.Second)
	client.bowUseItem = inventory.ItemBow
	inv.Slots[inv.SelectedHotbar+1] = inventory.ItemStack{ItemID: inventory.ItemArrow, Count: 1}
	if !client.updateBowUse(false) || len(engine.GetArrowProjectiles()) != 1 {
		t.Fatal("charged bow with an arrow did not fire")
	}
}

func TestCreativeBowFiresWithoutArrow(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[inv.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemBow, Count: 1}
	engine := sim.NewEngine()
	client := &Client{player: &sim.PlayerEntity{ID: 1, Inventory: inv}, engine: engine, camera: render.NewCamera(0, 65, 0), isLocal: true, isCreative: true, bowUseStarted: time.Now().Add(-time.Second), bowUseItem: inventory.ItemBow}
	if !client.updateBowUse(false) || len(engine.GetArrowProjectiles()) != 1 || inv.Slots[inv.SelectedHotbar].Damage != 0 {
		t.Fatal("creative bow did not fire freely without consuming durability")
	}
}

func TestCrossbowLoadsPersistsAndFiresArrow(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[inv.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemCrossbow, Count: 1}
	potionContents := nbt.NewCompound()
	potionContents.Put("potion", &nbt.StringTag{Value: "minecraft:strong_poison"})
	tippedArrow := inventory.ItemStack{ItemID: inventory.ItemTippedArrow, Count: 2, Components: nbt.NewCompound()}
	tippedArrow.Components.Put("minecraft:potion_contents", potionContents)
	inv.Slots[inv.SelectedHotbar+1] = tippedArrow
	engine := sim.NewEngine()
	client := &Client{player: &sim.PlayerEntity{ID: 4, Inventory: inv}, engine: engine, camera: render.NewCamera(0, 65, 0), isLocal: true, advancements: make(map[string]bool)}
	if !client.updateCrossbowUse(true) {
		t.Fatal("crossbow did not start loading")
	}
	client.crossbowUseStarted = time.Now().Add(-2 * time.Second)
	if !client.updateCrossbowUse(false) {
		t.Fatal("crossbow release was not consumed")
	}
	if got := inv.Slots[inv.SelectedHotbar+1].Count; got != 1 {
		t.Fatalf("spectral arrows after loading=%d, want 1", got)
	}
	loaded := inv.Slots[inv.SelectedHotbar].Clone()
	charged := crossbowChargedStack(loaded)
	if charged.ItemID != inventory.ItemTippedArrow || charged.Components == nil || charged.Components.Get("minecraft:potion_contents").(*nbt.CompoundTag).GetString("potion") != "minecraft:strong_poison" {
		t.Fatalf("saved charged projectile lost tipped arrow data: %+v", charged)
	}
	// Firing a restored inventory stack must use the persisted projectile data.
	restored := inventory.NewPlayerInventory()
	restored.Slots = inv.Slots
	client.player.Inventory = restored
	if !client.updateCrossbowUse(true) {
		t.Fatal("loaded crossbow did not fire")
	}
	if crossbowChargedProjectile(restored.Slots[restored.SelectedHotbar]) != 0 {
		t.Fatal("charged state was not cleared after firing")
	}
	if got := engine.GetArrowProjectiles(); len(got) != 1 {
		t.Fatalf("crossbow projectiles=%d, want 1", len(got))
	} else if got[0].Stack.ItemID != inventory.ItemTippedArrow || got[0].Stack.Components.Get("minecraft:potion_contents").(*nbt.CompoundTag).GetString("potion") != "minecraft:strong_poison" {
		t.Fatalf("fired tipped arrow lost potion data: %+v", got[0].Stack)
	}
	if !client.advancements["minecraft:adventure/ol_betsy"] {
		t.Fatal("crossbow shot did not unlock Ol' Betsy")
	}
}

func TestCrossbowMultishotFiresThreeArrowsWithOnlyCenterRecoverable(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	stack := inventory.ItemStack{ItemID: inventory.ItemCrossbow, Count: 1}
	levels := nbt.NewCompound()
	levels.Put("minecraft:multishot", &nbt.IntTag{Value: 1})
	enchantments := nbt.NewCompound()
	enchantments.Put("levels", levels)
	stack.Components = nbt.NewCompound()
	stack.Components.Put("minecraft:enchantments", enchantments)
	setCrossbowChargedProjectile(&stack, inventory.ItemArrow)
	inv.Slots[inv.SelectedHotbar] = stack
	engine := sim.NewEngine()
	client := &Client{player: &sim.PlayerEntity{ID: 7, Inventory: inv}, engine: engine, camera: render.NewCamera(0, 65, 0), isLocal: true}
	if !client.updateCrossbowUse(true) {
		t.Fatal("multishot crossbow was not handled")
	}
	shots := engine.GetArrowProjectiles()
	if len(shots) != 3 {
		t.Fatalf("multishot projectiles=%d, want 3", len(shots))
	}
	recoverable := 0
	for _, shot := range shots {
		if shot.Recoverable {
			recoverable++
		}
	}
	if recoverable != 1 {
		t.Fatalf("recoverable arrows=%d, want only center arrow", recoverable)
	}
}

func TestCrossbowPiercingEnchantReachesProjectile(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	stack := inventory.ItemStack{ItemID: inventory.ItemCrossbow, Count: 1, Components: nbt.NewCompound()}
	levels := nbt.NewCompound()
	levels.Put("minecraft:piercing", &nbt.IntTag{Value: 3})
	enchantments := nbt.NewCompound()
	enchantments.Put("levels", levels)
	stack.Components.Put("minecraft:enchantments", enchantments)
	setCrossbowChargedProjectile(&stack, inventory.ItemArrow)
	inv.Slots[inv.SelectedHotbar] = stack
	engine := sim.NewEngine()
	client := &Client{player: &sim.PlayerEntity{ID: 5, Inventory: inv}, engine: engine, camera: render.NewCamera(0, 65, 0), isLocal: true}
	if !client.updateCrossbowUse(true) {
		t.Fatal("piercing crossbow was not handled")
	}
	shots := engine.GetArrowProjectiles()
	if len(shots) != 1 || shots[0].PiercingLevel != 3 {
		t.Fatalf("crossbow piercing projectile=%+v", shots)
	}
}

func TestTridentReleaseBeforeChargeThresholdDoesNotThrow(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[inv.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemTrident, Count: 1}
	engine := sim.NewEngine()
	client := &Client{
		player:            &sim.PlayerEntity{Inventory: inv},
		engine:            engine,
		camera:            render.NewCamera(0, 65, 0),
		isLocal:           true,
		tridentUseItem:    inventory.ItemTrident,
		tridentUseStarted: time.Now().Add(-100 * time.Millisecond),
	}
	if !client.updateTridentUse(false) || len(engine.GetTridentProjectiles()) != 0 {
		t.Fatal("early trident release launched a projectile")
	}
	if got := inv.Slots[inv.SelectedHotbar]; got.Damage != 0 {
		t.Fatalf("early release damaged trident: %+v", got)
	}
}

func TestWindChargeUseConsumesItemAndAppliesCooldown(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[inv.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemWindCharge, Count: 2}
	engine := sim.NewEngine()
	client := &Client{
		player:  &sim.PlayerEntity{ID: 1, Inventory: inv},
		engine:  engine,
		camera:  render.NewCamera(0, 65, 0),
		isLocal: true,
	}
	if !client.updateWindChargeUse(true) {
		t.Fatal("wind charge right-click was not consumed")
	}
	if got := inv.Slots[inv.SelectedHotbar].Count; got != 1 {
		t.Fatalf("survival inventory has %d charges, want 1 after firing", got)
	}
	if len(engine.GetWindChargeProjectiles()) != 1 {
		t.Fatalf("launched projectiles = %d, want 1", len(engine.GetWindChargeProjectiles()))
	}
	client.updateWindChargeUse(true)
	if len(engine.GetWindChargeProjectiles()) != 1 || inv.Slots[inv.SelectedHotbar].Count != 1 {
		t.Fatal("cooldown allowed a second charge to fire")
	}
}

func TestCreativeWindChargeDoesNotConsumeItem(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[inv.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemWindCharge, Count: 1}
	engine := sim.NewEngine()
	client := &Client{
		player:     &sim.PlayerEntity{ID: 1, Inventory: inv},
		engine:     engine,
		camera:     render.NewCamera(0, 65, 0),
		isLocal:    true,
		isCreative: true,
	}
	if !client.updateWindChargeUse(true) || inv.Slots[inv.SelectedHotbar].Count != 1 || len(engine.GetWindChargeProjectiles()) != 1 {
		t.Fatalf("creative launch failed or consumed charge: stack=%+v projectiles=%d", inv.Slots[inv.SelectedHotbar], len(engine.GetWindChargeProjectiles()))
	}
}

func TestIceBallUseLaunchesAndConsumesWithCooldown(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[inv.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemIceBall, Count: 2}
	engine := sim.NewEngine()
	client := &Client{player: &sim.PlayerEntity{ID: 1, Inventory: inv}, engine: engine, camera: render.NewCamera(0, 65, 0), isLocal: true}
	if !client.updateIceBallUse(true) || inv.Slots[inv.SelectedHotbar].Count != 1 || len(engine.GetIceBallProjectiles()) != 1 {
		t.Fatalf("survival launch stack=%+v projectiles=%+v", inv.Slots[inv.SelectedHotbar], engine.GetIceBallProjectiles())
	}
	if !client.updateIceBallUse(true) || len(engine.GetIceBallProjectiles()) != 1 || inv.Slots[inv.SelectedHotbar].Count != 1 {
		t.Fatal("ice ball cooldown allowed another throw")
	}
}

func TestCreativeIceBallUseKeepsStack(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[inv.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemIceBall, Count: 1}
	engine := sim.NewEngine()
	client := &Client{player: &sim.PlayerEntity{ID: 1, Inventory: inv}, engine: engine, camera: render.NewCamera(0, 65, 0), isLocal: true, isCreative: true}
	if !client.updateIceBallUse(true) || inv.Slots[inv.SelectedHotbar].Count != 1 || len(engine.GetIceBallProjectiles()) != 1 {
		t.Fatalf("creative launch stack=%+v projectiles=%+v", inv.Slots[inv.SelectedHotbar], engine.GetIceBallProjectiles())
	}
}

func TestSplashPotionUseLaunchesBottleAndConsumesOne(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[inv.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemSplashPotion, Count: 2, Components: inventory.PotionStack(inventory.ItemSplashPotion, "minecraft:water").Components}
	engine := sim.NewEngine()
	client := &Client{player: &sim.PlayerEntity{ID: 1, Inventory: inv}, engine: engine, camera: render.NewCamera(0, 65, 0), isLocal: true}
	if !client.updateThrownPotionUse(true) {
		t.Fatal("splash potion right-click was not consumed")
	}
	if inv.Slots[inv.SelectedHotbar].Count != 1 || len(engine.GetSplashPotionProjectiles()) != 1 {
		t.Fatalf("splash launch stack=%+v projectiles=%+v", inv.Slots[inv.SelectedHotbar], engine.GetSplashPotionProjectiles())
	}
	if !client.updateThrownPotionUse(true) || len(engine.GetSplashPotionProjectiles()) != 1 {
		t.Fatal("held right-click bypassed the splash potion cooldown")
	}
}

func TestCreativeSplashPotionUseKeepsBottle(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[inv.SelectedHotbar] = inventory.PotionStack(inventory.ItemSplashPotion, "minecraft:water")
	engine := sim.NewEngine()
	client := &Client{player: &sim.PlayerEntity{ID: 1, Inventory: inv}, engine: engine, camera: render.NewCamera(0, 65, 0), isLocal: true, isCreative: true}
	if !client.updateThrownPotionUse(true) || inv.Slots[inv.SelectedHotbar].ItemID != inventory.ItemSplashPotion || len(engine.GetSplashPotionProjectiles()) != 1 {
		t.Fatalf("creative splash launch stack=%+v projectiles=%+v", inv.Slots[inv.SelectedHotbar], engine.GetSplashPotionProjectiles())
	}
}

func TestLingeringPotionUseLaunchesLingeringBottle(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Slots[inv.SelectedHotbar] = inventory.PotionStack(inventory.ItemLingeringPotion, "minecraft:poison")
	engine := sim.NewEngine()
	client := &Client{player: &sim.PlayerEntity{ID: 1, Inventory: inv}, engine: engine, camera: render.NewCamera(0, 65, 0), isLocal: true}
	if !client.updateThrownPotionUse(true) {
		t.Fatal("lingering potion right-click was not consumed")
	}
	projectiles := engine.GetSplashPotionProjectiles()
	if inv.Slots[inv.SelectedHotbar].ItemID != 0 || len(projectiles) != 1 || projectiles[0].ItemID != inventory.ItemLingeringPotion || projectiles[0].Potion != "minecraft:poison" {
		t.Fatalf("lingering launch stack=%+v projectiles=%+v", inv.Slots[inv.SelectedHotbar], projectiles)
	}
}
