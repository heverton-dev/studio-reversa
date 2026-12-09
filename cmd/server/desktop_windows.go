//go:build windows

package main

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const createNoWindow = 0x08000000

func isWindowsDesktopMode() bool {
	return true
}

func instanciaLocalAtiva(port string) bool {
	c := &http.Client{Timeout: 600 * time.Millisecond}
	resp, err := c.Get("http://127.0.0.1:" + port + "/health")
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func resolverNavegadorApp() string {
	candidatos := []string{
		"msedge.exe",
		"chrome.exe",
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(os.Getenv("LocalAppData"), "Google", "Chrome", "Application", "chrome.exe"),
	}
	for _, cand := range candidatos {
		if strings.TrimSpace(cand) == "" {
			continue
		}
		if p, err := exec.LookPath(cand); err == nil {
			return p
		}
		if info, err := os.Stat(cand); err == nil && !info.IsDir() {
			return cand
		}
	}
	return ""
}

func abrirJanelaAppLocal(targetURL string) {
	nav := resolverNavegadorApp()
	var cmd *exec.Cmd
	if nav != "" {
		cmd = exec.Command(nav, "--app="+targetURL, "--new-window")
	} else {
		cmd = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", targetURL)
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
	_ = cmd.Start()
}
