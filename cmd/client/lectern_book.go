package main

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func (c *Client) interactWithLectern(pos world.BlockPos) bool {
	if c == nil || c.engine == nil || c.player == nil || !inventory.IsLecternBlock(c.engine.GetBlockIfLoaded(pos.X, pos.Y, pos.Z)) {
		return false
	}
	snapshot := c.engine.ChestSnapshot(pos)
	if !snapshot.Slots[0].IsEmpty() {
		return c.openLecternBook(pos, snapshot)
	}
	if c.engine.UseLecternBook(c.player.ID, pos) {
		return c.openLecternBook(pos, c.engine.ChestSnapshot(pos))
	}
	return false
}

func (c *Client) openLecternBook(pos world.BlockPos, snapshot inventory.ChestBlockEntity) bool {
	if c == nil || snapshot.Slots[0].IsEmpty() {
		return false
	}
	pages := inventory.LecternBookPages(snapshot.Slots[0])
	if len(pages) == 0 {
		pages = []string{""}
	}
	page := max(0, min(int(snapshot.LecternPage), len(pages)-1))
	c.lecternBookOpen = true
	c.lecternBookPos = pos
	c.lecternBookPages = pages
	c.lecternBookPage = page
	if c.wndRef != nil {
		c.wndRef.SetMouseCaptured(false)
	}
	return true
}

func (c *Client) closeLecternBook() {
	if c == nil || !c.lecternBookOpen {
		return
	}
	if c.engine != nil {
		_ = c.engine.SetLecternPage(c.lecternBookPos, c.lecternBookPage)
	}
	c.lecternBookOpen = false
	c.lecternBookPages = nil
	if c.wndRef != nil {
		c.wndRef.SetMouseCaptured(true)
	}
}

func (c *Client) stepLecternBookPage(delta int) {
	if c == nil || !c.lecternBookOpen || len(c.lecternBookPages) == 0 {
		return
	}
	page := c.lecternBookPage + delta
	if delta > 0 && page >= len(c.lecternBookPages) || delta < 0 && page < 0 {
		return
	}
	if page == c.lecternBookPage {
		return
	}
	c.lecternBookPage = page
	if c.engine != nil {
		_ = c.engine.SetLecternPage(c.lecternBookPos, page)
	}
}
