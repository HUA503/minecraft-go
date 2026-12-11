package render

// maxWindowMessagesPerPoll bounds the time the native UI thread can spend
// draining the Windows queue before returning to simulation and rendering.
const maxWindowMessagesPerPoll = 512

// processWindowMessageBatch dispatches at most limit messages. It returns false
// as soon as a quit message is observed. quitPending is checked after reaching
// the limit so a sustained stream of ordinary messages cannot starve shutdown.
func processWindowMessageBatch(
	limit int,
	next func() (available bool, quit bool),
	dispatch func(),
	quitPending func() bool,
) bool {
	for processed := 0; processed < limit; processed++ {
		available, quit := next()
		if !available {
			return true
		}
		if quit {
			return false
		}
		dispatch()
	}
	return !quitPending()
}
