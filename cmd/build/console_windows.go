package main

import "syscall"

// prepararConsole configura o console do Windows para UTF-8 (página de código
// 65001), para que acentos e símbolos como Σ, δ e → apareçam corretamente.
func prepararConsole() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	_, _, _ = kernel32.NewProc("SetConsoleOutputCP").Call(65001)
}
