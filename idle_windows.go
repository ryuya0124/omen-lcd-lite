package main

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	getLastInput = windows.NewLazySystemDLL("user32.dll").NewProc("GetLastInputInfo")
	getTickCount = kernel32.NewProc("GetTickCount")
	xinputState  = windows.NewLazySystemDLL("xinput1_4.dll").NewProc("XInputGetState")
)

// idleWatch tells how long nobody has used the PC. Windows does not count
// game controllers as input, so they are read separately.
type idleWatch struct {
	padUsed  time.Time
	pads     [4]bool // connected controllers
	nextScan time.Time
}

type gamepad struct {
	packet                 uint32
	buttons                uint16
	leftTrigger, rightTrig uint8
	thumbs                 [4]int16
}

// inUse ignores the noise of a controller that lies on the table.
func (g *gamepad) inUse() bool {
	const triggerNoise, thumbNoise = 30, 9000
	if g.buttons != 0 || g.leftTrigger > triggerNoise || g.rightTrig > triggerNoise {
		return true
	}
	for _, v := range g.thumbs {
		if v > thumbNoise || v < -thumbNoise {
			return true
		}
	}
	return false
}

func (w *idleWatch) idle(now time.Time) time.Duration {
	w.readPads(now)
	info := struct{ size, tick uint32 }{size: 8}
	if r, _, _ := getLastInput.Call(uintptr(unsafe.Pointer(&info))); r == 0 {
		return 0 // unknown: keep the screen on
	}
	tick, _, _ := getTickCount.Call()
	d := time.Duration(uint32(tick)-info.tick) * time.Millisecond // wraps correctly
	if !w.padUsed.IsZero() {
		d = min(d, now.Sub(w.padUsed))
	}
	return d
}

func (w *idleWatch) readPads(now time.Time) {
	if xinputState.Find() != nil {
		return
	}
	scan := !now.Before(w.nextScan) // asking for a missing controller is slow
	if scan {
		w.nextScan = now.Add(5 * time.Second)
	}
	for i := range w.pads {
		if !w.pads[i] && !scan {
			continue
		}
		var g gamepad
		r, _, _ := xinputState.Call(uintptr(i), uintptr(unsafe.Pointer(&g)))
		if w.pads[i] = r == 0; w.pads[i] && g.inUse() {
			w.padUsed = now
		}
	}
}
