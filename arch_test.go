package main_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

var forbiddenHorizontal = map[string]bool{
	"models":       true,
	"controllers":  true,
	"services":     true,
	"repositories": true,
}

func TestVSAArchitectureBoundaries(t *testing.T) {
	fset := token.NewFileSet()
	err := filepath.WalkDir("internal", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		norm := filepath.ToSlash(path)
		if d.IsDir() {
			if forbiddenHorizontal[filepath.Base(norm)] {
				t.Errorf("pasta horizontal proibida (AC-VSA-001): %s", norm)
			}
			return nil
		}
		if !strings.HasSuffix(norm, ".go") || strings.HasSuffix(norm, "_test.go") {
			return nil
		}
		parts := strings.Split(norm, "/")
		if len(parts) < 3 {
			return nil
		}
		pkgDomain := parts[1]
		f, parseErr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if parseErr != nil {
			return parseErr
		}
		for _, imp := range f.Imports {
			impPath := strings.Trim(imp.Path.Value, `"`)
			if !strings.HasPrefix(impPath, "studio-reversa/internal/") {
				continue
			}
			target := strings.TrimPrefix(impPath, "studio-reversa/internal/")
			targetDomain := strings.Split(target, "/")[0]
			if pkgDomain == "platform" && targetDomain != "platform" {
				t.Errorf("platform nao pode importar dominio: %s -> %s (%s)", pkgDomain, targetDomain, norm)
			}
			if pkgDomain != "platform" && targetDomain != "platform" && targetDomain != pkgDomain {
				t.Errorf("importacao cruzada proibida entre dominios: %s -> %s (%s)", pkgDomain, targetDomain, norm)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("varredura internal/: %v", err)
	}
}
