package main

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	text "text/template"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The "setup" and "unsetup" commands are the part of the installer that needs
// more than copying files. Both need administrator rights.

const taskName = "OMEN LCD Lite"

// taskXML starts the program elevated when the user logs on. The security
// descriptor lets that user start and query the task, but not change it.
var taskXML = text.Must(text.New("task").Parse(`<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <Description>OMEN LCD Lite shows CPU and GPU values on the HP OMEN LCD.</Description>
    <SecurityDescriptor>D:P(A;;FA;;;BA)(A;;FA;;;SY)(A;;FRFX;;;{{.SID}})</SecurityDescriptor>
  </RegistrationInfo>
  <Triggers>
    <LogonTrigger><Enabled>true</Enabled><UserId>{{.SID}}</UserId><Delay>PT20S</Delay></LogonTrigger>
  </Triggers>
  <Principals>
    <Principal id="Author"><UserId>{{.SID}}</UserId><LogonType>InteractiveToken</LogonType><RunLevel>HighestAvailable</RunLevel></Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <Priority>7</Priority>
  </Settings>
  <Actions Context="Author">
    <Exec><Command>{{.Exe}}</Command><Arguments>run --status-file "{{.Status}}"</Arguments><WorkingDirectory>{{.Dir}}</WorkingDirectory></Exec>
  </Actions>
</Task>
`))

func taskDefinition(sid, exe, status string) ([]byte, error) {
	escape := func(s string) string {
		var b strings.Builder
		_ = xml.EscapeText(&b, []byte(s))
		return b.String()
	}
	var b bytes.Buffer
	err := taskXML.Execute(&b, map[string]string{"SID": sid, "Exe": escape(exe), "Dir": escape(filepath.Dir(exe)), "Status": escape(status)})
	out := []byte{0xFF, 0xFE} // Task Scheduler wants UTF-16
	for _, u := range utf16.Encode([]rune(b.String())) {
		out = binary.LittleEndian.AppendUint16(out, u)
	}
	return out, err
}

func systemTool(name string, args ...string) error {
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	c := exec.Command(filepath.Join(dir, name), args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if out, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w: %s", name, err, bytes.TrimSpace(out))
	}
	return nil
}

// sessionUser returns the SID of the user at the screen. That can be someone
// else than the administrator who approved the installation.
func sessionUser() (string, error) {
	var session uint32
	if err := windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session); err == nil {
		query := windows.NewLazySystemDLL("wtsapi32.dll").NewProc("WTSQuerySessionInformationW")
		info := func(class uintptr) string {
			var p *uint16
			var n uint32
			if r, _, _ := query.Call(0, uintptr(session), class, uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&n))); r == 0 {
				return ""
			}
			defer windows.WTSFreeMemory(uintptr(unsafe.Pointer(p)))
			return windows.UTF16PtrToString(p)
		}
		const userName, domainName = 5, 7
		if user := info(userName); user != "" {
			if sid, _, _, err := windows.LookupSID("", info(domainName)+`\`+user); err == nil {
				return sid.String(), nil
			}
		}
	}
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", err
	}
	return u.User.Sid.String(), nil
}

func sharedData() (string, error) {
	dir, err := windows.KnownFolderPath(windows.FOLDERID_ProgramData, 0)
	return filepath.Join(dir, "omen-lcd-lite"), err
}

// secureFolder creates an empty folder that only administrators can change,
// because the elevated program writes there.
func secureFolder(dir string) error {
	if err := os.RemoveAll(dir); err != nil { // does not follow links
		return err
	}
	sd, err := windows.SecurityDescriptorFromString("O:BAD:P(A;OICI;FA;;;BA)(A;OICI;FA;;;SY)(A;OICI;FRFX;;;BU)")
	if err != nil {
		return err
	}
	sa := windows.SecurityAttributes{SecurityDescriptor: sd}
	sa.Length = uint32(unsafe.Sizeof(sa))
	p, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	return windows.CreateDirectory(p, &sa)
}

func setup() error {
	if !elevated() {
		return errors.New("setup needs administrator rights")
	}
	endOthers()
	dir, err := sharedData()
	if err != nil {
		return err
	}
	if err := secureFolder(dir); err != nil {
		return err
	}
	sid, err := sessionUser()
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	def, err := taskDefinition(sid, exe, filepath.Join(dir, "status.txt"))
	if err != nil {
		return err
	}
	file := filepath.Join(dir, "task.xml")
	if err := os.WriteFile(file, def, 0o644); err != nil {
		return err
	}
	defer os.Remove(file)
	return systemTool("schtasks.exe", "/create", "/f", "/tn", taskName, "/xml", file)
}

// unsetup undoes setup and gets HP's display going again.
func unsetup(helpers []string) error {
	if !elevated() {
		return errors.New("unsetup needs administrator rights")
	}
	endOthers()
	var failed error
	if systemTool("schtasks.exe", "/query", "/tn", taskName) == nil {
		failed = systemTool("schtasks.exe", "/delete", "/f", "/tn", taskName)
	}
	restoreHelpers(helpers)
	dir, err := sharedData()
	if err == nil {
		err = os.RemoveAll(dir)
	}
	return errors.Join(failed, err)
}

// endOthers stops every other copy of this program. A normal stop is tried
// first; it does not reach the sessions of other users.
func endOthers() {
	_ = signal(stopName)
	for i := 0; ; i++ {
		pids := otherCopies()
		if len(pids) == 0 {
			return
		}
		if i == 30 {
			for _, pid := range pids {
				if h, err := windows.OpenProcess(windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, pid); err == nil {
					_ = windows.TerminateProcess(h, 1)
					_, _ = windows.WaitForSingleObject(h, 3000)
					windows.CloseHandle(h)
				}
			}
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func otherCopies() (pids []uint32) {
	eachProcess([]string{"omen-lcd-lite.exe"}, func(pid uint32) {
		if pid != windows.GetCurrentProcessId() {
			pids = append(pids, pid)
		}
	})
	return pids
}

// restoreHelpers continues helpers that are still suspended, by an older
// version of this program or by hand. A working helper is not touched.
func restoreHelpers(names []string) (restored int) {
	var pids []uint32
	eachProcess(names, func(pid uint32) { pids = append(pids, pid) })
	for _, pid := range pids {
		const most = 8 // suspensions can be nested
		for i := 0; i < most && isSuspended(pid); i++ {
			h, err := windows.OpenProcess(windows.PROCESS_SUSPEND_RESUME, false, pid)
			if err != nil {
				break
			}
			ntResume.Call(uintptr(h))
			windows.CloseHandle(h)
			if !isSuspended(pid) {
				restored++
			}
		}
	}
	return restored
}

// isSuspended is true when most threads are suspended. Threads that wait in
// the kernel can show another reason.
func isSuspended(pid uint32) bool {
	type thread struct {
		_          [3]int64
		_          uint32
		_          uintptr
		_          [2]uintptr
		_          [3]uint32
		state      uint32
		waitReason uint32
	}
	buf := make([]uint64, 1<<20) // 8 MiB, aligned
	size := uint32(len(buf) * 8)
	if windows.NtQuerySystemInformation(windows.SystemProcessInformation, unsafe.Pointer(&buf[0]), size, &size) != nil {
		return false
	}
	for p := unsafe.Pointer(&buf[0]); ; {
		info := (*windows.SYSTEM_PROCESS_INFORMATION)(p)
		if uint32(info.UniqueProcessID) == pid {
			threads := unsafe.Slice((*thread)(unsafe.Add(p, unsafe.Sizeof(*info))), info.NumberOfThreads)
			n := 0
			for _, t := range threads {
				if t.state == 5 && t.waitReason == 5 { // waiting, suspended
					n++
				}
			}
			return n > 0 && n*2 > len(threads)
		}
		if info.NextEntryOffset == 0 {
			return false
		}
		p = unsafe.Add(p, info.NextEntryOffset)
	}
}
