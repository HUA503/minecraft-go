package main

import (
	"log"
	"unicode/utf8"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func (c *Client) openSignEditor(pos world.BlockPos) bool {
	if c == nil || c.engine == nil || c.conn != nil || c.isSignEditorOpen || !c.engine.IsChunkLoadedInDimension(c.engine.GetDimension(), pos.ToChunkPos()) {
		return false
	}
	if !inventory.IsWoodSignBlock(c.engine.GetBlockIfLoaded(pos.X, pos.Y, pos.Z)) {
		return false
	}
	lines, err := c.engine.SignTextInDimension(c.engine.GetDimension(), pos, false)
	if err != nil {
		log.Printf("[Sign] Could not open editor at %v: %v", pos, err)
		return false
	}
	c.currentSignPos = pos
	c.signEditorLines = lines
	c.signEditorActiveLine = 0
	c.signEditorBack = false
	c.isSignEditorOpen = true
	if c.wndRef != nil {
		c.wndRef.SetMouseCaptured(false)
	}
	return true
}

func (c *Client) closeSignEditor(save bool) {
	if c == nil || !c.isSignEditorOpen {
		return
	}
	if save && c.engine != nil {
		if err := c.engine.SetSignTextInDimension(c.engine.GetDimension(), c.currentSignPos, c.signEditorBack, c.signEditorLines[:]); err != nil {
			log.Printf("[Sign] Could not save text at %v: %v", c.currentSignPos, err)
		}
	}
	c.isSignEditorOpen = false
	if c.wndRef != nil {
		c.wndRef.SetMouseCaptured(true)
	}
}

func (c *Client) setSignEditorSide(back bool) {
	if c == nil || !c.isSignEditorOpen || c.engine == nil || c.signEditorBack == back {
		return
	}
	if err := c.engine.SetSignTextInDimension(c.engine.GetDimension(), c.currentSignPos, c.signEditorBack, c.signEditorLines[:]); err != nil {
		log.Printf("[Sign] Could not save side at %v: %v", c.currentSignPos, err)
		return
	}
	lines, err := c.engine.SignTextInDimension(c.engine.GetDimension(), c.currentSignPos, back)
	if err != nil {
		log.Printf("[Sign] Could not load side at %v: %v", c.currentSignPos, err)
		return
	}
	c.signEditorLines = lines
	c.signEditorBack = back
}

func (c *Client) handleSignEditorRune(ch rune) bool {
	if c == nil || !c.isSignEditorOpen {
		return false
	}
	line := &c.signEditorLines[c.signEditorActiveLine]
	switch ch {
	case '\b':
		runes := []rune(*line)
		if len(runes) > 0 {
			*line = string(runes[:len(runes)-1])
		}
	case '\r', '\n', '\t':
		// These keys are handled through keydown so the active line/side only
		// advances once per physical key press.
	default:
		if ch < 32 || ch == 127 || !utf8.ValidRune(ch) || utf8.RuneCountInString(*line) >= 384 {
			return true
		}
		*line += string(ch)
	}
	return true
}

func drawSignEditor(fb *render.Framebuffer, lines [4]string, activeLine int, back bool) {
	fb.DrawSignEditor(lines, activeLine, back)
}
