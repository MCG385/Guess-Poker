package main

import "syscall"

func enableANSI() {
	k := syscall.NewLazyDLL("kernel32.dll")
	p := k.NewProc("SetConsoleMode")
	p.Call(uintptr(syscall.Stdout), 7)
}
