package sound

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync"
	"time"
)

var hardwareFeedbackLogMu sync.Mutex

func runSoundEventSafely(name string, play func(string), report func(string, any, []byte)) {
	defer func() {
		if recovered := recover(); recovered != nil {
			stack := debug.Stack()
			if report != nil {
				// A broken diagnostic path must not turn a recoverable sound failure
				// back into a process-wide panic.
				func() {
					defer func() { _ = recover() }()
					report(name, recovered, stack)
				}()
			}
		}
	}()
	play(name)
}

func appendHardwareFeedbackPanic(name string, panicValue any, stack []byte) {
	message := fmt.Sprintf("\n===== %s HARDWARE SOUND PANIC =====\nEvent: %s\nPanic: %v\n\nStack:\n%s\n",
		time.Now().Format(time.RFC3339Nano), name, panicValue, stack)
	configDir, err := os.UserConfigDir()
	if err != nil {
		log.Printf("[Sound] Could not locate user config directory for panic log: %v", err)
		return
	}
	logDir := filepath.Join(configDir, "minecraft-go")
	if err := os.MkdirAll(logDir, 0700); err != nil {
		log.Printf("[Sound] Could not create panic log directory %q: %v", logDir, err)
		return
	}
	path := filepath.Join(logDir, "crash.log")
	hardwareFeedbackLogMu.Lock()
	defer hardwareFeedbackLogMu.Unlock()
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		log.Printf("[Sound] Could not append hardware panic to %q: %v", path, err)
		return
	}
	if _, err := file.WriteString(message); err != nil {
		log.Printf("[Sound] Could not write hardware panic to %q: %v", path, err)
	}
	if err := file.Close(); err != nil {
		log.Printf("[Sound] Could not close hardware panic log %q: %v", path, err)
	}
}
