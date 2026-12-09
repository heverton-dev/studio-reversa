//go:build !windows

package main

func isWindowsDesktopMode() bool {
	return false
}

func instanciaLocalAtiva(_ string) bool {
	return false
}

func abrirJanelaAppLocal(_ string) {}
