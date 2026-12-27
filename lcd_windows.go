package main

import (
	"errors"
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	defaultSDK  = `C:\ProgramData\HP\LCDDisplayHelper\bin\witmodSdkOther.dll`
	lcdHardware = "vid_03f0&pid_7397&mi_01"
	reportSize  = 1024
)

var hidInterface = windows.GUID{Data1: 0x4d1e55b2, Data2: 0xf16f, Data3: 0x11cf, Data4: [8]byte{0x88, 0xcb, 0x00, 0x11, 0x11, 0x00, 0x00, 0x30}}

// lcdDevice wraps the five SDK calls this tool is allowed to use. Storage,
// firmware and pump related exports are intentionally not resolved.
type lcdDevice struct {
	init, open, sync, write, closeProc *windows.Proc
	handle                             uintptr
	path                               *byte
	lastResult                         int32
}

func findLCD() (string, error) {
	paths, err := windows.CM_Get_Device_Interface_List("", &hidInterface, windows.CM_GET_DEVICE_INTERFACE_LIST_PRESENT)
	if err != nil {
		return "", fmt.Errorf("list HID devices: %w", err)
	}
	for _, p := range paths {
		if strings.Contains(strings.ToLower(p), lcdHardware) {
			return p, nil
		}
	}
	return "", errors.New("LCD not found")
}

func openLCD(sdk string) (*lcdDevice, error) {
	path, err := findLCD()
	if err != nil {
		return nil, err
	}
	h, err := windows.LoadLibraryEx(sdk, 0, windows.LOAD_WITH_ALTERED_SEARCH_PATH)
	if err != nil {
		return nil, fmt.Errorf("load SDK: %w", err)
	}
	dll := &windows.DLL{Name: sdk, Handle: h}
	d := &lcdDevice{}
	for name, dst := range map[string]**windows.Proc{
		"CWitmodHid_Init":             &d.init,
		"CWitmodHid_OpenPath":         &d.open,
		"CWitmodHid_SynchronizeImage": &d.sync,
		"CWitmodHid_HidWriteBuff":     &d.write,
		"CWitmodHid_Close":            &d.closeProc,
	} {
		if *dst, err = dll.FindProc(name); err != nil {
			return nil, err
		}
	}
	if d.path, err = windows.BytePtrFromString(path); err != nil {
		return nil, err
	}
	d.init.Call() // OpenPath always returns NULL before Init.
	d.handle, _, _ = d.open.Call(uintptr(unsafe.Pointer(d.path)))
	if d.handle == 0 {
		return nil, errors.New("open LCD failed")
	}
	return d, nil
}

// show displays a JPEG without storing it in the device.
func (d *lcdDevice) show(file string) error {
	p, err := windows.BytePtrFromString(file)
	if err != nil {
		return err
	}
	r, _, _ := d.sync.Call(d.handle, uintptr(unsafe.Pointer(p)))
	d.lastResult = int32(r)
	if d.lastResult < 0 {
		return fmt.Errorf("send image failed (%d)", d.lastResult)
	}
	return nil
}

func (d *lcdDevice) handshake() error {
	var b [reportSize + 1]byte
	b[0], b[5] = 1, 1
	r, _, _ := d.write.Call(d.handle, uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(d.path)))
	if int32(r) == -1 {
		return errors.New("handshake failed")
	}
	return nil
}

func (d *lcdDevice) close() error {
	d.closeProc.Call(d.handle)
	return nil
}
