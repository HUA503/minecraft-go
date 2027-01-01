package render

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestGUIHitTestingAndDrawing(t *testing.T) {
	fb := NewFramebuffer(320, 240)
	inv := inventory.NewPlayerInventory()

	// 1. Test Crafting GUI Hit Testing
	// Center of screen
	scale := CalculateGUIScaleFromDimensions(320, 240)
	gw := 176 * scale
	gh := 166 * scale
	gx := 320/2 - gw/2
	gy := 240/2 - gh/2

	// Hit inside hotbar slot 0
	hitHotbar := HitTestCraftingGUI(320, 240, gx+8+2, gy+142+2, false)
	if hitHotbar.Type != SlotInventory || hitHotbar.Index != 0 {
		t.Fatalf("expected hotbar slot 0, got %+v", hitHotbar)
	}

	// Hit inside main inventory slot 9
	hitMain := HitTestCraftingGUI(320, 240, gx+8+2, gy+84+2, false)
	if hitMain.Type != SlotInventory || hitMain.Index != 9 {
		t.Fatalf("expected main slot 9, got %+v", hitMain)
	}

	// Hit inside 2x2 crafting grid slot 0
	hitCraft := HitTestCraftingGUI(320, 240, gx+98+2, gy+18+2, false)
	if hitCraft.Type != SlotCraftGrid || hitCraft.Index != 0 {
		t.Fatalf("expected craft grid slot 0, got %+v", hitCraft)
	}

	// Hit inside 2x2 result slot
	hitRes := HitTestCraftingGUI(320, 240, gx+154+2, gy+36+2, false)
	if hitRes.Type != SlotCraftResult {
		t.Fatalf("expected craft result slot, got %+v", hitRes)
	}
	hitHelmet := HitTestCraftingGUI(320, 240, gx+8+2, gy+8+2, false)
	if hitHelmet.Type != SlotCreativeArmor || hitHelmet.Index != 3 {
		t.Fatalf("expected helmet slot 3, got %+v", hitHelmet)
	}
	hitOffhand := HitTestCraftingGUI(320, 240, gx+77+2, gy+62+2, false)
	if hitOffhand.Type != SlotOffhand {
		t.Fatalf("expected offhand slot, got %+v", hitOffhand)
	}

	// Hit outside
	hitOut := HitTestCraftingGUI(320, 240, 2, 2, false)
	if hitOut.Type != SlotNone {
		t.Fatalf("expected slot none for outside, got %+v", hitOut)
	}

	// 2. Test Furnace GUI Hit Testing
	hitIn := HitTestFurnaceGUI(320, 240, gx+56+2, gy+17+2)
	if hitIn.Type != SlotFurnaceInput {
		t.Fatalf("expected furnace input slot, got %+v", hitIn)
	}
	hitFuel := HitTestFurnaceGUI(320, 240, gx+56+2, gy+53+2)
	if hitFuel.Type != SlotFurnaceFuel {
		t.Fatalf("expected furnace fuel slot, got %+v", hitFuel)
	}
	hitFurnaceOut := HitTestFurnaceGUI(320, 240, gx+116+2, gy+35+2)
	if hitFurnaceOut.Type != SlotFurnaceOutput {
		t.Fatalf("expected furnace output slot, got %+v", hitFurnaceOut)
	}
	if hit := HitTestBrewingStandGUI(320, 240, gx+56+2, gy+51+2); hit.Type != SlotBrewingBottle || hit.Index != 0 {
		t.Fatalf("expected first brewing bottle slot, got %+v", hit)
	}
	if hit := HitTestBrewingStandGUI(320, 240, gx+79+2, gy+17+2); hit.Type != SlotBrewingIngredient {
		t.Fatalf("expected brewing ingredient slot, got %+v", hit)
	}
	if hit := HitTestBrewingStandGUI(320, 240, gx+17+2, gy+17+2); hit.Type != SlotBrewingFuel {
		t.Fatalf("expected brewing fuel slot, got %+v", hit)
	}

	// Hopper container: five slots on one row, followed by the player inventory.
	hopperScale := CalculateGUIScaleFromDimensions(320, 240)
	hopperGX := 320/2 - 176*hopperScale/2
	hopperGY := 240/2 - 133*hopperScale/2
	hitHopperSlot := HitTestHopperGUI(320, 240, hopperGX+44*hopperScale+2, hopperGY+20*hopperScale+2)
	if hitHopperSlot.Type != SlotHopperItem || hitHopperSlot.Index != 0 {
		t.Fatalf("expected hopper slot 0, got %+v", hitHopperSlot)
	}
	hitHopperLast := HitTestHopperGUI(320, 240, hopperGX+(44+4*18)*hopperScale+2, hopperGY+20*hopperScale+2)
	if hitHopperLast.Type != SlotHopperItem || hitHopperLast.Index != 4 {
		t.Fatalf("expected hopper slot 4, got %+v", hitHopperLast)
	}
	hitHopperInventory := HitTestHopperGUI(320, 240, hopperGX+8*hopperScale+2, hopperGY+51*hopperScale+2)
	if hitHopperInventory.Type != SlotInventory || hitHopperInventory.Index != 9 {
		t.Fatalf("expected hopper GUI main inventory slot 9, got %+v", hitHopperInventory)
	}

	// Single chest: three rows of storage, then the vanilla player inventory.
	chestScale := CalculateGUIScaleFromDimensions(320, 240)
	chestGX, chestGY := 320/2-88*chestScale, 240/2-83*chestScale
	hitChestFirst := HitTestChestGUI(320, 240, chestGX+8*chestScale+2, chestGY+18*chestScale+2)
	if hitChestFirst.Type != SlotChestItem || hitChestFirst.Index != 0 {
		t.Fatalf("expected chest slot 0, got %+v", hitChestFirst)
	}
	hitChestLast := HitTestChestGUI(320, 240, chestGX+(8+8*18)*chestScale+2, chestGY+(18+2*18)*chestScale+2)
	if hitChestLast.Type != SlotChestItem || hitChestLast.Index != 26 {
		t.Fatalf("expected chest slot 26, got %+v", hitChestLast)
	}
	hitChestInventory := HitTestChestGUI(320, 240, chestGX+8*chestScale+2, chestGY+84*chestScale+2)
	if hitChestInventory.Type != SlotInventory || hitChestInventory.Index != 9 {
		t.Fatalf("expected chest GUI main inventory slot 9, got %+v", hitChestInventory)
	}
	doubleGX, doubleGY := 320/2-88*chestScale, 240/2-111*chestScale
	hitDoubleFirst := HitTestDoubleChestGUI(320, 240, doubleGX+8*chestScale+2, doubleGY+18*chestScale+2)
	if hitDoubleFirst.Type != SlotChestItem || hitDoubleFirst.Index != 0 {
		t.Fatalf("expected double chest slot 0, got %+v", hitDoubleFirst)
	}
	hitDoubleLast := HitTestDoubleChestGUI(320, 240, doubleGX+(8+8*18)*chestScale+2, doubleGY+(18+5*18)*chestScale+2)
	if hitDoubleLast.Type != SlotChestItem || hitDoubleLast.Index != 53 {
		t.Fatalf("expected double chest slot 53, got %+v", hitDoubleLast)
	}
	hitDoubleInventory := HitTestDoubleChestGUI(320, 240, doubleGX+8*chestScale+2, doubleGY+140*chestScale+2)
	if hitDoubleInventory.Type != SlotInventory || hitDoubleInventory.Index != 9 {
		t.Fatalf("expected double chest player slot 9, got %+v", hitDoubleInventory)
	}

	// 3. Test Drawing without panics
	craftGrid := make([]inventory.ItemStack, 4)
	craftGrid[0] = inventory.ItemStack{ItemID: inventory.ItemOakLog, Count: 1}
	craftResult := inventory.ItemStack{ItemID: inventory.ItemOakPlanks, Count: 4}

	fb.DrawCraftingGUI(inv, craftGrid, craftResult, false, inventory.ItemStack{}, 100, 100)

	furnace := inventory.NewFurnaceBlockEntity()
	furnace.InputSlot = inventory.ItemStack{ItemID: 15, Count: 5}
	furnace.FuelSlot = inventory.ItemStack{ItemID: inventory.ItemCoal, Count: 2}
	furnace.BurnTimeRemaining = 800
	furnace.MaxBurnTime = 1600
	furnace.CookTimeProgress = 100
	fb.DrawFurnaceGUI(furnace, inv, inventory.ItemStack{}, 120, 120)
	stand := &inventory.BrewingStandBlockEntity{Ingredient: inventory.ItemStack{ItemID: inventory.ItemNetherWart, Count: 1}, Fuel: 8, BrewTime: 200}
	stand.BottleSlots[1] = inventory.WaterPotionStack()
	fb.DrawBrewingStandGUI(stand, inv, inventory.ItemStack{}, 120, 120)
	hopper := inventory.NewHopperBlockEntity()
	hopper.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemOakPlanks, Count: 12}
	fb.DrawHopperGUI(hopper, inv, inventory.ItemStack{}, 120, 120)
	hopperBackground, hasHopperBackground := GetOfficialImage("gui/container/hopper.png")
	if !hasHopperBackground || hopperBackground.Width != 256 || hopperBackground.Height != 256 {
		t.Fatalf("expected bundled vanilla hopper GUI texture, got present=%v image=%+v", hasHopperBackground, hopperBackground)
	}
	hopperX := fb.Width/2 - 176*hopperScale/2
	hopperY := fb.Height/2 - 133*hopperScale/2
	if got, want := fb.Color[(hopperY+10)*fb.Width+hopperX+150], hopperBackground.Pixels[10*hopperBackground.Width+150]; got != want {
		t.Fatalf("hopper GUI background pixel=%08X, want exact texture pixel %08X", got, want)
	}
	chest := inventory.NewChestBlockEntity()
	chest.Slots[26] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 3}
	fb.DrawChestGUI(chest, inv, inventory.ItemStack{}, 120, 120)
	chestBackground, hasChestBackground := GetOfficialImage("gui/container/generic_54.png")
	checkChestBackground := func(label string, x, y int) {
		t.Helper()
		if hasChestBackground && chestBackground.Width == 256 && chestBackground.Height >= 222 {
			if got, want := fb.Color[(y+10)*fb.Width+x+150], chestBackground.Pixels[10*chestBackground.Width+150]; got != want {
				t.Fatalf("%s GUI background pixel=%08X, want exact texture pixel %08X", label, got, want)
			}
			return
		}
		slotImage, ok := GetOfficialImage("gui/sprites/container/slot.png")
		if !ok || slotImage.Width != 18 || slotImage.Height != 18 {
			t.Fatalf("%s fallback has no official slot sprite: present=%v image=%+v", label, ok, slotImage)
		}
		slotX, slotY := x+10*chestScale, y+20*chestScale
		got, want := fb.Color[slotY*fb.Width+slotX], slotImage.Pixels[2*slotImage.Width+2]
		if got != want {
			t.Fatalf("%s fallback slot pixel=%08X, want sprite pixel %08X", label, got, want)
		}
	}
	chestX := fb.Width/2 - 176*chestScale/2
	chestY := fb.Height/2 - 166*chestScale/2
	checkChestBackground("chest", chestX, chestY)
	fb.DrawChestGUI(nil, inv, inventory.ItemStack{}, 120, 120) // Empty blocks remain safe to draw.
	doubleChest := inventory.NewChestBlockEntity()
	doubleChest.Slots[26] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 2}
	fb.DrawDoubleChestGUI(chest, doubleChest, inv, inventory.ItemStack{}, 120, 120)
	doubleChestX := fb.Width/2 - 176*chestScale/2
	doubleChestY := fb.Height/2 - 222*chestScale/2
	checkChestBackground("double chest", doubleChestX, doubleChestY)

	spBtn, mpBtn, qBtn := fb.DrawTitleScreen(50, 50)
	if spBtn[2] <= 0 || mpBtn[2] <= 0 || qBtn[2] <= 0 {
		t.Fatalf("title screen buttons invalid")
	}

	worlds := []WorldInfo{
		{DirName: "world1", LevelName: "Survival World", GameMode: 0, LastTime: time.Now()},
	}
	pBtn, nBtn, bBtn, wRects := fb.DrawWorldSelectScreen(worlds, 0, 100, 100)
	if pBtn[2] <= 0 || nBtn[2] <= 0 || bBtn[2] <= 0 || len(wRects) != 1 {
		t.Fatalf("world select screen elements invalid")
	}

	cBtn, canBtn, mBtn, _, _ := fb.DrawNewWorldScreen("New World", 0, "12345", 0, 100, 100)
	if cBtn[2] <= 0 || canBtn[2] <= 0 || mBtn[2] <= 0 {
		t.Fatalf("new world screen elements invalid")
	}
}

func TestTitleScreenUsesJava263AssetsAndScaledGeometry(t *testing.T) {
	for _, path := range []struct {
		name string
		w, h int
	}{
		{name: "small", w: 320, h: 240},
		{name: "scaled", w: 1200, h: 700},
	} {
		fb := NewFramebuffer(path.w, path.h)
		buttons := fb.DrawTitleScreenWithActions(-1, -1)
		scale := CalculateGUIScaleFromDimensions(path.w, path.h)
		menuY := (path.h/scale/4 + 48) * scale
		wantW, wantH := 200*scale, 20*scale
		if buttons.Singleplayer != [4]int{(path.w - wantW) / 2, menuY, wantW, wantH} {
			t.Fatalf("%s singleplayer button geometry = %v", path.name, buttons.Singleplayer)
		}
		if buttons.Multiplayer[1] != menuY+24*scale || buttons.Online[1] != menuY+48*scale {
			t.Fatalf("%s main button row geometry = multiplayer %v online %v", path.name, buttons.Multiplayer, buttons.Online)
		}
		if buttons.Options != [4]int{(path.w/scale/2 - 100) * scale, menuY + 96*scale, 98 * scale, wantH} ||
			buttons.Quit != [4]int{(path.w/scale/2 + 2) * scale, menuY + 96*scale, 98 * scale, wantH} {
			t.Fatalf("%s bottom options/quit geometry = %v / %v", path.name, buttons.Options, buttons.Quit)
		}
		if buttons.Friends[1] != menuY+72*scale || buttons.Language[1] != menuY+72*scale || buttons.Accessibility[1] != menuY+72*scale {
			t.Fatalf("%s title icon row geometry = friends %v language %v accessibility %v", path.name, buttons.Friends, buttons.Language, buttons.Accessibility)
		}
	}
	for _, asset := range []struct {
		path string
		w, h int
	}{
		{path: "gui/title/minecraft.png", w: 1024, h: 256},
		{path: "gui/title/edition.png", w: 512, h: 64},
		{path: "gui/sprites/widget/button.png", w: 200, h: 20},
		{path: "gui/sprites/widget/button_highlighted.png", w: 200, h: 20},
		{path: "gui/sprites/widget/button_disabled.png", w: 200, h: 20},
		{path: "gui/sprites/icon/language.png", w: 15, h: 15},
		{path: "gui/sprites/icon/accessibility.png", w: 15, h: 15},
		{path: "gui/sprites/friends/friends.png", w: 16, h: 16},
	} {
		img, ok := GetOfficialImage(asset.path)
		if !ok || img.Width != asset.w || img.Height != asset.h {
			t.Fatalf("Java 26.3 title asset %q = (%v, %v), want %dx%d", asset.path, ok, img, asset.w, asset.h)
		}
	}
	for i := 0; i < 6; i++ {
		path := "assets/textures/gui/title/background/panorama_" + strconv.Itoa(i) + ".png"
		data, err := EmbeddedTextures.ReadFile(path)
		if err != nil {
			t.Fatalf("Java 26.3 panorama asset %q not embedded: %v", path, err)
		}
		img, err := LoadRawImage(bytes.NewReader(data))
		if err != nil || img.Width != 1024 || img.Height != 1024 {
			t.Fatalf("Java 26.3 panorama asset %q = (%v, %v), want 1024x1024", path, img, err)
		}
	}
}

func TestTitleScreenUsesOfficial26_3Panorama(t *testing.T) {
	fb := NewFramebuffer(320, 240)
	fb.DrawTitleScreen(-1, -1)
	backgroundColors := map[uint32]struct{}{}
	for _, point := range [][2]int{{0, 0}, {319, 0}, {0, 239}, {319, 239}, {30, 30}, {290, 30}, {30, 210}, {290, 210}} {
		backgroundColors[fb.Color[point[1]*fb.Width+point[0]]] = struct{}{}
	}
	if len(backgroundColors) < 6 {
		t.Fatalf("title panorama has only %d distinct sampled colors; expected the embedded scene", len(backgroundColors))
	}
}

func TestManualGUIScaleAppliesToAllGUIGeometry(t *testing.T) {
	SetGUIScaleOverride(0)
	defer SetGUIScaleOverride(0)
	if got := CalculateGUIScaleFromDimensions(1200, 700); got != 2 {
		t.Fatalf("automatic GUI scale = %d, want 2", got)
	}
	SetGUIScaleOverride(1)
	if got := CalculateGUIScaleFromDimensions(1200, 700); got != 1 {
		t.Fatalf("manual GUI scale = %d, want 1", got)
	}
	SetGUIScaleOverride(8)
	if got := CalculateGUIScaleFromDimensions(1200, 700); got != 2 {
		t.Fatalf("GUI scale exceeding the window limit = %d, want 2", got)
	}
	fb := NewFramebuffer(640, 480)
	SetGUIScaleOverride(0)
	scaleButton, doneButton := fb.DrawOptionsScreen(0, -1, -1)
	if scaleButton[2] == 0 || doneButton[2] == 0 || doneButton[1] <= scaleButton[1] {
		t.Fatalf("options controls have invalid geometry: scale=%v done=%v", scaleButton, doneButton)
	}
}

func TestNewWorldScreenIncludesAllowCommandsToggle(t *testing.T) {
	fb := NewFramebuffer(640, 480)
	create, cancel, mode, commands, name, seed := fb.DrawNewWorldScreenWithCommands("World", 1, true, "", 0, -1, -1)
	for label, rect := range map[string][4]int{
		"create": create, "cancel": cancel, "mode": mode, "allow commands": commands, "name": name, "seed": seed,
	} {
		if rect[2] <= 0 || rect[3] <= 0 {
			t.Errorf("%s control has invalid rectangle %v", label, rect)
		}
	}
	if commands[1] <= mode[1] || seed[1] <= commands[1] {
		t.Fatalf("allow-commands control overlaps neighboring rows: mode=%v commands=%v seed=%v", mode, commands, seed)
	}
}

func TestCreativeInventoryCatalogAndHitTesting(t *testing.T) {
	if tab := creativeTabForCategory(inventory.CreativeFood); tab.icon != inventory.ItemGoldenApple {
		t.Fatalf("Java 26.3 food tab icon = %d, want golden apple (%d)", tab.icon, inventory.ItemGoldenApple)
	}
	items := inventory.CreativeCatalog(inventory.CreativeAll)
	if len(items) < 150 {
		t.Fatalf("creative catalog unexpectedly small: %d items", len(items))
	}
	for _, category := range []inventory.CreativeCategory{
		inventory.CreativeBlocks, inventory.CreativeDecoration, inventory.CreativeNatural,
		inventory.CreativeFunctional, inventory.CreativeRedstone, inventory.CreativeTools,
		inventory.CreativeCombat, inventory.CreativeFood, inventory.CreativeMaterials,
	} {
		if got := inventory.CreativeCatalog(category); len(got) == 0 {
			t.Errorf("creative category %d is empty", category)
		}
	}
	if got := inventory.CreativeCatalog(inventory.CreativeSpawnEggs); len(got) != len(inventory.SpawnEggDefinitions())+3 || len(got) == 0 {
		t.Fatalf("spawn-egg tab has %d items, want %d Java spawn eggs plus spawner, trial spawner and creaking heart", len(got), len(inventory.SpawnEggDefinitions())+3)
	}

	w, h := 400, 300
	scale, px, py := creativeGUIOrigin(w, h)
	hitItem := HitTestCreativeInventory(w, h, inventory.CreativeAll, "", 0, px+10*scale, py+19*scale)
	if hitItem.Type != SlotCreativeItem || hitItem.Index != 0 {
		t.Fatalf("first creative item slot hit = %+v", hitItem)
	}
	toolsTab := creativeTabForCategory(inventory.CreativeTools)
	hitTools := HitTestCreativeInventory(w, h, inventory.CreativeAll, "", 0, px+(creativeTabX(toolsTab)+10)*scale, py+140*scale)
	if hitTools.Type != SlotCreativeTab || hitTools.Index != int(inventory.CreativeTools) {
		t.Fatalf("tools tab hit = %+v", hitTools)
	}
	hitSearch := HitTestCreativeInventory(w, h, inventory.CreativeAll, "", 0, px+100*scale, py+8*scale)
	if hitSearch.Type != SlotCreativeSearch {
		t.Fatalf("creative search field hit = %+v", hitSearch)
	}
	if hit := HitTestCreativeInventory(w, h, inventory.CreativeBlocks, "", 0, px+100*scale, py+8*scale); hit.Type == SlotCreativeSearch {
		t.Fatalf("search field should not be active outside the search tab: %+v", hit)
	}
	hitLaterItem := HitTestCreativeInventory(w, h, inventory.CreativeAll, "", 1, px+10*scale, py+19*scale)
	if hitLaterItem.Type != SlotCreativeItem || hitLaterItem.Index != 9 {
		t.Fatalf("creative second-page item hit = %+v", hitLaterItem)
	}
	hitScroll := HitTestCreativeInventory(w, h, inventory.CreativeAll, "", 0, px+178*scale, py+72*scale)
	if hitScroll.Type != SlotCreativeScroll || hitScroll.Index < 40 || hitScroll.Index > 65 {
		t.Fatalf("creative scrollbar hit = %+v", hitScroll)
	}
	if hit := HitTestCreativeInventory(w, h, inventory.CreativeAll, "", 0, px+10*scale, py+113*scale); hit.Type != SlotInventory || hit.Index != 0 {
		t.Fatalf("creative hotbar hit = %+v", hit)
	}

	fb := NewFramebuffer(w, h)
	fb.DrawCreativeInventoryGUI(inventory.NewPlayerInventory(), inventory.ItemStack{}, inventory.CreativeAll, "", 0, -1, -1)
	nonZero := 0
	for _, pixel := range fb.Color {
		if pixel != 0 {
			nonZero++
		}
	}
	if nonZero < 1000 {
		t.Fatalf("creative inventory rendered too few pixels: %d", nonZero)
	}
}

func TestCreativeOperatorTabIsHiddenByDefaultAndHitTestableWhenEnabled(t *testing.T) {
	const width, height = 1280, 720
	scale, px, py := creativeGUIOrigin(width, height)
	tab := creativeTabForCategory(inventory.CreativeOperator)
	x := px + (creativeTabX(tab)+10)*scale
	y := py + (creativeTabY(tab)+10)*scale
	SetCreativeOperatorTabEnabled(false)
	hit := HitTestCreativeInventory(width, height, inventory.CreativeAll, "", 0, x, y)
	if hit.Type == SlotCreativeTab && hit.Index == int(inventory.CreativeOperator) {
		t.Fatal("operator tab is visible while the preference is disabled")
	}
	SetCreativeOperatorTabEnabled(true)
	defer SetCreativeOperatorTabEnabled(false)
	hit = HitTestCreativeInventory(width, height, inventory.CreativeAll, "", 0, x, y)
	if hit.Type != SlotCreativeTab || hit.Index != int(inventory.CreativeOperator) {
		t.Fatalf("enabled operator tab hit = %+v", hit)
	}
	for _, item := range inventory.CreativeCatalog(inventory.CreativeOperator) {
		if _, ok := GetOfficialItemSprite(item.ID); !ok {
			t.Errorf("operator item %s has no inventory icon", item.Name)
		}
	}
	fb := NewFramebuffer(width, height)
	scaleButton, operatorButton, doneButton := fb.DrawOptionsScreenWithOperatorItems(0, true, -1, -1)
	if scaleButton[2] == 0 || operatorButton[2] == 0 || doneButton[2] == 0 ||
		operatorButton[1] <= scaleButton[1] || doneButton[1] <= operatorButton[1] {
		t.Fatalf("operator options controls have invalid geometry: scale=%v operator=%v done=%v", scaleButton, operatorButton, doneButton)
	}
}

func TestCreativeKeyboardFocusCursorMatchesFocusedTabAndItem(t *testing.T) {
	category := inventory.CreativeBlocks
	tab := GUISlotHit{Type: SlotCreativeTab, Index: int(category)}
	x, y, ok := CreativeInventoryFocusCursorPosition(1280, 720, tab, category, "", 0)
	if !ok {
		t.Fatal("focused creative tab has no cursor position")
	}
	if hit := HitTestCreativeInventory(1280, 720, category, "", 0, x, y); hit.Type != SlotCreativeTab || hit.Index != int(category) {
		t.Fatalf("tab focus cursor hits %+v, want tab %d", hit, category)
	}
	item := GUISlotHit{Type: SlotCreativeItem, Index: 17}
	x, y, ok = CreativeInventoryFocusCursorPosition(1280, 720, item, category, "", 0)
	if !ok {
		t.Fatal("visible creative item has no cursor position")
	}
	if hit := HitTestCreativeInventory(1280, 720, category, "", 0, x, y); hit.Type != SlotCreativeItem || hit.Index != item.Index {
		t.Fatalf("item focus cursor hits %+v, want item %d", hit, item.Index)
	}
	if _, _, ok := CreativeInventoryFocusCursorPosition(1280, 720, GUISlotHit{Type: SlotCreativeItem, Index: 17}, category, "", 2); ok {
		t.Fatal("off-screen focused item unexpectedly has a cursor position")
	}
}

func TestCreativeKeyboardFocusCursorMatchesInventorySlot(t *testing.T) {
	category := inventory.CreativeInventory
	focus := GUISlotHit{Type: SlotInventory, Index: 18}
	x, y, ok := CreativeInventoryFocusCursorPosition(1280, 720, focus, category, "", 0)
	if !ok {
		t.Fatal("focused player inventory slot has no cursor position")
	}
	if hit := HitTestCreativeInventory(1280, 720, category, "", 0, x, y); hit.Type != SlotInventory || hit.Index != focus.Index {
		t.Fatalf("inventory focus cursor hits %+v, want slot %d", hit, focus.Index)
	}
}

func TestCreativeKeyboardFocusCursorMatchesArmorOffhandAndTrash(t *testing.T) {
	category := inventory.CreativeInventory
	for _, focus := range []GUISlotHit{
		{Type: SlotCreativeArmor, Index: 3},
		{Type: SlotOffhand, Index: 0},
		{Type: SlotCreativeTrash, Index: 0},
	} {
		x, y, ok := CreativeInventoryFocusCursorPosition(1280, 720, focus, category, "", 0)
		if !ok {
			t.Fatalf("focus %+v has no cursor position", focus)
		}
		if hit := HitTestCreativeInventory(1280, 720, category, "", 0, x, y); hit.Type != focus.Type || hit.Index != focus.Index {
			t.Errorf("focus %+v cursor hits %+v", focus, hit)
		}
	}
}

func TestCreativeSearchCaretUsesRenderedGlyphWidths(t *testing.T) {
	if got := creativeSearchTextAdvance("ab中文", 3); got != 21 {
		t.Fatalf("search caret advance = %d, want 21 pixels", got)
	}
	if got := creativeSearchTextAdvance("ab中文", 99); got != 30 {
		t.Fatalf("clamped search caret advance = %d, want 30 pixels", got)
	}
	if got := creativeSearchTextAdvance("ab中文", -1); got != 0 {
		t.Fatalf("negative search caret advance = %d, want 0", got)
	}
}

func TestCreativeSearchUsesTheSameVanillaASCIIAtlasAsOtherGUIText(t *testing.T) {
	const query = "Minecraft 26.3"
	vanilla := NewFramebuffer(180, 24)
	search := NewFramebuffer(180, 24)
	vanilla.DrawText5x7(2, 2, query, 0xFFFFFFFF, 1)
	drawCreativeSearchText(search, 2, 2, query, 0xFFFFFFFF, 1, 170)
	for i := range vanilla.Color {
		if vanilla.Color[i] != search.Color[i] {
			t.Fatalf("creative search glyph raster differs from vanilla GUI text at pixel (%d,%d)", i%vanilla.Width, i/vanilla.Width)
		}
	}
	queryWidth := vanillaASCIICharWidth(mustVanillaASCIIAtlas(t), 'W') + vanillaASCIICharWidth(mustVanillaASCIIAtlas(t), 'i')
	if got := creativeSearchTextAdvance("Wi", 2); got != queryWidth {
		t.Fatalf("creative search caret width for Wi = %d, want atlas width %d", got, queryWidth)
	}
}

func TestCreativeSearchCursorAtPointerUsesRuneBoundaries(t *testing.T) {
	width, height := 640, 480
	scale, panelX, _ := creativeGUIOrigin(width, height)
	query := "ab中"
	for _, tc := range []struct {
		name string
		x    int
		want int
	}{
		{"before text", panelX + 82*scale, 0},
		{"first rune", panelX + 83*scale + 1*scale, 0},
		{"after first rune", panelX + 83*scale + 5*scale, 1},
		{"after all runes", panelX + 83*scale + 30*scale, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := CreativeSearchCursorAt(width, height, query, tc.x); got != tc.want {
				t.Fatalf("cursor at x=%d = %d, want %d", tc.x, got, tc.want)
			}
		})
	}
}

func TestCreativeSearchDisplayStartKeepsCaretVisible(t *testing.T) {
	for _, tc := range []struct {
		query string
		caret int
		want  int
	}{
		{"abcdefghijklmnopqrstuvwxyz", 20, 7},
		{"短い検索語", 5, 0},
		{"abcdefghijklmnop", 16, 3},
	} {
		if got := CreativeSearchDisplayStart(tc.query, tc.caret, 80); got != tc.want {
			t.Errorf("display start for %q at caret %d = %d, want %d", tc.query, tc.caret, got, tc.want)
		}
	}
}

func TestCreativeSearchCursorAtPointerAccountsForHorizontalScroll(t *testing.T) {
	width, height := 640, 480
	scale, panelX, _ := creativeGUIOrigin(width, height)
	query := "abcdefghijklmnopqrstuvwxyz"
	if got := CreativeSearchCursorAt(width, height, query, panelX+82*scale, 20); got != 7 {
		t.Fatalf("click at left of scrolled query = %d, want visible start 7", got)
	}
	if got := CreativeSearchCursorAt(width, height, query, panelX+83*scale+5*scale, 20); got != 8 {
		t.Fatalf("click after first visible rune = %d, want 8", got)
	}
}

func TestCreativeTabsMatchJava264VanillaRows(t *testing.T) {
	for _, tc := range []struct {
		category inventory.CreativeCategory
		column   int
		bottom   bool
		x        int
	}{
		{inventory.CreativeBlocks, 0, false, 0},
		{inventory.CreativeDecoration, 1, false, 27},
		{inventory.CreativeNatural, 2, false, 54},
		{inventory.CreativeFunctional, 3, false, 81},
		{inventory.CreativeRedstone, 4, false, 108},
		{inventory.CreativeHotbar, 5, false, 142},
		{inventory.CreativeAll, 6, false, 169},
		{inventory.CreativeTools, 0, true, 0},
		{inventory.CreativeCombat, 1, true, 27},
		{inventory.CreativeFood, 2, true, 54},
		{inventory.CreativeMaterials, 3, true, 81},
		{inventory.CreativeSpawnEggs, 4, true, 108},
		{inventory.CreativeInventory, 6, true, 169},
	} {
		tab := creativeTabForCategory(tc.category)
		if tab.column != tc.column || tab.bottom != tc.bottom || creativeTabX(tab) != tc.x {
			t.Errorf("creative tab %d position = bottom:%v column:%d x:%d, want bottom:%v column:%d x:%d", tc.category, tab.bottom, tab.column, creativeTabX(tab), tc.bottom, tc.column, tc.x)
		}
	}
	hotbar := creativeTabForCategory(inventory.CreativeHotbar)
	if hotbar.icon != 47 || hotbar.name != "已保存的快捷栏" {
		t.Fatalf("saved hotbars tab appearance = icon %d label %q, want bookshelf icon and vanilla label", hotbar.icon, hotbar.name)
	}
	if got := creativeTabSpriteVariant(hotbar); got != 6 {
		t.Fatalf("saved hotbars sprite variant = %d, want column variant 6", got)
	}
	if !hotbar.alignedRight {
		t.Fatal("saved hotbars tab must use vanilla right alignment")
	}

	const width, height = 400, 300
	scale, px, py := creativeGUIOrigin(width, height)
	hit := HitTestCreativeInventory(width, height, inventory.CreativeAll, "", 0,
		px+(creativeTabX(hotbar)+8)*scale, py+(creativeTabY(hotbar)+8)*scale)
	if hit.Type != SlotCreativeTab || hit.Index != int(inventory.CreativeHotbar) {
		t.Fatalf("saved hotbars tab hit = %+v, want right-aligned top-row saved hotbars tab", hit)
	}
	for _, category := range []inventory.CreativeCategory{inventory.CreativeAll, inventory.CreativeInventory} {
		tab := creativeTabForCategory(category)
		hit := HitTestCreativeInventory(width, height, category, "", 0,
			px+(creativeTabX(tab)+8)*scale, py+(creativeTabY(tab)+8)*scale)
		if hit.Type != SlotCreativeTab || hit.Index != int(category) {
			t.Errorf("right-aligned tab %d hit = %+v", category, hit)
		}
	}
}

func TestCreativeInventoryEquipmentSlotsMatchOfficialPanel(t *testing.T) {
	const width, height = 400, 300
	scale, px, py := creativeGUIOrigin(width, height)
	wantArmorPositions := [...][2]int{{106, 27}, {52, 27}, {106, 0}, {52, 0}}
	for index, position := range wantArmorPositions {
		x := px + (position[0]+8)*scale
		y := py + (position[1]+8)*scale
		hit := HitTestCreativeInventory(width, height, inventory.CreativeInventory, "", 0, x, y)
		if hit.Type != SlotCreativeArmor || hit.Index != index {
			t.Errorf("official armor slot at %v hit = %+v, want armor slot %d", position, hit, index)
		}
	}
	offhandX := px + (creativeOffhandSlotPosition[0]+8)*scale
	offhandY := py + (creativeOffhandSlotPosition[1]+8)*scale
	if hit := HitTestCreativeInventory(width, height, inventory.CreativeInventory, "", 0, offhandX, offhandY); hit.Type != SlotOffhand || hit.Index != 0 {
		t.Fatalf("official offhand slot hit = %+v, want SlotOffhand", hit)
	}

	inv := inventory.NewPlayerInventory()
	inv.Offhand = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 1}
	fb := NewFramebuffer(width, height)
	x, y := px+creativeOffhandSlotPosition[0]*scale, py+creativeOffhandSlotPosition[1]*scale
	if name := drawCreativeOffhandSlot(fb, inv, x, y, scale, x+2*scale, y+2*scale); name != "钻石" {
		t.Fatalf("offhand hover label = %q, want diamond display name", name)
	}
}

func TestCreativeTabIconsUseJava263ReferenceItems(t *testing.T) {
	for _, tc := range []struct {
		category  inventory.CreativeCategory
		icon      int32
		texture   string
		blockIcon bool
	}{
		{inventory.CreativeBlocks, 45, "bricks", true},
		{inventory.CreativeDecoration, inventory.ItemCyanWool, "cyan_wool", true},
		{inventory.CreativeFunctional, 323, "oak_sign", false},
		{inventory.CreativeTools, inventory.ItemDiamondPickaxe, "diamond_pickaxe", false},
		{inventory.CreativeCombat, inventory.ItemNetheriteSword, "netherite_sword", false},
		{inventory.CreativeFood, inventory.ItemGoldenApple, "golden_apple", false},
		{inventory.CreativeMaterials, inventory.ItemIronIngot, "iron_ingot", false},
		{inventory.CreativeSpawnEggs, 11002, "creeper_spawn_egg", false},
		{inventory.CreativeHotbar, 47, "bookshelf", true},
		{inventory.CreativeAll, 345, "compass_00", false},
		{inventory.CreativeInventory, 54, "chest", true},
	} {
		tab := creativeTabForCategory(tc.category)
		if tab.icon != tc.icon {
			t.Errorf("creative tab %d icon = %d, want %d", tc.category, tab.icon, tc.icon)
		}
		if tc.category == inventory.CreativeInventory {
			// Chest item rendering still uses the project's generic block sprite;
			// the vanilla chest atlas has not yet been wired into item rendering.
			continue
		} else if tc.blockIcon {
			if _, ok := GetOfficialTexture("block", tc.texture); !ok {
				t.Errorf("creative tab %d block icon %q has no official texture", tc.category, tc.texture)
			}
			sprite := GetItemSprite16x16(tab.icon)
			if sprite[8][8] == 0 {
				t.Errorf("creative tab %d block icon %q rendered empty", tc.category, tc.texture)
			}
		} else {
			if got := GetOfficialItemTextureName(tab.icon); got != tc.texture {
				t.Errorf("creative tab %d texture = %q, want %q", tc.category, got, tc.texture)
			}
			if _, ok := GetOfficialItemSprite(tab.icon); !ok {
				t.Errorf("creative tab %d icon %q has no official item sprite", tc.category, tc.texture)
			}
		}
	}
}

func TestAdvancementScreenDrawsTreeNodesAndLinks(t *testing.T) {
	fb := NewFramebuffer(640, 480)
	nodes := []AdvancementNode{
		{ID: "root", Title: "进入世界", IconItemID: inventory.ItemOakLog, TabID: "minecraft", TabTitle: "Minecraft", Column: 1, Row: 0, Unlocked: true},
		{ID: "child", Title: "获取木头", ParentID: "root", TabID: "minecraft", TabTitle: "Minecraft", Column: 1, Row: 1},
		{ID: "branch", Title: "种下种子", ParentID: "root", TabID: "minecraft", TabTitle: "Minecraft", Column: 2, Row: 1, Unlocked: true},
		{ID: "nether", Title: "进入下界", TabID: "nether", TabTitle: "下界", Column: 1, Row: 0},
	}
	fb.DrawAdvancementScreen(nodes, 0)
	colors := map[uint32]int{}
	for _, pixel := range fb.Color {
		colors[pixel]++
	}
	if colors[0xFFD6B94C] == 0 {
		t.Fatal("advancement tree did not draw the unlocked-node border or connector")
	}
	if colors[0xFF676767] == 0 {
		t.Fatal("advancement tree did not draw a locked-node border")
	}
	if colors[0xFF51451F] == 0 || colors[0xFF252525] == 0 {
		t.Fatal("advancement tree node cards were not filled")
	}
	withoutIcon := append([]AdvancementNode(nil), nodes...)
	withoutIcon[0].IconItemID = 0
	plain := NewFramebuffer(640, 480)
	plain.DrawAdvancementScreen(withoutIcon, 0)
	differentPixels := 0
	for i, pixel := range fb.Color {
		if pixel != plain.Color[i] {
			differentPixels++
		}
	}
	if differentPixels < 8 {
		t.Fatalf("advancement node icon did not render; changed %d pixels", differentPixels)
	}

	// The smallest supported framebuffer should clip the graph cleanly.
	small := NewFramebuffer(400, 300)
	small.DrawAdvancementScreen(nodes, 0)
	if small.Color[(small.Height/2)*small.Width+small.Width/2] == 0 {
		t.Fatal("small-window advancement view failed to render its panel")
	}

	otherTab := NewFramebuffer(640, 480)
	otherTab.DrawAdvancementScreen(nodes, 1)
	lockedPixels := 0
	for _, pixel := range otherTab.Color {
		if pixel == 0xFF676767 {
			lockedPixels++
		}
	}
	if lockedPixels == 0 {
		t.Fatal("selected advancement tab did not render its locked node")
	}
}

func TestAdvancementScreenDrawsDirectVanillaTextureIcon(t *testing.T) {
	withTexture := NewFramebuffer(640, 480)
	withoutTexture := NewFramebuffer(640, 480)
	base := AdvancementNode{ID: "map", Title: "藏宝图", TabID: "adventure", TabTitle: "冒险", Column: 0, Row: 0}
	withTexture.DrawAdvancementScreen([]AdvancementNode{{ID: base.ID, Title: base.Title, TabID: base.TabID, TabTitle: base.TabTitle, Column: base.Column, Row: base.Row, IconTexture: "buried_treasure_map"}}, 0)
	withoutTexture.DrawAdvancementScreen([]AdvancementNode{base}, 0)
	differentPixels := 0
	for index, pixel := range withTexture.Color {
		if pixel != withoutTexture.Color[index] {
			differentPixels++
		}
	}
	if differentPixels < 8 {
		t.Fatalf("direct advancement texture icon changed only %d pixels", differentPixels)
	}
}

func TestAdvancementGridExpandsForDeepRows(t *testing.T) {
	fb := NewFramebuffer(640, 480)
	fb.DrawAdvancementScreen([]AdvancementNode{
		{ID: "row-four", Title: "第四行", TabID: "minecraft", TabTitle: "Minecraft", Column: 1, Row: 4, Unlocked: true},
		{ID: "row-five", Title: "第五行", TabID: "minecraft", TabTitle: "Minecraft", Column: 1, Row: 5, Unlocked: true},
	}, 0)
	// The panel/grid geometry at 640x480 places these two node borders at
	// y=309 and y=356 when all six rows are laid out independently.
	for _, y := range []int{309, 356} {
		if got := fb.Color[y*fb.Width+399]; got != 0xFFD6B94C {
			t.Fatalf("node row border pixel at (399,%d) = %#08x, want unlocked border", y, got)
		}
	}
}

func TestAdvancementFrameStylesDistinguishChallengeFromTask(t *testing.T) {
	fb := NewFramebuffer(640, 480)
	fb.DrawAdvancementScreen([]AdvancementNode{
		{ID: "task", Title: "Task", TabID: "minecraft", TabTitle: "Minecraft", Frame: "task", Column: 0, Row: 0, Unlocked: true},
		{ID: "goal", Title: "Goal", TabID: "minecraft", TabTitle: "Minecraft", Frame: "goal", Column: 1, Row: 0, Unlocked: true},
		{ID: "challenge", Title: "Challenge", TabID: "minecraft", TabTitle: "Minecraft", Frame: "challenge", Column: 2, Row: 0, Unlocked: true},
	}, 0)
	colors := map[uint32]int{}
	for _, pixel := range fb.Color {
		colors[pixel]++
	}
	if colors[0xFFFFD34E] == 0 || colors[0xFFCA68E8] == 0 {
		t.Fatalf("goal/challenge frame colors not drawn: goal=%d challenge=%d", colors[0xFFFFD34E], colors[0xFFCA68E8])
	}
}

func TestInventoryTabUsesOfficialChestModelTexture(t *testing.T) {
	texture, ok := GetOfficialImage("entity/chest/normal.png")
	if !ok || texture.Width != 64 || texture.Height != 64 {
		t.Fatalf("official chest model texture = (%v, %dx%d), want embedded 64x64 texture", ok, texture.Width, texture.Height)
	}
	got := GetItemSprite16x16(inventory.ItemChest)
	if got == RenderIsometricBlock16x16(inventory.ItemChest) {
		t.Fatal("chest item icon still uses the generic full-cube block renderer")
	}
	colored := 0
	for y := range got {
		for _, pixel := range got[y] {
			if pixel>>24 != 0 {
				colored++
			}
		}
	}
	if colored < 30 {
		t.Fatalf("official chest model icon has only %d nontransparent pixels", colored)
	}
}

func TestCreativeChineseTooltipsUseCJKTextWidth(t *testing.T) {
	label := "工具与实用物品"
	want := MeasureText5x7(label, 2) + 16
	if got := creativeTooltipWidth(label, 2); got != want {
		t.Fatalf("Chinese creative tooltip width = %d, want %d", got, want)
	}
	if MeasureText5x7(label, 1) != 12*len([]rune(label)) {
		t.Fatal("creative tooltip text metrics do not account for 12-pixel CJK glyphs")
	}
}

func TestCreativeTooltipWrapsLongTextAndPreservesExplicitBreaks(t *testing.T) {
	label := "一段较长的物品提示文本需要在窄窗口中自动换行\n第二行内容"
	const maxWidth, scale = 48, 1
	lines := wrapCreativeTooltipLabel(label, maxWidth, scale)
	if len(lines) < 3 {
		t.Fatalf("wrapped tooltip has %d lines, want automatic and explicit breaks: %#v", len(lines), lines)
	}
	for _, line := range lines {
		if width := MeasureText5x7(line, scale); width > maxWidth {
			t.Errorf("tooltip line %q is %dpx wide, limit is %dpx", line, width, maxWidth)
		}
	}
	joined := strings.Join(lines, "")
	if want := strings.ReplaceAll(label, "\n", ""); joined != want {
		t.Fatalf("wrapped tooltip text = %q, want all characters in %q", joined, want)
	}
}

func TestCreativeSearchTextFitsAndClipsToVanillaField(t *testing.T) {
	fb := NewFramebuffer(96, 40)
	drawCreativeSearchText(fb, 4, 3, "搜索物品以及超长查询", 0xFFFFFFFF, 2, 36)
	visible := 0
	for y := 0; y < fb.Height; y++ {
		for x := 0; x < fb.Width; x++ {
			if fb.Color[y*fb.Width+x] == 0 {
				continue
			}
			if x < 4 || x >= 40 {
				t.Fatalf("search text escaped its 36px field at (%d,%d)", x, y)
			}
			visible++
		}
	}
	if visible == 0 {
		t.Fatal("search text rendered no visible pixels")
	}
}

func TestCreativeInventoryFitsMinimumGUIResolution(t *testing.T) {
	for _, size := range [][2]int{{320, 240}, {400, 300}, {1280, 720}, {1920, 1080}} {
		w, h := size[0], size[1]
		scale, px, py := creativeGUIOrigin(w, h)
		if px < 0 || px+creativePanelW*scale > w {
			t.Errorf("creative panel exceeds framebuffer horizontally at %dx%d: scale=%d x=%d", w, h, scale, px)
		}
		if py-32*scale < 0 {
			t.Errorf("creative top tabs are clipped at %dx%d: scale=%d y=%d", w, h, scale, py-32*scale)
		}
		if py+creativePanelH*scale+32*scale > h {
			t.Errorf("creative bottom tabs are clipped at %dx%d: scale=%d y=%d", w, h, scale, py+creativePanelH*scale+32*scale)
		}
		if py+(creativeHotbarY+18)*scale > h {
			t.Errorf("creative hotbar is clipped at %dx%d: scale=%d y=%d", w, h, scale, py+(creativeHotbarY+18)*scale)
		}
		if w == 320 && h == 240 {
			tab := HitTestCreativeInventory(w, h, inventory.CreativeAll, "", 0, px+(creativeTabX(creativeTabs[0])+10)*scale, py-20*scale)
			if tab.Type != SlotCreativeTab || tab.Index != int(inventory.CreativeBlocks) {
				t.Errorf("minimum-size visible tab hit = %+v", tab)
			}
			hotbar := HitTestCreativeInventory(w, h, inventory.CreativeAll, "", 0, px+10*scale, py+113*scale)
			if hotbar.Type != SlotInventory || hotbar.Index != 0 {
				t.Errorf("minimum-size hotbar hit = %+v", hotbar)
			}
		}
		fb := NewFramebuffer(w, h)
		fb.DrawCreativeInventoryGUI(inventory.NewPlayerInventory(), inventory.ItemStack{}, inventory.CreativeAll, "", 0, -1, -1)
	}
}

func TestCreativeInventoryScrollUsesRowsAndReachesLastCatalogItem(t *testing.T) {
	for _, test := range []struct {
		items, want int
	}{{0, 0}, {45, 0}, {46, 1}, {54, 1}, {55, 2}} {
		if got := CreativeCatalogMaxScroll(test.items); got != test.want {
			t.Errorf("CreativeCatalogMaxScroll(%d) = %d, want %d", test.items, got, test.want)
		}
	}

	items := inventory.CreativeCatalog(inventory.CreativeAll)
	maxRow := CreativeCatalogMaxScroll(len(items))
	start := maxRow * creativeColumns
	last := len(items) - 1
	if last < start || last-start >= creativePerPage {
		t.Fatalf("last catalog item %d is outside final visible window starting at %d", last, start)
	}

	w, h := 400, 300
	scale, px, py := creativeGUIOrigin(w, h)
	visible := last - start
	row, col := visible/creativeColumns, visible%creativeColumns
	x := px + (10+col*18)*scale
	y := py + (19+row*18)*scale
	hit := HitTestCreativeInventory(w, h, inventory.CreativeAll, "", maxRow, x, y)
	if hit.Type != SlotCreativeItem || hit.Index != last {
		t.Fatalf("last item hit at max scroll = %+v, want catalog index %d", hit, last)
	}
}

func TestCreativeScrollbarThumbDragMapsEveryRow(t *testing.T) {
	for _, name := range []string{"scroller.png", "scroller_disabled.png"} {
		image, ok := GetOfficialImage("gui/sprites/container/creative_inventory/" + name)
		if !ok || image.Width != 12 || image.Height != 15 {
			t.Fatalf("official creative scrollbar %s = (%v, %dx%d), want 12x15", name, ok, image.Width, image.Height)
		}
	}
	for _, size := range [][2]int{{320, 240}, {400, 300}, {1280, 720}, {1920, 1080}} {
		const maxScroll = 37
		width, height := size[0], size[1]
		scale := CalculateGUIScaleFromDimensions(width, height)
		offset := 8 * scale
		thumbTop := CreativeScrollThumbY(width, height, maxScroll, maxScroll)
		_, _, py := creativeGUIOrigin(width, height)
		if thumbTop+15*scale != py+130*scale {
			t.Fatalf("size %dx%d: final scrollbar thumb bottom = %d, want track end %d", width, height, thumbTop+15*scale, py+130*scale)
		}
		for row := 0; row <= maxScroll; row++ {
			mouseY := CreativeScrollThumbY(width, height, row, maxScroll) + offset
			got := CreativeScrollRowAtPointer(width, height, mouseY, maxScroll, offset)
			if got != row {
				t.Fatalf("size %dx%d: dragging thumb at row %d returned %d", width, height, row, got)
			}
		}
	}
}

func TestCreativeInventoryShowsPlayerItemTooltipAndDurability(t *testing.T) {
	const width, height = 400, 300
	scale, px, py := creativeGUIOrigin(width, height)
	mouseX, mouseY := px+10*scale, py+113*scale

	inv := inventory.NewPlayerInventory()
	inv.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 1}
	fb := NewFramebuffer(width, height)
	fb.DrawCreativeInventoryGUI(inv, inventory.ItemStack{}, inventory.CreativeAll, "", 0, mouseX, mouseY)
	tooltipX, tooltipY := mouseX+10*scale, mouseY+10*scale
	if got := fb.Color[tooltipY*width+tooltipX]; got == 0xF0100010 || got == 0 {
		t.Fatalf("player inventory tooltip did not use the official nine-slice art: %#08x", got)
	}

	bar := NewFramebuffer(20, 20)
	drawCreativeDurabilityBar(bar, inventory.ItemStack{ItemID: inventory.ItemShield, Damage: 168}, 0, 0, 1)
	if got := bar.Color[15*bar.Width+2]; got == 0 || got == 0xFF000000 {
		t.Fatalf("damaged shield durability fill was not rendered: %#08x", got)
	}
	if got := bar.Color[15*bar.Width+12]; got != 0xFF000000 {
		t.Fatalf("durability track background = %#08x, want black", got)
	}
}

func TestBundleOccupancyBarTracksStoredItems(t *testing.T) {
	fb := NewFramebuffer(20, 20)
	item := inventory.ItemStack{ItemID: inventory.ItemBundle, Count: 1, BundleContentCount: 1}
	item.BundleContents[0] = inventory.BundleContentStack{ItemID: inventory.ItemStone, Count: 16}
	drawBundleOccupancyBar(fb, item, 0, 0, 1)
	if got := fb.Color[15*fb.Width+2]; got != 0xFFAA66DD {
		t.Fatalf("partially filled bundle bar = %#08x, want purple fill", got)
	}
	if got := fb.Color[15*fb.Width+5]; got != 0xFF1B1520 {
		t.Fatalf("unfilled bundle bar = %#08x, want dark track", got)
	}

	empty := NewFramebuffer(20, 20)
	drawBundleOccupancyBar(empty, inventory.ItemStack{ItemID: inventory.ItemBundle, Count: 1}, 0, 0, 1)
	if got := empty.Color[15*empty.Width+2]; got != 0xFF1B1520 {
		t.Fatalf("empty bundle bar = %#08x, want empty track", got)
	}
}

func TestCreativeBundleTooltipShowsContentsAndOccupancy(t *testing.T) {
	fb := NewFramebuffer(200, 120)
	item := inventory.ItemStack{ItemID: inventory.ItemBundle, Count: 1, BundleContentCount: 1}
	item.BundleContents[0] = inventory.BundleContentStack{ItemID: inventory.ItemTorch, Count: 16}
	drawCreativeTooltipForStack(fb, "收纳袋", item, 20, 20, 1)

	sprite := GetItemSprite16x16(inventory.ItemTorch)
	foundIconPixel := false
	for sy := 0; sy < 16 && !foundIconPixel; sy++ {
		for sx := 0; sx < 16; sx++ {
			color := sprite[sy][sx]
			if color>>24 == 0 {
				continue
			}
			if got := fb.Color[(42+sy)*fb.Width+35+sx]; got != color {
				t.Fatalf("bundle contents icon pixel (%d,%d) = %#08x, want torch sprite %#08x", sx, sy, got, color)
			}
			foundIconPixel = true
			break
		}
	}
	if !foundIconPixel {
		t.Fatal("torch fixture has no opaque sprite pixels")
	}
	if got := fb.Color[63*fb.Width+35]; got != 0xFFAA66DD {
		t.Fatalf("bundle tooltip occupancy fill = %#08x, want purple fill", got)
	}
}

func TestOffhandShieldDurabilityBarRendersInPlayerEquipmentSlot(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	inv.Offhand = inventory.ItemStack{ItemID: inventory.ItemShield, Count: 1, Damage: 168}
	fb := NewFramebuffer(120, 100)
	drawPlayerEquipmentSlots(fb, inv, 0, 0, 1, -1, -1)
	if got := fb.Color[77*fb.Width+79]; got == 0 || got == 0xFF000000 {
		t.Fatalf("offhand shield durability fill = %#08x", got)
	}
}

func TestCreativeInventoryUsesEmbeddedVanillaGUITextures(t *testing.T) {
	spawnTab := creativeTabForCategory(inventory.CreativeSpawnEggs)
	if _, ok := GetOfficialItemSprite(spawnTab.icon); !ok {
		t.Fatal("creative Spawn Eggs tab icon has no official creeper spawn egg sprite")
	}
	for _, path := range []string{
		"assets/textures/gui/sprites/container/slot.png",
		"assets/textures/gui/sprites/container/creative_inventory/tab_top_selected_1.png",
		"assets/textures/gui/sprites/container/furnace/burn_progress.png",
		"assets/textures/gui/sprites/container/furnace/lit_progress.png",
		"assets/textures/gui/sprites/container/creative_inventory/tab_top_unselected_4.png",
		"assets/textures/gui/sprites/container/creative_inventory/tab_bottom_selected_1.png",
		"assets/textures/gui/sprites/container/creative_inventory/tab_bottom_unselected_5.png",
		"assets/textures/gui/container/inventory.png",
		"assets/textures/gui/container/crafting_table.png",
		"assets/textures/gui/container/grindstone.png",
		"assets/textures/gui/sprites/container/grindstone/error.png",
		"assets/textures/gui/container/furnace.png",
		"assets/textures/gui/container/creative_inventory/tab_items.png",
		"assets/textures/gui/container/creative_inventory/tab_item_search.png",
		"assets/textures/gui/container/creative_inventory/tab_inventory.png",
		"assets/textures/gui/sprites/tooltip/background.png",
		"assets/textures/gui/sprites/tooltip/background.png.mcmeta",
		"assets/textures/gui/sprites/tooltip/frame.png",
		"assets/textures/gui/sprites/tooltip/frame.png.mcmeta",
	} {
		if _, err := EmbeddedTextures.ReadFile(path); err != nil {
			t.Errorf("missing embedded vanilla GUI texture %s: %v", path, err)
		}
	}
	for _, path := range []string{"gui/sprites/tooltip/background.png", "gui/sprites/tooltip/frame.png"} {
		if image, ok := GetOfficialImage(path); !ok || image.Width != 100 || image.Height != 100 {
			t.Errorf("official tooltip sprite %s = (%v, %t), want 100x100", path, image, ok)
		}
	}
	for _, path := range []string{"gui/container/inventory.png", "gui/container/crafting_table.png", "gui/container/grindstone.png", "gui/container/furnace.png"} {
		if image, ok := GetOfficialImage(path); !ok || image.Width != 256 || image.Height != 256 {
			t.Errorf("official container texture %s = (%v, %t), want 256x256", path, image, ok)
		}
	}
	for path, want := range map[string][2]int{
		"gui/sprites/container/furnace/burn_progress.png": {24, 16},
		"gui/sprites/container/furnace/lit_progress.png":  {14, 14},
	} {
		if image, ok := GetOfficialImage(path); !ok || image.Width != want[0] || image.Height != want[1] {
			t.Errorf("official furnace sprite %s = (%v, %t), want %dx%d", path, image, ok, want[0], want[1])
		}
	}
}

func TestGrindstoneGUIHitTargetsAndTexture(t *testing.T) {
	for name, tc := range map[string]struct {
		x, y int
		want GUISlotHit
	}{
		"upper input": {161, 84, GUISlotHit{Type: SlotGrindstoneInput, Index: 0}},
		"lower input": {161, 120, GUISlotHit{Type: SlotGrindstoneInput, Index: 1}},
		"output":      {236, 102, GUISlotHit{Type: SlotGrindstoneOutput}},
		"inventory":   {120, 151, GUISlotHit{Type: SlotInventory, Index: 9}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := HitTestGrindstoneGUI(400, 300, tc.x, tc.y); got != tc.want {
				t.Fatalf("hit test = %#v, want %#v", got, tc.want)
			}
		})
	}
	texture, ok := GetOfficialImage("gui/container/grindstone.png")
	if !ok || texture.Width != 256 || texture.Height != 256 {
		t.Fatalf("official grindstone texture = (%v, %t), want 256x256", texture, ok)
	}
	fb := NewFramebuffer(400, 300)
	fb.DrawGrindstoneGUI(inventory.NewPlayerInventory(), [2]inventory.ItemStack{}, inventory.ItemStack{}, inventory.ItemStack{}, -1, -1)
	const gx, gy = 112, 67
	screenPixel := fb.Color[(gy+30)*fb.Width+gx+5]
	sourcePixel := texture.Pixels[30*texture.Width+5]
	if screenPixel != sourcePixel {
		t.Fatalf("grindstone window background pixel = %#08x, want official texture %#08x", screenPixel, sourcePixel)
	}
	errorSprite, ok := GetOfficialImage("gui/sprites/container/grindstone/error.png")
	if !ok || errorSprite.Width != 28 || errorSprite.Height != 21 {
		t.Fatalf("grindstone error sprite = (%v, %t), want 28x21", errorSprite, ok)
	}
	errorPixel := errorSprite.Pixels[10*errorSprite.Width+14]
	if got := fb.Color[(gy+34+10)*fb.Width+gx+94+14]; got != errorPixel {
		t.Fatalf("empty-result indicator pixel = %#08x, want official error sprite %#08x", got, errorPixel)
	}

	playerInventory := inventory.NewPlayerInventory()
	playerInventory.Slots[9] = inventory.ItemStack{ItemID: inventory.ItemDiamondSword, Count: 1}
	withoutHover := NewFramebuffer(400, 300)
	withoutHover.DrawGrindstoneGUI(playerInventory, [2]inventory.ItemStack{}, inventory.ItemStack{}, inventory.ItemStack{}, -1, -1)
	withHover := NewFramebuffer(400, 300)
	withHover.DrawGrindstoneGUI(playerInventory, [2]inventory.ItemStack{}, inventory.ItemStack{}, inventory.ItemStack{}, 121, 152)
	tooltipDiff := false
	for index := range withHover.Color {
		if withHover.Color[index] != withoutHover.Color[index] {
			tooltipDiff = true
			break
		}
	}
	if !tooltipDiff {
		t.Fatal("hovering the player inventory item did not render a tooltip")
	}
}

func TestCreativePlayerInventoryPreviewRendersAndTracksMouse(t *testing.T) {
	skin, ok := GetOfficialImage("entity/player/steve.png")
	if !ok || skin.Width != 64 || skin.Height != 64 {
		t.Fatalf("embedded official Steve skin = (%v,%t), want a 64x64 texture", skin, ok)
	}
	const width, height = 160, 120
	const centerX, topY, scale = 80, 20, 1
	left := NewFramebuffer(width, height)
	right := NewFramebuffer(width, height)
	vertical := NewFramebuffer(width, height)
	drawCreativePlayerPreview(left, nil, centerX, topY, scale, centerX-20, topY+22)
	drawCreativePlayerPreview(right, nil, centerX, topY, scale, centerX+20, topY+22)
	drawCreativePlayerPreview(vertical, nil, centerX, topY, scale, centerX, topY+40)

	colored := 0
	different := false
	verticalDifferent := false
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			index := y*width + x
			if left.Color[index] != 0 {
				if x < centerX-24*scale || x >= centerX+24*scale || y < topY || y >= topY+45*scale {
					t.Fatalf("preview painted outside its viewport at (%d,%d)", x, y)
				}
				colored++
			}
			if left.Color[index] != right.Color[index] {
				different = true
			}
			if left.Color[index] != vertical.Color[index] {
				verticalDifferent = true
			}
		}
	}
	if colored < 80 {
		t.Fatalf("player preview rendered only %d pixels", colored)
	}
	if !different {
		t.Fatal("player preview did not rotate with the mouse position")
	}
	if !verticalDifferent {
		t.Fatal("player preview did not pitch with the vertical mouse position")
	}
}

func TestCreativePlayerPreviewRendersOfficialArmorMaterials(t *testing.T) {
	for _, material := range []string{"chainmail", "copper", "diamond", "gold", "iron", "leather", "netherite"} {
		for _, layer := range []string{"humanoid", "humanoid_leggings"} {
			texture, ok := GetOfficialImage("entity/equipment/" + layer + "/" + material + ".png")
			if !ok || texture.Width != 64 || texture.Height != 32 {
				t.Errorf("official %s %s texture = (%v,%t), want 64x32", material, layer, texture, ok)
			}
		}
	}
	const width, height = 160, 120
	const centerX, topY, scale = 80, 20, 1
	naked := NewFramebuffer(width, height)
	armored := NewFramebuffer(width, height)
	drawCreativePlayerPreview(naked, nil, centerX, topY, scale, centerX, topY+22)
	inv := &inventory.PlayerInventory{}
	for slot, itemID := range []int32{313, 312, 311, 310} { // boots, leggings, chestplate, helmet
		inv.Armor[slot] = inventory.ItemStack{ItemID: itemID, Count: 1}
	}
	drawCreativePlayerPreview(armored, inv, centerX, topY, scale, centerX, topY+22)
	different := false
	for i := range naked.Color {
		if naked.Color[i] != armored.Color[i] {
			different = true
			break
		}
	}
	if !different {
		t.Fatal("equipped diamond armor did not change the player inventory preview")
	}
}

func TestCreativePlayerSkinLoadsUserConfigAndNormalizesLegacyDimensions(t *testing.T) {
	configDir := t.TempDir()
	skinPath := filepath.Join(configDir, "minecraft-go", "skin.png")
	if err := os.MkdirAll(filepath.Dir(skinPath), 0o755); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	img.SetRGBA(12, 12, color.RGBA{R: 20, G: 90, B: 180, A: 255})
	file, err := os.Create(skinPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, img); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	texture, err := loadCreativePlayerSkinFromConfig(configDir)
	if err != nil {
		t.Fatal(err)
	}
	if got := texture.Sample(12.0/63, 12.0/63); got != 0xFF145AB4 {
		t.Fatalf("custom skin pixel = %#08x, want %#08x", got, uint32(0xFF145AB4))
	}
	legacy := image.NewRGBA(image.Rect(0, 0, 64, 32))
	legacy.SetRGBA(42, 18, color.RGBA{R: 220, G: 40, B: 60, A: 255})
	file, err = os.Create(skinPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, legacy); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	legacyTexture, err := loadCreativePlayerSkinFromConfig(configDir)
	if err != nil || legacyTexture.Width != 64 || legacyTexture.Height != 64 {
		t.Fatalf("legacy skin normalization = (%v,%v), want 64x64", legacyTexture, err)
	}
	if got := legacyTexture.Sample(34.0/63, 50.0/63); got != 0xFFDC283C {
		t.Fatalf("mirrored left arm skin pixel = %#08x, want %#08x", got, uint32(0xFFDC283C))
	}
	invalid := image.NewRGBA(image.Rect(0, 0, 64, 30))
	file, err = os.Create(skinPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, invalid); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := loadCreativePlayerSkinFromConfig(configDir); err == nil {
		t.Fatal("accepted a skin with unsupported dimensions")
	}
}

func TestCreativePlayerSkinModelSidecarAndArmGeometry(t *testing.T) {
	configDir := t.TempDir()
	if slim, err := loadCreativePlayerSkinModelFromConfig(configDir); err != nil || slim {
		t.Fatalf("missing model sidecar=(%v,%v), want classic default", slim, err)
	}
	modelPath := filepath.Join(configDir, "minecraft-go", "skin_model.txt")
	if err := os.MkdirAll(filepath.Dir(modelPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(modelPath, []byte(" Alex \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if slim, err := loadCreativePlayerSkinModelFromConfig(configDir); err != nil || !slim {
		t.Fatalf("Alex model sidecar=(%v,%v), want slim", slim, err)
	}
	if err := os.WriteFile(modelPath, []byte("wide"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadCreativePlayerSkinModelFromConfig(configDir); err == nil {
		t.Fatal("accepted unknown player model")
	}

	classic := creativePlayerArmPreviewBoxes(false)
	slim := creativePlayerArmPreviewBoxes(true)
	if classic[0].half[0] != .125 || classic[0].center[0] != -.375 || slim[0].half[0] != .09375 || slim[0].center[0] != -.34375 {
		t.Fatalf("arm geometry classic=%+v slim=%+v", classic[0], slim[0])
	}
	if classic[0].uvs == slim[0].uvs {
		t.Fatal("slim arm should use its narrower skin UV islands")
	}
}

func TestCreativeSpecialTabsRenderAndHitPlayerInventory(t *testing.T) {
	const width, height = 400, 300
	scale, px, py := creativeGUIOrigin(width, height)
	inv := inventory.NewPlayerInventory()
	presets := inventory.CreativeHotbarPresets{}
	presets[0][0] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 64}

	hotbarTab := creativeTabForCategory(inventory.CreativeHotbar)
	hit := HitTestCreativeInventory(width, height, inventory.CreativeAll, "", 0,
		px+(creativeTabX(hotbarTab)+8)*scale, py+(creativeTabY(hotbarTab)+8)*scale)
	if hit.Type != SlotCreativeTab || hit.Index != int(inventory.CreativeHotbar) {
		t.Fatalf("hotbar preset tab hit = %+v", hit)
	}
	hit = HitTestCreativeInventory(width, height, inventory.CreativeHotbar, "", 0, px+10*scale, py+19*scale, presets)
	if hit.Type != SlotCreativeItem || hit.Index != 0 {
		t.Fatalf("first hotbar preset item hit = %+v", hit)
	}
	if got := len(creativeHotbarItems(presets)); got != 81 {
		t.Fatalf("hotbar preset tab has %d cells, want 81", got)
	}

	invTab := creativeTabForCategory(inventory.CreativeInventory)
	hit = HitTestCreativeInventory(width, height, inventory.CreativeAll, "", 0,
		px+(creativeTabX(invTab)+8)*scale, py+(creativeTabY(invTab)+8)*scale)
	if hit.Type != SlotCreativeTab || hit.Index != int(inventory.CreativeInventory) {
		t.Fatalf("player inventory tab hit = %+v", hit)
	}
	hit = HitTestCreativeInventory(width, height, inventory.CreativeInventory, "", 0, px+10*scale, py+55*scale)
	if hit.Type != SlotInventory || hit.Index != 9 {
		t.Fatalf("first main inventory slot hit = %+v, want slot 9", hit)
	}
	hit = HitTestCreativeInventory(width, height, inventory.CreativeInventory, "", 0, px+(creativeArmorSlotPositions[0][0]+8)*scale, py+(creativeArmorSlotPositions[0][1]+8)*scale)
	if hit.Type != SlotCreativeArmor || hit.Index != 0 {
		t.Fatalf("boots armor slot hit = %+v", hit)
	}
	hit = HitTestCreativeInventory(width, height, inventory.CreativeInventory, "", 0, px+174*scale, py+113*scale)
	if hit.Type != SlotCreativeTrash {
		t.Fatalf("trash slot hit = %+v", hit)
	}

	fb := NewFramebuffer(width, height)
	fb.DrawCreativeInventoryGUI(inv, inventory.ItemStack{}, inventory.CreativeHotbar, "", 0, -1, -1, presets)
	fb.DrawCreativeInventoryGUI(inv, inventory.ItemStack{}, inventory.CreativeInventory, "", 0, -1, -1, presets)
}

func TestCreativeTabHitboxesMatchOfficialSpriteBounds(t *testing.T) {
	const width, height = 400, 300
	scale, px, py := creativeGUIOrigin(width, height)
	for _, category := range []inventory.CreativeCategory{inventory.CreativeBlocks, inventory.CreativeInventory} {
		tab := creativeTabForCategory(category)
		x := px + (creativeTabX(tab)+13)*scale
		for _, offset := range []int{0, 31} {
			y := py + (creativeTabY(tab)+offset)*scale
			hit := HitTestCreativeInventory(width, height, inventory.CreativeAll, "", 0, x, y)
			if hit.Type != SlotCreativeTab || hit.Index != int(category) {
				t.Errorf("tab %d sprite-edge hit at y offset %d = %+v", category, offset, hit)
			}
		}
	}
}

func creativeTabForCategory(category inventory.CreativeCategory) creativeTabLayout {
	for _, tab := range creativeTabs {
		if tab.category == category {
			return tab
		}
	}
	return creativeTabLayout{}
}

func TestVisualScreenRenders(t *testing.T) {
	fb := NewFramebuffer(400, 300)
	worlds := []WorldInfo{
		{DirName: "BENCHMARK_WORLD", LevelName: "BENCHMARK", GameMode: 0, LastTime: time.Now()},
	}
	fb.DrawWorldSelectScreen(worlds, 0, 200, 280)

	// Verify framebuffer is not blank
	nonZero := 0
	for _, c := range fb.Color {
		if c != 0 {
			nonZero++
		}
	}
	if nonZero < 1000 {
		t.Fatalf("framebuffer has too few rendered pixels: %d", nonZero)
	}

	// 2. Render Title Screen
	fbTitle := NewFramebuffer(400, 300)
	fbTitle.DrawTitleScreen(200, 160)
	nonZeroTitle := 0
	for _, c := range fbTitle.Color {
		if c != 0 {
			nonZeroTitle++
		}
	}
	if nonZeroTitle < 1000 {
		t.Fatalf("title screen framebuffer has too few rendered pixels: %d", nonZeroTitle)
	}

	// 3. Render New World Screen
	fbNew := NewFramebuffer(400, 300)
	fbNew.DrawNewWorldScreen("新世界", 0, "", 0, 200, 200)
	nonZeroNew := 0
	for _, c := range fbNew.Color {
		if c != 0 {
			nonZeroNew++
		}
	}
	if nonZeroNew < 1000 {
		t.Fatalf("new world screen framebuffer has too few rendered pixels: %d", nonZeroNew)
	}
}
