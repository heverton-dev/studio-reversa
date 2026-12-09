import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent


def read_version() -> str:
    ver_file = ROOT / "VERSION"
    if not ver_file.exists():
        raise SystemExit("Arquivo VERSION ausente na raiz do projeto")
    v = ver_file.read_text(encoding="utf-8").strip()
    if not re.fullmatch(r"\d+\.\d+\.\d+", v):
        raise SystemExit(f"VERSION invalida (esperado X.Y.Z): {v!r}")
    return v


def sync_studio_app(ver: str):
    p = ROOT / "studio-app.json"
    data = json.loads(p.read_text(encoding="utf-8"))
    data["version"] = ver
    p.write_text(json.dumps(data, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")


def sync_winres(ver: str):
    p = ROOT / "cmd" / "server" / "winres" / "winres.json"
    v4 = f"{ver}.0"
    data = json.loads(p.read_text(encoding="utf-8"))
    data["RT_MANIFEST"]["#1"]["0409"]["identity"]["version"] = v4
    rtv = data["RT_VERSION"]["#1"]["0000"]
    rtv["fixed"]["file_version"] = v4
    rtv["fixed"]["product_version"] = v4
    info = rtv["info"]["0409"]
    info["FileVersion"] = v4
    info["ProductVersion"] = v4
    p.write_text(json.dumps(data, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")


def sync_sw(ver: str):
    p = ROOT / "web" / "sw.js"
    if not p.exists():
        raise SystemExit("web/sw.js ausente")
    txt = p.read_text(encoding="utf-8")
    novo = re.sub(
        r"const CACHE_NAME = 'studio-reversa-v[^']+';",
        f"const CACHE_NAME = 'studio-reversa-v{ver}';",
        txt,
        count=1,
    )
    if f"studio-reversa-v{ver}" not in novo:
        raise SystemExit("Nao foi possivel atualizar CACHE_NAME em web/sw.js")
    p.write_text(novo, encoding="utf-8")


def sync_capacitor(ver: str):
    p = ROOT / "mobile" / "capacitor.config.json"
    if not p.exists():
        return
    data = json.loads(p.read_text(encoding="utf-8"))
    data["version"] = ver
    p.write_text(json.dumps(data, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")


def verify_spec_copy():
    p = ROOT / "docs" / "spec_suite_studio_apps_v8.md"
    if not p.exists() or p.stat().st_size < 1000:
        raise SystemExit("docs/spec_suite_studio_apps_v8.md ausente ou invalida")


def main():
    ver = read_version()
    sync_studio_app(ver)
    sync_winres(ver)
    sync_sw(ver)
    sync_capacitor(ver)
    verify_spec_copy()
    print(f"Versao sincronizada atomicamente para {ver}")


if __name__ == "__main__":
    main()
