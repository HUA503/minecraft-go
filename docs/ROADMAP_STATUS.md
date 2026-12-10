# Minecraft-go parity and stability status

This file records the current implementation boundary between work batches.
It is not a claim of vanilla parity.

## Latest batch: smoker and blast furnace

- Added both blocks to the functional creative catalog with their official block textures.
- Added placement, interaction, recipe-family filtering, faster cooking, and save/load support.
- Chunk block entities use `minecraft:smoker` and `minecraft:blast_furnace`; old `minecraft:furnace` data still loads as a normal furnace.
- Corrected the lava bucket fuel ID and return the empty bucket after ignition; the empty bucket no longer burns as fuel.
- Removed the project-only workbench advancement from the vanilla tree and stopped granting it when a crafting table is placed.
- Headless checks passed: `go test ./...`, `go build ./...`, and `go vet ./...`.
- Validation used temporary `APPDATA`/`XDG_CONFIG_HOME`; the GUI was not launched.

## Remaining work

### Stability

- The player's reported gameplay crash has not been reproduced. The current `crash.log` contains repeated worker panic entries whose messages are the test-injected `injected chunk dispatch panic` and `injected mesh dispatch panic`, plus normal test shutdown markers. No real gameplay panic or watchdog stack was found, so the root cause is still unknown.
- Future test commands must point `APPDATA` and `XDG_CONFIG_HOME` at a temporary directory so test diagnostics cannot mix with the user's runtime log. Preserve the existing log; use a new real crash entry or WER dump for diagnosis.
- Exercise chunk streaming, mesh updates, save/quit, and long-running ticks as separate crash paths when a reproducible runtime session is available.
- Run race detection when a CGO C compiler is available; the current Windows environment cannot run `go test -race`.

### Vanilla parity

- The Java 26.3 creative-tab audit still reports 127 unmatched direct references (111 concrete registry names and 16 family selectors). The audit is tracked by `TestCreativeTabDirectNameMappingAudit`.
- Furnace variants still lack facing-state rendering and lit-front texture switching. The shared furnace screen also needs visual comparison against the current vanilla interface.
- Smelting support remains a subset of the vanilla recipe registry; recipes, fuel values, experience, and item-stack rules need a full data-driven audit.
- Remaining feature gaps include many functional/redstone blocks, advancement coverage and UI, biome/ecology behavior, item/block state coverage, and current-version menus/screens.
- A local smoke pass must still verify creative placement, furnace interaction, breaking/drops, and save/reload in the actual client. This pass is pending because the user asked not to open the GUI.
