//go:build !windows

package ui

// EnableANSI não faz nada fora do Windows: terminais Unix já entendem ANSI.
func EnableANSI() {}
