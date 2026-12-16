//go:build windows

package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var user32 = syscall.NewLazyDLL("user32.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")
var shell = syscall.NewLazyDLL("shell32.dll")
var ole = syscall.NewLazyDLL("ole32.dll")
var create = user32.NewProc("CreateWindowExW")
var def = user32.NewProc("DefWindowProcW")
var send = user32.NewProc("SendMessageW")
var settext = user32.NewProc("SetWindowTextW")
var getlen = user32.NewProc("GetWindowTextLengthW")
var gettext = user32.NewProc("GetWindowTextW")
var msgbox = user32.NewProc("MessageBoxW")
var window, edit, font uintptr

// Retain the UTF-16 buffers for the lifetime of the UI. Win32 receives raw pointers.
var uiStrings []*uint16

func ptr(s string) uintptr {
	p, _ := syscall.UTF16PtrFromString(s)
	uiStrings = append(uiStrings, p)
	return uintptr(unsafe.Pointer(p))
}
func message(text string, flags uintptr) uintptr {
	r, _, _ := msgbox.Call(window, ptr(text), ptr("Silver Palace PL"), flags)
	return r
}
func set(h uintptr, s string) { settext.Call(h, ptr(s)) }
func input() string {
	n, _, _ := getlen.Call(edit)
	b := make([]uint16, n+1)
	gettext.Call(edit, uintptr(unsafe.Pointer(&b[0])), n+1)
	return syscall.UTF16ToString(b)
}
func control(class, text string, x, y, w, h int, id uintptr, style uintptr) uintptr {
	r, _, _ := create.Call(0, ptr(class), ptr(text), style|0x50000000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), window, id, 0, 0)
	if r != 0 {
		send.Call(r, 0x30, font, 1)
	}
	return r
}
func busy() error {
	snap, e := syscall.CreateToolhelp32Snapshot(2, 0)
	if e != nil {
		return fmt.Errorf("Nie można sprawdzić procesów: %w", e)
	}
	defer syscall.CloseHandle(snap)
	var p syscall.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	if e = syscall.Process32First(snap, &p); e != nil {
		return e
	}
	for {
		n := strings.ToLower(syscall.UTF16ToString(p.ExeFile[:]))
		if strings.Contains(n, "silverpalace") && !strings.Contains(n, "silverpalacepl") && (strings.Contains(n, "launcher") || strings.Contains(n, "client") || n == "silverpalace.exe") {
			return fmt.Errorf("Zamknij grę i launcher: %s", n)
		}
		e = syscall.Process32Next(snap, &p)
		if e != nil {
			if e == syscall.ERROR_NO_MORE_FILES {
				break
			}
			return e
		}
	}
	return nil
}

type browseInfo struct {
	owner, root, display, title uintptr
	flags                       uint32
	callback, lparam            uintptr
	image                       int32
}

func browse() {
	var display [260]uint16
	bi := browseInfo{owner: window, display: uintptr(unsafe.Pointer(&display[0])), title: ptr("Wybierz folder instalacji Silver Palace"), flags: 0x41}
	r, _, _ := shell.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&bi)))
	if r == 0 {
		return
	}
	defer ole.NewProc("CoTaskMemFree").Call(r)
	var path [260]uint16
	ok, _, _ := shell.NewProc("SHGetPathFromIDListW").Call(r, uintptr(unsafe.Pointer(&path[0])))
	if ok != 0 {
		set(edit, syscall.UTF16ToString(path[:]))
		check()
	}
}
func auto() string {
	var found []string
	drives, _, _ := kernel.NewProc("GetLogicalDrives").Call()
	for i := 0; i < 26; i++ {
		if drives&(1<<i) == 0 {
			continue
		}
		base := fmt.Sprintf("%c:\\", 'A'+i)
		kind, _, _ := kernel.NewProc("GetDriveTypeW").Call(ptr(base))
		if kind != 3 {
			continue
		}
		for _, p := range []string{"SilverPalaceLauncherGlobal", "Games/SilverPalaceLauncherGlobal", "Games/Silver Palace", "Silver Palace", "Program Files/SilverPalaceLauncherGlobal", "Program Files (x86)/SilverPalaceLauncherGlobal"} {
			if r, e := resolve(filepath.Join(base, p)); e == nil {
				found = append(found, r)
			}
		}
	}
	if len(found) == 1 {
		return found[0]
	}
	return ""
}

type wndClass struct {
	style                                           uint32
	proc                                            uintptr
	clsExtra, wndExtra                              int32
	instance, icon, cursor, background, menu, class uintptr
}
type winMsg struct {
	hwnd    uintptr
	msg     uint32
	w, l    uintptr
	time    uint32
	x, y    int32
	private uint32
}
