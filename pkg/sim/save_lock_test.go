package sim

import (
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSaveAllDoesNotHoldSimulationLockDuringChunkWrite(t *testing.T) {
	engine := NewEngine()
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	engine.SetBlock(5, 65, 5, 57)

	writeStarted := make(chan struct{})
	releaseWrite := make(chan struct{})
	saveDone := make(chan error, 1)
	go func() {
		saveDone <- engine.saveAllWithChunkWriter(func(_ *world.SaveManager, _ *world.Chunk) error {
			close(writeStarted)
			<-releaseWrite
			return nil
		})
	}()
	select {
	case <-writeStarted:
	case <-time.After(time.Second):
		close(releaseWrite)
		t.Fatal("autosave did not reach the chunk writer")
	}

	tickDone := make(chan struct{})
	go func() {
		engine.Tick()
		close(tickDone)
	}()
	select {
	case <-tickDone:
	case <-time.After(time.Second):
		close(releaseWrite)
		<-saveDone
		t.Fatal("simulation tick waited for the chunk writer to finish")
	}

	close(releaseWrite)
	select {
	case err := <-saveDone:
		if err != nil {
			t.Fatalf("SaveAll returned %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("SaveAll did not finish after releasing the chunk writer")
	}
}
