package sound

import (
	"strings"
	"testing"
)

func TestSoundWorkerRecoversPerEventAndKeepsProcessing(t *testing.T) {
	var reportedName string
	var reportedPanic any
	var reportedStack []byte
	var nextEventPlayed bool
	report := func(name string, panicValue any, stack []byte) {
		reportedName, reportedPanic, reportedStack = name, panicValue, stack
	}

	runSoundEventSafely("test:broken", func(string) { panic("injected sound failure") }, report)
	runSoundEventSafely("test:healthy", func(name string) {
		nextEventPlayed = name == "test:healthy"
	}, report)

	if reportedName != "test:broken" || reportedPanic != "injected sound failure" || !strings.Contains(string(reportedStack), "TestSoundWorkerRecoversPerEventAndKeepsProcessing") {
		t.Fatalf("panic report = (%q, %v, %q), want event, panic, and test stack", reportedName, reportedPanic, reportedStack)
	}
	if !nextEventPlayed {
		t.Fatal("sound event after recovered panic was not played")
	}
}

func TestSoundWorkerContainsDiagnosticPanic(t *testing.T) {
	runSoundEventSafely("test:broken", func(string) { panic("injected sound failure") }, func(string, any, []byte) {
		panic("injected diagnostic failure")
	})
}
