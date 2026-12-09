package config

import (
	"os"
	"path/filepath"
	"strings"
)

// Config centraliza configuracoes de execucao do Studio Reversa (local ou VPS).
type Config struct {
	Port            string
	DataDir         string
	Mode            string // "local" | "vps"
	CraftCLIPath    string
	MaxUploadBytes  int64
}

// Load carrega configuracoes de ambiente aplicando defaults seguros.
func Load() Config {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}
	dataDir := strings.TrimSpace(os.Getenv("DATA_DIR"))
	if dataDir == "" {
		dataDir = filepath.Join(".", "data")
	}
	mode := strings.ToLower(strings.TrimSpace(os.Getenv("REVERSA_MODE")))
	if mode != "vps" {
		mode = "local"
	}
	return Config{
		Port:           port,
		DataDir:        dataDir,
		Mode:           mode,
		CraftCLIPath:   strings.TrimSpace(os.Getenv("CRAFT_ANYTHING_CLI")),
		MaxUploadBytes: 128 << 20, // 128 MiB por envio
	}
}
