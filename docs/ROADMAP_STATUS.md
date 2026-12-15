# Minecraft-go parity and stability status

This file records the current implementation boundary between work batches.
It is not a claim of vanilla parity.

## Terrain day/night light modulation (2026-12-15)

- Opaque and translucent terrain now receive a smooth sky-brightness multiplier synchronized with the sky's sunset/night/sunrise intervals. Daylight keeps the existing face and ambient-occlusion shading; nighttime uses a visible ambient floor. Boundary tests cover all transitions and wrapped negative world times.
- This is a global terrain brightness pass, not Java's per-block sky/block light engine. Caves do not yet receive spatially propagated skylight, emissive blocks do not cast light, and light updates do not spread between blocks.

## Colored banner increment (2026-12-15)

- Added all 16 colored banners to the Decoration and Functional creative selectors, with color-specific item silhouettes, wool-derived cloth textures, standing rotation and wall-facing block states, Java palette names, placement support checks, support-loss drops, and state-to-item mapping. The family-expansion test now requires every expanded item to exist; inventory, simulation, NBT and render tests cover all colors, orientations, support loss and textures.
- Pattern layers, banner block-entity pattern NBT and shield/banner rendering are not implemented; the cloth is currently a single-color wool-textured panel and the post/cloth geometry remains an approximation. The GUI was not opened.

## Early story advancement chain (2026-12-15)

- Added the vanilla `craft_planks`, `build_workbench`, and `time_to_mine` nodes and item-based triggers. The Minecraft story tree now places `mine_stone` after `time_to_mine` and `upgrade_tools` after `mine_stone`; obtaining logs, any registered wood planks, a crafting table, and a wooden pickaxe each unlocks the matching step.
- This only repairs the early story branch and parent layout. Most vanilla advancements, criterion-level progress, toast/icon fidelity and non-story tab coverage remain incomplete. Verification is headless; no game window was opened.

## Stray mob increment (2026-12-15)

- The existing Stray spawn egg now creates a persisted `minecraft:stray` mob. It shares the implemented skeleton hostile pursuit and daylight-burning behavior, uses the bundled Stray texture with the skeleton model, counts toward hostile/spawn caps and sculk XP, and drops bones/arrows. Headless tests cover spawn-egg use, mob identity round-trip, drops, daylight damage, and combat-safe overlap.
- This is a basic skeleton-family approximation: bow use, tipped-slowness arrows, cold-biome natural spawning, Stray overlay layers, exact loot rolls/equipment and model comparison remain incomplete. No client window was opened.

## Husk mob increment (2026-12-15)

- The Husk spawn egg now creates a persisted `minecraft:husk` mob. It reuses zombie pursuit and geometry, is counted as hostile and awards sculk XP, drops rotten flesh, uses the bundled Husk texture, and correctly avoids skeleton/zombie daylight burning. Spawn egg, identity/drop, texture and sunlight behavior have headless regressions.

## Zombie villager mob increment (2026-12-15)

- The Zombie Villager spawn egg now creates a `minecraft:zombie_villager` entity. It uses the zombie pursuit/model path, burns in daylight, drops rotten flesh, persists under its vanilla entity ID, and participates in hostile counts, sculk XP, and kill-a-mob advancement. Headless regressions cover spawn/egg consumption, save identity/drop, daylight damage, and advancement eligibility.
- The Stray, Husk, and Zombie Villager variant textures are now embedded in the client binary rather than relying on the ignored local `assets/` directory; a regression reads each texture from the embedded filesystem and checks its decoded dimensions. This makes these variants reproducible from a clean clone. The zombie-villager model still reuses generic zombie geometry. This is not a full villager implementation: curing, profession/biome clothing variants, villager conversion, gossip, trading, and village behavior remain unsupported. No in-game visual check was done because the game window was not opened.
- The Zombie Villager render adds the characteristic nose using the dedicated texture UVs and emits it through the headless renderer test. Body/arm pose still uses the simplified zombie model; geometry and animation need in-game comparison.

## Cave spider mob increment (2026-12-15)

- Cave spider spawn eggs now create persisted `minecraft:cave_spider` entities with the bundled vanilla cave-spider texture, a scaled spider model, 12 health, spider drops, and spider pursuit/climbing behavior. Unlike ordinary spiders, cave spiders remain hostile in daylight. Melee attacks apply poison for 7 seconds on Normal and 15 seconds on Hard, and none on Easy; shield-blocked hits do not apply effects. Tests cover spawn/egg consumption, entity identity/drops, and difficulty-specific attacks.
- Cave spiders are not added to generic natural spawning because vanilla cave spiders are tied to mineshaft spawning. Structure-aware spawning, exact damage/poison rules against armor and immunity, and in-game visual verification remain follow-ups.
- Hunger attacks, water conversion immunity, desert-biome natural spawning, exact model/loot and Java comparison remain incomplete. No client window was opened.

## Bell projectile interaction (2026-12-15)

- Thrown tridents now trigger the existing world-level `bell_ring` event when their collision ray hits a bell. The multiplayer server now echoes the validated event to the triggering player as well as peers. Clients use the event for sound and a short damped bell-body swing while keeping the support bracket fixed; this is a procedural approximation, not the Java model animation. Wall brackets now occupy the edge indicated by the wall-facing/support state. Headless simulation, server-broadcast and client transform tests pass; the client was not opened.
- Remaining bell gaps include arrows and other projectile types, vanilla sound assets, raid/villager signaling, exact model/UV and swing comparison, and wall double-attachment rules.

## Written and enchanted books (2026-12-15)

- Added `minecraft:written_book` and `minecraft:enchanted_book` to the Tools creative catalog with their bundled Java item icons, canonical registry names, and single-item stack limits. Chiseled bookshelves now accept these alongside ordinary books and writable books; slot insertion preserves item components through the existing inventory and block-entity persistence paths.
- The catalog now contains 1,453 unique entries. The Java tab-reference audit checks 1,567 references and reports 71 unmatched names: 55 direct item/block names and 16 dynamic family selectors.
- Creating/editing written-book content, enchanting books, and full component editing remain unimplemented. The game window was not opened.

## Save safety and streaming (2026-12-15)

- A failed simulation tick prevents both autosave and unload from snapshotting damaged state. A tick failure during detached disk I/O leaves live data dirty and resident. A write already in flight can still finish with its earlier snapshot.
- Chunks loaded from disk or committed by the engine keep their authority over late generation results, including empty regions and edited terrain. Block edits reject retired chunk pointers. Unloading removes inactive container and circuit state. Legacy furnace contents migrate to the chunk before eviction.
- The stream queue deduplicates running jobs and tracks failed loads and unloads separately with a 30-second retry delay. The only recovered client UI-stall stack is from 2026-11-23 and shows `Tick → SpawnMob` recursively taking the engine mutex; commit `18969f8` removed that call path and the current tick-60 regression exercises it. The separate 2026-11-18 Windows AppHang has no dump, and no newer crash log is available to diagnose later reports. No interactive window was opened.
- Player item component NBT is cloned under a shared node budget before background autosave or level save; malformed/deep data aborts the level write. Shutdown now bounds the wait for active chunk-stream jobs and leaves the world and region handles available for retry if they do not finish in time.
- Follow-up tests cover the bounded shutdown path and ensure storage stays usable until the worker becomes idle. The race detector was attempted with an available cross C compiler, but its Windows runtime does not link in this toolchain. This does not substitute for a runtime race audit on a supported host.

## Flower pot contents (2026-12-15)

- Added 39 separate project block states and Java `potted_*` registry names for pottable flower, sapling, mushroom, fungus, root and other plant items represented in the catalog, including poplar sapling, golden dandelion and `potted_azalea_bush`. States round-trip through chunk block-state NBT and share the vanilla pot collision shell. Right-clicking an empty pot with a supported plant consumes one item in survival and plants it; right-clicking a filled pot returns the plant. Breaking a filled pot returns both the pot and its plant. Creative use does not consume the held plant. Potted block states remain absent from creative inventory.
- The renderer draws the existing open pot mesh and adds scaled crossed quads for the plant. This is a usable visual approximation; exact per-plant Java model geometry, the separate fern item mapping, runtime visual comparison and sound parity remain open. The game window was not opened. Focused inventory, simulation and renderer tests pass.
- Catalog size remains 1,429. The Java 26.3 direct-tab audit still has 77 unmapped references (61 direct names and 16 dynamic family selectors); flower pot states do not add catalog entries.

## Husbandry advancement hierarchy (2026-12-15)

- Added the vanilla `minecraft:husbandry/root` node (“The Parrots and the Bats”) and corrected `plant_seed` and `balanced_diet` to be sibling children of that root. A successfully consumed registered food or drink unlocks the root; cake and non-consumable items do not. Balanced Diet still tracks its exact separate 40-food criterion set. Headless client tests cover the graph and trigger boundary. The remaining Java Husbandry advancements, toast art/timing, descriptions, rewards and runtime visual comparison remain incomplete; GUI was not opened.

## Trident advancement trigger (2026-12-15)

- Added the vanilla Adventure advancement `minecraft:adventure/throw_trident` (“抖包袱”). A successful trident hit emits a thrower-scoped simulation event; the local client grants the advancement only when the owner is the local player. Simulation/client tests cover the hit, event ownership, graph parent and other-player rejection. Other projectile advancements and complete Adventure criteria remain open; GUI was not opened.

## End advancement hierarchy (2026-12-15)

- Entering the End now unlocks the vanilla `minecraft:end/root` (“The End?”) as well as the Minecraft story entry. `minecraft:end/kill_dragon` is placed beneath that root and remains locked on dimension entry. A headless client regression verifies the root, child relationship and kill criterion boundary; the window was not opened.

## Comparator and circuit updates (2026-12-15)

- The creative catalog contains 1,429 unique entries. Comparators support a two-tick delay, directional comparison and subtraction, paired chests across chunk edges, barrels, hoppers, furnaces, composters and cakes. Wire strengths decay from the source value. Local save files retain analog output. A palette without the project runtime ID needs a simulation update to recompute it.
- Tests exercise four placement directions, top-face restrictions, support loss, lamp state and drop, mesh orientation and reload. Further work includes timings across unloaded chunk borders, indirect power, additional analog inputs and broader circuit interactions. The catalog audit measures name coverage only.
- The saved-hotbar picker exposes all 81 preset slots. Scroll input, thumb dragging, drawing and hit testing now agree on the last reachable row; empty slots there can receive and return an item.

## Target block starter behavior (2026-12-12)

- Added the target block to the Redstone creative catalog (catalog size 1,427; the Java 26.3 creative-reference audit has 79 unmapped entries: 63 direct names and 16 family selectors). Target `power` values 0–15 round-trip through Java block-state NBT, the item places and drops as a target, and bundled `target_top`/`target_side` textures drive block rendering and the inventory icon.
- A trident hit now produces a 20-tick pulse, roughly maps distance from face center to power 1–15, resets after the pulse, and can power adjacent repeaters and redstone lamps. It does not directly power redstone dust. Reloaded powered targets re-arm a one-tick reset to avoid permanently latched pulses.
- This is partial behavior: only tridents trigger it (arrows and other projectiles do not); hit-strength mapping is approximate; observer updates, exact vanilla signal rules and visual comparison remain open. Full application tests/build/vet are recorded per batch; GUI was not opened.

## Redstone wire starter circuit (2026-12-12)

- The existing redstone dust inventory item can now be placed as `minecraft:redstone_wire`. It stores Java-compatible `power` and four horizontal connection properties, has flat connected geometry and vanilla dust line textures, requires solid support, drops dust when unsupported, and round-trips through block-state NBT. The simulation indexes wire positions when blocks change and when chunks load, propagates signal strength with 1-point dust decay, and updates adjacent redstone lamps. Levers, buttons, pressure plates, redstone blocks, and lit redstone torches can source the wire network.
- This is a starter circuit model, not full Java redstone parity: comparators, observers, pistons, vertical power rules beyond wire climbing, strong/weak power, quasi-connectivity, and most redstone consumers remain unimplemented. Dust texture color currently switches between the bundled off/on line textures instead of matching all 16 power colors. GUI was not opened.

## Repeater starter behavior (2026-12-12)

- Added the repeater to the Redstone creative catalog with the bundled item and on/off block textures, partial model and collision bounds, support checks and drops, delay cycling (1–4), sided output, side lock state, state NBT round trips, and chunk-load indexing. Repeaters schedule on/off transitions at the selected delay and can feed wires and redstone lamps. Creative catalog size is 1,426; the 1,565-reference audit now has 80 unmapped entries (64 direct names and 16 family selectors).
- This remains an approximation: repeater lock/input edge cases, scheduled tick persistence while chunks unload, exact vanilla model/UVs and sound, and broader redstone update ordering need more parity work. Comparators, observers, pistons and most redstone components are still missing. GUI was not opened; native-client crash root cause remains unconfirmed.

## Lever interaction and geometry batch (2026-12-12)

- Added the lever item to creative inventory and implemented floor, ceiling, and wall block states, support checks, right-click toggling, lever texture lookup, partial world and item-preview geometry, non-solid movement behavior, hardness, and Java block-state NBT round trips. The catalog size and creative audit figures in this historical entry were superseded by the redstone batches above.
- Lever state changes are saved as block states and sent to multiplayer clients. The lever model boxes are a simplified geometric approximation and still need visual parity review.
- Verification is headless; no game window was opened. Native-client crash root cause remains unconfirmed; this change does not claim to fix it.

## Suspicious gravel catalog increment (2026-12-12)

- Added `minecraft:suspicious_gravel` to the Functional creative catalog with the bundled vanilla suspicious-gravel texture, canonical block-state NBT name, shovel mining properties, and gravel drops. The catalog now contains 1,424 entries; the reference audit has 82 unmapped entries (66 direct names plus 16 family selectors), down from 83.
- Headless inventory, rendering-asset, placement, harvest and NBT round-trip regressions pass. This matches the existing suspicious-sand behavior boundary; archaeology brushing, loot-table outcomes, particles and sound remain unimplemented. GUI was not opened.

## Infested stone catalog increment (2026-12-12)

- Added all seven Java infested stone variants to the Functional creative tab: stone, cobblestone, stone bricks, mossy/cracked/chiseled stone bricks, and deepslate. They use their vanilla host block textures, place and save under their canonical Java block names, suppress block drops, and use their distinct vanilla hardness values (0.75 stone/bricks, 1 cobblestone, 1.5 deepslate). Catalog size is 1,423; the 1,565-reference creative audit has 83 unmapped references (67 direct names and 16 dynamic family selectors), down from 90.
- Added a Silverfish mob type with Java entity identity and chunk persistence, the official bundled texture, a small segmented client model, hostile pursuit/melee behavior, 8 health, 5 experience, trident targeting height, and silverfish spawn-egg use. Breaking an infested block in survival/adventure releases one silverfish; creative and peaceful mode suppress release, and the block itself never drops. Hitting a silverfish now awakens loaded infested blocks in the surrounding area, replacing each with its host block and releasing another silverfish. An idle silverfish can also enter an adjacent compatible block when `mobGriefing` is enabled; that change is saved as an infested block and the mob is removed. One-hit kills suppress calls for help. Headless tests cover these paths, AI damage, entity NBT, spawn-egg mapping, and catalog identity.
- Still incomplete: exact silverfish anatomy/UVs and movement, Silk Touch behavior, randomized call-for-help and hide-target rules, sounds/particles, `doTileDrops`, and Java runtime comparison. The `mobGriefing` gamerule now persists through client and server world saves (legacy worlds default to true), but it is not exposed in a world settings screen or server command. No game window was opened. The reported client crash remains unconfirmed and is not fixed by this batch.
- Full `go test ./...`, `go build ./...`, `go vet ./...`, and `git diff --check` passed without opening the game window.

## Wood-sign increment (2026-12-12)

- All 26 wood sign and hanging sign items appear in the Functional creative catalog with canonical names, localized names, bundled vanilla item icons, and stack size 16. Thirteen standing sign items can now be placed as standing or wall signs on solid support. Their 16 rotations/four facings and waterlogged bit round-trip through Java block-state NBT; wet signs retain water when broken, and signs drop when their support is removed. Standing models render a board and post; wall models render a board.
- A follow-up adds ceiling-mounted and wall-mounted hanging-sign states for all 13 wood variants, Java block names and block-state NBT, plank-and-chain/bracket meshes, V-chain selection for fences/chains/sneaking, support-loss drops for ceiling chains, and wall brackets that remain after their source block is removed. Sign text has a simulation API for four Unicode lines on both sides, Java-style `front_text`/`back_text` NBT, blank entities on placement and cleanup on replacement. Editing changes only message lists, preserving side color/glow and extension fields. The local client opens an editor on right-click; Enter/arrow keys select lines, Tab switches faces, and Esc saves/closes. Plain text renders onto visible boards with depth testing and the 16 standard sign colors; glowing text gets a brighter approximation. The editor cannot yet change color/glow, and rich components are unsupported. The project's multiplayer protocol carries bounded sign updates, validates six-block interaction range, persists accepted edits, broadcasts them, and sends edited sign data during login sync. This remains project-specific, not vanilla-server interoperability. Runtime visual comparison remains incomplete. Headless simulation, input, protocol, authorization and projection tests pass. Catalog remains at 1,415 items, with 92 unmatched entries in the 1,565-reference Java 26.3 tab audit (76 direct names plus 16 family selectors). GUI was not opened.
- Editing a side now changes only its `messages` and `filtered_messages`, preserving existing color, glow and extension fields. A regression verifies metadata survives text edits. Full Go tests, build and vet pass; no game window was opened.

## Functional catalog and lightning rod increment (2026-12-12)

- Added the lightning rod to the Functional and Redstone creative tabs with the bundled vanilla item/block texture. It places in all six directions, uses a two-part shaft/foot collision and mesh model, drops as the same item, and preserves `facing`, `powered`, and `waterlogged` in Java-named block-state NBT. Powered states select the bundled `lightning_rod_on` texture. Catalog size is now 1,416; the Java 26.3 direct-reference audit has 90 remaining unmapped references (74 concrete names and 16 dynamic family selectors), down from 92.
- Known gaps for this block: no lightning-strike attraction/redirect behavior, redstone signal behavior, water flow interaction, or exact vanilla model/UV verification. The saved `powered` bit and powered texture are representable, but the simulation does not currently drive them.
- Verification is headless; no game window was opened. The user's historical native-client crash remains unconfirmed because the local crash log contains only CLI shutdowns and deliberate panic-test traces, with no native-client stack.

## Stability batch: world session locks (2026-12-11)

- Save managers now hold an OS-backed exclusive lock on the world's `session.lock` for their lifetime, write the Java-compatible UTF-8 snowman marker, and reject a second independent process opening the same save. Dimension managers share a ref-counted lock so closing one dimension cannot release the save while another remains active.
- Added Windows `LockFileEx` and Unix `fcntl` record-lock implementations, plus a clear `ErrWorldAlreadyOpen` error and a cross-process regression test. This prevents two project instances from concurrently writing the same save; it does not yet lock non-world standalone caches or provide an automatic stale-lock recovery mechanism (the OS releases locks when a process exits).
- Engine storage cleanup is now explicit across storage-backed tests, and the restart journey closes dimension storage before reopening the save. This matches production client/server shutdown paths, which already call `CloseStorage`.
- `go test ./...`, `go build ./...`, `go vet ./...`, `git diff --check`, and Linux cross-compilation of `pkg/world` pass. No GUI was opened.

## Stability batch: transactional chunk entity restore (2026-12-11)

- Chunk loading restores several persisted runtime entity types in sequence. A malformed later entity could previously fail the load after earlier restorers had already inserted furnaces, hoppers, campfires, item frames, drops, mobs, or composter timers into the live simulation. A later save/retry could then keep or resurrect data from a chunk that had been rejected.
- Chunk entity restoration now snapshots the affected chunk's existing runtime records and ID allocators under the simulation locks, runs all restorers before exposing the chunk, and rolls the snapshot back on any error. The snapshot is chunk-scoped so it does not copy the world's full entity maps. A regression covers both a malformed later campfire and a malformed item entity that fails after campfires have restored, then repairs and saves the chunk to ensure rejected state does not leak into persistence.
- Targeted regression, `go test ./...`, `go build ./...`, `go vet ./...`, and `git diff --check` pass using temporary app/config directories. No game window was opened. Other entity restore call paths and the reported native-client crash still need continued investigation.

## Stability follow-up: restore panic cleanup (2026-12-11)

- The chunk loader now defers releasing the simulation mutex, and the entity-restore transaction converts an unexpected restore panic into a chunk-load error after rolling back the affected chunk's runtime state. This prevents a malformed or unexpectedly shaped block-entity payload from permanently wedging later simulation access.
- Added an injected-panic regression that mutates campfire runtime state before panicking and verifies both the error result and rollback. This protects the transaction boundary; it does not establish the root cause of the historical native-client hang.

## Chest parity work: inventory primitive (2026-12-11)

- Added a 27-slot ordinary-chest inventory model with compatible-stack merging, bounded extraction, quick transfer to/from player inventory, bundle validation, and rejection of malformed item stacks.
- Follow-up batch below now connects the model to simulation storage and the single-chest client screen. Double-chest pairing and multiplayer synchronization remain incomplete.
- Local diagnostics review found one Windows WER `AppHangB1` event for `bin/client.exe` on 2026-11-18 (HangType `Unknown`, application version `0.0.0.0`); its archived `Report.wer` contains no thread stack or crash dump. The user crash log through 2026-12-11 contains normal CLI shutdowns and deliberate panic-test entries, but no real-client panic stack. This confirms a historical unresponsive-client event, not its code-level cause.
- Follow-up completed below: client movement no longer performs lazy disk loads. Other client-thread loading paths and the historical crash's causal stack still require investigation.

## Stability batch: client movement avoids disk loads (2026-12-11)

- Client-controlled movement now resolves cobweb/honey behavior, block collision, landing effects, and feet-fluid checks through a memory-only block lookup. An absent chunk is treated as a temporary solid boundary; normal simulation APIs retain their existing lazy-load behavior.
- Added a headless regression that stores a neighboring chunk on disk, moves a player toward it with the client movement API, and verifies that movement stops at the unloaded boundary without loading the stored chunk.
- Full `go test ./...`, `go build ./...`, `go vet ./...`, and `git diff --check` pass. No GUI was opened. In-game feel at chunk-streaming edges remains unverified.

## Stability batch: client block actions stay within resident terrain (2026-12-11)

- Mining, block placement, and item-frame placement now require the target chunk and its surrounding 3×3 chunk neighborhood to be resident before calling simulation actions. This prevents support checks, multi-block placement, or break logic from synchronously loading a neighboring region on the UI thread.
- Added a headless test for the neighborhood gate and updated windowless frogspawn/item-frame interaction fixtures to load the same surrounding terrain that normal client streaming provides.
- Full `go test ./...`, `go build ./...`, `go vet ./...`, and `git diff --check` pass. No GUI was opened. Other client-side item interactions and live edge-of-chunk behavior remain to be audited.

## Stability batch: mesh scheduling and storage attachment (2026-12-11)

- Mesh scheduling and the headless scene-readiness probe now obtain section occupancy through an Engine API that atomically checks resident chunks only. If an unload removes a chunk between the client loaded-map snapshot and mesh scheduling, the UI thread skips that chunk instead of falling back to a region-file read.
- `Engine.SetStorage` now treats attaching the same manager twice as idempotent and rejects replacing an attached manager until `CloseStorage` runs. This prevents overwritten Nether/End manager references from leaking session-lock references.
- Added regression coverage for querying a persisted-but-not-resident chunk and for repeated/replacement storage attachment. Full `go test ./...`, `go build ./...`, `go vet ./...`, and `git diff --check` pass. No GUI was opened.

## Latest batch: software renderer hot path

- The terrain render path now snapshots camera rotation and projection coefficients once per frame and reuses them across opaque and translucent terrain passes. This removes repeated `sin`, `cos`, and `tan` calls for each mesh vertex while preserving the existing projection formulas.
- Each rasterized triangle now resolves its block texture and directional face once; pixel sampling keeps the same UV clamp, alpha, and lighting behavior without querying the global texture map per covered pixel.
- `CameraTransform` tests compare view-space coordinates and screen projection against the original camera methods at multiple angles, FOV values, and framebuffer dimensions.
- Added a warmed-scene headless `BenchmarkRenderFramePreparedWorld` that can capture a CPU profile after world generation and meshing finish. On this Windows machine, the same 80-section / 54,696-triangle render loop measured 28.52 ms/frame before and 19.81 ms/frame after hoisting texture lookup (about 31% faster). This is a local CPU/software-renderer measurement, not an in-game visual comparison or a guarantee on other hardware.
- Full tests, `go build ./...`, `go vet ./...`, and a Windows client build passed. No GUI was opened.

## Renderer follow-up: world-border mesh precision (2026-12-11)

- Client section meshes now store vertex positions relative to an integer section origin. The renderer restores that origin in `float64` before camera transforms and face culling. This avoids losing unit-sized block geometry when absolute world coordinates are stored in `float32` near the ±29,999,984 world border.
- Added a regression test that builds a single block at the world border and checks its exact world-space bounds remain one block wide, tall, and deep.
- Targeted renderer/client tests, full `go test ./...`, `go build ./...`, and `go vet ./...` pass. GUI runtime verification remains pending because the user asked not to open the client.

## Windows stability follow-up: bounded message polling (2026-12-11)

- The Win32 event pump previously drained queued messages in an unbounded loop once per frame. It now dispatches at most 512 messages before returning to simulation/rendering, and checks for `WM_QUIT` directly at the limit so shutdown cannot be starved by an ongoing ordinary-message flood.
- Added headless regressions for a continuously replenished queue, a pending quit at the batch limit, and a quit encountered during normal draining. This prevents one identifiable UI-thread starvation path; it does not establish that this path caused the historical AppHang.
- On Windows, full `go test ./...`, `go build ./...`, `go vet ./...`, render-package tests, and `git diff --check` pass. No client window was opened; native visual and long-session validation remain pending.

## Latest batch: hopper storage and basic automation

- Added the hopper's five supported output directions (`down`, `north`, `south`, `west`, `east`) and `enabled` property with strict Java block-state NBT conversion. Side-face placement points the outlet back toward the clicked block; top-face placement defaults downward. Survival placement checks solid support, prevents player overlap, and consumes one hopper.
- Hopper blocks now use bundled vanilla hopper textures and a partial basin/throat/spout mesh with matching basic collision boxes. The mesh and collision profile are approximations; exact vanilla UV mapping and model geometry remain to be validated.
- Added a five-slot hopper container with vanilla `minecraft:hopper` block-entity NBT, standard `Items`/`TransferCooldown` fields, lossless project item-ID extensions, strict load validation, unload/reload persistence, and item drops when the hopper is broken.
- Hoppers now accept validated bundles as single items and round-trip the vanilla `minecraft:bundle_contents` component through chunk saves, item drops, item frames, and player saves. Nested item components are retained as opaque NBT, bundle operations preserve those components, and stack/drop merging checks component equality to avoid combining distinct items.
- Hoppers now collect nearby item entities, transfer into adjacent enabled hoppers, compost eligible items, and extract bone meal from a ready composter below. They also push recipe inputs into furnaces from above, valid fuel from the side, and pull smelted output or an empty lava bucket from below; smoker/blast-furnace input filtering is respected. The client can open the five-slot container, move stacks between it and the player inventory with left/right click or Shift-click, and close it with Escape or E. Rejected block-entity updates now report failure so the UI can restore its cursor stack instead of duplicating or losing items. Container UI wiring remains local-only; double-chest pairing and multiplayer container sync remain unimplemented.
- The hopper screen now draws the bundled Java 26.4 `container/hopper.png` background and vanilla 176×133 layout; labels still use the project's bitmap font, and in-game comparison remains pending because the GUI is not being opened.
- Targeted tests cover state/NBT, placement, inventory stacks, chunk persistence, malformed runtime-ID rejection, item pickup, hopper chains, furnace input/fuel/output routing, composter input, item spilling, mesh/textures, hopper slot hit-testing, and headless hopper GUI drawing. Full `go test ./...`, `go build ./...`, `go vet ./...`, and `git diff --check` passed with temporary config paths; no GUI was opened.

## Chest parity follow-up: persistence and single-chest screen (2026-12-11)

- Ordinary chests now create runtime inventories when placed, save their 27 slots in Java-compatible `minecraft:chest` block-entity NBT, restore them transactionally with the chunk, and write current contents before save/unload. Project-only item-ID and damage extensions retain items outside the vanilla registry and durability state. Invalid chest updates are rejected without changing the saved inventory; breaking a chest spills its contents before the chest item.
- The client opens the single-chest screen, supports left/right stack handling and Shift-click transfers both ways, and closes it with Escape or E. The background uses the bundled vanilla `generic_54` chest texture and hit-testing follows the 27-slot plus player-inventory layout. Headless tests check first/last slots, player slot mapping, and exact texture sampling.
- This does not yet implement facing-accurate double-chest pairing, lid animation/open-count sounds, lock/name metadata, multiplayer menu synchronization, or runtime comparison on screen. No game window was opened. Targeted sim/render/client tests, full `go test ./...`, `go build ./...`, `go vet ./...`, repeated save/restore concurrency regressions, and `git diff --check` pass. A race-detector run could not start because this Windows environment has no C compiler for cgo.

## Chest parity follow-up: adjacent double-chest view (2026-12-11)

- Adjacent loaded ordinary chests now open a 54-slot view using the bundled vanilla `generic_54` texture. Slot hit-testing, item clicks, chest-to-player Shift-click, and player-to-chest transfers address the two independent saved block entities; an item stack continues into the second chest if the first one cannot accept it. Partner lookup reads resident chunks only, including across a chunk boundary.
- Added a cross-chunk save/reload regression with different contents in each half; it confirms both inventories restore independently and breaking one half does not alter the other.
- The project still lacks Java chest `facing`/`type` states, so pair ordering currently uses deterministic axis priority and cannot enforce all vanilla adjacency/three-chest rules. Lid animation/open-count sounds, custom names and locks, trapped chest redstone behavior, multiplayer menu synchronization, and on-screen comparison remain incomplete.
- Pairing is now reciprocal: malformed three-chest rows and T layouts cannot show the same chest in overlapping double-chest menus. Tests cover the chosen stable pair and leave the unpaired chest as a single chest.

## Barrel parity follow-up (2026-12-11)

- Added the barrel to Functional and Redstone creative tabs with bundled vanilla top, bottom, side, and open-lid textures. It places facing the clicked side or player, opens a 27-slot inventory labeled “木桶”, toggles and saves its six-way facing/open states as Java `minecraft:barrel`, restores inventory on chunk load, and spills stored items when broken.
- Headless regressions cover all twelve block states, directional lid texture selection, placement, menu open/close, save/reload, and drops. The creative catalog has 1,389 entries; the 1,565-reference audit has 118 unmapped references (102 concrete names and 16 family selectors).
- Still missing: lid animation/open counts, exact barrel block/item model geometry, multiplayer menu synchronization, and runtime visual comparison. No game window was opened.

## Earlier batch: frogspawn, sniffer egg, and dried ghast

- Registered all three missing Natural creative entries with bundled official textures and canonical names; the catalog has 1,385 entries and the tracked direct-name audit now has 124 gaps (108 direct names and 16 family selectors), with no missing direct Natural-tab names.
- Frogspawn placement now targets water in the client placement ray, places above the water surface, preserves the supporting water, uses a shallow selection shape without blocking player movement, and rejects unsupported simulation placement.
- Sniffer eggs now have a stack limit of one, require solid support, use a partial collision shape and official directional side textures, and round-trip through the Java-named block save representation. Dried ghast is currently only a placeable hydration-0 block with its official six face textures and self-drop.
- Validation passed: `go test ./...`, `go build ./...`, `go vet ./...`, and `git diff --check`. Tests included an actual client placement path without a window. Temporary test config paths were used; no graphical client was started.

## Latest batch: composters

- Added the Functional creative entry, item/block identity, level 0–8 state encoding and Java block-state NBT round trip for the composter. Survival placement consumes the item and requires solid support; the open-sided collision and compost-surface mesh use bundled vanilla textures.
- Added seven-slab crafting recipes for each supported wood family, chance-tier composting for the compostable items currently represented in the local registry, 20-tick maturation from level 7 to 8, bone-meal collection, and ready-composter drops. The exact compostable-item list is intentionally limited to locally registered items; this is not full vanilla item/ecology parity.
- Catalog now contains 1,386 entries. The 1,565-reference Java 26.3 creative-tab audit has 122 unmapped references (106 direct names and 16 family selectors): Decoration 11, Functional 84, Redstone 24, Food 3. The composter itself is mapped in Functional and Redstone.
- In-progress maturation deadlines now persist in a bounded, namespaced chunk-root NBT list and restore after load; the scheduler retains ticks while their chunk is unloaded. This project extension is not a vanilla block-entity field. Hopper input currently works only from item entities or another hopper; villager farming, exact model/UV comparison and graphical verification remain incomplete. GUI was not opened.

## Remaining work

- Frogspawn lifecycle and ecology are still missing: aging, hatching, tadpole spawning, and interactions with nearby water.
- Sniffer egg crack stages, hatch timing, sniffer spawning, and exact egg model are missing.
- Dried ghast hydration states, water interaction, Happy Ghast awakening, exact model geometry, and face textures for higher hydration states are missing.
- Full Java 26.4 catalog parity, broader gameplay/ecology, visual parity, and the historical native-client hang diagnosis remain open below.

## Earlier batch: smoker and blast furnace

- Added both blocks to the functional creative catalog with their official block textures.
- Added placement, interaction, recipe-family filtering, faster cooking, and save/load support.
- Chunk block entities use `minecraft:smoker` and `minecraft:blast_furnace`; old `minecraft:furnace` data still loads as a normal furnace.
- Furnace, smoker, and blast-furnace blocks now preserve facing and lit state, round-trip those properties through Java block-state NBT, and show the official front texture on the oriented face with the lit texture while burning. Breaking any furnace variant now drops its matching block item and contents.
- Corrected the lava bucket fuel ID and return the empty bucket after ignition; the empty bucket no longer burns as fuel.
- Removed the project-only workbench advancement from the vanilla tree and stopped granting it when a crafting table is placed.
- Furnace state, texture, simulation transition, advancement, and full-package headless checks passed: `go test ./...`, `go build ./...`, and `go vet ./...`.
- Validation used temporary `APPDATA`/`XDG_CONFIG_HOME`; the GUI was not launched.

## Current batch: campfires and soul campfires

- Added the campfire and soul campfire to Functional creative search with the bundled Mojang item and block textures.
- Added project-local states for facing, lit, signal-fire, and waterlogged properties, including rejection of the invalid lit+waterlogged combination and Java block-state NBT round trips.
- Added survival placement with support checks and item consumption, non-full collision bounds, and a log-grate/flame mesh. Flame quads select the correct campfire or soul-fire texture.
- Headless state, placement, mesh, bundled asset, cooking, and save/reload tests were added. Four independent food slots now accept furnace-cookable meats and potatoes, advance for 600 ticks without fuel, drop the cooked output, and persist input plus progress in the standard campfire block entity NBT arrays. Right-click inserts one food item per available slot; breaking the block drops uncooked contents. A held shovel extinguishes a lit campfire, preserves its block properties, and loses one durability in survival. A water bucket extinguishes and waterlogs a campfire, becoming an empty bucket in survival. Burning campfires now deal one point of contact fire damage every 0.5 seconds to nearby players and mobs; unlit/waterlogged fires do not, fire resistance protects players, and Creative/Spectator players are immune. Nearby loaded lit campfires emit rising client smoke particles; extinguished and waterlogged fires stop emitting. Ordinary campfire smoke rises about 8–10 blocks, signal smoke about 21–28 blocks, soul smoke is blue-gray, and all use translucent fading pixels. These are lightweight approximations, not vanilla's exact sprite/plume rendering. Light simulation, rain extinguishing, signal-fire propagation above the hay bale, and exact vanilla geometry/UVs remain incomplete; placement currently sets the signal-fire bit only when a hay bale is directly underneath, and the rendering uses a compact grate approximation.
- Creative catalog size is now 1,388. Audit updated to 120 unmapped Java 26.3 references (104 concrete names and 16 family selectors); this change maps the two Functional campfire entries.
- GUI was not opened.

## Remaining work

### Stability

- Windows Event Viewer contains one historical Application Hang (Event 1002) for `D:\project\feed\minecraft-go\bin\client.exe` at 2026-11-18 15:42 local time. Its WER report is `AppHangB1`, has `TerminationTime=4`, and contains no process dump or thread stack. It confirms a hang occurred, but does not identify the blocked code path.
- The current `crash.log` contains repeated worker panic entries whose messages are the test-injected `injected chunk dispatch panic` and `injected mesh dispatch panic`, plus normal test shutdown markers. No real gameplay panic or watchdog stack has been found, so the root cause remains unknown.
- Changed the UI stall watchdog to sample every 250 ms and persist all goroutine stacks after 1.5 seconds without main-loop progress, aiming to record evidence before the historical report's four-second termination field; it improves diagnosis but does not itself fix the underlying hang.
- Client and end-to-end test packages now set `APPDATA` and `XDG_CONFIG_HOME` to private temporary directories in `TestMain`, so their injected panic and startup/shutdown records cannot pollute the user's runtime `crash.log`. Other test commands that launch the client must preserve this isolation. Preserve the existing log; use a new real crash entry or WER dump for diagnosis.
- The headless lifecycle soak now covers chunk streaming, player movement, 100 simulation ticks, software rendering, save, and reload. The native window/event loop and multi-minute interactive sessions remain unverified because the GUI is not to be opened.
- The local Windows environment cannot run `go test -race` because CGO is disabled and no GCC/Clang compiler is installed. GitHub Actions did run `go test -race ./...` successfully for `40096c424fbb405bd6b40aeeb837f96937a34fc9`; the same workflow's Windows client tests/build and Linux vet/build also passed.
- On 2026-12-11, the generated-world startup, save/reload, autosave lock, and concurrent chunk-unload persistence tests passed 20 consecutive local runs (`go test ./cmd/client ./pkg/sim -run 'TestSingleplayerWorldStartupSaveAndReloadRoundTrip|TestSaveAllDoesNotHoldSimulationLockDuringChunkWrite|TestUnloadChunkKeepsConcurrentChunkChangesLoaded' -count=20`). These are headless tests; they do not reproduce the historical AppHang.
- Read-only recheck on 2026-12-11 found no newer client hang/crash event: the only matching Windows Application event in the last 90 days is the 2026-11-18 Event 1002. The latest `crash.log` entries are CLI multiplayer startup/shutdown, not a graphical session. This does not verify the reported gameplay crash; no client was launched.
- Autosave lock-contract tests passed 50 repetitions, and the region-coordinate/NBT identity regressions passed 100 repetitions. These are headless concurrency/persistence checks; they do not exercise the native window or prove the user's crash is fixed.

### Headless stability audit (2026-12-11)

- Fixed a save-snapshot alias: `Chunk.Clone()` copied root and section extra-NBT map pointers, while snapshot assembly replaces `entities` and `block_entities` in those maps. A concurrent live-world update during background serialization could race with map access or change the detached snapshot. Clones now own independent map containers while sharing immutable NBT values; a regression test verifies clearing snapshot entity lists leaves the live chunk unchanged. This removes the identified alias path, but does not establish the historical native-window hang as fixed.
- Fixed a reproducible simulation deadlock: mob AI ran while `mobMu` was held, but block reads at chunk boundaries could lazily load persisted neighboring chunks and try to acquire `mobMu` recursively. Tick now supplies AI and collision code a block reader that uses the same full chunk/entity restoration path while honoring the lock already held. A regression test puts a zombie on a chunk edge with its adjacent chunk only on disk, then requires `Tick()` to finish and read the saved block. Targeted tests, `go test ./...`, `go build ./...`, and `go vet ./...` pass. Local `go test -race` remains unavailable because CGO is disabled; the native-window crash/hang root cause remains unconfirmed.
- The UI stall watchdog now expands its all-goroutine stack buffer from 1 MiB up to 16 MiB instead of silently logging a truncated dump; if it reaches the cap, the crash log explicitly marks the output as possibly truncated. Unit tests cover both full capture after growth and cap reporting. This improves future hang evidence but does not itself fix the historical native-window hang.
- Region reads and writes now reject chunk coordinates whose floor-divided region does not match a canonical `r.<x>.<z>.mca` filename. Before this, bit-masking coordinates into a slot could make chunk 33 alias chunk 1 in `r.0.0.mca`, permitting a wrong-region write to replace valid data. Tests verify rejected writes preserve the full region file, reads reject aliases, and negative chunk coordinates remain correct. Full `go test ./...`, build, vet, and diff checks pass. This guard applies when the filename provides coordinates; the production SaveManager always uses canonical names.
- `WriteChunkData` now rejects NBT whose integer `xPos`/`zPos` identify a different target chunk, preventing a valid payload from being stored under the wrong region slot. Tests confirm rejected writes leave the file unchanged. Missing or wrongly typed identity tags remain writable through the low-level API for malformed-input recovery tests; chunk loading separately validates identity. Targeted world tests, full tests, build, vet, and diff checks pass.
- Bounded the Windows `ShowCursor` adjustment loop to 128 calls on the native window thread and log a warning if the expected visibility threshold is not reached. Added tests for both normal counter transitions and a counter that never crosses the threshold. This removes an unbounded UI-thread loop, but the historical Event 1002 hang still has no confirmed causal stack.
- Fixed a concrete fullscreen-toggle self-deadlock: `SetWindowPos` can synchronously dispatch `WM_SIZE`, whose handler takes the window mutex. Fullscreen operations now snapshot/update fields under the mutex but release it around Win32 calls; a separate mutex serializes concurrent toggles. Headless package tests pass, but this native callback path still needs an in-game check when GUI testing is allowed.
- Routed native close messages and title-screen quit callbacks through a deferred close request. Event polling stops dispatching once closure is requested, and the main loop then releases the device context and destroys the HWND once after callback dispatch, avoiding synchronous `DestroyWindow` reentry, stale-handle cleanup, and an unconsumed `WM_QUIT`. A no-window regression checks that polling stops; headless tests/build/vet pass, while the actual Windows close flow remains unverified without a GUI run.
- `go test ./...`, `go build ./...`, and `go vet ./...` pass with `APPDATA` and `XDG_CONFIG_HOME` redirected to a temporary directory.
- Bounded fuzz runs completed without crashes: chunk NBT decoding (~784k inputs), region transaction journal decoding (~2.1m), NBT unmarshalling (~637k), and arbitrary block-state mesh generation (~431k).
- Fixed `--benchmark` so it waits for a radius-one terrain scene and all non-empty section meshes before timing, reports the scene's section/triangle counts, and saves/closes its temporary world. The earlier 2,242 FPS result measured an almost-empty scene and is superseded. The corrected headless 1,000-frame run rendered 80 terrain sections / 54,696 triangles at 90.56 FPS (11.042 ms/frame), then recorded a normal shutdown. It returned before native-window creation; the build fingerprint reported `modified=true` due to unrelated pre-existing worktree changes.
- Added `TestClientRenderingBenchmarkBuildsTerrainAndClosesWorld` to require a non-empty terrain mesh scene and verify benchmark storage closes. It passes with the full Go test/build/vet suite.
- Added `TestSingleplayerWorldStartupSaveAndReloadRoundTrip`: it starts a generated world, exercises 100 movement/simulation ticks with five chunk-stream and render passes, persists a sentinel block plus player location, rotation, health, hunger, inventory/damage, XP, advancement, game mode, seed, and clock, then reloads and verifies each value. It passed five consecutive runs each with `GOMAXPROCS=1` and `GOMAXPROCS=4`; the full Go test/build/vet suite also passed.
- The fuzz corpus exercises malformed data and arbitrary block IDs; it does not reproduce the historical native-window hang or establish gameplay stability.
- No graphical client was launched per the user's instruction. The actual hang root cause, race-detector run, and in-game long-session verification remain open.

### Vanilla parity

- The Java 26.3 creative-tab audit checks 1,565 references and finds 78 unmapped entries (62 concrete registry names and 16 family selectors). The remaining counts are Decoration 11, Functional 46, Redstone 18, and Food 3. The audit is tracked by `TestCreativeTabDirectNameMappingAudit`. Adding a name to the catalog alone does not establish correct behavior, block states, rendering, recipes, or save compatibility.
- Furnace variants now render facing/lit block states, but their shared screen, particles, smoke, light emission, exact block model and save compatibility still need comparison against current vanilla behavior.
- Smelting support remains a subset of the vanilla recipe registry; recipes, fuel values, experience, and item-stack rules need a full data-driven audit.
- Remaining feature gaps include many functional/redstone blocks, advancement coverage and UI, biome/ecology behavior, item/block state coverage, and current-version menus/screens.
- A local smoke pass must still verify creative placement, furnace interaction, breaking/drops, and save/reload in the actual client. This pass is pending because the user asked not to open the GUI.

### Renderer follow-up (2026-12-11)

- The perspective rasterizer now normalizes barycentric edge weights once per scanline and advances them by their constant horizontal gradients. This removes three per-covered-pixel float64 multiplications while keeping the existing float32 attribute interpolation, depth test, texture sampling, alpha handling, and fog path.
- `go test ./pkg/render`, `go test ./...`, `go build ./...`, and `go vet ./...` pass with the GUI closed.
- The prepared-world benchmark still renders 80 sections / 54,696 triangles. Timings in this session varied from 9.1 to 53.0 ms/frame across repeated 200-frame runs (a separate 300-frame run was 18.5 ms/frame), so they are too noisy to establish a speedup. Re-run on a quiet machine before claiming a performance gain.

### 2026-12-15 creative and advancement follow-up

- Added written and enchanted books as distinct creative items and allowed both, alongside regular and writable books, in chiseled bookshelf slots. Targeted checks, full `go test -count=1 ./...`, `go build ./...`, and `go vet ./...` passed. Book editing and enchanted-book payload creation remain unsupported.
- Player melee kills of the Ender Dragon now unlock `minecraft:end/kill_dragon`; nonlethal hits do not. Added a regression through `Client.AttackMob`, plus an explicit simulation target ID instead of a magic number. Full tests/build/vet and diff checks passed; game GUI was not launched.
- The current creative-tab audit has 1,567 references and 71 remaining misses (55 direct item names and 16 family selectors). Rendering, item behavior, achievement coverage, and current-version UI still have substantial gaps; this batch does not claim parity.

### 2026-12-15 wood shelf catalog slice

- Registered all 13 Java 26.3 wood shelf variants in the Functional creative tab, resolving the concrete shelf references there and the duplicated oak-shelf reference in Redstone. Each has a namespaced registry entry, Chinese display label, bundled matching wood texture, and a recipe yielding six shelves from six matching stripped logs/stems or stripped bamboo blocks.
- Inventory and renderer regressions verify the 13 catalog items, registry identities, recipe outputs/inputs, bundled textures, and inventory sprites. Creative audit is now 1,566 implemented catalog items, with 57 unresolved tab references (41 concrete names and 16 family selectors).
- Initial catalog batch did not implement shelf behavior. A follow-up adds three-slot storage, front-slot interaction, survival swap/creative replace semantics, and `minecraft:shelf` block-entity persistence with save/reload regression. Remaining shelf gaps: accurate rack geometry and in-world item display, powered visual/state, connected-shelf hotbar exchange, and multiplayer synchronization. Do not count shelf parity as complete until those are implemented and verified.

## Bell placement and block-state slice (2026-12-15)

- Added `minecraft:bell` to Functional and Redstone creative references with its bundled item/block textures. Bell states encode Java `facing`, `attachment`, and `powered` properties; all 32 combinations round-trip through block-state NBT. Placement handles floor, ceiling, and four wall directions; unsupported placements are rejected and breaking a support drops the bell. The client consumes a bell item only after a valid placement. The model uses partial body/bracket boxes for collision and mesh generation. The creative catalog count is 1,468; the Java 26.3 reference audit has 54 unmatched names (38 direct names and 16 dynamic selectors).
- This remains partial bell behavior. Right-click emits a range-checked ring event and plays a bell sound; the project multiplayer server validates and relays ring events to other clients. Adjacent redstone power updates `powered` and rings only on a rising edge. Wall double-attachment detection, projectile ringing, visible swing animation, vanilla sound samples, raid/villager signaling, exact model UVs, and runtime visual comparison remain incomplete. Headless inventory, renderer, and client placement tests pass; the game window was not opened.
