package inventory

import (
	"encoding/json"
	"strings"

	"github.com/HUA503/minecraft-go/pkg/nbt"
)

const maxReadableBookPages = 100

// LecternBookPages returns the visible page text from vanilla writable or
// written book components. Unknown component fields are ignored so malformed
// book metadata cannot crash a screen render.
func LecternBookPages(stack ItemStack) []string {
	if stack.Components == nil {
		return nil
	}
	for _, key := range []string{"minecraft:written_book_content", "minecraft:writable_book_content"} {
		content, ok := stack.Components.Get(key).(*nbt.CompoundTag)
		if !ok || content == nil {
			continue
		}
		pageList, ok := content.Get("pages").(*nbt.ListTag)
		if !ok || len(pageList.Elements) == 0 {
			return []string{""}
		}
		limit := min(len(pageList.Elements), maxReadableBookPages)
		pages := make([]string, limit)
		for i := range pages {
			pages[i] = limitReadablePageText(readablePageText(pageList.Elements[i]))
		}
		return pages
	}
	return nil
}

func limitReadablePageText(text string) string {
	runes := []rune(text)
	const maxPageRunes = 4096
	if len(runes) > maxPageRunes {
		return string(runes[:maxPageRunes])
	}
	return text
}

func readablePageText(tag nbt.Tag) string {
	switch value := tag.(type) {
	case *nbt.StringTag:
		return decodeBookText(value.Value)
	case *nbt.CompoundTag:
		return readableComponentTag(value)
	default:
		return ""
	}
}

type readableBookComponent struct {
	Text      string            `json:"text"`
	Translate string            `json:"translate"`
	Extra     []json.RawMessage `json:"extra"`
	With      []json.RawMessage `json:"with"`
}

func decodeBookText(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || (trimmed[0] != '{' && trimmed[0] != '[' && trimmed[0] != '"') {
		return raw
	}
	var direct string
	if json.Unmarshal([]byte(trimmed), &direct) == nil {
		return direct
	}
	var component readableBookComponent
	if json.Unmarshal([]byte(trimmed), &component) != nil {
		return raw
	}
	text := component.Text
	if text == "" {
		text = component.Translate
	}
	for _, extra := range component.Extra {
		text += decodeBookText(string(extra))
	}
	return text
}

func readableComponentTag(component *nbt.CompoundTag) string {
	if component == nil {
		return ""
	}
	text, _ := component.Get("text").(*nbt.StringTag)
	result := ""
	if text != nil {
		result = text.Value
	} else if translated, _ := component.Get("translate").(*nbt.StringTag); translated != nil {
		result = translated.Value
	}
	if extra, ok := component.Get("extra").(*nbt.ListTag); ok {
		for _, child := range extra.Elements {
			result += readablePageText(child)
		}
	}
	return result
}

// WrapBookPage splits page text into pixel-width-safe lines for the book GUI.
func WrapBookPage(text string, maxPixels, scale int) []string {
	if maxPixels <= 0 || scale <= 0 {
		return nil
	}
	var lines []string
	for _, paragraph := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if paragraph == "" {
			lines = append(lines, "")
			continue
		}
		var line strings.Builder
		width := 0
		for _, r := range paragraph {
			glyphWidth := 6
			if r > 0x7f {
				glyphWidth = 12
			} else if r == ' ' {
				glyphWidth = 4
			}
			glyphWidth *= scale
			if width > 0 && width+glyphWidth > maxPixels {
				lines = append(lines, line.String())
				line.Reset()
				width = 0
			}
			line.WriteRune(r)
			width += glyphWidth
		}
		lines = append(lines, line.String())
	}
	return lines
}
