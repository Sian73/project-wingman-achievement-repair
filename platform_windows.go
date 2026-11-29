//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	kernel32Platform        = syscall.NewLazyDLL("kernel32.dll")
	procMoveFileExW         = kernel32Platform.NewProc("MoveFileExW")
	procCreateSnapshot      = kernel32Platform.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW     = kernel32Platform.NewProc("Process32FirstW")
	procProcess32NextW      = kernel32Platform.NewProc("Process32NextW")
	procCloseHandlePlatform = kernel32Platform.NewProc("CloseHandle")
)

const (
	moveFileReplaceExisting = 0x00000001
	moveFileWriteThrough    = 0x00000008
	th32csSnapProcess       = 0x00000002
	invalidHandleValue      = ^uintptr(0)
)

type processEntry32W struct {
	Size            uint32
	CntUsage        uint32
	ProcessID       uint32
	DefaultHeapID   uintptr
	ModuleID        uint32
	CntThreads      uint32
	ParentProcessID uint32
	PriClassBase    int32
	Flags           uint32
	ExeFile         [260]uint16
}

func replaceFileAtomic(source, destination string) error {
	sourceUTF16, err := syscall.UTF16PtrFromString(source)
	if err != nil {
		return err
	}
	destinationUTF16, err := syscall.UTF16PtrFromString(destination)
	if err != nil {
		return err
	}
	r1, _, callErr := procMoveFileExW.Call(
		uintptr(unsafe.Pointer(sourceUTF16)),
		uintptr(unsafe.Pointer(destinationUTF16)),
		moveFileReplaceExisting|moveFileWriteThrough,
	)
	if r1 == 0 {
		return fmt.Errorf("MoveFileExW：%v", callErr)
	}
	return nil
}

func isGameRunning() (bool, error) {
	handle, _, callErr := procCreateSnapshot.Call(th32csSnapProcess, 0)
	if handle == invalidHandleValue {
		return false, fmt.Errorf("%s", tr("err.enumerate_processes", callErr))
	}
	defer procCloseHandlePlatform.Call(handle)
	entry := processEntry32W{Size: uint32(unsafe.Sizeof(processEntry32W{}))}
	r1, _, _ := procProcess32FirstW.Call(handle, uintptr(unsafe.Pointer(&entry)))
	for r1 != 0 {
		name := syscall.UTF16ToString(entry.ExeFile[:])
		if equalFoldASCII(name, "ProjectWingman.exe") || equalFoldASCII(name, "ProjectWingman-Win64-Shipping.exe") {
			return true, nil
		}
		r1, _, _ = procProcess32NextW.Call(handle, uintptr(unsafe.Pointer(&entry)))
	}
	return false, nil
}

func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range len(a) {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
