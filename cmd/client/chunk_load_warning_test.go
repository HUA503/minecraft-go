package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/render"
)

func TestChunkStreamFailureWarningIsVisibleDuringGameplay(t *testing.T) {
	client := &Client{
		framebuf:    render.NewFramebuffer(640, 120),
		screenState: ScreenPlaying,
	}
	client.chunkStreamFailed.Store(true)
	client.drawStatusWarnings()

	for y := 0; y < 60; y++ {
		for x := 0; x < client.framebuf.Width; x++ {
			if client.framebuf.Color[y*client.framebuf.Width+x] == 0xFFFF7777 {
				return
			}
		}
	}
	t.Fatal("chunk stream warning did not draw its red foreground text")
}

func TestChunkStreamFailureWarningDoesNotDrawOnTitleScreen(t *testing.T) {
	client := &Client{
		framebuf:    render.NewFramebuffer(640, 120),
		screenState: ScreenTitle,
	}
	client.chunkStreamFailed.Store(true)
	client.drawStatusWarnings()
	for _, pixel := range client.framebuf.Color {
		if pixel != 0 {
			t.Fatal("chunk warning was drawn outside gameplay")
		}
	}
}
