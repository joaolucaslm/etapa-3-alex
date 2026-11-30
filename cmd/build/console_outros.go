//go:build !windows

package main

// prepararConsole não precisa fazer nada fora do Windows: os terminais já usam UTF-8.
func prepararConsole() {}
