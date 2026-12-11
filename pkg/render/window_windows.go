//go:build windows

package render

import (
	"fmt"
	"log"
	"math"
	"runtime"
	"runtime/debug"
	"sync"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procGetModuleHandleW              = kernel32.NewProc("GetModuleHandleW")
	procRegisterClassExW              = user32.NewProc("RegisterClassExW")
	procCreateWindowExW               = user32.NewProc("CreateWindowExW")
	procShowWindow                    = user32.NewProc("ShowWindow")
	procUpdateWindow                  = user32.NewProc("UpdateWindow")
	procDefWindowProcW                = user32.NewProc("DefWindowProcW")
	procPeekMessageW                  = user32.NewProc("PeekMessageW")
	procTranslateMessage              = user32.NewProc("TranslateMessage")
	procDispatchMessageW              = user32.NewProc("DispatchMessageW")
	procGetDC                         = user32.NewProc("GetDC")
	procReleaseDC                     = user32.NewProc("ReleaseDC")
	procPostQuitMessage               = user32.NewProc("PostQuitMessage")
	procSetCursorPos                  = user32.NewProc("SetCursorPos")
	procGetCursorPos                  = user32.NewProc("GetCursorPos")
	procShowCursor                    = user32.NewProc("ShowCursor")
	procClientToScreen                = user32.NewProc("ClientToScreen")
	procScreenToClient                = user32.NewProc("ScreenToClient")
	procStretchDIBits                 = gdi32.NewProc("StretchDIBits")
	procGetAsyncKeyState              = user32.NewProc("GetAsyncKeyState")
	procGetForegroundWindow           = user32.NewProc("GetForegroundWindow")
	procSetProcessDPIAware            = user32.NewProc("SetProcessDPIAware")
	procDisableProcessWindowsGhosting = user32.NewProc("DisableProcessWindowsGhosting")
	procBeginPaint                    = user32.NewProc("BeginPaint")
	procEndPaint                      = user32.NewProc("EndPaint")
	procDestroyWindow                 = user32.NewProc("DestroyWindow")
	procGetClientRect                 = user32.NewProc("GetClientRect")
	procGetWindowPlacement            = user32.NewProc("GetWindowPlacement")
	procSetWindowPlacement            = user32.NewProc("SetWindowPlacement")
	procGetWindowLongW                = user32.NewProc("GetWindowLongW")
	procSetWindowLongW                = user32.NewProc("SetWindowLongW")
	procSetWindowPos                  = user32.NewProc("SetWindowPos")
	procGetSystemMetrics              = user32.NewProc("GetSystemMetrics")
	procMonitorFromWindow             = user32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW               = user32.NewProc("GetMonitorInfoW")
	procOpenClipboard                 = user32.NewProc("OpenClipboard")
	procCloseClipboard                = user32.NewProc("CloseClipboard")
	procEmptyClipboard                = user32.NewProc("EmptyClipboard")
	procGetClipboardData              = user32.NewProc("GetClipboardData")
	procSetClipboardData              = user32.NewProc("SetClipboardData")
	procGlobalAlloc                   = kernel32.NewProc("GlobalAlloc")
	procGlobalLock                    = kernel32.NewProc("GlobalLock")
	procGlobalUnlock                  = kernel32.NewProc("GlobalUnlock")
	procGlobalSize                    = kernel32.NewProc("GlobalSize")
	procGlobalFree                    = kernel32.NewProc("GlobalFree")
	procRtlMoveMemory                 = kernel32.NewProc("RtlMoveMemory")
)

const (
	globalMoveable       = 0x0002
	clipboardUnicodeText = 13
)

// ReadClipboardText reads CF_UNICODETEXT from the Windows clipboard.
func ReadClipboardText() (string, bool) {
	if ok, _, _ := procOpenClipboard.Call(0); ok == 0 {
		return "", false
	}
	defer procCloseClipboard.Call()
	handle, _, _ := procGetClipboardData.Call(clipboardUnicodeText)
	if handle == 0 {
		return "", false
	}
	ptr, _, _ := procGlobalLock.Call(handle)
	if ptr == 0 {
		return "", false
	}
	defer procGlobalUnlock.Call(handle)
	size, _, _ := procGlobalSize.Call(handle)
	if size < 2 {
		return "", true
	}
	units := min(int(size/2), 1<<20)
	buffer := make([]uint16, units)
	procRtlMoveMemory.Call(uintptr(unsafe.Pointer(unsafe.SliceData(buffer))), ptr, uintptr(units*2))
	runtime.KeepAlive(buffer)
	text := syscall.UTF16ToString(buffer)
	return text, true
}

// WriteClipboardText replaces the Windows clipboard contents with CF_UNICODETEXT.
func WriteClipboardText(text string) bool {
	encoded, err := syscall.UTF16FromString(text)
	if err != nil {
		return false
	}
	if ok, _, _ := procOpenClipboard.Call(0); ok == 0 {
		return false
	}
	defer procCloseClipboard.Call()
	if ok, _, _ := procEmptyClipboard.Call(); ok == 0 {
		return false
	}
	bytes := uintptr(len(encoded) * 2)
	handle, _, _ := procGlobalAlloc.Call(globalMoveable, bytes)
	if handle == 0 {
		return false
	}
	ptr, _, _ := procGlobalLock.Call(handle)
	if ptr == 0 {
		procGlobalFree.Call(handle)
		return false
	}
	procRtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(unsafe.SliceData(encoded))), uintptr(bytes))
	runtime.KeepAlive(encoded)
	procGlobalUnlock.Call(handle)
	if result, _, _ := procSetClipboardData.Call(clipboardUnicodeText, handle); result == 0 {
		procGlobalFree.Call(handle)
		return false
	}
	return true
}

type MONITORINFO struct {
	CbSize    uint32
	RcMonitor RECT
	RcWork    RECT
	DwFlags   uint32
}

const (
	WS_OVERLAPPEDWINDOW = 0x00CF0000
	WS_VISIBLE          = 0x10000000
	WS_POPUP            = 0x80000000
	GWL_STYLE           = ^uintptr(15) // Sign-extended (int32)-16 for 64-bit Windows
	HWND_TOP            = 0
	SWP_FRAMECHANGED    = 0x0020
	SWP_SHOWWINDOW      = 0x0040
	SWP_NOSIZE          = 0x0001
	SWP_NOMOVE          = 0x0002
	SWP_NOZORDER        = 0x0004
	SM_CXSCREEN         = 0
	SM_CYSCREEN         = 1
	SW_SHOW             = 5
	PM_REMOVE           = 0x0001
	WM_SIZE             = 0x0005
	WM_PAINT            = 0x000F
	WM_CLOSE            = 0x0010
	WM_QUIT             = 0x0012
	WM_ERASEBKGND       = 0x0014
	WM_DESTROY          = 0x0002
	WM_KILLFOCUS        = 0x0008
	WM_KEYDOWN          = 0x0100
	WM_KEYUP            = 0x0101
	WM_CHAR             = 0x0102
	WM_LBUTTONDOWN      = 0x0201
	WM_RBUTTONDOWN      = 0x0204
	WM_MBUTTONDOWN      = 0x0207
	WM_ACTIVATE         = 0x0006
	WM_MOUSEWHEEL       = 0x020A
	DIB_RGB_COLORS      = 0
	SRCCOPY             = 0x00CC0020
)

type RECT struct {
	Left, Top, Right, Bottom int32
}

type POINT struct {
	X, Y int32
}

type WINDOWPLACEMENT struct {
	Length           uint32
	Flags            uint32
	ShowCmd          uint32
	PtMinPosition    POINT
	PtMaxPosition    POINT
	RcNormalPosition RECT
}

type WNDCLASSEXW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type MSG struct {
	Hwnd     uintptr
	Message  uint32
	WParam   uintptr
	LParam   uintptr
	Time     uint32
	Pt       POINT
	LPrivate uint32
}

type BITMAPINFOHEADER struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type BITMAPINFO struct {
	BmiHeader BITMAPINFOHEADER
	BmiColors [1]uint32
}

// Window represents a native Win32 graphical game window.
type Window struct {
	Hwnd             uintptr
	Hdc              uintptr
	closeOnce        sync.Once
	presentErrorOnce sync.Once
	threadLocked     bool
	fullscreenMu     sync.Mutex
	Width            int
	Height           int
	Closed           bool
	KeyDown          [256]bool
	mu               sync.Mutex
	OnKeyClick       func(vkCode int)
	OnMouseClick     func(btn int)
	OnMouseRelease   func(btn int)
	OnMouseCancel    func()
	OnMouseMove      func()
	OnMouseWheel     func(delta int)
	OnCharInput      func(ch rune)
	OnPanic          func(message string, recovered any, stack []byte)
	OnPresentError   func(error)
	MouseCaptured    bool
	centerScreenX    int32
	centerScreenY    int32
	bmi              BITMAPINFO

	IsFullscreen   bool
	savedPlacement WINDOWPLACEMENT
	savedStyle     uint32
}

var globalWnd *Window

func wndProc(hwnd, msg, wparam, lparam uintptr) (result uintptr) {
	defer func() {
		if r := recover(); r != nil {
			stack := debug.Stack()
			if globalWnd != nil && globalWnd.OnPanic != nil {
				func() {
					defer func() {
						if callbackPanic := recover(); callbackPanic != nil {
							log.Printf("[Window] Panic handler failed: %v", callbackPanic)
						}
					}()
					globalWnd.OnPanic(fmt.Sprintf("window message 0x%X", msg), r, stack)
				}()
			} else {
				log.Printf("[Window] Recovered from panic in wndProc: %v\n%s", r, stack)
			}
			result = 0
		}
	}()
	switch msg {
	case WM_SIZE:
		if globalWnd != nil {
			var rc RECT
			procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
			cw := int(rc.Right - rc.Left)
			ch := int(rc.Bottom - rc.Top)
			if cw > 0 && ch > 0 {
				globalWnd.mu.Lock()
				globalWnd.Width = cw
				globalWnd.Height = ch
				globalWnd.mu.Unlock()
				if globalWnd.MouseCaptured {
					globalWnd.recenterMouse()
				}
			}
		}
		return 0
	case WM_CLOSE:
		if globalWnd != nil {
			globalWnd.RequestClose()
		} else {
			procPostQuitMessage.Call(0)
		}
		return 0
	case WM_DESTROY:
		if globalWnd != nil {
			globalWnd.Closed = true
		}
		procPostQuitMessage.Call(0)
		return 0
	case WM_KILLFOCUS:
		if globalWnd != nil {
			if globalWnd.MouseCaptured {
				globalWnd.SetMouseCaptured(false)
			}
			globalWnd.mu.Lock()
			globalWnd.KeyDown = [256]bool{}
			globalWnd.mu.Unlock()
		}
		return 0
	case WM_ACTIVATE:
		active := (wparam & 0xFFFF) != 0
		if globalWnd != nil {
			if !active {
				if globalWnd.OnMouseCancel != nil {
					globalWnd.OnMouseCancel()
				}
				if globalWnd.MouseCaptured {
					globalWnd.SetMouseCaptured(false)
				}
				globalWnd.mu.Lock()
				globalWnd.KeyDown = [256]bool{} // Clear keys on focus loss
				globalWnd.mu.Unlock()
			}
		}
		return 0
	case WM_MOUSEWHEEL:
		if globalWnd != nil && globalWnd.OnMouseWheel != nil {
			delta := int(int16(wparam >> 16))
			globalWnd.OnMouseWheel(delta)
		}
		return 0
	case 0x0200: // WM_MOUSEMOVE
		if globalWnd != nil && globalWnd.OnMouseMove != nil {
			globalWnd.OnMouseMove()
		}
		ret, _, _ := procDefWindowProcW.Call(hwnd, msg, wparam, lparam)
		return ret
	case WM_KEYDOWN:
		vk := int(wparam)
		isRepeat := (lparam & (1 << 30)) != 0
		if vk >= 0 && vk < 256 && globalWnd != nil {
			globalWnd.mu.Lock()
			globalWnd.KeyDown[vk] = true
			globalWnd.mu.Unlock()
			if globalWnd.OnKeyClick != nil && !isRepeat {
				globalWnd.OnKeyClick(vk)
			}
		}
		return 0
	case WM_KEYUP:
		vk := int(wparam)
		if vk >= 0 && vk < 256 && globalWnd != nil {
			globalWnd.mu.Lock()
			globalWnd.KeyDown[vk] = false
			globalWnd.mu.Unlock()
		}
		return 0
	case WM_CHAR:
		if globalWnd != nil && globalWnd.OnCharInput != nil {
			globalWnd.OnCharInput(rune(wparam))
		}
		return 0
	case WM_LBUTTONDOWN:
		if globalWnd != nil && globalWnd.OnMouseClick != nil {
			globalWnd.OnMouseClick(1)
		}
		return 0
	case 0x0202: // WM_LBUTTONUP
		if globalWnd != nil && globalWnd.OnMouseRelease != nil {
			globalWnd.OnMouseRelease(1)
		}
		return 0
	case WM_RBUTTONDOWN:
		if globalWnd != nil && globalWnd.OnMouseClick != nil {
			globalWnd.OnMouseClick(2)
		}
		return 0
	case 0x0205: // WM_RBUTTONUP
		if globalWnd != nil && globalWnd.OnMouseRelease != nil {
			globalWnd.OnMouseRelease(2)
		}
		return 0
	case WM_MBUTTONDOWN:
		if globalWnd != nil && globalWnd.OnMouseClick != nil {
			globalWnd.OnMouseClick(3)
		}
		return 0
	case 0x0208: // WM_MBUTTONUP
		if globalWnd != nil && globalWnd.OnMouseRelease != nil {
			globalWnd.OnMouseRelease(3)
		}
		return 0
	case WM_ERASEBKGND:
		return 1 // Prevent Win32 background erasing flicker and repaint floods
	case WM_PAINT:
		var ps [72]byte
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps[0])))
		if hdc != 0 {
			procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps[0])))
		}
		return 0
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, msg, wparam, lparam)
	return ret
}

// NewNativeWindow creates a real graphical desktop window.
func NewNativeWindow(title string, width, height int) (*Window, error) {
	runtime.LockOSThread() // Pin goroutine to native OS thread for reliable Win32 message pumping
	threadLockOwned := true
	var createdHwnd, createdHdc uintptr
	var wnd *Window
	handedOff := false
	defer func() {
		if handedOff {
			return
		}
		if createdHdc != 0 && createdHwnd != 0 {
			procReleaseDC.Call(createdHwnd, createdHdc)
		}
		if createdHwnd != 0 {
			procDestroyWindow.Call(createdHwnd)
		}
		if globalWnd == wnd {
			globalWnd = nil
		}
		if threadLockOwned {
			runtime.UnlockOSThread()
		}
	}()
	procSetProcessDPIAware.Call()            // Enable 1:1 hardware pixel scaling
	procDisableProcessWindowsGhosting.Call() // Prevent Windows from falsely marking application as "Not Responding"

	className, err := syscall.UTF16PtrFromString("MinecraftGoClass")
	if err != nil {
		return nil, fmt.Errorf("encode Win32 window class name: %w", err)
	}
	windowTitle, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return nil, fmt.Errorf("encode Win32 window title: %w", err)
	}

	hInstance, _, callErr := procGetModuleHandleW.Call(0)
	if hInstance == 0 {
		if callErr != syscall.Errno(0) {
			return nil, fmt.Errorf("GetModuleHandleW failed: %w", callErr)
		}
		return nil, fmt.Errorf("GetModuleHandleW returned a null module handle")
	}

	wndClass := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		Style:         0x0003, // CS_HREDRAW | CS_VREDRAW
		LpfnWndProc:   syscall.NewCallback(wndProc),
		HInstance:     hInstance,
		LpszClassName: className,
	}

	classAtom, _, callErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wndClass)))
	if classAtom == 0 && callErr != syscall.Errno(1410) { // ERROR_CLASS_ALREADY_EXISTS is safe to reuse.
		if callErr != syscall.Errno(0) {
			return nil, fmt.Errorf("RegisterClassExW failed: %w", callErr)
		}
		return nil, fmt.Errorf("RegisterClassExW returned a zero class atom")
	}

	hwnd, _, callErr := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(windowTitle)),
		WS_OVERLAPPEDWINDOW|WS_VISIBLE,
		100, 100,
		uintptr(width+16), uintptr(height+39),
		0, 0, hInstance, 0,
	)

	if hwnd == 0 {
		if callErr != syscall.Errno(0) {
			return nil, fmt.Errorf("CreateWindowExW failed: %w", callErr)
		}
		return nil, fmt.Errorf("CreateWindowExW returned a null window handle")
	}
	createdHwnd = hwnd

	procShowWindow.Call(hwnd, SW_SHOW)
	procUpdateWindow.Call(hwnd)

	hdc, _, callErr := procGetDC.Call(hwnd)
	if hdc == 0 {
		if callErr != syscall.Errno(0) {
			return nil, fmt.Errorf("GetDC failed: %w", callErr)
		}
		return nil, fmt.Errorf("GetDC returned a null device context")
	}
	createdHdc = hdc

	wnd = &Window{
		Hwnd:   hwnd,
		Hdc:    hdc,
		Width:  width,
		Height: height,
	}

	wnd.bmi.BmiHeader = BITMAPINFOHEADER{
		BiSize:        uint32(unsafe.Sizeof(BITMAPINFOHEADER{})),
		BiWidth:       int32(width),
		BiHeight:      -int32(height),
		BiPlanes:      1,
		BiBitCount:    32,
		BiCompression: DIB_RGB_COLORS,
	}

	globalWnd = wnd

	// Auto capture mouse by default for true FPS gaming
	wnd.SetMouseCaptured(true)
	wnd.threadLocked = true
	threadLockOwned = false
	handedOff = true

	return wnd, nil
}

// SetMouseCaptured locks or releases the mouse cursor to/from the window center.
func (w *Window) SetMouseCaptured(capture bool) {
	w.mu.Lock()
	defer w.mu.Unlock()

	// ShowCursor maintains a counter, so duplicate focus notifications must not
	// repeatedly change the process-wide cursor visibility state.
	if w.MouseCaptured == capture {
		return
	}
	w.MouseCaptured = capture
	if capture {
		if !adjustCursorVisibility(false, func(visible bool) int32 {
			show := uintptr(0)
			if visible {
				show = 1
			}
			count, _, _ := procShowCursor.Call(show)
			return int32(count)
		}) {
			log.Printf("[Window] ShowCursor(FALSE) did not hide the cursor after %d adjustments", maxCursorVisibilityAdjustments)
		}
		w.recenterMouse()
	} else {
		if !adjustCursorVisibility(true, func(visible bool) int32 {
			show := uintptr(0)
			if visible {
				show = 1
			}
			count, _, _ := procShowCursor.Call(show)
			return int32(count)
		}) {
			log.Printf("[Window] ShowCursor(TRUE) did not show the cursor after %d adjustments", maxCursorVisibilityAdjustments)
		}
	}
}

const maxCursorVisibilityAdjustments = 128

// adjustCursorVisibility applies the normal ShowCursor threshold semantics but
// bounds calls made on the native window thread in case the API counter behaves
// unexpectedly. The callback returns the display counter after each adjustment.
func adjustCursorVisibility(visible bool, showCursor func(visible bool) int32) bool {
	for i := 0; i < maxCursorVisibilityAdjustments; i++ {
		count := showCursor(visible)
		if visible && count >= 0 || !visible && count < 0 {
			return true
		}
	}
	return false
}

func (w *Window) SetPanicHandler(handler func(message string, recovered any, stack []byte)) {
	w.OnPanic = handler
}

func (w *Window) SetPresentErrorHandler(handler func(error)) {
	w.mu.Lock()
	w.OnPresentError = handler
	w.mu.Unlock()
}

func (w *Window) reportPresentError(err error) {
	w.presentErrorOnce.Do(func() {
		w.mu.Lock()
		handler := w.OnPresentError
		w.mu.Unlock()
		if handler != nil {
			handler(err)
		}
	})
}

func (w *Window) recenterMouse() {
	var center POINT
	center.X = int32(w.Width / 2)
	center.Y = int32(w.Height / 2)
	procClientToScreen.Call(w.Hwnd, uintptr(unsafe.Pointer(&center)))
	w.centerScreenX = center.X
	w.centerScreenY = center.Y
	procSetCursorPos.Call(uintptr(w.centerScreenX), uintptr(w.centerScreenY))
}

// PollMouseDelta calculates 1:1 mouse movement delta and re-centers cursor.
func (w *Window) PollMouseDelta() (float64, float64) {
	if !w.MouseCaptured || w.Closed {
		return 0, 0
	}
	// Only track mouse delta if this window is currently in the active foreground!
	fg, _, _ := procGetForegroundWindow.Call()
	if fg != w.Hwnd {
		return 0, 0
	}

	var center POINT
	center.X = int32(w.Width / 2)
	center.Y = int32(w.Height / 2)
	procClientToScreen.Call(w.Hwnd, uintptr(unsafe.Pointer(&center)))

	var pt POINT
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))

	dx := float64(pt.X - center.X)
	dy := float64(pt.Y - center.Y)

	// Sub-pixel jitter filter: clamp deltas under 1.5 pixels to zero
	// Completely eliminates auto-drift caused by Windows display scaling (125%/150%) rounding
	if math.Abs(dx) < 1.5 {
		dx = 0
	}
	if math.Abs(dy) < 1.5 {
		dy = 0
	}

	if dx != 0 || dy != 0 {
		procSetCursorPos.Call(uintptr(center.X), uintptr(center.Y))
	}

	return dx, dy
}

// GetCursorClientPos queries current cursor position mapped accurately to framebuffer pixel coordinates.
func (w *Window) GetCursorClientPos(frameW, frameH int) (int, int) {
	var pt POINT
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procScreenToClient.Call(w.Hwnd, uintptr(unsafe.Pointer(&pt)))

	var rect RECT
	procGetClientRect.Call(w.Hwnd, uintptr(unsafe.Pointer(&rect)))
	cw := rect.Right - rect.Left
	ch := rect.Bottom - rect.Top
	if cw <= 0 || ch <= 0 || frameW <= 0 || frameH <= 0 {
		return int(pt.X), int(pt.Y)
	}

	// Map client coordinates to framebuffer pixel space
	fx := int(pt.X) * frameW / int(cw)
	fy := int(pt.Y) * frameH / int(ch)
	return fx, fy
}

// IsMouseDown queries whether the given mouse button (1=Left, 2=Right) is currently physically pressed down.
func (w *Window) IsMouseDown(btn int) bool {
	if w.Closed {
		return false
	}
	fg, _, _ := procGetForegroundWindow.Call()
	if fg != w.Hwnd {
		return false
	}
	var vk int
	if btn == 1 {
		vk = 0x01 // VK_LBUTTON
	} else if btn == 2 {
		vk = 0x02 // VK_RBUTTON
	} else if btn == 3 {
		vk = 0x04 // VK_MBUTTON
	} else {
		return false
	}
	ret, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return (ret & 0x8000) != 0
}

func (w *Window) IsKeyDown(vkCode int) bool {
	if vkCode < 0 || vkCode >= 256 || w.Closed {
		return false
	}
	// 1. Check window message-pump tracked key state (most reliable for focused window)
	w.mu.Lock()
	down := w.KeyDown[vkCode]
	w.mu.Unlock()
	if down {
		return true
	}

	// 2. Real-time physical hardware key press state
	ret, _, _ := procGetAsyncKeyState.Call(uintptr(vkCode))
	return (ret & 0x8000) != 0
}

func (w *Window) PollEvents() bool {
	if w.Closed {
		return false
	}
	var msg MSG
	continuePolling := processWindowMessageBatch(maxWindowMessagesPerPoll,
		func() (bool, bool) {
			if w.Closed {
				return true, true
			}
			r, _, _ := procPeekMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, PM_REMOVE)
			return r != 0, r != 0 && msg.Message == WM_QUIT
		},
		func() {
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
		},
		func() bool {
			// If the regular queue remains saturated, remove WM_QUIT directly so
			// a continuous stream of ordinary messages cannot starve shutdown.
			r, _, _ := procPeekMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, WM_QUIT, WM_QUIT, PM_REMOVE)
			return r != 0
		},
	)
	if !continuePolling {
		w.Closed = true
		return false
	}
	return !w.Closed
}

func (w *Window) Present(fb *Framebuffer) {
	if w == nil || w.Closed {
		return
	}
	if w.Hdc == 0 {
		w.reportPresentError(fmt.Errorf("window has no GDI device context"))
		return
	}
	if fb == nil || w.Width <= 0 || w.Height <= 0 || fb.Width <= 0 || fb.Height <= 0 {
		w.reportPresentError(fmt.Errorf("invalid window or framebuffer dimensions"))
		return
	}
	// StretchDIBits receives a pointer into a Go slice. Reject inconsistent
	// dimensions before crossing the native boundary so GDI cannot read past it.
	const maxBitmapDimension = int(^uint32(0) >> 1)
	if fb.Width > maxBitmapDimension || fb.Height > maxBitmapDimension ||
		fb.Width > len(fb.Color)/fb.Height {
		w.reportPresentError(fmt.Errorf("framebuffer dimensions %dx%d do not fit its %d-pixel color buffer", fb.Width, fb.Height, len(fb.Color)))
		return
	}
	w.bmi.BmiHeader.BiWidth = int32(fb.Width)
	w.bmi.BmiHeader.BiHeight = -int32(fb.Height)
	lines, _, callErr := procStretchDIBits.Call(
		w.Hdc,
		0, 0, uintptr(w.Width), uintptr(w.Height),
		0, 0, uintptr(fb.Width), uintptr(fb.Height),
		uintptr(unsafe.Pointer(&fb.Color[0])),
		uintptr(unsafe.Pointer(&w.bmi)),
		DIB_RGB_COLORS,
		SRCCOPY,
	)
	if lines == 0 || lines == uintptr(^uint32(0)) {
		if callErr != syscall.Errno(0) {
			w.reportPresentError(fmt.Errorf("StretchDIBits failed: %w", callErr))
		} else {
			w.reportPresentError(fmt.Errorf("StretchDIBits returned %d scan lines", lines))
		}
	}
}

// ToggleFullscreen toggles between standard windowed mode and seamless borderless fullscreen mode.
func (w *Window) ToggleFullscreen() {
	w.fullscreenMu.Lock()
	defer w.fullscreenMu.Unlock()

	w.mu.Lock()
	enterFullscreen := !w.IsFullscreen
	hwnd := w.Hwnd
	if !enterFullscreen {
		savedStyle := w.savedStyle
		savedPlacement := w.savedPlacement
		w.mu.Unlock()

		// These calls can synchronously dispatch WM_SIZE. Never hold w.mu while
		// making them because wndProc takes the same lock to update dimensions.
		procSetWindowLongW.Call(hwnd, uintptr(GWL_STYLE), uintptr(savedStyle))
		procSetWindowPlacement.Call(hwnd, uintptr(unsafe.Pointer(&savedPlacement)))
		procSetWindowPos.Call(
			hwnd,
			0, 0, 0, 0, 0,
			uintptr(SWP_NOMOVE|SWP_NOSIZE|SWP_NOZORDER|SWP_FRAMECHANGED),
		)

		var rc RECT
		procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
		cw := int(rc.Right - rc.Left)
		ch := int(rc.Bottom - rc.Top)
		w.mu.Lock()
		if cw > 0 && ch > 0 {
			w.Width = cw
			w.Height = ch
		}
		w.IsFullscreen = false
		w.mu.Unlock()
	} else {
		w.mu.Unlock()
		// 1. Save current window placement and window styles
		var savedPlacement WINDOWPLACEMENT
		savedPlacement.Length = uint32(unsafe.Sizeof(savedPlacement))
		procGetWindowPlacement.Call(hwnd, uintptr(unsafe.Pointer(&savedPlacement)))
		style, _, _ := procGetWindowLongW.Call(hwnd, uintptr(GWL_STYLE))
		savedStyle := uint32(style)

		// 2. Query monitor dimensions of active window
		hMon, _, _ := procMonitorFromWindow.Call(hwnd, 2) // MONITOR_DEFAULTTONEAREST = 2
		var mi MONITORINFO
		mi.CbSize = uint32(unsafe.Sizeof(mi))
		procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi)))

		monX := int(mi.RcMonitor.Left)
		monY := int(mi.RcMonitor.Top)
		monW := int(mi.RcMonitor.Right - mi.RcMonitor.Left)
		monH := int(mi.RcMonitor.Bottom - mi.RcMonitor.Top)
		if monW <= 0 || monH <= 0 {
			sw, _, _ := procGetSystemMetrics.Call(uintptr(SM_CXSCREEN))
			sh, _, _ := procGetSystemMetrics.Call(uintptr(SM_CYSCREEN))
			monX = 0
			monY = 0
			monW = int(sw)
			monH = int(sh)
		}

		// 3. Switch window style to borderless popup
		newStyle := (savedStyle &^ WS_OVERLAPPEDWINDOW) | WS_POPUP | WS_VISIBLE
		procSetWindowLongW.Call(hwnd, uintptr(GWL_STYLE), uintptr(newStyle))

		// 4. Position window to cover entire active monitor
		procSetWindowPos.Call(
			hwnd,
			uintptr(HWND_TOP),
			uintptr(monX), uintptr(monY), uintptr(monW), uintptr(monH),
			uintptr(SWP_FRAMECHANGED|SWP_SHOWWINDOW),
		)

		w.mu.Lock()
		w.savedPlacement = savedPlacement
		w.savedStyle = savedStyle
		w.IsFullscreen = true
		w.Width = monW
		w.Height = monH
		w.mu.Unlock()
	}
	w.recenterMouse()
}

func (w *Window) Close() {
	w.closeOnce.Do(func() {
		w.Closed = true
		if w.MouseCaptured {
			w.SetMouseCaptured(false)
		}
		hwnd := w.Hwnd
		if w.Hdc != 0 {
			procReleaseDC.Call(hwnd, w.Hdc)
			w.Hdc = 0
		}
		if hwnd != 0 {
			// Clear the public handle before DestroyWindow synchronously sends
			// WM_DESTROY, so deferred cleanup cannot destroy it a second time.
			w.Hwnd = 0
			procDestroyWindow.Call(hwnd)
		}
		if globalWnd == w {
			globalWnd = nil
		}
		procPostQuitMessage.Call(0)
		if w.threadLocked {
			w.threadLocked = false
			runtime.UnlockOSThread()
		}
	})
}

// RequestClose asks the native message loop to exit. Resource destruction is
// deferred to Close after dispatch returns, avoiding DestroyWindow reentrancy
// from a window procedure or input callback.
func (w *Window) RequestClose() {
	if w == nil || w.Closed {
		return
	}
	w.Closed = true
}
