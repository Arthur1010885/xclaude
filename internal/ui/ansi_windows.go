//go:build windows

package ui

import (
	"os"
	"syscall"
	"unsafe"
)

var (
	kernel32                        = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleMode              = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode              = kernel32.NewProc("SetConsoleMode")
	enableVirtualTerminalProcessing = 0x0004
)

// EnableANSI liga o processamento de sequências ANSI no console do Windows.
func EnableANSI() {
	for _, f := range []*os.File{os.Stdout, os.Stderr} {
		h := syscall.Handle(f.Fd())
		var mode uint32
		if r, _, _ := procGetConsoleMode.Call(uintptr(h), uintptr(unsafe.Pointer(&mode))); r == 0 {
			continue
		}
		_, _, _ = procSetConsoleMode.Call(uintptr(h), uintptr(mode|uint32(enableVirtualTerminalProcessing)))
	}
}
