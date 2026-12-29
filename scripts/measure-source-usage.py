#!/usr/bin/env python3
"""Measure how much of the original's JavaScript the reference cases execute.

Runs the original CLI with every case from reference/manifest.json in a
temporary copy, collects V8 coverage and prints lines, code lines (no blank or
comment-only lines) and executed code lines. Never writes to source/ or
reference/. Needs node and an installed source/node_modules (see CGC.md).

Executed is an approximation of "had to be ported": ported error paths that no
case triggers are missing, lines that only run while a module loads are included.
"""
from concurrent.futures import ThreadPoolExecutor
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
REFERENCE = ROOT / "reference"
CASES = json.loads((REFERENCE / "manifest.json").read_text())["cases"]

# Files marked "reimplement" in specs/ARCHITECTURE.md of the 28.12.2026 run.
NAMED = """
abbrev/abbrev.js ansi-styles/index.js asap/asap.js asap/raw.js chalk/index.js
debug/src/common.js debug/src/index.js debug/src/node.js debuglog/debuglog.js
dezalgo/dezalgo.js glob/common.js glob/glob.js glob/sync.js graceful-fs/clone.js
graceful-fs/graceful-fs.js graceful-fs/polyfills.js has-flag/index.js
hosted-git-info/git-host-info.js hosted-git-info/git-host.js hosted-git-info/index.js
json-parse-even-better-errors/index.js minimatch/minimatch.js mkdirp/index.js
ms/index.js nopt/lib/nopt.js normalize-package-data/lib/extract_description.js
normalize-package-data/lib/fixer.js normalize-package-data/lib/make_warning.js
normalize-package-data/lib/normalize.js normalize-package-data/lib/safe_format.js
npm-normalize-package-bin/index.js os-homedir/index.js osenv/osenv.js
read-installed/read-installed.js read-package-json/read-json.js
readdir-scoped-modules/readdir.js resolve/index.js resolve/lib/is-core.js
resolve/lib/node-modules-paths.js resolve/lib/normalize-options.js
resolve/lib/sync.js resolve/sync.js semver/semver.js slide/lib/async-map.js
spdx-compare/index.js spdx-correct/index.js spdx-expression-parse/index.js
spdx-expression-parse/parse.js spdx-expression-parse/scan.js spdx-satisfies/index.js
supports-color/index.js treeify/treeify.js util-extend/extend.js
validate-npm-package-license/index.js
""".split()

# Not runtime code: tests, examples, bundles and browser builds.
SKIP = re.compile(r"/(test|tests|__tests__|example|examples|fixtures|benchmark|perf)s?/|/dist/"
                  r"|\.min\.js$|\.test\.js$|/test\.js$|karma|/browser[^/]*\.js$")


def run_case(case, tmp):
    """Run one case; return whether it matches the reference and the executed characters per file."""
    recorded_runtime = case["argv"][1].rsplit("/bin/", 1)[0]
    recorded_reference = case["env"]["HOME"].rsplit("/environment/", 1)[0]

    def local(text):
        return text.replace(recorded_runtime, f"{tmp}/source").replace(recorded_reference, str(tmp))

    coverage = tmp / "v8" / case["id"]
    cwd = Path(local(case["cwd"]))
    cwd.mkdir(parents=True, exist_ok=True)
    env = {key: local(value) for key, value in case["env"].items()}
    env["PATH"] = os.environ["PATH"]
    env["NODE_V8_COVERAGE"] = str(coverage)
    result = subprocess.run(["node", *map(local, case["argv"][1:])], cwd=cwd, env=env,
                            input=b"", capture_output=True, timeout=60)
    expected = (REFERENCE / case["stdout"]).read_bytes().decode()
    matches = result.returncode == case["exit_code"] and result.stdout.decode() == local(expected)

    executed = {}
    prefix = f"file://{tmp}/source/"
    for report in coverage.glob("*.json"):
        for script in json.loads(report.read_text())["result"]:
            if not script["url"].startswith(prefix):
                continue
            path = Path(script["url"].removeprefix("file://"))
            size = len(path.read_text(encoding="utf-8", errors="replace"))
            marks = bytearray(size)
            ranges = [r for function in script["functions"] for r in function["ranges"]]
            # Outer ranges first, so that nested ranges overwrite them.
            for r in sorted(ranges, key=lambda r: (r["startOffset"], -r["endOffset"])):
                start, end = r["startOffset"], min(r["endOffset"], size)
                marks[start:end] = (b"\1" if r["count"] else b"\0") * (end - start)
            executed[path] = marks
    shutil.rmtree(coverage, ignore_errors=True)
    return matches, executed


def count(path, marks=None):
    """Return (lines, code lines, executed code lines) of one JavaScript file."""
    lines = code = used = position = 0
    in_comment = False
    for line in path.read_text(encoding="utf-8", errors="replace").splitlines(keepends=True):
        text = line.strip()
        start = position + len(line) - len(line.lstrip())
        position += len(line)
        lines += 1
        if in_comment:
            in_comment = "*/" not in text
        elif text.startswith("/*"):
            in_comment = "*/" not in text
        elif text and not text.startswith(("//", "#!")):
            code += 1
            used += bool(marks and any(marks[start:start + len(text)]))
    return lines, code, used


def main():
    with tempfile.TemporaryDirectory() as name:
        tmp = Path(name).resolve()
        shutil.copytree(ROOT / "source", tmp / "source", ignore=shutil.ignore_patterns(".git"), symlinks=True)
        shutil.copytree(REFERENCE / "inputs", tmp / "inputs")
        for folder in ("home", "tmp"):
            (tmp / "environment" / folder).mkdir(parents=True)

        executed, different = {}, []
        with ThreadPoolExecutor() as pool:
            for case, (matches, files) in zip(CASES, pool.map(lambda c: run_case(c, tmp), CASES)):
                if not matches or not files:
                    different.append(case["id"])
                for path, marks in files.items():
                    known = executed.setdefault(path, marks)
                    if known is not marks:
                        executed[path] = bytearray(a | b for a, b in zip(known, marks))
        if different:
            raise SystemExit(f"{len(different)} cases differ from the reference, no result: {different[:5]}")

        modules = tmp / "source/node_modules"
        groups = {
            "application": [tmp / "source/bin/license-checker", *(tmp / "source/lib").glob("*.js")],
            "libraries installed": [p for p in modules.rglob("*.js") if not SKIP.search(p.as_posix())],
            "libraries named for reimplementation": [modules / file for file in NAMED],
        }
        print(f"{len(CASES)} cases match the reference\n")
        print(f"{'':38}{'lines':>8}{'code':>8}{'executed':>10}")
        for label, paths in groups.items():
            lines, code, used = map(sum, zip(*(count(p, executed.get(p)) for p in paths)))
            print(f"{label:38}{lines:>8}{code:>8}{used:>10}")


if __name__ == "__main__":
    main()
