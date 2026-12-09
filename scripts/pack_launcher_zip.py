import json
import os
from pathlib import Path
import zipfile

ROOT = Path(__file__).resolve().parent.parent
BIN_DIR = ROOT / "bin"
OUT_ZIP = BIN_DIR / "studio-reversa.zip"

ROOT_FILES = [
    "Dockerfile",
    "docker-stack.yml",
    "studio-app.json",
    ".env.example",
    "VERSION",
    "LICENSE",
    "go.mod",
    "go.sum",
    "AGENTS.md",
    "arch_test.go",
    "gate_test.go",
    "build.bat",
    "build.sh",
    ".goreleaser.yaml",
]

INCLUDE_DIRS = [
    "cmd",
    "internal",
    "web",
    "docs",
    "scripts",
    "installer",
    "mobile",
    "assets",
]

SKIP_SUFFIXES = {".syso", ".log", ".wixpdb", ".pyc"}
SKIP_DIR_NAMES = {"__pycache__", ".git", "node_modules"}


def main():
    ver = (ROOT / "VERSION").read_text(encoding="utf-8").strip()
    BIN_DIR.mkdir(parents=True, exist_ok=True)

    # Remove eventuais zips antigos com sufixo de versao em bin/
    for old_zip in BIN_DIR.glob("studio-reversa-*.zip"):
        old_zip.unlink()

    if OUT_ZIP.exists():
        OUT_ZIP.unlink()

    added = []
    with zipfile.ZipFile(OUT_ZIP, "w", compression=zipfile.ZIP_DEFLATED, compresslevel=6) as zf:
        for fname in ROOT_FILES:
            fp = ROOT / fname
            if fp.exists() and fp.is_file():
                zf.write(fp, fname)
                added.append(fname)

        for dname in INCLUDE_DIRS:
            dp = ROOT / dname
            if not dp.exists():
                continue
            for root_path, dirs, files in os.walk(dp):
                dirs[:] = sorted(d for d in dirs if d not in SKIP_DIR_NAMES)
                for fn in sorted(files):
                    fp = Path(root_path) / fn
                    if fp.suffix.lower() in SKIP_SUFFIXES:
                        continue
                    arc = fp.relative_to(ROOT).as_posix()
                    zf.write(fp, arc)
                    added.append(arc)

    with zipfile.ZipFile(OUT_ZIP, "r") as zf:
        names = set(zf.namelist())
        for req in ("Dockerfile", "docker-stack.yml", "studio-app.json", "VERSION", "LICENSE", "docs/spec_suite_studio_apps_v8.md"):
            if req not in names:
                raise SystemExit(f"Arquivo obrigatorio ausente na raiz do .zip: {req}")
        z_ver = zf.read("VERSION").decode("utf-8").strip()
        z_manifest = json.loads(zf.read("studio-app.json").decode("utf-8"))
        if z_ver != ver or z_manifest.get("version") != ver:
            raise SystemExit(f"Divergencia de versao no .zip: VERSION={ver} zip_ver={z_ver} manifest={z_manifest.get('version')}")

    print(f"Pacote Launcher gerado: {OUT_ZIP} ({len(added)} arquivos, v{ver})")


if __name__ == "__main__":
    main()
