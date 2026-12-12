#!/usr/bin/env python3
"""Record the pinned original CLI once; never replace an existing reference."""
import argparse
import datetime
import hashlib
import itertools
import json
import os
from pathlib import Path
import platform
import shutil
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]
PIN = "de6e9a42513aa38a58efc6b202ee5281ed61f486"
MODES = {"tree": [], "json": ["--json"], "csv": ["--csv"],
         "markdown": ["--markdown"], "summary": ["--summary"]}
BOOLS = ["production", "development", "direct", "unknown", "onlyunknown", "excludePrivatePackages"]


def write_json(path, data):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(data, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def command(args, cwd=None):
    return subprocess.check_output(args, cwd=cwd).decode().strip()


def fixtures(out):
    """Synthetic installed trees, not expected outputs; no package installs needed."""
    base = out / "inputs"
    def package(rel, name, **fields):
        data = {"name": name, "version": "1.0.0", **fields}
        write_json(base / rel / "package.json", data)
        return base / rel
    deps = {name: "1.0.0" for name in ["alpha", "unknown", "private-pkg", "from-file", "from-readme", "multi", "custom", "gpl", "lgpl", "apache", "isc", "bsd", "public-domain", "@scope/pkg"]}
    package("graph", "reference-root", license="MIT", dependencies=deps,
            devDependencies={"dev-only": "1.0.0"}, optionalDependencies={"missing-optional": "1.0.0"})
    alpha = package("graph/node_modules/alpha", "alpha", license="MIT", description='A "quoted", component\nwith newline',
                    author={"name": "Alice Example", "email": "alice@example.invalid", "url": "https://example.invalid/alice"},
                    repository={"type": "git", "url": "git+https://github.com/example/alpha.git"},
                    dependencies={"nested": "1.0.0"})
    (alpha / "LICENSE").write_text('Copyright 2026 Example Authors\n\nPermission is hereby granted, free of charge, to any person obtaining a copy.\n"Quoted" license text.\n')
    (alpha / "NOTICE").write_text("Example NOTICE\n")
    package("graph/node_modules/alpha/node_modules/nested", "nested", license="Apache-2.0")
    package("graph/node_modules/unknown", "unknown")
    package("graph/node_modules/private-pkg", "private-pkg", license="MIT", private=True)
    p = package("graph/node_modules/from-file", "from-file")
    (p / "LICENSE").write_text("Permission is hereby granted, free of charge, to any person obtaining a copy.\n")
    p = package("graph/node_modules/from-readme", "from-readme")
    (p / "README.md").write_text("# Component\n\nRedistribution and use in source and binary forms, with or without modification.\n")
    package("graph/node_modules/multi", "multi", licenses=[{"type": "MIT"}, {"type": "Apache-2.0"}])
    package("graph/node_modules/custom", "custom", license="SEE LICENSE IN custom.txt")
    package("graph/node_modules/gpl", "gpl", license="GNU GENERAL PUBLIC LICENSE Version 3, 29 June 2007")
    package("graph/node_modules/lgpl", "lgpl", license="GNU LESSER GENERAL PUBLIC LICENSE Version 2.1, February 1999")
    package("graph/node_modules/apache", "apache", license="Apache License version two")
    package("graph/node_modules/isc", "isc", license="The ISC License")
    package("graph/node_modules/bsd", "bsd", license="BSD")
    package("graph/node_modules/public-domain", "public-domain", license="Public Domain")
    package("graph/node_modules/@scope/pkg", "@scope/pkg", license="(MIT OR Apache-2.0)")
    package("graph/node_modules/dev-only", "dev-only", license="ISC")
    package("graph/node_modules/extraneous", "extraneous", license="WTFPL")
    package("empty-package", "empty-package")
    package("private-root", "private-root", license="MIT", private=True)
    package("object-license", "object-license", license={"type": "ISC"})
    package("single-license-array", "single-license-array", licenses=[{"name": "MIT"}])
    package("missing-installed", "missing-installed", license="MIT", dependencies={"not-installed": "1.0.0"})
    (base / "empty-dir").mkdir(parents=True)
    (base / "malformed").mkdir()
    (base / "malformed/package.json").write_text('{ "name": broken }\n')
    write_json(base / "custom.json", {"name": "", "version": "", "description": "(missing)", "licenses": "", "repository": False, "publisher": False, "email": False, "url": False, "path": False, "licenseFile": "", "licenseText": "", "copyright": ""})
    write_json(base / "suppress.json", {"licenses": "", "path": False, "licenseFile": False, "repository": False, "publisher": False, "email": False, "url": False})
    (base / "broken-custom.json").write_text('{ broken json\n')


def matrix():
    cases = []
    def add(id_, flags, tags, fixture="graph", extra_env=None, start=True):
        cases.append({"id": id_, "flags": flags, "tags": tags, "fixture": fixture,
                      "extra_env": extra_env or {}, "explicit_start": start})
    for mode, mode_flags in MODES.items():
        # Exhaustive product of six selection booleans, crossed with every mode.
        for values in itertools.product([False, True], repeat=len(BOOLS)):
            bits = "".join(str(int(x)) for x in values)
            flags = ["--" + name for name, val in zip(BOOLS, values) if val]
            add(f"selection-{mode}-{bits}", mode_flags + flags, ["selection-product", mode, *[n for n, v in zip(BOOLS, values) if v]])
        for relative, custom, color in itertools.product([False, True], repeat=3):
            flags = mode_flags + (["--relativeLicensePath"] if relative else []) + (["--customPath", "{inputs}/custom.json"] if custom else []) + (["--color"] if color else ["--no-color"])
            add(f"format-{mode}-{int(relative)}{int(custom)}{int(color)}", flags, ["format-product", mode])
        variants = {
            "exclude-mit": ["--exclude", "MIT"],
            "exclude-bsd": ["--exclude", "BSD"],
            "exclude-expression": ["--exclude", "MIT OR Apache-2.0,ISC"],
            "exclude-custom": ["--exclude", "Public Domain"],
            "include-packages": ["--packages", "alpha@1.0.0;unknown@1.0.0"],
            "exclude-packages": ["--excludePackages", "alpha@1.0.0;reference-root@1.0.0"],
            "include-exclude-precedence": ["--packages", "alpha@1.0.0", "--excludePackages", "unknown@1.0.0"],
            "empty-selection": ["--packages", "does-not-exist@1.0.0"],
            "fail-hit": ["--failOn", "MIT"],
            "fail-miss": ["--failOn", "NO-SUCH-LICENSE"],
            "fail-multiple": ["--failOn", "ISC;MIT"],
            "fail-filtered": ["--failOn", "MIT", "--exclude", "MIT"],
            "allow-hit": ["--onlyAllow", "MIT;Apache;ISC;BSD;GPL;LGPL;WTFPL;UNKNOWN;UNLICENSED;Custom;Public Domain"],
            "allow-reject": ["--onlyAllow", "MIT"],
            "policy-conflict": ["--failOn", "MIT", "--onlyAllow", "MIT"],
            "policy-comma-warning": ["--failOn", "MIT,ISC"],
            "suppress-fields": ["--customPath", "{inputs}/suppress.json"],
            "csv-prefix": ["--csvComponentPrefix", 'product,"quoted"'],
        }
        for label, flags in variants.items():
            add(f"options-{mode}-{label}", mode_flags + flags, ["option-value", mode, label])
        for fixture in ["empty-package", "private-root", "object-license", "single-license-array", "missing-installed", "empty-dir", "malformed", "does-not-exist"]:
            add(f"input-{mode}-{fixture}", mode_flags, ["input-edge", mode, fixture], fixture=fixture)
        for custom in [False, True]:
            flags = mode_flags + (["--customPath", "{inputs}/custom.json"] if custom else [])
            add(f"delivery-{mode}-out-{int(custom)}", flags + ["--out", "{work}/reports/nested/result.txt"], ["delivery", mode, "out"])
            add(f"delivery-{mode}-files-{int(custom)}", flags + ["--files", "{work}/licenses"], ["delivery", mode, "files"])
        add(f"cwd-{mode}", mode_flags, ["cwd-default", mode], start=False)
    for mask in range(1, 16):
        flags = ["--" + name for bit, name in enumerate(["json", "csv", "markdown", "summary"]) if mask & (1 << bit)]
        add(f"precedence-{mask:04b}", flags, ["mode-precedence"])
    extras = {
        "help": ["--help"], "help-short": ["-h"], "version": ["--version"], "version-short": ["-v"],
        "help-version": ["--help", "--version"], "unknown-flag": ["--notARealFlag"],
        "boolean-negation": ["--json", "--production", "--no-production"],
        "repeated-values": ["--json", "--packages", "unknown@1.0.0", "--packages", "alpha@1.0.0"],
        "missing-value": ["--json", "--packages"],
        "custom-format-cli": ["--json", "--customFormat", '{"name":""}'],
        "bad-custom-json": ["--json", "--customPath", "{inputs}/broken-custom.json"],
        "missing-custom-file": ["--json", "--customPath", "{inputs}/absent-custom.json"],
        "files-out-precedence": ["--json", "--files", "{work}/licenses", "--out", "{work}/report.json"],
        "relative-files": ["--relativeLicensePath", "--files", "{work}/licenses"],
        "positionals": ["--json", "unexpected-positional"],
        "terminator": ["--json", "--", "--summary"],
        "empty-exclude": ["--json", "--exclude", ""],
        "empty-prefix": ["--csv", "--csvComponentPrefix", ""],
    }
    for label, flags in extras.items():
        add("cli-" + label, flags, ["cli-edge", label])
    add("env-force-color", [], ["environment", "FORCE_COLOR"], extra_env={"FORCE_COLOR": "1"})
    add("env-debug", ["--json"], ["environment", "DEBUG"], extra_env={"DEBUG": "license-checker:*", "DEBUG_HIDE_DATE": "1", "DEBUG_COLORS": "0"})
    return cases


def capture(runtime, out):
    runtime = runtime.resolve()
    out = out.resolve()
    if out.exists():
        raise SystemExit(f"Refusing to overwrite existing reference: {out}")
    if command(["git", "rev-parse", "HEAD"], ROOT / "source") != PIN:
        raise SystemExit("Source commit does not match pinned original")
    if command(["git", "status", "--porcelain"], ROOT / "source"):
        raise SystemExit("Source working tree must be clean")
    # Verify runtime's executable/library bytes match the original, even though
    # package.json has been reduced to production dependencies for installation.
    source_hashes = {}
    for pattern in ["bin/*", "lib/*"]:
        for p in sorted((ROOT / "source").glob(pattern)):
            if p.is_file():
                rel = p.relative_to(ROOT / "source").as_posix()
                if digest(p) != digest(runtime / rel):
                    raise SystemExit(f"Modified runtime source: {rel}")
                source_hashes[rel] = digest(p)
    if not (runtime / "package-lock.json").exists():
        raise SystemExit("Runtime must have an exact package-lock.json")
    out.mkdir(parents=True)
    fixtures(out)
    provenance = out / "provenance"
    provenance.mkdir()
    shutil.copy2(ROOT / "source/package.json", provenance / "source-package.json")
    shutil.copy2(runtime / "package.json", provenance / "runtime-package.json")
    shutil.copy2(runtime / "package-lock.json", provenance / "package-lock.json")
    tree = subprocess.run(["npm", "ls", "--all", "--json"], cwd=runtime, capture_output=True, timeout=30)
    (provenance / "npm-ls.json").write_bytes(tree.stdout)
    (provenance / "npm-ls.stderr").write_bytes(tree.stderr)
    (provenance / "source.tar").write_bytes(subprocess.check_output(["git", "archive", PIN], cwd=ROOT / "source"))
    write_json(provenance / "runtime.json", {"source_commit": PIN, "source_repository": "https://github.com/davglass/license-checker.git", "source_version": "25.0.1", "source_files_sha256": source_hashes,
        "node": command(["node", "--version"]), "npm": command(["npm", "--version"]),
        "node_executable": shutil.which("node"), "platform": platform.platform(),
        "npm_ls_exit_code": tree.returncode, "runtime_path": str(runtime), "reference_path": str(out),
        "dependency_resolution": "Source has no committed lockfile; this capture pins production dependencies resolved at capture time. No claim of historical dependency identity.",
        "runtime_manifest_changes": "Removed devDependencies and scripts only; source executable/library bytes verified unchanged."})
    env_base = {"PATH": str(Path(shutil.which("node")).parent) + ":/usr/bin:/bin", "HOME": str(out / "environment/home"), "TMPDIR": str(out / "environment/tmp"),
                "LANG": "C", "LC_ALL": "C", "TZ": "UTC", "TERM": "dumb"}
    for key in ["HOME", "TMPDIR"]:
        Path(env_base[key]).mkdir(parents=True)
    cases = matrix()
    records = []
    for index, case in enumerate(cases):
        case_dir = out / "cases" / case["id"]
        work = case_dir / "work"
        work.mkdir(parents=True)
        env = {**env_base, **case["extra_env"]}
        flags = [s.replace("{inputs}", str(out / "inputs")).replace("{work}", str(work)) for s in case["flags"]]
        cwd = out / "inputs" / case["fixture"] if not case["explicit_start"] else work
        argv = [shutil.which("node"), str(runtime / "bin/license-checker")]
        if case["explicit_start"]:
            argv += ["--start", str(out / "inputs" / case["fixture"])]
        argv += flags
        try:
            result = subprocess.run(argv, cwd=cwd, env=env, input=b"", capture_output=True, timeout=15)
        except subprocess.TimeoutExpired as exc:
            write_json(out / "INCOMPLETE.json", {"case": case["id"], "reason": "15 second timeout", "completed_cases": len(records)})
            raise SystemExit(f"Capture timed out: {case['id']}; partial reference is NOT frozen") from exc
        (case_dir / "stdout.bin").write_bytes(result.stdout)
        (case_dir / "stderr.bin").write_bytes(result.stderr)
        write_json(case_dir / "exit.json", {"exit_code": result.returncode})
        generated = sorted(p.relative_to(case_dir).as_posix() for p in work.rglob("*") if p.is_file())
        record = {**case, "argv": argv, "cwd": str(cwd), "env": env, "stdin": "empty", "timeout_seconds": 15,
                  "exit_code": result.returncode, "stdout": f"cases/{case['id']}/stdout.bin", "stderr": f"cases/{case['id']}/stderr.bin",
                  "exit_file": f"cases/{case['id']}/exit.json", "generated_files": [f"cases/{case['id']}/{p}" for p in generated]}
        write_json(case_dir / "invocation.json", record)
        records.append(record)
        if index % 50 == 0:
            print(f"Recorded {index + 1}/{len(cases)}: {case['id']}", flush=True)
    manifest = {"schema_version": 1, "state": "frozen", "captured_at_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
                "source_commit": PIN, "case_count": len(records), "normalizations_applied": [], "cases": records}
    write_json(out / "manifest.json", manifest)
    write_json(out / "coverage.json", {"modes": list(MODES), "exhaustive_boolean_subset": BOOLS,
        "exhaustive_subset_case_count": 5 * 2 ** len(BOOLS),
        "format_boolean_subset": ["relativeLicensePath", "customPath", "color"],
        "all_named_options": ["production", "development", "json", "csv", "csvComponentPrefix", "markdown", "out", "unknown", "onlyunknown", "version", "color", "start", "help", "relativeLicensePath", "exclude", "customPath", "customFormat", "files", "summary", "failOn", "onlyAllow", "direct", "packages", "excludePackages", "excludePrivatePackages"],
        "aliases": ["-h", "-v"],
        "limits": ["Not the Cartesian product of every option: string values and dependency graphs are unbounded.", "No TTY/interactive terminal capture; stdout/stderr are pipes.", "No network-backed package trees, symlinks, filesystem permission failures, cyclic graphs, OS matrix, or callable JS API coverage.", "Debug/timing output and runtime-generated error stacks are retained raw; later comparison must explicitly define portability/normalization policy.", "Absolute original capture paths are retained byte-exactly. Later tests must map documented environment paths explicitly; no output was normalized.", "Original source supplied no lockfile. Captured lockfile fixes newly resolved dependencies, not unknown historical dependency versions.", "Original source is executed on recorded installed Node runtime; this does not assert behavior across historical Node versions."]})
    (out / "README.md").write_text(readme(len(records)), encoding="utf-8")
    # Integrity is self-contained and independent of original/target execution.
    hashes = {p.relative_to(out).as_posix(): digest(p) for p in sorted(out.rglob("*")) if p.is_file()}
    write_json(out / "SHA256SUMS.json", hashes)
    verify(out)
    print(f"Frozen {len(records)} original CLI cases in {out}")


def readme(count):
    return f"""# Frozen original-software reference

This is the one-time capture of **license-checker 25.0.1**, source commit
`{PIN}`. It contains **{count} actual original CLI executions**.
No target implementation was run or compared. Expected outputs were not
reconstructed from source code or generated by a replacement implementation.

## Contents

- `inputs/`: synthetic installed npm project trees and custom-format inputs.
- `cases/<id>/`: raw `stdout.bin`, raw `stderr.bin`, `exit.json`,
  `invocation.json`, and any original-generated files under `work/`.
- `manifest.json`: complete case list with exact argv, cwd, environment,
  timeout, expected exit code, and output artifact paths.
- `coverage.json`: coverage scope and explicit exclusions.
- `provenance/`: original source archive/manifest, production runtime
  manifest, exact dependency lockfile/tree and runtime/source fingerprints.
- `SHA256SUMS.json`: hashes of every reference artifact except itself.

## Integrity check (does not run original or target)

```sh
python3 scripts/record-reference.py verify --output reference
```

## Capture policy

The recorder refuses to overwrite an existing output directory. Keep this
corpus fixed; do not regenerate it to make future target tests pass. A deliberate
new baseline must use a new directory and be reviewed as a separate version.
No comparison against the future implementation is part of this task.

The selection matrix exhaustively crosses six booleans with five output modes
(320 cases). A separate product crosses relative license paths, custom format
and explicit color with the five modes (40 cases). Additional cases cover value
options, filter/policy interactions, precedence, discovery, missing/malformed
inputs, output files and copied licenses. This is broad bounded coverage, not
every possible string value, graph or all-option Cartesian product.

All bytes are retained, including blank output, trailing newlines, ANSI color,
warnings and error stacks. Absolute paths and runtime-specific stacks appear in
some outputs. The manifest records their original environment; no silent
normalization has been applied. The later comparison must explicitly decide
how to relocate these inputs/paths and handle runtime diagnostics.

## Runtime reproduction

The source repository did not supply a lockfile. The captured production-only
lockfile records the dependencies resolved for this capture; it does not claim
to reproduce an unknown historical dependency installation. Development-only
dependencies are not required to execute the original CLI. Runtime manifest
changes remove only devDependencies and install scripts, while executable and
library hashes match the pinned source.

To prepare a separate original runtime, extract `provenance/source.tar` into
a fresh temporary directory, replace its package.json with
`provenance/runtime-package.json`, copy `provenance/package-lock.json`, and run
`npm ci --omit=dev --ignore-scripts --no-audit --no-fund` there. Use the Node/npm
versions in `provenance/runtime.json`. This preparation downloads dependencies;
ordinary integrity checks and future reference comparisons do not need them.

If deliberately creating a separately reviewed new capture:

```sh
python3 scripts/record-reference.py capture --runtime /absolute/runtime/path --output reference-new
```

The original `source/` checkout is left unchanged. CodeGraphContext MCP was not
available, and ProjectAtlas had no initialized local index; the recorder's
bounded CLI matrix was derived from `source/lib/args.js`,
`source/bin/license-checker`, `source/lib/index.js`, `source/lib/license.js`
and `source/README.md`, then executed against the actual original.
"""


def verify(out):
    out = out.resolve()
    hashes = json.loads((out / "SHA256SUMS.json").read_text())
    actual = {p.relative_to(out).as_posix() for p in out.rglob("*") if p.is_file()} - {"SHA256SUMS.json"}
    if actual != set(hashes):
        raise SystemExit("Reference artifact inventory differs from frozen hash list")
    for rel, sha in hashes.items():
        if digest(out / rel) != sha:
            raise SystemExit(f"Reference artifact changed: {rel}")
    manifest = json.loads((out / "manifest.json").read_text())
    ids = [c["id"] for c in manifest["cases"]]
    assert len(ids) == len(set(ids)) == manifest["case_count"]
    for c in manifest["cases"]:
        for key in ["stdout", "stderr", "exit_file"]:
            assert c[key] in hashes, (c["id"], key)
        for rel in c["generated_files"]:
            assert rel in hashes, rel
        assert json.loads((out / c["exit_file"]).read_text())["exit_code"] == c["exit_code"]
    print(f"Integrity verified: {len(ids)} cases, {len(hashes)} artifacts; no software execution.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="action", required=True)
    p = sub.add_parser("capture")
    p.add_argument("--runtime", type=Path, required=True)
    p.add_argument("--output", type=Path, default=ROOT / "reference")
    p = sub.add_parser("verify")
    p.add_argument("--output", type=Path, default=ROOT / "reference")
    args = parser.parse_args()
    if args.action == "capture":
        capture(args.runtime, args.output)
    else:
        verify(args.output)


if __name__ == "__main__":
    main()
