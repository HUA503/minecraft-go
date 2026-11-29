# Java 26.3 parity tracker

Last checked: 2026-11-29 against the project's `vanillaCreativeTabOrder` and the local Java 26.3 client assets.

## Current batch

- Added all 16 colored vanilla beds to the Functional and Decoration tabs. Beds have unique registry-backed items, official color textures, one-item stacks, matching-wool recipes with homogeneous planks, white-bed dye recipes, two-part placement/removal, support loss handling, mattress-and-leg section geometry, nighttime sleep with a safe adjacent respawn point, and non-Overworld explosion behavior. Renderer side textures now follow each facing variant's vanilla rotation, colored beds use their own side textures on visible leg faces, and correctly paired halves hide the mattress seam. Existing straw-bed state IDs and its one-use behavior remain compatible. The 3D bed model and inventory icon are still approximations: exact per-face UV mapping and pillow/headboard geometry are incomplete, sleep pose/weather/multiplayer sleep consensus are absent, and explosion resistance/damage are simplified.
- Fixed legacy chunk read failures caused by serializing every edited block twice: its complete state array and a `ModifiedBlocks` list containing five NBT nodes per edited block. New saves omit that redundant list, while the decoder now accepts the maximum valid legacy list (bounded by chunk capacity and NBT byte/list limits). The server rebuilds its login-sync delta by comparing the loaded spawn chunk to the initial spawn terrain, including removed blocks. Regressions round-trip 20,001 legacy edits, check new snapshots omit the duplicate list, and cover persisted multiplayer placement after a server restart. This addresses the `NBT tag count exceeds maximum 100000` failure mode without regenerating unreadable chunks.
- Normal world exit now serializes the offhand stack using the same inventory snapshot helper as periodic autosave. Before this fix, quitting after changing the offhand could overwrite the last autosave without that item. A save/restore regression covers the reserved Java offhand slot and item metadata.
- The dedicated server now flushes dirty chunks once per minute while running; shutdown stops and joins the autosave worker before the final flush and closing region files. Autosave startup and shutdown synchronize so a concurrent stop cannot race a wait-group registration. Regressions read a changed chunk from storage before shutdown and race autosave startup against stop.
- Replaced the Multiplayer title-button loopback shortcut with a saved-server browser, add/edit/delete forms, direct-connect entry and non-blocking connection attempt. Server endpoints are stored in the per-user `minecraft-go/servers.json`; the UI does not implement vanilla server ping/status icons, resource-pack prompts, LAN discovery or full 26.3 screenshot parity. Small-window draw/hit-region coverage was added.
- Added the eight missing tree-leaf items (jungle, acacia, dark oak, mangrove, cherry, pale oak and both azalea leaf types) and ten sapling items (spruce, birch, jungle, acacia, dark oak, mangrove propagule, cherry, pale oak and both azalea types).
- The items appear in the Natural creative tab and use bundled 26.3 block textures. Saplings can be placed on supported soil; they use crossed-plane rendering and are replaceable. Leaves use cutout cube rendering, drop their corresponding sapling chance when broken normally, and drop themselves with shears. Unsupported saplings are removed when the soil is mined.
- Sapling growth, tree-specific generation, leaf distance/persistence/decay, exact loot probabilities and drops for sticks/apples are not implemented. These entries therefore do not mean tree ecology matches vanilla.
- Azalea bushes currently share the generic sapling crossed-plane renderer; their 26.3 multipart bush model and distinct top/side/plant geometry still need implementation.
- Added the Java 26.3 shelf mushroom in commit `b352209`: two size stages, side support/facing, bone-meal growth, stage-specific drops, rabbit-stew recipe and bed-style rebound on landing (sneaking suppresses the rebound). The dedicated bounce sound and wandering-trader offers remain missing.
- Red-shrub bone-meal spreading was already implemented. Its spread placement and survival bone-meal consumption now commit under one simulation lock, so concurrent uses cannot place multiple shrubs from one item; regression coverage checks simultaneous use.
- The creative catalog contains 1,081 unique registry items after collapsing five legacy/custom-ID aliases (dandelion, poppy, prismarine, deepslate, white terracotta). The latest mapping audit still finds 409 unmatched creative-tab references; many are family selectors, but the unmatched spawn eggs and block/item definitions remain substantial parity gaps. Existing entries retain their canonical behavior-backed definitions; seven recently added mushrooms/Nether plants use official textures, crossed-plane rendering, soil support checks and self-drops; any two tagged mushrooms plus a bowl craft mushroom stew, including identical mushrooms, and crafting returns the bowl. Mushroom light/moisture limits and mushroom/fungus growth are not implemented.
- Added dandelion and poppy to the Natural tab with the official block textures, item sprites, plant placement rules, instant break and self-drops. Each now crafts into its vanilla dye. Bone-meal world-generation behavior remains unimplemented.
- Added the wither rose with its official item/block texture, plant placement and self-drop. Contact applies Wither and periodic damage to players and modeled non-undead mobs; zombies and skeletons are immune. Other mob families and effects beyond the currently mapped UI subset remain incomplete.
- Added the Java 26.3 inventory status-effect panel to creative inventory and crafting screens. It uses the original nine-slice panel and icons for the eight currently simulated player effects, displays amplifier and remaining time, and collapses to icon-only at narrow widths. Effects outside this currently mapped set are intentionally not shown; ambient-effect visuals, hover details, all vanilla effect icons, and full screenshot comparison remain incomplete.
- Added all 16 dyed concrete-powder items with Java 26.3 textures and dye recipes. They fall through replaceable blocks in the current simulation and harden beside water into the matching concrete color.
- The 16 powder colors now sort at the vanilla concrete-powder group position in Java's dye-color order instead of falling to the end of the tab.
- Concrete-powder falling currently advances one block per game tick and does not create Java falling-block entities or preserve their full landing/drop behavior. This is functional coverage, not exact parity.
- Powder block-tick state is rebuilt from block data when chunks load and is isolated per dimension, so save/reload or dimension switches do not silently stop or misapply pending falls. Added regression coverage for both paths.

## Direct creative-tab mapping gaps

The table counts references in the official category lists that have no matching local registry entry. Items present in more than one tab count more than once. Some unmatched names are family selectors rather than concrete items (for example wool, carpet, beds and banners), so 411 is not a count of 411 missing item variants; those selectors need expansion before reporting a true concrete-item coverage percentage. It measures catalog mapping only; it does not establish correct textures, behavior or stack limits.

| Category | Java 26.3 entries | Unmapped references |
|---|---:|---:|
| Building Blocks | 387 | 0 |
| Colored Blocks | 177 | 11 |
| Natural | 254 | 79 |
| Functional | 164 | 106 |
| Redstone | 67 | 39 |
| Tools & Utilities | 118 | 73 |
| Combat | 78 | 19 |
| Food & Drinks | 45 | 3 |
| Ingredients | 151 | 0 |
| Spawn Eggs | 89 | 79 |
| **Total references** | **1,530** | **409** |

## UI and runtime gaps

- The title screen now uses the official Java 26.3 logo, edition mark, normal/hover/disabled button textures, language/accessibility/friends icons, and six 1024x1024 panorama faces. Its projection follows the 26.3 renderer's 85-degree FOV, 190-degree X transform, and 2-degree-per-second Y spin. The 26.3 menu geometry is present. The Options page now supports a persisted Auto/manual GUI-scale setting shared by rendering and hit testing. Online, Friends, Language and Accessibility remain disabled because their backing services/screens are not implemented. Cubemap row/face orientation and full screenshot parity still need direct comparison.
- Creative inventory panel, representative tab textures, status-effect panel and icons use Java 26.3 assets; tab positions and hit regions have source-level checks. A full Java-client screenshot comparison at matching resolution and UI scale has not been completed, so pixel parity is unverified.
- Search/catalog counts, mouse behavior, tooltips, scrolling, player preview, other inventory screens, fonts and UI scaling still need visual and interaction comparison against 26.3.
- Rendering, items and blocks still have the tab-mapping gaps above; registered items are not necessarily behavior-complete.
- The local `%APPDATA%/minecraft-go/crash.log` ends at 2026-11-23 and records a 3-second client UI stall: `Engine.Tick` held the engine mutex while natural spawning called the public mutex-taking `SpawnMob`. Current tick code uses the lock-aware `spawnMobLocked`; its deadlock regression passed 100 consecutive runs. Region corruption/interrupted-commit recovery cases passed 20 consecutive runs. These checks verify the logged failure path and deterministic storage cases, not all gameplay crashes or long-session stability.
- Added fuzz targets for uncompressed NBT, zlib-compressed NBT, and chunk schema decoding, all on world-save load paths. Three 15-second Windows runs exercised approximately 652,000, 3,412,000, and 1,352,000 inputs without a panic or failing case. This improves coverage of malformed saves; it does not prove long-session stability or race freedom.
- Go's race detector could not run in this Windows environment: `CGO_ENABLED=0`, with no `gcc` available on `PATH`. Race-level verification remains open.
- Save recovery beyond tested region scenarios, renderer stability and long-session behavior remain open verification areas.
- The `smelt_iron` advancement now unlocks when an iron ingot is successfully collected from the furnace output; a blocked cursor leaves the output intact and does not unlock it. Pickup and crafting already feed the item-criterion helper. The advancement tree is still only a small hardcoded subset, with missing vanilla criteria, recipes, multiplayer sync and presentation details.
- Achievements/advancements, multiplayer synchronization, complete entity ecology, world generation and protocol interoperability are not at vanilla parity.

## Verification log

- 2026-11-29: `go test -count=1 ./...`, `go build ./...`, and Windows/amd64 `go build ./...` passed without launching the GUI. The natural-spawn deadlock regression passed 100 repetitions; interrupted region commit, failed-save dirty retention, and invalid-journal preservation tests passed 20 repetitions. The local `crash.log` has no entry newer than 2026-11-23, so there is no new crash stack to target; this does not establish long-session GUI stability.
- 2026-11-29 colored-bed batch: full `go test -count=1 ./...`, native and Windows/amd64 builds, `go vet ./...`, and the focused bed inventory/simulation/render tests passed. The GUI was not launched.
- 2026-11-29 bed-render batch: `go test -count=1 ./...`, native and Windows/amd64 builds, `go vet ./...`, and focused bed inventory/render checks passed, including directional texture registration and paired-half seam culling. The GUI was not launched.
- 2026-11-29 bed-facing follow-up: corrected side-texture direction to follow the 26.3 blockstate rotations and head/foot model texture mapping; bed leg faces now use matching colored-bed textures. Regression coverage checks all 16 colors, both halves and four facings, plus the paired-half seam. `go test -count=1 ./...`, native and Windows/amd64 builds, and `go vet ./...` passed. The GUI was not launched.
- 2026-11-29 save-decoder robustness batch: 15-second fuzz runs for `Unmarshal`, `ReadZlib`, and `ChunkFromNBT` completed about 5.41 million total cases without a crash or failing input. `go test -count=1 ./...`, native and Windows/amd64 builds, and `go vet ./...` passed; the GUI was not launched.
- 2026-11-29 advancement-trigger batch: collecting a smelted iron ingot from the furnace now records the item criterion, and rejected collection leaves both cursor and output unchanged. Focused success/failure regressions added; GUI was not launched.
- 2026-11-29 offhand persistence batch: normal exit and periodic autosave now share the same inventory-stack serializer, retaining the offhand item in the reserved player slot. Save/restore regression and full verification passed; GUI was not launched.
- 2026-11-29 server autosave batch: added a one-minute dirty-chunk flush loop and shutdown ordering that drains it before the final world flush. Tests verify a changed chunk is readable from storage before shutdown and race autosave startup against stop; GUI was not launched.
