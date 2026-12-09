package extrator

import (
	"context"
	"debug/elf"
	"debug/macho"
	"debug/pe"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var (
	reAndroidPerm = regexp.MustCompile(`<uses-permission[^>]*android:name=["']([^"']+)["']`)
	reAndroidPkg  = regexp.MustCompile(`package=["']([^"']+)["']`)
	reIOSBundleID = regexp.MustCompile(`(?s)<key>CFBundleIdentifier</key>\s*<string>([^<]+)</string>`)
	reIOSPermKey  = regexp.MustCompile(`<key>(NS[A-Za-z]+UsageDescription)</key>`)
	reCritString  = regexp.MustCompile(`(?i)(https?://[^\s"'<>]{8,}|/api/[a-z0-9_/-]+|SELECT\s+.+\s+FROM\s+[a-z0-9_]+)`)
)

func calcularEntropiaShannon(data []byte) float64 {
	if len(data) == 0 {
		return 0
	}
	if len(data) > 2<<20 {
		data = data[:2<<20]
	}
	var counts [256]int
	for _, b := range data {
		counts[b]++
	}
	n := float64(len(data))
	var ent float64
	for _, c := range counts {
		if c == 0 {
			continue
		}
		p := float64(c) / n
		ent -= p * math.Log2(p)
	}
	return math.Round(ent*100) / 100
}

func analisarBinarioProfundo(full, rel string) (SpecBinarioInfo, bool) {
	var bi SpecBinarioInfo
	matched := false

	if f, err := pe.Open(full); err == nil {
		bi = SpecBinarioInfo{Caminho: rel, Formato: "PE", Arquitetura: fmt.Sprintf("Machine 0x%x", f.FileHeader.Machine)}
		for _, s := range f.Sections {
			bi.Secoes = append(bi.Secoes, s.Name)
		}
		if imps, err := f.ImportedLibraries(); err == nil {
			bi.Imports = imps
		}
		_ = f.Close()
		matched = true
	} else if f, err := elf.Open(full); err == nil {
		bi = SpecBinarioInfo{Caminho: rel, Formato: "ELF", Arquitetura: f.FileHeader.Machine.String()}
		for _, s := range f.Sections {
			if s.Name != "" {
				bi.Secoes = append(bi.Secoes, s.Name)
			}
		}
		if imps, err := f.ImportedLibraries(); err == nil {
			bi.Imports = imps
		}
		_ = f.Close()
		matched = true
	} else if f, err := macho.Open(full); err == nil {
		bi = SpecBinarioInfo{Caminho: rel, Formato: "Mach-O", Arquitetura: f.Cpu.String()}
		for _, s := range f.Sections {
			bi.Secoes = append(bi.Secoes, s.Name)
		}
		if imps, err := f.ImportedLibraries(); err == nil {
			bi.Imports = imps
		}
		_ = f.Close()
		matched = true
	} else if strings.HasSuffix(strings.ToLower(rel), ".asar") {
		bi = SpecBinarioInfo{Caminho: rel, Formato: "ASAR", Arquitetura: "Electron Archive"}
		matched = true
	}

	if !matched {
		return SpecBinarioInfo{}, false
	}

	// Calcula entropia Shannon para detectar empacotamento/ofuscacao (> 7.20)
	if rawHead, err := os.ReadFile(full); err == nil {
		bi.EntropiaShannon = calcularEntropiaShannon(rawHead)
		bi.PossivelPacker = bi.EntropiaShannon >= 7.20
		if bi.Formato == "PE" || bi.Formato == "ELF" || bi.Formato == "Mach-O" {
			// Extrai strings ASCII criticas mesmo sem ferramenta externa
			for _, m := range reCritString.FindAllString(string(rawHead), 20) {
				bi.StringsCriticas = append(bi.StringsCriticas, m)
			}
		}
	}

	// Motor GNU file -b
	if fileBin, err := exec.LookPath("file"); err == nil {
		cctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if out, err := cmdSemJanelaContext(cctx, fileBin, "-b", full).Output(); err == nil {
			bi.MagicFile = strings.TrimSpace(string(out))
		}
		cancel()
	}

	// Motor Radare2 (top funcoes desmontadas via r2 -q -c "aa; aflj") para binarios executaveis ate 40 MiB
	if bi.Formato == "PE" || bi.Formato == "ELF" || bi.Formato == "Mach-O" {
		if st, err := os.Stat(full); err == nil && st.Size() <= 40<<20 {
			if r2Bin, err := exec.LookPath("r2"); err == nil {
				cctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				out, err := cmdSemJanelaContext(cctx, r2Bin, "-q", "-e", "bin.relocs.apply=true", "-c", "aa; aflj", full).Output()
				cancel()
				if err == nil && len(out) > 2 {
					var fns []struct {
						Name   string `json:"name"`
						Offset uint64 `json:"offset"`
						Size   int    `json:"size"`
					}
					if json.Unmarshal(out, &fns) == nil {
						for i, fn := range fns {
							if i >= 40 {
								break
							}
							bi.FuncoesR2 = append(bi.FuncoesR2, SpecFuncaoBin{
								Nome:     fn.Name,
								Endereco: fmt.Sprintf("0x%x", fn.Offset),
								Tamanho:  fn.Size,
							})
						}
						// Extrai pseudocodigo C via Radare2 pdc para ate 5 funcoes principais
						pdcCount := 0
						for _, fn := range bi.FuncoesR2 {
							if pdcCount >= 5 {
								break
							}
							if strings.HasPrefix(fn.Nome, "sym.imp.") || fn.Tamanho < 12 {
								continue
							}
							pctx, pcancel := context.WithTimeout(context.Background(), 6*time.Second)
							pout, perr := cmdSemJanelaContext(pctx, r2Bin, "-q", "-e", "bin.relocs.apply=true", "-c", "aa; s "+fn.Endereco+"; pdc", full).Output()
							pcancel()
							if perr == nil {
								txt := strings.TrimSpace(string(pout))
								if len(txt) > 1200 {
									txt = txt[:1200] + "\n/* ... truncado ... */"
								}
								if txt != "" {
									bi.Decompilacoes = append(bi.Decompilacoes, SpecDecompFunc{
										Funcao:       fn.Nome,
										Endereco:     fn.Endereco,
										Motor:        "radare2",
										Pseudocodigo: txt,
									})
									pdcCount++
								}
							}
						}
					}
				}
			}
		}
		if st, err := os.Stat(full); err == nil && st.Size() <= 25<<20 {
			if decGhidra := executarGhidraHeadless(full); len(decGhidra) > 0 {
				bi.Decompilacoes = append(decGhidra, bi.Decompilacoes...)
			}
		}
	}

	return bi, true
}

func executarGhidraHeadless(full string) []SpecDecompFunc {
	headlessBin, err := exec.LookPath("analyzeHeadless")
	if err != nil {
		if _, stErr := os.Stat("/usr/local/bin/analyzeHeadless"); stErr == nil {
			headlessBin = "/usr/local/bin/analyzeHeadless"
		} else {
			return nil
		}
	}
	scriptDir := "/opt/reversa-scripts"
	if _, err := os.Stat(filepath.Join(scriptDir, "ExportDecompile.java")); err != nil {
		return nil
	}
	tmpProj, err := os.MkdirTemp("", "ghidra-rev-*")
	if err != nil {
		return nil
	}
	defer os.RemoveAll(tmpProj)
	outJSON := filepath.Join(tmpProj, "decomp.json")

	cctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := cmdSemJanelaContext(cctx, headlessBin, tmpProj, "revproj",
		"-import", full,
		"-scriptPath", scriptDir,
		"-postScript", "ExportDecompile.java", outJSON,
		"-deleteProject",
	)
	cmd.Env = append(os.Environ(), "MAXMEM=1G")
	if err := cmd.Run(); err != nil {
		return nil
	}
	raw, err := os.ReadFile(outJSON)
	if err != nil || len(raw) == 0 {
		return nil
	}
	var res []SpecDecompFunc
	if json.Unmarshal(raw, &res) != nil {
		return nil
	}
	for i := range res {
		res[i].Motor = "ghidra"
	}
	return res
}

func analisarManifestMobile(rel, txt string) *SpecMobileManifest {
	base := filepath.Base(rel)
	switch base {
	case "AndroidManifest.xml":
		pkg := ""
		if m := reAndroidPkg.FindStringSubmatch(txt); len(m) == 2 {
			pkg = m[1]
		}
		var perms []string
		for _, m := range reAndroidPerm.FindAllStringSubmatch(txt, -1) {
			perms = append(perms, m[1])
		}
		if pkg == "" && len(perms) == 0 {
			return nil
		}
		return &SpecMobileManifest{
			Plataforma: "android",
			PacoteID:   pkg,
			Permissoes: perms,
			OrigemRef:  rel,
		}
	case "Info.plist":
		pkg := ""
		if m := reIOSBundleID.FindStringSubmatch(txt); len(m) == 2 {
			pkg = m[1]
		}
		var perms []string
		for _, m := range reIOSPermKey.FindAllStringSubmatch(txt, -1) {
			perms = append(perms, m[1])
		}
		if pkg == "" && len(perms) == 0 {
			return nil
		}
		return &SpecMobileManifest{
			Plataforma: "ios",
			PacoteID:   pkg,
			Permissoes: perms,
			OrigemRef:  rel,
		}
	}
	return nil
}
