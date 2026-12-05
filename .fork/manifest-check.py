#!/usr/bin/env python3
"""Checks that .fork/manifest.json (and the route list in .fork/API.md) match the code.

The manifest is the machine-readable list of everything the fork adds: API routes, tables,
migrations, HBOX_X_* variables, background tasks, seams and frontend routes. Agents read it
instead of grepping the tree.

  .fork/manifest-check.py           exit 1 and print the drift if code and manifest disagree
  .fork/manifest-check.py --write   rewrite the extracted parts of manifest.json, keeping the
                                    hand-written fields (summary, auth, purpose, default)

Standard library only (no new dependencies, PLAN R6).
"""
import json
import os
import re
import subprocess
import sys

ROOT = subprocess.check_output(["git", "rev-parse", "--show-toplevel"], text=True).strip()
os.chdir(ROOT)
MANIFEST = ".fork/manifest.json"
API_DOC = ".fork/API.md"
API_DIR = "backend/internal/custom/api"
MIG_DIR = "backend/internal/custom/migrations"
LAYER = "frontend/layers/custom"


def read(path):
    with open(path, encoding="utf-8") as f:
        return f.read()


def ls(path, suffix=""):
    return sorted(f for f in os.listdir(path) if f.endswith(suffix)) if os.path.isdir(path) else []


def extract_routes():
    routes = []
    direct = re.compile(r'\br\.(Get|Post|Put|Patch|Delete)\(\s*"([^"]+)"\s*,(.*)')
    helper = re.compile(r'\broute\(\s*http\.Method(\w+)\s*,\s*"([^"]+)"')
    for name in ls(API_DIR, ".go"):
        if name.endswith("_test.go"):
            continue
        for line in read(os.path.join(API_DIR, name)).splitlines():
            if line.strip().startswith("//"):
                continue
            m = direct.search(line)
            if m:
                method, path, rest = m.group(1).upper(), m.group(2), m.group(3)
                public = "userMW" not in rest
                routes.append({"method": method, "path": "/api/v1/x" + path, "file": f"{API_DIR}/{name}", "public": public})
                continue
            m = helper.search(line)
            if m:
                routes.append({"method": m.group(1).upper(), "path": "/api/v1/x" + m.group(2), "file": f"{API_DIR}/{name}", "public": False})
    return sorted(routes, key=lambda r: (r["path"], r["method"]))


def extract_migrations():
    pg, lite = ls(f"{MIG_DIR}/postgres", ".sql"), ls(f"{MIG_DIR}/sqlite3", ".sql")
    tables = []
    for f in pg:
        for t in re.findall(r"CREATE TABLE(?: IF NOT EXISTS)?\s+(\w+)", read(f"{MIG_DIR}/postgres/{f}"), re.I):
            tables.append({"name": t, "migration": f})
    return pg, lite, tables


def extract_env():
    src = read("backend/internal/custom/config/config.go")
    return sorted("HBOX_X_" + k for k in set(re.findall(r'\bget\("([A-Z0-9_]+)"\)', src)))


def extract_tasks():
    names = set()
    for f in ls("backend/app/api", ".go"):
        if f.startswith("x_") and not f.endswith("_test.go"):
            src = read(f"backend/app/api/{f}")
            names.update(re.findall(r'NewTask\(\s*"([^"]+)"', src))
            names.update(re.findall(r'AddFunc\(\s*"([^"]+)"', src))
    return sorted(names)


def extract_seams():
    return [l.strip() for l in read(".fork/SEAMS.txt").splitlines() if l.strip() and not l.strip().startswith("#")]


def extract_frontend():
    pages = []
    for dirpath, _, files in os.walk(f"{LAYER}/pages"):
        for f in files:
            if f.endswith(".vue"):
                rel = os.path.relpath(os.path.join(dirpath, f), f"{LAYER}/pages")[:-4]
                rel = re.sub(r"(^|/)index$", "", rel).replace("/index/", "/")
                pages.append("/" + rel)
    # Nav targets: the children of the "Upkeep" group (child(id, key, "/x/...")), in order.
    nav = re.findall(r'\bchild\(\s*\d+\s*,\s*"[^"]+"\s*,\s*"([^"]+)"\s*\)', read(f"{LAYER}/nav.ts"))
    tabs = re.findall(r'\bid:\s*"([^"]+)"', read(f"{LAYER}/item-tabs.ts"))
    # Build-time overrides (PLAN §4): upstream component or route -> our file, from nuxt.config.ts.
    cfg = read(f"{LAYER}/nuxt.config.ts")
    overrides = {}
    for k, v in re.findall(r'"((?:components/[^"]+\.vue)|(?:/[^"]*))":\s*here\("\./([^"]+)"\)', cfg):
        overrides[k if k.startswith("components/") else f"route {k}"] = f"layers/custom/{v}"
    return {"pages": sorted(pages), "nav": nav, "item_tabs": tabs, "overrides": overrides}


def build(old):
    old_routes = {(r["method"], r["path"]): r for r in old.get("routes", [])}
    routes = []
    for r in extract_routes():
        prev = old_routes.get((r["method"], r["path"]), {})
        auth = prev.get("auth") or ("public" if r["public"] else "user")
        routes.append({"method": r["method"], "path": r["path"], "auth": auth, "file": r["file"],
                       "summary": prev.get("summary", "TODO: describe")})
    pg, lite, tables = extract_migrations()
    old_env = {e["name"]: e for e in old.get("env", [])}
    env = [{"name": n, "default": old_env.get(n, {}).get("default", ""),
            "purpose": old_env.get(n, {}).get("purpose", "TODO: describe")} for n in extract_env()]
    old_tasks = {t["name"]: t for t in old.get("tasks", [])}
    tasks = [{"name": n, "interval": old_tasks.get(n, {}).get("interval", "TODO"),
              "purpose": old_tasks.get(n, {}).get("purpose", "TODO: describe")} for n in extract_tasks()]
    out = dict(old)
    out.update({"routes": routes, "migrations": pg, "tables": tables, "env": env, "tasks": tasks,
                "seams": extract_seams(), "frontend": extract_frontend()})
    return out, lite


def problems(want, have, lite):
    errs = []
    def keyset(rows, *keys):
        return {tuple(r[k] for k in keys) for r in rows}
    for name, keys in (("routes", ("method", "path")), ("tables", ("name", "migration")),
                       ("env", ("name",)), ("tasks", ("name",))):
        a, b = keyset(want[name], *keys), keyset(have.get(name, []), *keys)
        for k in sorted(a - b):
            errs.append(f"{name}: in code, missing from manifest: {' '.join(k)}")
        for k in sorted(b - a):
            errs.append(f"{name}: in manifest, not in code: {' '.join(k)}")
    for name in ("migrations", "seams"):
        if want[name] != have.get(name):
            errs.append(f"{name}: manifest {have.get(name)} != code {want[name]}")
    if want["frontend"] != have.get("frontend"):
        errs.append(f"frontend: manifest {have.get('frontend')} != code {want['frontend']}")
    if want["migrations"] != lite:
        errs.append(f"migrations: postgres {want['migrations']} != sqlite3 {lite} (R11: every migration in both dialects)")
    for r in want["routes"]:
        if r["auth"] == "public":
            errs.append(f"routes: {r['method']} {r['path']} has no auth middleware; set its auth in the manifest (token/state) on purpose")
    for row in have.get("routes", []) + have.get("env", []) + have.get("tasks", []):
        for k in ("summary", "purpose", "interval"):
            if str(row.get(k, "")).startswith("TODO"):
                errs.append(f"manifest: fill in {k} for {row.get('name') or row.get('method', '') + ' ' + row.get('path', '')}")
    if os.path.exists(API_DOC):
        doc = read(API_DOC)
        for r in want["routes"]:
            if f"### {r['method']} {r['path']}" not in doc:
                errs.append(f"API.md: no '### {r['method']} {r['path']}' section")
        for m, p in re.findall(r"^### (GET|POST|PUT|PATCH|DELETE) (\S+)", doc, re.M):
            if (m, p) not in {(r["method"], r["path"]) for r in want["routes"]}:
                errs.append(f"API.md: documents {m} {p}, which the code does not register")
    else:
        errs.append("API.md is missing")
    return errs


def main():
    have = json.loads(read(MANIFEST)) if os.path.exists(MANIFEST) else {}
    want, lite = build(have)
    if "--write" in sys.argv:
        with open(MANIFEST, "w", encoding="utf-8") as f:
            json.dump(want, f, indent=2, ensure_ascii=False)
            f.write("\n")
        have = want
    errs = problems(want, have, lite)
    for e in errs:
        print("DRIFT  " + e)
    if errs:
        print(f"manifest-check: {len(errs)} problem(s). Fix the code or run .fork/manifest-check.py --write and fill in the TODOs.")
        sys.exit(1)
    print(f"manifest-check: OK ({len(want['routes'])} routes, {len(want['tables'])} tables, "
          f"{len(want['env'])} env vars, {len(want['tasks'])} tasks)")


if __name__ == "__main__":
    main()
