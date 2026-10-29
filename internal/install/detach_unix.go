//go:build !windows

package install

import "syscall"

// detachAttr faz o processo filho sobreviver ao fim do CLI (nova sessão).
func detachAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setsid: true}
}
