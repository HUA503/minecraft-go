package main

import (
	_ "embed"
	"encoding/json"
	"sort"
	"strings"
	"sync"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
)

// Catalog metadata is generated from the Java 26.4 advancement definitions
// and zh_cn resource strings; gameplay unlock criteria remain implemented by
// the client event handlers and are intentionally not inferred from titles.
//
//go:embed advancements_26_4.json
var advancementCatalogJSON []byte

var (
	advancementCatalogOnce sync.Once
	advancementCatalogBase []render.AdvancementNode
)

type advancementCatalogEntry struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Parent      string `json:"parent"`
	Tab         string `json:"tab"`
	TabTitle    string `json:"tabTitle"`
	Frame       string `json:"frame"`
	Hidden      bool   `json:"hidden"`
}

func advancementNodesForClient(unlocked map[string]bool) []render.AdvancementNode {
	advancementCatalogOnce.Do(func() {
		advancementCatalogBase = buildAdvancementCatalog()
	})
	nodes := append([]render.AdvancementNode(nil), advancementCatalogBase...)
	for index := range nodes {
		nodes[index].Unlocked = unlocked[nodes[index].ID]
	}
	return nodes
}

func buildAdvancementCatalog() []render.AdvancementNode {
	var catalog []advancementCatalogEntry
	if err := json.Unmarshal(advancementCatalogJSON, &catalog); err != nil {
		panic("invalid embedded advancement catalog: " + err.Error())
	}
	// The resource file has stable IDs and parent links. Sort siblings by their
	// localized names so the generated rows remain deterministic across runs.
	byID := make(map[string]advancementCatalogEntry, len(catalog))
	children := make(map[string][]advancementCatalogEntry, len(catalog))
	for _, entry := range catalog {
		byID[entry.ID] = entry
		children[entry.Parent] = append(children[entry.Parent], entry)
	}
	for parent := range children {
		sort.Slice(children[parent], func(i, j int) bool {
			return children[parent][i].ID < children[parent][j].ID
		})
	}
	columns := make(map[string]int, len(catalog))
	rows := make(map[string]int, len(catalog))
	type layoutKey struct {
		tab   string
		depth int
	}
	counts := make(map[layoutKey]int)
	var place func(advancementCatalogEntry, int, string)
	place = func(entry advancementCatalogEntry, depth int, tab string) {
		if _, exists := columns[entry.ID]; exists {
			return
		}
		columns[entry.ID] = depth
		key := layoutKey{tab: tab, depth: depth}
		rows[entry.ID] = counts[key]
		counts[key]++
		for _, child := range children[entry.ID] {
			place(child, depth+1, tab)
		}
	}
	roots := make([]advancementCatalogEntry, 0, 5)
	for _, entry := range catalog {
		if entry.Parent == "" || byID[entry.Parent].Tab != entry.Tab {
			roots = append(roots, entry)
		}
	}
	sort.Slice(roots, func(i, j int) bool { return roots[i].ID < roots[j].ID })
	for _, root := range roots {
		place(root, 0, root.Tab)
	}
	// Some branches refer to an unavailable or cross-tab parent in the data;
	// display them as roots rather than silently omitting an advancement.
	for _, entry := range catalog {
		if _, exists := columns[entry.ID]; !exists {
			place(entry, 0, entry.Tab)
		}
	}
	nodes := make([]render.AdvancementNode, 0, len(catalog))
	for _, entry := range catalog {
		icon, ok := inventory.ItemIDByRegistryName(entry.Icon)
		iconTexture := ""
		if !ok {
			// Map variants share a runtime item ID, but Java uses their specific
			// map texture in advancement nodes. Keep that icon exact without
			// inventing another player-inventory item ID.
			texture := strings.TrimPrefix(entry.Icon, "minecraft:")
			if _, exists := render.GetOfficialTexture("item", texture); exists {
				iconTexture = texture
			} else {
				icon = inventory.ItemMap
			}
		}
		nodes = append(nodes, render.AdvancementNode{
			ID: entry.ID, Title: entry.Title, Description: entry.Description,
			IconItemID: icon, IconTexture: iconTexture, ParentID: entry.Parent, TabID: entry.Tab,
			TabTitle: entry.TabTitle, Frame: entry.Frame, Hidden: entry.Hidden,
			Column: columns[entry.ID], Row: rows[entry.ID],
		})
	}
	return nodes
}
