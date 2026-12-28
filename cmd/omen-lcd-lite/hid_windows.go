package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	lcdUsagePage = 0xFF1A
	writeTimeout = time.Second
)

var errNoLCD = errors.New("supported LCD not available")

// The program works only with these LCDs. The second one uses the same protocol
// in HP's software, but was never tried, so it must be asked for.
var (
	testedLCDs = []string{"03f0:7397"}
	knownLCDs  = []string{"03f0:7397", "0416:7397"}
)

var (
	hidInterface = windows.GUID{Data1: 0x4d1e55b2, Data2: 0xf16f, Data3: 0x11cf, Data4: [8]byte{0x88, 0xcb, 0x00, 0x11, 0x11, 0x00, 0x00, 0x30}}
	hidIDs       = regexp.MustCompile(`vid_([0-9a-f]{4})&pid_([0-9a-f]{4})`)

	hidDLL            = windows.NewLazySystemDLL("hid.dll")
	getPreparsedData  = hidDLL.NewProc("HidD_GetPreparsedData")
	freePreparsedData = hidDLL.NewProc("HidD_FreePreparsedData")
	getCaps           = hidDLL.NewProc("HidP_GetCaps")
)

type hidCaps struct {
	Usage, UsagePage, In, Out, Feature uint16
	_                                  [27]uint16
}

func pathID(path string) string {
	m := hidIDs.FindStringSubmatch(strings.ToLower(path))
	if m == nil {
		return ""
	}
	return m[1] + ":" + m[2]
}

func openHID(path string, access uint32) (windows.Handle, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	return windows.CreateFile(p, access, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_OVERLAPPED, 0)
}

// readCaps opens the device without read or write access.
func readCaps(path string) (c hidCaps, err error) {
	h, err := openHID(path, 0)
	if err != nil {
		return c, err
	}
	defer windows.CloseHandle(h)
	var data uintptr
	if r, _, e := getPreparsedData.Call(uintptr(h), uintptr(unsafe.Pointer(&data))); byte(r) == 0 {
		return c, e
	}
	defer freePreparsedData.Call(data)
	if r, _, _ := getCaps.Call(data, uintptr(unsafe.Pointer(&c))); uint32(r) != 0x110000 {
		return c, fmt.Errorf("HidP_GetCaps 0x%x", uint32(r))
	}
	return c, nil
}

// findLCD returns the display interface of the first matching device.
func findLCD(ids []string) (string, error) {
	paths, err := windows.CM_Get_Device_Interface_List("", &hidInterface, windows.CM_GET_DEVICE_INTERFACE_LIST_PRESENT)
	if err != nil {
		return "", fmt.Errorf("list HID devices: %w", err)
	}
	for _, id := range ids {
		for _, p := range paths {
			if pathID(p) != id {
				continue
			}
			if c, err := readCaps(p); err == nil && c.UsagePage == lcdUsagePage && c.Out == reportSize {
				return p, nil
			}
		}
	}
	return "", errNoLCD
}

type lcdDevice struct {
	handle windows.Handle
	event  windows.Handle
	ov     windows.Overlapped
	buf    [reportSize]byte
	litAt  time.Time
}

func openLCD(ids []string) (*lcdDevice, error) {
	path, err := findLCD(ids)
	if err != nil {
		return nil, err
	}
	d := &lcdDevice{}
	if d.event, err = windows.CreateEvent(nil, 1, 0, nil); err != nil {
		return nil, err
	}
	if d.handle, err = openHID(path, windows.GENERIC_READ|windows.GENERIC_WRITE); err != nil {
		windows.CloseHandle(d.event)
		return nil, fmt.Errorf("open LCD: %w", err)
	}
	return d, nil
}

func (d *lcdDevice) close() {
	if d != nil {
		windows.CloseHandle(d.handle)
		windows.CloseHandle(d.event)
	}
}

// show sends a JPEG straight from memory. The gap spreads the USB traffic.
func (d *lcdDevice) show(jpg []byte, gap time.Duration) error {
	for i := range packetCount(len(jpg)) {
		if i > 0 && gap > 0 {
			time.Sleep(gap)
		}
		fillPacket(&d.buf, jpg, i)
		if err := d.write(); err != nil {
			return fmt.Errorf("packet %d: %w", i, err)
		}
	}
	return nil
}

// light sets the brightness now and then, so that the screen also comes back
// after something else has turned it off.
func (d *lcdDevice) light(percent int) error {
	if !d.litAt.IsZero() && time.Since(d.litAt) < time.Minute {
		return nil
	}
	if err := d.setBrightness(percent); err != nil {
		return err
	}
	d.litAt = time.Now()
	return nil
}

func (d *lcdDevice) setBrightness(percent int) error {
	fillBrightness(&d.buf, percent)
	if err := d.write(); err != nil {
		return fmt.Errorf("brightness: %w", err)
	}
	return nil
}

func (d *lcdDevice) write() error {
	d.ov = windows.Overlapped{HEvent: d.event}
	err := windows.WriteFile(d.handle, d.buf[:], nil, &d.ov)
	if err != nil && !errors.Is(err, windows.ERROR_IO_PENDING) {
		return err
	}
	var n uint32
	if ev, _ := windows.WaitForSingleObject(d.event, uint32(writeTimeout/time.Millisecond)); ev != windows.WAIT_OBJECT_0 {
		_ = windows.CancelIoEx(d.handle, &d.ov)
		_ = windows.GetOverlappedResult(d.handle, &d.ov, &n, true)
		return errors.New("write timed out")
	}
	if err := windows.GetOverlappedResult(d.handle, &d.ov, &n, false); err != nil {
		return err
	}
	if n != reportSize {
		return fmt.Errorf("short write %d", n)
	}
	return nil
}
