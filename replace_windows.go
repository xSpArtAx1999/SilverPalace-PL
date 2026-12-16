//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var moveFile = syscall.NewLazyDLL("kernel32.dll").NewProc("MoveFileExW")

func replaceFile(src, dst string, exists bool) error {
	a, e := syscall.UTF16PtrFromString(src)
	if e != nil {
		return e
	}
	b, e := syscall.UTF16PtrFromString(dst)
	if e != nil {
		return e
	}
	flags := uintptr(8)
	if exists {
		flags |= 1
	}
	r, _, err := moveFile.Call(uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b)), flags)
	if r == 0 {
		return err
	}
	return nil
}
