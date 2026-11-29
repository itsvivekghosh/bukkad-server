#!/usr/bin/env python3
"""Endpoint parity audit: Java (Spring) controllers vs Go (Fiber) routers.

Produces a per-service report of in-scope Java endpoints that have no matching Go
route. Matching is method + normalized path, where path parameters are normalized
(``{id}`` and ``:id`` both become ``{}``) so naming differences do not create
false gaps.

Usage:
    python3 scripts/parity_audit.py            # summary + gaps
    python3 scripts/parity_audit.py --verbose  # include matched endpoints
    python3 scripts/parity_audit.py --json      # machine-readable

Exit code is 0 always (diagnostic); use --strict to exit 1 when gaps exist.
"""
import argparse
import json
import os
import re
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SERVICES = ["identity", "catalog", "commerce", "engagement", "admin", "gateway"]

METHOD_RE = re.compile(r"@(Get|Post|Put|Delete|Patch)Mapping(?:\(([^)]*)\))?")
CLASS_MAPPING_RE = re.compile(r'@RequestMapping\(\s*(?:value\s*=\s*)?"([^"]*)"')
GROUP_RE = re.compile(r'(\w+)\s*:?=\s*(\w+)\.Group\(\s*"([^"]*)"\s*\)')
ROUTE_RE = re.compile(r'(\w+)\.(Get|Post|Put|Delete|Patch)\(\s*"([^"]*)"')
JAVA_DIR = "src/main/java"
GO_DIR = "internal"


def normalize(path: str) -> str:
    if not path:
        path = "/"
    # strip {param} and :param segments to a single token
    path = re.sub(r"\{[^}]*\}", "{}", path)
    path = re.sub(r":[A-Za-z0-9_]+", "{}", path)
    path = re.sub(r"/+", "/", path)
    if len(path) > 1 and path.endswith("/"):
        path = path[:-1]
    if not path.startswith("/"):
        path = "/" + path
    return path


def first_path(arg: str) -> str:
    if not arg:
        return ""
    m = re.search(r'"([^"]*)"', arg)
    return m.group(1) if m else ""


def parse_java(service):
    base = os.path.join(ROOT, "services", service, JAVA_DIR)
    eps = []
    for dirpath, _, files in os.walk(base):
        for fn in files:
            if not fn.endswith("Controller.java"):
                continue
            with open(os.path.join(dirpath, fn), encoding="utf-8") as fh:
                src = fh.read()
            cm = CLASS_MAPPING_RE.search(src)
            prefix = cm.group(1) if cm else ""
            for mm in METHOD_RE.finditer(src):
                method = mm.group(1).upper()
                sub = first_path(mm.group(2) or "")
                full = prefix + sub
                eps.append((method, normalize(full), fn))
    return eps


def parse_go(service):
    base = os.path.join(ROOT, "services", service, GO_DIR)
    routes = []
    for dirpath, _, files in os.walk(base):
        for fn in files:
            if not fn.endswith(".go") or fn.endswith("_test.go"):
                continue
            with open(os.path.join(dirpath, fn), encoding="utf-8") as fh:
                src = fh.read()
            # Build group prefix map, resolving nested groups iteratively.
            raw = GROUP_RE.findall(src)  # (var, parentVar, prefix)
            groups = {}
            for _ in range(len(raw) + 1):  # iterate to fixpoint
                changed = False
                for var, parent, prefix in raw:
                    if var in groups:
                        continue
                    if parent == "app":
                        groups[var] = prefix
                        changed = True
                    elif parent in groups:
                        groups[var] = groups[parent] + prefix
                        changed = True
                if not changed:
                    break
            for rm in ROUTE_RE.finditer(src):
                recv, method, sub = rm.group(1), rm.group(2).upper(), rm.group(3)
                prefix = groups.get(recv, "")
                routes.append((method, normalize(prefix + sub), fn))
    return routes


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--verbose", action="store_true")
    ap.add_argument("--json", action="store_true")
    ap.add_argument("--strict", action="store_true")
    args = ap.parse_args()

    report = {}
    total_gaps = 0
    for svc in SERVICES:
        java = parse_java(svc)
        go = parse_go(svc)
        go_keys = {(m, p) for m, p, _ in go}
        gaps = [(m, p, f) for (m, p, f) in java if (m, p) not in go_keys]
        # de-dup gaps
        seen = set()
        uniq = []
        for g in gaps:
            if g[:2] in seen:
                continue
            seen.add(g[:2])
            uniq.append(g)
        report[svc] = {"java": len(java), "go": len(go_keys), "gaps": uniq}
        total_gaps += len(uniq)

    if args.json:
        print(json.dumps(report, indent=2))
        return 0 if (not args.strict or total_gaps == 0) else 1

    print(f"{'SERVICE':<12}{'JAVA':>6}{'GO':>6}{'GAPS':>6}")
    for svc in SERVICES:
        r = report[svc]
        print(f"{svc:<12}{r['java']:>6}{r['go']:>6}{len(r['gaps']):>6}")
    print(f"{'TOTAL':<12}{'':>6}{'':>6}{total_gaps:>6}")

    if args.verbose or total_gaps:
        print("\nMissing endpoints (Java in-scope, no Go route):")
        for svc in SERVICES:
            gaps = report[svc]["gaps"]
            if not gaps:
                continue
            print(f"\n[{svc}]")
            for m, p, f in gaps[:200]:
                print(f"  {m:<7}{p:<50} {f}")
            if len(gaps) > 200:
                print(f"  ... {len(gaps)-200} more")

    return 0 if (not args.strict or total_gaps == 0) else 1


if __name__ == "__main__":
    sys.exit(main())